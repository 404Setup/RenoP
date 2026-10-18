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

const npmPackageColumns = `repository, package_name, description, publisher, latest_version,
	super_team_prefix, private, archived, mirrored, publish_enabled, revision, created_at, updated_at`

const npmPackageColumnsQualified = `p.repository, p.package_name, p.description, p.publisher, p.latest_version,
	p.super_team_prefix, p.private, p.archived, p.mirrored, p.publish_enabled, p.revision, p.created_at, p.updated_at`

const (
	maxNPMVersionsPerPackage = 5000
	maxNPMManifestUnits      = 4 << 20
)

type npmPackageScanner interface {
	Scan(dest ...any) error
}

func sanitizeNPMKey(repository, packageName string) (string, string) {
	repository = strings.ToLower(SanitizeInputString(strings.TrimSpace(repository), 64))
	packageName = strings.ToLower(SanitizeInputString(strings.TrimSpace(packageName), 214))
	return repository, packageName
}

func sanitizeNPMUsername(username string) string {
	return strings.ToLower(SanitizeInputString(strings.TrimSpace(username), maxTokenNameLen))
}

func scanNPMPackage(scanner npmPackageScanner) (*core.NPMPackage, error) {
	result := &core.NPMPackage{}
	var privateValue, archived, mirrored, publishEnabled int
	if err := scanner.Scan(
		&result.Repository, &result.Name, &result.Description, &result.Publisher, &result.LatestVersion,
		&result.SuperTeamPrefix, &privateValue, &archived, &mirrored, &publishEnabled, &result.Revision,
		&result.CreatedAt, &result.UpdatedAt,
	); err != nil {
		return nil, err
	}
	result.Private = privateValue != 0
	result.Archived = archived != 0
	result.Mirrored = mirrored != 0
	result.PublishEnabled = publishEnabled != 0
	return result, nil
}

func lockNPMPackage(tx *Tx, repository, packageName string) error {
	if err := lockNPMPackageRow(tx, repository, packageName); err != nil {
		return err
	}
	return ensureResourceMutableQuery(tx.QueryRow, npmLockTarget(repository, packageName, ""), false)
}

