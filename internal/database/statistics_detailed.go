/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"renop/internal/config"
	"renop/internal/core"
)

const legacyDailyMigrationID = "legacy_download_statistics_to_daily_v1"

const millisPerDay = int64(24 * time.Hour / time.Millisecond)

type legacyDownloadStatisticRow struct {
	userID  string
	delta   *core.DownloadStatisticDelta
	updated int64
}

func statisticsRoleLabel(level int) string {
	switch level {
	case 4:
		return "owner"
	case 3:
		return "admin"
	case 2:
		return "maintainer"
	case 1:
		return "member"
	default:
		return "read"
	}
}

func superTeamRoleLabel(level int) string {
	switch level {
	case core.SuperTeamRoleOwner:
		return "owner"
	case core.SuperTeamRoleManage:
		return "manage"
	case core.SuperTeamRoleWrite:
		return "write"
	default:
		return "read"
	}
}

func formatBreakdownLabel(format, namespace, pkg, version, repository, username, groupBy string) string {
	switch groupBy {
	case "repository":
		if format != "" {
			return repository + " (" + format + ")"
		}
		return repository
	case "format":
		return format
	case "namespace":
		if namespace != "" {
			return namespace
		}
		return "(none)"
	case "user":
		if username != "" {
			return username
		}
		return "guest"
	case "version":
		if pkg != "" && version != "" {
			return pkg + "@" + version
		}
		return version
	default:
		if format == config.RepositoryFormatMaven && namespace != "" && !strings.HasPrefix(pkg, namespace) {
			return namespace + " / " + pkg
		}
		if pkg != "" {
			return pkg
		}
		if namespace != "" {
			return namespace
		}
		return repository
	}
}

func ensureDownloadStatisticsMigratedTx(tx *Tx, markIfEmpty bool) (int64, error) {
	var migratedRows int64
	err := tx.QueryRow(`SELECT migrated_rows FROM statistics_migrations WHERE id = ?`, legacyDailyMigrationID).
		Scan(&migratedRows)
	if err == nil {
		return migratedRows, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("check legacy download statistics migration state: %w", err)
	}

	rows, err := tx.Query(`SELECT user_id, username, repository, format, namespace, package_name, version,
		download_count, download_bytes, updated_at FROM download_statistics`)
	if err != nil {
		return 0, fmt.Errorf("read legacy download statistics: %w", err)
	}
	var legacy []legacyDownloadStatisticRow
	for rows.Next() {
		var item legacyDownloadStatisticRow
		d := &core.DownloadStatisticDelta{}
		if scanErr := rows.Scan(&item.userID, &d.Username, &d.Repository, &d.Format, &d.Namespace,
			&d.Package, &d.Version, &d.Count, &d.Bytes, &d.UpdatedAt); scanErr != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("scan legacy download statistic: %w", scanErr)
		}
		item.delta = d
		item.updated = d.UpdatedAt
		if d.Count > 0 || d.Bytes > 0 {
			legacy = append(legacy, item)
		}
	}
	if iterErr := rows.Err(); iterErr != nil {
		_ = rows.Close()
		return 0, fmt.Errorf("iterate legacy download statistics: %w", iterErr)
	}
	_ = rows.Close()

	nowMs := time.Now().UnixMilli()
	if len(legacy) == 0 {
		if !markIfEmpty {
			return 0, nil
		}
		if _, err := tx.Exec(`INSERT INTO statistics_migrations (id, migrated_rows, migrated_at) VALUES (?, ?, ?)`,
			legacyDailyMigrationID, 0, nowMs); err != nil {
			return 0, fmt.Errorf("record empty statistics migration state: %w", err)
		}
		return 0, nil
	}

	for _, item := range legacy {
		ts := item.updated
		if ts <= 0 {
			ts = nowMs
			item.delta.UpdatedAt = nowMs
		}
		dayTS := core.UTCStartOfDayMillis(ts)
		dailyID := downloadStatisticDailyID(item.delta, item.userID, dayTS)
		if err := incrementDownloadStatisticDaily(tx, dailyID, dayTS, item.userID, item.delta); err != nil {
			return 0, fmt.Errorf("migrate legacy download statistic to daily bucket: %w", err)
		}
	}

	if _, err := tx.Exec(`INSERT INTO statistics_migrations (id, migrated_rows, migrated_at) VALUES (?, ?, ?)`,
		legacyDailyMigrationID, int64(len(legacy)), nowMs); err != nil {
		return 0, fmt.Errorf("record legacy statistics migration completion: %w", err)
	}
	return int64(len(legacy)), nil
}

// EnsureDownloadStatisticsMigrated migrates legacy lifetime download_statistics rows once if any exist.
func (db *DB) EnsureDownloadStatisticsMigrated() (int64, error) {
	if db == nil || db.SQLDB == nil {
		return 0, core.ErrDatabaseUnavailable
	}
	var migratedRows int64
	err := db.QueryRow(`SELECT migrated_rows FROM statistics_migrations WHERE id = ?`, legacyDailyMigrationID).
		Scan(&migratedRows)
	if err == nil {
		return migratedRows, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("check download statistics migration marker: %w", err)
	}

	db.statsWriteMu.Lock()
	defer db.statsWriteMu.Unlock()

	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin download statistics migration: %w", err)
	}
	defer tx.Rollback()
	migratedRows, err = ensureDownloadStatisticsMigratedTx(tx, false)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit download statistics migration: %w", err)
	}
	return migratedRows, nil
}

