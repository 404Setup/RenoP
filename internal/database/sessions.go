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

const (
	maxSessionTokenLen = 512
	maxUsernameLen     = 255
	maxPublicIDLen     = 255
)

func (db *DB) GetSession(sessionToken string) (*core.Session, error) {
	if db == nil || db.SQLDB == nil || sessionToken == "" {
		return nil, nil
	}
	sessionToken = SanitizeInputString(sessionToken, maxSessionTokenLen)
	if sessionToken == "" {
		return nil, nil
	}

	return db.sessionCache.GetOrLoad(sessionToken, func() (*core.Session, time.Duration, error) {
		query := `SELECT public_id, username, ip, user_agent, created_at, last_active, login_method, environment, os, os_version, browser, browser_version, device_model, architecture FROM sessions WHERE session_token = ?`
		row := db.QueryRow(query, sessionToken)
		var publicID, username, ip, userAgent, loginMethod, environment string
		var osName, osVersion, browser, browserVersion, deviceModel, architecture string
		var createdAt, lastActive int64
		scanErr := row.Scan(&publicID, &username, &ip, &userAgent, &createdAt, &lastActive,
			&loginMethod, &environment, &osName, &osVersion, &browser, &browserVersion, &deviceModel, &architecture)
		if scanErr != nil && !errors.Is(scanErr, sql.ErrNoRows) {
			fallbackRow := db.QueryRow(`SELECT public_id, username, ip, user_agent, created_at, last_active, login_method, environment FROM sessions WHERE session_token = ?`, sessionToken)
			scanErr = fallbackRow.Scan(&publicID, &username, &ip, &userAgent, &createdAt, &lastActive, &loginMethod, &environment)
		}
		if errors.Is(scanErr, sql.ErrNoRows) {
			return nil, 30 * time.Second, nil
		} else if scanErr != nil {
			return nil, 0, fmt.Errorf("failed to query session (%s...): %w", sessionTokenPrefix(sessionToken), scanErr)
		}
		if loginMethod == "" {
			loginMethod = "password"
		}
		session := &core.Session{
			PublicID: publicID, Username: strings.ToLower(username), IP: ip, UserAgent: userAgent,
			CreatedAt: createdAt, LoginMethod: loginMethod, Environment: environment,
			OS: osName, OSVersion: osVersion, Browser: browser, BrowserVersion: browserVersion,
			DeviceModel: deviceModel, Architecture: architecture,
		}
		session.LastActive.Store(lastActive)
		return session, 15 * time.Minute, nil
	})
}

func (db *DB) BindSessionEnvironment(sessionToken, environment string) (string, error) {
	if len(environment) != 64 || sessionToken == "" {
		return "", core.ErrMFAInvalid
	}
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE sessions SET environment = ? WHERE session_token = ? AND environment = ''`, environment, sessionToken); err != nil {
		return "", err
	}
	var bound string
	if err := tx.QueryRow(`SELECT environment FROM sessions WHERE session_token = ?`, sessionToken).Scan(&bound); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	db.sessionCache.Delete(sessionToken)
	return bound, nil
}

// UpdateSessionEnvironment updates the bound environment fingerprint of an active session.
func (db *DB) UpdateSessionEnvironment(sessionToken, environment string) error {
	if len(environment) != 64 || sessionToken == "" {
		return core.ErrMFAInvalid
	}
	sessionToken = SanitizeInputString(sessionToken, maxSessionTokenLen)
	if _, err := db.Exec(`UPDATE sessions SET environment = ? WHERE session_token = ?`, environment, sessionToken); err != nil {
		return err
	}
	db.sessionCache.Delete(sessionToken)
	return nil
}

func (db *DB) SaveSession(session *core.Session, sessionToken string) error {
	if db == nil || db.SQLDB == nil || session == nil || sessionToken == "" {
		return nil
	}
	sessionToken = SanitizeInputString(sessionToken, maxSessionTokenLen)
	session.Username = SanitizeInputString(session.Username, maxUsernameLen)
	session.PublicID = SanitizeInputString(session.PublicID, maxPublicIDLen)
	if sessionToken == "" || session.Username == "" || session.PublicID == "" {
		return nil
	}

	lastActive := session.LastActive.Load()
	loginMethod := session.LoginMethod
	if loginMethod == "" {
		loginMethod = "password"
	}

	query := db.Dialect.UpsertSessionQuery()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if session.OAuthGrant != nil {
		if err := lockOAuthRevocationsTx(tx); err != nil {
			return err
		}
	}
	if err := lockAccountByUsernameTx(tx, session.Username); err != nil {
		return err
	}
	account, err := tokenByNameTx(tx, strings.ToLower(session.Username))
	if err != nil {
		return err
	}
	if account != nil && account.Ban.IsActive(time.Now().UnixMilli()) {
		return core.ErrAccountBanned
	}
	if account != nil && account.ExpiresAt != nil && *account.ExpiresAt <= time.Now().UnixMilli() {
		return core.ErrMFAInvalid
	}
	if session.AuthenticationSnapshot != "" {
		current, err := mfaStateQuery(tx.QueryRow, session.Username)
		if err != nil {
			return err
		}
		if current.Snapshot != session.AuthenticationSnapshot {
			return core.ErrMFAInvalid
		}
	}
	if len(session.FidoCredentialID) > 0 {
		var count int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM fido_devices WHERE username = ? AND credential_id = ?`, session.Username, session.FidoCredentialID).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return core.ErrMFAInvalid
		}
	}
	_, err = tx.Exec(query, sessionToken, session.PublicID, strings.ToLower(session.Username), session.IP, session.UserAgent, session.CreatedAt, lastActive, loginMethod)
	if err != nil {
		return fmt.Errorf("failed to save session (%s): %w", sessionTokenPrefix(sessionToken), err)
	}
	if _, err := tx.Exec(`UPDATE sessions SET environment = ?, os = ?, os_version = ?, browser = ?, browser_version = ?, device_model = ?, architecture = ? WHERE session_token = ?`,
		session.Environment, session.OS, session.OSVersion, session.Browser, session.BrowserVersion, session.DeviceModel, session.Architecture, sessionToken); err != nil {
		if _, fallbackErr := tx.Exec(`UPDATE sessions SET environment = ? WHERE session_token = ?`, session.Environment, sessionToken); fallbackErr != nil {
			return fallbackErr
		}
	}
	if session.OAuthGrant != nil {
		if err := saveSessionOAuthGrantTx(tx, sessionToken, session.OAuthGrant, time.Now().UnixMilli()); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	db.sessionCache.Delete(sessionToken)
	return nil
}

