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

	"renop/internal/core"
)

func upsertNPMTag(tx *Tx, repository, packageName, tag, version string, updatedAt int64) error {
	tag = strings.ToLower(SanitizeInputString(strings.TrimSpace(tag), 128))
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	if tag == "" || version == "" {
		return errors.New("npm dist-tag is invalid")
	}
	result, err := tx.Exec(`UPDATE npm_dist_tags SET version = ?, updated_at = ?
		WHERE repository = ? AND package_name = ? AND tag = ?`,
		version, updatedAt, repository, packageName, tag)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed > 0 {
		return nil
	}
	_, err = tx.Exec(`INSERT INTO npm_dist_tags
		(repository, package_name, tag, version, updated_at) VALUES (?, ?, ?, ?, ?)`,
		repository, packageName, tag, version, updatedAt)
	return err
}

func npmTagVersionTx(tx *Tx, repository, packageName, tag string) (string, error) {
	var version string
	err := tx.QueryRow(`SELECT version FROM npm_dist_tags
		WHERE repository = ? AND package_name = ? AND tag = ?`, repository, packageName, tag).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return version, nil
}

// updateNPMVersionDeprecationTx distinguishes a missing version from MySQL's zero changed rows on a no-op.
func updateNPMVersionDeprecationTx(tx *Tx, repository, packageName, version, deprecated string) error {
	result, err := tx.Exec(`UPDATE npm_versions SET deprecated = ? WHERE repository = ?
		AND package_name = ? AND version = ? AND unpublished = 0`, deprecated, repository, packageName, version)
	if err != nil {
		return fmt.Errorf("update npm version deprecation: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect npm version deprecation: %w", err)
	}
	if changed == 0 {
		var exists int
		err := tx.QueryRow(`SELECT 1 FROM npm_versions WHERE repository = ? AND package_name = ? AND version = ? AND unpublished = 0`, repository, packageName, version).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return core.ErrNPMVersionNotFound
		}
		if err != nil {
			return fmt.Errorf("inspect npm version deprecation target: %w", err)
		}
	}
	return nil
}

