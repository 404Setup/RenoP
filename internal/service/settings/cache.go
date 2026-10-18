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

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"
	"renop/pkg/cache"

	"github.com/404Setup/RenoP/pkg/pb"
)

func cacheSettingsError(c fiber.Ctx, status int, code string) error {
	c.Set("X-Renop-Error-Code", code)
	return c.Status(status).SendString(code)
}

func readCacheSettings(c fiber.Ctx, state *core.AppState) (config.CacheConfig, error) {
	if len(c.Body()) > 8192 {
		return cache.Config{}, fiber.ErrRequestEntityTooLarge
	}
	var request pb.CacheSettings
	if err := protohttp.ReadLimit(c, &request, 8192); err != nil {
		return cache.Config{}, fiber.ErrBadRequest
	}
	next := cache.Config{
		Mode:      request.Mode,
		Address:   request.Address,
		Username:  request.Username,
		Password:  request.Password,
		Database:  int(request.Database),
		TLS:       request.Tls,
		TimeoutMS: int(request.TimeoutMs),
	}
	if next.Password == "" && !request.ClearPassword {
		next.Password = state.Inner.Config.Load().Cache.Password
	}
	next.Normalize()
	if err := next.Validate(); err != nil {
		return cache.Config{}, fiber.ErrBadRequest
	}
	return next, nil
}

func getCacheSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromCacheSettings(state.Inner.Config.Load().Cache))
}

func putCacheSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	state.Inner.ConfigWriteLock.Lock()
	defer state.Inner.ConfigWriteLock.Unlock()
	nextCache, err := readCacheSettings(c, state)
	if err != nil {
		if errors.Is(err, fiber.ErrBadRequest) {
			return cacheSettingsError(c, 400, "cache_settings_invalid")
		}
		return err
	}
	next := state.Inner.Config.Load().DeepCopy()
	next.Cache = nextCache
	if err := persistConfigSnapshot(next); err != nil {
		return cacheSettingsError(c, 500, "cache_settings_save_failed")
	}
	state.Inner.Config.Store(next)
	username, operator, method, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{Username: username, Operator: operator, AuthMethod: method,
		SessionID: sessionID, IP: ip, Action: audit.ActionSettingsUpdate, Details: "Updated cache settings"})
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromCacheSettings(nextCache))
}

func testCacheSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	var testReq pb.TestCacheSettingsRequest
	if err := protohttp.ReadLimit(c, &testReq, 4096); err != nil {
		return cacheSettingsError(c, 400, "cache_settings_invalid")
	}
	cfg := cache.Config{
		Mode:      testReq.Mode,
		Address:   testReq.Address,
		Username:  testReq.Username,
		Password:  testReq.Password,
		Database:  int(testReq.Database),
		TLS:       testReq.Tls,
		TimeoutMS: int(testReq.TimeoutMs),
	}
	if cfg.Password == "" {
		cfg.Password = state.Inner.Config.Load().Cache.Password
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return cacheSettingsError(c, 400, "cache_settings_invalid")
	}
	remote, err := cache.Open(cfg)
	if err != nil {
		return cacheSettingsError(c, 502, "cache_connection_failed")
	}
	if err := remote.Close(); err != nil {
		return cacheSettingsError(c, 502, "cache_connection_failed")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, &pb.TestCacheSettingsResponse{Ok: true})
}
