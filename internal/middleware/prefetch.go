/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

// IsPrefetch determines if the current request was triggered by Cloudflare Prefetch or browser prefetch.
func IsPrefetch(c fiber.Ctx) bool {
	return strings.EqualFold(c.Get("Purpose"), "prefetch") ||
		strings.EqualFold(c.Get("Sec-Purpose"), "prefetch") ||
		strings.EqualFold(c.Get("X-Purpose"), "preview") ||
		c.Get("cf-prefetch") == "1"
}

// CloudflarePrefetchMiddleware ensures prefetch requests are safe, read-only, and edge-cache aware.
func CloudflarePrefetchMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if IsPrefetch(c) {
			// Disallow any state-mutating requests via prefetch
			method := c.Method()
			if method != fiber.MethodGet && method != fiber.MethodHead && method != fiber.MethodOptions {
				return c.Status(fiber.StatusBadRequest).SendString("Mutating requests are not permitted via prefetch")
			}
			c.Set("Vary", "Purpose, Sec-Purpose, cf-prefetch")
		}
		return c.Next()
	}
}
