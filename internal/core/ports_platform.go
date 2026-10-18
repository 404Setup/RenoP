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

import (
	"context"

	"renop/internal/config"
	"renop/internal/mail"
)

// SystemDB provides database statistics, migrations, and instance repository configuration.
type SystemDB interface {
	MigrateLegacyUUIDs(ctx context.Context) (int64, error)
	GetDatabaseStats() (*DatabaseStats, error)
	CleanupUnimportantData() (*DatabaseCleanupResult, error)
	GetRepositorySettings() (*config.MavenSettings, error)
	SaveRepositorySettings(settings config.MavenSettings) error
}

// GPGDB manages GPG public keys, detached signatures, and asynchronous release verification.
type GPGDB interface {
	FindGPGPublicKeys(identifier string) ([]*GPGPublicKey, error)
	GetGPGPublicKey(fingerprint string) (*GPGPublicKey, error)
	ListUserGPGKeys(username string) ([]*UserGPGKey, error)
	RegisterUserGPGKey(username, requestedID string, key *GPGPublicKey, aliases []string) error
	RefreshGPGPublicKey(key *GPGPublicKey, aliases []string) error
	DeleteUserGPGKey(username, fingerprint string) error
	SaveGPGSignature(signature *GPGSignature) error
	GetGPGSignature(artifactKey string) (*GPGSignature, error)
	GetGPGSignatures(artifactKeys []string) ([]*GPGSignature, error)
	DeleteGPGSignature(artifactKey string) error
	DeleteGPGSignaturesByPrefix(repository, artifactPathPrefix string) error
	DeleteGPGSignaturesByRepository(repository string) error
	SaveGPGRelease(release *GPGRelease) error
	GetActiveGPGRelease(activeKey string) (*GPGRelease, error)
	ClaimNextGPGRelease(optionalReadyBefore int64) (*GPGRelease, error)
	ListGPGReleases(username string, limit, offset int) ([]*GPGRelease, int, error)
	ListPendingGPGReleases() ([]*GPGRelease, error)
	CountPendingGPGReleases(username string) (int, int, error)
	ResetValidatingGPGReleases() error
}

// AuditDB manages persistent security audit log entries.
type AuditDB interface {
	SaveAuditLog(entry *AuditLogEntry) error
	GetAuditLogs(username string, limit, offset int) ([]*AuditLogEntry, int, error)
	FilterAuditLogs(filter AuditLogFilter, limit, offset int) ([]*AuditLogEntry, int, error)
	DeleteAuditLogsByUsername(username string) error
	ClearGlobalAuditLogs() error
	CleanExpiredAuditLogs(retentionDays int, maxRows int) error
}

// MailDB manages durable mail queues, provider leases, and accounting.
type MailDB interface {
	AcquireMailLease(owner string, now int64) (mail.Control, bool, error)
	ReleaseMailLease(owner string) error
	QueueMailJob(job *mail.Job, key, ip string, rate mail.Rate) (bool, error)
	GetMailJob(id, key string) (*mail.Job, error)
	ListMailJobs(userID, status, key string, limit, offset int) ([]*mail.Job, int, error)
	NextMailJob(key string, now int64) (*mail.Job, error)
	LoadMailAccount(id, key string) (mail.AccountState, error)
	SaveMailAccount(owner, id, key string, state mail.AccountState, now int64) error
	SaveMailAttempt(owner, key string, job *mail.Job, state *mail.AccountState, nextSendAt int64) error
	RecoverMailAttempts(owner string, now int64) error
	AdvanceMailAuditCursor(owner string, cursor, now int64) error
	MailAuditEvents(cursor int64) ([]*AuditLogEntry, error)
	MailMessageEvents(since int64) ([]*UserMessage, error)
	AcknowledgeMailMessage(id string, now int64) error
	PreviousMailLoginIP(username string, before int64) (string, error)
	CleanMailData(now int64, accountIDs []string) error
}

