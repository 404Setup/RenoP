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
	"renop/internal/config"
	"renop/internal/mail"
)

// TokenDB manages named access tokens.
type TokenDB interface {
	GetTokenByName(name string) (*AccessToken, error)
	GetTokenByEmail(email string) (*AccessToken, error)
	GetTokenBySecret(secret string) (*AccessToken, error)
	GetAllTokens() ([]*AccessToken, error)
	UpdateToken(name string, updateFn func(*AccessToken)) error
	CountTokens() (uint64, error)
	SaveToken(token *AccessToken) error
	CreateToken(token *AccessToken, nickname string, changedAt int64) error
	DeleteToken(name string) error
	RenameToken(oldName, newName string, token *AccessToken) error
	SearchTokenNames(prefix string, limit int, now int64, includePrivate bool) ([]string, error)
}

// AccountDB manages account profiles, bans, retirement lifecycle, and avatars.
type AccountDB interface {
	SetAccountBan(username string, ban *AccountBan, banIPs ...bool) error
	GetAccountBanStatus(username string) (*AccountBanStatus, error)
	IsIPBanned(ip string) (bool, error)
	BanAccountIP(username, ip string) error
	UnbanAccountIP(username, ip string) error
	IsAccountIPBanned(username, ip string) (bool, error)
	ListAccountBannedIPs(username string) ([]string, error)
	GetAccountRetirementPlan(username string) (*AccountRetirementPlan, error)
	RetireAccount(username string, retiredAt int64) error
	GetAccountRetirementStatus(username string) (*AccountRetirementStatus, error)
	ReleaseRetiredAccountEmail(username string, releasedAt int64) error
	PurgeRetiredAccountAuditLogs(username string, purgedAt int64) error
	CleanupRetiredAccountData(now int64, limit int) error
	SetUserProfilePrivacy(username, session, userID string, private bool) error
	GetUserProfile(username string) (*UserProfile, error)
	GetUserProfileByID(userID string) (*UserProfile, error)
	GetUserProfiles(usernames []string) (map[string]*UserProfile, error)
	GetAccountNamesByIDs(userIDs []string) ([]string, error)
	GetUserAvatar(username string) (*UserAvatar, error)
	PutUserAvatar(username string, avatar *UserAvatar) error
	DeleteUserAvatar(username string) error
	ListUserPackageMemberships(userID, format, viewer string, moderatedRepositories []string) ([]*UserPackageMembership, error)
	UpdateUserProfileLinks(username string, links UserProfileLinks, updatedAt int64) (*UserProfile, error)
	UpdateUserProfile(oldUsername, newUsername, nickname string, token *AccessToken, changedAt int64, changes AccountTokenChanges) (*UserProfile, error)
	SetUserLocale(username, session, language, userID string) error
	GetEmailLocale(email string) (string, error)
}

// APITokenDB manages user-scoped granular API tokens.
type APITokenDB interface {
	ListAPITokens(username string) ([]*APIToken, error)
	CreateAPIToken(username string, token *APIToken, secretHash string) error
	UpdateAPIToken(username, tokenID, name string, scopes []string, targets map[string][]string) (*APIToken, error)
	RotateAPIToken(username, tokenID, newSecretHash string) (*APIToken, error)
	DeleteAPIToken(username, tokenID string) error
	SetAPITokenDisabled(username, tokenID string, disabled bool) error
	GetAPITokenByHash(secretHash, username string) (*APITokenCredential, error)
	GetAPITokenByID(username, tokenID string) (*APIToken, error)
	CountAPITokens(username string) (int, error)
	CountAPITokensByUsername() (map[string]int, error)
}

// SessionDB manages browser and API session lifetimes and OAuth grants.
type SessionDB interface {
	GetSession(sessionToken string) (*Session, error)
	SaveSession(session *Session, sessionToken string) error
	GetSessionOAuthGrant(sessionToken string) (*SessionOAuthGrant, error)
	RevokeOAuthSessions(event OAuthRevocation, now int64) ([]string, error)
	UpdateSessionLastActive(sessionToken string, lastActive int64) error
	DeleteSession(sessionToken string) error
	DeleteSessionsByUsername(username string) error
	ListUserSessions(username, currentSessionToken string) ([]SessionDto, error)
	ListActiveUserSessions(username string, beforeCreatedAt int64, beforeID string, limit int, now int64) ([]SessionDto, error)
	DeleteExpiredSessions(minActiveTimestamp int64) error
	DeleteUserSessionByPublicID(username, publicID, currentSessionToken string) (token string, revoked bool, wasCurrent bool, err error)
	DeleteOtherUserSessions(username, keepSessionToken string) (tokens []string, err error)
	GetActiveSessions(minActiveTimestamp int64) ([]SessionDBDto, error)
	UpdateSessionsUsername(oldUsername, newUsername string) error
}

