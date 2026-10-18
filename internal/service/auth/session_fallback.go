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
	"strings"

	"renop/internal/core"

	"github.com/gofiber/fiber/v3"
)

func shouldFallbackCookieSessionToGuest(c fiber.Ctx, explicitAuthHeader string) bool {
	if explicitAuthHeader != "" {
		return false
	}
	method := c.Method()
	if method != fiber.MethodGet && method != fiber.MethodHead {
		return false
	}
	path := c.Path()
	return path != "/api" && !strings.HasPrefix(path, "/api/")
}

func handleSessionAuthWithGuestFallback(
	state *core.AppState,
	c fiber.Ctx,
	explicitAuthHeader string,
	authHeader string,
) (*authResult, string, error) {
	authenticated, err := handleSessionAuth(state, authHeader, c)
	if !shouldFallbackCookieSessionToGuest(c, explicitAuthHeader) {
		return authenticated, authHeader, err
	}
	if err != nil || authenticated == nil {
		// Browser document/page requests carrying a stale or mismatched session cookie
		// must clear the cookie and continue as guest instead of rendering raw 401 text.
		setSessionCookie(c, "", -1)
		return nil, "", nil
	}
	return authenticated, authHeader, nil
}