func appendScopedPackage(seen map[string]*core.StatisticsScopePackage, item *core.StatisticsScopePackage) {
	if item == nil {
		return
	}
	item.Format = strings.ToLower(strings.TrimSpace(item.Format))
	item.Repository = strings.ToLower(strings.TrimSpace(item.Repository))
	item.Namespace = strings.TrimSpace(item.Namespace)
	item.PackageName = strings.TrimSpace(item.PackageName)
	key := strings.Join([]string{item.Format, item.Repository, item.Namespace, item.PackageName}, "\x00")
	if existing, ok := seen[key]; ok {
		if existing.Role == "" {
			existing.Role = item.Role
		}
		if existing.TeamPrefix == "" {
			existing.TeamPrefix = item.TeamPrefix
		}
		if len(existing.MatchPaths) == 0 && len(item.MatchPaths) > 0 {
			existing.MatchPaths = item.MatchPaths
		}
		return
	}
	seen[key] = item
}

func (db *DB) collectTeamPackagesLocked(seen map[string]*core.StatisticsScopePackage, teamPrefix, role string) error {
	// Maven domains bound to the team cover all artifacts under that domain.
	if rows, err := db.Query(`SELECT repository, domain FROM maven_domains WHERE super_team_prefix = ?`, teamPrefix); err == nil {
		for rows.Next() {
			var repo, domain string
			if scanErr := rows.Scan(&repo, &domain); scanErr == nil {
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatMaven, Repository: repo, Namespace: domain,
					Role: role, TeamPrefix: teamPrefix,
				})
			}
		}
		_ = rows.Close()
	}
	// Specific Maven artifacts bound directly to the team.
	if rows, err := db.Query(`SELECT repository, domain, group_id, artifact_id FROM maven_artifacts WHERE super_team_prefix = ?`, teamPrefix); err == nil {
		for rows.Next() {
			var repo, domain, groupID, artifactID string
			if scanErr := rows.Scan(&repo, &domain, &groupID, &artifactID); scanErr == nil {
				ns := domain
				if ns == "" {
					ns = groupID
				}
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatMaven, Repository: repo, Namespace: ns,
					PackageName: groupID + ":" + artifactID, Role: role, TeamPrefix: teamPrefix,
				})
			}
		}
		_ = rows.Close()
	}
	// Cargo packages bound to the team.
	if rows, err := db.Query(`SELECT repository, package_name FROM cargo_packages WHERE super_team_prefix = ?`, teamPrefix); err == nil {
		for rows.Next() {
			var repo, pkg string
			if scanErr := rows.Scan(&repo, &pkg); scanErr == nil {
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatCargo, Repository: repo, PackageName: pkg,
					Role: role, TeamPrefix: teamPrefix,
				})
			}
		}
		_ = rows.Close()
	}
	// Docker images bound to the team.
	if rows, err := db.Query(`SELECT repository, image_name FROM docker_images WHERE super_team_prefix = ?`, teamPrefix); err == nil {
		for rows.Next() {
			var repo, img string
			if scanErr := rows.Scan(&repo, &img); scanErr == nil {
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatDocker, Repository: repo, PackageName: img,
					Role: role, TeamPrefix: teamPrefix,
				})
			}
		}
		_ = rows.Close()
	}
	// NPM packages bound to the team.
	if rows, err := db.Query(`SELECT repository, package_name FROM npm_packages WHERE super_team_prefix = ?`, teamPrefix); err == nil {
		for rows.Next() {
			var repo, pkg string
			if scanErr := rows.Scan(&repo, &pkg); scanErr == nil {
				ns := ""
				if strings.HasPrefix(pkg, "@") {
					ns = strings.SplitN(pkg, "/", 2)[0]
				}
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatNPM, Repository: repo, Namespace: ns, PackageName: pkg,
					Role: role, TeamPrefix: teamPrefix,
				})
			}
		}
		_ = rows.Close()
	}
	return nil
}

func (db *DB) resolveNativeResourcePaths(resourceID string) []string {
	rows, err := db.Query(`SELECT DISTINCT path FROM native_artifacts WHERE resource_id = ?`, resourceID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var paths []string
	for rows.Next() {
		var p string
		if rows.Scan(&p) == nil && p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}

func sortScopePackages(seen map[string]*core.StatisticsScopePackage) []*core.StatisticsScopePackage {
	out := make([]*core.StatisticsScopePackage, 0, len(seen))
	for _, pkg := range seen {
		out = append(out, pkg)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Format != out[j].Format {
			return out[i].Format < out[j].Format
		}
		if out[i].Repository != out[j].Repository {
			return out[i].Repository < out[j].Repository
		}
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].PackageName < out[j].PackageName
	})
	return out
}

