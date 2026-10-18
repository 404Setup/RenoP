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

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

func TestCookieMutationRejectsForeignOriginBeforeHandling(t *testing.T) {
	state, _ := securityTestState(t)
	configuration := state.Inner.Config.Load().DeepCopy()
	configuration.Server.Domains = []string{"renop.example"}
	state.Inner.Config.Store(configuration)
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	called := 0
	app.Post("/api/auth/profile", func(c fiber.Ctx) error {
		called++
		return c.SendStatus(http.StatusNoContent)
	})
	for _, origin := range []string{"https://evil.example", "null", "https://renop.example@evil.example", "https://renop.example/path"} {
		request := httptest.NewRequest(http.MethodPost, "https://renop.example/api/auth/profile", nil)
		request.Header.Set("Origin", origin)
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "untrusted-cookie"})
		response, err := app.Test(request)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusForbidden, response.StatusCode, origin)
	}
	require.Zero(t, called)
}

func TestLogoutAllowsAnyOrigin(t *testing.T) {
	state, _ := securityTestState(t)
	configuration := state.Inner.Config.Load().DeepCopy()
	configuration.Server.Domains = []string{"renop.example"}
	state.Inner.Config.Store(configuration)
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	called := 0
	app.Post("/api/auth/logout", func(c fiber.Ctx) error {
		called++
		return c.SendStatus(http.StatusNoContent)
	})
	for _, origin := range []string{"https://evil.example", "null", "https://foreign.domain"} {
		request := httptest.NewRequest(http.MethodPost, "https://renop.example/api/auth/logout", nil)
		request.Header.Set("Origin", origin)
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "untrusted-cookie"})
		response, err := app.Test(request)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusNoContent, response.StatusCode, origin)
	}
	require.Equal(t, 3, called)
}

func TestCookieMutationAllowsSameOriginAndConfiguredUI(t *testing.T) {
	state, _ := securityTestState(t)
	configuration := state.Inner.Config.Load().DeepCopy()
	configuration.Server.CorsOrigins = []string{"https://ui.example"}
	state.Inner.Config.Store(configuration)
	for _, origin := range []string{"", "http://localhost", "https://ui.example"} {
		app := fiber.New()
		app.Use(AuthMiddleware(state))
		app.Post("/api/auth/profile", func(c fiber.Ctx) error { return c.SendStatus(http.StatusNoContent) })
		request := httptest.NewRequest(http.MethodPost, "http://localhost/api/auth/profile", nil)
		request.Header.Set("Origin", origin)
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "untrusted-cookie"})
		response, err := app.Test(request)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusNoContent, response.StatusCode, origin)
	}
}
