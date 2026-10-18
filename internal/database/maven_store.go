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
	"strings"
	"time"

	"renop/internal/core"
)

// MavenStore encapsulates database operations for Maven domains, artifacts, publications, and versions.
type MavenStore struct {
	db *DB
}

// Maven returns the Maven domain and artifact storage subsystem.
func (db *DB) Maven() *MavenStore {
	return &MavenStore{db: db}
}

const maxMavenDomainsPerOwner = 64

func sanitizeMavenRepository(value string) string {
	return SanitizeInputString(strings.ToLower(strings.TrimSpace(value)), 64)
}

func sanitizeMavenDomain(value string) string {
	return SanitizeInputString(strings.ToLower(strings.TrimSpace(value)), 253)
}

func sanitizeMavenUsername(value string) string {
	return SanitizeInputString(strings.ToLower(strings.TrimSpace(value)), 255)
}

const mavenDomainSelectPrefix = `d.repository, d.domain, d.verification_type, d.verification_host,
	d.verification_code, d.super_team_prefix, d.verified, d.created_at, d.verified_at, d.last_check_at,
	d.closed_at, d.release_at, d.claim_status, d.claim_verified_at,
	d.provider_type, d.provider_id, d.health_status, d.health_checked_at, d.health_next_check_at,
	d.health_expires_at, d.health_locked_at, d.health_release_at, d.health_lock_reason,
	COALESCE(m.permission_level, 0), CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END,
	COALESCE(stm.role_level, 0), CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END,`

const mavenDomainSelectSuffix = `,
	(SELECT COUNT(DISTINCT a.repository) FROM maven_artifacts a WHERE a.domain = d.domain),
	(SELECT COUNT(*) FROM maven_domain_members dm WHERE dm.repository = d.repository AND dm.domain = d.domain)`

const mavenDomainSelectColumns = mavenDomainSelectPrefix + `
	(SELECT COUNT(*) FROM maven_artifacts a WHERE a.domain = d.domain)` + mavenDomainSelectSuffix

const mavenRepositoryDomainSelectColumns = mavenDomainSelectPrefix + `
	catalog.artifact_count` + mavenDomainSelectSuffix

const mavenGlobalPermissionSQL = `CASE WHEN stm.user_id IS NULL THEN -1
	WHEN stm.role_level = 1 THEN 0 WHEN stm.role_level = 2 THEN 2 ELSE stm.role_level END`

const mavenEffectivePermissionSQL = `CASE WHEN COALESCE(m.permission_level, -1) >= (` + mavenGlobalPermissionSQL + `)
	THEN COALESCE(m.permission_level, -1) ELSE (` + mavenGlobalPermissionSQL + `) END`

type mavenDomainScanner interface {
	Scan(dest ...any) error
}

func scanMavenDomain(scanner mavenDomainScanner) (*core.MavenDomain, error) {
	domain := &core.MavenDomain{Health: &core.MavenDomainHealth{}}
	var verified, explicitLevel, explicitMember, superRole, superMember int
	if err := scanner.Scan(&domain.Repository, &domain.Domain, &domain.VerificationType,
		&domain.VerificationHost, &domain.VerificationCode, &domain.SuperTeamPrefix, &verified,
		&domain.CreatedAt, &domain.VerifiedAt, &domain.LastCheckAt, &domain.ClosedAt, &domain.ReleaseAt,
		&domain.ClaimStatus, &domain.ClaimVerifiedAt, &domain.Health.ProviderType, &domain.Health.ProviderID,
		&domain.Health.Status, &domain.Health.CheckedAt, &domain.Health.NextCheckAt, &domain.Health.ExpiresAt,
		&domain.Health.LockedAt, &domain.Health.ReleaseAt, &domain.Health.LockReason, &explicitLevel, &explicitMember,
		&superRole, &superMember, &domain.ArtifactCount, &domain.RepositoryCount, &domain.MemberCount); err != nil {
		return nil, err
	}
	domain.Verified = verified != 0
	domain.Released = domain.ClosedAt > 0 && domain.ReleaseAt > 0 && domain.ReleaseAt <= time.Now().UnixMilli()
	domain.Released = domain.Released || (domain.Health.LockedAt > 0 && domain.Health.ReleaseAt > 0 &&
		domain.Health.ReleaseAt <= time.Now().UnixMilli())
	domain.PermissionLevel, domain.Member = effectiveBoundPermission(
		explicitLevel, explicitMember != 0, superRole, superMember != 0)
	return domain, nil
}