// MessageDB manages user notification messages and actionable invitations.
type MessageDB interface {
	SaveMessages(messages []*UserMessage) error
	SaveMessageIfAbsent(message *UserMessage) (bool, error)
	ListMessages(username string, limit int, beforeCreatedAt int64, beforeID string, now int64, sessionID string) ([]*UserMessage, error)
	CountUnreadMessages(username string, now int64, sessionID string) (int, error)
	GetUserMessage(id, username string, now int64, sessionID string) (*UserMessage, error)
	MarkMessageRead(id, username string, readAt int64, sessionID string) (bool, error)
	MarkAllMessagesRead(username string, readAt int64, sessionID string) (int64, error)
	TransitionMessageAction(id, username, expectedStatus, newStatus string, actedAt int64) (bool, error)
	DeleteUserMessage(id, username string, sessionID string) (bool, error)
	DeleteUserMessages(username string, sessionID string) (int64, error)
	DeleteMessagesByDedupeKey(dedupeKey string) (int64, error)
}

// PublicationQuotaDB manages publication rate limit quotas and reservation transactions.
type PublicationQuotaDB interface {
	GetPublicationQuotaStatus(subject PublicationQuotaSubject, defaults PublicationQuotaLimits, now int64) (*PublicationQuotaStatus, error)
	SetPublicationQuotaOverride(subject PublicationQuotaSubject, override PublicationQuotaOverride, updatedAt int64) error
	ReservePublicationQuota(subject PublicationQuotaSubject, defaults PublicationQuotaLimits, delta PublicationQuotaDelta, now, expiresAt int64) (*PublicationQuotaReservation, error)
	CommitPublicationQuotaReservation(id string, committedAt int64) error
	ReleasePublicationQuotaReservation(id string) error
	CleanExpiredPublicationQuotaReservations(now int64) error
}

// SuperTeamDB manages multi-repository organizational teams, limits, and team invitations.
type SuperTeamDB interface {
	GetSuperTeamLimitStatus(username string, globalCreateLimit, globalJoinLimit int) (*SuperTeamLimitStatus, error)
	SetSuperTeamLimitOverride(username string, createLimit, joinLimit *int, updatedAt int64) error
	CreateSuperTeam(team *SuperTeam, owner string, globalCreateLimit, globalJoinLimit int) error
	ListSuperTeams(username string, administrator bool, limit, offset int) ([]*SuperTeam, int, error)
	ListVisibleUserSuperTeams(userID, viewer string, administrator, moderator bool, limit, offset int) ([]*UserSuperTeamMembership, int, error)
	ListSuperTeamResources(options SuperTeamResourceListOptions) ([]*SuperTeamResource, int, error)
	ListManageableSuperTeams(username string, minimumRole, limit, offset int) ([]*SuperTeam, int, error)
	GetSuperTeamRole(prefix, username string) (int, error)
	GetSuperTeamDetails(prefix, username string, administrator, moderator bool) (*SuperTeamDetails, error)
	GetPublicSuperTeamDetails(prefix, username string, administrator, moderator bool) (*SuperTeamDetails, error)
	ListSuperTeamReviewerNames(prefix string) ([]string, error)
	UpdateSuperTeam(prefix, actor, name, description string, links PublicLinks, administrator bool, updatedAt int64) error
	DeleteSuperTeam(prefix, actor string, administrator bool, actedAt int64) error
	CreateSuperTeamInvitations(invitations []*SuperTeamInvitation, messages []*UserMessage) error
	ForceAddSuperTeamMembers(prefix, actor string, usernames []string, level, globalCreateLimit, globalJoinLimit int, actedAt int64) error
	RespondSuperTeamInvitation(id, recipient string, accept bool, globalJoinLimit int, actedAt int64) error
	SetSuperTeamMemberLevel(prefix, actor, target string, level int, administrator bool) error
	SetSuperTeamMemberVisibility(prefix, username string, visible bool) error
	RemoveSuperTeamMember(prefix, actor, target string, administrator bool, actedAt int64) error
	CleanExpiredSuperTeamInvitations(now int64) error
	CreateSuperTeamTransferReview(request SuperTeamTransferRequest, actor string, administrator bool, createdAt int64) (*ReviewTask, error)
}

