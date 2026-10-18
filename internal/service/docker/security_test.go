/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package docker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/security"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

func TestRegistryGrantsRespectChangedPolicyRotationAndDeletion(t *testing.T) {
	for _, mutation := range []string{"policy", "rotation", "deletion"} {
		t.Run(mutation, func(t *testing.T) {
			app, state, _ := setupTestDockerApp(t)
			createTestDockerImage(t, state, "docker-local", "secured", false)
			request := httptest.NewRequest(http.MethodGet, "/v2/token?service=example.com&scope=repository:docker-local/secured:pull,push", nil)
			request.SetBasicAuth("admin", "admin-secret-token")
			response, err := app.Test(request)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode)
			var grant TokenResponse
			require.NoError(t, json.NewDecoder(response.Body).Decode(&grant))
			require.NoError(t, response.Body.Close())
			claims, err := ValidateDockerToken(state.GetDockerSecret(), grant.Token)
			require.NoError(t, err)
			require.NotEmpty(t, claims.APITokenID)
			require.NotEmpty(t, claims.TokenBinding)
			switch mutation {
			case "policy":
				current, err := state.GetDB().GetAPITokenByID("admin", claims.APITokenID)
				require.NoError(t, err)
				current.IPPolicy = &security.IPPolicy{Enabled: true, Rules: []security.Rule{{Kind: "ip", Value: "192.0.2.1"}}}
				payload, err := json.MarshalOf(map[string]any{"scopes": current.Scopes, "ip_policy": current.IPPolicy})
				require.NoError(t, err)
				_, err = state.GetDB().(*database.DB).Exec("UPDATE user_api_tokens SET scopes_json = ? WHERE id = ?", string(payload), claims.APITokenID)
				require.NoError(t, err)
			case "rotation":
				_, err := state.GetDB().RotateAPIToken("admin", claims.APITokenID, core.HashAPITokenSecret("rotated-secret"))
				require.NoError(t, err)
			case "deletion":
				require.NoError(t, state.GetDB().DeleteAPIToken("admin", claims.APITokenID))
			}
			for _, path := range []string{"/v2/", "/v2/docker-local/secured/tags/list"} {
				request = httptest.NewRequest(http.MethodGet, path, nil)
				request.Header.Set("Authorization", "Bearer "+grant.Token)
				response, err = app.Test(request)
				require.NoError(t, err)
				require.Equal(t, http.StatusForbidden, response.StatusCode, path)
				require.NoError(t, response.Body.Close())
			}
		})
	}
}

func TestRegistryTokenRejectsDifferentService(t *testing.T) {
	app, _, _ := setupTestDockerApp(t)
	request := httptest.NewRequest(http.MethodGet, "/v2/token?service=other.example", nil)
	request.SetBasicAuth("admin", "admin-secret-token")
	response, err := app.Test(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, response.StatusCode)
	require.NoError(t, response.Body.Close())
}

func TestRegistryTokenRejectsQuerySecretsAndOversizedScopes(t *testing.T) {
	app, _, _ := setupTestDockerApp(t)
	for _, query := range []string{
		"account=admin&password=admin-secret-token",
		"password=",
		"scope=" + url.QueryEscape(strings.Repeat("repository:docker-local/secured:pull ", 65)),
		"scope=" + strings.Repeat("a", 4097),
	} {
		request := httptest.NewRequest(http.MethodGet, "/v2/token?service=example.com&"+query, nil)
		request.SetBasicAuth("admin", "admin-secret-token")
		response, err := app.Test(request)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, response.StatusCode, query)
		require.NoError(t, response.Body.Close())
	}
}

func TestRegistryBaseRejectsDisabledAccountForLegacyGrant(t *testing.T) {
	app, state, _ := setupTestDockerApp(t)
	grant, err := GenerateDockerToken(state.GetDockerSecret(), "admin", "example.com", nil, time.Hour)
	require.NoError(t, err)
	account := state.GetTokenByName("admin")
	expiredAccount := *account
	expiredAt := time.Now().Add(-time.Second).UnixMilli()
	expiredAccount.ExpiresAt = &expiredAt
	require.NoError(t, state.GetDB().SaveToken(&expiredAccount))
	state.InvalidateAccountAuthCache(false, "admin")
	request := httptest.NewRequest(http.MethodGet, "/v2/", nil)
	request.Header.Set("Authorization", "Bearer "+grant)
	response, err := app.Test(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, response.StatusCode)
	require.NoError(t, response.Body.Close())
}

type unavailableRegistryIPService struct{}

func (unavailableRegistryIPService) QueryIP(context.Context, string) (*pb.IPQueryResponse, error) {
	return nil, errors.New("provider unavailable")
}

func TestRegistryLookupFailureReturnsUnavailableInsteadOfPolicyDenial(t *testing.T) {
	app, state, _ := setupTestDockerApp(t)
	createTestDockerImage(t, state, "docker-local", "secured", false)
	request := httptest.NewRequest(http.MethodGet, "/v2/token?service=example.com&scope=repository:docker-local/secured:pull", nil)
	request.SetBasicAuth("admin", "admin-secret-token")
	response, err := app.Test(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var grant TokenResponse
	require.NoError(t, json.NewDecoder(response.Body).Decode(&grant))
	require.NoError(t, response.Body.Close())
	claims, err := ValidateDockerToken(state.GetDockerSecret(), grant.Token)
	require.NoError(t, err)
	current, err := state.GetDB().GetAPITokenByID("admin", claims.APITokenID)
	require.NoError(t, err)
	current.IPPolicy = &security.IPPolicy{Enabled: true, Rules: []security.Rule{{Kind: "country", Value: "DE"}}}
	payload, err := json.MarshalOf(map[string]any{"scopes": current.Scopes, "ip_policy": current.IPPolicy})
	require.NoError(t, err)
	_, err = state.GetDB().(*database.DB).Exec("UPDATE user_api_tokens SET scopes_json = ? WHERE id = ?", string(payload), claims.APITokenID)
	require.NoError(t, err)
	state.Inner.IPQueryService = unavailableRegistryIPService{}
	for _, path := range []string{"/v2/", "/v2/docker-local/secured/tags/list"} {
		request = httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer "+grant.Token)
		response, err = app.Test(request)
		require.NoError(t, err)
		require.Equal(t, http.StatusServiceUnavailable, response.StatusCode, path)
		require.NoError(t, response.Body.Close())
	}
}
