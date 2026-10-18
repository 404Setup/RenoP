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

// GetDockerImageAccess returns current image visibility and exact membership in one query.
func (s *DockerStore) GetDockerImageAccess(repository, imageName, username string) (exists, private, pushEnabled, member bool, level int, err error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, false, false, false, 0, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	username = sanitizeDockerUsername(username)
	userID := ""
	if username != "" && username != "guest" {
		userID, err = s.db.userIDForUsername(username)
		if errors.Is(err, core.ErrUserProfileNotFound) {
			err = nil
			userID = ""
		}
		if err != nil {
			return false, false, false, false, 0, err
		}
	}
	var privateValue, pushEnabledValue, explicitLevel, explicitMember, superRole, superMember int
	err = s.db.QueryRow(`SELECT i.private, i.push_enabled, COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM docker_images i LEFT JOIN docker_members m ON m.repository = i.repository
		AND m.image_name = i.image_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = i.super_team_prefix AND stm.user_id = ?
		WHERE i.repository = ? AND i.image_name = ?`, userID, userID, repository, imageName).Scan(
		&privateValue, &pushEnabledValue, &explicitLevel, &explicitMember, &superRole, &superMember)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, false, false, 0, nil
	}
	if err != nil {
		return false, false, false, false, 0, fmt.Errorf("inspect Docker image access: %w", err)
	}
	level, member = effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
	return true, privateValue != 0, pushEnabledValue != 0, member, level, nil
}

// DockerImageMemberLevels returns effective memberships for a bounded image batch.
func (s *DockerStore) DockerImageMemberLevels(repository, username string, imageNames []string) (map[string]int, error) {
	levels := make(map[string]int, len(imageNames))
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	if len(imageNames) == 0 {
		return levels, nil
	}
	if len(imageNames) > 100 {
		return nil, core.ErrDockerInvalidName
	}
	repository, _ = sanitizeDockerKey(repository, "")
	username = sanitizeDockerUsername(username)
	if repository == "" || username == "" || username == "guest" {
		return levels, nil
	}
	userID, err := s.db.userIDForUsername(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return levels, nil
	}
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(imageNames))
	for _, imageName := range imageNames {
		_, imageName = sanitizeDockerKey("", imageName)
		if imageName == "" {
			return nil, core.ErrDockerInvalidName
		}
		names = append(names, imageName)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(names)), ",")
	arguments := make([]any, 0, len(names)+3)
	arguments = append(arguments, userID, userID, repository)
	for _, imageName := range names {
		arguments = append(arguments, imageName)
	}
	rows, err := s.db.Query(`SELECT i.image_name, COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM docker_images i LEFT JOIN docker_members m ON m.repository = i.repository
		AND m.image_name = i.image_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = i.super_team_prefix AND stm.user_id = ?
		WHERE i.repository = ? AND i.image_name IN (`+placeholders+`)`, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list Docker image memberships: %w", err)
	}
	for rows.Next() {
		var imageName string
		var explicitLevel, explicitMember, superRole, superMember int
		if err := rows.Scan(&imageName, &explicitLevel, &explicitMember, &superRole, &superMember); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan Docker image membership: %w", err)
		}
		level, member := effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
		if member {
			levels[imageName] = level
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("iterate Docker image memberships: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close Docker image memberships: %w", err)
	}
	return levels, nil
}

func (s *DockerStore) HasDockerMembership(repository, username string) (bool, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	username = sanitizeDockerUsername(username)
	if username == "" {
		return false, nil
	}
	userID, err := s.db.userIDForUsername(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var exists int
	err = s.db.QueryRow(`SELECT 1 FROM docker_images i
		LEFT JOIN docker_members m ON m.repository = i.repository AND m.image_name = i.image_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = i.super_team_prefix AND stm.user_id = ?
		WHERE i.repository = ? AND (m.user_id IS NOT NULL OR stm.user_id IS NOT NULL) LIMIT 1`,
		userID, userID, repository).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check Docker membership: %w", err)
	}
	return true, nil
}

