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

func cancelSuperTeamInvitations(tx *Tx, prefix, recipientID string, actedAt int64) error {
	query := `SELECT id FROM super_team_invitations WHERE team_prefix = ?`
	args := []any{prefix}
	if recipientID != "" {
		query += ` AND recipient_id = ?`
		args = append(args, recipientID)
	}
	rows, err := tx.Query(query, args...)
	if err != nil {
		return fmt.Errorf("list global team invitations for cancellation: %w", err)
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan global team invitation: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate global team invitations: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close global team invitations: %w", err)
	}
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?,
			read_at = CASE WHEN read_at = 0 THEN ? ELSE read_at END
			WHERE id = ? AND action_status = ?`, core.MessageActionCancelled, actedAt, actedAt,
			id, core.MessageActionPending); err != nil {
			return fmt.Errorf("cancel global team invitation message: %w", err)
		}
	}
	deleteQuery := `DELETE FROM super_team_invitations WHERE team_prefix = ?`
	if recipientID != "" {
		deleteQuery += ` AND recipient_id = ?`
	}
	if _, err := tx.Exec(deleteQuery, args...); err != nil {
		return fmt.Errorf("delete global team invitations: %w", err)
	}
	return nil
}

func cancelSuperTeamInvitationsForUser(tx *Tx, userID string, actedAt int64) error {
	rows, err := tx.Query(`SELECT id FROM super_team_invitations WHERE inviter_id = ? OR recipient_id = ?`, userID, userID)
	if err != nil {
		return fmt.Errorf("list account global team invitations for cancellation: %w", err)
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan account global team invitation: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate account global team invitations: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close account global team invitations: %w", err)
	}
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?,
			read_at = CASE WHEN read_at = 0 THEN ? ELSE read_at END WHERE id = ? AND action_status = ?`,
			core.MessageActionCancelled, actedAt, actedAt, id, core.MessageActionPending); err != nil {
			return fmt.Errorf("cancel account global team invitation message: %w", err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM super_team_invitations WHERE inviter_id = ? OR recipient_id = ?`, userID, userID); err != nil {
		return fmt.Errorf("delete account global team invitations: %w", err)
	}
	return nil
}

func requireAnotherSuperTeamOwner(tx *Tx, prefix, excludedUserID string) error {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM super_team_members
		WHERE team_prefix = ? AND role_level = ? AND user_id <> ?`,
		prefix, core.SuperTeamRoleOwner, excludedUserID).Scan(&count); err != nil {
		return fmt.Errorf("count global team T4 owners: %w", err)
	}
	if count == 0 {
		return core.ErrSuperTeamLastOwner
	}
	return nil
}