// ListUserOwnedStatisticsScopes returns all super teams and packages owned or maintained by a user.
func (db *DB) ListUserOwnedStatisticsScopes(userID, username string) ([]*core.StatisticsScopeTeam, []*core.StatisticsScopePackage, error) {
	if db == nil || db.SQLDB == nil {
		return nil, nil, core.ErrDatabaseUnavailable
	}
	userID = strings.TrimSpace(userID)
	username = strings.TrimSpace(username)
	if userID == "" && username == "" {
		return nil, nil, nil
	}
	if userID == "" && username != "" {
		if resolved, err := db.userIDForUsername(username); err == nil {
			userID = resolved
		}
	}

	teams := make([]*core.StatisticsScopeTeam, 0)
	if userID != "" {
		if rows, err := db.Query(`SELECT t.prefix, t.name, m.role_level
			FROM super_team_members m JOIN super_teams t ON t.prefix = m.team_prefix
			WHERE m.user_id = ? ORDER BY t.prefix ASC`, userID); err == nil {
			for rows.Next() {
				var prefix, name string
				var roleLevel int
				if rows.Scan(&prefix, &name, &roleLevel) == nil {
					teams = append(teams, &core.StatisticsScopeTeam{
						Prefix:      prefix,
						DisplayName: name,
						Role:        superTeamRoleLabel(roleLevel),
					})
				}
			}
			_ = rows.Close()
		}
	}

	seen := make(map[string]*core.StatisticsScopePackage)
	// Direct Maven domain memberships.
	if rows, err := db.Query(`SELECT m.repository, m.domain, m.permission_level
		FROM maven_domain_members m
		WHERE (m.user_id = ? OR ((m.user_id IS NULL OR m.user_id = '') AND LOWER(m.username) = LOWER(?)))`,
		userID, username); err == nil {
		for rows.Next() {
			var repo, domain string
			var perm int
			if rows.Scan(&repo, &domain, &perm) == nil {
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatMaven, Repository: repo, Namespace: domain,
					Role: statisticsRoleLabel(perm),
				})
			}
		}
		_ = rows.Close()
	}
	// Maven artifacts explicitly published by this user.
	if username != "" {
		if rows, err := db.Query(`SELECT repository, domain, group_id, artifact_id
			FROM maven_artifacts WHERE LOWER(publisher) = LOWER(?)`, username); err == nil {
			for rows.Next() {
				var repo, domain, groupID, artifactID string
				if rows.Scan(&repo, &domain, &groupID, &artifactID) == nil {
					ns := domain
					if ns == "" {
						ns = groupID
					}
					appendScopedPackage(seen, &core.StatisticsScopePackage{
						Format: config.RepositoryFormatMaven, Repository: repo, Namespace: ns,
						PackageName: groupID + ":" + artifactID, Role: "publisher",
					})
				}
			}
			_ = rows.Close()
		}
	}
	// Cargo memberships + publisher fallback.
	if rows, err := db.Query(`SELECT p.repository, p.package_name, m.permission_level
		FROM cargo_members m JOIN cargo_packages p ON p.repository = m.repository AND p.normalized_name = m.normalized_name
		WHERE (m.user_id = ? OR ((m.user_id IS NULL OR m.user_id = '') AND LOWER(m.username) = LOWER(?)))`,
		userID, username); err == nil {
		for rows.Next() {
			var repo, pkg string
			var perm int
			if rows.Scan(&repo, &pkg, &perm) == nil {
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatCargo, Repository: repo, PackageName: pkg,
					Role: statisticsRoleLabel(perm),
				})
			}
		}
		_ = rows.Close()
	}
	if username != "" {
		if rows, err := db.Query(`SELECT DISTINCT p.repository, p.package_name
			FROM cargo_versions v JOIN cargo_packages p ON p.repository = v.repository AND p.normalized_name = v.normalized_name
			WHERE LOWER(v.publisher) = LOWER(?)`, username); err == nil {
			for rows.Next() {
				var repo, pkg string
				if rows.Scan(&repo, &pkg) == nil {
					appendScopedPackage(seen, &core.StatisticsScopePackage{
						Format: config.RepositoryFormatCargo, Repository: repo, PackageName: pkg,
						Role: "publisher",
					})
				}
			}
			_ = rows.Close()
		}
	}
	// Docker memberships + publisher fallback.
	if rows, err := db.Query(`SELECT repository, image_name, permission_level FROM docker_members
		WHERE (user_id = ? OR ((user_id IS NULL OR user_id = '') AND LOWER(username) = LOWER(?)))`,
		userID, username); err == nil {
		for rows.Next() {
			var repo, img string
			var perm int
			if rows.Scan(&repo, &img, &perm) == nil {
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatDocker, Repository: repo, PackageName: img,
					Role: statisticsRoleLabel(perm),
				})
			}
		}
		_ = rows.Close()
	}
	if username != "" {
		if rows, err := db.Query(`SELECT repository, image_name FROM docker_images WHERE LOWER(publisher) = LOWER(?)`, username); err == nil {
			for rows.Next() {
				var repo, img string
				if rows.Scan(&repo, &img) == nil {
					appendScopedPackage(seen, &core.StatisticsScopePackage{
						Format: config.RepositoryFormatDocker, Repository: repo, PackageName: img,
						Role: "publisher",
					})
				}
			}
			_ = rows.Close()
		}
	}
	// NPM memberships + publisher fallback.
	if rows, err := db.Query(`SELECT repository, package_name, permission_level FROM npm_members
		WHERE (user_id = ? OR ((user_id IS NULL OR user_id = '') AND LOWER(username) = LOWER(?)))`,
		userID, username); err == nil {
		for rows.Next() {
			var repo, pkg string
			var perm int
			if rows.Scan(&repo, &pkg, &perm) == nil {
				ns := ""
				if strings.HasPrefix(pkg, "@") {
					ns = strings.SplitN(pkg, "/", 2)[0]
				}
				appendScopedPackage(seen, &core.StatisticsScopePackage{
					Format: config.RepositoryFormatNPM, Repository: repo, Namespace: ns, PackageName: pkg,
					Role: statisticsRoleLabel(perm),
				})
			}
		}
		_ = rows.Close()
	}
	if username != "" {
		if rows, err := db.Query(`SELECT repository, package_name FROM npm_packages WHERE LOWER(publisher) = LOWER(?)`, username); err == nil {
			for rows.Next() {
				var repo, pkg string
				if rows.Scan(&repo, &pkg) == nil {
					ns := ""
					if strings.HasPrefix(pkg, "@") {
						ns = strings.SplitN(pkg, "/", 2)[0]
					}
					appendScopedPackage(seen, &core.StatisticsScopePackage{
						Format: config.RepositoryFormatNPM, Repository: repo, Namespace: ns, PackageName: pkg,
						Role: "publisher",
					})
				}
			}
			_ = rows.Close()
		}
	}
	// Native package memberships.
	if userID != "" {
		type nativeRow struct {
			id, repo, format, name string
			perm                   int
		}
		var natives []nativeRow
		if rows, err := db.Query(`SELECT r.id, r.repository, r.format, r.name, m.permission_level
			FROM native_members m JOIN native_resources r ON r.id = m.resource_id
			WHERE m.user_id = ?`, userID); err == nil {
			for rows.Next() {
				var nr nativeRow
				if rows.Scan(&nr.id, &nr.repo, &nr.format, &nr.name, &nr.perm) == nil {
					natives = append(natives, nr)
				}
			}
			_ = rows.Close()
		}
		for _, nr := range natives {
			appendScopedPackage(seen, &core.StatisticsScopePackage{
				Format: nr.format, Repository: nr.repo, PackageName: nr.name,
				Role:       statisticsRoleLabel(nr.perm),
				MatchPaths: db.resolveNativeResourcePaths(nr.id),
			})
		}
	}
	// Also include packages bound to any team the user belongs to.
	for _, t := range teams {
		_ = db.collectTeamPackagesLocked(seen, t.Prefix, t.Role)
	}

	return teams, sortScopePackages(seen), nil
}

