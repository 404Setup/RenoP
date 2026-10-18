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
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"renop/internal/core"
	"renop/pkg/id"
)

func hasClearedSessionCookie(resp *http.Response) bool {
	for _, cookie := range resp.Cookies() {
		if cookie.Name == sessionCookieName && cookie.MaxAge < 0 {
			return true
		}
	}
	return false
}

func TestHomePageCookieSessionFallsBackToGuestInsteadOfUnauthorized(t *testing.T) {
	state, db := securityTestState(t)

	app := fiber.New()
	app.Use(AuthMiddleware(state))
	app.Get("/", func(c fiber.Ctx) error {
		user := GetUser(c)
		if user == nil || user != GuestUser {
			return c.Status(http.StatusInternalServerError).SendString("expected guest")
		}
		return c.Status(http.StatusOK).SendString("home")
	})
	app.Post("/submit", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).SendString("submitted")
	})
	app.Get("/api/protected", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).SendString("api")
	})

	t.Run("idle expired cookie on GET / serves guest and clears cookie", func(t *testing.T) {
		tokenName := "expired-home-session"
		session := &core.Session{
			Username:  "alice",
			PublicID:  id.New(),
			IP:        "127.0.0.1",
			UserAgent: "browser-a",
		}
		session.LastActive.Store(time.Now().UnixMilli() - core.SessionIdleTimeoutMillis - 1000)
		require.NoError(t, state.SaveSession(session, tokenName))

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("User-Agent", "browser-a")
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tokenName})

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, hasClearedSessionCookie(resp))
	})

	t.Run("environment mismatched cookie on GET / serves guest and clears cookie", func(t *testing.T) {
		tokenName := "mismatched-home-session"
		session := &core.Session{
			Username:  "alice",
			PublicID:  id.New(),
			IP:        "127.0.0.1",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0.0.0",
		}
		session.LastActive.Store(time.Now().UnixMilli())
		require.NoError(t, state.SaveSession(session, tokenName))

		// First request binds the session environment to Chrome 130.
		seedReq := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
		seedReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0.0.0")
		seedReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tokenName})
		seedResp, err := app.Test(seedReq)
		require.NoError(t, err)
		require.NoError(t, seedResp.Body.Close())
		require.Equal(t, http.StatusOK, seedResp.StatusCode)

		// Subsequent homepage visit from a mismatched browser environment must not return 401.
		homeReq := httptest.NewRequest(http.MethodGet, "/", nil)
		homeReq.Header.Set("User-Agent", "curl/8.5.0")
		homeReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tokenName})

		homeResp, err := app.Test(homeReq)
		require.NoError(t, err)
		defer homeResp.Body.Close()

		require.Equal(t, http.StatusOK, homeResp.StatusCode)
		require.True(t, hasClearedSessionCookie(homeResp))
	})

	t.Run("missing user token for cookie session on GET / serves guest and clears cookie", func(t *testing.T) {
		tokenName := "orphan-home-session"
		session := &core.Session{
			Username:  "nonexistent-user",
			PublicID:  id.New(),
			IP:        "127.0.0.1",
			UserAgent: "browser-orphan",
		}
		session.LastActive.Store(time.Now().UnixMilli())
		require.NoError(t, state.SaveSession(session, tokenName))

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("User-Agent", "browser-orphan")
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tokenName})

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.True(t, hasClearedSessionCookie(resp))
	})

	t.Run("api routes and non-GET requests and explicit Authorization still reject invalid sessions", func(t *testing.T) {
		tokenName := "expired-api-session"
		session := &core.Session{
			Username:  "alice",
			PublicID:  id.New(),
			IP:        "127.0.0.1",
			UserAgent: "browser-api",
		}
		session.LastActive.Store(time.Now().UnixMilli() - core.SessionIdleTimeoutMillis - 1000)
		require.NoError(t, state.SaveSession(session, tokenName))

		apiReq := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
		apiReq.Header.Set("User-Agent", "browser-api")
		apiReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tokenName})
		apiResp, err := app.Test(apiReq)
		require.NoError(t, err)
		require.NoError(t, apiResp.Body.Close())
		require.Equal(t, http.StatusUnauthorized, apiResp.StatusCode)

		// Re-seed idle-expired session for POST & explicit header checks.
		require.NoError(t, db.SaveSession(&core.Session{
			Username:  "alice",
			PublicID:  id.New(),
			IP:        "127.0.0.1",
			UserAgent: "browser-api",
		}, tokenName+"-2"))
		expired2 := state.GetSession(tokenName + "-2")
		if expired2 == nil {
			expired2 = &core.Session{
				Username:  "alice",
				PublicID:  id.New(),
				IP:        "127.0.0.1",
				UserAgent: "browser-api",
			}
		}
		expired2.LastActive.Store(time.Now().UnixMilli() - core.SessionIdleTimeoutMillis - 1000)
		require.NoError(t, state.SaveSession(expired2, tokenName+"-2"))

		postReq := httptest.NewRequest(http.MethodPost, "/submit", nil)
		postReq.Header.Set("User-Agent", "browser-api")
		postReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tokenName + "-2"})
		postResp, err := app.Test(postReq)
		require.NoError(t, err)
		require.NoError(t, postResp.Body.Close())
		require.Equal(t, http.StatusUnauthorized, postResp.StatusCode)

		require.NoError(t, state.SaveSession(expired2, tokenName+"-3"))
		explicitReq := httptest.NewRequest(http.MethodGet, "/", nil)
		explicitReq.Header.Set("User-Agent", "browser-api")
		explicitReq.Header.Set(fiber.HeaderAuthorization, "Session "+tokenName+"-3")
		explicitResp, err := app.Test(explicitReq)
		require.NoError(t, err)
		require.NoError(t, explicitResp.Body.Close())
		require.Equal(t, http.StatusUnauthorized, explicitResp.StatusCode)
	})
}
