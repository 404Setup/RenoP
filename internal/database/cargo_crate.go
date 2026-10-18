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
	"strings"

	"golang.org/x/mod/semver"

	"renop/internal/core"
)

// GetPackage loads package metadata and readme for a Cargo crate.
func (s *CargoStore) GetPackage(repository, normalizedName string) (*core.CargoPackage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	result, err := scanCargoPackage(s.db.QueryRow(
		`SELECT `+cargoPackageColumns+`, COALESCE(readme, '') FROM cargo_packages WHERE repository = ? AND normalized_name = ?`,
		repository, normalizedName,
	), true)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get Cargo package: %w", err)
	}
	return result, nil
}

// HasPublishedVersions reports whether a package has any local or mirrored catalog version.
func (s *CargoStore) HasPublishedVersions(repository, normalizedName string) (bool, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	if repository == "" || normalizedName == "" {
		return false, core.ErrCargoPackageNotFound
	}
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM cargo_versions WHERE repository = ? AND normalized_name = ? LIMIT 1`,
		repository, normalizedName).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect Cargo package versions: %w", err)
	}
	return exists != 0, nil
}

// GetPackageDetails loads full package metadata, versions, and collaborators.
func (s *CargoStore) GetPackageDetails(repository, normalizedName, username string) (*core.CargoPackageDetails, error) {
	pkg, err := s.GetPackage(repository, normalizedName)
	if err != nil || pkg == nil {
		return nil, err
	}
	username = sanitizeCargoUsername(username)
	if username != "" {
		userID, identityErr := s.db.userIDForUsername(username)
		if identityErr != nil && !errors.Is(identityErr, core.ErrUserProfileNotFound) {
			return nil, identityErr
		}
		if userID != "" {
			level, _, permissionErr := cargoEffectivePermission(
				s.db.QueryRow, pkg.Repository, pkg.NormalizedName, userID)
			if permissionErr != nil {
				return nil, permissionErr
			}
			pkg.PermissionLevel = level
		}
	}

	versionRows, err := s.db.Query(`SELECT version, description, publisher, size, checksum, rust_version, license, repository_url, homepage, documentation, yanked, admin_yanked, archive_yanked, mirrored, created_at
		FROM cargo_versions WHERE repository = ? AND normalized_name = ? ORDER BY created_at DESC, version DESC`,
		pkg.Repository, pkg.NormalizedName)
	if err != nil {
		return nil, fmt.Errorf("list Cargo versions: %w", err)
	}
	versions := make([]*core.CargoVersion, 0)
	for versionRows.Next() {
		version := &core.CargoVersion{Repository: pkg.Repository, Package: pkg.NormalizedName}
		var yanked, adminYanked, archiveYanked, mirrored int
		if err := versionRows.Scan(
			&version.Version, &version.Description, &version.Publisher,
			&version.Size, &version.Checksum, &version.RustVersion, &version.License,
			&version.RepositoryURL, &version.Homepage, &version.Documentation,
			&yanked, &adminYanked, &archiveYanked, &mirrored, &version.CreatedAt,
		); err != nil {
			_ = versionRows.Close()
			return nil, fmt.Errorf("scan Cargo version: %w", err)
		}
		version.Yanked = yanked != 0
		version.AdminYanked = adminYanked != 0
		version.ArchiveYanked = archiveYanked != 0
		version.Mirrored = mirrored != 0
		versions = append(versions, version)
	}
	if err := versionRows.Err(); err != nil {
		_ = versionRows.Close()
		return nil, fmt.Errorf("iterate Cargo versions: %w", err)
	}
	if err := versionRows.Close(); err != nil {
		return nil, fmt.Errorf("close Cargo versions: %w", err)
	}

	memberRows, err := s.db.Query(`SELECT m.user_id, COALESCE(p.username, m.username), m.permission_level, m.added_at
		FROM cargo_members m LEFT JOIN user_profiles p ON p.user_id = m.user_id
		WHERE m.repository = ? AND m.normalized_name = ? ORDER BY m.permission_level DESC, COALESCE(p.username, m.username)`,
		pkg.Repository, pkg.NormalizedName)
	if err != nil {
		return nil, fmt.Errorf("list Cargo members: %w", err)
	}
	members := make([]*core.CargoMember, 0)
	for memberRows.Next() {
		member := &core.CargoMember{}
		if err := memberRows.Scan(&member.UserID, &member.Username, &member.Level, &member.AddedAt); err != nil {
			_ = memberRows.Close()
			return nil, fmt.Errorf("scan Cargo member: %w", err)
		}
		members = append(members, member)
	}
	if err := memberRows.Err(); err != nil {
		_ = memberRows.Close()
		return nil, fmt.Errorf("iterate Cargo members: %w", err)
	}
	if err := memberRows.Close(); err != nil {
		return nil, fmt.Errorf("close Cargo members: %w", err)
	}
	return &core.CargoPackageDetails{Package: pkg, Versions: versions, Members: members}, nil
}

// ListPackages enumerates packages within a repository, respecting membership or admin scope.
func (s *CargoStore) ListPackages(repository, username string, administrator bool) ([]*core.CargoPackage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeCargoKey(repository, "")
	username = sanitizeCargoUsername(username)
	userID, identityErr := s.db.userIDForUsername(username)
	if identityErr != nil && !errors.Is(identityErr, core.ErrUserProfileNotFound) {
		return nil, identityErr
	}
	query := `SELECT p.repository, p.normalized_name, p.package_name, p.description,
		p.repository_url, p.homepage, p.documentation, p.super_team_prefix,
		p.archived, p.admin_archived, p.mirrored, p.created_at, p.updated_at,
		COALESCE(m.permission_level, 0), CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END,
		COALESCE(stm.role_level, 0)
		FROM cargo_packages p LEFT JOIN cargo_members m ON m.repository = p.repository
		AND m.normalized_name = p.normalized_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE p.repository = ?`
	if !administrator {
		query += ` AND (m.user_id IS NOT NULL OR stm.user_id IS NOT NULL)`
	}
	query += ` ORDER BY p.normalized_name`
	rows, err := s.db.Query(query, userID, userID, repository)
	if err != nil {
		return nil, fmt.Errorf("list Cargo packages: %w", err)
	}
	defer rows.Close()
	packages := make([]*core.CargoPackage, 0)
	for rows.Next() {
		pkg := &core.CargoPackage{}
		var archived, adminArchived, mirrored, explicitLevel, explicitMember, superRole int
		if err := rows.Scan(
			&pkg.Repository, &pkg.NormalizedName, &pkg.Name, &pkg.Description,
			&pkg.RepositoryURL, &pkg.Homepage, &pkg.Documentation, &pkg.SuperTeamPrefix,
			&archived, &adminArchived, &mirrored, &pkg.CreatedAt, &pkg.UpdatedAt,
			&explicitLevel, &explicitMember, &superRole,
		); err != nil {
			return nil, fmt.Errorf("scan Cargo package list: %w", err)
		}
		pkg.Archived = archived != 0
		pkg.AdminArchived = adminArchived != 0
		pkg.Mirrored = mirrored != 0
		pkg.PermissionLevel, _ = effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superRole > 0)
		packages = append(packages, pkg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Cargo packages: %w", err)
	}
	return packages, nil
}

// SearchPackages searches packages matching a query pattern with visibility restrictions.
func (s *CargoStore) SearchPackages(repository, query, username string, moderator bool, limit, offset int) ([]*core.CargoPackage, int, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeCargoKey(repository, "")
	query = strings.ToLower(SanitizeInputString(strings.TrimSpace(query), 128))
	query = strings.NewReplacer("%", "", "_", "").Replace(query)
	if limit < 1 || limit > 100 {
		limit = 10
	}
	if offset < 0 || offset > 1000000 {
		offset = 0
	}
	pattern := "%" + query + "%"
	where := `repository = ? AND archived = 0 AND (normalized_name LIKE ? OR LOWER(description) LIKE ?)`
	args := []any{repository, pattern, pattern}
	userID := ""
	if username != "" && !strings.EqualFold(username, "guest") {
		var err error
		userID, err = s.db.userIDForUsername(username)
		if err != nil && !errors.Is(err, core.ErrUserProfileNotFound) {
			return nil, 0, err
		}
	}
	if !moderator {
		where += ` AND (NOT EXISTS (SELECT 1 FROM ` + resourceLocksQuery("cargo") + ` l WHERE l.format = 'cargo'
			AND l.repository = cargo_packages.repository AND l.resource_name = cargo_packages.normalized_name
			AND l.version = '' AND l.mode = 'read')
			OR EXISTS (SELECT 1 FROM cargo_members m WHERE m.repository = cargo_packages.repository
			AND m.normalized_name = cargo_packages.normalized_name AND m.user_id = ?)
			OR EXISTS (SELECT 1 FROM super_team_members m WHERE m.team_prefix = cargo_packages.super_team_prefix
			AND m.user_id = ?))`
		args = append(args, userID, userID)
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM cargo_packages WHERE `+where,
		args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count Cargo search results: %w", err)
	}
	rows, err := s.db.Query(`SELECT `+cargoPackageColumns+` FROM cargo_packages WHERE `+where+
		` ORDER BY CASE WHEN normalized_name = ? THEN 0 ELSE 1 END, normalized_name LIMIT ? OFFSET ?`,
		append(args, query, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("search Cargo packages: %w", err)
	}
	packages := make([]*core.CargoPackage, 0, limit)
	for rows.Next() {
		pkg, err := scanCargoPackage(rows, false)
		if err != nil {
			_ = rows.Close()
			return nil, 0, fmt.Errorf("scan Cargo search result: %w", err)
		}
		packages = append(packages, pkg)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, 0, fmt.Errorf("iterate Cargo search results: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, 0, fmt.Errorf("close Cargo search results: %w", err)
	}
	if len(packages) == 0 {
		return packages, total, nil
	}

	arguments := make([]any, 0, len(packages)+1)
	arguments = append(arguments, repository)
	placeholders := make([]string, 0, len(packages))
	packagesByName := make(map[string]*core.CargoPackage, len(packages))
	for _, pkg := range packages {
		placeholders = append(placeholders, "?")
		arguments = append(arguments, pkg.NormalizedName)
		packagesByName[pkg.NormalizedName] = pkg
	}
	versionQuery := `SELECT v.normalized_name, v.version FROM cargo_versions v
		JOIN cargo_packages p ON p.repository = v.repository AND p.normalized_name = v.normalized_name
		WHERE v.repository = ? AND v.yanked = 0 AND v.normalized_name IN (` + strings.Join(placeholders, ",") + `)`
	if !moderator && s.db.ClickHouse != nil {
		versionQuery = `SELECT v.normalized_name, v.version FROM cargo_versions v
			JOIN cargo_packages p ON p.repository = v.repository AND p.normalized_name = v.normalized_name
			LEFT JOIN ` + resourceLocksQuery("cargo") + ` l ON l.format = 'cargo'
				AND l.repository = v.repository AND l.resource_name = v.normalized_name
				AND LOWER(l.version) = LOWER(v.version) AND l.mode = 'read'
			LEFT JOIN cargo_members m ON m.repository = v.repository AND m.normalized_name = v.normalized_name AND m.user_id = ?
			LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
			WHERE v.repository = ? AND v.yanked = 0 AND v.normalized_name IN (` + strings.Join(placeholders, ",") + `)
			AND (l.id IS NULL OR m.user_id IS NOT NULL OR stm.user_id IS NOT NULL)`
		arguments = append([]any{userID, userID}, arguments...)
	} else if !moderator {
		versionQuery += ` AND (NOT EXISTS (SELECT 1 FROM ` + resourceLocksQuery("cargo") + ` l WHERE l.format = 'cargo'
			AND l.repository = v.repository AND l.resource_name = v.normalized_name
			AND ` + resourceLockVersionColumn("cargo", "l.version") + ` = ` + resourceLockVersionColumn("cargo", "v.version") + ` AND l.mode = 'read')
			OR EXISTS (SELECT 1 FROM cargo_members m WHERE m.repository = v.repository
			AND m.normalized_name = v.normalized_name AND m.user_id = ?)
			OR EXISTS (SELECT 1 FROM super_team_members m WHERE m.team_prefix = p.super_team_prefix AND m.user_id = ?))`
		arguments = append(arguments, userID, userID)
	}
	versionRows, err := s.db.Query(versionQuery, arguments...)
	if err != nil {
		return nil, 0, fmt.Errorf("list Cargo search versions: %w", err)
	}
	for versionRows.Next() {
		var normalizedName, version string
		if err := versionRows.Scan(&normalizedName, &version); err != nil {
			_ = versionRows.Close()
			return nil, 0, fmt.Errorf("scan Cargo search version: %w", err)
		}
		pkg := packagesByName[normalizedName]
		candidate := "v" + version
		if pkg != nil && semver.IsValid(candidate) &&
			(pkg.MaxVersion == "" || semver.Compare(candidate, "v"+pkg.MaxVersion) > 0) {
			pkg.MaxVersion = version
		}
	}
	if err := versionRows.Err(); err != nil {
		_ = versionRows.Close()
		return nil, 0, fmt.Errorf("iterate Cargo search versions: %w", err)
	}
	if err := versionRows.Close(); err != nil {
		return nil, 0, fmt.Errorf("close Cargo search versions: %w", err)
	}
	return packages, total, nil
}

// SetPackageArchived marks or unmarks a package as archived.
func (s *CargoStore) SetPackageArchived(repository, normalizedName string, archived, administrator bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo package archive update: %w", err)
	}
	defer tx.Rollback()
	var adminArchived int
	if err := tx.QueryRow(`SELECT admin_archived FROM cargo_packages WHERE repository = ? AND normalized_name = ?`,
		repository, normalizedName).Scan(&adminArchived); errors.Is(err, sql.ErrNoRows) {
		return core.ErrCargoPackageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect Cargo package archive state: %w", err)
	}
	if !archived && adminArchived != 0 && !administrator {
		return core.ErrCargoAdminArchived
	}
	if archived {
		if _, err := tx.Exec(`UPDATE cargo_versions SET archive_yanked = CASE WHEN yanked = 0 THEN 1 ELSE archive_yanked END, yanked = 1
			WHERE repository = ? AND normalized_name = ?`, repository, normalizedName); err != nil {
			return fmt.Errorf("archive Cargo package versions: %w", err)
		}
		if administrator {
			adminArchived = 1
		}
	} else {
		if _, err := tx.Exec(`UPDATE cargo_versions SET yanked = CASE
			WHEN archive_yanked = 1 AND admin_yanked = 0 THEN 0 ELSE yanked END, archive_yanked = 0
			WHERE repository = ? AND normalized_name = ?`, repository, normalizedName); err != nil {
			return fmt.Errorf("restore Cargo package versions: %w", err)
		}
		if administrator {
			adminArchived = 0
		}
	}
	if _, err := tx.Exec(`UPDATE cargo_packages SET archived = ?, admin_archived = ?
		WHERE repository = ? AND normalized_name = ?`,
		boolInt(archived), adminArchived, repository, normalizedName); err != nil {
		return fmt.Errorf("update Cargo package archive state: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo package archive update: %w", err)
	}
	return nil
}

