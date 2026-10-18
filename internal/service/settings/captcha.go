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
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"

	"github.com/404Setup/RenoP/pkg/pb"
)

func getCaptchaSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return fiber.ErrForbidden
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromCaptchaSettings(state.Inner.Config.Load().Captcha))
}

func putCaptchaSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return fiber.ErrForbidden
	}
	var request pb.CaptchaSettings
	if err := protohttp.ReadLimit(c, &request, 16<<10); err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) {
			return err
		}
		c.Set("X-Renop-Error-Code", "captcha_settings_invalid")
		return c.Status(400).SendString("Invalid CAPTCHA settings")
	}
	state.Inner.ConfigWriteLock.Lock()
	defer state.Inner.ConfigWriteLock.Unlock()
	current := state.Inner.Config.Load()
	nextCaptcha := config.DefaultCaptchaConfig()
	nextCaptcha.Provider = strings.TrimSpace(request.Provider)
	nextCaptcha.SiteKey = strings.TrimSpace(request.SiteKey)
	nextCaptcha.SecretKey = strings.TrimSpace(request.SecretKey)
	nextCaptcha.MinScore = request.MinScore
	if request.Scopes != nil {
		nextCaptcha.Scopes = pbconv.ToCaptchaScopes(request.Scopes)
	}
	nextCaptcha.FriendlyRegion = strings.TrimSpace(request.FriendlyRegion)

	if request.ClearSecret {
		nextCaptcha.SecretKey = ""
	} else if nextCaptcha.SecretKey == "" &&
		nextCaptcha.Provider == current.Captcha.Provider && nextCaptcha.SiteKey == current.Captcha.SiteKey {
		nextCaptcha.SecretKey = current.Captcha.SecretKey
	}
	if nextCaptcha.Normalize() != nil {
		c.Set("X-Renop-Error-Code", "captcha_settings_invalid")
		return c.Status(400).SendString("Invalid CAPTCHA settings")
	}
	next := current.DeepCopy()
	next.Captcha = nextCaptcha.DeepCopy()
	if persistConfigSnapshot(next) != nil {
		c.Set("X-Renop-Error-Code", "captcha_settings_save_failed")
		return c.Status(500).SendString("Failed to save CAPTCHA settings")
	}
	state.Inner.Config.Store(next)
	username, operator, method, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{Username: username, Operator: operator, AuthMethod: method,
		SessionID: sessionID, IP: ip, Action: audit.ActionSettingsUpdate, Details: "Updated CAPTCHA settings"})
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromCaptchaSettings(next.Captcha))
}
