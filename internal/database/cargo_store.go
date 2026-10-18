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
	"errors"
	"strings"

	"renop/internal/core"
)

const cargoPackageColumns = `repository, normalized_name, package_name, description,
	repository_url, homepage, documentation, super_team_prefix,
	archived, admin_archived, mirrored, created_at, updated_at`

var cargoTeamRemovalSpec = &teamRemovalSpec{
	format:              "Cargo",
	table:               "cargo_members",
	resourceColumn:      "normalized_name",
	manageLevel:         core.CargoPermissionManage,
	ownerLevel:          core.CargoPermissionOwner,
	invalidBatch:        errors.New("cargo member removal batch is invalid"),
	invalidName:         errors.New("cargo member name is invalid"),
	resourceNotFound:    core.ErrCargoPackageNotFound,
	permissionDenied:    core.ErrCargoPermissionDenied,
	ownerCannotLeave:    core.ErrCargoOwnerCannotLeave,
	lastOwner:           core.ErrCargoLastFullMember,
	lock:                lockCargoPackageTeam,
	effectivePermission: cargoEffectivePermissionTx,
}

type cargoPackageScanner interface {
	Scan(dest ...any) error
}

func scanCargoPackage(scanner cargoPackageScanner, includeReadme bool) (*core.CargoPackage, error) {
	result := &core.CargoPackage{}
	var archived, adminArchived, mirrored int
	destinations := []any{
		&result.Repository, &result.NormalizedName, &result.Name, &result.Description,
		&result.RepositoryURL, &result.Homepage, &result.Documentation, &result.SuperTeamPrefix,
		&archived, &adminArchived, &mirrored, &result.CreatedAt, &result.UpdatedAt,
	}
	if includeReadme {
		destinations = append(destinations, &result.Readme)
	}
	if err := scanner.Scan(destinations...); err != nil {
		return nil, err
	}
	result.Archived = archived != 0
	result.AdminArchived = adminArchived != 0
	result.Mirrored = mirrored != 0
	return result, nil
}

func sanitizeCargoKey(repository, normalizedName string) (string, string) {
	repository = strings.ToLower(SanitizeInputString(strings.TrimSpace(repository), 64))
	normalizedName = strings.ToLower(SanitizeInputString(strings.TrimSpace(normalizedName), 64))
	return repository, normalizedName
}

func sanitizeCargoUsername(username string) string {
	return strings.ToLower(SanitizeInputString(strings.TrimSpace(username), maxTokenNameLen))
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// CargoStore coordinates package registration, versioning, search, and member management for Cargo repositories.
type CargoStore struct {
	db *DB
}

// Cargo returns the CargoStore domain accessor.
func (db *DB) Cargo() *CargoStore {
	return &CargoStore{db: db}
}

// Forwarding methods on (*DB) for backward compatibility:

func (db *DB) HasCargoPackageMembership(repository, normalizedName, username string) (bool, error) {
	return db.Cargo().HasPackageMembership(repository, normalizedName, username)
}

func (db *DB) GetCargoPackage(repository, normalizedName string) (*core.CargoPackage, error) {
	return db.Cargo().GetPackage(repository, normalizedName)
}

func (db *DB) CargoHasPublishedVersions(repository, normalizedName string) (bool, error) {
	return db.Cargo().HasPublishedVersions(repository, normalizedName)
}

func (db *DB) GetCargoPackageDetails(repository, normalizedName, username string) (*core.CargoPackageDetails, error) {
	return db.Cargo().GetPackageDetails(repository, normalizedName, username)
}

func (db *DB) ListCargoPackages(repository, username string, administrator bool) ([]*core.CargoPackage, error) {
	return db.Cargo().ListPackages(repository, username, administrator)
}

func (db *DB) SearchCargoPackages(repository, query, username string, moderator bool, limit, offset int) ([]*core.CargoPackage, int, error) {
	return db.Cargo().SearchPackages(repository, query, username, moderator, limit, offset)
}

func (db *DB) HasCargoMembership(repository, username string) (bool, error) {
	return db.Cargo().HasMembership(repository, username)
}

func (db *DB) RecordCargoPublication(pkg *core.CargoPackage, version *core.CargoVersion, username string) error {
	return db.Cargo().RecordPublication(pkg, version, username)
}

func (db *DB) RollbackCargoPublicationReview(repository, normalizedName, version string, previous *core.CargoPackage) error {
	return db.Cargo().RollbackPublicationReview(repository, normalizedName, version, previous)
}

func (db *DB) RecordCargoMirrorPublication(pkg *core.CargoPackage, version *core.CargoVersion) error {
	return db.Cargo().RecordMirrorPublication(pkg, version)
}

func (db *DB) SetCargoVersionYanked(repository, normalizedName, version string, yanked, administrator bool) error {
	return db.Cargo().SetVersionYanked(repository, normalizedName, version, yanked, administrator)
}

func (db *DB) DeleteCargoVersion(repository, normalizedName, version string) error {
	return db.Cargo().DeleteVersion(repository, normalizedName, version)
}

func (db *DB) SetCargoPackageArchived(repository, normalizedName string, archived, administrator bool) error {
	return db.Cargo().SetPackageArchived(repository, normalizedName, archived, administrator)
}

func (db *DB) DeleteCargoPackage(repository, normalizedName string, actedAt int64) error {
	return db.Cargo().DeletePackage(repository, normalizedName, actedAt)
}

func (db *DB) DeleteCargoRepository(repository string, actedAt int64) error {
	return db.Cargo().DeleteRepository(repository, actedAt)
}

func (db *DB) CreateCargoInvitations(invitations []*core.CargoInvitation, messages []*core.UserMessage) error {
	return db.Cargo().CreateInvitations(invitations, messages)
}

func (db *DB) ForceAddCargoMembers(repository, normalizedName, packageName, actor string, usernames []string, level int) error {
	return db.Cargo().ForceAddMembers(repository, normalizedName, packageName, actor, usernames, level)
}

func (db *DB) RespondCargoInvitation(id, recipient, repository string, accept bool, actedAt int64) error {
	return db.Cargo().RespondInvitation(id, recipient, repository, accept, actedAt)
}

func (db *DB) SetCargoMemberLevel(repository, normalizedName, actor, username string, level int) error {
	return db.Cargo().SetMemberLevel(repository, normalizedName, actor, username, level)
}

func (db *DB) RemoveCargoMember(repository, normalizedName, actor, username string) error {
	return db.Cargo().RemoveMember(repository, normalizedName, actor, username)
}

func (db *DB) RemoveCargoMembers(repository, normalizedName, actor string, usernames []string) error {
	return db.Cargo().RemoveMembers(repository, normalizedName, actor, usernames)
}
