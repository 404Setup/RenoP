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
	"slices"
	"strings"
	"time"

	"github.com/goccy/go-json"

	"renop/internal/core"
	"renop/pkg/id"
)

func tokenByNameTx(tx *Tx, name string) (*core.AccessToken, error) {
	var tokenName, tokenType, encryptedSecret, passwordHash, tokensJSON, createdAt, description, permissionsJSON, banReason, banReasonCode string
	var typeValue int32
	var expiresAt, bannedUntil sql.NullInt64
	var bannedAt, deletedAt, emailReleasedAt, auditPurgedAt int64
	err := tx.QueryRow(`SELECT `+tokenSelectColumns+` FROM tokens WHERE name = ?`, name).
		Scan(&tokenName, &tokenType, &typeValue, &encryptedSecret, &passwordHash, &tokensJSON,
			&createdAt, &description, &expiresAt, &permissionsJSON, &banReason, &banReasonCode, &bannedAt, &bannedUntil,
			&deletedAt, &emailReleasedAt, &auditPurgedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseTokenRow(tokenName, tokenType, typeValue, encryptedSecret, passwordHash,
		tokensJSON, createdAt, description, expiresAt, permissionsJSON, banReason, banReasonCode, bannedAt, bannedUntil,
		deletedAt, emailReleasedAt, auditPurgedAt)
}

func (db *DB) saveTokenInTx(tx *Tx, name string, token *core.AccessToken) error {
	if len(token.Tokens) > 0 {
		userID, err := userIDForUsernameTx(tx, name)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM user_api_tokens
			WHERE user_id = ? AND name LIKE ?`, userID, core.LegacyAPITokenNamePrefix+"%"); err != nil {
			return fmt.Errorf("replace migrated API tokens for %s: %w", name, err)
		}
		if err := migrateLegacySecretsTx(tx, userID, name, token.Tokens,
			time.Now().UnixMilli()); err != nil {
			return err
		}
		token.Tokens = []string{}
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
	if _, err := tx.Exec(db.Dialect.UpsertTokenQuery(), name, string(token.Identifier.Type), token.Identifier.Value,
		token.EncryptedSecret, token.PasswordHash, string(tokensJSON), token.CreatedAt, token.Description,
		expiresAt, string(permissionsJSON), banReason, banReasonCode, bannedAt, bannedUntil); err != nil {
		return fmt.Errorf("update token %s: %w", name, err)
	}
	return nil
}

// GetByName looks up an access token by username.
func (s *TokenStore) GetByName(name string) (*core.AccessToken, error) {
	db := s.db
	if db == nil || db.SQLDB == nil || name == "" {
		return nil, nil
	}
	name = SanitizeInputString(strings.TrimSpace(name), maxTokenNameLen)
	if name == "" {
		return nil, nil
	}

	lowerName := strings.ToLower(name)
	tok, err := db.tokenCache.GetOrLoad(lowerName, func() (*core.AccessToken, time.Duration, error) {
		query := `SELECT ` + tokenSelectColumns + ` FROM tokens WHERE name = ?`
		row := db.QueryRow(query, lowerName)
		var tokenName, tokenType, encryptedSecret, passwordHash, tokensJSON, createdAt, description, permissionsJSON, banReason, banReasonCode string
		var typeValue int32
		var expiresAt, bannedUntil sql.NullInt64
		var bannedAt, deletedAt, emailReleasedAt, auditPurgedAt int64
		if scanErr := row.Scan(&tokenName, &tokenType, &typeValue, &encryptedSecret, &passwordHash,
			&tokensJSON, &createdAt, &description, &expiresAt, &permissionsJSON,
			&banReason, &banReasonCode, &bannedAt, &bannedUntil, &deletedAt, &emailReleasedAt, &auditPurgedAt); errors.Is(scanErr, sql.ErrNoRows) {
			return nil, 30 * time.Second, nil
		} else if scanErr != nil {
			return nil, 0, fmt.Errorf("failed to query token by name (%s): %w", lowerName, scanErr)
		}
		loaded, parseErr := parseTokenRow(tokenName, tokenType, typeValue, encryptedSecret, passwordHash,
			tokensJSON, createdAt, description, expiresAt, permissionsJSON, banReason, banReasonCode, bannedAt, bannedUntil,
			deletedAt, emailReleasedAt, auditPurgedAt)
		return loaded, 10 * time.Minute, parseErr
	})
	if err != nil {
		return nil, err
	}
	return tok, nil
}

// GetBySecret looks up an access token by an API secret.
func (s *TokenStore) GetBySecret(secret string) (*core.AccessToken, error) {
	db := s.db
	if db == nil || db.SQLDB == nil || secret == "" {
		return nil, nil
	}
	secret = SanitizeInputString(secret, maxTokenSecretLen)
	if secret == "" {
		return nil, nil
	}
	if credential, err := db.GetAPITokenByHash(core.HashAPITokenSecret(secret), ""); err != nil {
		return nil, err
	} else if credential != nil {
		return credential.Account, nil
	}

	if tok, ok := db.tokenSecretCache.Get(secret); ok {
		return tok, nil
	}

	escapedSecret := escapeJSONLikeSecret(secret)
	tokenGeneration := db.tokenCache.Generation()
	secretGeneration := db.tokenSecretCache.Generation()
	query := `SELECT ` + tokenSelectColumns + ` FROM tokens WHERE tokens_json LIKE ? ESCAPE '\'`
	rows, err := db.Query(query, "%\""+escapedSecret+"\"%")
	if err != nil {
		return nil, fmt.Errorf("failed to query token by secret: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tokenName, tokenType, encryptedSecret, passwordHash, tokensJSON, createdAt, description, permissionsJSON, banReason, banReasonCode string
		var typeValue int32
		var expiresAt, bannedUntil sql.NullInt64
		var bannedAt, deletedAt, emailReleasedAt, auditPurgedAt int64

		if err := rows.Scan(&tokenName, &tokenType, &typeValue, &encryptedSecret, &passwordHash, &tokensJSON,
			&createdAt, &description, &expiresAt, &permissionsJSON, &banReason, &banReasonCode, &bannedAt, &bannedUntil,
			&deletedAt, &emailReleasedAt, &auditPurgedAt); err != nil {
			return nil, fmt.Errorf("failed to scan token: %w", err)
		}

		tok, err := parseTokenRow(tokenName, tokenType, typeValue, encryptedSecret, passwordHash, tokensJSON,
			createdAt, description, expiresAt, permissionsJSON, banReason, banReasonCode, bannedAt, bannedUntil,
			deletedAt, emailReleasedAt, auditPurgedAt)
		if err != nil {
			return nil, err
		}
		if slices.Contains(tok.Tokens, secret) {
			db.tokenCache.SetIfGeneration(tok.Name, tok, 10*time.Minute, tokenGeneration)
			db.tokenSecretCache.SetIfGeneration(secret, tok, 10*time.Minute, secretGeneration)
			return tok, nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate tokens by secret: %w", err)
	}

	db.tokenSecretCache.SetIfGeneration(secret, nil, 30*time.Second, secretGeneration)
	return nil, nil
}

// Save persists an AccessToken record.
func (s *TokenStore) Save(token *core.AccessToken) error {
	db := s.db
	if db == nil || db.SQLDB == nil || token == nil {
		return nil
	}
	token.Name = SanitizeInputString(strings.TrimSpace(token.Name), maxTokenNameLen)
	token.Description = SanitizeInputString(token.Description, 2048)
	if token.Name == "" {
		return nil
	}

	token.Name = strings.ToLower(token.Name)
	name := token.Name

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin token save (%s): %w", name, err)
	}
	defer tx.Rollback()
	var userID string
	err = tx.QueryRow(`SELECT user_id FROM user_profiles WHERE username = ?`, name).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		userID = id.New()
		if _, err := tx.Exec(`INSERT INTO user_profiles
			(user_id, username, nickname, rename_window_started_at, rename_count, updated_at)
			VALUES (?, ?, '', 0, 0, ?)`, userID, name, time.Now().UnixMilli()); err != nil {
			return fmt.Errorf("create stable user identity for %s: %w", name, err)
		}
	} else if err != nil {
		return fmt.Errorf("resolve stable user identity for %s: %w", name, err)
	} else if err := lockAccountLoginMethodsTx(tx, userID); err != nil {
		return fmt.Errorf("lock account before token save (%s): %w", name, err)
	}
	if err := db.saveTokenInTx(tx, name, token); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit token save (%s): %w", name, err)
	}

	db.finishTokenUpdate(name, token)
	if db.userIDCache != nil {
		db.userIDCache.Set(name, userID, 30*time.Minute)
	}

	return nil
}

// Update applies one mutation to the latest persisted token while holding the account write lock.
func (s *TokenStore) Update(name string, updateFn func(*core.AccessToken)) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	name = strings.ToLower(SanitizeInputString(strings.TrimSpace(name), maxTokenNameLen))
	if name == "" || updateFn == nil {
		return errors.New("token update is invalid")
	}
	userID, err := db.userIDForExistingAccount(name)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin token update (%s): %w", name, err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, userID); err != nil {
		return fmt.Errorf("lock account before token update (%s): %w", name, err)
	}
	token, err := tokenByNameTx(tx, name)
	if err != nil {
		return fmt.Errorf("reload token before update (%s): %w", name, err)
	}
	if token == nil {
		return core.ErrUserProfileNotFound
	}
	updateFn(token)
	token.Name = name
	token.Description = SanitizeInputString(token.Description, 2048)
	if err := db.saveTokenInTx(tx, name, token); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit token update (%s): %w", name, err)
	}
	db.finishTokenUpdate(name, token)
	return nil
}

