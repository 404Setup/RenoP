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
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MoeForge/moego/base64"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/proto"
)

func TestMFASetupLoginReplayAndPolicyBoundaries(t *testing.T) {
	db := newTestAuthDB(t)
	state := core.NewAppState()
	state.Inner.DB = db
	cfg := config.DefaultConfig()
	state.Inner.Config.Store(cfg)
	keyPath := filepath.Join(testutil.TempDir(t), "renop-settings.db")
	require.NoError(t, EnsureMFAKey(state, keyPath))
	key := state.Inner.Config.Load().MFAEncryptionKey
	require.NoError(t, EnsureMFAKey(state, keyPath))
	require.Equal(t, key, state.Inner.Config.Load().MFAEncryptionKey)
	publicConfig, err := json.MarshalOf(state.Inner.Config.Load())
	require.NoError(t, err)
	require.NotContains(t, string(publicConfig), key)
	password, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	require.NoError(t, err)
	account := &core.AccessToken{Name: "alice", EncryptedSecret: string(password), Permissions: []string{"base"}, Tokens: []string{"legacy-upload-token"}}
	require.NoError(t, db.SaveToken(account))
	state.Inner.TokensCount.Store(1)
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	SetupAuthRoutes(app.Group("/api"), state, nil)
	request := func(method, path string, body any, cookies ...*http.Cookie) *http.Response {
		var data []byte
		var err error
		contentType := "application/json"
		if msg, ok := body.(proto.Message); ok {
			data, err = proto.Marshal(msg)
			require.NoError(t, err)
			contentType = protohttp.ContentType
		} else if path == "/api/auth/login" {
			data, err = proto.Marshal(&pb.LoginRequest{Name: "alice", Secret: "test-password"})
			require.NoError(t, err)
			contentType = protohttp.ContentType
		} else if body != nil {
			data, err = json.MarshalOf(body)
			require.NoError(t, err)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("X-Renop-Legal-Revision", cfg.Legal.Revision())
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Accept", protohttp.ContentType+", application/json")
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		response, err := app.Test(req)
		require.NoError(t, err)
		t.Cleanup(func() { response.Body.Close() })
		return response
	}
	cookieNamed := func(response *http.Response, name string) *http.Cookie {
		for _, cookie := range response.Cookies() {
			if cookie.Name == name {
				return cookie
			}
		}
		t.Fatalf("missing cookie %s for status %d", name, response.StatusCode)
		return nil
	}
	login := func() *http.Response {
		return request("POST", "/api/auth/login", map[string]string{"name": "alice", "secret": "test-password"})
	}
	initial := login()
	require.Equal(t, 200, initial.StatusCode)
	session := cookieNamed(initial, sessionCookieName)
	other := login()
	otherSession := cookieNamed(other, sessionCookieName)
	begin := request("POST", "/api/auth/profile/mfa/totp/begin", nil, session)
	require.Equal(t, 200, begin.StatusCode)
	var setup pb.TOTPSetupResponse
	setupBytes, err := io.ReadAll(begin.Body)
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(setupBytes, &setup))
	require.Len(t, setup.Secret, 32)
	require.Contains(t, setup.Uri, "otpauth://totp/")
	require.Contains(t, setup.Uri, "digits=6")
	png, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(setup.QrDataUrl, "data:image/png;base64,"))
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")))
	wrong := request("POST", "/api/auth/profile/mfa/totp/confirm", &pb.TOTPConfirmRequest{Id: setup.Id, Code: "bad"}, session)
	require.Equal(t, 400, wrong.StatusCode)
	step := time.Now().Unix() / 30
	confirmed := request("POST", "/api/auth/profile/mfa/totp/confirm", &pb.TOTPConfirmRequest{Id: setup.Id, Code: core.TOTPCode(setup.Secret, step-1)}, session)
	require.Equal(t, 200, confirmed.StatusCode)
	var sec pb.AccountSecurityResponse
	confirmedBytes, err := io.ReadAll(confirmed.Body)
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(confirmedBytes, &sec))
	require.True(t, sec.TotpEnabled)
	mfa, err := db.GetMFAState("alice")
	require.NoError(t, err)
	require.NotContains(t, mfa.Secret, setup.Secret)
	plain, err := decryptMFASecret(state, mfa)
	require.NoError(t, err)
	require.Equal(t, setup.Secret, plain)
	swapped := *mfa
	swapped.UserID = "another-user"
	_, err = decryptMFASecret(state, &swapped)
	require.Error(t, err)
	require.Equal(t, 401, request("GET", "/api/auth/me", nil, otherSession).StatusCode)
	require.Equal(t, 200, request("GET", "/api/auth/me", nil, session).StatusCode)
	credential, err := VerifyAccountCredential(state, account, "test-password")
	require.NoError(t, err)
	require.Nil(t, credential)
	credential, err = VerifyAccountCredential(state, account, "legacy-upload-token")
	require.NoError(t, err)
	require.NotNil(t, credential)
	challengeResponse := login()
	require.Equal(t, 409, challengeResponse.StatusCode)
	require.Equal(t, "MFA_REQUIRED", challengeResponse.Header.Get("X-Renop-Error-Code"))
	challengeCookie := cookieNamed(challengeResponse, mfaCookieName)
	require.True(t, challengeCookie.HttpOnly)
	for _, cookie := range challengeResponse.Cookies() {
		require.NotEqual(t, sessionCookieName, cookie.Name)
	}
	require.Equal(t, 401, request("GET", "/api/auth/me", nil, challengeCookie).StatusCode)
	mfaCheck := request("GET", "/api/auth/mfa", nil, challengeCookie)
	require.Equal(t, 200, mfaCheck.StatusCode)
	var chal pb.MFAChallengeResponse
	mfaCheckBytes, err := io.ReadAll(mfaCheck.Body)
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(mfaCheckBytes, &chal))
	require.True(t, chal.Totp)
	verified := request("POST", "/api/auth/mfa/totp", &pb.MFAVerifyTOTPRequest{Code: core.TOTPCode(setup.Secret, step)}, challengeCookie)
	require.Equal(t, 200, verified.StatusCode)
	verifiedCookie := cookieNamed(verified, sessionCookieName)
	require.Equal(t, 200, request("GET", "/api/auth/me", nil, verifiedCookie).StatusCode)
	require.Equal(t, 400, request("POST", "/api/auth/mfa/totp", &pb.MFAVerifyTOTPRequest{Code: core.TOTPCode(setup.Secret, step)}, challengeCookie).StatusCode)
	secondChallenge := cookieNamed(login(), mfaCookieName)
	require.Equal(t, 400, request("POST", "/api/auth/mfa/totp", &pb.MFAVerifyTOTPRequest{Code: core.TOTPCode(setup.Secret, step)}, secondChallenge).StatusCode)
	for range 4 {
		require.Equal(t, 400, request("POST", "/api/auth/mfa/totp", &pb.MFAVerifyTOTPRequest{Code: "invalid"}, secondChallenge).StatusCode)
	}
	freshChallenge := cookieNamed(login(), mfaCookieName)
	require.Equal(t, 400, request("POST", "/api/auth/mfa/totp", &pb.MFAVerifyTOTPRequest{Code: core.TOTPCode(setup.Secret, step+1)}, freshChallenge).StatusCode)
	falseVal := false
	removedMsg := &pb.UpdateMFASettingsRequest{TotpEnabled: &falseVal}
	removedBody, _ := proto.Marshal(removedMsg)
	grant := putTestSecurityGrant(t, state, verifiedCookie.Value, http.MethodPut, "/api/auth/profile/mfa", removedBody)
	removal := httptest.NewRequest(http.MethodPut, "/api/auth/profile/mfa", bytes.NewReader(removedBody))
	removal.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
	removal.Header.Set(securityVerificationHeader, grant)
	removal.AddCookie(verifiedCookie)
	removed, err := app.Test(removal)
	require.NoError(t, err)
	require.Equal(t, 200, removed.StatusCode)
	require.Equal(t, 400, request("POST", "/api/auth/mfa/totp", &pb.MFAVerifyTOTPRequest{Code: core.TOTPCode(setup.Secret, step+1)}, freshChallenge).StatusCode)
	require.Equal(t, 200, login().StatusCode)
	oldSession, err := db.GetSession(verifiedCookie.Value)
	require.NoError(t, err)
	require.NotNil(t, oldSession)
	oldSession.CreatedAt = time.Now().Add(-6 * time.Minute).UnixMilli()
	require.NoError(t, db.SaveSession(oldSession, verifiedCookie.Value))
	denied := request("POST", "/api/auth/profile/mfa/totp/begin", nil, verifiedCookie)
	require.Equal(t, 403, denied.StatusCode)
	require.Equal(t, "MFA_REAUTH_REQUIRED", denied.Header.Get("X-Renop-Error-Code"))
	require.Equal(t, 401, request("POST", "/api/auth/profile/mfa/totp/begin", nil).StatusCode)

}