func lockNPMPackageRow(tx *Tx, repository, packageName string) error {
	if _, err := tx.Exec(`UPDATE npm_packages SET updated_at = updated_at
		WHERE repository = ? AND package_name = ?`, repository, packageName); err != nil {
		return fmt.Errorf("lock npm package: %w", err)
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM npm_packages WHERE repository = ? AND package_name = ?`,
		repository, packageName).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return core.ErrNPMPackageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect npm package lock: %w", err)
	}
	return nil
}

func npmEffectivePermissionTx(tx *Tx, repository, packageName, userID string) (int, bool, error) {
	var explicitLevel, explicitMember, superRole, superMember int
	err := tx.QueryRow(`SELECT COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM npm_packages p LEFT JOIN npm_members m ON m.repository = p.repository
		AND m.package_name = p.package_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE p.repository = ? AND p.package_name = ?`, userID, userID, repository, packageName).Scan(
		&explicitLevel, &explicitMember, &superRole, &superMember)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, core.ErrNPMPackageNotFound
	}
	if err != nil {
		return 0, false, fmt.Errorf("inspect npm package permission: %w", err)
	}
	level, member := effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
	return level, member, nil
}

func requireNPMPermissionTx(tx *Tx, repository, packageName, actor string, required int) error {
	actor = sanitizeNPMUsername(actor)
	if actor == "" {
		return nil
	}
	if actor == "guest" {
		return core.ErrNPMPermissionDenied
	}
	var userID string
	if err := tx.QueryRow(`SELECT user_id FROM user_profiles WHERE username = ?`, actor).Scan(&userID); err != nil {
		return core.ErrNPMPermissionDenied
	}
	level, member, err := npmEffectivePermissionTx(tx, repository, packageName, userID)
	if errors.Is(err, core.ErrNPMPackageNotFound) {
		return core.ErrNPMPermissionDenied
	}
	if err != nil {
		return fmt.Errorf("inspect npm package permission: %w", err)
	}
	if !member || level < required {
		return core.ErrNPMPermissionDenied
	}
	return nil
}

func requireNPMRevisionTx(tx *Tx, repository, packageName string, expectedRevision int64) error {
	if expectedRevision <= 0 {
		return nil
	}
	var revision int64
	if err := tx.QueryRow(`SELECT revision FROM npm_packages WHERE repository = ? AND package_name = ?`,
		repository, packageName).Scan(&revision); err != nil {
		return err
	}
	if revision != expectedRevision {
		return core.ErrNPMRevisionConflict
	}
	return nil
}

func latestNPMVersionTx(tx *Tx, repository, packageName string) (string, error) {
	rows, err := tx.Query(`SELECT version FROM npm_versions WHERE repository = ? AND package_name = ?
		AND unpublished = 0 ORDER BY created_at DESC, version DESC`, repository, packageName)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	latest := ""
	fallback := ""
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return "", err
		}
		if fallback == "" {
			fallback = version
		}
		candidate := "v" + version
		if semver.IsValid(candidate) && (latest == "" || semver.Compare(candidate, "v"+latest) > 0) {
			latest = version
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if latest == "" {
		latest = fallback
	}
	return latest, nil
}

// NPMStore coordinates package registration, versioning, search, and member management for npm repositories.
type NPMStore struct {
	db *DB
}

// NPM returns the NPMStore domain accessor.
func (db *DB) NPM() *NPMStore {
	return &NPMStore{db: db}
}

// Forwarding methods on (*DB) for backward compatibility:

func (db *DB) CreateNPMPackage(repository, packageName, owner string, private bool, createdAt int64) (*core.NPMPackage, error) {
	return db.NPM().CreatePackage(repository, packageName, owner, private, createdAt)
}

func (db *DB) CreateNPMPackageForTeam(repository, packageName, owner, superTeamPrefix string,
	private bool, createdAt int64,
) (*core.NPMPackage, error) {
	return db.NPM().CreatePackageForTeam(repository, packageName, owner, superTeamPrefix, private, createdAt)
}

func (db *DB) GetNPMPackage(repository, packageName string) (*core.NPMPackage, error) {
	return db.NPM().GetPackage(repository, packageName)
}

func (db *DB) GetNPMPackageAccess(repository, packageName, username string) (
	exists, private, publishEnabled, member bool, level int, err error,
) {
	return db.NPM().GetPackageAccess(repository, packageName, username)
}

func (db *DB) HasNPMMembership(repository, username string) (bool, error) {
	return db.NPM().HasMembership(repository, username)
}

func (db *DB) ListNPMPackages(repository, username string, administrator, moderator bool, limit, offset int) ([]*core.NPMPackage, int, error) {
	return db.NPM().ListPackages(repository, username, administrator, moderator, limit, offset)
}

func (db *DB) SearchNPMPackages(repository, query, username string, administrator, moderator bool, limit, offset int) ([]*core.NPMPackage, int, error) {
	return db.NPM().SearchPackages(repository, query, username, administrator, moderator, limit, offset)
}

func (db *DB) GetNPMPackageDetails(repository, packageName, username string) (*core.NPMPackageDetails, error) {
	return db.NPM().GetPackageDetails(repository, packageName, username)
}

func (db *DB) RecordNPMPublication(pkg *core.NPMPackage, version *core.NPMVersion,
	tags map[string]string, username string) error {
	return db.NPM().RecordPublication(pkg, version, tags, username)
}

func (db *DB) RollbackNPMPublicationReview(repository, packageName, version string,
	previous *core.NPMPackage, previousTags map[string]string,
) error {
	return db.NPM().RollbackPublicationReview(repository, packageName, version, previous, previousTags)
}

func (db *DB) RecordNPMMirrorPublication(pkg *core.NPMPackage, versions []*core.NPMVersion,
	tags map[string]string) error {
	return db.NPM().RecordMirrorPublication(pkg, versions, tags)
}

func (db *DB) UpdateNPMTarballSize(repository, tarballPath string, size int64) error {
	return db.NPM().UpdateTarballSize(repository, tarballPath, size)
}

func (db *DB) UpdateNPMPNPRMetadata(repository, packageName, version, pnprPath, tarShasum, tarIntegrity string,
	tarSize, zstSize int64, ready bool) error {
	return db.NPM().UpdatePNPRMetadata(repository, packageName, version, pnprPath, tarShasum, tarIntegrity, tarSize, zstSize, ready)
}

func (db *DB) UpdateNPMMirrorArtifact(repository, packageName, version, shasum, integrity string, size int64,
	pnprPath, tarShasum, tarIntegrity string, tarSize, zstSize int64, pnprReady, upstreamIsPNPR bool) error {
	return db.NPM().UpdateMirrorArtifact(repository, packageName, version, shasum, integrity, size,
		pnprPath, tarShasum, tarIntegrity, tarSize, zstSize, pnprReady, upstreamIsPNPR)
}

func (db *DB) ListPendingNPMPNPRVersions(repository string, limit int) ([]*core.NPMVersion, error) {
	return db.NPM().ListPendingPNPRVersions(repository, limit)
}

func (db *DB) SetNPMDistTag(repository, packageName, tag, version, actor string, expectedRevision int64) error {
	return db.NPM().SetDistTag(repository, packageName, tag, version, actor, expectedRevision)
}

func (db *DB) DeleteNPMDistTag(repository, packageName, tag, actor string, expectedRevision int64) error {
	return db.NPM().DeleteDistTag(repository, packageName, tag, actor, expectedRevision)
}

func (db *DB) SetNPMVersionDeprecated(repository, packageName, version, deprecated, actor string,
	expectedRevision int64) error {
	return db.NPM().SetVersionDeprecated(repository, packageName, version, deprecated, actor, expectedRevision)
}

func (db *DB) UpdateNPMPackument(repository, packageName, actor string, expectedRevision int64,
	deprecations, tags map[string]string) error {
	return db.NPM().UpdatePackument(repository, packageName, actor, expectedRevision, deprecations, tags)
}

func (db *DB) UnpublishNPMVersion(repository, packageName, version, actor string,
	expectedRevision int64) (string, error) {
	return db.NPM().UnpublishVersion(repository, packageName, version, actor, expectedRevision)
}

func (db *DB) UpdateNPMPackageDescription(repository, packageName, description, actor string) error {
	return db.NPM().UpdatePackageDescription(repository, packageName, description, actor)
}

func (db *DB) SetNPMPackagePrivate(repository, packageName, actor string, private bool) error {
	return db.NPM().SetPackagePrivate(repository, packageName, actor, private)
}

func (db *DB) SetNPMPackageArchived(repository, packageName, actor string, archived bool) error {
	return db.NPM().SetPackageArchived(repository, packageName, actor, archived)
}

func (db *DB) DeleteNPMPackage(repository, packageName, actor string, expectedRevision int64) ([]string, error) {
	return db.NPM().DeletePackage(repository, packageName, actor, expectedRevision)
}

func (db *DB) DeleteNPMRepository(repository string) error {
	return db.NPM().DeleteRepository(repository)
}

func (db *DB) ListNPMMembers(repository, packageName string) ([]*core.NPMMember, error) {
	return db.NPM().ListMembers(repository, packageName)
}

func (db *DB) CreateNPMInvitations(invitations []*core.NPMInvitation, messages []*core.UserMessage) error {
	return db.NPM().CreateInvitations(invitations, messages)
}

func (db *DB) RespondNPMInvitation(id, recipient, repository string, accept bool, actedAt int64) error {
	return db.NPM().RespondInvitation(id, recipient, repository, accept, actedAt)
}

func (db *DB) ForceAddNPMMembers(repository, packageName, actor string, usernames []string, level int) error {
	return db.NPM().ForceAddMembers(repository, packageName, actor, usernames, level)
}

func (db *DB) SetNPMMemberLevel(repository, packageName, actor, username string, level int) error {
	return db.NPM().SetMemberLevel(repository, packageName, actor, username, level)
}

func (db *DB) RemoveNPMMember(repository, packageName, actor, username string) error {
	return db.NPM().RemoveMember(repository, packageName, actor, username)
}

func (db *DB) RemoveNPMMembers(repository, packageName, actor string, usernames []string) error {
	return db.NPM().RemoveMembers(repository, packageName, actor, usernames)
}
