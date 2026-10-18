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

	"renop/internal/config"
	"renop/internal/core"
)

func TestWebAuthnRejectsUnconfiguredBrowserOrigin(t *testing.T) {
	state := core.NewAppState()
	configuration := config.DefaultConfig()
	configuration.Server.Domains = []string{"renop.example"}
	configuration.Server.CorsOrigins = []string{}
	state.Inner.Config.Store(configuration)
	for _, origin := range []string{"https://evil.example", "null", "https://renop.example@evil.example", "https://renop.example/path"} {
		app := fiber.New()
		app.Get("/probe", func(context fiber.Ctx) error {
			_, err := getWebAuthnEngine(context, state)
			if err != nil {
				return context.SendStatus(http.StatusForbidden)
			}
			return context.SendStatus(http.StatusNoContent)
		})
		request := httptest.NewRequest(http.MethodGet, "http://localhost/probe", nil)
		request.Header.Set("Origin", origin)
		response, err := app.Test(request)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusForbidden, response.StatusCode, origin)
	}
}

func TestWebAuthnDoesNotTrustForwardedHostWithoutTrustedProxy(t *testing.T) {
	state := core.NewAppState()
	state.Inner.Config.Store(config.DefaultConfig())
	app := fiber.New()
	app.Get("/probe", func(context fiber.Ctx) error {
		engine, err := getWebAuthnEngine(context, state)
		if err != nil {
			return err
		}
		return context.SendString(engine.Config.RPID)
	})
	request := httptest.NewRequest(http.MethodGet, "http://localhost/probe", nil)
	request.Header.Set("X-Forwarded-Host", "evil.example")
	response, err := app.Test(request)
	require.NoError(t, err)
	defer response.Body.Close()
	body := make([]byte, 64)
	count, _ := response.Body.Read(body)
	require.Equal(t, "localhost", string(body[:count]))
}

func TestWebAuthnAcceptsConfiguredOriginAndTrustedForwarding(t *testing.T) {
	for _, forwarded := range []bool{false, true} {
		state := core.NewAppState()
		configuration := config.DefaultConfig()
		configuration.Server.CorsOrigins = []string{"https://ui.example"}
		configuration.Server.TrustedProxies = []string{"0.0.0.0/0"}
		configuration.Server.ParseTrustedProxies()
		state.Inner.Config.Store(configuration)
		app := fiber.New()
		app.Get("/probe", func(context fiber.Ctx) error {
			engine, err := getWebAuthnEngine(context, state)
			if err != nil {
				return err
			}
			expected := "ui.example"
			if forwarded {
				expected = "proxy.example"
			}
			if engine.Config.RPID != expected {
				return context.SendStatus(http.StatusBadRequest)
			}
			return context.SendStatus(http.StatusNoContent)
		})
		request := httptest.NewRequest(http.MethodGet, "http://localhost/probe", nil)
		if forwarded {
			request.Header.Set("X-Forwarded-Host", "proxy.example, internal.example")
		} else {
			request.Header.Set("Origin", "https://ui.example")
		}
		response, err := app.Test(request)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusNoContent, response.StatusCode)
	}
}
