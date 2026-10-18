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
	"time"

	"renop/internal/config"
	"renop/internal/core"
)

// RecordPublication creates or updates a Cargo package and inserts a new package version.
func (s *CargoStore) RecordPublication(pkg *core.CargoPackage, version *core.CargoVersion, username string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if pkg == nil || version == nil {
		return errors.New("cargo publication metadata is missing")
	}
	repository, normalizedName := sanitizeCargoKey(pkg.Repository, pkg.NormalizedName)
	username = sanitizeCargoUsername(username)
	packageName := SanitizeInputString(strings.TrimSpace(pkg.Name), 64)
	description := SanitizeInputString(strings.TrimSpace(pkg.Description), 4000)
	readme := sanitizePackageReadme(pkg.Readme)
	versionName := SanitizeInputString(strings.TrimSpace(version.Version), 128)
	if repository == "" || normalizedName == "" || username == "" || packageName == "" || versionName == "" {
		return errors.New("cargo publication metadata is invalid")
	}
	userID, err := s.db.ensureUserProfile(username)
	if err != nil {
		return core.ErrCargoPermissionDenied
	}
	repoURL := SanitizeInputString(strings.TrimSpace(pkg.RepositoryURL), 1024)
	homepageURL := SanitizeInputString(strings.TrimSpace(pkg.Homepage), 1024)
	docURL := SanitizeInputString(strings.TrimSpace(pkg.Documentation), 1024)
	license := SanitizeInputString(strings.TrimSpace(version.License), 255)
	rustVersion := SanitizeInputString(strings.TrimSpace(version.RustVersion), 64)
	checksum := SanitizeInputString(strings.TrimSpace(version.Checksum), 64)
	vRepoURL := SanitizeInputString(strings.TrimSpace(version.RepositoryURL), 1024)
	vHomepageURL := SanitizeInputString(strings.TrimSpace(version.Homepage), 1024)
	vDocURL := SanitizeInputString(strings.TrimSpace(version.Documentation), 1024)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo publication: %w", err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, userID); err != nil {
		return err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, core.ResourceLockTarget{Format: config.RepositoryFormatCargo,
		Repository: repository, Name: normalizedName, Version: versionName}, false); err != nil {
		return err
	}

	var storedName string
	var archived int
	err = tx.QueryRow(`SELECT package_name, archived FROM cargo_packages
		WHERE repository = ? AND normalized_name = ?`, repository, normalizedName).Scan(&storedName, &archived)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err = tx.Exec(`INSERT INTO cargo_packages
			(repository, normalized_name, package_name, description, readme, repository_url, homepage, documentation, archived, admin_archived, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?)`,
			repository, normalizedName, packageName, description, readme, repoURL, homepageURL, docURL, pkg.CreatedAt, pkg.UpdatedAt); err != nil {
			return fmt.Errorf("create Cargo package: %w", err)
		}
		if _, err = tx.Exec(`INSERT INTO cargo_members
			(repository, normalized_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
			repository, normalizedName, username, userID, core.CargoPermissionFull, pkg.CreatedAt); err != nil {
			return fmt.Errorf("create Cargo package owner: %w", err)
		}
	case err != nil:
		return fmt.Errorf("inspect Cargo package: %w", err)
	default:
		if archived != 0 {
			return core.ErrCargoPackageArchived
		}
		if storedName != packageName {
			return errors.New("cargo crate name collides with an existing package")
		}
		level, member, permissionErr := cargoEffectivePermission(
			tx.QueryRow, repository, normalizedName, userID)
		if permissionErr != nil {
			return permissionErr
		}
		if !member || level < core.CargoPermissionPublish {
			return core.ErrCargoPermissionDenied
		}
	}

	var duplicate int
	err = tx.QueryRow(`SELECT 1 FROM cargo_versions WHERE repository = ? AND normalized_name = ? AND version = ?`,
		repository, normalizedName, versionName).Scan(&duplicate)
	if err == nil {
		return core.ErrCargoVersionExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect Cargo version: %w", err)
	}
	if _, err = tx.Exec(`INSERT INTO cargo_versions
		(repository, normalized_name, version, description, publisher, size, checksum, rust_version, license, repository_url, homepage, documentation, yanked, admin_yanked, archive_yanked, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, 0, ?)`,
		repository, normalizedName, versionName, description, username, version.Size, checksum, rustVersion, license, vRepoURL, vHomepageURL, vDocURL, version.CreatedAt); err != nil {
		return fmt.Errorf("record Cargo version: %w", err)
	}
	if _, err = tx.Exec(`UPDATE cargo_packages SET description = ?, readme = ?,
		repository_url = CASE WHEN ? != '' THEN ? ELSE repository_url END,
		homepage = CASE WHEN ? != '' THEN ? ELSE homepage END,
		documentation = CASE WHEN ? != '' THEN ? ELSE documentation END,
		updated_at = ?
		WHERE repository = ? AND normalized_name = ?`,
		description, readme, repoURL, repoURL, homepageURL, homepageURL, docURL, docURL, pkg.UpdatedAt, repository, normalizedName); err != nil {
		return fmt.Errorf("update Cargo package: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo publication: %w", err)
	}
	return nil
}

// RollbackPublicationReview removes metadata inserted before a failed review decision.
func (s *CargoStore) RollbackPublicationReview(repository, normalizedName, version string,
	previous *core.CargoPackage,
) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	if repository == "" || normalizedName == "" || version == "" ||
		previous != nil && (previous.Repository != repository || previous.NormalizedName != normalizedName) {
		return core.ErrReviewInvalidRequest
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo review rollback: %w", err)
	}
	defer tx.Rollback()
	result, err := tx.Exec(`DELETE FROM cargo_versions WHERE repository = ? AND normalized_name = ? AND version = ?`,
		repository, normalizedName, version)
	if err != nil {
		return fmt.Errorf("delete reviewed Cargo version: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count reviewed Cargo version rollback: %w", err)
	}
	if changed != 1 {
		return core.ErrCargoVersionNotFound
	}
	if previous == nil {
		var remaining int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM cargo_versions WHERE repository = ? AND normalized_name = ?`,
			repository, normalizedName).Scan(&remaining); err != nil {
			return fmt.Errorf("count Cargo versions after review rollback: %w", err)
		}
		if remaining != 0 {
			return core.ErrReviewResourceConflict
		}
		if _, err := tx.Exec(`DELETE FROM cargo_members WHERE repository = ? AND normalized_name = ?`,
			repository, normalizedName); err != nil {
			return fmt.Errorf("delete reviewed Cargo owner: %w", err)
		}
		if _, err := tx.Exec(`DELETE FROM cargo_packages WHERE repository = ? AND normalized_name = ?`,
			repository, normalizedName); err != nil {
			return fmt.Errorf("delete reviewed Cargo package: %w", err)
		}
	} else if _, err := tx.Exec(`UPDATE cargo_packages SET package_name = ?, description = ?, readme = ?,
		repository_url = ?, homepage = ?, documentation = ?, archived = ?, admin_archived = ?, mirrored = ?,
		super_team_prefix = ?, created_at = ?, updated_at = ? WHERE repository = ? AND normalized_name = ?`,
		previous.Name, previous.Description, previous.Readme, previous.RepositoryURL, previous.Homepage,
		previous.Documentation, boolInt(previous.Archived), boolInt(previous.AdminArchived), boolInt(previous.Mirrored),
		previous.SuperTeamPrefix, previous.CreatedAt, previous.UpdatedAt, repository, normalizedName); err != nil {
		return fmt.Errorf("restore Cargo package after review: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo review rollback: %w", err)
	}
	return nil
}

