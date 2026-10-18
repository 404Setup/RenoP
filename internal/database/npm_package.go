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
	"slices"
	"strings"
	"time"

	"renop/internal/core"
)

// CreatePackage reserves a package and assigns its initial L4 owner.
func (s *NPMStore) CreatePackage(repository, packageName, owner string, private bool, createdAt int64) (*core.NPMPackage, error) {
	return s.createPackage(repository, packageName, owner, "", private, createdAt, false)
}

// CreatePackageForTeam reserves a package with an optional global-team binding.
func (s *NPMStore) CreatePackageForTeam(repository, packageName, owner, superTeamPrefix string,
	private bool, createdAt int64,
) (*core.NPMPackage, error) {
	return s.createPackage(repository, packageName, owner, superTeamPrefix, private, createdAt, true)
}

func (s *NPMStore) createPackage(repository, packageName, owner, superTeamPrefix string,
	private bool, createdAt int64, enforceNamespace bool,
) (*core.NPMPackage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	owner = sanitizeNPMUsername(owner)
	var err error
	superTeamPrefix, err = normalizeOptionalSuperTeamPrefix(superTeamPrefix)
	if err != nil {
		return nil, err
	}
	if enforceNamespace {
		requiredPrefix, scoped := core.NPMPackageSuperTeamPrefix(packageName)
		if strings.HasPrefix(packageName, "@") && !scoped {
			return nil, core.ErrSuperTeamBindingMismatch
		}
		if scoped && superTeamPrefix == "" {
			return nil, core.ErrSuperTeamBindingRequired
		}
		if scoped && requiredPrefix != superTeamPrefix {
			return nil, core.ErrSuperTeamBindingMismatch
		}
	}
	if repository == "" || packageName == "" || owner == "" || owner == "guest" || createdAt <= 0 {
		return nil, core.ErrNPMPermissionDenied
	}
	ownerID, err := s.db.ensureUserProfile(owner)
	if err != nil {
		return nil, core.ErrNPMPermissionDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin npm package creation: %w", err)
	}
	defer tx.Rollback()
	pkg, err := createNPMPackageTx(
		tx, repository, packageName, owner, ownerID, superTeamPrefix, private, createdAt,
		core.SuperTeamRoleManage)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit npm package creation: %w", err)
	}
	return pkg, nil
}

