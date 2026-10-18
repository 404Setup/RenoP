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
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
)

func validRequestOrigin(value string) (*url.URL, bool) {
	origin, err := url.Parse(value)
	if err != nil || origin.Host == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" || origin.Opaque != "" {
		return nil, false
	}
	if origin.Scheme != "https" && origin.Scheme != "http" {
		return nil, false
	}
	return origin, true
}

func originPort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	if strings.EqualFold(u.Scheme, "http") {
		return "80"
	}
	return ""
}

func checkCookieRequestOrigin(c fiber.Ctx, state *core.AppState) error {
	if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead || c.Method() == fiber.MethodOptions ||
		c.Cookies(sessionCookieName) == "" || c.Get(fiber.HeaderAuthorization) != "" ||
		c.Path() == "/api/auth/logout" || c.Path() == "/auth/logout" {
		return nil
	}
	deny := func() error {
		if httpx.HasUploadBody(c) {
			httpx.RejectUploadEarly(c)
		}
		c.Set("X-Renop-Error-Code", "REQUEST_ORIGIN_DENIED")
		return fiber.ErrForbidden
	}
	originValue := strings.TrimSpace(c.Get(fiber.HeaderOrigin))
	if originValue == "" {
		if c.Get("Sec-Fetch-Site") == "cross-site" {
			return deny()
		}
		return nil
	}
	origin, valid := validRequestOrigin(originValue)
	if !valid {
		return deny()
	}

	var cfg *config.Config
	if state != nil && state.Inner != nil && state.Inner.Config != nil {
		cfg = state.Inner.Config.Load()
	}

	scheme := "http"
	if isSecure(c) {
		scheme = "https"
	} else if proto := strings.ToLower(c.Protocol()); proto == "https" || proto == "http" {
		scheme = proto
	}

	host := strings.TrimSpace(c.Get(fiber.HeaderHost))
	if host == "" {
		host = string(c.Request().Header.Host())
	}
	if (cfg != nil && cfg.Server.IsTrustedProxy(c.IP())) || c.IP() == "127.0.0.1" || c.IP() == "::1" {
		forwardedHost := strings.TrimSpace(c.Get("X-Forwarded-Host"))
		if before, _, ok := strings.Cut(forwardedHost, ","); ok {
			forwardedHost = strings.TrimSpace(before)
		}
		if forwarded, valid := validRequestOrigin(scheme + "://" + forwardedHost); valid {
			host = forwarded.Host
		}
	}

	requestOrigin := scheme + "://" + host
	if expected, valid := validRequestOrigin(requestOrigin); valid {
		expectedPort := originPort(expected)
		origPort := originPort(origin)
		if strings.EqualFold(expected.Hostname(), origin.Hostname()) && expectedPort == origPort && strings.EqualFold(expected.Scheme, origin.Scheme) {
			return nil
		}
	}
	if cfg != nil && cfg.Server.IsOriginAllowed(originValue) {
		return nil
	}
	return deny()
}
