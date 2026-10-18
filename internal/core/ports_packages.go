/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package core

// MavenDB manages Maven domain ownership, verification health, publication records, and domain memberships.
type MavenDB interface {
	CreateMavenDomain(domain *MavenDomain, owner string) error
	ListMavenDomains(username string, includeAll bool) ([]*MavenDomain, error)
	ListManagedMavenDomains(options MavenDomainListOptions) ([]*MavenDomain, int, error)
	ListMavenRepositoryDomains(repository, username string, moderator bool) ([]*MavenDomain, error)
	SearchMavenRepositoryDomains(repository, query, username string, moderator bool, limit int) ([]*MavenDomain, int, error)
	GetMavenDomainDetails(domain, username string) (*MavenDomainDetails, error)
	ReserveMavenVerificationAttempt(domain, actor string, administrator bool, checkedAt, minimumPrevious int64) error
	MarkMavenDomainVerified(domain, code string, verifiedAt int64, health *MavenDomainHealth) error
	ListMavenDomainHealthChecks(now int64, limit int) ([]*MavenDomain, error)
	RecordMavenDomainHealth(expected *MavenDomain, health *MavenDomainHealth, releaseAt int64, code string) error
	ReserveMavenRedemptionAttempt(domain, actor, session string, checkedAt, minimumPrevious int64) error
	RedeemMavenDomain(expected *MavenDomain, health *MavenDomainHealth, actor, session string) error
	CloseMavenDomain(domain, actor string, administrator bool, closedAt int64) error
	ForceDeleteMavenDomain(domain, actor string) error
	ReviewMavenDomainClaim(expected *MavenDomain, health *MavenDomainHealth, actor, decision string, reviewedAt int64) error
	RecordMavenReleasedPublication(expected *MavenDomain, artifact *MavenArtifact, version *MavenVersion) error
	HasMavenMembership(username string) (bool, error)
	RecordMavenPublication(artifact *MavenArtifact, version *MavenVersion) error
	RecordMavenMirrorPublication(artifact *MavenArtifact, version *MavenVersion) error
	MavenArtifactExists(repository, groupID, artifactID string) (bool, error)
	ListMavenArtifacts(repository, domain, query string, limit, offset int) ([]*MavenArtifact, int, error)
	ListMavenDomainArtifacts(repositories []string, domain string, limit, offset int) ([]*MavenArtifact, int, error)
	ListReadableMavenArtifacts(repositories []string, domain, query, username string, moderated []string, limit, offset int) ([]*MavenArtifact, int, error)
	GetMavenArtifactDetails(repository, groupID, artifactID string) (*MavenArtifactDetails, error)
	GetMavenArtifactTeamAccess(repository, groupID, artifactID, username string) (string, bool, int, error)
	IsMavenArtifactMember(repository, groupID, artifactID, username string) (bool, error)
	UpdateMavenArtifactDescription(repository, groupID, artifactID, description string) error
	UpdateMavenArtifactReadme(repository, groupID, artifactID, readme string) error
	DeleteMavenVersionMetadata(repository, groupID, artifactID, version string) error
	RollbackMavenPublication(repository, groupID, artifactID, version string) error
	DeleteMavenRepository(repository string) error
	EnsureImportedMavenDomain(domain *MavenDomain) error
	EnsureMirroredMavenDomain(domain string, createdAt int64) error
	IsMavenRepositoryUpgraded(repository string) (bool, error)
	MarkMavenRepositoryUpgraded(repository string, completedAt int64) error
	CreateMavenInvitations(invitations []*MavenInvitation, messages []*UserMessage) error
	ForceAddMavenMembers(domain, actor string, usernames []string, level int) error
	RespondMavenInvitation(id, recipient string, accept bool, actedAt int64) error
	SetMavenMemberLevel(domain, actor, username string, level int) error
	RemoveMavenMember(domain, actor, username string) error
}

