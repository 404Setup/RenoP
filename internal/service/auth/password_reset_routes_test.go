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
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"
)

func protoPasswordResetRequest(t *testing.T, app *fiber.App, method, path string, msg proto.Message) *http.Response {
	t.Helper()
	var payload bytes.Buffer
	if msg != nil {
		body, err := proto.Marshal(msg)
		require.NoError(t, err)
		payload.Write(body)
	}
	request := httptest.NewRequest(method, path, &payload)
	request.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
	response, err := app.Test(request)
	require.NoError(t, err)
	return response
}

func TestEmailPasswordResetRoutes(t *testing.T) {
	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "reset-routes.db"), MaxOpenConns: 1, MaxIdleConns: 1})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	state := core.NewAppState()
	state.Inner.DB = db
	cfg := config.DefaultConfig()
	cfg.Mail.PublicURL = "https://renop.example"
	cfg.Mail.ManualRate.Limit = 100
	require.NoError(t, cfg.Mail.EnsureKey())
	account := mail.Presets()[0].Account
	account.ID, account.From = "primary", "sender@example.com"
	cfg.Mail.Accounts = []mail.Account{account}
	state.Inner.Config.Store(cfg)
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", EncryptedSecret: "old-password", Permissions: []string{"base"}}))
	_, err = db.UpdateAccountEmail("alice", "alice@example.com", time.Now().UnixMilli())
	require.NoError(t, err)
	session := &core.Session{PublicID: "before-reset", Username: "alice", CreatedAt: time.Now().UnixMilli(), LoginMethod: "password"}
	session.LastActive.Store(session.CreatedAt)
	require.NoError(t, state.SaveSession(session, "old-session"))
	profile, err := db.GetUserProfile("alice")
	require.NoError(t, err)
	require.NoError(t, db.SetUserLocale("alice", "old-session", "ja-JP", profile.UserID))
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	setupPasswordResetRoutes(app.Group("/api/auth"), state)
	app.Get("/api/auth/mail/:id", func(c fiber.Ctx) error { return getMailJobStatus(c, state) })
	for _, path := range []string{"request", "confirm"} {
		response := protoPasswordResetRequest(t, app, "POST", "/api/auth/password-reset/"+path, nil)
		require.Equal(t, 404, response.StatusCode)
		require.Equal(t, "mail_disabled", response.Header.Get("X-Renop-Error-Code"))
		require.NoError(t, response.Body.Close())
	}
	cfg.Mail.Enabled = true
	state.Inner.Config.Store(cfg)
	var knownCode string
	response := protoPasswordResetRequest(t, app, "POST", "/api/auth/password-reset/request", &pb.PasswordResetRequest{Email: "unknown@example.com"})
	require.Equal(t, 400, response.StatusCode)
	require.Equal(t, "ACCOUNT_EMAIL_INVALID", response.Header.Get("X-Renop-Error-Code"))
	require.NoError(t, response.Body.Close())

	response = protoPasswordResetRequest(t, app, "POST", "/api/auth/password-reset/request", &pb.PasswordResetRequest{Email: "Alice@Example.COM"})
	require.Equal(t, 202, response.StatusCode)
	require.Equal(t, "no-store", response.Header.Get("Cache-Control"))
	var receipt pb.MailReceipt
	receiptBytes, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(receiptBytes, &receipt))
	require.NoError(t, response.Body.Close())
	require.NotEmpty(t, receipt.Ticket)
	require.Equal(t, "queued", receipt.Status)
	job, err := db.GetMailJob(receipt.Id, cfg.Mail.EncryptionKey)
	require.NoError(t, err)
	require.NotNil(t, job)
	require.Equal(t, "alice@example.com", job.Message.To)
	code := regexp.MustCompile(`(?m)^\d{8}$`).FindString(job.Message.Text)
	require.Len(t, code, 8)
	require.NotContains(t, job.Message.Text, "alice")
	require.LessOrEqual(t, job.ExpiresAt-job.CreatedAt, int64(600000))
	request := httptest.NewRequest("GET", "/api/auth/mail/"+receipt.Id, nil)
	request.Header.Set("X-Renop-Mail-Ticket", receipt.Ticket)
	response, err = app.Test(request)
	require.NoError(t, err)
	require.Equal(t, 200, response.StatusCode)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	for _, secret := range []string{"alice@example.com", code, receipt.Ticket, "user_id", "username"} {
		require.NotContains(t, string(body), secret)
	}
	require.Contains(t, job.Message.HTML, `lang="ja-JP"`)
	knownCode = code
	response = protoPasswordResetRequest(t, app, "POST", "/api/auth/password-reset/request", &pb.PasswordResetRequest{Email: "alice@example.com"})
	require.Equal(t, 429, response.StatusCode)
	require.NoError(t, response.Body.Close())
	for index, code := range []string{knownCode[:7] + string('0'+(knownCode[7]-'0'+1)%10), knownCode, knownCode} {
		response = protoPasswordResetRequest(t, app, "POST", "/api/auth/password-reset/confirm", &pb.PasswordResetConfirmRequest{Email: "alice@example.com", Code: code, NewPassword: "new-password"})
		expected := 401
		if index == 1 {
			expected = 200
		}
		require.Equal(t, expected, response.StatusCode)
		if expected == 401 {
			require.Equal(t, "ACCOUNT_EMAIL_CODE_INVALID", response.Header.Get("X-Renop-Error-Code"))
		}
		if index == 0 {
			require.NotNil(t, state.GetSession("old-session"))
		}
		require.NoError(t, response.Body.Close())
	}
	require.Nil(t, state.GetSession("old-session"))
	token, err := db.GetTokenByName("alice")
	require.NoError(t, err)
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(token.EncryptedSecret), []byte("new-password")))
	for _, scenario := range []struct {
		contentType string
		body        []byte
		status      int
	}{
		{"application/x-www-form-urlencoded", []byte("email=alice@example.com"), 415},
		{protohttp.ContentType, bytes.Repeat([]byte{0x0a}, 4100), 413},
	} {
		req := httptest.NewRequest("POST", "/api/auth/password-reset/request", bytes.NewReader(scenario.body))
		req.Header.Set("Content-Type", scenario.contentType)
		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, scenario.status, resp.StatusCode)
		require.NoError(t, resp.Body.Close())
	}
}