func TestMFACounterIsAtomicAndRejectsStaleSessions(t *testing.T) {
	db := newTestAuthDB(t)
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", EncryptedSecret: "hash", Permissions: []string{"base"}}))
	session := &core.Session{Username: "alice", PublicID: "current", CreatedAt: time.Now().UnixMilli()}
	session.LastActive.Store(session.CreatedAt)
	require.NoError(t, db.SaveSession(session, "current"))
	mfa, err := db.GetMFAState("alice")
	require.NoError(t, err)
	before := mfa.Snapshot
	require.NoError(t, db.UpdateMFA("alice", mfa.Snapshot, "ciphertext", false, 0, "current"))
	session.AuthenticationSnapshot = before
	require.ErrorIs(t, db.SaveSession(session, "stale"), core.ErrMFAInvalid)
	mfa, err = db.GetMFAState("alice")
	require.NoError(t, err)
	var group sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		group.Go(func() { results <- db.ConsumeMFACode("alice", mfa.Revision, 100, time.Now().UnixMilli()) })
	}
	group.Wait()
	close(results)
	passed := 0
	for err := range results {
		if err == nil {
			passed++
		} else {
			require.ErrorIs(t, err, core.ErrMFAInvalid)
		}
	}
	require.Equal(t, 1, passed)
}

