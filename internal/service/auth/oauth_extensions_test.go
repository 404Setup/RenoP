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
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"renop/internal/config"

	"github.com/stretchr/testify/require"
)

func TestOAuthSilentAuthorizationRetriesOnceWithoutReplayingConsent(t *testing.T) {
	app, state, cfg := registrationTestApp(t)
	provider := config.OAuthProviderConfig{ID: "silent", Type: "custom", Name: "Silent", Enabled: true,
		ClientID: "client", ClientSecret: "secret", CallbackURL: "https://renop.example/api/auth/oauth/silent/callback",
		AuthorizeURL: "https://provider.example/authorize", TokenURL: "https://provider.example/token",
		UserInfoURL: "https://provider.example/userinfo", Issuer: "https://provider.example",
		JWKSURL: "https://provider.example/jwks", Scopes: "openid", Claims: config.OAuthClaims{Subject: "sub"},
		Perms: `{"accounts":{"read":true}}`, ReuseAuthorization: true}
	require.NoError(t, provider.Validate())
	cfg.Server.OAuthProviders = []config.OAuthProviderConfig{provider}
	state.Inner.Config.Store(cfg)
	setupOAuthRoutes(app.Group("/api/auth"), state)
	response := registrationRequest(t, app, "/api/auth/oauth/silent/start?intent=login", nil, nil)
	require.Equal(t, http.StatusSeeOther, response.StatusCode)
	target, err := url.Parse(response.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "none", target.Query().Get("prompt"))
	require.Equal(t, provider.Perms, target.Query().Get("perms"))
	original := target.Query().Get("state")
	response = registrationRequest(t, app, "/api/auth/oauth/silent/callback?error=consent_required&state="+original, nil, response.Cookies()[0])
	require.Equal(t, http.StatusSeeOther, response.StatusCode)
	target, err = url.Parse(response.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "provider.example", target.Host)
	require.Empty(t, target.Query().Get("prompt"))
	require.NotEqual(t, original, target.Query().Get("state"))
	require.NotEmpty(t, target.Query().Get("code_challenge"))
	response = registrationRequest(t, app, "/api/auth/oauth/silent/callback?error=consent_required&state="+target.Query().Get("state"), nil, response.Cookies()[0])
	require.Contains(t, response.Header.Get("Location"), "oauth=provider_denied")
	_, exists := state.Inner.ExternalAuthStates.Consume(original, "silent", time.Now().UnixMilli())
	require.False(t, exists)
}

func TestOAuthLogoutFailureDoesNotSkipTokenRevocation(t *testing.T) {
	var revoked []string
	provider := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/logout" {
			require.Equal(t, "Bearer access", request.Header.Get("Authorization"))
			response.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		require.Equal(t, "/revoke", request.URL.Path)
		require.NoError(t, request.ParseForm())
		revoked = append(revoked, request.Form.Get("token"))
		response.WriteHeader(http.StatusNoContent)
	}))
	defer provider.Close()
	state, settings := revocationTestState(t, provider.URL)
	settings.LogoutURL = provider.URL + "/logout"
	cfg := state.Inner.Config.Load().DeepCopy()
	cfg.Server.OAuthProviders = []config.OAuthProviderConfig{settings}
	proof := &oauthSessionProof{ProviderID: settings.ID, Authority: settings.Authority(""), ConfigHash: oauthConfigurationHash(settings),
		Tokens: oauthTokens{AccessToken: "access", RefreshToken: "refresh"}}
	require.Equal(t, "failed", revokeProviderTokens(t.Context(), cfg, proof))
	require.Equal(t, []string{"refresh", "access"}, revoked)
	require.Equal(t, "unavailable", revokeProviderTokens(t.Context(), nil, &oauthSessionProof{}))
}

func TestOAuthExtensionConfigurationRejectsUnsafeInputs(t *testing.T) {
	_, provider := revocationTestState(t, "https://provider.example")
	for _, permissions := range []string{"null", "[]", "{}", `{"bad":`, "true"} {
		candidate := provider
		candidate.Perms = permissions
		require.Error(t, candidate.Validate(), permissions)
	}
	provider.LogoutURL = "https://secret@provider.example/logout"
	require.Error(t, provider.Validate())
}
