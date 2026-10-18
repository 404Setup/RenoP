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

	"renop/internal/config"
	"renop/internal/core"
)

func cargoEffectivePermission(queryRow func(string, ...any) row, repository, normalizedName, userID string) (
	int, bool, error,
) {
	var explicitLevel, explicitMember, superRole, superMember int
	err := queryRow(`SELECT COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM cargo_packages p LEFT JOIN cargo_members m ON m.repository = p.repository
		AND m.normalized_name = p.normalized_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE p.repository = ? AND p.normalized_name = ?`, userID, userID, repository, normalizedName).Scan(
		&explicitLevel, &explicitMember, &superRole, &superMember)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, core.ErrCargoPackageNotFound
	}
	if err != nil {
		return 0, false, fmt.Errorf("inspect Cargo package permission: %w", err)
	}
	level, member := effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
	return level, member, nil
}

func cargoEffectivePermissionTx(tx *Tx, repository, normalizedName, userID string) (int, bool, error) {
	return cargoEffectivePermission(tx.QueryRow, repository, normalizedName, userID)
}

func cancelCargoInvitations(tx *Tx, where string, args []any, actedAt int64) error {
	rows, err := tx.Query(`SELECT id FROM cargo_invitations WHERE `+where, args...)
	if err != nil {
		return fmt.Errorf("list Cargo invitations for cancellation: %w", err)
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan Cargo invitation for cancellation: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate Cargo invitations for cancellation: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close Cargo invitations for cancellation: %w", err)
	}
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?,
			read_at = CASE WHEN read_at = 0 THEN ? ELSE read_at END
			WHERE id = ? AND action_status = ?`, core.MessageActionCancelled, actedAt, actedAt, id, core.MessageActionPending); err != nil {
			return fmt.Errorf("cancel Cargo invitation message: %w", err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM cargo_invitations WHERE `+where, args...); err != nil {
		return fmt.Errorf("delete Cargo invitations: %w", err)
	}
	return nil
}

func requireCargoMemberPermission(tx *Tx, repository, normalizedName, userID string, required int) error {
	if tx == nil || userID == "" {
		return core.ErrCargoPermissionDenied
	}
	level, member, err := cargoEffectivePermissionTx(tx, repository, normalizedName, userID)
	if errors.Is(err, core.ErrCargoPackageNotFound) {
		return core.ErrCargoPermissionDenied
	}
	if err != nil {
		return fmt.Errorf("inspect Cargo member permission: %w", err)
	}
	if !member || level < required {
		return core.ErrCargoPermissionDenied
	}
	return nil
}

func lockCargoPackageTeam(tx *Tx, repository, normalizedName string) error {
	if err := ensureResourceMutableQuery(tx.QueryRow, core.ResourceLockTarget{Format: config.RepositoryFormatCargo,
		Repository: repository, Name: normalizedName}, false); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE cargo_packages SET updated_at = updated_at
		WHERE repository = ? AND normalized_name = ?`, repository, normalizedName); err != nil {
		return fmt.Errorf("lock Cargo package team: %w", err)
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM cargo_packages WHERE repository = ? AND normalized_name = ?`,
		repository, normalizedName).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return core.ErrCargoPackageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect Cargo package team lock: %w", err)
	}
	return nil
}