// RecordMirrorPublication records a crate version fetched from an upstream mirror without creating a local owner.
func (s *CargoStore) RecordMirrorPublication(pkg *core.CargoPackage, version *core.CargoVersion) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if pkg == nil || version == nil {
		return errors.New("mirrored Cargo metadata is missing")
	}
	repository, normalizedName := sanitizeCargoKey(pkg.Repository, pkg.NormalizedName)
	packageName := SanitizeInputString(strings.TrimSpace(pkg.Name), 64)
	versionName := SanitizeInputString(strings.TrimSpace(version.Version), 128)
	description := SanitizeInputString(strings.TrimSpace(pkg.Description), 4000)
	readme := sanitizePackageReadme(pkg.Readme)
	createdAt := pkg.CreatedAt
	if createdAt <= 0 {
		createdAt = time.Now().UnixMilli()
	}
	updatedAt := max(pkg.UpdatedAt, createdAt)
	if repository == "" || normalizedName == "" || packageName == "" || versionName == "" {
		return errors.New("mirrored Cargo metadata is invalid")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin mirrored Cargo publication: %w", err)
	}
	defer tx.Rollback()
	var storedName string
	err = tx.QueryRow(`SELECT package_name FROM cargo_packages WHERE repository = ? AND normalized_name = ?`,
		repository, normalizedName).Scan(&storedName)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(`INSERT INTO cargo_packages
			(repository, normalized_name, package_name, description, readme, repository_url, homepage, documentation,
			archived, admin_archived, mirrored, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, '', '', '', 0, 0, 1, ?, ?)`,
			repository, normalizedName, packageName, description, readme, createdAt, updatedAt); err != nil {
			return fmt.Errorf("create mirrored Cargo package: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("inspect mirrored Cargo package: %w", err)
	} else {
		if storedName != packageName {
			return errors.New("mirrored Cargo crate name collides with an existing package")
		}
		if _, err := tx.Exec(`UPDATE cargo_packages SET mirrored = 1,
			description = CASE WHEN description = '' AND ? != '' THEN ? ELSE description END,
			readme = CASE WHEN COALESCE(readme, '') = '' AND ? != '' THEN ? ELSE readme END,
			updated_at = CASE WHEN ? > updated_at THEN ? ELSE updated_at END
			WHERE repository = ? AND normalized_name = ?`, description, description, readme, readme, updatedAt, updatedAt,
			repository, normalizedName); err != nil {
			return fmt.Errorf("update mirrored Cargo package: %w", err)
		}
	}
	var exists int
	err = tx.QueryRow(`SELECT 1 FROM cargo_versions WHERE repository = ? AND normalized_name = ? AND version = ?`,
		repository, normalizedName, versionName).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		versionCreatedAt := version.CreatedAt
		if versionCreatedAt <= 0 {
			versionCreatedAt = createdAt
		}
		if _, err := tx.Exec(`INSERT INTO cargo_versions
			(repository, normalized_name, version, description, publisher, size, checksum, rust_version, license,
			repository_url, homepage, documentation, yanked, admin_yanked, archive_yanked, mirrored, created_at)
			VALUES (?, ?, ?, ?, '', ?, '', '', '', '', '', '', 0, 0, 0, 1, ?)`, repository,
			normalizedName, versionName, description, max(version.Size, 0), versionCreatedAt); err != nil {
			return fmt.Errorf("record mirrored Cargo version: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("inspect mirrored Cargo version: %w", err)
	} else if _, err := tx.Exec(`UPDATE cargo_versions SET mirrored = 1,
		size = CASE WHEN ? > size THEN ? ELSE size END
		WHERE repository = ? AND normalized_name = ? AND version = ?`,
		version.Size, version.Size, repository, normalizedName, versionName); err != nil {
		return fmt.Errorf("update mirrored Cargo version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit mirrored Cargo publication: %w", err)
	}
	return nil
}

// SetVersionYanked updates the yanked status of a specific package version.
func (s *CargoStore) SetVersionYanked(repository, normalizedName, version string, yanked, administrator bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo yank update: %w", err)
	}
	defer tx.Rollback()
	var packageArchived, adminYanked int
	err = tx.QueryRow(`SELECT p.archived, v.admin_yanked FROM cargo_packages p JOIN cargo_versions v
		ON v.repository = p.repository AND v.normalized_name = p.normalized_name
		WHERE p.repository = ? AND p.normalized_name = ? AND v.version = ?`,
		repository, normalizedName, version).Scan(&packageArchived, &adminYanked)
	if errors.Is(err, sql.ErrNoRows) {
		return core.ErrCargoVersionNotFound
	}
	if err != nil {
		return fmt.Errorf("inspect Cargo yank state: %w", err)
	}
	if !yanked && packageArchived != 0 {
		return core.ErrCargoPackageArchived
	}
	if !yanked && adminYanked != 0 && !administrator {
		return core.ErrCargoAdminYanked
	}
	adminValue := adminYanked
	if administrator {
		if yanked {
			adminValue = 1
		} else {
			adminValue = 0
		}
	}
	if _, err := tx.Exec(`UPDATE cargo_versions SET yanked = ?, admin_yanked = ?
		WHERE repository = ? AND normalized_name = ? AND version = ?`,
		boolInt(yanked), adminValue, repository, normalizedName, version); err != nil {
		return fmt.Errorf("update Cargo yank state: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo yank update: %w", err)
	}
	return nil
}