func createNPMPackageTx(tx *Tx, repository, packageName, owner, ownerID, superTeamPrefix string,
	private bool, createdAt int64, requiredTeamRole int,
) (*core.NPMPackage, error) {
	if tx == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	if err := lockAccountLoginMethodsTx(tx, ownerID); err != nil {
		return nil, err
	}
	if err := requireSuperTeamRoleTx(tx, superTeamPrefix, ownerID, requiredTeamRole); err != nil {
		return nil, err
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM npm_packages WHERE repository = ? AND package_name = ?`,
		repository, packageName).Scan(&exists); err == nil {
		return nil, core.ErrNPMPackageExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("inspect npm package creation: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO npm_packages
		(repository, package_name, description, publisher, latest_version, super_team_prefix, private, archived,
		mirrored, publish_enabled, revision, created_at, updated_at)
		VALUES (?, ?, '', ?, '', ?, ?, 0, 0, 1, 1, ?, ?)`,
		repository, packageName, owner, superTeamPrefix, boolInt(private), createdAt, createdAt); err != nil {
		return nil, fmt.Errorf("create npm package: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO npm_members
		(repository, package_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
		repository, packageName, owner, ownerID, core.NPMPermissionOwner, createdAt); err != nil {
		return nil, fmt.Errorf("create npm package owner: %w", err)
	}
	return &core.NPMPackage{
		Repository: repository, Name: packageName, Publisher: owner, Private: private,
		SuperTeamPrefix: superTeamPrefix,
		PublishEnabled:  true, PermissionLevel: core.NPMPermissionOwner, Revision: 1,
		CreatedAt: createdAt, UpdatedAt: createdAt,
	}, nil
}

// GetPackage returns one package reservation or mirror record.
func (s *NPMStore) GetPackage(repository, packageName string) (*core.NPMPackage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	result, err := scanNPMPackage(s.db.QueryRow(
		`SELECT `+npmPackageColumns+` FROM npm_packages WHERE repository = ? AND package_name = ?`,
		repository, packageName,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get npm package: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM npm_versions
		WHERE repository = ? AND package_name = ? AND unpublished = 0`, repository, packageName).Scan(&result.VersionCount); err != nil {
		return nil, fmt.Errorf("count npm versions: %w", err)
	}
	if result.VersionCount > 0 && result.LatestVersion == "" {
		if err := s.db.QueryRow(`SELECT version FROM npm_versions WHERE repository = ? AND package_name = ?
			AND unpublished = 0 ORDER BY created_at DESC, version DESC LIMIT 1`, repository, packageName).
			Scan(&result.LatestVersion); err != nil {
			return nil, fmt.Errorf("resolve npm latest version: %w", err)
		}
	}
	return result, nil
}

// GetPackageAccess returns visibility, publication state, and exact membership.
func (s *NPMStore) GetPackageAccess(repository, packageName, username string) (
	exists, private, publishEnabled, member bool, level int, err error,
) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, false, false, false, 0, core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	username = sanitizeNPMUsername(username)
	userID := ""
	if username != "" && username != "guest" {
		userID, err = s.db.userIDForUsername(username)
		if errors.Is(err, core.ErrUserProfileNotFound) {
			err = nil
			userID = ""
		}
		if err != nil {
			return false, false, false, false, 0, err
		}
	}
	var privateValue, publishEnabledValue, explicitLevel, explicitMember, superRole, superMember int
	err = s.db.QueryRow(`SELECT p.private, p.publish_enabled, COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM npm_packages p LEFT JOIN npm_members m ON m.repository = p.repository
		AND m.package_name = p.package_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE p.repository = ? AND p.package_name = ?`, userID, userID, repository, packageName).Scan(
		&privateValue, &publishEnabledValue, &explicitLevel, &explicitMember, &superRole, &superMember)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, false, false, 0, nil
	}
	if err != nil {
		return false, false, false, false, 0, fmt.Errorf("inspect npm package access: %w", err)
	}
	level, member = effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
	return true, privateValue != 0, publishEnabledValue != 0, member, level, nil
}

// HasMembership reports whether an account belongs to any package in a repository.
func (s *NPMStore) HasMembership(repository, username string) (bool, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeNPMKey(repository, "")
	username = sanitizeNPMUsername(username)
	userID, err := s.db.userIDForUsername(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var exists int
	err = s.db.QueryRow(`SELECT 1 FROM npm_packages p
		LEFT JOIN npm_members m ON m.repository = p.repository AND m.package_name = p.package_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE p.repository = ? AND (m.user_id IS NOT NULL OR stm.user_id IS NOT NULL) LIMIT 1`,
		userID, userID, repository).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check npm membership: %w", err)
	}
	return true, nil
}

// ListPackages returns one bounded package catalog with private-package filtering.
func (s *NPMStore) ListPackages(repository, username string, administrator, moderator bool, limit, offset int) ([]*core.NPMPackage, int, error) {
	return s.queryPackages(repository, username, "", administrator, moderator, limit, offset)
}

// SearchPackages searches one bounded npm package catalog.
func (s *NPMStore) SearchPackages(repository, query, username string, administrator, moderator bool, limit, offset int) ([]*core.NPMPackage, int, error) {
	return s.queryPackages(repository, username, query, administrator, moderator, limit, offset)
}

func (s *NPMStore) queryPackages(repository, username, search string, administrator, moderator bool, limit, offset int) ([]*core.NPMPackage, int, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeNPMKey(repository, "")
	username = sanitizeNPMUsername(username)
	search = strings.ToLower(SanitizeInputString(strings.TrimSpace(search), 128))
	search = strings.NewReplacer("%", "", "_", "").Replace(search)
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 || offset > 1_000_000 {
		offset = 0
	}
	userID := ""
	if username != "" && username != "guest" {
		var err error
		userID, err = s.db.userIDForUsername(username)
		if err != nil && !errors.Is(err, core.ErrUserProfileNotFound) {
			return nil, 0, err
		}
	}
	where := `p.repository = ? AND p.archived = 0`
	args := []any{repository}
	if search != "" {
		where += ` AND (p.package_name LIKE ? OR LOWER(p.description) LIKE ?)`
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	if !administrator && !moderator {
		where += ` AND (p.private = 0 OR EXISTS (SELECT 1 FROM npm_members visible
			WHERE visible.repository = p.repository AND visible.package_name = p.package_name AND visible.user_id = ?)
			OR EXISTS (SELECT 1 FROM super_team_members visible_team
			WHERE visible_team.team_prefix = p.super_team_prefix AND visible_team.user_id = ?))`
		args = append(args, userID)
		args = append(args, userID)
	}
	if !moderator {
		where += ` AND (NOT EXISTS (SELECT 1 FROM ` + resourceLocksQuery("npm") + ` l WHERE l.format = 'npm'
			AND l.repository = p.repository AND l.resource_name = p.package_name AND l.version = '' AND l.mode = 'read')
			OR EXISTS (SELECT 1 FROM npm_members m WHERE m.repository = p.repository AND m.package_name = p.package_name AND m.user_id = ?)
			OR EXISTS (SELECT 1 FROM super_team_members m WHERE m.team_prefix = p.super_team_prefix AND m.user_id = ?))`
		args = append(args, userID, userID)
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM npm_packages p WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count npm packages: %w", err)
	}
	queryArgs := make([]any, 0, len(args)+5)
	queryArgs = append(queryArgs, userID, userID)
	queryArgs = append(queryArgs, args...)
	queryArgs = append(queryArgs, search, limit, offset)
	columns := npmPackageColumnsQualified
	if !moderator && s.db.ClickHouse == nil {
		columns = strings.Replace(columns, "p.latest_version", "CASE WHEN "+npmVersionVisibilitySQL("p", "p.latest_version")+" THEN p.latest_version ELSE '' END", 1)
	}
	rows, err := s.db.Query(`SELECT `+columns+`,
		COALESCE(own.permission_level, 0), CASE WHEN own.user_id IS NULL THEN 0 ELSE 1 END,
		COALESCE(stm.role_level, 0)
		FROM npm_packages p LEFT JOIN npm_members own ON own.repository = p.repository
			AND own.package_name = p.package_name AND own.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE `+where+`
		ORDER BY CASE WHEN p.package_name = ? THEN 0 ELSE 1 END, p.package_name LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list npm packages: %w", err)
	}
	packages := make([]*core.NPMPackage, 0, limit)
	for rows.Next() {
		pkg := &core.NPMPackage{}
		var privateValue, archived, mirrored, publishEnabled, explicitLevel, explicitMember, superRole int
		if err := rows.Scan(
			&pkg.Repository, &pkg.Name, &pkg.Description, &pkg.Publisher, &pkg.LatestVersion,
			&pkg.SuperTeamPrefix, &privateValue, &archived, &mirrored, &publishEnabled, &pkg.Revision,
			&pkg.CreatedAt, &pkg.UpdatedAt, &explicitLevel, &explicitMember, &superRole,
		); err != nil {
			_ = rows.Close()
			return nil, 0, fmt.Errorf("scan npm package: %w", err)
		}
		pkg.Private = privateValue != 0
		pkg.Archived = archived != 0
		pkg.Mirrored = mirrored != 0
		pkg.PublishEnabled = publishEnabled != 0
		pkg.PermissionLevel, _ = effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superRole > 0)
		packages = append(packages, pkg)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, 0, fmt.Errorf("iterate npm packages: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, 0, fmt.Errorf("close npm packages: %w", err)
	}
	if !moderator && s.db.ClickHouse != nil && len(packages) > 0 {
		targets := make([]core.ResourceLockTarget, len(packages))
		for index, pkg := range packages {
			targets[index] = core.ResourceLockTarget{Name: pkg.Name, Version: pkg.LatestVersion}
		}
		visible, err := s.db.ResourceMetadataVisibility("npm", repository, username, false, targets)
		if err != nil {
			return nil, 0, fmt.Errorf("filter npm latest version visibility: %w", err)
		}
		for index, pkg := range packages {
			if !visible[index] {
				pkg.LatestVersion = ""
			}
		}
	}
	if err := s.fillPackageVersions(repository, userID, moderator, packages); err != nil {
		return nil, 0, err
	}
	return packages, total, nil
}

// A bounded page query avoids nested correlated counts, which are not portable across drivers.
func (s *NPMStore) fillPackageVersions(repository, userID string, moderator bool, packages []*core.NPMPackage) error {
	byName := make(map[string]*core.NPMPackage, len(packages))
	for _, pkg := range packages {
		if pkg != nil {
			byName[pkg.Name] = pkg
		}
	}
	if len(byName) == 0 {
		return nil
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	slices.Sort(names)
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(names)), ",")
	args := make([]any, 0, len(names)+3)
	args = append(args, userID, userID, repository)
	for _, name := range names {
		args = append(args, name)
	}
	visible := "1 = 1"
	lockJoin := ""
	if !moderator {
		visible = npmVersionVisibilitySQL("v", "v.version")
		if s.db.ClickHouse != nil {
			lockJoin = ` LEFT JOIN (SELECT DISTINCT repository, resource_name, LOWER(version) AS version
				FROM resource_locks WHERE format = 'npm' AND mode = 'read') version_lock
				ON version_lock.repository = v.repository AND version_lock.resource_name = v.package_name
				AND version_lock.version = LOWER(v.version)`
			visible = `(own.user_id IS NOT NULL OR stm.user_id IS NOT NULL OR version_lock.repository IS NULL)`
		}
	}
	rows, err := s.db.Query(`SELECT package_name, version, version_count FROM (
		SELECT v.package_name AS package_name, v.version AS version, COUNT(*) OVER (PARTITION BY v.package_name) AS version_count,
		ROW_NUMBER() OVER (
			PARTITION BY v.package_name ORDER BY v.created_at DESC, v.version DESC) AS version_rank
		FROM npm_versions v JOIN npm_packages p ON p.repository = v.repository AND p.package_name = v.package_name
		LEFT JOIN npm_members own ON own.repository = p.repository AND own.package_name = p.package_name AND own.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?`+lockJoin+`
		WHERE v.repository = ? AND v.unpublished = 0 AND v.package_name IN (`+
		placeholders+`) AND `+visible+`) ranked WHERE version_rank = 1`, args...)
	if err != nil {
		return fmt.Errorf("list npm latest-version fallbacks: %w", err)
	}
	for rows.Next() {
		var packageName, version string
		var count int
		if err := rows.Scan(&packageName, &version, &count); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan npm latest-version fallback: %w", err)
		}
		if pkg := byName[packageName]; pkg != nil {
			pkg.VersionCount = count
			if pkg.LatestVersion == "" {
				pkg.LatestVersion = version
			}
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate npm latest-version fallbacks: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close npm latest-version fallbacks: %w", err)
	}
	return nil
}

// GetPackageDetails returns versions, tags, and team metadata for one package.
func (s *NPMStore) GetPackageDetails(repository, packageName, username string) (*core.NPMPackageDetails, error) {
	pkg, err := s.GetPackage(repository, packageName)
	if err != nil || pkg == nil {
		return nil, err
	}
	username = sanitizeNPMUsername(username)
	member := false
	if username != "" && username != "guest" {
		userID, identityErr := s.db.userIDForUsername(username)
		if identityErr != nil && !errors.Is(identityErr, core.ErrUserProfileNotFound) {
			return nil, identityErr
		}
		if userID != "" {
			var explicitLevel, explicitMember, superRole, superMember int
			permissionErr := s.db.QueryRow(`SELECT COALESCE(m.permission_level, 0),
				CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
				CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
				FROM npm_packages p LEFT JOIN npm_members m ON m.repository = p.repository
				AND m.package_name = p.package_name AND m.user_id = ?
				LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
				WHERE p.repository = ? AND p.package_name = ?`, userID, userID, pkg.Repository, pkg.Name).Scan(
				&explicitLevel, &explicitMember, &superRole, &superMember)
			if permissionErr != nil {
				return nil, fmt.Errorf("get npm package permission: %w", permissionErr)
			}
			pkg.PermissionLevel, member = effectiveBoundPermission(
				explicitLevel, explicitMember != 0, superRole, superMember != 0)
		}
	}
	versionRows, err := s.db.Query(`SELECT version, manifest_json, publisher, tarball_path, pnpr_path, shasum,
		integrity, size, tar_shasum, tar_integrity, tar_size, zst_size, pnpr_ready, signed,
		upstream_tarball, upstream_is_pnpr, deprecated, unpublished, mirrored, created_at FROM npm_versions
		WHERE repository = ? AND package_name = ? ORDER BY created_at DESC, version DESC`, pkg.Repository, pkg.Name)
	if err != nil {
		return nil, fmt.Errorf("list npm versions: %w", err)
	}
	versions := make([]*core.NPMVersion, 0)
	for versionRows.Next() {
		version := &core.NPMVersion{Repository: pkg.Repository, Package: pkg.Name}
		var unpublished, mirrored, pnprReady, signed, upstreamIsPNPR int
		if err := versionRows.Scan(&version.Version, &version.ManifestJSON, &version.Publisher,
			&version.TarballPath, &version.PNPRPath, &version.Shasum, &version.Integrity, &version.Size,
			&version.TarShasum, &version.TarIntegrity, &version.TarSize, &version.ZstSize,
			&pnprReady, &signed, &version.UpstreamTarball, &upstreamIsPNPR,
			&version.Deprecated, &unpublished, &mirrored, &version.CreatedAt); err != nil {
			_ = versionRows.Close()
			return nil, fmt.Errorf("scan npm version: %w", err)
		}
		version.PNPRReady = pnprReady != 0
		version.Signed = signed != 0
		version.UpstreamIsPNPR = upstreamIsPNPR != 0
		version.Unpublished = unpublished != 0
		version.Mirrored = mirrored != 0
		versions = append(versions, version)
	}
	if err := versionRows.Err(); err != nil {
		_ = versionRows.Close()
		return nil, fmt.Errorf("iterate npm versions: %w", err)
	}
	if err := versionRows.Close(); err != nil {
		return nil, fmt.Errorf("close npm versions: %w", err)
	}
	tags := make(map[string]string)
	tagRows, err := s.db.Query(`SELECT tag, version FROM npm_dist_tags
		WHERE repository = ? AND package_name = ? ORDER BY tag`, pkg.Repository, pkg.Name)
	if err != nil {
		return nil, fmt.Errorf("list npm dist-tags: %w", err)
	}
	for tagRows.Next() {
		var tag, version string
		if err := tagRows.Scan(&tag, &version); err != nil {
			_ = tagRows.Close()
			return nil, fmt.Errorf("scan npm dist-tag: %w", err)
		}
		tags[tag] = version
	}
	if err := tagRows.Err(); err != nil {
		_ = tagRows.Close()
		return nil, fmt.Errorf("iterate npm dist-tags: %w", err)
	}
	if err := tagRows.Close(); err != nil {
		return nil, fmt.Errorf("close npm dist-tags: %w", err)
	}
	members, err := s.ListMembers(pkg.Repository, pkg.Name)
	if err != nil {
		return nil, err
	}
	return &core.NPMPackageDetails{
		Package: pkg, Versions: versions, DistTags: tags, Members: members,
		MemberCount: len(members), Member: member,
	}, nil
}

// UpdatePackageDescription changes user-visible package metadata.
func (s *NPMStore) UpdatePackageDescription(repository, packageName, description, actor string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	description = SanitizeInputString(strings.TrimSpace(description), 4000)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm package description update: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionLifecycle); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET description = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, description, time.Now().UnixMilli(), repository, packageName); err != nil {
		return fmt.Errorf("update npm package description: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm package description update: %w", err)
	}
	return nil
}

