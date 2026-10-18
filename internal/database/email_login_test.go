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
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/mail"
	"renop/pkg/testutil"
)

func TestEmailLoginLifecycle(t *testing.T) {
	db, err := InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "email-login.db"), MaxOpenConns: 4, MaxIdleConns: 2})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	cfg := mail.DefaultConfig()
	require.NoError(t, cfg.EnsureKey())
	cfg.ManualRate.Limit = 100
	now := time.Now().UnixMilli()
	hash := strings.Repeat("a", 64)
	wrong := strings.Repeat("b", 64)

	jobID := 0
	job := func(email string, at int64) *mail.Job {
		jobID++
		id := fmt.Sprintf("email-login-%d", jobID)
		return &mail.Job{ID: id, AccountID: "test", Scene: "email_login", TicketHash: hash,
			CreatedAt: at, ExpiresAt: at + 600000,
			Message: mail.Message{ID: id, To: email, Subject: "Login", Text: "Verification code", CreatedAt: at}}
	}

	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", EncryptedSecret: "secret", Permissions: []string{"base"}}))
	email := "alice@example.com"
	_, err = db.UpdateAccountEmail("alice", email, now)
	require.NoError(t, err)

	// Queue email login
	created, err := db.QueueEmailLogin(job(email, now), hash, cfg.EncryptionKey, "192.0.2.1", cfg.ManualRate)
	require.NoError(t, err)
	require.True(t, created)

	// Confirm with wrong hash
	_, _, err = db.ConfirmEmailLogin(email, wrong, now+1000)
	require.ErrorIs(t, err, core.ErrEmailCodeInvalid)

	// Confirm with correct hash
	userID, username, err := db.ConfirmEmailLogin(email, hash, now+2000)
	require.NoError(t, err)
	require.Equal(t, "alice", username)
	require.NotEmpty(t, userID)

	// Re-confirming should fail (code single-use)
	_, _, err = db.ConfirmEmailLogin(email, hash, now+3000)
	require.ErrorIs(t, err, core.ErrEmailCodeInvalid)
}
