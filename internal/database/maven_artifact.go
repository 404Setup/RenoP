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
	"renop/internal/utils"
)

// RecordMavenPublication upserts one catalog artifact and version after storage publication.
func (s *MavenStore) RecordMavenPublication(artifact *core.MavenArtifact, version *core.MavenVersion) error {
	return s.recordMavenPublication(artifact, version, false, nil)
}

// MavenArtifactExists reports whether a local or mirrored catalog package already exists.
func (s *MavenStore) MavenArtifactExists(repository, groupID, artifactID string) (bool, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	db := s.db
	repository = sanitizeMavenRepository(repository)
	groupID = sanitizeMavenDomain(groupID)
	artifactID = SanitizeInputString(strings.TrimSpace(artifactID), 255)
	if repository == "" || groupID == "" || artifactID == "" {
		return false, errors.New("maven artifact key is invalid")
	}
	var exists int
	err := db.QueryRow(`SELECT 1 FROM maven_artifacts WHERE repository = ? AND group_id = ? AND artifact_id = ?`,
		repository, groupID, artifactID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect Maven artifact: %w", err)
	}
	return exists != 0, nil
}

// RecordMavenMirrorPublication upserts catalog metadata for a version fetched from an upstream mirror.
func (s *MavenStore) RecordMavenMirrorPublication(artifact *core.MavenArtifact, version *core.MavenVersion) error {
	return s.recordMavenPublication(artifact, version, true, nil)
}

// RecordMavenReleasedPublication imports missing index metadata before a released domain changes hands.
func (s *MavenStore) RecordMavenReleasedPublication(expected *core.MavenDomain, artifact *core.MavenArtifact, version *core.MavenVersion) error {
	if expected == nil || artifact == nil || expected.Domain != artifact.Domain {
		return core.ErrMavenClaimReviewInvalid
	}
	return s.recordMavenPublication(artifact, version, false, expected)
}