func TestPasskeyLoginSkipsMFA(t *testing.T) {
	resetMFALimiterForTest()
	db := newTestAuthDB(t)
	state := core.NewAppState()
	state.Inner.DB = db
	cfg := config.DefaultConfig()
	state.Inner.Config.Store(cfg)
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", EncryptedSecret: "hash", Permissions: []string{"base"}}))
	session := &core.Session{Username: "alice", PublicID: "session-1", CreatedAt: time.Now().UnixMilli()}
	session.LastActive.Store(session.CreatedAt)
	require.NoError(t, db.SaveSession(session, "session-1"))
	require.NoError(t, db.SaveFidoDevice(&core.FidoDevice{ID: "key-1", Username: "alice", Name: "Key", CredentialID: []byte("cred"), PublicKey: []byte("pub"), CreatedAt: time.Now().UnixMilli()}))

	// Enable MFA with passkey second factor
	mfa, err := db.GetMFAState("alice")
	require.NoError(t, err)
	require.NoError(t, db.UpdateMFA("alice", mfa.Snapshot, "totp-secret", true, 0, "session-1"))

	app := fiber.New()
	app.Get("/test-login", func(c fiber.Ctx) error {
		snapshot, err := prepareBrowserLogin(c, state, "alice", c.Query("method"), "")
		if err != nil {
			if errors.Is(err, errMFARequired) {
				return c.Status(409).SendString("MFA_REQUIRED")
			}
			return c.Status(400).SendString(err.Error())
		}
		return c.SendString(snapshot)
	})

	// Passkey login (method: "fido") should skip 2FA and succeed
	reqFido := httptest.NewRequest("GET", "/test-login?method=fido", nil)
	respFido, err := app.Test(reqFido)
	require.NoError(t, err)
	require.Equal(t, 200, respFido.StatusCode)

	// Third-party login (method: "github", "oauth:...") should skip 2FA and succeed
	reqGitHub := httptest.NewRequest("GET", "/test-login?method=github", nil)
	respGitHub, err := app.Test(reqGitHub)
	require.NoError(t, err)
	require.Equal(t, 200, respGitHub.StatusCode)

	reqOAuth := httptest.NewRequest("GET", "/test-login?method=oauth:google", nil)
	respOAuth, err := app.Test(reqOAuth)
	require.NoError(t, err)
	require.Equal(t, 200, respOAuth.StatusCode)

	// Password login (method: "password") should require 2FA
	reqPass := httptest.NewRequest("GET", "/test-login?method=password", nil)
	respPass, err := app.Test(reqPass)
	require.NoError(t, err)
	require.Equal(t, 409, respPass.StatusCode)
}