// ResolveTeamStatisticsPackages checks access to a super team and returns all packages bound to it.
func (db *DB) ResolveTeamStatisticsPackages(userID, username string, isManager bool, teamPrefix string) (bool, []*core.StatisticsScopePackage, error) {
	if db == nil || db.SQLDB == nil {
		return false, nil, core.ErrDatabaseUnavailable
	}
	teamPrefix = strings.TrimSpace(teamPrefix)
	if teamPrefix == "" {
		return false, nil, nil
	}
	if userID == "" && username != "" {
		if resolved, err := db.userIDForUsername(username); err == nil {
			userID = resolved
		}
	}

	var teamExists int
	if err := db.QueryRow(`SELECT 1 FROM super_teams WHERE prefix = ?`, teamPrefix).Scan(&teamExists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil, nil
		}
		return false, nil, err
	}

	role := "admin"
	if !isManager {
		if userID == "" {
			return false, nil, nil
		}
		var roleLevel int
		err := db.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			teamPrefix, userID).Scan(&roleLevel)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil, nil
		}
		if err != nil {
			return false, nil, err
		}
		role = superTeamRoleLabel(roleLevel)
	}

	seen := make(map[string]*core.StatisticsScopePackage)
	if err := db.collectTeamPackagesLocked(seen, teamPrefix, role); err != nil {
		return false, nil, err
	}
	return true, sortScopePackages(seen), nil
}

