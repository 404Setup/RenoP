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
	"crypto/subtle"
	"database/sql"
	"errors"
	"time"

	"renop/internal/core"
	"renop/internal/mail"
)

// QueueEmailLogin atomically stores a verification code and enqueues the login email.
func (db *DB) QueueEmailLogin(job *mail.Job, codeHash, key, ip string, rate mail.Rate) (bool, error) {
	if job == nil || job.Scene != "email_login" || !validSelectorHash(codeHash) ||
		job.TicketHash == "" || ip == "" || job.ExpiresAt-job.CreatedAt > (10*time.Minute).Milliseconds() {
		return false, core.ErrEmailCodeInvalid
	}
	email, valid := core.NormalizeEmail(job.Message.To)
	if !valid || email == "" {
		return false, core.ErrEmailCodeInvalid
	}
	db.mailWriteMu.Lock()
	defer db.mailWriteMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if err = lockMailTx(tx); err != nil {
		return false, err
	}

	var userID, username string
	err = tx.QueryRow(`SELECT profile.user_id, profile.username
        FROM user_email_addresses address
        JOIN user_account_security security ON security.user_id = address.user_id
        JOIN user_profiles profile ON profile.user_id = security.user_id
        JOIN tokens token ON token.name = profile.username
        WHERE address.email = ? AND security.email = address.email AND token.deleted_at = 0`, email).Scan(&userID, &username)
	if errors.Is(err, sql.ErrNoRows) {
		return false, core.ErrEmailCodeInvalid
	}
	if err != nil {
		return false, err
	}

	job.UserID = userID
	created, err := queueMailJobTx(tx, job, key, ip, rate)
	if err != nil || !created {
		return created, err
	}

	var previous int64
	err = tx.QueryRow(`SELECT created_at FROM user_email_logins WHERE email = ?`, email).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err == nil && previous+time.Minute.Milliseconds() > job.CreatedAt {
		return false, mail.ErrRateLimited
	}

	if _, err = tx.Exec(`DELETE FROM user_email_logins WHERE email = ? OR expires_at <= ?`, email, job.CreatedAt); err != nil {
		return false, err
	}

	var count int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM user_email_logins`).Scan(&count); err != nil {
		return false, err
	}
	if count >= mail.MaxPendingJobs {
		return false, mail.ErrQueueFull
	}

	_, err = tx.Exec(`INSERT INTO user_email_logins
        (email, user_id, code_hash, attempts, created_at, expires_at)
        VALUES (?, ?, ?, 0, ?, ?)`, email, userID, codeHash, job.CreatedAt, job.ExpiresAt)
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// ConfirmEmailLogin validates the submitted code and returns the verified user ID.
func (db *DB) ConfirmEmailLogin(email, submittedHash string, now int64) (userID, username string, err error) {
	normalized, valid := core.NormalizeEmail(email)
	if !valid || normalized == "" || !validSelectorHash(submittedHash) {
		return "", "", core.ErrEmailCodeInvalid
	}
	db.mailWriteMu.Lock()
	defer db.mailWriteMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()

	var storedHash string
	var attempts int
	var expiresAt int64
	err = tx.QueryRow(`SELECT user_id, code_hash, attempts, expires_at
        FROM user_email_logins WHERE email = ?`, normalized).
		Scan(&userID, &storedHash, &attempts, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", core.ErrEmailCodeInvalid
	}
	if err != nil {
		return "", "", err
	}
	if expiresAt <= now || attempts >= 5 {
		_, _ = tx.Exec(`DELETE FROM user_email_logins WHERE email = ?`, normalized)
		_ = tx.Commit()
		return "", "", core.ErrEmailCodeInvalid
	}
	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(submittedHash)) != 1 {
		_, _ = tx.Exec(`UPDATE user_email_logins SET attempts = attempts + 1 WHERE email = ?`, normalized)
		_ = tx.Commit()
		return "", "", core.ErrEmailCodeInvalid
	}

	err = tx.QueryRow(`SELECT profile.username
        FROM user_profiles profile
        JOIN tokens token ON token.name = profile.username
        WHERE profile.user_id = ? AND token.deleted_at = 0`, userID).Scan(&username)
	if err != nil {
		return "", "", core.ErrEmailCodeInvalid
	}

	if _, err = tx.Exec(`DELETE FROM user_email_logins WHERE email = ?`, normalized); err != nil {
		return "", "", err
	}
	return userID, username, tx.Commit()
}
