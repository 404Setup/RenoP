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
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/gofiber/fiber/v3"
)

func getRegistrationSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.RegistrationConfigMessage(state.Inner.Config.Load().Registration))
}

func putRegistrationSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	var msg pb.RegistrationConfig
	if err := protohttp.Read(c, &msg); err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) {
			return err
		}
		return cacheSettingsError(c, 400, "registration_settings_invalid")
	}
	request := pbconv.RegistrationConfigFromMessage(&msg)
	if request.Validate() != nil {
		return cacheSettingsError(c, 400, "registration_settings_invalid")
	}
	state.Inner.ConfigWriteLock.Lock()
	defer state.Inner.ConfigWriteLock.Unlock()
	next := state.Inner.Config.Load().DeepCopy()
	if msg.ClearDefaultPermissions {
		request.DefaultPermissions = []string{}
	} else if len(request.DefaultPermissions) == 0 {
		request.DefaultPermissions = next.Registration.Permissions()
	}
	next.Registration = request
	if err := persistConfigSnapshot(next); err != nil {
		return cacheSettingsError(c, 500, "registration_settings_save_failed")
	}
	state.Inner.Config.Store(next)
	username, operator, method, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{Username: username, Operator: operator, AuthMethod: method,
		SessionID: sessionID, IP: ip, Action: audit.ActionSettingsUpdate, Details: "Updated registration settings"})
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.RegistrationConfigMessage(request))
}