// ResolveStatisticsDefaultHasData reports whether daily statistics exist for the caller's default view.
func (db *DB) ResolveStatisticsDefaultHasData(allRepositories bool, repositories []string, packages []*core.StatisticsScopePackage) (bool, error) {
	if db == nil || db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	if _, err := db.EnsureDownloadStatisticsMigrated(); err != nil {
		return false, err
	}
	var count int
	if allRepositories {
		if err := db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 FROM download_statistics_daily LIMIT 1) t`).Scan(&count); err != nil {
			return false, err
		}
		return count > 0, nil
	}
	where, args, impossible := buildStatisticsScopeWhere(core.StatisticsReportQuery{
		Scope:              core.StatisticsScopeKindOwned,
		AllRepositories:    false,
		AllowedRepos:       repositories,
		RestrictedPackages: packages,
	})
	if impossible {
		return false, nil
	}
	query := `SELECT COUNT(*) FROM (SELECT 1 FROM download_statistics_daily` + where + ` LIMIT 1) t`
	if err := db.QueryRow(query, args...).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListKnownStatisticsRepositories returns distinct repository names present in statistics tables.
func (db *DB) ListKnownStatisticsRepositories() ([]string, error) {
	if db == nil || db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	if _, err := db.EnsureDownloadStatisticsMigrated(); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT DISTINCT repository FROM download_statistics_daily ORDER BY repository ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var repos []string
	for rows.Next() {
		var r string
		if rows.Scan(&r) == nil && r != "" {
			repos = append(repos, r)
		}
	}
	return repos, rows.Err()
}

func appendInClause(column string, values []string, args *[]any) string {
	placeholders := make([]string, len(values))
	for i, v := range values {
		placeholders[i] = "?"
		*args = append(*args, v)
	}
	return column + " IN (" + strings.Join(placeholders, ", ") + ")"
}

func packageScopeCondition(pkg *core.StatisticsScopePackage, args *[]any) string {
	if pkg == nil {
		return "1 = 0"
	}
	parts := []string{"format = ?"}
	*args = append(*args, pkg.Format)
	if pkg.Repository != "" {
		parts = append(parts, "repository = ?")
		*args = append(*args, pkg.Repository)
	}
	if pkg.Namespace != "" && !(pkg.Format == config.RepositoryFormatNPM && pkg.PackageName != "") {
		parts = append(parts, "namespace = ?")
		*args = append(*args, pkg.Namespace)
	}
	if len(pkg.MatchPaths) > 0 {
		parts = append(parts, appendInClause("package_name", pkg.MatchPaths, args))
	} else if pkg.PackageName != "" {
		if pkg.Format == config.RepositoryFormatCargo {
			norm := strings.ReplaceAll(strings.ToLower(pkg.PackageName), "_", "-")
			under := strings.ReplaceAll(strings.ToLower(pkg.PackageName), "-", "_")
			if norm != pkg.PackageName || under != pkg.PackageName {
				variants := []string{pkg.PackageName}
				if norm != pkg.PackageName {
					variants = append(variants, norm)
				}
				if under != pkg.PackageName && under != norm {
					variants = append(variants, under)
				}
				parts = append(parts, appendInClause("LOWER(package_name)", func() []string {
					res := make([]string, len(variants))
					for i, v := range variants {
						res[i] = strings.ToLower(v)
					}
					return res
				}(), args))
			} else {
				parts = append(parts, "LOWER(package_name) = ?")
				*args = append(*args, strings.ToLower(pkg.PackageName))
			}
		} else {
			parts = append(parts, "package_name = ?")
			*args = append(*args, pkg.PackageName)
		}
	}
	return "(" + strings.Join(parts, " AND ") + ")"
}

func buildStatisticsScopeWhere(query core.StatisticsReportQuery) (string, []any, bool) {
	conditions := make([]string, 0, 8)
	var args []any

	if !query.AllRepositories {
		var scopeDisjunction []string
		if len(query.AllowedRepos) > 0 {
			scopeDisjunction = append(scopeDisjunction, appendInClause("repository", query.AllowedRepos, &args))
		}
		if len(query.RestrictedPackages) > 0 {
			pkgConds := make([]string, 0, len(query.RestrictedPackages))
			for _, pkg := range query.RestrictedPackages {
				pkgConds = append(pkgConds, packageScopeCondition(pkg, &args))
			}
			scopeDisjunction = append(scopeDisjunction, pkgConds...)
		}
		if len(scopeDisjunction) == 0 {
			return "", nil, true
		}
		conditions = append(conditions, "("+strings.Join(scopeDisjunction, " OR ")+")")
	}

	if query.Repository != "" {
		conditions = append(conditions, "repository = ?")
		args = append(args, query.Repository)
	}
	if query.Format != "" {
		conditions = append(conditions, "format = ?")
		args = append(args, query.Format)
	}
	if query.Namespace != "" {
		conditions = append(conditions, "namespace = ?")
		args = append(args, query.Namespace)
	}
	if query.Package != "" {
		if query.Format == config.RepositoryFormatCargo {
			norm := strings.ReplaceAll(strings.ToLower(query.Package), "_", "-")
			under := strings.ReplaceAll(strings.ToLower(query.Package), "-", "_")
			conditions = append(conditions, "LOWER(package_name) IN (?, ?, ?)")
			args = append(args, strings.ToLower(query.Package), norm, under)
		} else {
			conditions = append(conditions, "package_name = ?")
			args = append(args, query.Package)
		}
	}
	if query.Version != "" {
		conditions = append(conditions, "version = ?")
		args = append(args, query.Version)
	}
	if query.Search != "" {
		pattern := "%" + escapeLikePrefix(strings.ToLower(query.Search)) + "%"
		conditions = append(conditions, `(LOWER(package_name) LIKE ? ESCAPE '!'
			OR LOWER(namespace) LIKE ? ESCAPE '!'
			OR LOWER(repository) LIKE ? ESCAPE '!'
			OR LOWER(version) LIKE ? ESCAPE '!'
			OR LOWER(username) LIKE ? ESCAPE '!')`)
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}

	if len(conditions) == 0 {
		return "", args, false
	}
	return " WHERE " + strings.Join(conditions, " AND "), args, false
}

func resolveStatisticsRangeWindow(rangeName string, now time.Time) (fromTS, toTS, prevFromTS, prevToTS int64, ok bool) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	today := core.UTCStartOfDayMillis(now.UnixMilli())
	switch strings.ToLower(strings.TrimSpace(rangeName)) {
	case "", "7d":
		fromTS = today - 6*millisPerDay
		toTS = today
		prevFromTS = fromTS - 7*millisPerDay
		prevToTS = fromTS - millisPerDay
		return fromTS, toTS, prevFromTS, prevToTS, true
	case "24h", "1d":
		fromTS = today
		toTS = today
		prevFromTS = today - millisPerDay
		prevToTS = today - millisPerDay
		return fromTS, toTS, prevFromTS, prevToTS, true
	case "30d":
		fromTS = today - 29*millisPerDay
		toTS = today
		prevFromTS = fromTS - 30*millisPerDay
		prevToTS = fromTS - millisPerDay
		return fromTS, toTS, prevFromTS, prevToTS, true
	case "90d":
		fromTS = today - 89*millisPerDay
		toTS = today
		prevFromTS = fromTS - 90*millisPerDay
		prevToTS = fromTS - millisPerDay
		return fromTS, toTS, prevFromTS, prevToTS, true
	case "all":
		return 0, today, 0, 0, true
	default:
		return 0, 0, 0, 0, false
	}
}

func appendTimeWindowCondition(where string, args []any, fromTS, toTS int64) (string, []any) {
	if fromTS <= 0 {
		return where, args
	}
	outArgs := append([]any(nil), args...)
	outArgs = append(outArgs, fromTS, toTS)
	if where == "" {
		return " WHERE day_ts >= ? AND day_ts <= ?", outArgs
	}
	return where + " AND day_ts >= ? AND day_ts <= ?", outArgs
}

func fillTimelineBuckets(points map[int64]*core.StatisticsTimePoint, fromTS, toTS int64) []*core.StatisticsTimePoint {
	if len(points) == 0 && fromTS <= 0 {
		return []*core.StatisticsTimePoint{}
	}
	start := fromTS
	end := toTS
	if start <= 0 {
		for day := range points {
			if start == 0 || day < start {
				start = day
			}
			if day > end {
				end = day
			}
		}
	}
	if start <= 0 || end < start {
		return []*core.StatisticsTimePoint{}
	}
	spanDays := int((end - start) / millisPerDay) + 1
	if spanDays > 366 {
		// Return non-empty buckets sorted ascending when "all" spans more than a year.
		days := make([]int64, 0, len(points))
		for d := range points {
			days = append(days, d)
		}
		sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })
		res := make([]*core.StatisticsTimePoint, len(days))
		for i, d := range days {
			res[i] = points[d]
		}
		return res
	}
	res := make([]*core.StatisticsTimePoint, 0, spanDays)
	for d := start; d <= end; d += millisPerDay {
		if pt, ok := points[d]; ok {
			res = append(res, pt)
		} else {
			res = append(res, &core.StatisticsTimePoint{DayTS: d})
		}
	}
	return res
}

// QueryDetailedStatisticsReport queries daily statistics, timelines, and breakdowns for an authorized scope.
func (db *DB) QueryDetailedStatisticsReport(query core.StatisticsReportQuery) (*core.StatisticsReport, error) {
	if db == nil || db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	if query.GroupBy == "" {
		query.GroupBy = "package"
	}
	if query.Range == "" {
		query.Range = "7d"
	}
	if query.Limit <= 0 {
		query.Limit = 25
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.Offset < 0 {
		if cursorVal, err := strconv.Atoi(strings.TrimSpace(query.Cursor)); err == nil && cursorVal >= 0 {
			query.Offset = cursorVal
		} else {
			query.Offset = 0
		}
	}
	if query.Offset > core.MaxDownloadStatisticsOffset {
		return nil, errors.New("statistics offset out of bounds")
	}

	fromTS, toTS, prevFromTS, prevToTS, rangeOK := resolveStatisticsRangeWindow(query.Range, query.Now)
	if !rangeOK {
		return nil, errors.New("statistics range is invalid")
	}

	migratedRows, err := db.EnsureDownloadStatisticsMigrated()
	if err != nil {
		return nil, err
	}

	report := &core.StatisticsReport{
		Scope:        query.Scope,
		ScopeTarget:  query.ScopeTarget,
		Range:        query.Range,
		GroupBy:      query.GroupBy,
		FromTS:       fromTS,
		ToTS:         toTS,
		Summary:      &core.StatisticsSummary{MigratedLegacyRecords: migratedRows},
		Timeline:     []*core.StatisticsTimePoint{},
		Formats:      []*core.StatisticsBreakdownItem{},
		Repositories: []*core.StatisticsBreakdownItem{},
		Items:        []*core.StatisticsBreakdownItem{},
	}

	baseWhere, baseArgs, impossible := buildStatisticsScopeWhere(query)
	if impossible {
		if fromTS > 0 {
			report.Timeline = fillTimelineBuckets(map[int64]*core.StatisticsTimePoint{}, fromTS, toTS)
		}
		return report, nil
	}

	// All-time totals inside the active scope.
	if err := db.QueryRow(
		`SELECT COALESCE(SUM(download_count), 0), COALESCE(SUM(download_bytes), 0), COALESCE(MAX(updated_at), 0)
		FROM download_statistics_daily`+baseWhere, baseArgs...,
	).Scan(&report.Summary.TotalDownloads, &report.Summary.TotalBytes, &report.Summary.LastActivityAt); err != nil {
		return nil, fmt.Errorf("query total statistics summary: %w", err)
	}

	periodWhere, periodArgs := appendTimeWindowCondition(baseWhere, baseArgs, fromTS, toTS)
	if err := db.QueryRow(
		`SELECT COALESCE(SUM(download_count), 0), COALESCE(SUM(download_bytes), 0), COUNT(DISTINCT repository)
		FROM download_statistics_daily`+periodWhere, periodArgs...,
	).Scan(&report.Summary.PeriodDownloads, &report.Summary.PeriodBytes, &report.Summary.UniqueRepositories); err != nil {
		return nil, fmt.Errorf("query period statistics summary: %w", err)
	}

	if prevFromTS > 0 {
		prevWhere, prevArgs := appendTimeWindowCondition(baseWhere, baseArgs, prevFromTS, prevToTS)
		if err := db.QueryRow(
			`SELECT COALESCE(SUM(download_count), 0), COALESCE(SUM(download_bytes), 0)
			FROM download_statistics_daily`+prevWhere, prevArgs...,
		).Scan(&report.Summary.PrevPeriodDownloads, &report.Summary.PrevPeriodBytes); err != nil {
			return nil, fmt.Errorf("query previous period statistics summary: %w", err)
		}
	}

	// Distinct counts using ANSI subqueries compatible with SQLite, PostgreSQL, MySQL, and ClickHouse.
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM (SELECT repository, format, namespace, package_name FROM download_statistics_daily`+
			periodWhere+` GROUP BY repository, format, namespace, package_name) t`, periodArgs...,
	).Scan(&report.Summary.UniquePackages); err != nil {
		return nil, fmt.Errorf("count unique packages: %w", err)
	}
	userWhere := periodWhere
	if userWhere == "" {
		userWhere = " WHERE (user_id != '' OR username != '')"
	} else {
		userWhere += " AND (user_id != '' OR username != '')"
	}
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM (SELECT user_id, username FROM download_statistics_daily`+
			userWhere+` GROUP BY user_id, username) t`, periodArgs...,
	).Scan(&report.Summary.UniqueUsers); err != nil {
		return nil, fmt.Errorf("count unique download users: %w", err)
	}
	verWhere := periodWhere
	if verWhere == "" {
		verWhere = " WHERE version != ''"
	} else {
		verWhere += " AND version != ''"
	}
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM (SELECT repository, format, namespace, package_name, version FROM download_statistics_daily`+
			verWhere+` GROUP BY repository, format, namespace, package_name, version) t`, periodArgs...,
	).Scan(&report.Summary.UniqueVersions); err != nil {
		return nil, fmt.Errorf("count unique versions: %w", err)
	}

	// Daily timeline series.
	timelineRows, err := db.Query(
		`SELECT day_ts, COALESCE(SUM(download_count), 0), COALESCE(SUM(download_bytes), 0)
		FROM download_statistics_daily`+periodWhere+` GROUP BY day_ts ORDER BY day_ts ASC`, periodArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("query statistics timeline: %w", err)
	}
	timelineMap := make(map[int64]*core.StatisticsTimePoint)
	for timelineRows.Next() {
		pt := &core.StatisticsTimePoint{}
		if scanErr := timelineRows.Scan(&pt.DayTS, &pt.Downloads, &pt.Bytes); scanErr != nil {
			_ = timelineRows.Close()
			return nil, fmt.Errorf("scan timeline point: %w", scanErr)
		}
		timelineMap[pt.DayTS] = pt
	}
	_ = timelineRows.Close()
	report.Timeline = fillTimelineBuckets(timelineMap, fromTS, toTS)

	shareOf := func(downloads int64) float64 {
		if report.Summary.PeriodDownloads <= 0 || downloads <= 0 {
			return 0
		}
		return float64(downloads) * 100.0 / float64(report.Summary.PeriodDownloads)
	}

	// Format breakdown.
	formatRows, err := db.Query(
		`SELECT format, COALESCE(SUM(download_count), 0) AS dl, COALESCE(SUM(download_bytes), 0) AS bytes,
		COALESCE(MAX(updated_at), 0) FROM download_statistics_daily`+
			periodWhere+` GROUP BY format ORDER BY dl DESC, bytes DESC, format ASC`, periodArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("query statistics format breakdown: %w", err)
	}
	for formatRows.Next() {
		item := &core.StatisticsBreakdownItem{}
		if scanErr := formatRows.Scan(&item.Format, &item.Downloads, &item.Bytes, &item.LastDownloadAt); scanErr != nil {
			_ = formatRows.Close()
			return nil, fmt.Errorf("scan format breakdown item: %w", scanErr)
		}
		item.Key = item.Format
		item.Label = item.Format
		item.SharePercent = shareOf(item.Downloads)
		report.Formats = append(report.Formats, item)
	}
	_ = formatRows.Close()

	// Repository breakdown.
	repoRows, err := db.Query(
		`SELECT repository, format, COALESCE(SUM(download_count), 0) AS dl, COALESCE(SUM(download_bytes), 0) AS bytes,
		COALESCE(MAX(updated_at), 0) FROM download_statistics_daily`+
			periodWhere+` GROUP BY repository, format ORDER BY dl DESC, bytes DESC, repository ASC LIMIT 50`, periodArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("query statistics repository breakdown: %w", err)
	}
	for repoRows.Next() {
		item := &core.StatisticsBreakdownItem{}
		if scanErr := repoRows.Scan(&item.Repository, &item.Format, &item.Downloads, &item.Bytes, &item.LastDownloadAt); scanErr != nil {
			_ = repoRows.Close()
			return nil, fmt.Errorf("scan repository breakdown item: %w", scanErr)
		}
		item.Key = item.Repository + ":" + item.Format
		item.Label = item.Repository
		item.SharePercent = shareOf(item.Downloads)
		report.Repositories = append(report.Repositories, item)
	}
	_ = repoRows.Close()

	// Paginated grouped breakdown items.
	var groupCols, selectExpr string
	extraCond := ""
	switch query.GroupBy {
	case "repository":
		groupCols = "repository, format"
		selectExpr = "repository, format, '' AS namespace, '' AS package_name, '' AS version, '' AS username, COUNT(DISTINCT NULLIF(package_name, ''))"
	case "format":
		groupCols = "format"
		selectExpr = "'' AS repository, format, '' AS namespace, '' AS package_name, '' AS version, '' AS username, COUNT(DISTINCT NULLIF(package_name, ''))"
	case "namespace":
		groupCols = "repository, format, namespace"
		selectExpr = "repository, format, namespace, '' AS package_name, '' AS version, '' AS username, COUNT(DISTINCT NULLIF(package_name, ''))"
		extraCond = "namespace != ''"
	case "version":
		groupCols = "repository, format, namespace, package_name, version"
		selectExpr = "repository, format, namespace, package_name, version, '' AS username, 1"
	case "user":
		groupCols = "user_id, username"
		selectExpr = "'' AS repository, '' AS format, '' AS namespace, '' AS package_name, '' AS version, CASE WHEN MAX(username) != '' THEN MAX(username) ELSE 'guest' END AS username, COUNT(DISTINCT NULLIF(package_name, ''))"
	default: // "package"
		groupCols = "repository, format, namespace, package_name"
		selectExpr = "repository, format, namespace, package_name, '' AS version, '' AS username, COUNT(DISTINCT NULLIF(version, ''))"
	}

	itemWhere := periodWhere
	if extraCond != "" {
		if itemWhere == "" {
			itemWhere = " WHERE " + extraCond
		} else {
			itemWhere += " AND " + extraCond
		}
	}

	if err := db.QueryRow(
		`SELECT COUNT(*) FROM (SELECT 1 FROM download_statistics_daily`+itemWhere+` GROUP BY `+groupCols+`) t`,
		periodArgs...,
	).Scan(&report.TotalItems); err != nil {
		return nil, fmt.Errorf("count breakdown items: %w", err)
	}

	itemArgs := append(append([]any(nil), periodArgs...), query.Limit, query.Offset)
	itemRows, err := db.Query(
		`SELECT `+selectExpr+`, COALESCE(SUM(download_count), 0) AS dl, COALESCE(SUM(download_bytes), 0) AS bytes, COALESCE(MAX(updated_at), 0)
		FROM download_statistics_daily`+itemWhere+` GROUP BY `+groupCols+` ORDER BY dl DESC, bytes DESC LIMIT ? OFFSET ?`,
		itemArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("query statistics breakdown items: %w", err)
	}
	defer itemRows.Close()
	for itemRows.Next() {
		item := &core.StatisticsBreakdownItem{}
		if scanErr := itemRows.Scan(
			&item.Repository, &item.Format, &item.Namespace, &item.PackageName, &item.Version,
			&item.Username, &item.VersionsCount, &item.Downloads, &item.Bytes, &item.LastDownloadAt,
		); scanErr != nil {
			return nil, fmt.Errorf("scan breakdown item: %w", scanErr)
		}
		item.Label = formatBreakdownLabel(item.Format, item.Namespace, item.PackageName, item.Version, item.Repository, item.Username, query.GroupBy)
		item.Key = strings.Join([]string{item.Repository, item.Format, item.Namespace, item.PackageName, item.Version, item.Username}, "|")
		item.SharePercent = shareOf(item.Downloads)
		report.Items = append(report.Items, item)
	}
	if err := itemRows.Err(); err != nil {
		return nil, err
	}

	if int64(query.Offset+len(report.Items)) < report.TotalItems {
		report.NextCursor = strconv.Itoa(query.Offset + len(report.Items))
	}

	return report, nil
}
