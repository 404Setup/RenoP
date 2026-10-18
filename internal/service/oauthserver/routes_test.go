/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package oauthserver

import (
	"bytes"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/auth"
	"renop/internal/service/settings"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/MoeForge/moego/base64"
	"github.com/goccy/go-json"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

type oauthFixture struct {
	app   *fiber.App
	state *core.AppState
	db    *database.DB
}

func fixture(t *testing.T) oauthFixture {
	t.Helper()
	state := core.NewAppState()
	configuration := config.DefaultConfig()
	configuration.Server.Domains = []string{"renop.test"}
	configuration.Runtime.SettingsDatabase = filepath.Join(testutil.TempDir(t), "settings.db")
	configuration.Server.OAuthServer = config.OAuthServerConfig{Enabled: true, Issuer: "https://renop.test", Generation: "test-generation", SubjectKey: "test-subject-key"}
	state.Inner.Config.Store(configuration)
	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "oauth.db"), MaxOpenConns: 2})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	state.Inner.DB = db
	for _, account := range []struct {
		name        string
		permissions []string
	}{{"alice", []string{"base"}}, {"reviewer", []string{"manager"}}, {"bob", []string{"base"}}} {
		require.NoError(t, db.SaveToken(&core.AccessToken{Name: account.name, Permissions: account.permissions, CreatedAt: time.Now().UTC().Format(time.RFC3339)}))
		session := &core.Session{PublicID: account.name + "-public", Username: account.name, CreatedAt: time.Now().UnixMilli()}
		session.LastActive.Store(time.Now().UnixMilli())
		require.NoError(t, state.SaveSession(session, account.name+"-session"))
	}
	app := fiber.New()
	SetupPublicRoutes(app, state)
	app.Use(auth.AuthMiddleware(state))
	api := app.Group("/api")
	auth.SetupAuthRoutes(api, state, nil)
	SetupControlRoutes(api, state)
	settings.SetupSettingsRoutes(api.Group("/settings"), state)
	return oauthFixture{app, state, db}
}