// CargoDB manages Cargo package metadata, versions, and crate permissions.
type CargoDB interface {
	GetCargoPackage(repository, normalizedName string) (*CargoPackage, error)
	CargoHasPublishedVersions(repository, normalizedName string) (bool, error)
	GetCargoPackageDetails(repository, normalizedName, username string) (*CargoPackageDetails, error)
	ListCargoPackages(repository, username string, administrator bool) ([]*CargoPackage, error)
	SearchCargoPackages(repository, query, username string, moderator bool, limit, offset int) ([]*CargoPackage, int, error)
	HasCargoPackageMembership(repository, normalizedName, username string) (bool, error)
	HasCargoMembership(repository, username string) (bool, error)
	RecordCargoPublication(pkg *CargoPackage, version *CargoVersion, username string) error
	RollbackCargoPublicationReview(repository, normalizedName, version string, previous *CargoPackage) error
	RecordCargoMirrorPublication(pkg *CargoPackage, version *CargoVersion) error
	SetCargoVersionYanked(repository, normalizedName, version string, yanked, administrator bool) error
	DeleteCargoVersion(repository, normalizedName, version string) error
	SetCargoPackageArchived(repository, normalizedName string, archived, administrator bool) error
	DeleteCargoPackage(repository, normalizedName string, actedAt int64) error
	DeleteCargoRepository(repository string, actedAt int64) error
	CreateCargoInvitations(invitations []*CargoInvitation, messages []*UserMessage) error
	RespondCargoInvitation(id, recipient, repository string, accept bool, actedAt int64) error
	SetCargoMemberLevel(repository, normalizedName, actor, username string, level int) error
	RemoveCargoMember(repository, normalizedName, actor, username string) error
	RemoveCargoMembers(repository, normalizedName, actor string, usernames []string) error
	ForceAddCargoMembers(repository, normalizedName, crateName, actor string, usernames []string, level int) error
}

// NPMDB manages npm packages, dist-tags, packument updates, and package memberships.
type NPMDB interface {
	CreateNPMPackage(repository, packageName, owner string, private bool, createdAt int64) (*NPMPackage, error)
	CreateNPMPackageForTeam(repository, packageName, owner, superTeamPrefix string, private bool, createdAt int64) (*NPMPackage, error)
	GetNPMPackage(repository, packageName string) (*NPMPackage, error)
	GetNPMPackageAccess(repository, packageName, username string) (exists, private, publishEnabled, member bool, level int, err error)
	GetNPMPackageDetails(repository, packageName, username string) (*NPMPackageDetails, error)
	ListNPMPackages(repository, username string, administrator, moderator bool, limit, offset int) ([]*NPMPackage, int, error)
	SearchNPMPackages(repository, query, username string, administrator, moderator bool, limit, offset int) ([]*NPMPackage, int, error)
	HasNPMMembership(repository, username string) (bool, error)
	RecordNPMPublication(pkg *NPMPackage, version *NPMVersion, tags map[string]string, username string) error
	RollbackNPMPublicationReview(repository, packageName, version string, previous *NPMPackage, previousTags map[string]string) error
	RecordNPMMirrorPublication(pkg *NPMPackage, versions []*NPMVersion, tags map[string]string) error
	UpdateNPMTarballSize(repository, tarballPath string, size int64) error
	UpdateNPMPNPRMetadata(repository, packageName, version, pnprPath, tarShasum, tarIntegrity string, tarSize, zstSize int64, ready bool) error
	UpdateNPMMirrorArtifact(repository, packageName, version, shasum, integrity string, size int64, pnprPath, tarShasum, tarIntegrity string, tarSize, zstSize int64, pnprReady, upstreamIsPNPR bool) error
	ListPendingNPMPNPRVersions(repository string, limit int) ([]*NPMVersion, error)
	SetNPMDistTag(repository, packageName, tag, version, actor string, expectedRevision int64) error
	DeleteNPMDistTag(repository, packageName, tag, actor string, expectedRevision int64) error
	SetNPMVersionDeprecated(repository, packageName, version, deprecated, actor string, expectedRevision int64) error
	UpdateNPMPackument(repository, packageName, actor string, expectedRevision int64, deprecations, tags map[string]string) error
	UnpublishNPMVersion(repository, packageName, version, actor string, expectedRevision int64) (string, error)
	UpdateNPMPackageDescription(repository, packageName, description, actor string) error
	SetNPMPackagePrivate(repository, packageName, actor string, private bool) error
	SetNPMPackageArchived(repository, packageName, actor string, archived bool) error
	DeleteNPMPackage(repository, packageName, actor string, expectedRevision int64) ([]string, error)
	DeleteNPMRepository(repository string) error
	ListNPMMembers(repository, packageName string) ([]*NPMMember, error)
	CreateNPMInvitations(invitations []*NPMInvitation, messages []*UserMessage) error
	RespondNPMInvitation(id, recipient, repository string, accept bool, actedAt int64) error
	ForceAddNPMMembers(repository, packageName, actor string, usernames []string, level int) error
	SetNPMMemberLevel(repository, packageName, actor, username string, level int) error
	RemoveNPMMember(repository, packageName, actor, username string) error
	RemoveNPMMembers(repository, packageName, actor string, usernames []string) error
	ApproveNPMPackageCreationReview(id, reviewer, repository, packageName, superTeamPrefix string, private bool, createdAt, decidedAt int64) (*ReviewTask, error)
}