// EnsureMirroredMavenDomain records an unverified namespace discovered through an upstream mirror.
func (db *DB) EnsureMirroredMavenDomain(domain string, createdAt int64) error {
	return db.Maven().EnsureMirroredMavenDomain(domain, createdAt)
}

// EnsureImportedMavenDomain records a verified namespace discovered in a legacy repository.
func (db *DB) EnsureImportedMavenDomain(domain *core.MavenDomain) error {
	return db.Maven().EnsureImportedMavenDomain(domain)
}

// IsMavenRepositoryUpgraded reports whether legacy Maven content was cataloged.
func (db *DB) IsMavenRepositoryUpgraded(repository string) (bool, error) {
	return db.Maven().IsMavenRepositoryUpgraded(repository)
}

// MarkMavenRepositoryUpgraded records a completed legacy catalog import.
func (db *DB) MarkMavenRepositoryUpgraded(repository string, completedAt int64) error {
	return db.Maven().MarkMavenRepositoryUpgraded(repository, completedAt)
}

// CreateMavenDomain creates a global namespace and its initial L4 owner atomically.
func (db *DB) CreateMavenDomain(domain *core.MavenDomain, owner string) error {
	return db.Maven().CreateMavenDomain(domain, owner)
}

// ListMavenDomains lists verified public domains plus domains visible to the caller.
func (db *DB) ListMavenDomains(username string, includeAll bool) ([]*core.MavenDomain, error) {
	return db.Maven().ListMavenDomains(username, includeAll)
}

// ListManagedMavenDomains returns one filtered page for the account domain-management view.
func (db *DB) ListManagedMavenDomains(options core.MavenDomainListOptions) ([]*core.MavenDomain, int, error) {
	return db.Maven().ListManagedMavenDomains(options)
}

// ListMavenRepositoryDomains lists verified global namespaces that contain artifacts in one repository.
func (db *DB) ListMavenRepositoryDomains(repository, username string, moderator bool) ([]*core.MavenDomain, error) {
	return db.Maven().ListMavenRepositoryDomains(repository, username, moderator)
}

// SearchMavenRepositoryDomains returns a bounded domain page containing artifacts in one repository.
func (db *DB) SearchMavenRepositoryDomains(repository, query, username string, moderator bool, limit int) ([]*core.MavenDomain, int, error) {
	return db.Maven().SearchMavenRepositoryDomains(repository, query, username, moderator, limit)
}

// GetMavenDomainDetails returns one domain and its current team.
func (db *DB) GetMavenDomainDetails(domain, username string) (*core.MavenDomainDetails, error) {
	return db.Maven().GetMavenDomainDetails(domain, username)
}

// ReserveMavenVerificationAttempt rate-limits and records one external verification check.
func (db *DB) ReserveMavenVerificationAttempt(domain, actor string, administrator bool, checkedAt, minimumPrevious int64) error {
	return db.Maven().ReserveMavenVerificationAttempt(domain, actor, administrator, checkedAt, minimumPrevious)
}

// MarkMavenDomainVerified completes verification only if the assigned code still matches.
func (db *DB) MarkMavenDomainVerified(domain, code string, verifiedAt int64, health *core.MavenDomainHealth) error {
	return db.Maven().MarkMavenDomainVerified(domain, code, verifiedAt, health)
}

// CloseMavenDomain makes a namespace read-only and reserves it for 31 days before another claim is accepted.
func (db *DB) CloseMavenDomain(domain, actor string, administrator bool, closedAt int64) error {
	return db.Maven().CloseMavenDomain(domain, actor, administrator, closedAt)
}

// ForceDeleteMavenDomain permanently removes a domain record without the 31-day reservation lock.
func (db *DB) ForceDeleteMavenDomain(domain, actor string) error {
	return db.Maven().ForceDeleteMavenDomain(domain, actor)
}

// ReviewMavenDomainClaim activates or rejects a released-domain claim after ownership proof.
func (db *DB) ReviewMavenDomainClaim(expected *core.MavenDomain, health *core.MavenDomainHealth, actor, decision string, reviewedAt int64) error {
	return db.Maven().ReviewMavenDomainClaim(expected, health, actor, decision, reviewedAt)
}