func request(t *testing.T, app *fiber.App, method, path, account, authorization string, value any) (int, http.Header, []byte) {
	t.Helper()
	var body []byte
	contentType := protohttp.ContentType
	var err error
	switch payload := value.(type) {
	case proto.Message:
		body, err = proto.Marshal(payload)
	case url.Values:
		body, contentType = []byte(payload.Encode()), "application/x-www-form-urlencoded"
	case string:
		body, contentType = []byte(payload), "application/json"
	}
	require.NoError(t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	if account != "" {
		req.AddCookie(&http.Cookie{Name: "renop_session", Value: account + "-session"})
		req.Header.Set("Origin", "https://renop.test")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	response, err := app.Test(req)
	require.NoError(t, err)
	defer response.Body.Close()
	result, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, response.Header, result
}

func application(t *testing.T, fixture oauthFixture, public bool) *pb.OAuthApplicationResult {
	t.Helper()
	metadata := &pb.OAuthClientMetadata{Name: "Test client", WebsiteUrl: "https://client.test", PrivacyUrl: "https://client.test/privacy", RedirectUris: []string{"https://client.test/callback"}, Scopes: []string{"profile", "email"}, PublicClient: public}
	status, _, body := request(t, fixture.app, "POST", "/api/oauth/applications", "alice", "", &pb.OAuthApplicationRequest{Metadata: metadata})
	require.Equal(t, 201, status, string(body))
	var result pb.OAuthApplicationResult
	require.NoError(t, proto.Unmarshal(body, &result))
	status, _, body = request(t, fixture.app, "POST", "/api/oauth/applications/"+result.Application.Id+"/actions", "reviewer", "", &pb.OAuthApplicationAction{Revision: result.Application.Revision, Action: "approve"})
	require.Equal(t, 200, status, string(body))
	approved := &pb.OAuthApplicationResult{}
	require.NoError(t, proto.Unmarshal(body, approved))
	result.Application = approved.Application
	return &result
}

func authorize(t *testing.T, fixture oauthFixture, clientID, scope string, approved bool) string {
	t.Helper()
	verifier := strings.Repeat("v", 43)
	challenge := sha256.Sum256([]byte(verifier))
	query := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {"https://client.test/callback"}, "scope": {scope}, "state": {"opaque-state"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}, "code_challenge_method": {"S256"}}
	status, header, body := request(t, fixture.app, "GET", "/oauth/authorize?"+query.Encode(), "", "", nil)
	require.Equal(t, 302, status, string(body))
	require.True(t, strings.HasPrefix(header.Get("Location"), "/oauth/consent?"))
	status, _, body = request(t, fixture.app, "GET", "/api/oauth/authorization?"+query.Encode(), "alice", "", nil)
	require.Equal(t, 200, status, string(body))
	var details pb.OAuthAuthorizationDetails
	require.NoError(t, proto.Unmarshal(body, &details))
	status, _, body = request(t, fixture.app, "POST", "/api/oauth/consent", "bob", "", &pb.OAuthConsentRequest{Intent: details.Intent, Approved: true})
	require.Equal(t, 403, status)
	status, _, body = request(t, fixture.app, "POST", "/api/oauth/consent", "alice", "", &pb.OAuthConsentRequest{Intent: details.Intent, Approved: approved})
	require.Equal(t, 200, status, string(body))
	var redirect pb.OAuthRedirect
	require.NoError(t, proto.Unmarshal(body, &redirect))
	destination, err := url.Parse(redirect.Location)
	require.NoError(t, err)
	require.Equal(t, "opaque-state", destination.Query().Get("state"))
	require.Equal(t, "https://renop.test", destination.Query().Get("iss"))
	status, _, _ = request(t, fixture.app, "POST", "/api/oauth/consent", "alice", "", &pb.OAuthConsentRequest{Intent: details.Intent, Approved: true})
	require.Equal(t, 404, status)
	if !approved {
		require.Equal(t, "access_denied", destination.Query().Get("error"))
		require.Empty(t, destination.Query().Get("code"))
	}
	return destination.Query().Get("code")
}

func exchangeToken(t *testing.T, fixture oauthFixture, application *pb.OAuthApplicationResult, code, verifier string) (int, string) {
	t.Helper()
	values := url.Values{"grant_type": {"authorization_code"}, "client_id": {application.Application.Id}, "code": {code}, "redirect_uri": {"https://client.test/callback"}, "code_verifier": {verifier}}
	if application.ClientSecret != "" {
		values.Set("client_secret", application.ClientSecret)
	}
	status, header, body := request(t, fixture.app, "POST", "/oauth/token", "", "", values)
	require.Equal(t, "no-store", header.Get("Cache-Control"))
	var result map[string]any
	require.NoError(t, json.UnmarshalOf(body, &result))
	token, _ := result["access_token"].(string)
	return status, token
}

func TestOAuthServerConsentExchangePrivacyAndRevocation(t *testing.T) {
	fixture := fixture(t)
	client := application(t, fixture, true)
	require.Empty(t, client.ClientSecret)
	code := authorize(t, fixture, client.Application.Id, "profile", true)
	status, _ := exchangeToken(t, fixture, client, code, strings.Repeat("x", 43))
	require.Equal(t, 400, status)
	status, token := exchangeToken(t, fixture, client, code, strings.Repeat("v", 43))
	require.Equal(t, 200, status)
	status, _, body := request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+token, nil)
	require.Equal(t, 200, status, string(body))
	var identity map[string]any
	require.NoError(t, json.UnmarshalOf(body, &identity))
	require.Equal(t, "alice", identity["preferred_username"])
	require.NotContains(t, identity, "email")
	require.NotContains(t, identity, "user_id")
	status, _, body = request(t, fixture.app, "GET", "/api/oauth/grants", "alice", "", nil)
	require.Equal(t, 200, status)
	var grants pb.OAuthGrantList
	require.NoError(t, proto.Unmarshal(body, &grants))
	require.Len(t, grants.Grants, 1)
	status, _, _ = request(t, fixture.app, "DELETE", "/api/oauth/grants/"+grants.Grants[0].Id, "bob", "", nil)
	require.Equal(t, 404, status)
	status, _, _ = request(t, fixture.app, "DELETE", "/api/oauth/grants/"+grants.Grants[0].Id, "alice", "", nil)
	require.Equal(t, 204, status)
	status, _, _ = request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+token, nil)
	require.Equal(t, 401, status)
	require.Empty(t, authorize(t, fixture, client.Application.Id, "email", false))
}