func requireAnotherFullCargoMember(tx *Tx, repository, normalizedName, excludedUserID string) error {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM cargo_members WHERE repository = ? AND normalized_name = ?
		AND permission_level = ? AND user_id <> ?`, repository, normalizedName, core.CargoPermissionOwner, excludedUserID).Scan(&count); err != nil {
		return fmt.Errorf("count Cargo L4 members: %w", err)
	}
	if count == 0 {
		return core.ErrCargoLastFullMember
	}
	return nil
}

// HasPackageMembership includes explicit L0 collaborators and bound global-team members.
func (s *CargoStore) HasPackageMembership(repository, normalizedName, username string) (bool, error) {
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	if username == "" || strings.EqualFold(username, "guest") {
		return false, nil
	}
	userID, err := s.db.userIDForUsername(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, member, err := cargoEffectivePermission(s.db.QueryRow, repository, normalizedName, userID)
	if errors.Is(err, core.ErrCargoPackageNotFound) {
		return false, nil
	}
	return member, err
}

// HasMembership checks if the user is a member of any package in the repository.
func (s *CargoStore) HasMembership(repository, username string) (bool, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeCargoKey(repository, "")
	username = sanitizeCargoUsername(username)
	userID, err := s.db.userIDForUsername(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var exists int
	err = s.db.QueryRow(`SELECT 1 FROM cargo_packages p
		LEFT JOIN cargo_members m ON m.repository = p.repository AND m.normalized_name = p.normalized_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?
		WHERE p.repository = ? AND (m.user_id IS NOT NULL OR stm.user_id IS NOT NULL) LIMIT 1`,
		userID, userID, repository).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check Cargo membership: %w", err)
	}
	return true, nil
}

// CreateInvitations issues collaboration invites for Cargo packages.
func (s *CargoStore) CreateInvitations(invitations []*core.CargoInvitation, messages []*core.UserMessage) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if len(invitations) == 0 || len(invitations) != len(messages) || len(invitations) > 20 {
		return errors.New("cargo invitation is missing")
	}
	for i, invitation := range invitations {
		message := messages[i]
		if invitation == nil || message == nil {
			return errors.New("cargo invitation is missing")
		}
		invitation.Repository, invitation.NormalizedName = sanitizeCargoKey(invitation.Repository, invitation.NormalizedName)
		invitation.Package = SanitizeInputString(strings.TrimSpace(invitation.Package), 64)
		invitation.Inviter = sanitizeCargoUsername(invitation.Inviter)
		invitation.Recipient = sanitizeCargoUsername(invitation.Recipient)
		if invitation.Level < core.CargoPermissionPublish || invitation.Level > core.CargoPermissionOwner {
			return errors.New("cargo invitation permission level is invalid")
		}
		if invitation.ID == "" || invitation.ID != message.ID || invitation.Recipient != strings.ToLower(strings.TrimSpace(message.Recipient)) {
			return errors.New("cargo invitation message does not match its workflow record")
		}
		if err := normalizeMessage(message); err != nil {
			return err
		}
	}
	first := invitations[0]
	inviterID, err := s.db.ensureUserProfile(first.Inviter)
	if err != nil {
		return core.ErrCargoPermissionDenied
	}
	recipientIDs := make(map[string]string, len(invitations))
	for _, invitation := range invitations {
		recipientID, identityErr := s.db.ensureUserProfile(invitation.Recipient)
		if identityErr != nil {
			return core.ErrCargoPermissionDenied
		}
		recipientIDs[invitation.Recipient] = recipientID
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo invitation: %w", err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, inviterID); err != nil {
		return err
	}
	for _, recipientID := range recipientIDs {
		if err := lockAccountLoginMethodsTx(tx, recipientID); err != nil {
			return err
		}
	}
	if err := lockCargoPackageTeam(tx, first.Repository, first.NormalizedName); err != nil {
		return err
	}
	inviterLevel, inviterMember, permissionErr := cargoEffectivePermissionTx(
		tx, first.Repository, first.NormalizedName, inviterID)
	if permissionErr != nil {
		return permissionErr
	}
	if !inviterMember || inviterLevel < core.CargoPermissionManage {
		return core.ErrCargoPermissionDenied
	}
	for i, invitation := range invitations {
		message := messages[i]
		if invitation.Repository != first.Repository || invitation.NormalizedName != first.NormalizedName || invitation.Inviter != first.Inviter {
			return errors.New("cargo invitation batch targets multiple packages")
		}
		if invitation.Level == core.CargoPermissionOwner && inviterLevel < core.CargoPermissionOwner {
			return core.ErrCargoPermissionDenied
		}
		recipientID := recipientIDs[invitation.Recipient]
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM cargo_members WHERE repository = ? AND normalized_name = ? AND user_id = ?`,
			invitation.Repository, invitation.NormalizedName, recipientID).Scan(&exists); err == nil {
			return core.ErrCargoMemberExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect Cargo invitation recipient: %w", err)
		}
		var existingID, existingStatus string
		var existingExpiry int64
		var existingInviterLevel int
		err := tx.QueryRow(`SELECT i.id, COALESCE(m.action_status, ''), COALESCE(m.expires_at, 0),
			COALESCE(inviter.permission_level, 0) FROM cargo_invitations i
			LEFT JOIN user_messages m ON m.id = i.id AND m.recipient = i.recipient
			LEFT JOIN user_profiles inviter_profile ON inviter_profile.username = i.inviter
			LEFT JOIN cargo_members inviter ON inviter.repository = i.repository
				AND inviter.normalized_name = i.normalized_name AND inviter.user_id = inviter_profile.user_id
			WHERE i.repository = ? AND i.normalized_name = ? AND i.recipient = ?`,
			invitation.Repository, invitation.NormalizedName, invitation.Recipient).Scan(
			&existingID, &existingStatus, &existingExpiry, &existingInviterLevel,
		)
		if err == nil && existingStatus == core.MessageActionPending &&
			existingExpiry > invitation.CreatedAt && existingInviterLevel >= core.CargoPermissionManage {
			return core.ErrCargoInvitationExists
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect pending Cargo invitation: %w", err)
		}
		if err == nil {
			if err := cancelCargoInvitations(tx,
				`repository = ? AND normalized_name = ? AND recipient = ?`,
				[]any{invitation.Repository, invitation.NormalizedName, invitation.Recipient}, invitation.CreatedAt); err != nil {
				return err
			}
		}
		var dedupeKey any
		if message.DedupeKey != "" {
			dedupeKey = message.DedupeKey
		}
		if _, err := tx.Exec(`INSERT INTO user_messages (`+messageColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			message.ID, message.Recipient, message.Sender, message.Kind, message.Severity,
			message.Title, message.Body, string(message.Payload), message.ActionKind, message.ActionStatus,
			message.CreatedAt, message.ReadAt, message.ActedAt, message.ExpiresAt, dedupeKey); err != nil {
			return fmt.Errorf("create Cargo invitation message: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO cargo_invitations
			(id, repository, normalized_name, package_name, inviter, recipient, permission_level, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, invitation.ID, invitation.Repository, invitation.NormalizedName,
			invitation.Package, invitation.Inviter, invitation.Recipient, invitation.Level, invitation.CreatedAt); err != nil {
			return fmt.Errorf("create Cargo invitation: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo invitation: %w", err)
	}
	return nil
}

// ForceAddMembers directly adds or promotes collaborators for a package without requiring an invitation response.
func (s *CargoStore) ForceAddMembers(repository, normalizedName, packageName, actor string, usernames []string, level int) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if len(usernames) == 0 || len(usernames) > 20 {
		return errors.New("cargo member addition batch is invalid")
	}
	if level < core.CargoPermissionPublish || level > core.CargoPermissionOwner {
		return errors.New("cargo permission level is invalid")
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	packageName = SanitizeInputString(strings.TrimSpace(packageName), 64)
	actor = sanitizeCargoUsername(actor)
	normalizedUsers := make([]string, 0, len(usernames))
	userIDs := make(map[string]string, len(usernames))
	seen := make(map[string]struct{}, len(usernames))
	for _, candidate := range usernames {
		username := sanitizeCargoUsername(candidate)
		if username == "" {
			return errors.New("cargo member name is invalid")
		}
		if _, duplicate := seen[username]; duplicate {
			continue
		}
		seen[username] = struct{}{}
		userID, err := s.db.ensureUserProfile(username)
		if err != nil {
			return core.ErrUserProfileNotFound
		}
		userIDs[username] = userID
		normalizedUsers = append(normalizedUsers, username)
	}
	if len(normalizedUsers) == 0 || (level == core.CargoPermissionOwner && len(normalizedUsers) != 1) {
		return errors.New("cargo L4 ownership can only be assigned to one member at a time")
	}
	now := time.Now().UnixMilli()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo force member addition: %w", err)
	}
	defer tx.Rollback()

	if err := lockCargoPackageTeam(tx, repository, normalizedName); err != nil {
		return err
	}
	for _, username := range normalizedUsers {
		var existingLevel int
		if err := lockAccountLoginMethodsTx(tx, userIDs[username]); err != nil {
			return err
		}
		err := tx.QueryRow(`SELECT permission_level FROM cargo_members WHERE repository = ? AND normalized_name = ? AND user_id = ?`,
			repository, normalizedName, userIDs[username]).Scan(&existingLevel)
		if err == nil {
			return core.ErrCargoMemberExists
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check Cargo member: %w", err)
		}
	}
	if level == core.CargoPermissionOwner {
		if _, err := tx.Exec(`UPDATE cargo_members SET permission_level = ?
			WHERE repository = ? AND normalized_name = ? AND permission_level = ?`,
			core.CargoPermissionManage, repository, normalizedName, core.CargoPermissionOwner); err != nil {
			return fmt.Errorf("demote previous Cargo L4 owner: %w", err)
		}
	}
	for _, username := range normalizedUsers {
		if _, err := tx.Exec(`INSERT INTO cargo_members (repository, normalized_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
			repository, normalizedName, username, userIDs[username], level, now); err != nil {
			return fmt.Errorf("insert Cargo member: %w", err)
		}

		if err := cancelCargoInvitations(tx, `repository = ? AND normalized_name = ? AND recipient = ?`, []any{repository, normalizedName, username}, now); err != nil {
			return err
		}

		if err := insertAcceptedMembershipMessage(tx, username, actor, "cargo_package_invite",
			"Cargo crate package membership added",
			fmt.Sprintf("%s added you to collaborate on %s with L%d permission.", actor, packageName, level), MembershipInvitePayload{
				Repository: repository,
				Package:    packageName,
				Inviter:    actor,
				Level:      level,
			}, now); err != nil {
			return fmt.Errorf("create Cargo membership message: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo force member addition: %w", err)
	}
	return nil
}

// RespondInvitation accepts or rejects a pending Cargo package collaboration invite.
func (s *CargoStore) RespondInvitation(id, recipient, repository string, accept bool, actedAt int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	id = SanitizeInputString(strings.TrimSpace(id), 64)
	recipient = sanitizeCargoUsername(recipient)
	repository, _ = sanitizeCargoKey(repository, "")
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo invitation response: %w", err)
	}
	defer tx.Rollback()
	invitation := &core.CargoInvitation{ID: id, Recipient: recipient}
	err = tx.QueryRow(`SELECT repository, normalized_name, package_name, inviter, permission_level, created_at
		FROM cargo_invitations WHERE id = ? AND recipient = ? AND repository = ?`, id, recipient, repository).Scan(
		&invitation.Repository, &invitation.NormalizedName, &invitation.Package,
		&invitation.Inviter, &invitation.Level, &invitation.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return core.ErrCargoInvitationInvalid
	}
	if err != nil {
		return fmt.Errorf("load Cargo invitation: %w", err)
	}
	if err := lockCargoPackageTeam(tx, invitation.Repository, invitation.NormalizedName); err != nil {
		return err
	}
	if accept {
		inviterID, identityErr := userIDForUsernameTx(tx, invitation.Inviter)
		if identityErr != nil {
			return core.ErrCargoInvitationInvalid
		}
		recipientID, identityErr := userIDForUsernameTx(tx, recipient)
		if identityErr != nil {
			return core.ErrCargoInvitationInvalid
		}
		if err := lockAccountLoginMethodsTx(tx, recipientID); err != nil {
			return err
		}
		inviterLevel, inviterMember, permissionErr := cargoEffectivePermissionTx(
			tx, invitation.Repository, invitation.NormalizedName, inviterID)
		if permissionErr != nil || !inviterMember || inviterLevel < core.CargoPermissionManage {
			return core.ErrCargoInvitationInvalid
		}
		if invitation.Level == core.CargoPermissionOwner && inviterLevel < core.CargoPermissionOwner {
			return core.ErrCargoInvitationInvalid
		}

		var memberLevel int
		err := tx.QueryRow(`SELECT permission_level FROM cargo_members
			WHERE repository = ? AND normalized_name = ? AND user_id = ?`,
			invitation.Repository, invitation.NormalizedName, recipientID).Scan(&memberLevel)
		if err == nil {
			return core.ErrCargoMemberExists
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect Cargo invitation membership: %w", err)
		}

		if invitation.Level == core.CargoPermissionOwner {
			if _, err := tx.Exec(`UPDATE cargo_members SET permission_level = ?
				WHERE repository = ? AND normalized_name = ? AND permission_level = ? AND user_id != ?`,
				core.CargoPermissionManage, invitation.Repository, invitation.NormalizedName, core.CargoPermissionOwner, recipientID); err != nil {
				return fmt.Errorf("demote previous Cargo L4 owner: %w", err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO cargo_members
			(repository, normalized_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
			invitation.Repository, invitation.NormalizedName, recipient, recipientID, invitation.Level, actedAt); err != nil {
			return fmt.Errorf("accept Cargo membership: %w", err)
		}
	}
	status := core.MessageActionRejected
	if accept {
		status = core.MessageActionAccepted
	}
	result, err := tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?,
		read_at = CASE WHEN read_at = 0 THEN ? ELSE read_at END
		WHERE id = ? AND recipient = ? AND action_kind = 'cargo_package_invite'
		AND action_status = ? AND (expires_at = 0 OR expires_at > ?)`,
		status, actedAt, actedAt, id, recipient, core.MessageActionPending, actedAt)
	if err != nil {
		return fmt.Errorf("update Cargo invitation message: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count Cargo invitation response: %w", err)
	}
	if changed != 1 {
		return core.ErrCargoInvitationInvalid
	}
	if _, err := tx.Exec(`DELETE FROM cargo_invitations WHERE id = ? AND recipient = ?`, id, recipient); err != nil {
		return fmt.Errorf("complete Cargo invitation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo invitation response: %w", err)
	}
	return nil
}

// SetMemberLevel updates the permission level for an existing package member.
func (s *CargoStore) SetMemberLevel(repository, normalizedName, actor, username string, level int) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if level < core.CargoPermissionPublish || level > core.CargoPermissionOwner {
		return errors.New("cargo permission level is invalid")
	}
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	actor = sanitizeCargoUsername(actor)
	username = sanitizeCargoUsername(username)
	targetID, err := s.db.userIDForUsername(username)
	if err != nil {
		return core.ErrCargoPackageNotFound
	}
	actorID := ""
	if actor != "" {
		actorID, err = s.db.userIDForUsername(actor)
		if err != nil {
			return core.ErrCargoPermissionDenied
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Cargo member update: %w", err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, targetID); err != nil {
		return err
	}
	if err := lockCargoPackageTeam(tx, repository, normalizedName); err != nil {
		return err
	}
	actorLevel := 0
	if actor != "" {
		if err := requireCargoMemberPermission(tx, repository, normalizedName, actorID, core.CargoPermissionManage); err != nil {
			return err
		}
		var actorMember bool
		actorLevel, actorMember, err = cargoEffectivePermissionTx(tx, repository, normalizedName, actorID)
		if err != nil || !actorMember {
			return core.ErrCargoPermissionDenied
		}
	}
	var current int
	if err := tx.QueryRow(`SELECT permission_level FROM cargo_members
		WHERE repository = ? AND normalized_name = ? AND user_id = ?`, repository, normalizedName, targetID).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return core.ErrCargoPackageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect Cargo member: %w", err)
	}
	if current == core.CargoPermissionOwner && level < core.CargoPermissionOwner {
		if err := requireAnotherFullCargoMember(tx, repository, normalizedName, targetID); err != nil {
			return err
		}
	}
	if level == core.CargoPermissionOwner && current != core.CargoPermissionOwner {
		if actor != "" {
			if actorLevel != core.CargoPermissionOwner || actor == username {
				return core.ErrCargoPermissionDenied
			}
			if _, err := tx.Exec(`UPDATE cargo_members SET permission_level = ?
				WHERE repository = ? AND normalized_name = ? AND user_id = ?`,
				current, repository, normalizedName, actorID); err != nil {
				return fmt.Errorf("exchange previous Cargo L4 owner permission: %w", err)
			}
		} else if _, err := tx.Exec(`UPDATE cargo_members SET permission_level = ?
			WHERE repository = ? AND normalized_name = ? AND permission_level = ? AND user_id != ?`,
			core.CargoPermissionManage, repository, normalizedName, core.CargoPermissionOwner, targetID); err != nil {
			return fmt.Errorf("demote previous Cargo L4 owner: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE cargo_members SET permission_level = ?
		WHERE repository = ? AND normalized_name = ? AND user_id = ?`, level, repository, normalizedName, targetID); err != nil {
		return fmt.Errorf("update Cargo member: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Cargo member update: %w", err)
	}
	return nil
}

// RemoveMember removes a single member from a Cargo package.
func (s *CargoStore) RemoveMember(repository, normalizedName, actor, username string) error {
	return s.RemoveMembers(repository, normalizedName, actor, []string{username})
}

// RemoveMembers removes collaborators from a Cargo package under mutual exclusion.
func (s *CargoStore) RemoveMembers(repository, normalizedName, actor string, usernames []string) error {
	repository, normalizedName = sanitizeCargoKey(repository, normalizedName)
	actor = sanitizeCargoUsername(actor)
	return s.db.removeTeamMembers(repository, normalizedName, actor, usernames, sanitizeCargoUsername, cargoTeamRemovalSpec)
}
