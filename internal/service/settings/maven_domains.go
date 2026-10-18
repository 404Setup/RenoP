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
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"

	"github.com/404Setup/RenoP/pkg/pb"
)

func getMavenDomainSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromMavenDomainConfig(state.Inner.Config.Load().MavenDomains))
}

func putMavenDomainSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	var request pb.MavenDomainConfig
	if err := protohttp.ReadLimit(c, &request, 2048); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Maven domain release period")
	}
	cfg := pbconv.ToMavenDomainConfig(&request)
	if cfg.Validate() != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Maven domain release period")
	}
	state.Inner.ConfigWriteLock.Lock()
	next := state.Inner.Config.Load().DeepCopy()
	next.MavenDomains = cfg
	err := persistConfigSnapshot(next)
	if err == nil {
		state.Inner.Config.Store(next)
	}
	state.Inner.ConfigWriteLock.Unlock()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to save Maven domain settings")
	}
	username, operator, method, session, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{Username: username, Operator: operator, AuthMethod: method, SessionID: session, IP: ip,
		Action: audit.ActionSettingsUpdate, Details: "Updated publishing domain reservation period", CreatedAt: time.Now().UnixMilli()})
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromMavenDomainConfig(next.MavenDomains))
}
