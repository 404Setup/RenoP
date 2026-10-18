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
	"fmt"
	"strings"
	"time"

	"github.com/goccy/go-json"

	"renop/internal/core"
)

const (
	maxTokenNameLen    = 255
	maxTokenSecretLen  = 1024
	tokenSelectColumns = `name, type, type_value, encrypted_secret, password_hash, tokens_json,
		created_at, description, expires_at, permissions_json, ban_reason, ban_reason_code, banned_at, banned_until,
		deleted_at, email_released_at, audit_purged_at`
)

// TokenStore provides data access operations for AccessTokens and account credentials.
type TokenStore struct {
	db *DB
}

// Token returns a TokenStore instance for accessing token and account credential operations.
func (db *DB) Token() *TokenStore {
	return &TokenStore{db: db}
}

func parseTokenRow(name, tokenType string, typeValue int32, encryptedSecret, passwordHash, tokensJSON,
	createdAt, description string, expiresAt sql.NullInt64, permissionsJSON, banReason, banReasonCode string,
	bannedAt int64, bannedUntil sql.NullInt64, deletedAt, emailReleasedAt, auditPurgedAt int64,
) (*core.AccessToken, error) {
	var tokList []string
	if tokensJSON != "" {
		if err := json.UnmarshalOf([]byte(tokensJSON), &tokList); err != nil {
			return nil, fmt.Errorf("decode token secrets for %q: %w", name, err)
		}
	}
	if tokList == nil {
		tokList = []string{}
	}

	var permList []string
	if permissionsJSON != "" {
		if err := json.UnmarshalOf([]byte(permissionsJSON), &permList); err != nil {
			return nil, fmt.Errorf("decode token permissions for %q: %w", name, err)
		}
	}
	if permList == nil {
		permList = []string{}
	}

	var exp *int64
	if expiresAt.Valid {
		v := expiresAt.Int64
		exp = &v
	}
	var ban *core.AccountBan
	if bannedAt > 0 {
		ban = &core.AccountBan{Reason: banReason, ReasonCode: banReasonCode, CreatedAt: bannedAt}
		if bannedUntil.Valid {
			value := bannedUntil.Int64
			ban.ExpiresAt = &value
		}
	}

	return &core.AccessToken{
		Identifier: core.AccessTokenIdentifier{
			Type:  core.AccessTokenType(tokenType),
			Value: typeValue,
		},
		Name:            strings.ToLower(name),
		EncryptedSecret: encryptedSecret,
		PasswordHash:    passwordHash,
		Tokens:          tokList,
		CreatedAt:       createdAt,
		Description:     description,
		ExpiresAt:       exp,
		Permissions:     permList,
		Ban:             ban,
		DeletedAt:       deletedAt,
		EmailReleasedAt: emailReleasedAt,
		AuditPurgedAt:   auditPurgedAt,
	}, nil
}

func storedAccountBan(token *core.AccessToken) (string, string, int64, sql.NullInt64, error) {
	if token == nil || token.Ban == nil {
		return "", "", 0, sql.NullInt64{}, nil
	}
	if token.Ban.IsActive(time.Now().UnixMilli()) && protectedAccountRole(token.Permissions) {
		return "", "", 0, sql.NullInt64{}, core.ErrAccountBanProtected
	}
	reason, valid := core.NormalizeConfiguredBanReason(token.Ban.Reason, token.Ban.ReasonCode)
	if !valid || token.Ban.CreatedAt <= 0 ||
		(token.Ban.ExpiresAt != nil && *token.Ban.ExpiresAt <= token.Ban.CreatedAt) {
		return "", "", 0, sql.NullInt64{}, core.ErrAccountBanInvalid
	}
	until := sql.NullInt64{}
	if token.Ban.ExpiresAt != nil {
		until = sql.NullInt64{Int64: *token.Ban.ExpiresAt, Valid: true}
	}
	return reason, token.Ban.ReasonCode, token.Ban.CreatedAt, until, nil
}

func escapeJSONLikeSecret(secret string) string {
	var b strings.Builder
	b.Grow(len(secret)*2 + 8)
	for i := 0; i < len(secret); i++ {
		c := secret[i]
		switch c {
		case '\\':
			b.WriteString(`\\\\`)
		case '"':
			b.WriteString(`\\\"`)
		case '%':
			b.WriteString(`\%`)
		case '_':
			b.WriteString(`\_`)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func (db *DB) finishTokenUpdate(name string, token *core.AccessToken) {
	db.ipBanCache.Clear()
	token.Name = name
	db.tokenCache.Delete(name)
	db.tokenSecretCache.DeleteFunc(func(_ string, value *core.AccessToken) bool {
		return value == nil || strings.EqualFold(value.Name, name)
	})
	if db.profileCache != nil {
		db.profileCache.Delete(name)
	}
	if db.apiTokenCache != nil {
		db.apiTokenCache.Clear()
	}
}

func (db *DB) finishTokenRename(oldName, newName string, token *core.AccessToken) {
	db.ipBanCache.Clear()
	token.Name = newName
	db.tokenCache.Delete(oldName)
	db.tokenSecretCache.DeleteFunc(func(_ string, val *core.AccessToken) bool {
		return val == nil || strings.EqualFold(val.Name, oldName)
	})
	db.sessionCache.DeleteFunc(func(_ string, session *core.Session) bool {
		return session == nil || strings.EqualFold(session.Username, oldName)
	})
	db.tokenCache.Set(newName, token, 10*time.Minute)
	for _, secret := range token.Tokens {
		db.tokenSecretCache.Set(secret, token, 10*time.Minute)
	}
}