func (s *MavenStore) recordMavenPublication(artifact *core.MavenArtifact, version *core.MavenVersion, mirrored bool, released *core.MavenDomain) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	db := s.db
	if artifact == nil || version == nil {
		return errors.New("maven publication metadata is missing")
	}
	repository := sanitizeMavenRepository(artifact.Repository)
	domain := sanitizeMavenDomain(artifact.Domain)
	groupID := sanitizeMavenDomain(artifact.GroupID)
	artifactID := SanitizeInputString(strings.TrimSpace(artifact.ArtifactID), 255)
	versionName := SanitizeInputString(strings.TrimSpace(version.Version), 255)
	publisher := sanitizeMavenUsername(version.Publisher)
	description := SanitizeInputString(strings.TrimSpace(artifact.Description), 4000)
	readme := sanitizePackageReadme(artifact.Readme)
	superTeamPrefix, bindingErr := normalizeOptionalSuperTeamPrefix(artifact.SuperTeamPrefix)
	if bindingErr != nil {
		return bindingErr
	}
	if mirrored {
		superTeamPrefix = ""
	}
	if repository == "" || domain == "" || groupID == "" || artifactID == "" || versionName == "" {
		return errors.New("maven publication metadata is invalid")
	}
	if groupID != domain && !strings.HasPrefix(groupID, domain+".") {
		return core.ErrMavenPermissionDenied
	}
	createdAt := artifact.CreatedAt
	if createdAt <= 0 {
		createdAt = time.Now().UnixMilli()
	}
	updatedAt := max(artifact.UpdatedAt, createdAt)
	versionCreatedAt := version.CreatedAt
	if versionCreatedAt <= 0 {
		versionCreatedAt = createdAt
	}
	mirroredValue := boolInt(mirrored)
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin Maven publication: %w", err)
	}
	defer tx.Rollback()
	if released != nil {
		if err := lockMavenDomainRow(tx, domain); err != nil {
			return err
		}
		var exists int
		now := time.Now().UnixMilli()
		if err := tx.QueryRow(`SELECT 1 FROM maven_domains WHERE repository = '' AND domain = ?
			AND verification_code = ? AND created_at = ? AND ((closed_at > 0 AND release_at > 0 AND release_at <= ?)
			OR (health_locked_at > 0 AND health_release_at > 0 AND health_release_at <= ?))`,
			domain, released.VerificationCode, released.CreatedAt, now, now).Scan(&exists); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return core.ErrMavenClaimReviewInvalid
			}
			return err
		}
		superTeamPrefix = released.SuperTeamPrefix
	} else if err := ensureMavenMutableTx(tx, repository, groupID, artifactID, versionName, false); err != nil {
		return err
	}
	if superTeamPrefix != "" && released == nil {
		publisherID, identityErr := userIDForUsernameTx(tx, publisher)
		if identityErr != nil {
			return core.ErrSuperTeamBindingPermission
		}
		if err := requireSuperTeamRoleTx(tx, superTeamPrefix, publisherID, core.SuperTeamRoleManage); err != nil {
			return err
		}
	}
	if !mirrored && released == nil {
		if err := ensureMavenDomainMutableQuery(tx.QueryRow, domain); err != nil {
			return err
		}
		var verified int
		if err := tx.QueryRow(`SELECT verified FROM maven_domains WHERE repository = ? AND domain = ?`,
			globalMavenRepository, domain).Scan(&verified); errors.Is(err, sql.ErrNoRows) {
			return core.ErrMavenDomainNotFound
		} else if err != nil {
			return fmt.Errorf("inspect Maven publication domain: %w", err)
		}
		if verified == 0 {
			return core.ErrMavenDomainUnverified
		}
	}
	var latestVersion string
	err = tx.QueryRow(`SELECT latest_version FROM maven_artifacts WHERE repository = ? AND group_id = ? AND artifact_id = ?`,
		repository, groupID, artifactID).Scan(&latestVersion)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(`INSERT INTO maven_artifacts
			(repository, domain, group_id, artifact_id, description, readme, publisher, latest_version,
			super_team_prefix, mirrored, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, repository, domain, groupID, artifactID,
			description, readme, publisher, versionName, superTeamPrefix, mirroredValue, createdAt, updatedAt); err != nil {
			return fmt.Errorf("create Maven artifact: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("inspect Maven artifact: %w", err)
	} else if released == nil {
		latestPublisher := ""
		if latestVersion == "" || utils.CompareVersions(versionName, latestVersion) >= 0 {
			latestVersion = versionName
			latestPublisher = publisher
		}
		if _, err := tx.Exec(`UPDATE maven_artifacts SET
		domain = ?, description = CASE WHEN ? != '' THEN ? ELSE description END,
		readme = CASE WHEN ? != '' THEN ? ELSE readme END,
		publisher = CASE WHEN ? != '' THEN ? ELSE publisher END,
			latest_version = ?, updated_at = CASE WHEN ? > updated_at THEN ? ELSE updated_at END
		WHERE repository = ? AND group_id = ? AND artifact_id = ?`,
			domain, description, description, readme, readme, latestPublisher, latestPublisher, latestVersion,
			updatedAt, updatedAt,
			repository, groupID, artifactID); err != nil {
			return fmt.Errorf("update Maven artifact: %w", err)
		}
	}
	var exists int
	err = tx.QueryRow(`SELECT 1 FROM maven_versions WHERE repository = ? AND group_id = ? AND artifact_id = ? AND version = ?`,
		repository, groupID, artifactID, versionName).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(`INSERT INTO maven_versions
			(repository, group_id, artifact_id, version, publisher, size, mirrored, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			repository, groupID, artifactID, versionName, publisher, max(version.Size, 0), mirroredValue, versionCreatedAt); err != nil {
			return fmt.Errorf("create Maven version: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("inspect Maven version: %w", err)
	} else if released == nil {
		if _, err := tx.Exec(`UPDATE maven_versions SET publisher = CASE WHEN ? != '' THEN ? ELSE publisher END,
		size = CASE WHEN ? > size THEN ? ELSE size END,
		mirrored = CASE WHEN ? = 1 THEN 1 ELSE mirrored END
		WHERE repository = ? AND group_id = ? AND artifact_id = ? AND version = ?`,
			publisher, publisher, version.Size, version.Size, mirroredValue, repository, groupID, artifactID, versionName); err != nil {
			return fmt.Errorf("update Maven version: %w", err)
		}
	}
	if released != nil {
		return tx.Commit()
	}
	mirroredUpdate := `UPDATE maven_artifacts SET mirrored = CASE WHEN EXISTS (
		SELECT 1 FROM maven_versions v WHERE v.repository = maven_artifacts.repository
		AND v.group_id = maven_artifacts.group_id AND v.artifact_id = maven_artifacts.artifact_id
		AND v.mirrored = 1) THEN 1 ELSE 0 END
		WHERE repository = ? AND group_id = ? AND artifact_id = ?`
	mirroredArgs := []any{repository, groupID, artifactID}
	if db.Dialect.Name() == "clickhouse" {
		var mirroredCount int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM maven_versions WHERE repository = ? AND group_id = ?
			AND artifact_id = ? AND mirrored = 1`, repository, groupID, artifactID).Scan(&mirroredCount); err != nil {
			return fmt.Errorf("count mirrored Maven versions: %w", err)
		}
		mirroredUpdate = `UPDATE maven_artifacts SET mirrored = ? WHERE repository = ? AND group_id = ? AND artifact_id = ?`
		mirroredArgs = []any{boolInt(mirroredCount > 0), repository, groupID, artifactID}
	}
	if _, err := tx.Exec(mirroredUpdate, mirroredArgs...); err != nil {
		return fmt.Errorf("update Maven artifact mirror provenance: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Maven publication: %w", err)
	}
	return nil
}

// ListMavenArtifacts returns a bounded catalog page and total count.
func (s *MavenStore) ListMavenArtifacts(repository, domain, query string, limit, offset int) ([]*core.MavenArtifact, int, error) {
	return s.listMavenArtifacts([]string{repository}, domain, query, limit, offset, "", nil, false)
}

// ListMavenDomainArtifacts returns one bounded domain catalog across the supplied repositories.
func (s *MavenStore) ListMavenDomainArtifacts(repositories []string, domain string, limit, offset int) ([]*core.MavenArtifact, int, error) {
	if domain = sanitizeMavenDomain(domain); domain == "" {
		return nil, 0, errors.New("maven domain is invalid")
	}
	return s.listMavenArtifacts(repositories, domain, "", limit, offset, "", nil, false)
}

// ListReadableMavenArtifacts applies live membership and locks before counting and paging.
func (s *MavenStore) ListReadableMavenArtifacts(repositories []string, domain, query, username string, moderated []string, limit, offset int) ([]*core.MavenArtifact, int, error) {
	return s.listMavenArtifacts(repositories, domain, query, limit, offset, username, moderated, true)
}

func (s *MavenStore) listMavenArtifacts(repositories []string, domain, query string, limit, offset int, username string, moderated []string, filtered bool) ([]*core.MavenArtifact, int, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	db := s.db
	normalizedRepositories := make([]string, 0, len(repositories))
	for _, repository := range repositories {
		if repository = sanitizeMavenRepository(repository); repository != "" {
			normalizedRepositories = append(normalizedRepositories, repository)
		}
	}
	slices.Sort(normalizedRepositories)
	normalizedRepositories = slices.Compact(normalizedRepositories)
	if len(normalizedRepositories) == 0 {
		return []*core.MavenArtifact{}, 0, nil
	}
	domain = sanitizeMavenDomain(domain)
	query = SanitizeInputString(strings.ToLower(strings.TrimSpace(query)), 128)
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, errors.New("maven artifact page is invalid")
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(normalizedRepositories)), ",")
	where := ` WHERE repository IN (` + placeholders + `)`
	args := make([]any, len(normalizedRepositories))
	for i, repository := range normalizedRepositories {
		args[i] = repository
	}
	if domain != "" {
		where += ` AND domain = ?`
		args = append(args, domain)
	}
	if query != "" {
		where += ` AND (LOWER(group_id) LIKE ? OR LOWER(artifact_id) LIKE ?)`
		pattern := "%" + query + "%"
		args = append(args, pattern, pattern)
	}
	userID := ""
	if filtered {
		var err error
		userID, err = db.mavenViewerID(username)
		if err != nil {
			return nil, 0, err
		}
		where += ` AND ` + db.mavenReadCondition("maven_artifacts", "''", userID, moderated, &args)
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*) FROM maven_artifacts`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count Maven artifacts: %w", err)
	}
	columns := `repository, domain, group_id, artifact_id, description, publisher,
		latest_version, (SELECT COUNT(*) FROM maven_versions v WHERE v.repository = maven_artifacts.repository
		AND v.group_id = maven_artifacts.group_id AND v.artifact_id = maven_artifacts.artifact_id),
		COALESCE((SELECT SUM(v.size) FROM maven_versions v WHERE v.repository = maven_artifacts.repository
		AND v.group_id = maven_artifacts.group_id AND v.artifact_id = maven_artifacts.artifact_id), 0),
		super_team_prefix, mirrored, created_at, updated_at, reclaim_hold_at`
	from := `maven_artifacts`
	if db.ClickHouse != nil {
		columns = `repository, domain, group_id, artifact_id, description, publisher, latest_version,
			version_count, total_size, super_team_prefix, mirrored, created_at, updated_at, reclaim_hold_at`
		from = `(SELECT a.*, COALESCE(v.version_count, 0) AS version_count, COALESCE(v.total_size, 0) AS total_size
			FROM maven_artifacts a LEFT JOIN (SELECT repository, group_id, artifact_id, COUNT(*) AS version_count,
			SUM(size) AS total_size FROM maven_versions GROUP BY repository, group_id, artifact_id) v
			ON v.repository = a.repository AND v.group_id = a.group_id AND v.artifact_id = a.artifact_id) maven_artifacts`
	}
	rows, err := db.Query(`SELECT `+columns+` FROM `+from+where+` ORDER BY group_id, artifact_id, repository LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list Maven artifacts: %w", err)
	}
	defer rows.Close()
	artifacts := make([]*core.MavenArtifact, 0, min(limit, total))
	for rows.Next() {
		artifact := &core.MavenArtifact{}
		var mirrored int
		if err := rows.Scan(&artifact.Repository, &artifact.Domain, &artifact.GroupID, &artifact.ArtifactID,
			&artifact.Description, &artifact.Publisher, &artifact.LatestVersion, &artifact.VersionCount,
			&artifact.TotalSize, &artifact.SuperTeamPrefix, &mirrored, &artifact.CreatedAt, &artifact.UpdatedAt, &artifact.ReclaimHoldAt); err != nil {
			return nil, 0, fmt.Errorf("scan Maven artifact: %w", err)
		}
		artifact.Mirrored = mirrored != 0
		artifacts = append(artifacts, artifact)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate Maven artifacts: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	if filtered {
		if err := db.filterMavenArtifactVersions(artifacts, userID, moderated); err != nil {
			return nil, 0, err
		}
	}
	return artifacts, total, db.attachMavenArtifactLocks(artifacts)
}

// GetMavenArtifactDetails loads one artifact and all versions.
func (s *MavenStore) GetMavenArtifactDetails(repository, groupID, artifactID string) (*core.MavenArtifactDetails, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	db := s.db
	repository = sanitizeMavenRepository(repository)
	groupID = sanitizeMavenDomain(groupID)
	artifactID = SanitizeInputString(strings.TrimSpace(artifactID), 255)
	result := &core.MavenArtifactDetails{Artifact: &core.MavenArtifact{}}
	var mirrored int
	err := db.QueryRow(`SELECT repository, domain, group_id, artifact_id, description, COALESCE(readme, ''), publisher,
		latest_version, (SELECT COUNT(*) FROM maven_versions v WHERE v.repository = maven_artifacts.repository
		AND v.group_id = maven_artifacts.group_id AND v.artifact_id = maven_artifacts.artifact_id),
		COALESCE((SELECT SUM(v.size) FROM maven_versions v WHERE v.repository = maven_artifacts.repository
		AND v.group_id = maven_artifacts.group_id AND v.artifact_id = maven_artifacts.artifact_id), 0),
		super_team_prefix, mirrored, created_at, updated_at, reclaim_hold_at FROM maven_artifacts WHERE repository = ? AND group_id = ? AND artifact_id = ?`,
		repository, groupID, artifactID).Scan(&result.Artifact.Repository, &result.Artifact.Domain,
		&result.Artifact.GroupID, &result.Artifact.ArtifactID, &result.Artifact.Description,
		&result.Artifact.Readme, &result.Artifact.Publisher, &result.Artifact.LatestVersion, &result.Artifact.VersionCount,
		&result.Artifact.TotalSize, &result.Artifact.SuperTeamPrefix, &mirrored,
		&result.Artifact.CreatedAt, &result.Artifact.UpdatedAt, &result.Artifact.ReclaimHoldAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrMavenArtifactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load Maven artifact: %w", err)
	}
	result.Artifact.Mirrored = mirrored != 0
	rows, err := db.Query(`SELECT repository, group_id, artifact_id, version, publisher, size, mirrored, created_at
		FROM maven_versions WHERE repository = ? AND group_id = ? AND artifact_id = ? ORDER BY created_at DESC`,
		repository, groupID, artifactID)
	if err != nil {
		return nil, fmt.Errorf("list Maven versions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		version := &core.MavenVersion{}
		var versionMirrored int
		if err := rows.Scan(&version.Repository, &version.GroupID, &version.ArtifactID, &version.Version,
			&version.Publisher, &version.Size, &versionMirrored, &version.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan Maven version: %w", err)
		}
		version.Mirrored = versionMirrored != 0
		result.Versions = append(result.Versions, version)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Maven versions: %w", err)
	}
	slices.SortFunc(result.Versions, func(left, right *core.MavenVersion) int {
		return -utils.CompareVersions(left.Version, right.Version)
	})
	return result, nil
}

// GetMavenArtifactTeamAccess returns effective global-team permission for one bound artifact.
func (s *MavenStore) GetMavenArtifactTeamAccess(repository, groupID, artifactID, username string) (
	superTeamPrefix string, member bool, level int, err error,
) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return "", false, 0, core.ErrDatabaseUnavailable
	}
	db := s.db
	repository = sanitizeMavenRepository(repository)
	groupID = sanitizeMavenDomain(groupID)
	artifactID = SanitizeInputString(strings.TrimSpace(artifactID), 255)
	username = sanitizeMavenUsername(username)
	userID := ""
	if username != "" && username != "guest" {
		userID, err = db.userIDForUsername(username)
		if errors.Is(err, core.ErrUserProfileNotFound) {
			err = nil
			userID = ""
		}
		if err != nil {
			return "", false, 0, err
		}
	}
	var role, memberValue int
	err = db.QueryRow(`SELECT a.super_team_prefix, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM maven_artifacts a LEFT JOIN super_team_members stm
		ON stm.team_prefix = a.super_team_prefix AND stm.user_id = ?
		WHERE a.repository = ? AND a.group_id = ? AND a.artifact_id = ?`,
		userID, repository, groupID, artifactID).Scan(&superTeamPrefix, &role, &memberValue)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, 0, core.ErrMavenArtifactNotFound
	}
	if err != nil {
		return "", false, 0, fmt.Errorf("inspect Maven artifact global team: %w", err)
	}
	level, member = effectiveBoundPermission(0, false, role, memberValue != 0)
	return superTeamPrefix, member, level, nil
}

// UpdateMavenArtifactDescription updates the short catalog description.
func (s *MavenStore) UpdateMavenArtifactDescription(repository, groupID, artifactID, description string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	db := s.db
	description = SanitizeInputString(strings.TrimSpace(description), 4000)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureMavenMutableTx(tx, repository, groupID, artifactID, "", false); err != nil {
		return err
	}
	result, err := tx.Exec(`UPDATE maven_artifacts SET description = ?, updated_at = ?
		WHERE repository = ? AND group_id = ? AND artifact_id = ?`, description, time.Now().UnixMilli(),
		sanitizeMavenRepository(repository), sanitizeMavenDomain(groupID),
		SanitizeInputString(strings.TrimSpace(artifactID), 255))
	if err != nil {
		return fmt.Errorf("update Maven artifact description: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count Maven artifact update: %w", err)
	}
	if changed == 0 {
		return core.ErrMavenArtifactNotFound
	}
	return tx.Commit()
}

// UpdateMavenArtifactReadme updates bounded Markdown documentation for one catalog artifact.
func (s *MavenStore) UpdateMavenArtifactReadme(repository, groupID, artifactID, readme string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	db := s.db
	readme = sanitizePackageReadme(readme)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureMavenMutableTx(tx, repository, groupID, artifactID, "", false); err != nil {
		return err
	}
	result, err := tx.Exec(`UPDATE maven_artifacts SET readme = ?, updated_at = ?
		WHERE repository = ? AND group_id = ? AND artifact_id = ?`, readme, time.Now().UnixMilli(),
		sanitizeMavenRepository(repository), sanitizeMavenDomain(groupID),
		SanitizeInputString(strings.TrimSpace(artifactID), 255))
	if err != nil {
		return fmt.Errorf("update Maven artifact README: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count Maven artifact README update: %w", err)
	}
	if changed == 0 {
		return core.ErrMavenArtifactNotFound
	}
	return tx.Commit()
}

// DeleteMavenVersionMetadata removes a catalog version after storage deletion.
func (s *MavenStore) DeleteMavenVersionMetadata(repository, groupID, artifactID, version string) error {
	return s.deleteMavenVersionMetadata(repository, groupID, artifactID, version, false)
}

// RollbackMavenPublication removes provisional metadata after a failed durable review decision.
func (s *MavenStore) RollbackMavenPublication(repository, groupID, artifactID, version string) error {
	return s.deleteMavenVersionMetadata(repository, groupID, artifactID, version, true)
}

func (s *MavenStore) deleteMavenVersionMetadata(repository, groupID, artifactID, version string, rollback bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	db := s.db
	repository, groupID = sanitizeMavenRepository(repository), sanitizeMavenDomain(groupID)
	artifactID = SanitizeInputString(strings.TrimSpace(artifactID), 255)
	version = SanitizeInputString(strings.TrimSpace(version), 255)
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin Maven version deletion: %w", err)
	}
	defer tx.Rollback()
	if !rollback {
		if err := ensureMavenMutableTx(tx, repository, groupID, artifactID, version, false); err != nil {
			return err
		}
	}
	result, err := tx.Exec(`DELETE FROM maven_versions WHERE repository = ? AND group_id = ? AND artifact_id = ? AND version = ?`,
		repository, groupID, artifactID, version)
	if err != nil {
		return fmt.Errorf("delete Maven version metadata: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count Maven version deletion: %w", err)
	}
	if changed == 0 {
		return core.ErrMavenVersionNotFound
	}
	rows, err := tx.Query(`SELECT version FROM maven_versions WHERE repository = ? AND group_id = ? AND artifact_id = ?`,
		repository, groupID, artifactID)
	if err != nil {
		return fmt.Errorf("list remaining Maven versions: %w", err)
	}
	versions := make([]string, 0)
	for rows.Next() {
		var candidate string
		if err := rows.Scan(&candidate); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan remaining Maven version: %w", err)
		}
		versions = append(versions, candidate)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate remaining Maven versions: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close remaining Maven versions: %w", err)
	}
	if len(versions) == 0 {
		if _, err := tx.Exec(`DELETE FROM maven_artifacts WHERE repository = ? AND group_id = ? AND artifact_id = ?`,
			repository, groupID, artifactID); err != nil {
			return fmt.Errorf("delete empty Maven artifact: %w", err)
		}
	} else {
		slices.SortFunc(versions, func(left, right string) int { return -utils.CompareVersions(left, right) })
		updateQuery := `UPDATE maven_artifacts SET latest_version = ?, updated_at = ?,
			mirrored = CASE WHEN EXISTS (SELECT 1 FROM maven_versions v
				WHERE v.repository = maven_artifacts.repository AND v.group_id = maven_artifacts.group_id
				AND v.artifact_id = maven_artifacts.artifact_id AND v.mirrored = 1) THEN 1 ELSE 0 END
		WHERE repository = ? AND group_id = ? AND artifact_id = ?`
		updateArgs := []any{versions[0], time.Now().UnixMilli(), repository, groupID, artifactID}
		if db.Dialect.Name() == "clickhouse" {
			var mirroredCount int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM maven_versions WHERE repository = ? AND group_id = ?
				AND artifact_id = ? AND mirrored = 1`, repository, groupID, artifactID).Scan(&mirroredCount); err != nil {
				return fmt.Errorf("count remaining mirrored Maven versions: %w", err)
			}
			updateQuery = `UPDATE maven_artifacts SET latest_version = ?, updated_at = ?, mirrored = ?
				WHERE repository = ? AND group_id = ? AND artifact_id = ?`
			updateArgs = []any{versions[0], time.Now().UnixMilli(), boolInt(mirroredCount > 0), repository, groupID, artifactID}
		}
		if _, err := tx.Exec(updateQuery, updateArgs...); err != nil {
			return fmt.Errorf("update latest Maven version: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Maven version deletion: %w", err)
	}
	return nil
}

// DeleteMavenRepository deletes repository-local Maven catalog metadata.
func (s *MavenStore) DeleteMavenRepository(repository string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	db := s.db
	repository = sanitizeMavenRepository(repository)
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin Maven repository metadata deletion: %w", err)
	}
	defer tx.Rollback()
	for _, query := range []string{
		`DELETE FROM maven_versions WHERE repository = ?`,
		`DELETE FROM maven_artifacts WHERE repository = ?`,
		`DELETE FROM maven_repository_upgrades WHERE repository = ?`,
	} {
		if _, err := tx.Exec(query, repository); err != nil {
			return fmt.Errorf("delete Maven repository metadata: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Maven repository metadata deletion: %w", err)
	}
	return nil
}
