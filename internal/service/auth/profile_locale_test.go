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
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestAccountLocaleRequiresItsBrowserSession(t *testing.T) {
	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "locale-routes.db")})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	state := core.NewAppState()
	state.Inner.DB = db
	state.Inner.Config.Store(config.DefaultConfig())
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", EncryptedSecret: "password", Permissions: []string{"base"}, Tokens: []string{"locale-api-token"}}))
	profile, err := db.GetUserProfile("alice")
	require.NoError(t, err)
	pbPayload := func(userID, language string) []byte {
		bytes, _ := proto.Marshal(&pb.UpdateUserProfileLocaleRequest{UserId: userID, Locale: language})
		return bytes
	}
	now := time.Now().UnixMilli()
	session := &core.Session{PublicID: "locale", Username: "alice", CreatedAt: now, LoginMethod: "password"}
	session.LastActive.Store(now)
	require.NoError(t, state.SaveSession(session, "locale-session"))
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	SetupAuthRoutes(app.Group("/api"), state, nil)
	request := func(method, path string, body []byte, cookie, authorization string, status int) []byte {
		t.Helper()
		var reader io.Reader
		if len(body) > 0 {
			reader = strings.NewReader(string(body))
		}
		req := httptest.NewRequest(method, path, reader)
		req.Header.Set("Content-Type", protohttp.ContentType)
		req.Header.Set("Cookie", cookie)
		req.Header.Set("Authorization", authorization)
		response, err := app.Test(req)
		require.NoError(t, err)
		data, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, status, response.StatusCode, string(data))
		if status == 200 && strings.HasSuffix(path, "/locale") {
			require.Equal(t, "no-store", response.Header.Get("Cache-Control"))
		}
		return data
	}
	const endpoint = "/api/auth/profile/locale"
	const cookie = sessionCookieName + "=locale-session"
	request("GET", endpoint, nil, "", "", 401)
	request("PUT", endpoint, pbPayload(profile.UserID, "fr-FR"), "", "Session locale-session", 401)
	request("PUT", endpoint, pbPayload(profile.UserID, "fr-FR"), "", "Bearer locale-api-token", 403)

	var res pb.UserProfileLocaleResponse
	require.NoError(t, proto.Unmarshal(request("GET", endpoint, nil, cookie, "", 200), &res))
	require.Equal(t, profile.UserID, res.UserId)
	require.Equal(t, "alice", res.Username)
	require.Equal(t, "", res.Locale)

	request("PUT", endpoint, pbPayload(profile.UserID, "invalid/value"), cookie, "", 400)
	request("PUT", endpoint, pbPayload("another-account", "fr-FR"), cookie, "", 403)

	require.NoError(t, proto.Unmarshal(request("PUT", endpoint, pbPayload(profile.UserID, "ja-JP"), cookie, "", 200), &res))
	require.Equal(t, "ja-JP", res.Locale)

	require.NoError(t, proto.Unmarshal(request("GET", endpoint, nil, cookie, "", 200), &res))
	require.Equal(t, "ja-JP", res.Locale)

	public := request("GET", "/api/users/alice/profile", nil, "", "", 200)
	require.NotContains(t, string(public), "locale")
	_, err = state.RevokeSession("locale-session")
	require.NoError(t, err)
	request("PUT", endpoint, pbPayload(profile.UserID, "fr-FR"), cookie, "", 401)
}