func (s *DockerStore) GetDockerMemberLevel(repository, imageName, username string) (int, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return 0, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	username = sanitizeDockerUsername(username)
	if username == "" {
		return core.DockerPermissionRead, nil
	}
	userID, identityErr := s.db.userIDForUsername(username)
	if errors.Is(identityErr, core.ErrUserProfileNotFound) {
		return core.DockerPermissionRead, nil
	}
	if identityErr != nil {
		return core.DockerPermissionRead, identityErr
	}
	var publisher string
	var explicitLevel, explicitMember, superRole, superMember int
	err := s.db.QueryRow(`SELECT i.publisher, COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM docker_images i LEFT JOIN docker_members m ON m.repository = i.repository
		AND m.image_name = i.image_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = i.super_team_prefix AND stm.user_id = ?
		WHERE i.repository = ? AND i.image_name = ?`, userID, userID, repository, imageName).Scan(
		&publisher, &explicitLevel, &explicitMember, &superRole, &superMember)
	if errors.Is(err, sql.ErrNoRows) {
		return core.DockerPermissionRead, nil
	}
	if err != nil {
		return core.DockerPermissionRead, fmt.Errorf("inspect Docker member level: %w", err)
	}
	level, member := effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
	if !member && strings.EqualFold(publisher, username) {
		return core.DockerPermissionFull, nil
	}
	return level, nil
}