func (db *DB) UpdateSessionLastActive(sessionToken string, lastActive int64) error {
	if db == nil || db.SQLDB == nil || sessionToken == "" {
		return nil
	}
	sessionToken = SanitizeInputString(sessionToken, maxSessionTokenLen)
	if sessionToken == "" {
		return nil
	}

	var cachedSession *core.Session
	generation := db.sessionCache.Generation()
	if sess, ok := db.sessionCache.Get(sessionToken); ok && sess != nil {
		prevActive := sess.LastActive.Load()
		if lastActive-prevActive < 30000 && prevActive > 0 {
			sess.AdvanceLastActive(lastActive)
			if db.sessionCache.IsRemote() {
				db.sessionCache.SetIfGeneration(sessionToken, sess, 15*time.Minute, generation)
			}
			return nil
		}
		cachedSession = sess
	}

	_, err := db.Exec(`UPDATE sessions SET last_active = ? WHERE session_token = ? AND last_active < ?`, lastActive, sessionToken, lastActive)
	if err != nil {
		return fmt.Errorf("failed to update session last_active (%s...): %w", sessionTokenPrefix(sessionToken), err)
	}
	if cachedSession != nil {
		cachedSession.AdvanceLastActive(lastActive)
		if db.sessionCache.IsRemote() {
			db.sessionCache.SetIfGeneration(sessionToken, cachedSession, 15*time.Minute, generation)
		}
	}
	return nil
}

func (db *DB) DeleteSession(sessionToken string) error {
	if db == nil || db.SQLDB == nil || sessionToken == "" {
		return nil
	}
	sessionToken = SanitizeInputString(sessionToken, maxSessionTokenLen)
	if sessionToken == "" {
		return nil
	}

	_, err := db.Exec(`DELETE FROM sessions WHERE session_token = ?`, sessionToken)
	if err != nil {
		return fmt.Errorf("failed to delete session (%s): %w", sessionTokenPrefix(sessionToken), err)
	}

	db.sessionCache.Delete(sessionToken)
	return nil
}

func (db *DB) DeleteSessionsByUsername(username string) error {
	if db == nil || db.SQLDB == nil || username == "" {
		return nil
	}
	username = SanitizeInputString(strings.TrimSpace(username), maxUsernameLen)
	if username == "" {
		return nil
	}

	lowerName := strings.ToLower(username)
	_, err := db.Exec(`DELETE FROM sessions WHERE username = ?`, lowerName)
	if err != nil {
		return fmt.Errorf("failed to delete sessions for user (%s): %w", lowerName, err)
	}

	db.sessionCache.DeleteFunc(func(_ string, sess *core.Session) bool {
		return sess == nil || strings.EqualFold(sess.Username, lowerName)
	})
	return nil
}