// RecordPublication atomically records one immutable version and its dist-tags.
func (s *NPMStore) RecordPublication(pkg *core.NPMPackage, version *core.NPMVersion,
	tags map[string]string, username string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if pkg == nil || version == nil {
		return errors.New("npm publication metadata is missing")
	}
	repository, packageName := sanitizeNPMKey(pkg.Repository, pkg.Name)
	username = sanitizeNPMUsername(username)
	versionName := SanitizeInputString(strings.TrimSpace(version.Version), 128)
	if repository == "" || packageName == "" || username == "" || versionName == "" ||
		len(version.ManifestJSON) == 0 || len(version.ManifestJSON) > 4<<20 {
		return errors.New("npm publication metadata is invalid")
	}
	userID, err := s.db.userIDForUsername(username)
	if err != nil {
		return core.ErrNPMPermissionDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm publication: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, versionName), false); err != nil {
		return err
	}
	var archived, mirrored, publishEnabled int
	if err := tx.QueryRow(`SELECT archived, mirrored, publish_enabled FROM npm_packages
		WHERE repository = ? AND package_name = ?`, repository, packageName).Scan(
		&archived, &mirrored, &publishEnabled); err != nil {
		return fmt.Errorf("inspect npm publication package: %w", err)
	}
	if archived != 0 {
		return core.ErrNPMPackageArchived
	}
	if mirrored != 0 || publishEnabled == 0 {
		return core.ErrNPMPackageMirrored
	}
	level, member, permissionErr := npmEffectivePermissionTx(tx, repository, packageName, userID)
	if permissionErr != nil {
		return permissionErr
	}
	if !member || level < core.NPMPermissionPublish {
		return core.ErrNPMPermissionDenied
	}
	var existing int
	if err := tx.QueryRow(`SELECT 1 FROM npm_versions WHERE repository = ? AND package_name = ? AND version = ?`,
		repository, packageName, versionName).Scan(&existing); err == nil {
		return core.ErrNPMVersionExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect npm version: %w", err)
	}
	var versionCount int
	var manifestUnits int64
	if err := tx.QueryRow(`SELECT COUNT(*), COALESCE(SUM(LENGTH(manifest_json)), 0)
		FROM npm_versions WHERE repository = ? AND package_name = ?`, repository, packageName).Scan(
		&versionCount, &manifestUnits); err != nil {
		return fmt.Errorf("inspect npm package metadata limits: %w", err)
	}
	if versionCount >= maxNPMVersionsPerPackage ||
		manifestUnits+int64(len(version.ManifestJSON)) > maxNPMManifestUnits {
		return core.ErrNPMPackageLimit
	}
	if _, err := tx.Exec(`INSERT INTO npm_versions
		(repository, package_name, version, manifest_json, publisher, tarball_path, pnpr_path, shasum,
		integrity, size, tar_shasum, tar_integrity, tar_size, zst_size, pnpr_ready, signed,
		upstream_tarball, upstream_is_pnpr, deprecated, unpublished, mirrored, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?)`,
		repository, packageName, versionName,
		version.ManifestJSON, username,
		SanitizeInputString(version.TarballPath, 1024), SanitizeInputString(version.PNPRPath, 1024),
		strings.ToLower(SanitizeInputString(version.Shasum, 40)),
		SanitizeInputString(version.Integrity, 255), max(version.Size, 0),
		strings.ToLower(SanitizeInputString(version.TarShasum, 40)),
		SanitizeInputString(version.TarIntegrity, 255), max(version.TarSize, 0), max(version.ZstSize, 0),
		boolInt(version.PNPRReady), boolInt(version.Signed),
		SanitizeInputString(version.UpstreamTarball, 2048), boolInt(version.UpstreamIsPNPR),
		SanitizeInputString(version.Deprecated, 4000), version.CreatedAt); err != nil {
		return fmt.Errorf("insert npm version: %w", err)
	}
	for tag, tagVersion := range tags {
		if tagVersion != versionName {
			continue
		}
		if err := ensureNPMTagChangeTx(tx, repository, packageName, tag, tagVersion); err != nil {
			return err
		}
		if err := upsertNPMTag(tx, repository, packageName, tag, tagVersion, pkg.UpdatedAt); err != nil {
			return fmt.Errorf("set npm publication dist-tag: %w", err)
		}
	}
	latest, err := npmTagVersionTx(tx, repository, packageName, "latest")
	if err != nil {
		return fmt.Errorf("read npm latest dist-tag: %w", err)
	}
	if latest == "" {
		latest, err = latestNPMVersionTx(tx, repository, packageName)
		if err != nil {
			return fmt.Errorf("choose npm latest version: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET description = ?, publisher = ?, latest_version = ?,
		revision = revision + 1, updated_at = ? WHERE repository = ? AND package_name = ?`,
		SanitizeInputString(strings.TrimSpace(pkg.Description), 4000), username, latest,
		pkg.UpdatedAt, repository, packageName); err != nil {
		return fmt.Errorf("update npm package publication: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm publication: %w", err)
	}
	return nil
}

// RollbackPublicationReview removes metadata inserted before a failed review decision.
func (s *NPMStore) RollbackPublicationReview(repository, packageName, version string,
	previous *core.NPMPackage, previousTags map[string]string,
) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	if previous == nil || repository == "" || packageName == "" || version == "" ||
		previous.Repository != repository || previous.Name != packageName {
		return core.ErrReviewInvalidRequest
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm review rollback: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackageRow(tx, repository, packageName); err != nil {
		return err
	}
	result, err := tx.Exec(`DELETE FROM npm_versions WHERE repository = ? AND package_name = ? AND version = ?`,
		repository, packageName, version)
	if err != nil {
		return fmt.Errorf("delete reviewed npm version: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count reviewed npm version rollback: %w", err)
	}
	if changed != 1 {
		return core.ErrNPMVersionNotFound
	}
	if _, err := tx.Exec(`DELETE FROM npm_dist_tags WHERE repository = ? AND package_name = ? AND version = ?`,
		repository, packageName, version); err != nil {
		return fmt.Errorf("delete reviewed npm dist-tags: %w", err)
	}
	for tag, tagVersion := range previousTags {
		if err := upsertNPMTag(tx, repository, packageName, tag, tagVersion, previous.UpdatedAt); err != nil {
			return fmt.Errorf("restore npm dist-tag after review: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET description = ?, publisher = ?, latest_version = ?,
		revision = ?, updated_at = ? WHERE repository = ? AND package_name = ?`,
		previous.Description, previous.Publisher, previous.LatestVersion, previous.Revision,
		previous.UpdatedAt, repository, packageName); err != nil {
		return fmt.Errorf("restore npm package after review: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm review rollback: %w", err)
	}
	return nil
}

// RecordMirrorPublication upserts a pull-only public package from an upstream packument.
func (s *NPMStore) RecordMirrorPublication(pkg *core.NPMPackage, versions []*core.NPMVersion,
	tags map[string]string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if pkg == nil {
		return errors.New("npm mirror metadata is missing")
	}
	repository, packageName := sanitizeNPMKey(pkg.Repository, pkg.Name)
	if repository == "" || packageName == "" {
		return errors.New("npm mirror metadata is invalid")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm mirror publication: %w", err)
	}
	defer tx.Rollback()
	if err := ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, ""), true); err != nil {
		return err
	}
	var mirrored int
	err = tx.QueryRow(`SELECT mirrored FROM npm_packages WHERE repository = ? AND package_name = ?`,
		repository, packageName).Scan(&mirrored)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(`INSERT INTO npm_packages
			(repository, package_name, description, publisher, latest_version, private, archived,
			mirrored, publish_enabled, revision, created_at, updated_at)
			VALUES (?, ?, ?, 'mirror', ?, ?, 0, 1, 0, 1, ?, ?)`, repository, packageName,
			SanitizeInputString(strings.TrimSpace(pkg.Description), 4000),
			SanitizeInputString(pkg.LatestVersion, 128), boolInt(pkg.Private), pkg.CreatedAt, pkg.UpdatedAt); err != nil {
			return fmt.Errorf("create mirrored npm package: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("inspect mirrored npm package: %w", err)
	} else if mirrored == 0 {
		return core.ErrNPMPackageExists
	} else if _, err := tx.Exec(`UPDATE npm_packages SET description = ?, latest_version = ?, private = ?,
		revision = revision + 1, updated_at = ? WHERE repository = ? AND package_name = ?`,
		SanitizeInputString(strings.TrimSpace(pkg.Description), 4000),
		SanitizeInputString(pkg.LatestVersion, 128), boolInt(pkg.Private), pkg.UpdatedAt, repository, packageName); err != nil {
		return fmt.Errorf("refresh mirrored npm package: %w", err)
	}
	if _, err := tx.Exec(`UPDATE npm_versions SET unpublished = 1
		WHERE repository = ? AND package_name = ? AND mirrored = 1`, repository, packageName); err != nil {
		return fmt.Errorf("tombstone stale mirrored npm versions: %w", err)
	}
	for _, version := range versions {
		if version == nil {
			continue
		}
		versionName := SanitizeInputString(strings.TrimSpace(version.Version), 128)
		if versionName == "" || len(version.ManifestJSON) == 0 || len(version.ManifestJSON) > 4<<20 {
			continue
		}
		result, err := tx.Exec(`UPDATE npm_versions SET manifest_json = ?, tarball_path = ?,
			shasum = CASE WHEN ? != '' THEN ? ELSE shasum END,
			integrity = CASE WHEN ? != '' THEN ? ELSE integrity END,
			size = CASE WHEN ? > 0 THEN ? ELSE size END,
			tar_integrity = CASE WHEN ? != '' AND tar_integrity = '' THEN ? ELSE tar_integrity END,
			signed = CASE WHEN ? != 0 THEN 1 ELSE signed END,
			upstream_tarball = ?, upstream_is_pnpr = ?,
			deprecated = ?, unpublished = 0, mirrored = 1 WHERE repository = ? AND package_name = ?
			AND version = ? AND mirrored = 1`,
			version.ManifestJSON, SanitizeInputString(version.TarballPath, 1024),
			strings.ToLower(SanitizeInputString(version.Shasum, 40)), strings.ToLower(SanitizeInputString(version.Shasum, 40)),
			SanitizeInputString(version.Integrity, 255), SanitizeInputString(version.Integrity, 255),
			max(version.Size, 0), max(version.Size, 0),
			SanitizeInputString(version.TarIntegrity, 255), SanitizeInputString(version.TarIntegrity, 255),
			boolInt(version.Signed),
			SanitizeInputString(version.UpstreamTarball, 2048), boolInt(version.UpstreamIsPNPR),
			SanitizeInputString(version.Deprecated, 4000), repository, packageName, versionName)
		if err != nil {
			return fmt.Errorf("refresh mirrored npm version: %w", err)
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("inspect mirrored npm version refresh: %w", err)
		}
		if changed == 0 {
			if _, err := tx.Exec(`INSERT INTO npm_versions
				(repository, package_name, version, manifest_json, publisher, tarball_path, pnpr_path, shasum,
				integrity, size, tar_shasum, tar_integrity, tar_size, zst_size, pnpr_ready, signed,
				upstream_tarball, upstream_is_pnpr, deprecated, unpublished, mirrored, created_at)
				VALUES (?, ?, ?, ?, 'mirror', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 1, ?)`,
				repository, packageName, versionName, version.ManifestJSON,
				SanitizeInputString(version.TarballPath, 1024), SanitizeInputString(version.PNPRPath, 1024),
				strings.ToLower(SanitizeInputString(version.Shasum, 40)),
				SanitizeInputString(version.Integrity, 255), max(version.Size, 0),
				strings.ToLower(SanitizeInputString(version.TarShasum, 40)),
				SanitizeInputString(version.TarIntegrity, 255), max(version.TarSize, 0), max(version.ZstSize, 0),
				boolInt(version.PNPRReady), boolInt(version.Signed),
				SanitizeInputString(version.UpstreamTarball, 2048), boolInt(version.UpstreamIsPNPR),
				SanitizeInputString(version.Deprecated, 4000), version.CreatedAt); err != nil {
				var local int
				if checkErr := tx.QueryRow(`SELECT mirrored FROM npm_versions WHERE repository = ?
					AND package_name = ? AND version = ?`, repository, packageName, versionName).Scan(&local); checkErr != nil || local != 0 {
					return fmt.Errorf("insert mirrored npm version: %w", err)
				}
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM npm_versions WHERE repository = ? AND package_name = ?
		AND mirrored = 1 AND unpublished = 1`, repository, packageName); err != nil {
		return fmt.Errorf("remove stale mirrored npm versions: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM npm_dist_tags WHERE repository = ? AND package_name = ?`, repository, packageName); err != nil {
		return fmt.Errorf("replace mirrored npm dist-tags: %w", err)
	}
	for tag, version := range tags {
		if err := upsertNPMTag(tx, repository, packageName, tag, version, pkg.UpdatedAt); err != nil {
			return fmt.Errorf("insert mirrored npm dist-tag: %w", err)
		}
	}
	latest, err := npmTagVersionTx(tx, repository, packageName, "latest")
	if err != nil {
		return fmt.Errorf("read mirrored npm latest dist-tag: %w", err)
	}
	if latest == "" {
		latest, err = latestNPMVersionTx(tx, repository, packageName)
		if err != nil {
			return fmt.Errorf("choose mirrored npm latest version: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET latest_version = ? WHERE repository = ? AND package_name = ?`,
		latest, repository, packageName); err != nil {
		return fmt.Errorf("update mirrored npm latest version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm mirror publication: %w", err)
	}
	return nil
}

// UpdateTarballSize records the observed size of one mirrored tarball.
func (s *NPMStore) UpdateTarballSize(repository, tarballPath string, size int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeNPMKey(repository, "")
	tarballPath = SanitizeInputString(strings.Trim(strings.ReplaceAll(tarballPath, `\`, "/"), "/"), 1024)
	if repository == "" || tarballPath == "" || size < 0 {
		return errors.New("npm tarball size update is invalid")
	}
	_, err := s.db.Exec(`UPDATE npm_versions SET size = ? WHERE repository = ? AND tarball_path = ? AND mirrored = 1`,
		size, repository, tarballPath)
	if err != nil {
		return fmt.Errorf("update mirrored npm tarball size: %w", err)
	}
	return nil
}

// UpdatePNPRMetadata records generated pnpr artifact paths and uncompressed tar integrity for one version.
func (s *NPMStore) UpdatePNPRMetadata(repository, packageName, version, pnprPath, tarShasum, tarIntegrity string,
	tarSize, zstSize int64, ready bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	if repository == "" || packageName == "" || version == "" {
		return errors.New("npm pnpr metadata update is invalid")
	}
	_, err := s.db.Exec(`UPDATE npm_versions SET pnpr_path = ?, tar_shasum = ?, tar_integrity = ?,
		tar_size = ?, zst_size = ?, pnpr_ready = ?
		WHERE repository = ? AND package_name = ? AND version = ? AND unpublished = 0`,
		SanitizeInputString(pnprPath, 1024),
		strings.ToLower(SanitizeInputString(tarShasum, 40)),
		SanitizeInputString(tarIntegrity, 255),
		max(tarSize, 0), max(zstSize, 0), boolInt(ready),
		repository, packageName, version)
	if err != nil {
		return fmt.Errorf("update npm pnpr metadata: %w", err)
	}
	return nil
}

// UpdateMirrorArtifact updates mirrored tgz and/or pnpr artifact hashes after proxy download or synthesis.
func (s *NPMStore) UpdateMirrorArtifact(repository, packageName, version, shasum, integrity string, size int64,
	pnprPath, tarShasum, tarIntegrity string, tarSize, zstSize int64, pnprReady, upstreamIsPNPR bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	if repository == "" || packageName == "" || version == "" {
		return errors.New("npm mirror artifact update is invalid")
	}
	_, err := s.db.Exec(`UPDATE npm_versions SET
		shasum = CASE WHEN ? != '' THEN ? ELSE shasum END,
		integrity = CASE WHEN ? != '' THEN ? ELSE integrity END,
		size = CASE WHEN ? > 0 THEN ? ELSE size END,
		pnpr_path = CASE WHEN ? != '' THEN ? ELSE pnpr_path END,
		tar_shasum = CASE WHEN ? != '' THEN ? ELSE tar_shasum END,
		tar_integrity = CASE WHEN ? != '' THEN ? ELSE tar_integrity END,
		tar_size = CASE WHEN ? > 0 THEN ? ELSE tar_size END,
		zst_size = CASE WHEN ? > 0 THEN ? ELSE zst_size END,
		pnpr_ready = ?, upstream_is_pnpr = ?
		WHERE repository = ? AND package_name = ? AND version = ? AND unpublished = 0 AND mirrored = 1`,
		strings.ToLower(SanitizeInputString(shasum, 40)), strings.ToLower(SanitizeInputString(shasum, 40)),
		SanitizeInputString(integrity, 255), SanitizeInputString(integrity, 255),
		max(size, 0), max(size, 0),
		SanitizeInputString(pnprPath, 1024), SanitizeInputString(pnprPath, 1024),
		strings.ToLower(SanitizeInputString(tarShasum, 40)), strings.ToLower(SanitizeInputString(tarShasum, 40)),
		SanitizeInputString(tarIntegrity, 255), SanitizeInputString(tarIntegrity, 255),
		max(tarSize, 0), max(tarSize, 0),
		max(zstSize, 0), max(zstSize, 0),
		boolInt(pnprReady), boolInt(upstreamIsPNPR),
		repository, packageName, version)
	if err != nil {
		return fmt.Errorf("update mirrored npm artifact metadata: %w", err)
	}
	return nil
}

// ListPendingPNPRVersions returns non-signed, non-unpublished versions missing generated pnpr artifacts.
func (s *NPMStore) ListPendingPNPRVersions(repository string, limit int) ([]*core.NPMVersion, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeNPMKey(repository, "")
	if repository == "" {
		return nil, nil
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT repository, package_name, version, tarball_path, pnpr_path, shasum,
		integrity, size, tar_shasum, tar_integrity, tar_size, zst_size, pnpr_ready, signed,
		upstream_tarball, upstream_is_pnpr, mirrored, created_at
		FROM npm_versions
		WHERE repository = ? AND unpublished = 0 AND pnpr_ready = 0 AND signed = 0
		ORDER BY created_at DESC LIMIT ?`, repository, limit)
	if err != nil {
		return nil, fmt.Errorf("list pending npm pnpr versions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	result := make([]*core.NPMVersion, 0)
	for rows.Next() {
		v := &core.NPMVersion{}
		var pnprReady, signed, upstreamIsPNPR, mirrored int
		if err := rows.Scan(&v.Repository, &v.Package, &v.Version, &v.TarballPath, &v.PNPRPath,
			&v.Shasum, &v.Integrity, &v.Size, &v.TarShasum, &v.TarIntegrity, &v.TarSize, &v.ZstSize,
			&pnprReady, &signed, &v.UpstreamTarball, &upstreamIsPNPR, &mirrored, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan pending npm pnpr version: %w", err)
		}
		v.PNPRReady = pnprReady != 0
		v.Signed = signed != 0
		v.UpstreamIsPNPR = upstreamIsPNPR != 0
		v.Mirrored = mirrored != 0
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pending npm pnpr versions: %w", err)
	}
	return result, nil
}

// SetDistTag updates one tag after rechecking package-team permission and revision.
func (s *NPMStore) SetDistTag(repository, packageName, tag, version, actor string, expectedRevision int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm dist-tag update: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionLifecycle); err != nil {
		return err
	}
	if err := requireNPMRevisionTx(tx, repository, packageName, expectedRevision); err != nil {
		return err
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM npm_versions WHERE repository = ? AND package_name = ?
		AND version = ? AND unpublished = 0`, repository, packageName, version).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return core.ErrNPMVersionNotFound
	} else if err != nil {
		return fmt.Errorf("inspect npm dist-tag version: %w", err)
	}
	now := time.Now().UnixMilli()
	if err := ensureNPMTagChangeTx(tx, repository, packageName, tag, version); err != nil {
		return err
	}
	if err := upsertNPMTag(tx, repository, packageName, tag, version, now); err != nil {
		return fmt.Errorf("update npm dist-tag: %w", err)
	}
	latest, err := npmTagVersionTx(tx, repository, packageName, "latest")
	if err != nil {
		return fmt.Errorf("read npm latest dist-tag: %w", err)
	}
	if latest == "" {
		latest, err = latestNPMVersionTx(tx, repository, packageName)
		if err != nil {
			return fmt.Errorf("choose npm latest version: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET latest_version = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, latest, now, repository, packageName); err != nil {
		return fmt.Errorf("update npm package tag revision: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm dist-tag update: %w", err)
	}
	return nil
}

// DeleteDistTag removes one tag after rechecking package-team permission and revision.
func (s *NPMStore) DeleteDistTag(repository, packageName, tag, actor string, expectedRevision int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	tag = strings.ToLower(SanitizeInputString(strings.TrimSpace(tag), 128))
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm dist-tag deletion: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionLifecycle); err != nil {
		return err
	}
	if err := requireNPMRevisionTx(tx, repository, packageName, expectedRevision); err != nil {
		return err
	}
	if err := ensureNPMTagChangeTx(tx, repository, packageName, tag, ""); err != nil {
		return err
	}
	result, err := tx.Exec(`DELETE FROM npm_dist_tags WHERE repository = ? AND package_name = ? AND tag = ?`,
		repository, packageName, tag)
	if err != nil {
		return fmt.Errorf("delete npm dist-tag: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect npm dist-tag deletion: %w", err)
	}
	if changed == 0 {
		return core.ErrNPMVersionNotFound
	}
	latest, err := npmTagVersionTx(tx, repository, packageName, "latest")
	if err != nil {
		return fmt.Errorf("read npm latest dist-tag: %w", err)
	}
	if latest == "" {
		latest, err = latestNPMVersionTx(tx, repository, packageName)
		if err != nil {
			return fmt.Errorf("choose npm latest version: %w", err)
		}
	}
	now := time.Now().UnixMilli()
	if _, err := tx.Exec(`UPDATE npm_packages SET latest_version = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, latest, now, repository, packageName); err != nil {
		return fmt.Errorf("update npm package tag deletion: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm dist-tag deletion: %w", err)
	}
	return nil
}

// SetVersionDeprecated updates one version's deprecation message.
func (s *NPMStore) SetVersionDeprecated(repository, packageName, version, deprecated, actor string,
	expectedRevision int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	deprecated = SanitizeInputString(strings.TrimSpace(deprecated), 4000)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm deprecation update: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionLifecycle); err != nil {
		return err
	}
	if err := requireNPMRevisionTx(tx, repository, packageName, expectedRevision); err != nil {
		return err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, version), false); err != nil {
		return err
	}
	if err := updateNPMVersionDeprecationTx(tx, repository, packageName, version, deprecated); err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	if _, err := tx.Exec(`UPDATE npm_packages SET revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, now, repository, packageName); err != nil {
		return fmt.Errorf("update npm package deprecation revision: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm version deprecation: %w", err)
	}
	return nil
}

// UpdatePackument applies npm CLI metadata edits in one revision-checked transaction.
func (s *NPMStore) UpdatePackument(repository, packageName, actor string, expectedRevision int64,
	deprecations, tags map[string]string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin npm packument update: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionLifecycle); err != nil {
		return err
	}
	if err := requireNPMRevisionTx(tx, repository, packageName, expectedRevision); err != nil {
		return err
	}
	if err := ensureNPMPackumentLocksTx(tx, repository, packageName, deprecations, tags); err != nil {
		return err
	}
	for version, deprecated := range deprecations {
		version = SanitizeInputString(strings.TrimSpace(version), 128)
		deprecated = SanitizeInputString(strings.TrimSpace(deprecated), 4000)
		if err := updateNPMVersionDeprecationTx(tx, repository, packageName, version, deprecated); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM npm_dist_tags WHERE repository = ? AND package_name = ?`,
		repository, packageName); err != nil {
		return fmt.Errorf("replace npm packument tags: %w", err)
	}
	now := time.Now().UnixMilli()
	for tag, version := range tags {
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM npm_versions WHERE repository = ? AND package_name = ?
			AND version = ? AND unpublished = 0`, repository, packageName, version).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
			return core.ErrNPMVersionNotFound
		} else if err != nil {
			return fmt.Errorf("inspect npm packument tag version: %w", err)
		}
		if err := upsertNPMTag(tx, repository, packageName, tag, version, now); err != nil {
			return fmt.Errorf("replace npm packument tag: %w", err)
		}
	}
	latest := tags["latest"]
	if _, err := tx.Exec(`UPDATE npm_packages SET latest_version = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, latest, now, repository, packageName); err != nil {
		return fmt.Errorf("update npm packument revision: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit npm packument update: %w", err)
	}
	return nil
}

// UnpublishVersion tombstones one immutable version and returns its tarball path.
func (s *NPMStore) UnpublishVersion(repository, packageName, version, actor string,
	expectedRevision int64) (string, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return "", core.ErrDatabaseUnavailable
	}
	repository, packageName = sanitizeNPMKey(repository, packageName)
	version = SanitizeInputString(strings.TrimSpace(version), 128)
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("begin npm version unpublish: %w", err)
	}
	defer tx.Rollback()
	if err := lockNPMPackage(tx, repository, packageName); err != nil {
		return "", err
	}
	if err := requireNPMPermissionTx(tx, repository, packageName, actor, core.NPMPermissionLifecycle); err != nil {
		return "", err
	}
	if err := requireNPMRevisionTx(tx, repository, packageName, expectedRevision); err != nil {
		return "", err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, version), false); err != nil {
		return "", err
	}
	var path string
	var unpublished int
	if err := tx.QueryRow(`SELECT tarball_path, unpublished FROM npm_versions WHERE repository = ?
		AND package_name = ? AND version = ?`, repository, packageName, version).Scan(&path, &unpublished); errors.Is(err, sql.ErrNoRows) {
		return "", core.ErrNPMVersionNotFound
	} else if err != nil {
		return "", fmt.Errorf("inspect npm version unpublish: %w", err)
	}
	if unpublished != 0 {
		return "", core.ErrNPMVersionNotFound
	}
	if _, err := tx.Exec(`UPDATE npm_versions SET unpublished = 1, pnpr_ready = 0 WHERE repository = ?
		AND package_name = ? AND version = ?`, repository, packageName, version); err != nil {
		return "", fmt.Errorf("tombstone npm version: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM npm_dist_tags WHERE repository = ? AND package_name = ? AND version = ?`,
		repository, packageName, version); err != nil {
		return "", fmt.Errorf("remove npm version dist-tags: %w", err)
	}
	latest, err := latestNPMVersionTx(tx, repository, packageName)
	if err != nil {
		return "", fmt.Errorf("choose npm latest version: %w", err)
	}
	now := time.Now().UnixMilli()
	if latest != "" {
		if err := ensureNPMTagChangeTx(tx, repository, packageName, "latest", latest); err != nil {
			return "", err
		}
		if err := upsertNPMTag(tx, repository, packageName, "latest", latest, now); err != nil {
			return "", fmt.Errorf("restore npm latest tag: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE npm_packages SET latest_version = ?, revision = revision + 1, updated_at = ?
		WHERE repository = ? AND package_name = ?`, latest, now, repository, packageName); err != nil {
		return "", fmt.Errorf("update npm package after unpublish: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit npm version unpublish: %w", err)
	}
	return path, nil
}