func TestOAuthServerConfidentialClientsReplayAndSettingsGeneration(t *testing.T) {
	fixture := fixture(t)
	client := application(t, fixture, false)
	require.Len(t, client.ClientSecret, 43)
	code := authorize(t, fixture, client.Application.Id, "email", true)
	wrong := &pb.OAuthApplicationResult{Application: client.Application, ClientSecret: "invalid"}
	status, _ := exchangeToken(t, fixture, wrong, code, strings.Repeat("v", 43))
	require.Equal(t, 401, status)
	status, token := exchangeToken(t, fixture, client, code, strings.Repeat("v", 43))
	require.Equal(t, 200, status)
	status, _ = exchangeToken(t, fixture, client, code, strings.Repeat("v", 43))
	require.Equal(t, 400, status)
	status, _, _ = request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+token, nil)
	require.Equal(t, 401, status)
	code = authorize(t, fixture, client.Application.Id, "profile", true)
	status, token = exchangeToken(t, fixture, client, code, strings.Repeat("v", 43))
	require.Equal(t, 200, status)
	status, _, body := request(t, fixture.app, "PUT", "/api/settings/oauth-server", "reviewer", "", &pb.OAuthServerSettings{Issuer: "https://renop.test", Enabled: false})
	require.Equal(t, 200, status, string(body))
	status, _, body = request(t, fixture.app, "PUT", "/api/settings/oauth-server", "reviewer", "", &pb.OAuthServerSettings{Issuer: "https://renop.test", Enabled: true})
	require.Equal(t, 200, status, string(body))
	status, _, _ = request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+token, nil)
	require.Equal(t, 401, status)
}

func TestOAuthServerRejectsRedirectsJSONAndNonBrowserManagement(t *testing.T) {
	fixture := fixture(t)
	client := application(t, fixture, true)
	for _, path := range []string{"/oauth/authorize?client_id=" + client.Application.Id + "&redirect_uri=https://attacker.test", "/oauth/authorize?response_type=code&response_type=token"} {
		status, header, _ := request(t, fixture.app, "GET", path, "", "", nil)
		require.Equal(t, 400, status)
		require.Empty(t, header.Get("Location"))
	}
	status, _, _ := request(t, fixture.app, "POST", "/api/oauth/applications", "alice", "", `{ "name": "JSON" }`)
	require.Equal(t, 415, status)
	status, _, _ = request(t, fixture.app, "GET", "/api/oauth/applications", "", "Bearer not-an-api-token", nil)
	require.Equal(t, 401, status)
	status, _, _ = request(t, fixture.app, "GET", "/api/oauth/applications?review=1", "alice", "", nil)
	require.Equal(t, 403, status)
}

func TestOAuthServerClientRotationAndLiveAccountRevocation(t *testing.T) {
	fixture := fixture(t)
	client := application(t, fixture, false)
	code := authorize(t, fixture, client.Application.Id, "profile", true)
	status, token := exchangeToken(t, fixture, client, code, strings.Repeat("v", 43))
	require.Equal(t, 200, status)
	status, _, body := request(t, fixture.app, "POST", "/api/oauth/applications/"+client.Application.Id+"/actions", "alice", "", &pb.OAuthApplicationAction{Action: "rotate", Revision: client.Application.Revision})
	require.Equal(t, 200, status, string(body))
	rotated := &pb.OAuthApplicationResult{}
	require.NoError(t, proto.Unmarshal(body, rotated))
	require.Len(t, rotated.ClientSecret, 43)
	require.NotEqual(t, client.ClientSecret, rotated.ClientSecret)
	status, _, _ = request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+token, nil)
	require.Equal(t, 401, status)
	code = authorize(t, fixture, client.Application.Id, "profile", true)
	status, _ = exchangeToken(t, fixture, client, code, strings.Repeat("v", 43))
	require.Equal(t, 401, status)
	status, token = exchangeToken(t, fixture, rotated, code, strings.Repeat("v", 43))
	require.Equal(t, 200, status)
	_, err := fixture.db.Exec(`UPDATE tokens SET banned_at = ? WHERE name = ?`, time.Now().UnixMilli(), "alice")
	require.NoError(t, err)
	status, _, _ = request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+token, nil)
	require.Equal(t, 401, status)
}