// HasMavenMembership reports whether a user belongs to any global Maven domain.
func (db *DB) HasMavenMembership(username string) (bool, error) {
	return db.Maven().HasMavenMembership(username)
}

// RecordMavenPublication upserts one catalog artifact and version after storage publication.
func (db *DB) RecordMavenPublication(artifact *core.MavenArtifact, version *core.MavenVersion) error {
	return db.Maven().RecordMavenPublication(artifact, version)
}

// MavenArtifactExists reports whether a local or mirrored catalog package already exists.
func (db *DB) MavenArtifactExists(repository, groupID, artifactID string) (bool, error) {
	return db.Maven().MavenArtifactExists(repository, groupID, artifactID)
}

// RecordMavenMirrorPublication upserts catalog metadata for a version fetched from an upstream mirror.
func (db *DB) RecordMavenMirrorPublication(artifact *core.MavenArtifact, version *core.MavenVersion) error {
	return db.Maven().RecordMavenMirrorPublication(artifact, version)
}

// RecordMavenReleasedPublication imports missing index metadata before a released domain changes hands.
func (db *DB) RecordMavenReleasedPublication(expected *core.MavenDomain, artifact *core.MavenArtifact, version *core.MavenVersion) error {
	return db.Maven().RecordMavenReleasedPublication(expected, artifact, version)
}

// ListMavenArtifacts returns a bounded catalog page and total count.
func (db *DB) ListMavenArtifacts(repository, domain, query string, limit, offset int) ([]*core.MavenArtifact, int, error) {
	return db.Maven().ListMavenArtifacts(repository, domain, query, limit, offset)
}

// ListMavenDomainArtifacts returns one bounded domain catalog across the supplied repositories.
func (db *DB) ListMavenDomainArtifacts(repositories []string, domain string, limit, offset int) ([]*core.MavenArtifact, int, error) {
	return db.Maven().ListMavenDomainArtifacts(repositories, domain, limit, offset)
}

// ListReadableMavenArtifacts applies live membership and locks before counting and paging.
func (db *DB) ListReadableMavenArtifacts(repositories []string, domain, query, username string, moderated []string, limit, offset int) ([]*core.MavenArtifact, int, error) {
	return db.Maven().ListReadableMavenArtifacts(repositories, domain, query, username, moderated, limit, offset)
}

// GetMavenArtifactDetails loads one artifact and all versions.
func (db *DB) GetMavenArtifactDetails(repository, groupID, artifactID string) (*core.MavenArtifactDetails, error) {
	return db.Maven().GetMavenArtifactDetails(repository, groupID, artifactID)
}

// GetMavenArtifactTeamAccess returns effective global-team permission for one bound artifact.
func (db *DB) GetMavenArtifactTeamAccess(repository, groupID, artifactID, username string) (
	superTeamPrefix string, member bool, level int, err error,
) {
	return db.Maven().GetMavenArtifactTeamAccess(repository, groupID, artifactID, username)
}

// UpdateMavenArtifactDescription updates the short catalog description.
func (db *DB) UpdateMavenArtifactDescription(repository, groupID, artifactID, description string) error {
	return db.Maven().UpdateMavenArtifactDescription(repository, groupID, artifactID, description)
}

// UpdateMavenArtifactReadme updates bounded Markdown documentation for one catalog artifact.
func (db *DB) UpdateMavenArtifactReadme(repository, groupID, artifactID, readme string) error {
	return db.Maven().UpdateMavenArtifactReadme(repository, groupID, artifactID, readme)
}

// DeleteMavenVersionMetadata removes a catalog version after storage deletion.
func (db *DB) DeleteMavenVersionMetadata(repository, groupID, artifactID, version string) error {
	return db.Maven().DeleteMavenVersionMetadata(repository, groupID, artifactID, version)
}

// RollbackMavenPublication removes provisional metadata after a failed durable review decision.
func (db *DB) RollbackMavenPublication(repository, groupID, artifactID, version string) error {
	return db.Maven().RollbackMavenPublication(repository, groupID, artifactID, version)
}

// DeleteMavenRepository deletes repository-local Maven catalog metadata.
func (db *DB) DeleteMavenRepository(repository string) error {
	return db.Maven().DeleteMavenRepository(repository)
}
