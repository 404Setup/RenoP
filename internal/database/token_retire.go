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
	"fmt"
	"strings"
	"time"

	"renop/internal/core"
)

// Delete removes an account and cascades deletions across resources and memberships.
func (s *TokenStore) Delete(name string) error {
	return s.db.deleteToken(name, false, 0)
}

// Retire permanently reserves an account identity and removes its credentials and memberships.
func (s *TokenStore) Retire(name string, retiredAt int64) error {
	if retiredAt <= 0 {
		return core.ErrAccountRetirementBusy
	}
	return s.db.deleteToken(name, true, retiredAt)
}

// RetireWithErasure permanently reserves an account identity and erases audit/traffic personal data.
func (s *TokenStore) RetireWithErasure(name string, retiredAt int64) error {
	if retiredAt <= 0 {
		return core.ErrAccountRetirementBusy
	}
	s.db.auditWriteMu.Lock()
	defer s.db.auditWriteMu.Unlock()
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	return s.db.deleteTokenWithErasure(name, true, retiredAt, true)
}

func (db *DB) deleteToken(name string, retire bool, retiredAt int64) error {
	return db.deleteTokenWithErasure(name, retire, retiredAt, false)
}

func (db *DB) deleteTokenWithErasure(name string, retire bool, retiredAt int64, erasePersonalData bool) error {
	if db == nil || db.SQLDB == nil || name == "" {
		return nil
	}
	name = SanitizeInputString(strings.TrimSpace(name), maxTokenNameLen)
	if name == "" {
		return nil
	}

	lowerName := strings.ToLower(name)
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	reviewTaskMutationLock.Lock()
	defer reviewTaskMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin token deletion (%s): %w", lowerName, err)
	}
	defer tx.Rollback()
	var userID string
	if err := tx.QueryRow(`SELECT user_id FROM user_profiles WHERE username = ?`, lowerName).Scan(&userID); err != nil {
		return fmt.Errorf("failed to resolve stable identity for token (%s): %w", lowerName, err)
	}
	if err := lockAccountLoginMethodsTx(tx, userID); err != nil {
		return fmt.Errorf("lock account before token deletion (%s): %w", lowerName, err)
	}
	currentToken, err := tokenByNameTx(tx, lowerName)
	if err != nil {
		return fmt.Errorf("failed to load account before deletion (%s): %w", lowerName, err)
	}
	if currentToken == nil {
		return core.ErrUserProfileNotFound
	}
	if currentToken.DeletedAt > 0 {
		return core.ErrAccountDeleted
	}
	actedAt := time.Now().UnixMilli()
	if retire {
		actedAt = retiredAt
		plan, err := accountRetirementPlanTx(tx, lowerName, userID, currentToken)
		if err != nil {
			return err
		}
		if !plan.Eligible {
			return core.ErrAccountRetirementBusy
		}
	}
	if !retire {
		var soleMavenOwnerships int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM maven_domain_members current_member
			WHERE current_member.user_id = ? AND current_member.permission_level = ? AND NOT EXISTS (
				SELECT 1 FROM maven_domain_members other_member
				WHERE other_member.repository = current_member.repository AND other_member.domain = current_member.domain
				AND other_member.permission_level = ? AND other_member.user_id <> current_member.user_id
			)`, userID, core.MavenPermissionOwner, core.MavenPermissionOwner).Scan(&soleMavenOwnerships); err != nil {
			return fmt.Errorf("failed to inspect Maven domain ownership for token (%s): %w", lowerName, err)
		}
		if soleMavenOwnerships > 0 {
			return fmt.Errorf("cannot delete token %s: user is the last L4 member of %d Maven domain(s)", lowerName, soleMavenOwnerships)
		}
	}
	if err := cancelMavenInvitations(tx, `recipient = ? OR inviter = ?`, []any{lowerName, lowerName}, actedAt); err != nil {
		return fmt.Errorf("failed to cancel Maven invitations for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM maven_domain_members WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete Maven memberships for token (%s): %w", lowerName, err)
	}
	if !retire {
		var soleCargoOwnerships int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM cargo_members current_member
			WHERE current_member.user_id = ? AND current_member.permission_level = ? AND NOT EXISTS (
				SELECT 1 FROM cargo_members other_member
				WHERE other_member.repository = current_member.repository
				AND other_member.normalized_name = current_member.normalized_name
				AND other_member.permission_level = ? AND other_member.user_id <> current_member.user_id
			)`, userID, core.CargoPermissionOwner, core.CargoPermissionOwner).Scan(&soleCargoOwnerships); err != nil {
			return fmt.Errorf("failed to inspect Cargo package ownership for token (%s): %w", lowerName, err)
		}
		if soleCargoOwnerships > 0 {
			return fmt.Errorf("cannot delete token %s: user is the last L4 member of %d Cargo package(s)", lowerName, soleCargoOwnerships)
		}
	}
	if err := cancelCargoInvitations(tx, `recipient = ? OR inviter = ?`, []any{lowerName, lowerName}, actedAt); err != nil {
		return fmt.Errorf("failed to cancel Cargo invitations for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM cargo_members WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete Cargo memberships for token (%s): %w", lowerName, err)
	}

	if !retire {
		var soleDockerOwnerships int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM docker_members current_member
			WHERE current_member.user_id = ? AND current_member.permission_level = ? AND NOT EXISTS (
				SELECT 1 FROM docker_members other_member
				WHERE other_member.repository = current_member.repository
				AND other_member.image_name = current_member.image_name
				AND other_member.permission_level = ? AND other_member.user_id <> current_member.user_id
			)`, userID, core.DockerPermissionOwner, core.DockerPermissionOwner).Scan(&soleDockerOwnerships); err != nil {
			return fmt.Errorf("failed to inspect Docker image ownership for token (%s): %w", lowerName, err)
		}
		if soleDockerOwnerships > 0 {
			return fmt.Errorf("cannot delete token %s: user is the last L4 member of %d Docker image(s)", lowerName, soleDockerOwnerships)
		}
	}
	if err := cancelDockerInvitations(tx, `recipient = ? OR inviter = ?`, []any{lowerName, lowerName}, actedAt); err != nil {
		return fmt.Errorf("failed to cancel Docker invitations for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM docker_members WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete Docker memberships for token (%s): %w", lowerName, err)
	}
	if !retire {
		var soleNPMOwnerships int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM npm_members current_member
			WHERE current_member.user_id = ? AND current_member.permission_level = ? AND NOT EXISTS (
				SELECT 1 FROM npm_members other_member
				WHERE other_member.repository = current_member.repository
				AND other_member.package_name = current_member.package_name
				AND other_member.permission_level = ? AND other_member.user_id <> current_member.user_id
			)`, userID, core.NPMPermissionOwner, core.NPMPermissionOwner).Scan(&soleNPMOwnerships); err != nil {
			return fmt.Errorf("failed to inspect npm package ownership for token (%s): %w", lowerName, err)
		}
		if soleNPMOwnerships > 0 {
			return fmt.Errorf("cannot delete token %s: user is the last L4 member of %d npm package(s)", lowerName, soleNPMOwnerships)
		}
	}
	if err := cancelNPMInvitations(tx, `recipient = ? OR inviter = ?`, []any{lowerName, lowerName}, actedAt); err != nil {
		return fmt.Errorf("failed to cancel npm invitations for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM npm_members WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete npm memberships for token (%s): %w", lowerName, err)
	}
	if !retire {
		var soleSuperTeamOwnerships int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM super_team_members current_member
			WHERE current_member.user_id = ? AND current_member.role_level = ? AND NOT EXISTS (
				SELECT 1 FROM super_team_members other_member
				WHERE other_member.team_prefix = current_member.team_prefix
				AND other_member.role_level = ? AND other_member.user_id <> current_member.user_id
			)`, userID, core.SuperTeamRoleOwner, core.SuperTeamRoleOwner).Scan(&soleSuperTeamOwnerships); err != nil {
			return fmt.Errorf("failed to inspect global team ownership for token (%s): %w", lowerName, err)
		}
		if soleSuperTeamOwnerships > 0 {
			return fmt.Errorf("cannot delete token %s: user is the last T4 owner of %d global team(s)", lowerName, soleSuperTeamOwnerships)
		}
	}
	if err := cancelSuperTeamInvitationsForUser(tx, userID, actedAt); err != nil {
		return fmt.Errorf("failed to cancel global team invitations for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`UPDATE review_tasks SET status = ?, decision_reason = 'requester_deleted',
		decided_by_id = ?, decided_by_name = ?, decided_at = ?, active_key = NULL
		WHERE requested_by_id = ? AND status = ? AND kind = ?`, core.ReviewStatusCancelled, userID, lowerName,
		actedAt, userID, core.ReviewStatusPending, core.ReviewKindSuperTeamTransfer); err != nil {
		return fmt.Errorf("failed to cancel review requests for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM super_team_members WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete global team memberships for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_super_team_limits WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete global team limits for token (%s): %w", lowerName, err)
	}
	for _, table := range []string{
		"publication_quota_reservations", "publication_quota_usage", "publication_quota_overrides",
	} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE owner_type = ? AND owner_key = ?`,
			core.PublicationQuotaOwnerUser, userID); err != nil {
			return fmt.Errorf("failed to delete publication quota state from %s for token (%s): %w", table, lowerName, err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM github_principals WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete GitHub principals for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM github_identities WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete GitHub identity for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM oauth_identities WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("delete OAuth identities: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM user_recovery_codes WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete recovery codes for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_primary_email_history WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM user_email_changes WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("delete account email verification: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM user_mfa WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("delete account second factors: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM user_api_tokens WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete API tokens for account (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_login_security WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("delete login security profile: %w", err)
	}
	emailReleasedAt := int64(0)
	if retire {
		var retainedEmail int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM user_email_addresses WHERE user_id = ?`,
			userID).Scan(&retainedEmail); err != nil {
			return fmt.Errorf("inspect retained account email for token (%s): %w", lowerName, err)
		}
		if retainedEmail == 0 {
			emailReleasedAt = actedAt
		}
		if _, err := tx.Exec(`UPDATE user_account_security SET password_login_enabled = 0, updated_at = ?
			WHERE user_id = ?`, actedAt, userID); err != nil {
			return fmt.Errorf("disable retired account security for token (%s): %w", lowerName, err)
		}
	} else if _, err := tx.Exec(`DELETE FROM user_account_security WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete private account security for token (%s): %w", lowerName, err)
	}
	if !retire {
		if _, err := tx.Exec(`DELETE FROM user_email_addresses WHERE user_id = ?`, userID); err != nil {
			return fmt.Errorf("delete account email ownership: %w", err)
		}
	}

	if _, err := tx.Exec(`DELETE FROM fido_devices WHERE username = ?`, lowerName); err != nil {
		return fmt.Errorf("failed to delete fido devices for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_gpg_keys WHERE username = ?`, lowerName); err != nil {
		return fmt.Errorf("failed to delete GPG keys for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM gpg_releases WHERE uploader = ? AND active_key IS NULL AND cleanup_pending = 0`, lowerName); err != nil {
		return fmt.Errorf("failed to delete completed GPG releases for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`UPDATE gpg_releases SET status = ?, failure_reason = ?, cleanup_pending = 1, updated_at = ?
		WHERE uploader = ? AND active_key IS NOT NULL`, core.GPGReleaseFailed, "Uploader account was deleted", actedAt, lowerName); err != nil {
		return fmt.Errorf("failed to cancel pending GPG releases for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM sessions WHERE username = ?`, lowerName); err != nil {
		return fmt.Errorf("failed to delete sessions for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_messages WHERE recipient = ?`, lowerName); err != nil {
		return fmt.Errorf("failed to delete messages for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM mail_jobs WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete email jobs for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_avatars WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete avatar for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM download_statistics WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete download statistics for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM download_statistics_daily WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("failed to delete daily download statistics for token (%s): %w", lowerName, err)
	}
	if _, err := tx.Exec(`DELETE FROM account_ip_bans WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("delete account IP restrictions: %w", err)
	}
	if retire {
		if erasePersonalData {
			if err := eraseAccountTrafficTx(tx, userID, lowerName); err != nil {
				return err
			}
			for _, query := range []string{
				`DELETE FROM user_email_addresses WHERE user_id = ?`,
				`DELETE FROM user_account_security WHERE user_id = ?`,
				`DELETE FROM mail_jobs WHERE user_id = ?`,
			} {
				if _, err := tx.Exec(query, userID); err != nil {
					return fmt.Errorf("erase retired account personal data: %w", err)
				}
			}
			if _, err := tx.Exec(`DELETE FROM audit_logs WHERE username = ? OR operator = ? OR initiator = ?`, lowerName, lowerName, lowerName); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE user_profiles SET nickname = '', locale = '', website_url = '', github_url = '', show_github = 0, show_gitlab = 0,
			discord_url = '', custom_link_name = '', custom_link_url = '', updated_at = ? WHERE user_id = ?`,
			actedAt, userID); err != nil {
			return fmt.Errorf("clear retired user profile for token (%s): %w", lowerName, err)
		}
		result, err := tx.Exec(`UPDATE tokens SET encrypted_secret = '', password_hash = '', tokens_json = '[]',
			description = '', expires_at = NULL, permissions_json = '[]', ban_reason = '', ban_reason_code = '', banned_at = 0,
			banned_until = NULL, deleted_at = ?, email_released_at = ?, audit_purged_at = 0
			WHERE name = ? AND deleted_at = 0`, actedAt, emailReleasedAt, lowerName)
		if err != nil {
			return fmt.Errorf("retire account token (%s): %w", lowerName, err)
		}
		changed, err := result.RowsAffected()
		if err != nil || changed != 1 {
			return core.ErrAccountDeleted
		}
		if erasePersonalData {
			if _, err := tx.Exec(`UPDATE tokens SET email_released_at = ?, audit_purged_at = ? WHERE name = ?`, actedAt, actedAt, lowerName); err != nil {
				return err
			}
		}
	} else {
		if _, err := tx.Exec(`DELETE FROM user_profiles WHERE username = ?`, lowerName); err != nil {
			return fmt.Errorf("failed to delete user profile for token (%s): %w", lowerName, err)
		}
		if _, err := tx.Exec(`DELETE FROM tokens WHERE name = ?`, lowerName); err != nil {
			return fmt.Errorf("failed to delete token (%s): %w", lowerName, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit token deletion (%s): %w", lowerName, err)
	}

	db.tokenCache.Delete(lowerName)
	db.tokenSecretCache.DeleteFunc(func(_ string, val *core.AccessToken) bool {
		return val == nil || strings.EqualFold(val.Name, lowerName)
	})
	db.sessionCache.DeleteFunc(func(_ string, sess *core.Session) bool {
		return sess == nil || strings.EqualFold(sess.Username, lowerName)
	})
	db.invalidateUserProfileCaches(lowerName)
	db.ipBanCache.Clear()

	return nil
}