// Create inserts a new account and immutable profile atomically without replacing an existing username.
func (s *TokenStore) Create(token *core.AccessToken, nickname string, changedAt int64) error {
	db := s.db
	if db == nil || db.SQLDB == nil || token == nil {
		return core.ErrDatabaseUnavailable
	}
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin token creation: %w", err)
	}
	defer tx.Rollback()
	if err := createTokenTx(tx, token, nickname, changedAt); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit token creation %s: %w", token.Name, err)
	}
	if len(token.Tokens) > 0 {
		token.Tokens = []string{}
	}
	db.finishTokenUpdate(token.Name, token)
	return nil
}

func createTokenTx(tx *Tx, token *core.AccessToken, nickname string, changedAt int64) error {
	if token == nil {
		return core.ErrDatabaseUnavailable
	}
	name, valid := core.NormalizeUsername(token.Name)
	if !valid {
		return errors.New("token name is invalid")
	}
	nickname, valid = core.NormalizeNickname(nickname)
	if !valid {
		return errors.New("nickname is invalid")
	}
	token.Name = name
	token.Description = SanitizeInputString(token.Description, 2048)
	legacySecrets := append([]string(nil), token.Tokens...)
	persistedTokens := token.Tokens
	if len(legacySecrets) > 0 {
		persistedTokens = []string{}
	}
	tokensJSON, err := json.MarshalOf(persistedTokens)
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
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM tokens WHERE name = ?`, name).Scan(&exists); err == nil {
		return core.ErrUsernameAlreadyExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect token name %s: %w", name, err)
	}
	if _, err := tx.Exec(`INSERT INTO tokens
		(name, type, type_value, encrypted_secret, password_hash, tokens_json, created_at, description, expires_at,
		permissions_json, ban_reason, ban_reason_code, banned_at, banned_until)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, string(token.Identifier.Type), token.Identifier.Value, token.EncryptedSecret, token.PasswordHash,
		string(tokensJSON), token.CreatedAt, token.Description, expiresAt, string(permissionsJSON),
		banReason, banReasonCode, bannedAt, bannedUntil); err != nil {
		return fmt.Errorf("create token %s: %w", name, err)
	}
	if changedAt <= 0 {
		changedAt = time.Now().UnixMilli()
	}
	userID := id.New()
	if _, err := tx.Exec(`INSERT INTO user_profiles
		(user_id, username, nickname, rename_window_started_at, rename_count, updated_at)
		VALUES (?, ?, ?, 0, 0, ?)`, userID, name, nickname, changedAt); err != nil {
		return fmt.Errorf("create profile for token %s: %w", name, err)
	}
	if len(legacySecrets) > 0 {
		if err := migrateLegacySecretsTx(tx, userID, name, legacySecrets, changedAt); err != nil {
			return err
		}
	}
	return nil
}

