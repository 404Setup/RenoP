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
	"math"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"

	renopPb "github.com/404Setup/RenoP/pkg/pb"
)

func getTrafficLimitSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	cfg := state.Inner.Config.Load().TrafficLimit
	msg := &renopPb.TrafficLimitConfig{
		Unauthenticated: &renopPb.TrafficTierConfig{
			HourlyLimitMb:     cfg.Unauthenticated.HourlyLimitMB,
			DailyLimitMb:      cfg.Unauthenticated.DailyLimitMB,
			MonthlyLimitMb:    cfg.Unauthenticated.MonthlyLimitMB,
			HourlyEnabled:     cfg.Unauthenticated.HourlyEnabled,
			DailyEnabled:      cfg.Unauthenticated.DailyEnabled,
			MonthlyEnabled:    cfg.Unauthenticated.MonthlyEnabled,
			RecoveryAmountMb:  cfg.Unauthenticated.RecoveryAmountMB,
			RecoveryIntervalS: cfg.Unauthenticated.RecoveryIntervalS,
		},
		Authenticated: &renopPb.TrafficTierConfig{
			HourlyLimitMb:     cfg.Authenticated.HourlyLimitMB,
			DailyLimitMb:      cfg.Authenticated.DailyLimitMB,
			MonthlyLimitMb:    cfg.Authenticated.MonthlyLimitMB,
			HourlyEnabled:     cfg.Authenticated.HourlyEnabled,
			DailyEnabled:      cfg.Authenticated.DailyEnabled,
			MonthlyEnabled:    cfg.Authenticated.MonthlyEnabled,
			RecoveryAmountMb:  cfg.Authenticated.RecoveryAmountMB,
			RecoveryIntervalS: cfg.Authenticated.RecoveryIntervalS,
		},
		MultiThreadMultiplier: cfg.MultiThreadMultiplier,
		StreamTimeoutSeconds:  cfg.StreamTimeoutSeconds,
		Enhanced:              &renopPb.EnhancedTrafficConfig{Enabled: cfg.Enhanced.Enabled, AnonymousPercent: cfg.Enhanced.AnonymousPercent, Ipv4Slash24: cfg.Enhanced.IPv4Slash24, Ipv4Slash23: cfg.Enhanced.IPv4Slash23, Ipv4Slash16: cfg.Enhanced.IPv4Slash16},
	}

	return protohttp.Write(c, msg)
}

func putTrafficLimitSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	if len(c.Body()) > 4096 {
		return c.SendStatus(fiber.StatusRequestEntityTooLarge)
	}

	var newConfig config.TrafficLimitConfig
	{
		var protoReq renopPb.TrafficLimitConfig
		if err := protohttp.Read(c, &protoReq); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid traffic limit settings")
		}
		if protoReq.Unauthenticated != nil {
			newConfig.Unauthenticated = config.TrafficQuotaTier{
				HourlyLimitMB:     protoReq.Unauthenticated.HourlyLimitMb,
				DailyLimitMB:      protoReq.Unauthenticated.DailyLimitMb,
				MonthlyLimitMB:    protoReq.Unauthenticated.MonthlyLimitMb,
				HourlyEnabled:     protoReq.Unauthenticated.HourlyEnabled,
				DailyEnabled:      protoReq.Unauthenticated.DailyEnabled,
				MonthlyEnabled:    protoReq.Unauthenticated.MonthlyEnabled,
				RecoveryAmountMB:  protoReq.Unauthenticated.RecoveryAmountMb,
				RecoveryIntervalS: protoReq.Unauthenticated.RecoveryIntervalS,
			}
		}
		if protoReq.Authenticated != nil {
			newConfig.Authenticated = config.TrafficQuotaTier{
				HourlyLimitMB:     protoReq.Authenticated.HourlyLimitMb,
				DailyLimitMB:      protoReq.Authenticated.DailyLimitMb,
				MonthlyLimitMB:    protoReq.Authenticated.MonthlyLimitMb,
				HourlyEnabled:     protoReq.Authenticated.HourlyEnabled,
				DailyEnabled:      protoReq.Authenticated.DailyEnabled,
				MonthlyEnabled:    protoReq.Authenticated.MonthlyEnabled,
				RecoveryAmountMB:  protoReq.Authenticated.RecoveryAmountMb,
				RecoveryIntervalS: protoReq.Authenticated.RecoveryIntervalS,
			}
		}
		newConfig.MultiThreadMultiplier = protoReq.MultiThreadMultiplier
		newConfig.StreamTimeoutSeconds = protoReq.StreamTimeoutSeconds
		if newConfig.StreamTimeoutSeconds == 0 {
			newConfig.StreamTimeoutSeconds = 30
		}
		newConfig.Enhanced = config.DefaultEnhancedTrafficConfig()
		if enhanced := protoReq.Enhanced; enhanced != nil {
			newConfig.Enhanced = config.EnhancedTrafficConfig{Enabled: enhanced.Enabled, AnonymousPercent: enhanced.AnonymousPercent, IPv4Slash24: enhanced.Ipv4Slash24, IPv4Slash23: enhanced.Ipv4Slash23, IPv4Slash16: enhanced.Ipv4Slash16}
		}
	}
	if !validTrafficLimit(newConfig) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid traffic limit settings")
	}

	state.Inner.ConfigWriteLock.Lock()
	current := state.Inner.Config.Load()
	if current.IPDatabase.Mode == "disabled" || current.IPDatabase.Mode == "" || (newConfig.Authenticated.IsUnlimited() && newConfig.Unauthenticated.IsUnlimited()) {
		newConfig.Enhanced.Enabled = false
	}
	next := current.DeepCopy()
	next.TrafficLimit = newConfig
	err := persistConfigSnapshot(next)
	if err == nil {
		state.Inner.Config.Store(next)
	}
	state.Inner.ConfigWriteLock.Unlock()

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to save traffic limit settings")
	}

	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: audit.ActionSettingsUpdate,
		Details: "Updated global traffic limits", AuthMethod: authMethod, SessionID: sessionID, IP: ip,
		CreatedAt: time.Now().UnixMilli(),
	})

	c.Set(fiber.HeaderCacheControl, "no-store")
	return getTrafficLimitSettings(c, state)
}

func validTrafficLimit(cfg config.TrafficLimitConfig) bool {
	if cfg.StreamTimeoutSeconds < 0 || cfg.StreamTimeoutSeconds > 86400 {
		return false
	}
	if cfg.Enhanced.AnonymousPercent > 100 {
		return false
	}
	if cfg.Enhanced.Enabled && (cfg.Enhanced.AnonymousPercent == 0 || cfg.Enhanced.IPv4Slash24 == 0 || cfg.Enhanced.IPv4Slash23 == 0 || cfg.Enhanced.IPv4Slash16 == 0) {
		return false
	}
	if math.IsNaN(cfg.MultiThreadMultiplier) || math.IsInf(cfg.MultiThreadMultiplier, 0) || cfg.MultiThreadMultiplier < 1 || cfg.MultiThreadMultiplier > 100 {
		return false
	}
	for _, tier := range []config.TrafficQuotaTier{cfg.Unauthenticated, cfg.Authenticated} {
		for _, amount := range []float64{tier.HourlyLimitMB, tier.DailyLimitMB, tier.MonthlyLimitMB, tier.RecoveryAmountMB} {
			if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 || amount >= float64(math.MaxInt64)/(1024*1024) {
				return false
			}
		}
		if tier.RecoveryIntervalS < 0 || tier.RecoveryIntervalS > math.MaxInt64/1000 {
			return false
		}
	}
	return true
}