// CreateInvitations stores team invitations and action messages atomically.
func (s *SuperTeamStore) CreateInvitations(invitations []*core.SuperTeamInvitation, messages []*core.UserMessage) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if len(invitations) == 0 || len(invitations) != len(messages) || len(invitations) > maxSuperTeamMutationMembers {
		return errors.New("global team invitation batch is invalid")
	}
	prefix, valid := sanitizeSuperTeamPrefix(invitations[0].TeamPrefix)
	if !valid {
		return core.ErrSuperTeamNotFound
	}
	inviterID, err := db.userIDForExistingAccount(invitations[0].Inviter)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	recipientIDs := make([]string, len(invitations))
	seen := make(map[string]struct{}, len(invitations))
	for index, invitation := range invitations {
		message := messages[index]
		if invitation == nil || message == nil || invitation.TeamPrefix != prefix ||
			!strings.EqualFold(invitation.Inviter, invitations[0].Inviter) ||
			invitation.Level < core.SuperTeamRoleRead || invitation.Level > core.SuperTeamRoleOwner ||
			invitation.ID == "" || invitation.ID != message.ID || invitation.ExpiresAt <= invitation.CreatedAt {
			return errors.New("global team invitation is invalid")
		}
		recipientID, identityErr := db.userIDForExistingAccount(invitation.Recipient)
		if identityErr != nil {
			return core.ErrUserProfileNotFound
		}
		if recipientID == inviterID {
			return errors.New("global team invitation recipient is invalid")
		}
		if _, duplicate := seen[recipientID]; duplicate {
			return errors.New("global team invitation recipient is duplicated")
		}
		seen[recipientID] = struct{}{}
		recipientIDs[index] = recipientID
		if !strings.EqualFold(message.Recipient, invitation.Recipient) || normalizeMessage(message) != nil {
			return errors.New("global team invitation message does not match its workflow record")
		}
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team invitation: %w", err)
	}
	defer tx.Rollback()
	if err := ensureSuperTeamMutableQuery(tx.QueryRow, prefix); err != nil {
		return err
	}
	if err := lockAccountLoginMethodsTx(tx, inviterID); err != nil {
		return err
	}
	for _, recipientID := range recipientIDs {
		if err := lockAccountLoginMethodsTx(tx, recipientID); err != nil {
			return err
		}
	}
	var inviterLevel int
	if err := tx.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
		prefix, inviterID).Scan(&inviterLevel); errors.Is(err, sql.ErrNoRows) || inviterLevel < core.SuperTeamRoleManage {
		return core.ErrSuperTeamPermissionDenied
	} else if err != nil {
		return fmt.Errorf("inspect global team inviter: %w", err)
	}
	for index, invitation := range invitations {
		if invitation.Level >= core.SuperTeamRoleManage && inviterLevel < core.SuperTeamRoleOwner {
			return core.ErrSuperTeamPermissionDenied
		}
		recipientID := recipientIDs[index]
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			prefix, recipientID).Scan(&exists); err == nil {
			return core.ErrSuperTeamMemberExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect global team invitation recipient: %w", err)
		}
		var existingID string
		var existingExpiry int64
		err := tx.QueryRow(`SELECT id, expires_at FROM super_team_invitations
			WHERE team_prefix = ? AND recipient_id = ?`, prefix, recipientID).Scan(&existingID, &existingExpiry)
		if err == nil && existingExpiry > invitation.CreatedAt {
			return core.ErrSuperTeamInvitationExists
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect pending global team invitation: %w", err)
		}
		if err == nil {
			if err := cancelSuperTeamInvitations(tx, prefix, recipientID, invitation.CreatedAt); err != nil {
				return err
			}
		}
		message := messages[index]
		var dedupeKey *string
		if message.DedupeKey != "" {
			dedupeKey = &message.DedupeKey
		}
		if _, err := tx.Exec(`INSERT INTO user_messages (`+messageColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			message.ID, message.Recipient, message.Sender, message.Kind, message.Severity,
			message.Title, message.Body, string(message.Payload), message.ActionKind, message.ActionStatus,
			message.CreatedAt, message.ReadAt, message.ActedAt, message.ExpiresAt, dedupeKey); err != nil {
			return fmt.Errorf("create global team invitation message: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO super_team_invitations
			(id, team_prefix, inviter_id, recipient_id, role_level, created_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, invitation.ID, prefix, inviterID, recipientID,
			invitation.Level, invitation.CreatedAt, invitation.ExpiresAt); err != nil {
			return fmt.Errorf("create global team invitation: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team invitation: %w", err)
	}
	return nil
}

// ForceAddMembers adds members immediately for administrator workflows while enforcing account limits.
func (s *SuperTeamStore) ForceAddMembers(prefix, actor string, usernames []string, level,
	globalCreateLimit, globalJoinLimit int, actedAt int64,
) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid || len(usernames) == 0 || len(usernames) > maxSuperTeamMutationMembers ||
		level < core.SuperTeamRoleRead || level > core.SuperTeamRoleOwner || actedAt <= 0 {
		return errors.New("global team member addition is invalid")
	}
	actor = strings.ToLower(strings.TrimSpace(actor))
	type candidate struct {
		username string
		userID   string
	}
	candidates := make([]candidate, 0, len(usernames))
	seen := make(map[string]struct{}, len(usernames))
	for _, rawUsername := range usernames {
		username := strings.ToLower(strings.TrimSpace(rawUsername))
		userID, err := db.userIDForExistingAccount(username)
		if err != nil {
			return core.ErrUserProfileNotFound
		}
		if _, duplicate := seen[userID]; duplicate {
			continue
		}
		seen[userID] = struct{}{}
		candidates = append(candidates, candidate{username: username, userID: userID})
	}
	if len(candidates) == 0 {
		return errors.New("global team member addition is empty")
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team member addition: %w", err)
	}
	defer tx.Rollback()
	if err := ensureSuperTeamMutableQuery(tx.QueryRow, prefix); err != nil {
		return err
	}
	var teamName string
	if err := tx.QueryRow(`SELECT name FROM super_teams WHERE prefix = ?`, prefix).Scan(&teamName); errors.Is(err, sql.ErrNoRows) {
		return core.ErrSuperTeamNotFound
	} else if err != nil {
		return fmt.Errorf("inspect global team: %w", err)
	}
	for _, target := range candidates {
		if err := lockAccountLoginMethodsTx(tx, target.userID); err != nil {
			return err
		}
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			prefix, target.userID).Scan(&exists); err == nil {
			return core.ErrSuperTeamMemberExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect global team member: %w", err)
		}
		_, joinLimit, _, _, err := effectiveSuperTeamLimitsTx(tx, target.userID, globalCreateLimit, globalJoinLimit)
		if err != nil {
			return err
		}
		var joined int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM super_team_members WHERE user_id = ?`, target.userID).Scan(&joined); err != nil {
			return fmt.Errorf("count global team memberships: %w", err)
		}
		if joined >= joinLimit {
			return core.ErrSuperTeamJoinLimit
		}
		if _, err := tx.Exec(`INSERT INTO super_team_members
			(team_prefix, user_id, role_level, added_at) VALUES (?, ?, ?, ?)`,
			prefix, target.userID, level, actedAt); err != nil {
			return fmt.Errorf("add global team member: %w", err)
		}
		if err := cancelSuperTeamInvitations(tx, prefix, target.userID, actedAt); err != nil {
			return err
		}
		if !strings.EqualFold(actor, target.username) {
			if err := insertAcceptedMembershipMessage(tx, target.username, actor, "super_team_invite",
				"Global team membership added",
				fmt.Sprintf("You were added to global team %s with T%d permission.", teamName, level),
				MembershipInvitePayload{Prefix: prefix, Inviter: actor, Level: level}, actedAt); err != nil {
				return fmt.Errorf("create global team membership message: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team member addition: %w", err)
	}
	return nil
}

// RespondInvitation accepts or rejects one global-team invitation.
func (s *SuperTeamStore) RespondInvitation(id, recipient string, accept bool, globalJoinLimit int, actedAt int64) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if id == "" || actedAt <= 0 || globalJoinLimit < 1 || globalJoinLimit > maxSuperTeamLimit {
		return core.ErrSuperTeamInvitationInvalid
	}
	recipientID, err := db.userIDForExistingAccount(recipient)
	if err != nil {
		return core.ErrSuperTeamInvitationInvalid
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team invitation response: %w", err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, recipientID); err != nil {
		return err
	}
	invitation := &core.SuperTeamInvitation{ID: id, Recipient: strings.ToLower(strings.TrimSpace(recipient))}
	var inviterID string
	err = tx.QueryRow(`SELECT team_prefix, inviter_id, role_level, created_at, expires_at
		FROM super_team_invitations WHERE id = ? AND recipient_id = ?`, id, recipientID).Scan(
		&invitation.TeamPrefix, &inviterID, &invitation.Level, &invitation.CreatedAt, &invitation.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) || invitation.ExpiresAt <= actedAt {
		return core.ErrSuperTeamInvitationInvalid
	}
	if err != nil {
		return fmt.Errorf("load global team invitation: %w", err)
	}
	if accept {
		if err := ensureSuperTeamMutableQuery(tx.QueryRow, invitation.TeamPrefix); err != nil {
			return err
		}
		var inviterLevel int
		if err := tx.QueryRow(`SELECT role_level FROM super_team_members
			WHERE team_prefix = ? AND user_id = ?`, invitation.TeamPrefix, inviterID).Scan(&inviterLevel); errors.Is(err, sql.ErrNoRows) || inviterLevel < core.SuperTeamRoleManage ||
			invitation.Level >= core.SuperTeamRoleManage && inviterLevel < core.SuperTeamRoleOwner {
			return core.ErrSuperTeamInvitationInvalid
		} else if err != nil {
			return fmt.Errorf("validate global team inviter: %w", err)
		}
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			invitation.TeamPrefix, recipientID).Scan(&exists); err == nil {
			return core.ErrSuperTeamMemberExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect global team invitation membership: %w", err)
		}
		_, joinLimit, _, _, err := effectiveSuperTeamLimitsTx(tx, recipientID, 1, globalJoinLimit)
		if err != nil {
			return err
		}
		var joined int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM super_team_members WHERE user_id = ?`, recipientID).Scan(&joined); err != nil {
			return fmt.Errorf("count global team memberships: %w", err)
		}
		if joined >= joinLimit {
			return core.ErrSuperTeamJoinLimit
		}
		if _, err := tx.Exec(`INSERT INTO super_team_members
			(team_prefix, user_id, role_level, added_at) VALUES (?, ?, ?, ?)`,
			invitation.TeamPrefix, recipientID, invitation.Level, actedAt); err != nil {
			return fmt.Errorf("accept global team membership: %w", err)
		}
	}
	status := core.MessageActionRejected
	if accept {
		status = core.MessageActionAccepted
	}
	result, err := tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?,
		read_at = CASE WHEN read_at = 0 THEN ? ELSE read_at END
		WHERE id = ? AND recipient = ? AND action_kind = 'super_team_invite'
		AND action_status = ? AND (expires_at = 0 OR expires_at > ?)`, status, actedAt, actedAt,
		id, invitation.Recipient, core.MessageActionPending, actedAt)
	if err != nil {
		return fmt.Errorf("update global team invitation message: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return core.ErrSuperTeamInvitationInvalid
	}
	if _, err := tx.Exec(`DELETE FROM super_team_invitations WHERE id = ? AND recipient_id = ?`, id, recipientID); err != nil {
		return fmt.Errorf("complete global team invitation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team invitation response: %w", err)
	}
	return nil
}

// SetMemberLevel updates one member without permitting T3 privilege escalation.
func (s *SuperTeamStore) SetMemberLevel(prefix, actor, target string, level int, administrator bool) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid || level < core.SuperTeamRoleRead || level > core.SuperTeamRoleOwner {
		return errors.New("global team member update is invalid")
	}
	actorID, err := db.userIDForExistingAccount(actor)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	targetID, err := db.userIDForExistingAccount(target)
	if err != nil {
		return core.ErrSuperTeamNotFound
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team member update: %w", err)
	}
	defer tx.Rollback()
	if err := ensureSuperTeamMutableQuery(tx.QueryRow, prefix); err != nil {
		return err
	}
	if err := lockAccountLoginMethodsTx(tx, targetID); err != nil {
		return err
	}
	actorLevel := core.SuperTeamRoleOwner
	if !administrator {
		if err := tx.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			prefix, actorID).Scan(&actorLevel); errors.Is(err, sql.ErrNoRows) || actorLevel < core.SuperTeamRoleManage {
			return core.ErrSuperTeamPermissionDenied
		} else if err != nil {
			return fmt.Errorf("inspect global team actor: %w", err)
		}
	}
	var current int
	if err := tx.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
		prefix, targetID).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return core.ErrSuperTeamNotFound
	} else if err != nil {
		return fmt.Errorf("inspect global team member: %w", err)
	}
	if !administrator && actorLevel < core.SuperTeamRoleOwner &&
		(current >= core.SuperTeamRoleManage || level >= core.SuperTeamRoleManage) {
		return core.ErrSuperTeamPermissionDenied
	}
	if current == core.SuperTeamRoleOwner && level < core.SuperTeamRoleOwner {
		if err := requireAnotherSuperTeamOwner(tx, prefix, targetID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE super_team_members SET role_level = ? WHERE team_prefix = ? AND user_id = ?`,
		level, prefix, targetID); err != nil {
		return fmt.Errorf("update global team member: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team member update: %w", err)
	}
	return nil
}

