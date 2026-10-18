/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package settings

import (
	"crypto/rand"
	"net/url"
	"strings"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/gofiber/fiber/v3"
)

func setupOAuthServerSettings(router fiber.Router, state *core.AppState) {
	router.Get("/oauth-server", func(c fiber.Ctx) error { return oauthServerSettings(c, state) })
	router.Put("/oauth-server", func(c fiber.Ctx) error { return oauthServerSettings(c, state) })
	router.Post("/oauth-server", func(c fiber.Ctx) error { return oauthServerSettings(c, state) })
}

func oauthServerSettings(c fiber.Ctx, state *core.AppState) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	if _, err := auth.RequireBrowserSession(c); err != nil {
		return err
	}
	if !isManager(c) {
		return fiber.ErrForbidden
	}
	if c.Method() == fiber.MethodPut || c.Method() == fiber.MethodPost {
		var request pb.OAuthServerSettings
		if err := protohttp.ReadLimit(c, &request, 4096); err != nil {
			return err
		}
		issuer := strings.TrimRight(strings.TrimSpace(request.Issuer), "/")
		if issuer == "" && request.Enabled {
			base := strings.TrimRight(c.BaseURL(), "/")
			if config.ValidOAuthServerURL(base, true) {
				issuer = base
			}
		}
		parsed, err := url.Parse(issuer)
		if (issuer != "" || request.Enabled) && (!config.ValidOAuthServerURL(issuer, true) || err != nil || parsed.Path != "" || parsed.RawQuery != "") {
			return fiber.ErrBadRequest
		}
		state.Inner.ConfigWriteLock.Lock()
		next := state.Inner.Config.Load().DeepCopy()
		current := next.Server.OAuthServer
		if current.Enabled != request.Enabled || current.Issuer != issuer || current.Generation == "" {
			current.Generation = id.New()
		}
		if current.SubjectKey == "" {
			current.SubjectKey = rand.Text() + rand.Text()
		}
		current.Enabled, current.Issuer = request.Enabled, issuer
		next.Server.OAuthServer = current
		err = persistConfigSnapshot(next)
		if err == nil {
			state.Inner.Config.Store(next)
		}
		state.Inner.ConfigWriteLock.Unlock()
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		username, operator, method, session, ip := audit.ExtractAuthDetails(c, state)
		audit.Log(state, &core.AuditLogEntry{Username: username, Operator: operator, Action: audit.ActionSettingsUpdate, Details: "Updated OAuth authorization server settings", AuthMethod: method, SessionID: session, IP: ip})
	}
	current := state.Inner.Config.Load().Server.OAuthServer
	return protohttp.Write(c, &pb.OAuthServerSettings{Enabled: current.Enabled, Issuer: current.Issuer})
}
