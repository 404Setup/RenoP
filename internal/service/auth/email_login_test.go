/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package auth

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"
)

func TestEmailLoginRoutes(t *testing.T) {
	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "auth-email-login.db"), MaxOpenConns: 4, MaxIdleConns: 2})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	state := core.NewAppState()
	state.Inner.DB = db

	cfg := config.DefaultConfig()
	cfg.Mail.Enabled = true
	cfg.Mail.PublicURL = "https://renop.example"
	cfg.Mail.ManualRate.Limit = 100
	require.NoError(t, cfg.Mail.EnsureKey())
	account := mail.Presets()[0].Account
	account.ID, account.From = "primary", "sender@example.com"
	cfg.Mail.Accounts = []mail.Account{account}
	state.Inner.Config.Store(cfg)

	now := time.Now().UnixMilli()
	token := &core.AccessToken{Name: "alice", EncryptedSecret: "secret", Permissions: []string{"base"}}
	require.NoError(t, db.SaveToken(token))

	email := "alice@example.com"
	_, err = db.UpdateAccountEmail("alice", email, now)
	require.NoError(t, err)

	app := fiber.New()
	SetupAuthRoutes(app.Group("/api"), state, nil)

	// 1. Status endpoint
	statusReq := httptest.NewRequest(http.MethodGet, "/api/auth/email-login/status", nil)
	statusResp, err := app.Test(statusReq)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, statusResp.StatusCode)
	statusBody, err := io.ReadAll(statusResp.Body)
	require.NoError(t, err)
	_ = statusResp.Body.Close()
	var statusMsg pb.EmailLoginStatusResponse
	require.NoError(t, proto.Unmarshal(statusBody, &statusMsg))
	require.True(t, statusMsg.Enabled)

	// 2. Request code
	reqMsg := &pb.EmailLoginRequest{Email: email}
	data, err := proto.Marshal(reqMsg)
	require.NoError(t, err)
	requestReq := httptest.NewRequest(http.MethodPost, "/api/auth/email-login/request", bytes.NewReader(data))
	requestReq.Header.Set("Content-Type", protohttp.ContentType)
	requestResp, err := app.Test(requestReq)
	require.NoError(t, err)
	reqBody, _ := io.ReadAll(requestResp.Body)
	_ = requestResp.Body.Close()
	require.Equal(t, fiber.StatusOK, requestResp.StatusCode, string(reqBody))

	// Find the queued mail job and extract the 8-digit code
	jobs, total, err := db.ListMailJobs("", "", cfg.Mail.EncryptionKey, 10, 0)
	require.NoError(t, err)
	require.GreaterOrEqual(t, total, 1)
	require.NotEmpty(t, jobs)
	job := jobs[0]
	require.Equal(t, email, job.Message.To)
	re := regexp.MustCompile(`\b\d{8}\b`)
	code := re.FindString(job.Message.Text)
	require.Len(t, code, 8)

	// 3. Confirm code
	confirmMsg := &pb.EmailLoginConfirmRequest{Email: email, Code: code}
	confirmData, err := proto.Marshal(confirmMsg)
	require.NoError(t, err)
	confirmReq := httptest.NewRequest(http.MethodPost, "/api/auth/email-login/confirm", bytes.NewReader(confirmData))
	confirmReq.Header.Set("Content-Type", protohttp.ContentType)
	confirmReq.Header.Set("X-Renop-Legal-Revision", cfg.Legal.Revision())
	confirmResp, err := app.Test(confirmReq)
	require.NoError(t, err)
	confirmBody, err := io.ReadAll(confirmResp.Body)
	require.NoError(t, err)
	_ = confirmResp.Body.Close()
	require.Equal(t, fiber.StatusOK, confirmResp.StatusCode, string(confirmBody))

	var sessionDetails pb.SessionDetails
	require.NoError(t, proto.Unmarshal(confirmBody, &sessionDetails))
	require.Equal(t, "alice", sessionDetails.AccessToken.Name)
}