// FidoDB manages WebAuthn / FIDO2 security keys and sign counts.
type FidoDB interface {
	ListFidoDevices(username string) ([]*FidoDevice, error)
	GetFidoDeviceByCredentialID(credentialID []byte) (*FidoDevice, error)
	SaveFidoDevice(device *FidoDevice) error
	UpdateFidoSignCount(credentialID []byte, signCount uint32) error
	UpdateFidoDeviceState(credentialID []byte, signCount uint32, backupState bool, backupEligible bool) error
	DeleteFidoDevice(username, deviceID string) error
	DeleteFidoDevicesByUsername(username string) error
}

// AuthSecurityDB manages passwords, multi-factor authentication, recovery codes, registrations, and OAuth identities.
type AuthSecurityDB interface {
	GetAccountSecurity(username string) (*AccountSecurity, error)
	GetMFAState(username string) (*MFAState, error)
	UpdateMFA(username, snapshot, secret string, passkey bool, lastStep int64, keepSession string) error
	ConsumeMFACode(username, revision string, step, now int64) error
	PasswordLoginEnabled(username string) (bool, error)
	UpdateAccountEmail(username, email string, updatedAt int64) (*AccountSecurity, error)
	QueueAccountEmailChange(username, session string, job *mail.Job, codeHash, key, ip string, rate mail.Rate, alias ...bool) error
	DeleteAccountEmailAlias(username, session, email string, now int64) (*AccountSecurity, error)
	ConfirmAccountEmailChange(username, session, email, codeHash string, now int64) (*AccountSecurity, error)
	UpdateAccountEmailFromSession(username, session, email, snapshot string, now int64, providerEmails ...ProviderEmail) (*AccountSecurity, error)
	SetPasswordLoginEnabled(username string, enabled bool, updatedAt int64) (*AccountSecurity, error)
	SetAccountPassword(username, passwordHash string, updatedAt int64) error
	ChangeAccountPassword(change PasswordChange) error
	VerifyAccountSecurity(change PasswordChange) error
	ReplaceRecoveryCodes(username string, codes []RecoveryCodeHash) error
	GetRecoveryCodes(identifier string, selectorHashes []string) (string, []RecoveryCodeRecord, error)
	QueueEmailPasswordReset(job *mail.Job, codeHash, key, ip string, rate mail.Rate) (bool, error)
	QueueEmailLogin(job *mail.Job, codeHash, key, ip string, rate mail.Rate) (bool, error)
	ConfirmEmailLogin(email, submittedHash string, now int64) (string, string, error)
	ResetPasswordWithEmailCode(email, codeHash, passwordHash string, updatedAt int64) (string, error)
	ResetPasswordWithRecoveryCodes(identifier string, selectorHashes []string, passwordHash string, updatedAt int64) (string, error)
	CleanRegistrations(now int64) error
	CheckRegistrationIP(ipHash string, cfg config.RegistrationConfig, now int64) error
	BeginRegistration(pending *PendingRegistration, job *mail.Job, key, ip string, rate mail.Rate, cfg config.RegistrationConfig) error
	QueueProviderRegistrationEmail(idHash, ipHash, codeHash string, job *mail.Job, key, ip string, rate mail.Rate, cfg config.RegistrationConfig) error
	GetPendingRegistration(idHash string, now int64) (*PendingRegistration, error)
	RegisterAccount(request AccountRegistration, cfg config.RegistrationConfig, now int64) (*RegistrationProfile, error)
	GetGitHubIdentity(username string) (*GitHubIdentity, error)
	GetOAuthIdentities(username string) ([]OAuthIdentity, error)
	GetOAuthIdentity(identity OAuthIdentity) (*OAuthIdentity, error)
	RefreshOAuthIdentity(userID string, identity OAuthIdentity, now int64) error
	LinkOAuthIdentity(username, session, snapshot string, identity OAuthIdentity, now int64) error
	DeleteOAuthIdentity(username, session, provider string, now int64) error
	GetGitHubIdentityByProviderID(githubUserID int64) (*GitHubIdentity, error)
	StoreGitHubIdentity(userID string, githubUserID int64, githubLogin string, principals []GitHubPrincipal, authorizedAt int64, emails ...ProviderEmail) error
	LinkGitHubIdentity(username, session, snapshot string, githubUserID int64, githubLogin string, principals []GitHubPrincipal, authorizedAt int64, emails ...ProviderEmail) error
	RefreshGitHubIdentity(userID string, githubUserID int64, githubLogin string, principals []GitHubPrincipal, authorizedAt int64, emails ...ProviderEmail) error
	DeleteGitHubIdentity(username string) error
	GetRecentGitHubPrincipal(username, login string, authorizedAfter int64) (*GitHubPrincipal, error)
}