// SetMemberVisibility updates one member's public-profile preference.
func (s *SuperTeamStore) SetMemberVisibility(prefix, username string, visible bool) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid {
		return core.ErrSuperTeamNotFound
	}
	userID, err := db.userIDForExistingAccount(username)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	if err := ensureSuperTeamMutableQuery(db.QueryRow, prefix); err != nil {
		return err
	}
	var current int
	if err := db.QueryRow(`SELECT public_visible FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
		prefix, userID).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return core.ErrSuperTeamPermissionDenied
	} else if err != nil {
		return fmt.Errorf("inspect global team member visibility: %w", err)
	}
	value := boolInt(visible)
	if current == value {
		return nil
	}
	if _, err := db.Exec(`UPDATE super_team_members SET public_visible = ? WHERE team_prefix = ? AND user_id = ?`,
		value, prefix, userID); err != nil {
		return fmt.Errorf("update global team member visibility: %w", err)
	}
	return nil
}

// RemoveMember removes a managed member or lets a non-owner leave.
func (s *SuperTeamStore) RemoveMember(prefix, actor, target string, administrator bool, actedAt int64) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid || actedAt <= 0 {
		return core.ErrSuperTeamNotFound
	}
	actorID, err := db.userIDForExistingAccount(actor)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	targetID, err := db.userIDForExistingAccount(target)
	if err != nil {
		return core.ErrSuperTeamNotFound
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team member removal: %w", err)
	}
	defer tx.Rollback()
	if err := ensureSuperTeamMutableQuery(tx.QueryRow, prefix); err != nil {
		return err
	}
	actorLevel := core.SuperTeamRoleOwner
	if !administrator {
		if err := tx.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			prefix, actorID).Scan(&actorLevel); err != nil {
			return core.ErrSuperTeamPermissionDenied
		}
	}
	var targetLevel int
	if err := tx.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
		prefix, targetID).Scan(&targetLevel); errors.Is(err, sql.ErrNoRows) {
		return core.ErrSuperTeamNotFound
	} else if err != nil {
		return fmt.Errorf("inspect global team removal target: %w", err)
	}
	self := actorID == targetID
	if self && targetLevel == core.SuperTeamRoleOwner {
		return core.ErrSuperTeamOwnerCannotLeave
	}
	if !self && !administrator && (actorLevel < core.SuperTeamRoleManage ||
		actorLevel < core.SuperTeamRoleOwner && targetLevel >= core.SuperTeamRoleManage) {
		return core.ErrSuperTeamPermissionDenied
	}
	if targetLevel == core.SuperTeamRoleOwner {
		if err := requireAnotherSuperTeamOwner(tx, prefix, targetID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM super_team_members WHERE team_prefix = ? AND user_id = ?`, prefix, targetID); err != nil {
		return fmt.Errorf("remove global team member: %w", err)
	}
	if err := cancelSuperTeamInvitations(tx, prefix, targetID, actedAt); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team member removal: %w", err)
	}
	return nil
}

// CleanExpiredInvitations cancels invitations that can no longer be accepted.
func (s *SuperTeamStore) CleanExpiredInvitations(now int64) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if now <= 0 {
		now = time.Now().UnixMilli()
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	rows, err := db.Query(`SELECT team_prefix, recipient_id FROM super_team_invitations WHERE expires_at <= ?`, now)
	if err != nil {
		return fmt.Errorf("list expired global team invitations: %w", err)
	}
	type expiredInvitation struct{ prefix, recipientID string }
	expired := make([]expiredInvitation, 0)
	for rows.Next() {
		var invitation expiredInvitation
		if err := rows.Scan(&invitation.prefix, &invitation.recipientID); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan expired global team invitation: %w", err)
		}
		expired = append(expired, invitation)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate expired global team invitations: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close expired global team invitations: %w", err)
	}
	for _, invitation := range expired {
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin expired global team invitation cleanup: %w", err)
		}
		if err := cancelSuperTeamInvitations(tx, invitation.prefix, invitation.recipientID, now); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit expired global team invitation cleanup: %w", err)
		}
	}
	return nil
}
