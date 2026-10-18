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
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/pkg/hex"

	"github.com/404Setup/RenoP/pkg/pb"
)

func putTestSecurityGrant(t *testing.T, state *core.AppState, session, method, path string, body []byte) string {
	t.Helper()
	mfa, err := state.GetDB().GetMFAState("alice")
	require.NoError(t, err)
	digest := sha256.Sum256(body)
	identifier := "test-security-proof-" + t.Name()
	now := time.Now().UnixMilli()
	require.True(t, state.Inner.ExternalAuthStates.Put(identifier, core.TransientAuthState{
		Provider: securityMutationPurpose, UserID: mfa.UserID, SessionHash: passwordSessionHash(session),
		Snapshot: mfa.Snapshot, Intent: method + " " + path, Verifier: hex.EncodeToString(digest[:]),
		ExpiresAt: now + time.Minute.Milliseconds(),
	}, now))
	return identifier
}

func TestOAuthServerMutationsUseBrowserBoundSingleUseSecurityProof(t *testing.T) {
	app, state, _, _ := passwordChangeTestApp(t, true)
	app.Post("/api/oauth/applications", func(c fiber.Ctx) error { return c.SendStatus(204) })
	body, err := proto.Marshal(&pb.OAuthApplicationRequest{})
	require.NoError(t, err)
	path := "/api/oauth/applications"
	response := securityTestRequest(t, app, http.MethodPost, path, "other", "", body)
	require.Equal(t, 428, response.StatusCode)
	proof := putTestSecurityGrant(t, state, "other", http.MethodPost, path, body)
	response = securityTestRequest(t, app, http.MethodPost, path, "other", proof, body)
	require.Equal(t, 204, response.StatusCode)
	response = securityTestRequest(t, app, http.MethodPost, path, "other", proof, body)
	require.Equal(t, 428, response.StatusCode)
	for _, route := range []string{"/api/OAuth/applications/", "/api/oauth/applications/client/actions", "/api/settings/oauth-server/"} {
		required, withMFA := securityMutationTarget(http.MethodPost, route)
		require.True(t, required, route)
		require.True(t, withMFA, route)
	}
}

func securityTestRequest(t *testing.T, app *fiber.App, method, path, session, verification string, body []byte) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
	if session != "" {
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session})
	}
	request.Header.Set(securityVerificationHeader, verification)
	response, err := app.Test(request)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, response.Body.Close()) })
	return response
}

func TestSecurityVerificationTOTPAndTokenLifecycle(t *testing.T) {
	app, _, db, _ := passwordChangeTestApp(t, true)
	path := "/api/auth/profile/api-tokens"
	body, err := proto.Marshal(&pb.APITokenRequest{Name: "verified automation", Scopes: []string{core.APITokenScopeRepositoryRead}})
	require.NoError(t, err)
	unverified := securityTestRequest(t, app, http.MethodPost, path, "other", "", body)
	require.Equal(t, http.StatusPreconditionRequired, unverified.StatusCode)
	require.Equal(t, "SECURITY_VERIFICATION_REQUIRED", unverified.Header.Get("X-Renop-Error-Code"))
	tokens, err := db.ListAPITokens("alice")
	require.NoError(t, err)
	require.Empty(t, tokens)
	proof := &pb.SecurityVerificationRequest{Factor: "totp", TotpCode: core.TOTPCode(passwordTestTOTP, time.Now().Unix()/30),
		Method: http.MethodPost, Path: path, RequestBody: body}
	response := apiTokenRequest(t, app, http.MethodPost, "/api/auth/profile/security/verify", "other", proof)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var result pb.SecurityVerificationResponse
	readAuthProtoResponse(t, response, &result)
	require.NoError(t, response.Body.Close())
	require.NotEmpty(t, result.VerificationId)
	created := securityTestRequest(t, app, http.MethodPost, path, "other", result.VerificationId, body)
	require.Equal(t, http.StatusCreated, created.StatusCode)
	var token pb.APITokenResult
	readAuthProtoResponse(t, created, &token)
	require.NotEmpty(t, token.Secret)
	replayed := securityTestRequest(t, app, http.MethodPost, path, "other", result.VerificationId, body)
	require.Equal(t, http.StatusPreconditionRequired, replayed.StatusCode)
	response = apiTokenRequest(t, app, http.MethodPost, "/api/auth/profile/security/verify", "other", proof)
	require.Equal(t, http.StatusBadRequest, response.StatusCode)
	require.Equal(t, "MFA_INVALID", response.Header.Get("X-Renop-Error-Code"))
	require.NoError(t, response.Body.Close())
	for _, mutation := range []struct{ method, suffix string }{
		{http.MethodPut, ""}, {http.MethodPost, "/rotate"}, {http.MethodPut, "/state"},
		{http.MethodPut, "/ip-policy"}, {http.MethodDelete, ""},
	} {
		response := securityTestRequest(t, app, mutation.method, path+"/"+token.Token.Id+mutation.suffix, "other", "", nil)
		require.Equal(t, http.StatusPreconditionRequired, response.StatusCode)
	}
}