func TestMFADeviceRateLimiting(t *testing.T) {
	db := newTestAuthDB(t)
	state := core.NewAppState()
	state.Inner.DB = db
	cfg := config.DefaultConfig()
	state.Inner.Config.Store(cfg)
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "bob", EncryptedSecret: "hash", Permissions: []string{"base"}}))
	session := &core.Session{Username: "bob", PublicID: "session-1", CreatedAt: time.Now().UnixMilli()}
	session.LastActive.Store(session.CreatedAt)
	require.NoError(t, db.SaveSession(session, "session-1"))

	mfa, err := db.GetMFAState("bob")
	require.NoError(t, err)
	require.NoError(t, db.UpdateMFA("bob", mfa.Snapshot, "totp-secret", false, 0, "session-1"))

	ip := "198.51.100.55"
	ua := "TestBrowser/1.0"
	now := time.Now()

	// Clear any previous attempts for this key
	mfaLimiter.Lock()
	delete(mfaLimiter.attempts, ip+"|"+ua+"|bob")
	mfaLimiter.Unlock()

	// First 3 creations succeed
	for range 3 {
		err := mfaLimiter.checkAndRecord(ip, ua, "bob", now)
		require.NoError(t, err)
	}

	// 4th creation fails with rate limit error
	err = mfaLimiter.checkAndRecord(ip, ua, "bob", now)
	var rateErr *ErrMFADeviceRateLimited
	require.ErrorAs(t, err, &rateErr)
	expectedTime := now.Add(10 * time.Minute).Format("15:04")
	require.Contains(t, err.Error(), expectedTime)
	require.Contains(t, err.Error(), "device login rate limit reached")
}

func TestBasicAuthRequiresAPIToken(t *testing.T) {
	db := newTestAuthDB(t)
	state := core.NewAppState()
	state.Inner.DB = db
	cfg := config.DefaultConfig()
	state.Inner.Config.Store(cfg)

	hash, err := bcrypt.GenerateFromPassword([]byte("account-pass"), bcrypt.MinCost)
	require.NoError(t, err)
	account := &core.AccessToken{
		Name:            "carol",
		EncryptedSecret: string(hash),
		Tokens:          []string{"valid-api-token"},
		Permissions:     []string{"base"},
	}
	require.NoError(t, db.SaveToken(account))

	app := fiber.New()
	app.Get("/test-basic", func(c fiber.Ctx) error {
		res, err := handleBasicAuth(state, c.Get("Authorization"), c)
		if err != nil {
			return c.SendStatus(401)
		}
		return c.SendString(res.User.Username)
	})

	// Basic Auth with account password should fail (must be rejected)
	basicPass := "Basic " + base64.StdEncoding.EncodeToString([]byte("carol:account-pass"))
	reqPass := httptest.NewRequest("GET", "/test-basic", nil)
	reqPass.Header.Set("Authorization", basicPass)
	respPass, err := app.Test(reqPass)
	require.NoError(t, err)
	require.Equal(t, 401, respPass.StatusCode)

	// Basic Auth with API Token should succeed
	basicToken := "Basic " + base64.StdEncoding.EncodeToString([]byte("carol:valid-api-token"))
	reqToken := httptest.NewRequest("GET", "/test-basic", nil)
	reqToken.Header.Set("Authorization", basicToken)
	respToken, err := app.Test(reqToken)
	require.NoError(t, err)
	require.Equal(t, 200, respToken.StatusCode)
}