// Count returns the total count of non-deleted tokens.
func (s *TokenStore) Count() (uint64, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return 0, nil
	}

	var count uint64
	err := db.QueryRow(`SELECT COUNT(*) FROM tokens WHERE deleted_at = 0`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count tokens: %w", err)
	}

	return count, nil
}

// GetAll loads all access tokens and refreshes local caches.
func (s *TokenStore) GetAll() ([]*core.AccessToken, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, nil
	}

	tokenGeneration := db.tokenCache.Generation()
	secretGeneration := db.tokenSecretCache.Generation()
	query := `SELECT ` + tokenSelectColumns + ` FROM tokens`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all tokens: %w", err)
	}
	defer rows.Close()

	tokens := make([]*core.AccessToken, 0, 16)
	for rows.Next() {
		var tokenName, tokenType, encryptedSecret, passwordHash, tokensJSON, createdAt, description, permissionsJSON, banReason, banReasonCode string
		var typeValue int32
		var expiresAt, bannedUntil sql.NullInt64
		var bannedAt, deletedAt, emailReleasedAt, auditPurgedAt int64

		if err := rows.Scan(&tokenName, &tokenType, &typeValue, &encryptedSecret, &passwordHash, &tokensJSON,
			&createdAt, &description, &expiresAt, &permissionsJSON, &banReason, &banReasonCode, &bannedAt, &bannedUntil,
			&deletedAt, &emailReleasedAt, &auditPurgedAt); err != nil {
			return nil, fmt.Errorf("failed to scan token: %w", err)
		}

		tok, err := parseTokenRow(tokenName, tokenType, typeValue, encryptedSecret, passwordHash, tokensJSON,
			createdAt, description, expiresAt, permissionsJSON, banReason, banReasonCode, bannedAt, bannedUntil,
			deletedAt, emailReleasedAt, auditPurgedAt)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		db.tokenCache.SetIfGeneration(tok.Name, tok, 10*time.Minute, tokenGeneration)
		for _, t := range tok.Tokens {
			db.tokenSecretCache.SetIfGeneration(t, tok, 10*time.Minute, secretGeneration)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tokens, nil
}

// SearchNames returns a bounded, index-friendly prefix match without
// loading token secrets or permission data into the autocomplete request path.
func (s *TokenStore) SearchNames(prefix string, limit int, now int64, includePrivate bool) ([]string, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return []string{}, nil
	}
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if prefix == "" {
		return []string{}, nil
	}
	if limit < 1 || limit > 20 {
		limit = 8
	}
	escapedPrefix := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(prefix) + "%"
	privacy := ""
	if !includePrivate {
		privacy = " AND p.is_private = 0"
	}
	rows, err := db.Query(`SELECT t.name FROM tokens t JOIN user_profiles p ON p.username = t.name
		WHERE t.deleted_at = 0 AND t.name LIKE ? ESCAPE '!' AND (t.expires_at IS NULL OR t.expires_at > ?)
		AND (t.banned_at = 0 OR (t.banned_until IS NOT NULL AND t.banned_until <= ?))`+privacy+`
		ORDER BY t.name ASC LIMIT ?`, escapedPrefix, now, now, limit)
	if err != nil {
		return nil, fmt.Errorf("search token names: %w", err)
	}
	defer rows.Close()
	names := make([]string, 0, limit)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan token name: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate token names: %w", err)
	}
	return names, nil
}
