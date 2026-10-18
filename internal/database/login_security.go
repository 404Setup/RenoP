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
	"renop/internal/security"
)

func (db *DB) initializeLoginSecurity() error {
	if db.ClickHouse != nil {
		return nil
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS user_login_security (user_id VARCHAR(36) PRIMARY KEY, payload TEXT NOT NULL)`)
	return err
}

func (db *DB) GetLoginSecurity(username string) (*security.LoginProfile, error) {
	var payload string
	err := db.QueryRow(`SELECT security.payload FROM user_login_security security JOIN user_profiles profile ON profile.user_id = security.user_id WHERE profile.username = ?`, username).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return &security.LoginProfile{}, nil
	}
	if err != nil {
		return nil, err
	}
	var profile security.LoginProfile
	if err := json.UnmarshalOf([]byte(payload), &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (db *DB) PruneLoginSecurity(cursor string, now int64) (string, error) {
	rows, err := db.Query(`SELECT security.user_id, security.payload FROM user_login_security security
		WHERE security.user_id > ?
		ORDER BY security.user_id LIMIT 128`, cursor)
	if err != nil {
		return cursor, err
	}
	type pendingPrune struct {
		userID  string
		payload string
	}
	var items []pendingPrune
	for rows.Next() {
		var it pendingPrune
		if err := rows.Scan(&it.userID, &it.payload); err != nil {
			_ = rows.Close()
			return cursor, err
		}
		items = append(items, it)
	}
	err = rows.Err()
	closeErr := rows.Close()
	if err != nil {
		return cursor, err
	}
	if closeErr != nil {
		return cursor, closeErr
	}
	for _, it := range items {
		cursor = it.userID
		if it.payload == "" {
			continue
		}
		var profile security.LoginProfile
		if err := json.UnmarshalOf([]byte(it.payload), &profile); err != nil {
			continue
		}
		profile.Prune(now)
		data, err := json.MarshalOf(profile)
		if err != nil {
			continue
		}
		if string(data) == it.payload {
			continue
		}
		var updateErr error
		for attempt := range 5 {
			_, updateErr = db.Exec(`UPDATE user_login_security SET payload = ? WHERE user_id = ?`, string(data), it.userID)
			if updateErr == nil {
				break
			}
			msg := updateErr.Error()
			if strings.Contains(msg, "database is locked") || strings.Contains(msg, "busy") || strings.Contains(msg, "SQLITE_BUSY") {
				time.Sleep(time.Duration(15*(1<<attempt)) * time.Millisecond)
				continue
			}
			break
		}
		if updateErr != nil {
			return cursor, updateErr
		}
	}
	if len(items) < 128 {
		cursor = ""
	}
	return cursor, nil
}

func (db *DB) updateLoginSecurityOnce(username string, update func(*security.LoginProfile) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockAccountByUsernameTx(tx, username); err != nil {
		return err
	}
	account, err := tokenByNameTx(tx, username)
	if err != nil {
		return err
	}
	if account == nil || account.DeletedAt > 0 {
		return core.ErrAccountDeleted
	}
	var userID string
	if err := tx.QueryRow(`SELECT user_id FROM user_profiles WHERE username = ?`, username).Scan(&userID); err != nil {
		return err
	}
	var payload string
	err = tx.QueryRow(`SELECT payload FROM user_login_security WHERE user_id = ?`, userID).Scan(&payload)
	var profile security.LoginProfile
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if payload != "" {
		if err := json.UnmarshalOf([]byte(payload), &profile); err != nil {
			return err
		}
	}
	if err := update(&profile); err != nil {
		return err
	}
	if len(profile.Addresses) > 32 || len(profile.Approvals) > 32 || len(profile.Challenges) > 8 {
		return fmt.Errorf("login security record limit exceeded")
	}
	data, err := json.MarshalOf(profile)
	if err != nil {
		return err
	}
	if len(data) > 65536 {
		return fmt.Errorf("login security record is too large")
	}
	if string(data) == payload {
		return tx.Commit()
	}
	if _, err := tx.Exec(`DELETE FROM user_login_security WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO user_login_security (user_id, payload) VALUES (?, ?)`, userID, string(data)); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) UpdateLoginSecurity(username string, update func(*security.LoginProfile) error) error {
	var lastErr error
	for attempt := range 5 {
		lastErr = db.updateLoginSecurityOnce(username, update)
		if lastErr == nil || errors.Is(lastErr, core.ErrAccountDeleted) {
			return lastErr
		}
		msg := lastErr.Error()
		if strings.Contains(msg, "database is locked") || strings.Contains(msg, "busy") || strings.Contains(msg, "SQLITE_BUSY") {
			time.Sleep(time.Duration(15*(1<<attempt)) * time.Millisecond)
			continue
		}
		return lastErr
	}
	return lastErr
}

func (db *DB) SetAPITokenIPPolicy(username, tokenID, sessionID string, policy *security.IPPolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := accountEmailSessionTx(tx, username, sessionID); err != nil {
		return err
	}
	var payload string
	err = tx.QueryRow(`SELECT api.scopes_json FROM user_api_tokens api JOIN user_profiles profile ON profile.user_id = api.user_id WHERE profile.username = ? AND api.id = ?`, username, tokenID).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return core.ErrAPITokenNotFound
	}
	if err != nil {
		return err
	}
	token := &core.APIToken{}
	if err := decodeStoredAPITokenAuthorization(payload, token); err != nil {
		return err
	}
	token.IPPolicy = policy
	data, err := encodeStoredAPITokenAuthorization(token)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE user_api_tokens SET scopes_json = ? WHERE id = ?`, string(data), tokenID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	db.apiTokenCache.Clear()
	return nil
}