// SetPackagePrivate changes scoped-package visibility after an L4 check.
func (s *NPMStore) SetPackagePrivate(repository, packageName, actor string, private bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm package visibility update: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionOwner); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET private = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, boolInt(private), time.Now().UnixMilli(), repository, packageName); err != nil {
		return fmt.Errorf("update npm package visibility: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm package visibility update: %w", err)
	}
	return nil
}

// SetPackageArchived changes package publication state after an L4 check.
func (s *NPMStore) SetPackageArchived(repository, packageName, actor string, archived bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm package archive update: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionOwner); err != nil {
		return err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, ""), true); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET archived = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, boolInt(archived), time.Now().UnixMilli(), repository, packageName); err != nil {
		return fmt.Errorf("update npm package archive state: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm package archive update: %w", err)
	}
	return nil
}

// DeletePackage tombstones every version and returns the tarballs to remove.
func (s *NPMStore) DeletePackage(repository, packageName, actor string, expectedRevision int64) ([]string, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin npm package deletion: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return nil, err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionOwner); err != nil {
		return nil, err
	}
	if err := requireNPMRevisionTx(tx, repository, packageName, expectedRevision); err != nil {
		return nil, err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, ""), true); err != nil {
		return nil, err
	}
	rows, err := tx.Query(`SELECT tarball_path, pnpr_path FROM npm_versions WHERE repository = ? AND package_name = ?
		AND unpublished = 0`, repository, packageName)
	if err != nil {
		return nil, fmt.Errorf("list npm package tarballs: %w", err)
	}
	paths := make([]string, 0)
	for rows.Next() {
		var path, pnprPath string
		if err := rows.Scan(&path, &pnprPath); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan npm package tarball: %w", err)
		}
		if path != "" {
			paths = append(paths, path)
		}
		if pnprPath != "" && pnprPath != path {
			paths = append(paths, pnprPath)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("iterate npm package tarballs: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close npm package tarballs: %w", err)
	}
	if _, err := tx.Exec(`UPDATE npm_versions SET unpublished = 1, pnpr_ready = 0 WHERE repository = ? AND package_name = ?`,
		repository, packageName); err != nil {
		return nil, fmt.Errorf("tombstone npm package versions: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM npm_dist_tags WHERE repository = ? AND package_name = ?`,
		repository, packageName); err != nil {
		return nil, fmt.Errorf("delete npm package dist-tags: %w", err)
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET archived = 1, publish_enabled = 0, latest_version = '',
		revision = revision + 1, updated_at = ? WHERE repository = ? AND package_name = ?`,
		time.Now().UnixMilli(), repository, packageName); err != nil {
		return nil, fmt.Errorf("tombstone npm package: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit npm package deletion: %w", err)
	}
	return paths, nil
}

// DeleteRepository removes npm metadata for one deleted repository.
func (s *NPMStore) DeleteRepository(repository string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeNPMKey(repository, "")
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm repository deletion: %w", err)
	}
	defer tx.Rollback()
	for _, table := range []string{"npm_invitations", "npm_members", "npm_dist_tags", "npm_versions", "npm_packages"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE repository = ?", repository); err != nil {
			return fmt.Errorf("delete npm repository metadata from %s: %w", table, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm repository deletion: %w", err)
	}
	return nil
}
