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
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"slices"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/pkg/hex"
	"renop/pkg/id"

	"github.com/goccy/go-json"
)

const oauthRecordTable = `CREATE TABLE IF NOT EXISTS oauth_server_records (
	record_id VARCHAR(96) PRIMARY KEY, kind VARCHAR(16) NOT NULL,
	owner_id VARCHAR(36) NOT NULL, expires_at BIGINT NOT NULL, payload TEXT NOT NULL)`

func (db *DB) initializeOAuthServer() error {
	if db.ClickHouse == nil {
		if _, err := db.Exec(oauthRecordTable); err != nil {
			return err
		}
	}
	var present int
	err := db.QueryRow(`SELECT 1 FROM oauth_server_records WHERE record_id = ?`, "control").Scan(&present)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = db.Exec(`INSERT INTO oauth_server_records (record_id, kind, owner_id, expires_at, payload) VALUES (?, ?, ?, ?, ?)`, "control", "control", "", 0, "{}")
	if uniqueConstraintError(err) {
		return nil
	}
	return err
}

func (db *DB) oauthTransaction() (*Tx, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(`UPDATE oauth_server_records SET expires_at = expires_at WHERE record_id = ?`, "control"); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func oauthRead[T any](tx *Tx, key string, value *T) error {
	var payload string
	if err := tx.QueryRow(`SELECT payload FROM oauth_server_records WHERE record_id = ?`, key).Scan(&payload); errors.Is(err, sql.ErrNoRows) {
		return core.ErrOAuthNotFound
	} else if err != nil {
		return err
	}
	return json.UnmarshalOf([]byte(payload), value)
}

func oauthWrite[T any](tx *Tx, key, kind, owner string, expires int64, value T) error {
	payload, err := json.MarshalOf(value)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, key); err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO oauth_server_records (record_id, kind, owner_id, expires_at, payload) VALUES (?, ?, ?, ?, ?)`, key, kind, owner, expires, string(payload))
	return err
}

func oauthGrantError(err error) error {
	if errors.Is(err, core.ErrOAuthNotFound) {
		return core.ErrOAuthGrant
	}
	return err
}

func oauthIdentityTx(tx *Tx, userID string, now int64) (*core.OAuthServerIdentity, error) {
	if err := lockAccountLoginMethodsTx(tx, userID); err != nil {
		if errors.Is(err, core.ErrAccountDeleted) {
			return nil, core.ErrOAuthGrant
		}
		return nil, err
	}
	if err := ensureAccountSecurityTx(tx, userID, 0); err != nil {
		return nil, err
	}
	identity := &core.OAuthServerIdentity{UserID: userID}
	var deletedAt, bannedAt int64
	var bannedUntil, expiresAt sql.NullInt64
	var email sql.NullString
	err := tx.QueryRow(`SELECT profile.username, profile.nickname, security.email, security.updated_at,
		token.deleted_at, token.banned_at, token.banned_until, token.expires_at
		FROM user_profiles profile JOIN tokens token ON token.name = profile.username
		JOIN user_account_security security ON security.user_id = profile.user_id WHERE profile.user_id = ?`, userID).
		Scan(&identity.Username, &identity.Nickname, &email, &identity.SecurityVersion, &deletedAt, &bannedAt, &bannedUntil, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrOAuthGrant
	}
	if err != nil {
		return nil, err
	}
	if deletedAt > 0 || bannedAt > 0 && (!bannedUntil.Valid || bannedUntil.Int64 > now) || expiresAt.Valid && expiresAt.Int64 <= now {
		return nil, core.ErrOAuthGrant
	}
	identity.Email = email.String
	return identity, nil
}

func oauthBrowserTx(tx *Tx, username, sessionID string, now int64) (*core.OAuthServerIdentity, error) {
	var userID string
	if err := tx.QueryRow(`SELECT user_id FROM user_profiles WHERE username = ?`, username).Scan(&userID); errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrOAuthGrant
	} else if err != nil {
		return nil, err
	}
	identity, err := oauthIdentityTx(tx, userID, now)
	if err != nil {
		return nil, err
	}
	var active int64
	if err = tx.QueryRow(`SELECT last_active FROM sessions WHERE session_token = ? AND username = ?`, sessionID, identity.Username).Scan(&active); errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrOAuthGrant
	} else if err != nil {
		return nil, err
	}
	if now-active > core.SessionIdleTimeoutMillis {
		return nil, core.ErrOAuthGrant
	}
	return identity, nil
}

func oauthManagerTx(tx *Tx, username string) error {
	var payload string
	if err := tx.QueryRow(`SELECT permissions_json FROM tokens WHERE name = ?`, username).Scan(&payload); err != nil {
		return err
	}
	var permissions []string
	if err := json.UnmarshalOf([]byte(payload), &permissions); err != nil {
		return err
	}
	for _, permission := range permissions {
		if slices.Contains([]string{"manager", "m", "access-token:manager", "admin"}, permission) {
			return nil
		}
	}
	return core.ErrOAuthGrant
}

func oauthCapacityTx(tx *Tx, kind, owner string, now int64, perOwner, total int) error {
	if _, err := tx.Exec(`DELETE FROM oauth_server_records WHERE expires_at > 0 AND expires_at <= ?`, now); err != nil {
		return err
	}
	var ownerCount, totalCount int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM oauth_server_records WHERE kind = ? AND owner_id = ?`, kind, owner).Scan(&ownerCount); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM oauth_server_records WHERE kind = ?`, kind).Scan(&totalCount); err != nil {
		return err
	}
	if ownerCount >= perOwner || totalCount >= total {
		return core.ErrOAuthLimit
	}
	return nil
}

func (db *DB) CreateOAuthApplication(username, sessionID, secretHash string, metadata config.OAuthClientMetadata, now int64) (*core.OAuthApplication, error) {
	if err := metadata.Validate(); err != nil {
		return nil, err
	}
	if metadata.PublicClient && secretHash != "" || !metadata.PublicClient && len(secretHash) != 64 {
		return nil, core.ErrOAuthGrant
	}
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	identity, err := oauthBrowserTx(tx, username, sessionID, now)
	if err != nil {
		return nil, err
	}
	if err = oauthCapacityTx(tx, "app", identity.UserID, now, 32, 2048); err != nil {
		return nil, err
	}
	application := &core.OAuthApplication{
		ID:            id.New(),
		OwnerID:       identity.UserID,
		OwnerUsername: identity.Username,
		OwnerNickname: identity.Nickname,
		Revision:      1,
		Pending:       &metadata,
		SecretHash:    secretHash,
		CreatedAt:     now,
	}
	if err = oauthWrite(tx, "app:"+application.ID, "app", identity.UserID, 0, application); err != nil {
		return nil, err
	}
	return application, tx.Commit()
}

type oauthOwnerIdentity struct {
	username string
	nickname string
}

func oauthResolveOwnersTx(tx *Tx, applications []*core.OAuthApplication) error {
	owners := make(map[string]oauthOwnerIdentity)
	for _, application := range applications {
		if application == nil || application.OwnerID == "" {
			continue
		}
		cached, ok := owners[application.OwnerID]
		if !ok {
			var username, nickname sql.NullString
			err := tx.QueryRow(`SELECT username, nickname FROM user_profiles WHERE user_id = ?`, application.OwnerID).Scan(&username, &nickname)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			cached = oauthOwnerIdentity{username: username.String, nickname: nickname.String}
			owners[application.OwnerID] = cached
		}
		application.OwnerUsername = cached.username
		application.OwnerNickname = cached.nickname
	}
	return nil
}

func (db *DB) ListOAuthApplications(username, sessionID string, manager bool, now int64) ([]*core.OAuthApplication, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	identity, err := oauthBrowserTx(tx, username, sessionID, now)
	if err != nil {
		return nil, err
	}
	if manager {
		if err = oauthManagerTx(tx, username); err != nil {
			return nil, err
		}
	}
	query := `SELECT payload FROM oauth_server_records WHERE kind = ?`
	arguments := []any{"app"}
	if !manager {
		query += ` AND owner_id = ?`
		arguments = append(arguments, identity.UserID)
	}
	query += ` ORDER BY record_id LIMIT 2048`
	result, err := tx.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	applications := make([]*core.OAuthApplication, 0)
	for result.Next() {
		var payload string
		var application core.OAuthApplication
		if err = result.Scan(&payload); err == nil {
			err = json.UnmarshalOf([]byte(payload), &application)
		}
		if err != nil {
			result.Close()
			return nil, err
		}
		applications = append(applications, &application)
	}
	err = result.Err()
	result.Close()
	if err != nil {
		return nil, err
	}
	if err = oauthResolveOwnersTx(tx, applications); err != nil {
		return nil, err
	}
	return applications, tx.Commit()
}

func oauthInvalidateClientTx(tx *Tx, clientID string) error {
	result, err := tx.Query(`SELECT record_id, payload FROM oauth_server_records WHERE kind = ? OR kind = ?`, "code", "token")
	if err != nil {
		return err
	}
	keys := make([]string, 0)
	for result.Next() {
		var key, payload string
		var authorization core.OAuthAuthorization
		if err = result.Scan(&key, &payload); err == nil {
			err = json.UnmarshalOf([]byte(payload), &authorization)
		}
		if err != nil {
			result.Close()
			return err
		}
		if authorization.ClientID == clientID {
			keys = append(keys, key)
		}
	}
	err = result.Err()
	result.Close()
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, key); err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) ChangeOAuthApplication(username, sessionID, clientID string, revision int64, action, secretHash string, metadata *config.OAuthClientMetadata, manager bool, now int64) (*core.OAuthApplication, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	identity, err := oauthBrowserTx(tx, username, sessionID, now)
	if err != nil {
		return nil, err
	}
	if manager {
		if err = oauthManagerTx(tx, username); err != nil {
			return nil, err
		}
	}
	var application core.OAuthApplication
	if err = oauthRead(tx, "app:"+clientID, &application); err != nil {
		return nil, err
	}
	if application.OwnerID != identity.UserID && !manager {
		return nil, core.ErrOAuthNotFound
	}
	if application.Revision != revision {
		return nil, core.ErrOAuthConflict
	}
	switch action {
	case "submit":
		if application.OwnerID != identity.UserID || metadata == nil {
			return nil, core.ErrOAuthNotFound
		}
		if err = metadata.Validate(); err != nil {
			return nil, err
		}
		original := application.Approved
		if original == nil {
			original = application.Pending
		}
		if original.PublicClient != metadata.PublicClient {
			return nil, core.ErrOAuthConflict
		}
		application.Pending = metadata
	case "approve":
		if !manager || application.Pending == nil {
			return nil, core.ErrOAuthConflict
		}
		application.Approved, application.Pending = application.Pending, nil
		application.Disabled = false
	case "reject":
		if !manager || application.Pending == nil {
			return nil, core.ErrOAuthConflict
		}
		if application.Approved == nil {
			application.Disabled = true
		} else {
			application.Pending = nil
		}
	case "enable":
		if application.Approved == nil {
			return nil, core.ErrOAuthConflict
		}
		application.Disabled = false
	case "disable":
		application.Disabled = true
	case "rotate":
		if application.OwnerID != identity.UserID || application.SecretHash == "" || secretHash == "" {
			return nil, core.ErrOAuthConflict
		}
		application.SecretHash = secretHash
	case "delete":
		if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, "app:"+clientID); err != nil {
			return nil, err
		}
	default:
		return nil, core.ErrOAuthConflict
	}
	application.Revision++
	if err = oauthInvalidateClientTx(tx, clientID); err != nil {
		return nil, err
	}
	if action != "delete" {
		if err = oauthWrite(tx, "app:"+clientID, "app", application.OwnerID, 0, &application); err != nil {
			return nil, err
		}
		if err = oauthResolveOwnersTx(tx, []*core.OAuthApplication{&application}); err != nil {
			return nil, err
		}
	}
	return &application, tx.Commit()
}

func (db *DB) GetOAuthApplication(clientID string) (*core.OAuthApplication, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var application core.OAuthApplication
	if err = oauthRead(tx, "app:"+clientID, &application); err != nil {
		return nil, err
	}
	if application.Disabled || application.Approved == nil {
		return nil, core.ErrOAuthNotFound
	}
	return &application, tx.Commit()
}

func oauthClientSecret(application *core.OAuthApplication, secretHash string) bool {
	if application.SecretHash == "" {
		empty := sha256.Sum256(nil)
		return secretHash == hex.EncodeToString(empty[:])
	}
	return subtle.ConstantTimeCompare([]byte(application.SecretHash), []byte(secretHash)) == 1
}

func (db *DB) AuthenticateOAuthClient(clientID, secretHash string) error {
	tx, err := db.oauthTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var application core.OAuthApplication
	if err = oauthRead(tx, "app:"+clientID, &application); err != nil {
		return oauthGrantError(err)
	}
	if application.Disabled || application.Approved == nil || !oauthClientSecret(&application, secretHash) {
		return core.ErrOAuthGrant
	}
	return tx.Commit()
}

func (db *DB) CreateOAuthConsent(username, sessionID, intentHash string, authorization core.OAuthAuthorization, now int64) error {
	tx, err := db.oauthTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	identity, err := oauthBrowserTx(tx, username, sessionID, now)
	if err != nil {
		return err
	}
	var application core.OAuthApplication
	if err = oauthRead(tx, "app:"+authorization.ClientID, &application); err != nil {
		return err
	}
	if application.Disabled || application.Approved == nil || application.Revision != authorization.Revision || !slices.Contains(application.Approved.RedirectURIs, authorization.RedirectURI) {
		return core.ErrOAuthGrant
	}
	for _, scope := range authorization.Scopes {
		if !slices.Contains(application.Approved.Scopes, scope) {
			return core.ErrOAuthGrant
		}
	}
	if len(authorization.Scopes) == 0 {
		return core.ErrOAuthGrant
	}
	if err = oauthCapacityTx(tx, "consent", identity.UserID, now, 16, 2048); err != nil {
		return err
	}
	authorization.UserID, authorization.SecurityVersion = identity.UserID, identity.SecurityVersion
	authorization.CreatedAt, authorization.ExpiresAt = now, now+int64((5*time.Minute)/time.Millisecond)
	authorization.GrantID = id.New()
	sessionDigest := sha256.Sum256([]byte(sessionID))
	authorization.SessionHash = hex.EncodeToString(sessionDigest[:])
	if err = oauthWrite(tx, "consent:"+intentHash, "consent", identity.UserID, authorization.ExpiresAt, authorization); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) AuthorizeOAuthConsent(username, sessionID, intentHash, codeHash, generation string, approved bool, now int64) (*core.OAuthAuthorization, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	identity, err := oauthBrowserTx(tx, username, sessionID, now)
	if err != nil {
		return nil, err
	}
	var authorization core.OAuthAuthorization
	if err = oauthRead(tx, "consent:"+intentHash, &authorization); err != nil {
		return nil, err
	}
	sessionDigest := sha256.Sum256([]byte(sessionID))
	if authorization.UserID != identity.UserID || authorization.SessionHash != hex.EncodeToString(sessionDigest[:]) {
		return nil, core.ErrOAuthGrant
	}
	if _, err = oauthValidGrantTx(tx, &authorization, generation, now); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, "consent:"+intentHash); err != nil {
		return nil, err
	}
	if approved {
		if err = oauthCapacityTx(tx, "code", identity.UserID, now, 32, 4096); err != nil {
			return nil, err
		}
		authorization.ExpiresAt = now + int64((2*time.Minute)/time.Millisecond)
		authorization.SessionHash = ""
		if err = oauthWrite(tx, "code:"+codeHash, "code", identity.UserID, authorization.ExpiresAt, authorization); err != nil {
			return nil, err
		}
	}
	return &authorization, tx.Commit()
}

func oauthValidGrantTx(tx *Tx, authorization *core.OAuthAuthorization, generation string, now int64) (*core.OAuthServerIdentity, error) {
	if authorization.Generation != generation || authorization.ExpiresAt <= now {
		return nil, core.ErrOAuthGrant
	}
	var application core.OAuthApplication
	if err := oauthRead(tx, "app:"+authorization.ClientID, &application); err != nil {
		return nil, err
	}
	if application.Disabled || application.Approved == nil || application.Revision != authorization.Revision {
		return nil, core.ErrOAuthGrant
	}
	if _, err := oauthIdentityTx(tx, application.OwnerID, now); err != nil {
		return nil, err
	}
	identity, err := oauthIdentityTx(tx, authorization.UserID, now)
	if err != nil {
		return nil, err
	}
	if identity.SecurityVersion != authorization.SecurityVersion {
		return nil, core.ErrOAuthGrant
	}
	return identity, nil
}

func (db *DB) ExchangeOAuthCode(codeHash, clientID, secretHash, redirectURI, challenge, tokenHash, generation string, now int64) (*core.OAuthAuthorization, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var authorization core.OAuthAuthorization
	if err = oauthRead(tx, "code:"+codeHash, &authorization); err != nil {
		return nil, oauthGrantError(err)
	}
	if authorization.ClientID != clientID || authorization.RedirectURI != redirectURI || authorization.Challenge != challenge {
		return nil, core.ErrOAuthGrant
	}
	var application core.OAuthApplication
	if err = oauthRead(tx, "app:"+clientID, &application); err != nil {
		return nil, oauthGrantError(err)
	}
	if !oauthClientSecret(&application, secretHash) {
		return nil, core.ErrOAuthGrant
	}
	if authorization.TokenHash != "" {
		if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, "token:"+authorization.TokenHash); err != nil {
			return nil, err
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return nil, core.ErrOAuthGrant
	}
	if _, err = oauthValidGrantTx(tx, &authorization, generation, now); err != nil {
		return nil, err
	}
	if err = oauthCapacityTx(tx, "token", authorization.UserID, now, 64, 8192); err != nil {
		return nil, err
	}
	authorization.TokenHash = tokenHash
	if err = oauthWrite(tx, "code:"+codeHash, "code", authorization.UserID, authorization.ExpiresAt, authorization); err != nil {
		return nil, err
	}
	authorization.ExpiresAt = now + int64((15*time.Minute)/time.Millisecond)
	if err = oauthWrite(tx, "token:"+tokenHash, "token", authorization.UserID, authorization.ExpiresAt, authorization); err != nil {
		return nil, err
	}
	return &authorization, tx.Commit()
}

func (db *DB) ResolveOAuthServerIdentity(tokenHash, generation string, now int64) (*core.OAuthAuthorization, *core.OAuthServerIdentity, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	var authorization core.OAuthAuthorization
	if err = oauthRead(tx, "token:"+tokenHash, &authorization); err != nil {
		return nil, nil, oauthGrantError(err)
	}
	identity, err := oauthValidGrantTx(tx, &authorization, generation, now)
	if err != nil {
		return nil, nil, err
	}
	return &authorization, identity, tx.Commit()
}

func (db *DB) RevokeOAuthToken(tokenHash, clientID, secretHash string) error {
	tx, err := db.oauthTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var application core.OAuthApplication
	if err = oauthRead(tx, "app:"+clientID, &application); err != nil {
		return oauthGrantError(err)
	}
	if !oauthClientSecret(&application, secretHash) {
		return core.ErrOAuthGrant
	}
	var authorization core.OAuthAuthorization
	err = oauthRead(tx, "token:"+tokenHash, &authorization)
	if err != nil && !errors.Is(err, core.ErrOAuthNotFound) {
		return err
	}
	if err == nil && authorization.ClientID == clientID {
		if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, "token:"+tokenHash); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (db *DB) OAuthGrants(username, sessionID, grantID string, now int64) ([]*core.OAuthAuthorization, error) {
	tx, err := db.oauthTransaction()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	identity, err := oauthBrowserTx(tx, username, sessionID, now)
	if err != nil {
		return nil, err
	}
	result, err := tx.Query(`SELECT record_id, payload FROM oauth_server_records WHERE kind = ? AND owner_id = ? AND expires_at > ?`, "token", identity.UserID, now)
	if err != nil {
		return nil, err
	}
	grants := make([]*core.OAuthAuthorization, 0)
	keys := make([]string, 0)
	for result.Next() {
		var key, payload string
		var authorization core.OAuthAuthorization
		if err = result.Scan(&key, &payload); err == nil {
			err = json.UnmarshalOf([]byte(payload), &authorization)
		}
		if err != nil {
			result.Close()
			return nil, err
		}
		if grantID == "" {
			grants = append(grants, &authorization)
		} else if authorization.GrantID == grantID {
			keys = append(keys, key)
		}
	}
	err = result.Err()
	result.Close()
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		if _, err = tx.Exec(`DELETE FROM oauth_server_records WHERE record_id = ?`, key); err != nil {
			return nil, err
		}
	}
	if grantID != "" && len(keys) == 0 {
		return nil, core.ErrOAuthNotFound
	}
	return grants, tx.Commit()
}
