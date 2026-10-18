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

	"github.com/goccy/go-json"

	"renop/internal/core"
)

// Rename changes an account username and updates references across memberships, audit logs, and packages.
func (s *TokenStore) Rename(oldName, newName string, token *core.AccessToken) error {
	db := s.db
	if db == nil || db.SQLDB == nil || token == nil {
		return core.ErrDatabaseUnavailable
	}
	lowerOld := strings.ToLower(SanitizeInputString(strings.TrimSpace(oldName), maxTokenNameLen))
	lowerNew := strings.ToLower(SanitizeInputString(strings.TrimSpace(newName), maxTokenNameLen))
	if lowerOld == "" || lowerNew == "" {
		return errors.New("token name is invalid")
	}
	if token.DeletedAt > 0 {
		return core.ErrAccountDeleted
	}
	if lowerOld == lowerNew {
		token.Name = lowerNew
		return s.Save(token)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin token rename: %w", err)
	}
	defer tx.Rollback()
	var userID string
	if err := tx.QueryRow(`SELECT user_id FROM user_profiles WHERE username = ?`, lowerOld).Scan(&userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.ErrUserProfileNotFound
		}
		return fmt.Errorf("resolve profile before token rename: %w", err)
	}
	if err := lockAccountLoginMethodsTx(tx, userID); err != nil {
		return fmt.Errorf("lock account before token rename: %w", err)
	}
	currentToken, err := tokenByNameTx(tx, lowerOld)
	if err != nil {
		return fmt.Errorf("reload token before rename: %w", err)
	}
	if currentToken == nil {
		return core.ErrUserProfileNotFound
	}
	if currentToken.DeletedAt > 0 {
		return core.ErrAccountDeleted
	}
	token = currentToken
	if err := db.renameTokenInTx(tx, lowerOld, lowerNew, token); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE user_profiles SET username = ?, updated_at = ? WHERE username = ?`,
		lowerNew, time.Now().UnixMilli(), lowerOld); err != nil {
		return fmt.Errorf("rename user profile from %s to %s: %w", lowerOld, lowerNew, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit token rename: %w", err)
	}
	db.finishTokenRename(lowerOld, lowerNew, token)
	db.invalidateUserProfileCaches(lowerOld, lowerNew)
	if db.userIDCache != nil {
		db.userIDCache.Set(lowerNew, userID, 30*time.Minute)
	}
	return nil
}

func (db *DB) renameTokenInTx(tx *Tx, oldName, newName string, token *core.AccessToken) error {
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM tokens WHERE name = ?`, newName).Scan(&exists); err == nil {
		return core.ErrUsernameAlreadyExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect target username %s: %w", newName, err)
	}
	tokensJSON, err := json.MarshalOf(token.Tokens)
	if err != nil {
		return fmt.Errorf("encode token secrets: %w", err)
	}
	permissionsJSON, err := json.MarshalOf(token.Permissions)
	if err != nil {
		return fmt.Errorf("encode token permissions: %w", err)
	}
	var expiresAt sql.NullInt64
	if token.ExpiresAt != nil {
		expiresAt = sql.NullInt64{Int64: *token.ExpiresAt, Valid: true}
	}
	banReason, banReasonCode, bannedAt, bannedUntil, err := storedAccountBan(token)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO tokens
		(name, type, type_value, encrypted_secret, password_hash, tokens_json, created_at, description, expires_at,
		permissions_json, ban_reason, ban_reason_code, banned_at, banned_until)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newName, string(token.Identifier.Type), token.Identifier.Value, token.EncryptedSecret, token.PasswordHash,
		string(tokensJSON), token.CreatedAt, token.Description, expiresAt, string(permissionsJSON),
		banReason, banReasonCode, bannedAt, bannedUntil); err != nil {
		return fmt.Errorf("create renamed token %s: %w", newName, err)
	}
	if _, err := tx.Exec(`DELETE FROM tokens WHERE name = ?`, oldName); err != nil {
		return fmt.Errorf("remove previous token %s: %w", oldName, err)
	}

	updates := []struct {
		query string
		name  string
	}{
		{`UPDATE sessions SET username = ? WHERE username = ?`, "sessions"},
		{`UPDATE fido_devices SET username = ? WHERE username = ?`, "FIDO devices"},
		{`UPDATE gpg_signatures SET uploader = ? WHERE uploader = ?`, "GPG signatures"},
		{`UPDATE gpg_releases SET uploader = ? WHERE uploader = ?`, "GPG releases"},
		{`UPDATE audit_logs SET username = ? WHERE username = ?`, "audit subjects"},
		{`UPDATE audit_logs SET operator = ? WHERE operator = ?`, "audit operators"},
		{`UPDATE audit_logs SET initiator = ? WHERE initiator = ?`, "audit initiators"},
		{`UPDATE user_messages SET recipient = ? WHERE recipient = ?`, "message recipients"},
		{`UPDATE user_messages SET sender = ? WHERE sender = ?`, "message senders"},
		{`UPDATE maven_domain_members SET username = ? WHERE username = ?`, "Maven memberships"},
		{`UPDATE maven_artifacts SET publisher = ? WHERE publisher = ?`, "Maven artifact publishers"},
		{`UPDATE maven_versions SET publisher = ? WHERE publisher = ?`, "Maven version publishers"},
		{`UPDATE maven_domain_invitations SET inviter = ? WHERE inviter = ?`, "Maven invitation senders"},
		{`UPDATE maven_domain_invitations SET recipient = ? WHERE recipient = ?`, "Maven invitation recipients"},
		{`UPDATE cargo_members SET username = ? WHERE username = ?`, "Cargo memberships"},
		{`UPDATE cargo_versions SET publisher = ? WHERE publisher = ?`, "Cargo publishers"},
		{`UPDATE cargo_invitations SET inviter = ? WHERE inviter = ?`, "Cargo invitation senders"},
		{`UPDATE cargo_invitations SET recipient = ? WHERE recipient = ?`, "Cargo invitation recipients"},
		{`UPDATE docker_members SET username = ? WHERE username = ?`, "Docker memberships"},
		{`UPDATE docker_images SET publisher = ? WHERE publisher = ?`, "Docker image publishers"},
		{`UPDATE docker_tags SET publisher = ? WHERE publisher = ?`, "Docker tag publishers"},
		{`UPDATE docker_manifests SET publisher = ? WHERE publisher = ?`, "Docker manifest publishers"},
		{`UPDATE docker_invitations SET inviter = ? WHERE inviter = ?`, "Docker invitation senders"},
		{`UPDATE docker_invitations SET recipient = ? WHERE recipient = ?`, "Docker invitation recipients"},
		{`UPDATE npm_members SET username = ? WHERE username = ?`, "npm memberships"},
		{`UPDATE npm_versions SET publisher = ? WHERE publisher = ?`, "npm version publishers"},
		{`UPDATE npm_packages SET publisher = ? WHERE publisher = ?`, "npm package publishers"},
		{`UPDATE npm_invitations SET inviter = ? WHERE inviter = ?`, "npm invitation senders"},
		{`UPDATE npm_invitations SET recipient = ? WHERE recipient = ?`, "npm invitation recipients"},
		{`UPDATE review_tasks SET requested_by_name = ? WHERE requested_by_name = ?`, "review requesters"},
		{`UPDATE review_tasks SET decided_by_name = ? WHERE decided_by_name = ?`, "review decision makers"},
	}
	if db.ClickHouse != nil {
		if err := renameClickHouseUserGPGKeys(tx, oldName, newName); err != nil {
			return err
		}
	} else {
		updates = append(updates, struct {
			query string
			name  string
		}{`UPDATE user_gpg_keys SET username = ? WHERE username = ?`, "GPG keys"})
	}
	for _, update := range updates {
		if _, err := tx.Exec(update.query, newName, oldName); err != nil {
			return fmt.Errorf("rename %s from %s to %s: %w", update.name, oldName, newName, err)
		}
	}
	return nil
}

func renameClickHouseUserGPGKeys(tx *Tx, oldName, newName string) error {
	rows, err := tx.Query(`SELECT fingerprint, requested_id, added_at FROM user_gpg_keys WHERE username = ?`, oldName)
	if err != nil {
		return fmt.Errorf("list GPG keys before username change: %w", err)
	}
	type userGPGKey struct {
		fingerprint string
		requestedID string
		addedAt     int64
	}
	keys := make([]userGPGKey, 0, 10)
	for rows.Next() {
		var key userGPGKey
		if err := rows.Scan(&key.fingerprint, &key.requestedID, &key.addedAt); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read GPG key before username change: %w", err)
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate GPG keys before username change: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close GPG key query before username change: %w", err)
	}
	for _, key := range keys {
		if _, err := tx.Exec(`INSERT INTO user_gpg_keys (username, fingerprint, requested_id, added_at) VALUES (?, ?, ?, ?)`,
			newName, key.fingerprint, key.requestedID, key.addedAt); err != nil {
			return fmt.Errorf("copy GPG key during username change: %w", err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM user_gpg_keys WHERE username = ?`, oldName); err != nil {
		return fmt.Errorf("remove previous GPG key ownership during username change: %w", err)
	}
	return nil
}