func (s *DockerStore) ListDockerMembers(repository, imageName string) ([]*core.DockerMember, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	var pub string
	var createdAt int64
	if err := s.db.QueryRow(`SELECT publisher, created_at FROM docker_images WHERE repository = ? AND image_name = ?`,
		repository, imageName).Scan(&pub, &createdAt); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("load Docker publisher: %w", err)
	}
	rows, err := s.db.Query(
		`SELECT m.user_id, COALESCE(p.username, m.username), m.permission_level, m.added_at FROM docker_members m
		 LEFT JOIN user_profiles p ON p.user_id = m.user_id
		 WHERE m.repository = ? AND m.image_name = ? ORDER BY m.permission_level DESC, COALESCE(p.username, m.username) ASC`,
		repository, imageName,
	)
	if err != nil {
		return nil, fmt.Errorf("list Docker members: %w", err)
	}
	defer rows.Close()

	members := make([]*core.DockerMember, 0)
	hasPublisher := false

	for rows.Next() {
		m := &core.DockerMember{}
		if err := rows.Scan(&m.UserID, &m.Username, &m.Level, &m.AddedAt); err != nil {
			return nil, fmt.Errorf("scan Docker member: %w", err)
		}
		if pub != "" && m.Username == pub {
			hasPublisher = true
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Docker members: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	if pub != "" && !hasPublisher {
		if createdAt == 0 {
			createdAt = time.Now().UnixMilli()
		}
		userID, identityErr := s.db.ensureUserProfile(pub)
		if errors.Is(identityErr, core.ErrAccountDeleted) {
			return members, nil
		}
		if identityErr != nil {
			return nil, fmt.Errorf("resolve Docker publisher identity: %w", identityErr)
		}
		tx, err := s.db.Begin()
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		if err := lockAccountLoginMethodsTx(tx, userID); errors.Is(err, core.ErrAccountDeleted) {
			return members, nil
		} else if err != nil {
			return nil, err
		}
		level := core.DockerPermissionFull
		err = tx.QueryRow(`SELECT permission_level FROM docker_members
			WHERE repository = ? AND image_name = ? AND user_id = ?`, repository, imageName, userID).Scan(&level)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := tx.Exec(`INSERT INTO docker_members (repository, image_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
				repository, imageName, pub, userID, level, createdAt); err != nil {
				return nil, fmt.Errorf("restore Docker publisher membership: %w", err)
			}
		} else if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		members = append([]*core.DockerMember{{
			UserID:   userID,
			Username: pub,
			Level:    level,
			AddedAt:  createdAt,
		}}, members...)
	}
	return members, nil
}

func (s *DockerStore) CreateDockerInvitations(invitations []*core.DockerInvitation, messages []*core.UserMessage) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if len(invitations) == 0 || len(invitations) != len(messages) || len(invitations) > 20 {
		return errors.New("docker invitation is missing")
	}
	for i, invitation := range invitations {
		message := messages[i]
		if invitation == nil || message == nil {
			return errors.New("docker invitation is missing")
		}
		invitation.Repository, invitation.ImageName = sanitizeDockerKey(invitation.Repository, invitation.ImageName)
		invitation.Inviter = sanitizeDockerUsername(invitation.Inviter)
		invitation.Recipient = sanitizeDockerUsername(invitation.Recipient)
		if invitation.Level < core.DockerPermissionRead || invitation.Level > core.DockerPermissionOwner {
			return errors.New("docker invitation permission level is invalid")
		}
		if invitation.ID == "" || invitation.ID != message.ID || invitation.Recipient != strings.ToLower(strings.TrimSpace(message.Recipient)) {
			return errors.New("docker invitation message does not match its workflow record")
		}
		if err := normalizeMessage(message); err != nil {
			return err
		}
	}
	first := invitations[0]
	inviterID, identityErr := s.db.ensureUserProfile(first.Inviter)
	if identityErr != nil {
		return core.ErrDockerPermissionDenied
	}
	recipientIDs := make(map[string]string, len(invitations))
	for _, invitation := range invitations {
		recipientID, err := s.db.ensureUserProfile(invitation.Recipient)
		if err != nil {
			return core.ErrDockerPermissionDenied
		}
		recipientIDs[invitation.Recipient] = recipientID
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Docker invitation: %w", err)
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

	if err := lockDockerImageTeam(tx, first.Repository, first.ImageName); err != nil {
		return err
	}
	inviterLevel, inviterMember, err := dockerEffectivePermissionTx(tx, first.Repository, first.ImageName, inviterID)
	if err != nil {
		return err
	}
	if !inviterMember {
		var pub string
		var createdAt int64
		_ = tx.QueryRow(`SELECT publisher, created_at FROM docker_images WHERE repository = ? AND image_name = ?`, first.Repository, first.ImageName).Scan(&pub, &createdAt)
		if pub != "" && pub == first.Inviter {
			inviterLevel = core.DockerPermissionOwner
			if createdAt == 0 {
				createdAt = first.CreatedAt
			}
			if _, err := tx.Exec(`INSERT INTO docker_members (repository, image_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
				first.Repository, first.ImageName, first.Inviter, inviterID, core.DockerPermissionOwner, createdAt); err != nil {
				return fmt.Errorf("restore Docker inviter membership: %w", err)
			}
		} else {
			return core.ErrDockerPermissionDenied
		}
	} else if inviterLevel < core.DockerPermissionTeam {
		return core.ErrDockerPermissionDenied
	}

	for i, invitation := range invitations {
		message := messages[i]
		if invitation.Repository != first.Repository || invitation.ImageName != first.ImageName || invitation.Inviter != first.Inviter {
			return errors.New("docker invitation batch targets multiple images")
		}
		if invitation.Level == core.DockerPermissionOwner && inviterLevel < core.DockerPermissionOwner {
			return core.ErrDockerPermissionDenied
		}
		recipientID := recipientIDs[invitation.Recipient]
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM docker_members WHERE repository = ? AND image_name = ? AND user_id = ?`,
			invitation.Repository, invitation.ImageName, recipientID).Scan(&exists); err == nil {
			return core.ErrDockerMemberExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect Docker invitation recipient: %w", err)
		}

		var existingID, existingStatus string
		var existingExpiry int64
		var existingInviterLevel int
		err := tx.QueryRow(`SELECT i.id, COALESCE(m.action_status, ''), COALESCE(m.expires_at, 0),
			COALESCE(inviter.permission_level, 0) FROM docker_invitations i
			LEFT JOIN user_messages m ON m.id = i.id AND m.recipient = i.recipient
			LEFT JOIN user_profiles inviter_profile ON inviter_profile.username = i.inviter
			LEFT JOIN docker_members inviter ON inviter.repository = i.repository
				AND inviter.image_name = i.image_name AND inviter.user_id = inviter_profile.user_id
			WHERE i.repository = ? AND i.image_name = ? AND i.recipient = ?`,
			invitation.Repository, invitation.ImageName, invitation.Recipient).Scan(
			&existingID, &existingStatus, &existingExpiry, &existingInviterLevel,
		)
		if err == nil && existingStatus == core.MessageActionPending &&
			existingExpiry > invitation.CreatedAt && existingInviterLevel >= core.DockerPermissionTeam {
			return core.ErrDockerInvitationExists
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect pending Docker invitation: %w", err)
		}
		if err == nil {
			if err := cancelDockerInvitations(tx,
				`repository = ? AND image_name = ? AND recipient = ?`,
				[]any{invitation.Repository, invitation.ImageName, invitation.Recipient}, invitation.CreatedAt); err != nil {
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
			return fmt.Errorf("create Docker invitation message: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO docker_invitations
			(id, repository, image_name, inviter, recipient, permission_level, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, invitation.ID, invitation.Repository, invitation.ImageName,
			invitation.Inviter, invitation.Recipient, invitation.Level, invitation.CreatedAt); err != nil {
			return fmt.Errorf("create Docker invitation: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Docker invitation: %w", err)
	}
	return nil
}

func (s *DockerStore) ForceAddDockerMembers(repository, imageName, actor string, usernames []string, level int) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if len(usernames) == 0 || len(usernames) > 20 {
		return errors.New("docker member addition batch is invalid")
	}
	if level < core.DockerPermissionRead || level > core.DockerPermissionOwner {
		return errors.New("docker permission level is invalid")
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	actor = sanitizeDockerUsername(actor)
	normalizedUsers := make([]string, 0, len(usernames))
	userIDs := make(map[string]string, len(usernames))
	seen := make(map[string]struct{}, len(usernames))
	for _, candidate := range usernames {
		username := sanitizeDockerUsername(candidate)
		if username == "" {
			return errors.New("docker member name is invalid")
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
	if len(normalizedUsers) == 0 || (level == core.DockerPermissionOwner && len(normalizedUsers) != 1) {
		return errors.New("docker L4 ownership can only be assigned to one member at a time")
	}
	now := time.Now().UnixMilli()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Docker force member addition: %w", err)
	}
	defer tx.Rollback()

	if err := lockDockerImageTeam(tx, repository, imageName); err != nil {
		return err
	}
	for _, username := range normalizedUsers {
		var existingLevel int
		if err := lockAccountLoginMethodsTx(tx, userIDs[username]); err != nil {
			return err
		}
		err := tx.QueryRow(`SELECT permission_level FROM docker_members WHERE repository = ? AND image_name = ? AND user_id = ?`,
			repository, imageName, userIDs[username]).Scan(&existingLevel)
		if err == nil {
			return core.ErrDockerMemberExists
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check Docker member: %w", err)
		}
	}
	if level == core.DockerPermissionOwner {
		if _, err := tx.Exec(`UPDATE docker_members SET permission_level = ?
			WHERE repository = ? AND image_name = ? AND permission_level = ?`,
			core.DockerPermissionTeam, repository, imageName, core.DockerPermissionOwner); err != nil {
			return fmt.Errorf("demote previous Docker L4 owner: %w", err)
		}
		if _, err := tx.Exec(`UPDATE docker_images SET publisher = ? WHERE repository = ? AND image_name = ?`,
			normalizedUsers[0], repository, imageName); err != nil {
			return fmt.Errorf("update Docker image owner: %w", err)
		}
	}
	for _, username := range normalizedUsers {
		if _, err := tx.Exec(`INSERT INTO docker_members (repository, image_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
			repository, imageName, username, userIDs[username], level, now); err != nil {
			return fmt.Errorf("insert Docker member: %w", err)
		}

		if err := cancelDockerInvitations(tx, `repository = ? AND image_name = ? AND recipient = ?`, []any{repository, imageName, username}, now); err != nil {
			return err
		}

		if err := insertAcceptedMembershipMessage(tx, username, actor, "docker_image_invite",
			"Docker container image membership added",
			fmt.Sprintf("%s added you to collaborate on %s with L%d permission.", actor, imageName, level), MembershipInvitePayload{
				Repository: repository,
				Image:      imageName,
				Inviter:    actor,
				Level:      level,
			}, now); err != nil {
			return fmt.Errorf("create Docker membership message: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Docker force member addition: %w", err)
	}
	return nil
}

func (s *DockerStore) RespondDockerInvitation(id, recipient, repository string, accept bool, actedAt int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	id = SanitizeInputString(strings.TrimSpace(id), 64)
	recipient = sanitizeDockerUsername(recipient)
	repository, _ = sanitizeDockerKey(repository, "")
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Docker invitation response: %w", err)
	}
	defer tx.Rollback()

	invitation := &core.DockerInvitation{ID: id, Recipient: recipient}
	err = tx.QueryRow(`SELECT repository, image_name, inviter, permission_level, created_at
		FROM docker_invitations WHERE id = ? AND recipient = ? AND repository = ?`, id, recipient, repository).Scan(
		&invitation.Repository, &invitation.ImageName, &invitation.Inviter, &invitation.Level, &invitation.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return core.ErrDockerInvitationInvalid
	}
	if err != nil {
		return fmt.Errorf("load Docker invitation: %w", err)
	}
	if err := lockDockerImageTeam(tx, invitation.Repository, invitation.ImageName); err != nil {
		return err
	}

	if accept {
		inviterID, identityErr := userIDForUsernameTx(tx, invitation.Inviter)
		if identityErr != nil {
			return core.ErrDockerInvitationInvalid
		}
		recipientID, identityErr := userIDForUsernameTx(tx, recipient)
		if identityErr != nil {
			return core.ErrDockerInvitationInvalid
		}
		if err := lockAccountLoginMethodsTx(tx, recipientID); err != nil {
			return err
		}
		inviterLevel, inviterMember, permissionErr := dockerEffectivePermissionTx(
			tx, invitation.Repository, invitation.ImageName, inviterID)
		if permissionErr != nil {
			return permissionErr
		}
		if !inviterMember || inviterLevel < core.DockerPermissionTeam {
			return core.ErrDockerInvitationInvalid
		}
		if invitation.Level == core.DockerPermissionOwner && inviterLevel < core.DockerPermissionOwner {
			return core.ErrDockerInvitationInvalid
		}

		var memberLevel int
		err := tx.QueryRow(`SELECT permission_level FROM docker_members
			WHERE repository = ? AND image_name = ? AND user_id = ?`,
			invitation.Repository, invitation.ImageName, recipientID).Scan(&memberLevel)
		if err == nil {
			return core.ErrDockerMemberExists
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("inspect Docker invitation membership: %w", err)
		}

		if invitation.Level == core.DockerPermissionOwner {
			if _, err := tx.Exec(`UPDATE docker_members SET permission_level = ?
				WHERE repository = ? AND image_name = ? AND permission_level = ? AND user_id != ?`,
				core.DockerPermissionTeam, invitation.Repository, invitation.ImageName, core.DockerPermissionOwner, recipientID); err != nil {
				return fmt.Errorf("demote previous Docker L4 owner: %w", err)
			}
			if _, err := tx.Exec(`UPDATE docker_images SET publisher = ? WHERE repository = ? AND image_name = ?`,
				recipient, invitation.Repository, invitation.ImageName); err != nil {
				return fmt.Errorf("update Docker image owner: %w", err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO docker_members
			(repository, image_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
			invitation.Repository, invitation.ImageName, recipient, recipientID, invitation.Level, actedAt); err != nil {
			return fmt.Errorf("accept Docker membership: %w", err)
		}
	}

	status := core.MessageActionRejected
	if accept {
		status = core.MessageActionAccepted
	}
	result, err := tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?,
		read_at = CASE WHEN read_at = 0 THEN ? ELSE read_at END
		WHERE id = ? AND recipient = ? AND action_kind = 'docker_image_invite'
		AND action_status = ? AND (expires_at = 0 OR expires_at > ?)`,
		status, actedAt, actedAt, id, recipient, core.MessageActionPending, actedAt)
	if err != nil {
		return fmt.Errorf("update Docker invitation message: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count Docker invitation response: %w", err)
	}
	if changed != 1 {
		return core.ErrDockerInvitationInvalid
	}
	if _, err := tx.Exec(`DELETE FROM docker_invitations WHERE id = ? AND recipient = ?`, id, recipient); err != nil {
		return fmt.Errorf("complete Docker invitation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Docker invitation response: %w", err)
	}
	return nil
}

func (s *DockerStore) SetDockerMemberLevel(repository, imageName, actor, username string, level int) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if level < core.DockerPermissionRead || level > core.DockerPermissionOwner {
		return errors.New("docker permission level is invalid")
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	actor = sanitizeDockerUsername(actor)
	username = sanitizeDockerUsername(username)
	targetID, err := s.db.userIDForUsername(username)
	if err != nil {
		return core.ErrDockerImageNotFound
	}
	actorID := ""
	if actor != "" {
		actorID, err = s.db.userIDForUsername(actor)
		if err != nil {
			return core.ErrDockerPermissionDenied
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Docker member update: %w", err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, targetID); err != nil {
		return err
	}

	if err := lockDockerImageTeam(tx, repository, imageName); err != nil {
		return err
	}
	actorLevel := 0
	if actor != "" {
		if err := requireDockerMemberPermission(tx, repository, imageName, actorID, core.DockerPermissionTeam); err != nil {
			return err
		}
		var actorMember bool
		actorLevel, actorMember, err = dockerEffectivePermissionTx(tx, repository, imageName, actorID)
		if err != nil {
			return err
		}
		if !actorMember {
			return core.ErrDockerPermissionDenied
		}
	}
	var current int
	if err := tx.QueryRow(`SELECT permission_level FROM docker_members
		WHERE repository = ? AND image_name = ? AND user_id = ?`, repository, imageName, targetID).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return core.ErrDockerImageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect Docker member: %w", err)
	}
	if current == core.DockerPermissionOwner && level < core.DockerPermissionOwner {
		if err := requireAnotherFullDockerMember(tx, repository, imageName, targetID); err != nil {
			return err
		}
	}
	if level == core.DockerPermissionOwner && current != core.DockerPermissionOwner {
		if actor != "" {
			if actorLevel != core.DockerPermissionOwner || actor == username {
				return core.ErrDockerPermissionDenied
			}
			if _, err := tx.Exec(`UPDATE docker_members SET permission_level = ?
				WHERE repository = ? AND image_name = ? AND user_id = ?`,
				current, repository, imageName, actorID); err != nil {
				return fmt.Errorf("exchange previous Docker L4 owner permission: %w", err)
			}
		} else if _, err := tx.Exec(`UPDATE docker_members SET permission_level = ?
			WHERE repository = ? AND image_name = ? AND permission_level = ? AND user_id != ?`,
			core.DockerPermissionTeam, repository, imageName, core.DockerPermissionOwner, targetID); err != nil {
			return fmt.Errorf("demote previous Docker L4 owner: %w", err)
		}
		if _, err := tx.Exec(`UPDATE docker_images SET publisher = ? WHERE repository = ? AND image_name = ?`,
			username, repository, imageName); err != nil {
			return fmt.Errorf("update Docker image owner: %w", err)
		}
	}
	if _, err := tx.Exec(`UPDATE docker_members SET permission_level = ?
		WHERE repository = ? AND image_name = ? AND user_id = ?`, level, repository, imageName, targetID); err != nil {
		return fmt.Errorf("update Docker member: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Docker member update: %w", err)
	}
	return nil
}

func (s *DockerStore) RemoveDockerMember(repository, imageName, actor, username string) error {
	return s.RemoveDockerMembers(repository, imageName, actor, []string{username})
}

func (s *DockerStore) RemoveDockerMembers(repository, imageName, actor string, usernames []string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	actor = sanitizeDockerUsername(actor)
	return s.db.removeTeamMembers(repository, imageName, actor, usernames, sanitizeDockerUsername, dockerTeamRemovalSpec)
}

func dockerEffectivePermissionTx(tx *Tx, repository, imageName, userID string) (int, bool, error) {
	if tx == nil || userID == "" {
		return 0, false, core.ErrDockerPermissionDenied
	}
	var explicitLevel, explicitMember, superRole, superMember int
	err := tx.QueryRow(`SELECT COALESCE(m.permission_level, 0),
		CASE WHEN m.user_id IS NULL THEN 0 ELSE 1 END, COALESCE(stm.role_level, 0),
		CASE WHEN stm.user_id IS NULL THEN 0 ELSE 1 END
		FROM docker_images i LEFT JOIN docker_members m ON m.repository = i.repository
		AND m.image_name = i.image_name AND m.user_id = ?
		LEFT JOIN super_team_members stm ON stm.team_prefix = i.super_team_prefix AND stm.user_id = ?
		WHERE i.repository = ? AND i.image_name = ?`,
		userID, userID, repository, imageName).Scan(&explicitLevel, &explicitMember, &superRole, &superMember)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, core.ErrDockerImageNotFound
	}
	if err != nil {
		return 0, false, fmt.Errorf("inspect Docker member permission: %w", err)
	}
	level, member := effectiveBoundPermission(explicitLevel, explicitMember != 0, superRole, superMember != 0)
	return level, member, nil
}

func requireDockerMemberPermission(tx *Tx, repository, imageName, userID string, required int) error {
	level, member, err := dockerEffectivePermissionTx(tx, repository, imageName, userID)
	if err != nil {
		if errors.Is(err, core.ErrDockerImageNotFound) {
			return core.ErrDockerPermissionDenied
		}
		return err
	}
	if !member || level < required {
		return core.ErrDockerPermissionDenied
	}
	return nil
}

func lockDockerImageTeam(tx *Tx, repository, imageName string) error {
	if err := lockDockerImageRow(tx, repository, imageName); err != nil {
		return err
	}
	return ensureResourceMutableQuery(tx.QueryRow, dockerLockTarget(repository, imageName, ""), false)
}

func lockDockerImageRow(tx *Tx, repository, imageName string) error {
	if _, err := tx.Exec(`UPDATE docker_images SET updated_at = updated_at
		WHERE repository = ? AND image_name = ?`, repository, imageName); err != nil {
		return fmt.Errorf("lock Docker image team: %w", err)
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM docker_images WHERE repository = ? AND image_name = ?`,
		repository, imageName).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return core.ErrDockerImageNotFound
	} else if err != nil {
		return fmt.Errorf("inspect Docker image team lock: %w", err)
	}
	return nil
}

func requireAnotherFullDockerMember(tx *Tx, repository, imageName, excludedUserID string) error {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM docker_members WHERE repository = ? AND image_name = ?
		AND permission_level = ? AND user_id <> ?`, repository, imageName, core.DockerPermissionOwner, excludedUserID).Scan(&count); err != nil {
		return fmt.Errorf("count Docker L4 members: %w", err)
	}
	if count == 0 {
		return core.ErrDockerLastFullMember
	}
	return nil
}

func cancelDockerInvitations(tx *Tx, whereClause string, args []any, actedAt int64) error {
	if tx == nil {
		return errors.New("transaction unavailable")
	}
	rows, err := tx.Query(`SELECT id, recipient FROM docker_invitations WHERE `+whereClause, args...)
	if err != nil {
		return fmt.Errorf("find Docker invitations to cancel: %w", err)
	}
	defer rows.Close()

	type item struct{ id, recipient string }
	var toCancel []item
	for rows.Next() {
		var id, recipient string
		if err := rows.Scan(&id, &recipient); err == nil {
			toCancel = append(toCancel, item{id, recipient})
		}
	}
	_ = rows.Close()

	for _, it := range toCancel {
		_, _ = tx.Exec(`UPDATE user_messages SET action_status = ?, acted_at = ?
			WHERE id = ? AND recipient = ? AND action_kind = 'docker_image_invite' AND action_status = ?`,
			core.MessageActionCancelled, actedAt, it.id, it.recipient, core.MessageActionPending)
		_, _ = tx.Exec(`DELETE FROM docker_invitations WHERE id = ? AND recipient = ?`, it.id, it.recipient)
	}
	return nil
}