// DeletePackage completely removes a package, its versions, and its members.
func (s *CargoStore) DeletePackage(repository, normalizedName string, actedAt int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo package deletion: %w", err)
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM cargo_packages WHERE repository = ? AND normalized_name = ?`,
		repository, normalizedName).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return core.ErrCargoPackageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect Cargo package deletion: %w", err)
	}
	if err := cancelCargoInvitations(tx, `repository = ? AND normalized_name = ?`, []any{repository, normalizedName}, actedAt); err != nil {
		return err
	}
	for _, table := range []string{"cargo_versions", "cargo_members", "cargo_packages"} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE repository = ? AND normalized_name = ?`, repository, normalizedName); err != nil {
			return fmt.Errorf("delete Cargo package from %s: %w", table, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo package deletion: %w", err)
	}
	return nil
}

// DeleteRepository removes all Cargo packages, versions, members, and invitations for a repository.
func (s *CargoStore) DeleteRepository(repository string, actedAt int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeCargoKey(repository, "")
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo repository cleanup: %w", err)
	}
	defer tx.Rollback()
	if err := cancelCargoInvitations(tx, `repository = ?`, []any{repository}, actedAt); err != nil {
		return err
	}
	for _, table := range []string{"cargo_versions", "cargo_members", "cargo_packages"} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE repository = ?`, repository); err != nil {
			return fmt.Errorf("clean Cargo repository from %s: %w", table, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo repository cleanup: %w", err)
	}
	return nil
}