// TicketDB manages moderation review tasks, dispute tickets, and conversation messages.
type TicketDB interface {
	CreateOrUpdatePublicationReview(request PublicationReviewRequest) (*PublicationReviewResult, error)
	ListReviewTasks(options ReviewTaskListOptions) ([]*ReviewTask, int, error)
	TransitionTicket(id, actor, session string, action TicketAction, at int64) (*ReviewTask, error)
	CreateTicket(request TicketRequest, actor, session string, at int64) (*ReviewTask, error)
	GetTicket(id, actor string) (*ReviewTask, error)
	AddTicketMessage(msg *TicketMessage, actor, session string) error
	ListTicketMessages(taskID, before string, limit int) ([]*TicketMessage, string, error)
	GetReviewTask(id string) (*ReviewTask, error)
	ListReviewTaskFiles(id string) ([]*ReviewFile, error)
	GetReviewTaskPayload(id string) ([]byte, error)
	ListPendingPublicationReviewFiles() ([]*ReviewFile, error)
	IsPublicationReviewPathPending(repository, path string) (bool, error)
	HasPendingPublicationReviews(repository string) (bool, error)
	ListPublicationReviews(repository, resourceType, resourceName string) ([]*ReviewTask, error)
	AdvancePackageCreationReview(id, actor string, advancedAt int64) (*ReviewTask, error)
	DecideReviewTask(id, actor, decision, reason string, decidedAt int64) (*ReviewTask, error)
	CancelReviewTask(id, actor string, cancelledAt int64) (*ReviewTask, error)
	CreateMavenRestoreReview(repository, groupID, artifactID, actor, session string, createdAt int64) (*ReviewTask, error)
	CreateGitRepoRegistrationTask(repository, targetRepo, superTeamPrefix, actor, session string, createdAt int64) (*ReviewTask, error)
	CreateGitRepoQuotaTask(repository, targetRepo, superTeamPrefix, actor, session string, payload []byte, cooldownHours int, createdAt int64) (*ReviewTask, error)
	GetLastGitRepoQuotaRequestTime(repository, targetRepo string) (int64, error)
}

// DownloadStatisticsDB manages recording and aggregating download traffic metrics.
type DownloadStatisticsDB interface {
	BatchIncrementDownloadStatistics(events []*DownloadStatisticDelta) error
	ResetDownloadStatistics(repository string) error
	QueryDownloadStatistics(query DownloadStatisticsQuery) (*DownloadStatisticsPage, error)
	EnsureDownloadStatisticsMigrated() (int64, error)
	ListKnownStatisticsRepositories() ([]string, error)
	ListUserOwnedStatisticsScopes(userID, username string) ([]*StatisticsScopeTeam, []*StatisticsScopePackage, error)
	ResolveTeamStatisticsPackages(userID, username string, isManager bool, teamPrefix string) (bool, []*StatisticsScopePackage, error)
	ResolveStatisticsDefaultHasData(allRepositories bool, repositories []string, packages []*StatisticsScopePackage) (bool, error)
	QueryDetailedStatisticsReport(query StatisticsReportQuery) (*StatisticsReport, error)
}

// TrafficQuotaDB manages user-specific traffic quota overrides.
type TrafficQuotaDB interface {
	GetTrafficQuotaUserOverride(username string) (*TrafficQuotaUserOverride, error)
	SetTrafficQuotaUserOverride(username string, override *TrafficQuotaUserOverride, updatedAt int64) error
	DeleteTrafficQuotaUserOverride(username string) error
}

// IPDatabaseDB provides storage for IP query cache isolated by vendor.
type IPDatabaseDB interface {
	GetCachedIP(vendor, ip string) (*IPCacheRecord, error)
	SaveCachedIP(record *IPCacheRecord) error
	ClearIPQueryCache(vendor string) error
}
