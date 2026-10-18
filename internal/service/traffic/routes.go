/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package traffic

import (
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/auth"

	renopPb "github.com/404Setup/RenoP/pkg/pb"
)

func writeTrafficStatus(c fiber.Ctx, status *renopPb.TrafficQuotaStatus) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, status)
}

func isManagerUser(user *config.User) bool {
	if user == nil {
		return false
	}
	return user.IsManager()
}

func getOwnOrIPQuota(c fiber.Ctx, state *core.AppState) error {
	tm := GetManager(state)
	subject, _ := tm.ExtractSubject(c)
	status := tm.GetStatus(subject)
	return writeTrafficStatus(c, status)
}

func getUserQuota(c fiber.Ctx, state *core.AppState) error {
	targetUsername := strings.ToLower(strings.TrimSpace(c.Params("username")))
	if targetUsername == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid username")
	}

	caller := auth.GetUser(c)
	isSelf := caller != nil && strings.EqualFold(caller.Username, targetUsername)
	if !isSelf && !isManagerUser(caller) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	tm := GetManager(state)
	status := tm.GetStatus("user:" + targetUsername)
	return writeTrafficStatus(c, status)
}

func putUserQuota(c fiber.Ctx, state *core.AppState) error {
	caller := auth.GetUser(c)
	if !isManagerUser(caller) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	targetUsername := strings.ToLower(strings.TrimSpace(c.Params("username")))
	if targetUsername == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid username")
	}

	var req renopPb.TrafficQuotaUserOverrideRequest
	if err := protohttp.Read(c, &req); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request payload")
	}

	tm := GetManager(state)
	if err := tm.SetUserOverride(targetUsername, &req); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to save user quota override")
	}

	status := tm.GetStatus("user:" + targetUsername)
	return writeTrafficStatus(c, status)
}

func getIPQuota(c fiber.Ctx, state *core.AppState) error {
	caller := auth.GetUser(c)
	if !isManagerUser(caller) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	targetIP := strings.TrimSpace(c.Params("ip"))
	if targetIP == "" {
		cfg := state.Inner.Config.Load()
		targetIP = httpx.ExtractIP(c, &cfg.Server)
	}

	tm := GetManager(state)
	status := tm.GetStatus("ip:" + targetIP)
	return writeTrafficStatus(c, status)
}

// SetupRoutes registers /api/traffic-quota endpoints.
func SetupRoutes(router fiber.Router, state *core.AppState) {
	group := router.Group("/traffic-quota")
	group.Get("/logs", auth.RequireManager, func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if !isManagerUser(auth.GetUser(c)) {
			return fiber.ErrForbidden
		}
		if cardUser(c) == "" {
			return fiber.ErrForbidden
		}
		manager := GetManager(state)
		if manager.store() == nil {
			return fiber.ErrServiceUnavailable
		}
		cursor := c.Query("cursor")
		if len(cursor) > 64 {
			return fiber.ErrBadRequest
		}
		records, err := manager.store().ListTrafficLogs(cursor, 100, time.Now().Add(-logRetention).UnixMilli())
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		result := &renopPb.TrafficLogList{}
		for _, record := range records {
			entry := &renopPb.TrafficDeductionLog{}
			if err := proto.Unmarshal(record.Payload, entry); err != nil {
				return err
			}
			result.Logs = append(result.Logs, entry)
		}
		if len(records) == 100 {
			result.NextCursor = records[len(records)-1].ID
		}
		return protohttp.Write(c, result)
	})
	group.Get("/cards", func(c fiber.Ctx) error { return listResetCards(c, GetManager(state)) })
	group.Post("/cards", func(c fiber.Ctx) error { return createResetCards(c, GetManager(state)) })
	group.Post("/cards/claim", func(c fiber.Ctx) error { return claimResetCard(c, GetManager(state)) })
	group.Post("/cards/:card/use", func(c fiber.Ctx) error { return useResetCard(c, GetManager(state)) })
	group.Delete("/cards/:card", auth.RequireManager, func(c fiber.Ctx) error { return revokeResetCard(c, GetManager(state)) })
	group.Post("/cards/:card/regenerate-key", auth.RequireManager, func(c fiber.Ctx) error { return regenerateResetCardKey(c, GetManager(state)) })
	group.Post("/cards/:card/assign", auth.RequireManager, func(c fiber.Ctx) error { return assignResetCard(c, GetManager(state)) })
	// Public / no auth required: returns IP quota if guest, or user quota if authenticated
	group.Get("", func(c fiber.Ctx) error { return getOwnOrIPQuota(c, state) })
	group.Get("/users/:username", func(c fiber.Ctx) error { return getUserQuota(c, state) })
	group.Put("/users/:username", func(c fiber.Ctx) error { return putUserQuota(c, state) })
	group.Get("/ips/:ip", func(c fiber.Ctx) error { return getIPQuota(c, state) })
}