func TestSecurityMutationGrantBinding(t *testing.T) {
	for _, scenario := range []string{"session", "method", "path", "body", "snapshot", "replay", "expired", "oversized"} {
		t.Run(scenario, func(t *testing.T) {
			_, state, db, _ := passwordChangeTestApp(t, true)
			app := fiber.New(fiber.Config{StreamRequestBody: true})
			app.Use(AuthMiddleware(state))
			app.Use(securityMutationMiddleware(state))
			app.All("/api/auth/profile/api-tokens/*", func(c fiber.Ctx) error { return protohttp.Write(c, &pb.StatusOk{Status: "ok"}) })
			path, method, session := "/api/auth/profile/api-tokens/example", http.MethodPut, "other"
			body := []byte("bound mutation")
			identifier := putTestSecurityGrant(t, state, session, method, path, body)
			switch scenario {
			case "session":
				mfa, err := db.GetMFAState("alice")
				require.NoError(t, err)
				now := time.Now().UnixMilli()
				alternate := &core.Session{Username: "alice", PublicID: "alternate", CreatedAt: now, AuthenticationSnapshot: mfa.Snapshot}
				alternate.LastActive.Store(now)
				require.NoError(t, state.SaveSession(alternate, "alternate"))
				session = "alternate"
			case "method":
				method = http.MethodDelete
			case "path":
				path += "/state"
			case "body":
				body = []byte("different mutation")
			case "snapshot":
				mfa, err := db.GetMFAState("alice")
				require.NoError(t, err)
				require.NoError(t, db.UpdateMFA("alice", mfa.Snapshot, mfa.Secret, false, mfa.LastStep, session))
			case "replay":
				response := securityTestRequest(t, app, method, path, session, identifier, body)
				require.Equal(t, http.StatusOK, response.StatusCode)
			case "expired":
				proof, ok := state.Inner.ExternalAuthStates.Consume(identifier, securityMutationPurpose, time.Now().UnixMilli())
				require.True(t, ok)
				proof.ExpiresAt = time.Now().Add(-time.Second).UnixMilli()
				require.True(t, state.Inner.ExternalAuthStates.Put(identifier, proof, proof.ExpiresAt-1000))
			case "oversized":
				response := securityTestRequest(t, app, method, path, session, identifier, bytes.Repeat([]byte("x"), protohttp.MaxRequestBodySize+1))
				require.Equal(t, http.StatusRequestEntityTooLarge, response.StatusCode)
				response = securityTestRequest(t, app, method, path, session, identifier, body)
				require.Equal(t, http.StatusOK, response.StatusCode)
				return
			}
			response := securityTestRequest(t, app, method, path, session, identifier, body)
			require.Equal(t, http.StatusPreconditionRequired, response.StatusCode)
		})
	}
}

func TestSecurityMutationTargets(t *testing.T) {
	for _, path := range []string{"profile/github", "profile/oauth/github", "profile/oauth/gitlab", "profile/fido/key", "users/alice/fido/key", "profile/email/alias", "profile/gpg/key"} {
		required, _ := securityMutationTarget(http.MethodDelete, "/api/auth/"+path)
		require.True(t, required, path)
		required, _ = securityMutationTarget(http.MethodGet, "/api/auth/"+path)
		require.False(t, required, path)
	}
	required, _ := securityMutationTarget(http.MethodPut, "/api/auth/profile/privacy")
	require.False(t, required)
}

func TestSecurityMutationRoutingAliasesRequireProof(t *testing.T) {
	for _, path := range []string{
		"/api/auth/profile/api-tokens/", "/API/AUTH/PROFILE/API-TOKENS",
		"/api/auth/profile/mfa/", "/api/auth/profile/MFA",
	} {
		t.Run(path, func(t *testing.T) {
			app, _, _, _ := passwordChangeTestApp(t, true)
			method := http.MethodPost
			if strings.HasSuffix(strings.TrimRight(strings.ToLower(path), "/"), "/mfa") {
				method = http.MethodPut
			}
			response := apiTokenRequest(t, app, method, path, "other", &pb.APITokenRequest{
				Name: "alias", Scopes: []string{core.APITokenScopeRepositoryRead},
			})
			require.Equal(t, http.StatusPreconditionRequired, response.StatusCode)
			require.NoError(t, response.Body.Close())
		})
	}
}