// DockerDB manages Docker container images, tags, manifests, blobs, and repository memberships.
type DockerDB interface {
	GetDockerImage(repository, imageName string) (*DockerRepositoryImage, error)
	CreateDockerImage(repository, imageName, owner string, private bool, createdAt int64) (*DockerRepositoryImage, error)
	CreateDockerImageForTeam(repository, imageName, owner, superTeamPrefix string, private bool, createdAt int64) (*DockerRepositoryImage, error)
	GetDockerImageAccess(repository, imageName, username string) (exists, private, pushEnabled, member bool, level int, err error)
	DockerImageMemberLevels(repository, username string, imageNames []string) (map[string]int, error)
	UpdateDockerImageDescription(repository, imageName, description string) error
	UpdateDockerImageReadme(repository, imageName, readme string) error
	ListDockerImages(repository, last string, limit int) ([]*DockerRepositoryImage, error)
	SearchDockerImages(repository, query string, limit, offset int) ([]*DockerRepositoryImage, int, error)
	GetDockerImageDetails(repository, imageName string, username ...string) (*DockerImageDetails, error)
	GetDockerImageDetailsForViewer(repository, imageName, username string, moderator bool) (*DockerImageDetails, error)
	GetDockerTag(repository, imageName, tag string) (*DockerTag, error)
	ListDockerTags(repository, imageName, last string, limit int) ([]*DockerTag, error)
	ListDockerTagsForViewer(repository, imageName, last string, limit int, username string, moderator bool) ([]*DockerTag, error)
	GetDockerManifest(repository, imageName, digest string) (*DockerManifest, error)
	PutDockerManifest(manifest *DockerManifest, tag string, username string) error
	ApproveDockerPublicationReview(id, reviewer string, manifest *DockerManifest, tag string, decidedAt int64) (*ReviewTask, error)
	ApproveDockerImageCreationReview(id, reviewer, repository, imageName, superTeamPrefix string, private bool, createdAt, decidedAt int64) (*ReviewTask, error)
	CacheDockerManifest(manifest *DockerManifest, tag string) error
	DeleteDockerTag(repository, imageName, tag string) error
	DeleteDockerManifest(repository, imageName, digest string) error
	DeleteDockerImage(repository, imageName string) error
	DeleteDockerRepository(repository string) error
	RecordDockerBlob(repository, digest string, size int64) error
	RecordDockerImageBlob(repository, imageName, digest string) error
	HasDockerBlob(repository, digest string) (bool, int64, error)
	DockerImageReferencesBlob(repository, imageName, digest string) (bool, error)
	DeleteDockerBlob(repository, digest string) error
	EnsureDockerBlobMutable(repository, digest string) error
	EnsureDockerManifestMutable(repository, image, digest, tag string) error
	FilterDockerImageVersions(images []*DockerRepositoryImage, username string, moderator bool) error
	GetDockerRepositoryStats(repository string) (totalImages int64, totalTags int64, totalSize int64, err error)
	IncrementDockerPullCount(repository, imageName string) error
	BatchIncrementDockerPullCount(repository, imageName string, delta int64) error
	HasDockerMembership(repository, username string) (bool, error)
	GetDockerMemberLevel(repository, imageName, username string) (int, error)
	ListDockerMembers(repository, imageName string) ([]*DockerMember, error)
	CreateDockerInvitations(invitations []*DockerInvitation, messages []*UserMessage) error
	RespondDockerInvitation(id, recipient, repository string, accept bool, actedAt int64) error
	SetDockerMemberLevel(repository, imageName, actor, username string, level int) error
	RemoveDockerMember(repository, imageName, actor, username string) error
	RemoveDockerMembers(repository, imageName, actor string, usernames []string) error
	ForceAddDockerMembers(repository, imageName, actor string, usernames []string, level int) error
}

// ResourceLockDB manages exclusive resource locks, package deprecation flags, and path visibility.
type ResourceLockDB interface {
	IsPackageDeprecated(format, repository, packageKey string) (bool, error)
	EnsurePackageMutable(format, repository, packageKey string) error
	DeprecatePackage(format, repository, packageKey string, deprecatedAt int64) error
	SetResourceLock(lock *ResourceLock, actor, session string) error
	DeleteResourceLock(target ResourceLockTarget, source, actor, session string) error
	GetResourceLocks(target ResourceLockTarget, allVersions bool) ([]*ResourceLock, error)
	MavenDomainPathVisibility(repository, username string, moderator bool, paths []string) ([]bool, error)
	GetMavenPathLocks(repository, path string, descendants bool) ([]*ResourceLock, error)
	EnsureResourceMutable(target ResourceLockTarget, allVersions bool) error
	EnsureRepositoryResourcesMutable(repository string) error
	ResourceMetadataVisibility(format, repository, username string, moderator bool, targets []ResourceLockTarget) ([]bool, error)
}