func (db *DB) ListUserSessions(username, currentSessionToken string) ([]core.SessionDto, error) {
	if db == nil || db.SQLDB == nil || username == "" {
		return []core.SessionDto{}, nil
	}
	username = SanitizeInputString(username, maxUsernameLen)
	currentSessionToken = SanitizeInputString(currentSessionToken, maxSessionTokenLen)
	if username == "" {
		return []core.SessionDto{}, nil
	}

	lowerName := strings.ToLower(username)
	query := `SELECT session_token, public_id, username, ip, user_agent, created_at, last_active, login_method, os, os_version, browser, browser_version, device_model, architecture FROM sessions WHERE username = ?`
	rows, err := db.Query(query, lowerName)
	hasClientCols := true
	if err != nil {
		hasClientCols = false
		query = `SELECT session_token, public_id, username, ip, user_agent, created_at, last_active, login_method FROM sessions WHERE username = ?`
		rows, err = db.Query(query, lowerName)
		if err != nil {
			return nil, fmt.Errorf("failed to list user sessions (%s): %w", lowerName, err)
		}
	}
	defer rows.Close()

	sessions := make([]core.SessionDto, 0, 8)
	for rows.Next() {
		var token, publicID, u, ip, userAgent, loginMethod string
		var osName, osVersion, browser, browserVersion, deviceModel, architecture string
		var createdAt, lastActive int64

		if hasClientCols {
			if err := rows.Scan(&token, &publicID, &u, &ip, &userAgent, &createdAt, &lastActive, &loginMethod, &osName, &osVersion, &browser, &browserVersion, &deviceModel, &architecture); err != nil {
				return nil, fmt.Errorf("failed to scan session row: %w", err)
			}
		} else {
			if err := rows.Scan(&token, &publicID, &u, &ip, &userAgent, &createdAt, &lastActive, &loginMethod); err != nil {
				return nil, fmt.Errorf("failed to scan session row: %w", err)
			}
		}

		if loginMethod == "" {
			loginMethod = "password"
		}

		sessions = append(sessions, core.SessionDto{
			PublicID:       publicID,
			Username:       strings.ToLower(u),
			IP:             ip,
			UserAgent:      userAgent,
			CreatedAt:      createdAt,
			LastActive:     lastActive,
			ExpiresAt:      lastActive + core.SessionIdleTimeoutMillis,
			Current:        token != "" && token == currentSessionToken,
			LoginMethod:    loginMethod,
			OS:             osName,
			OSVersion:      osVersion,
			Browser:        browser,
			BrowserVersion: browserVersion,
			DeviceModel:    deviceModel,
			Architecture:   architecture,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if sessions == nil {
		return []core.SessionDto{}, nil
	}

	return sessions, nil
}

// ListActiveUserSessions returns a bounded cursor page without reading session secrets.
func (db *DB) ListActiveUserSessions(username string, beforeCreatedAt int64, beforeID string, limit int, now int64) ([]core.SessionDto, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("invalid session limit")
	}
	query := `SELECT public_id, user_agent, created_at, last_active, login_method FROM sessions WHERE username = ? AND last_active > ?`
	args := []any{strings.ToLower(username), now - core.SessionIdleTimeoutMillis}
	if beforeCreatedAt > 0 && beforeID != "" {
		query += ` AND (created_at < ? OR (created_at = ? AND public_id < ?))`
		args = append(args, beforeCreatedAt, beforeCreatedAt, beforeID)
	}
	query += ` ORDER BY created_at DESC, public_id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sessions := make([]core.SessionDto, 0, limit)
	for rows.Next() {
		var session core.SessionDto
		if err := rows.Scan(&session.PublicID, &session.UserAgent, &session.CreatedAt, &session.LastActive, &session.LoginMethod); err != nil {
			return nil, err
		}
		session.Username = username
		session.ExpiresAt = session.LastActive + core.SessionIdleTimeoutMillis
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

func (db *DB) DeleteExpiredSessions(minActiveTimestamp int64) error {
	if db == nil || db.SQLDB == nil {
		return nil
	}

	_, err := db.Exec(`DELETE FROM sessions WHERE last_active < ?`, minActiveTimestamp)
	if err != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", err)
	}
	db.sessionCache.EvictExpired()
	err = db.pruneOAuthRevocations(time.Now().UnixMilli())
	if err != nil {
		return fmt.Errorf("delete expired provider events: %w", err)
	}
	return nil
}

func (db *DB) DeleteUserSessionByPublicID(username, publicID, currentSessionToken string) (string, bool, bool, error) {
	if db == nil || db.SQLDB == nil || username == "" || publicID == "" {
		return "", false, false, nil
	}
	if len(username) > maxUsernameLen || len(publicID) > maxPublicIDLen {
		return "", false, false, nil
	}

	lowerName := strings.ToLower(username)
	var sessionToken string
	err := db.QueryRow(`SELECT session_token FROM sessions WHERE username = ? AND public_id = ?`, lowerName, publicID).Scan(&sessionToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, false, nil
		}
		return "", false, false, fmt.Errorf("failed to query session by public id: %w", err)
	}

	wasCurrent := currentSessionToken != "" && sessionToken == currentSessionToken
	if err := db.DeleteSession(sessionToken); err != nil {
		return sessionToken, false, wasCurrent, err
	}
	return sessionToken, true, wasCurrent, nil
}

func (db *DB) DeleteOtherUserSessions(username, keepSessionToken string) ([]string, error) {
	if db == nil || db.SQLDB == nil || username == "" {
		return nil, nil
	}
	if len(username) > maxUsernameLen || (keepSessionToken != "" && len(keepSessionToken) > maxSessionTokenLen) {
		return nil, nil
	}

	lowerName := strings.ToLower(username)
	var query string
	var args []any
	if keepSessionToken == "" {
		query = `SELECT session_token FROM sessions WHERE username = ?`
		args = []any{lowerName}
	} else {
		query = `SELECT session_token FROM sessions WHERE username = ? AND session_token != ?`
		args = []any{lowerName, keepSessionToken}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query sessions for user (%s): %w", lowerName, err)
	}
	defer rows.Close()

	tokens := make([]string, 0, 8)
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("failed to scan session token for user (%s): %w", lowerName, err)
		}
		tokens = append(tokens, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate sessions for user (%s): %w", lowerName, err)
	}

	if len(tokens) == 0 {
		return nil, nil
	}

	if keepSessionToken == "" {
		_, err = db.Exec(`DELETE FROM sessions WHERE username = ?`, lowerName)
	} else {
		_, err = db.Exec(`DELETE FROM sessions WHERE username = ? AND session_token != ?`, lowerName, keepSessionToken)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to delete sessions for user (%s): %w", lowerName, err)
	}

	db.sessionCache.DeleteFunc(func(token string, session *core.Session) bool {
		return session == nil || (strings.EqualFold(session.Username, lowerName) && token != keepSessionToken)
	})
	return tokens, nil
}

func (db *DB) GetActiveSessions(minActiveTimestamp int64) ([]core.SessionDBDto, error) {
	if db == nil || db.SQLDB == nil {
		return []core.SessionDBDto{}, nil
	}

	query := `SELECT session_token, public_id, username, ip, user_agent, created_at, last_active, login_method, environment FROM sessions WHERE last_active >= ?`
	rows, err := db.Query(query, minActiveTimestamp)
	if err != nil {
		return nil, fmt.Errorf("failed to query active sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]core.SessionDBDto, 0, 16)
	for rows.Next() {
		var token, publicID, username, ip, userAgent, loginMethod, environment string
		var createdAt, lastActive int64

		if err := rows.Scan(&token, &publicID, &username, &ip, &userAgent, &createdAt, &lastActive, &loginMethod, &environment); err != nil {
			return nil, fmt.Errorf("failed to scan active session row: %w", err)
		}

		if loginMethod == "" {
			loginMethod = "password"
		}

		sessions = append(sessions, core.SessionDBDto{
			PublicID:     publicID,
			SessionToken: token,
			Username:     strings.ToLower(username),
			IP:           ip,
			UserAgent:    userAgent,
			CreatedAt:    createdAt,
			LastActive:   lastActive,
			LoginMethod:  loginMethod,
			Environment:  environment,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if sessions == nil {
		return []core.SessionDBDto{}, nil
	}

	return sessions, nil
}

func (db *DB) UpdateSessionsUsername(oldUsername, newUsername string) error {
	if db == nil || db.SQLDB == nil || oldUsername == "" || newUsername == "" {
		return nil
	}
	if len(oldUsername) > maxUsernameLen || len(newUsername) > maxUsernameLen {
		return nil
	}

	lowerOld := strings.ToLower(oldUsername)
	lowerNew := strings.ToLower(newUsername)

	_, err := db.Exec(`UPDATE sessions SET username = ? WHERE username = ?`, lowerNew, lowerOld)
	if err != nil {
		return fmt.Errorf("failed to update session username (%s -> %s): %w", lowerOld, lowerNew, err)
	}

	db.sessionCache.DeleteFunc(func(_ string, sess *core.Session) bool {
		if sess != nil && strings.EqualFold(sess.Username, lowerOld) {
			sess.Username = lowerNew
		}
		return false
	})
	return nil
}