// DeleteVersion deletes a specific version from a Cargo package.
func (s *CargoStore) DeleteVersion(repository, normalizedName, version string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo version deletion: %w", err)
	}
	defer tx.Rollback()
	result, err := tx.Exec(`DELETE FROM cargo_versions WHERE repository = ? AND normalized_name = ? AND version = ?`,
		repository, normalizedName, SanitizeInputString(strings.TrimSpace(version), 128))
	if err != nil {
		return fmt.Errorf("delete Cargo version: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted Cargo versions: %w", err)
	}
	if rows == 0 {
		return core.ErrCargoVersionNotFound
	}
	updateQuery := `UPDATE cargo_packages SET mirrored = CASE WHEN EXISTS (
		SELECT 1 FROM cargo_versions v WHERE v.repository = cargo_packages.repository
		AND v.normalized_name = cargo_packages.normalized_name AND v.mirrored = 1
	) THEN 1 ELSE 0 END WHERE repository = ? AND normalized_name = ?`
	updateArgs := []any{repository, normalizedName}
	if s.db.Dialect.Name() == "clickhouse" {
		var mirroredCount int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM cargo_versions WHERE repository = ? AND normalized_name = ?
			AND mirrored = 1`, repository, normalizedName).Scan(&mirroredCount); err != nil {
			return fmt.Errorf("count remaining mirrored Cargo versions: %w", err)
		}
		updateQuery = `UPDATE cargo_packages SET mirrored = ? WHERE repository = ? AND normalized_name = ?`
		updateArgs = []any{boolInt(mirroredCount > 0), repository, normalizedName}
	}
	if _, err := tx.Exec(updateQuery, updateArgs...); err != nil {
		return fmt.Errorf("update Cargo package mirror provenance: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo version deletion: %w", err)
	}
	return nil
}
