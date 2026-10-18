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

	"renop/internal/config"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
)

func controlBodyLimit(c fiber.Ctx) int64 {
	if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead || c.Method() == fiber.MethodOptions {
		return 0
	}
	path := strings.TrimSuffix(strings.ToLower(c.Path()), "/")
	if !isAPIPath(path) {
		return 0
	}
	if c.Method() == fiber.MethodPost && (path == "/api/updater/upload" || path == "/api/settings/ip-database/mmdb") ||
		c.Method() == fiber.MethodPut && path == "/api/auth/profile/avatar" {
		return 0
	}
	if c.Method() == fiber.MethodPut {
		if suffix, matched := strings.CutPrefix(path, "/api/upload/chunked/"); matched && strings.Count(suffix, "/") == 1 {
			return 0
		}
	}
	if path == "/api/settings/legal" {
		return 16*config.MaxLegalDocumentBytes + 1024
	}
	if path == "/api/auth/profile/security/verify" {
		return 2 << 20
	}
	if strings.HasPrefix(path, "/api/settings/domain/") {
		return protohttp.MaxRequestBodySize + 3*config.MaxLegalDocumentBytes
	}
	return protohttp.MaxRequestBodySize
}

// ControlBodyMiddleware bounds management bodies before handlers can buffer them.
func ControlBodyMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if limit := controlBodyLimit(c); limit > 0 {
			if _, err := httpx.ReadRequestBodyLimited(c, limit); err != nil {
				httpx.RejectUploadEarly(c)
				return err
			}
		}
		return c.Next()
	}
}
