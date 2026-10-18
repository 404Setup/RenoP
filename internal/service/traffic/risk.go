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
	"context"
	"net/netip"
	"strings"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"
)

type ipInformationService interface {
	QueryIP(context.Context, string) (*pb.IPQueryResponse, error)
}

const riskDay = int64(24 * time.Hour / time.Millisecond)

func advanceRisk(state *pb.TrafficSubjectState, risky bool, now int64) {
	if state.ActivePenalties == 0 && state.ObservationUntil != 0 && now >= state.ObservationUntil {
		state.PenaltyFactors = nil
		state.FlaggedAt, state.CleanStartedAt, state.ObservationUntil = 0, 0, 0
	}
	if risky {
		if state.CleanStartedAt != 0 && (state.ActivePenalties > 0 || now < state.ObservationUntil) {
			state.ActivePenalties = uint32(len(state.PenaltyFactors))
			if len(state.PenaltyFactors) < 3 {
				state.PenaltyFactors = append(state.PenaltyFactors, 30)
				state.ActivePenalties++
			}
		}
		state.CleanStartedAt, state.ObservationUntil = 0, 0
		if state.RiskStartedAt == 0 {
			state.RiskStartedAt = now
		}
		if len(state.PenaltyFactors) == 0 && now-state.RiskStartedAt >= 7*riskDay {
			state.PenaltyFactors = []uint32{60}
			state.ActivePenalties = 1
			state.FlaggedAt = now
		} else if state.FlaggedAt != 0 && len(state.PenaltyFactors) < 3 && now-state.FlaggedAt >= 31*riskDay {
			secondPenalty := false
			for _, factor := range state.PenaltyFactors {
				secondPenalty = secondPenalty || factor == 50
			}
			if !secondPenalty {
				state.PenaltyFactors = append(state.PenaltyFactors, 50)
				state.ActivePenalties = uint32(len(state.PenaltyFactors))
			}
		}
		return
	}
	state.RiskStartedAt = 0
	if len(state.PenaltyFactors) == 0 {
		return
	}
	if state.ActivePenalties == 0 {
		if state.ObservationUntil != 0 && now >= state.ObservationUntil {
			state.PenaltyFactors = nil
			state.FlaggedAt, state.CleanStartedAt, state.ObservationUntil = 0, 0, 0
		}
		return
	}
	if state.CleanStartedAt == 0 {
		state.CleanStartedAt = now
		return
	}
	if now-state.CleanStartedAt >= 18*riskDay {
		state.ActivePenalties--
		state.CleanStartedAt = now
		if state.ActivePenalties == 0 {
			state.ObservationUntil = now + 14*riskDay
		}
	}
}

func sharedHostingNetwork(ipString, networkString string, cfg config.EnhancedTrafficConfig) (string, int64) {
	address, err := netip.ParseAddr(ipString)
	if err != nil {
		return "", 0
	}
	network, err := netip.ParsePrefix(networkString)
	if err != nil || !network.Contains(address) {
		return "", 0
	}
	var multiplier int64
	if address.Is4() {
		switch network.Bits() {
		case 24:
			multiplier = int64(cfg.IPv4Slash24)
		case 23:
			multiplier = int64(cfg.IPv4Slash23)
		case 16:
			multiplier = int64(cfg.IPv4Slash16)
		}
	} else {
		switch network.Bits() {
		case 64:
			multiplier = 2
		case 56:
			multiplier = 28
		case 48:
			multiplier = 48
		case 32:
			multiplier = 300
		}
	}
	if multiplier == 0 {
		return "", 0
	}
	return "network:" + network.Masked().String(), multiplier
}

func decodeSubjectState(payload []byte) (*pb.TrafficSubjectState, error) {
	state := &pb.TrafficSubjectState{}
	if len(payload) == 0 {
		return state, nil
	}
	return state, proto.Unmarshal(payload, state)
}

func (m *TrafficManager) store() core.TrafficStoreDB {
	if m == nil || m.state == nil || m.state.IsDemo() {
		return nil
	}
	store, _ := m.state.GetDB().(core.TrafficStoreDB)
	return store
}

func (m *TrafficManager) durableSubject(subject string) string {
	if username, ok := strings.CutPrefix(subject, "user:"); ok && m.state.GetDB() != nil {
		if store := m.store(); store != nil {
			if accountID, err := store.TrafficAccountID(username); err == nil && accountID != "" {
				return "user-id:" + accountID
			}
		}
	}
	return subject
}

func (m *TrafficManager) loadSubject(subject string) (*pb.TrafficSubjectState, error) {
	if store := m.store(); store != nil {
		payload, err := store.LoadTrafficSubject(m.durableSubject(subject))
		if err != nil {
			return nil, err
		}
		return decodeSubjectState(payload)
	}
	return &pb.TrafficSubjectState{}, nil
}

func (m *TrafficManager) enhancedEnabled() bool {
	cfg := m.state.Inner.Config.Load()
	return cfg.TrafficLimit.Enhanced.Enabled && cfg.IPDatabase.Mode != "disabled" && cfg.IPDatabase.Mode != "" && !(cfg.TrafficLimit.Authenticated.IsUnlimited() && cfg.TrafficLimit.Unauthenticated.IsUnlimited())
}

func ObserveRequests(state *core.AppState) fiber.Handler {
	return func(c fiber.Ctx) error {
		manager := GetManager(state)
		if manager == nil || !manager.enhancedEnabled() || manager.store() == nil {
			return c.Next()
		}
		information, ok := state.Inner.IPQueryService.(ipInformationService)
		if !ok {
			return c.Next()
		}
		subject, authenticated := manager.ExtractSubject(c)
		if manager.EffectiveTier(subject).Unlimited {
			return c.Next()
		}
		cfg := state.Inner.Config.Load()
		ip := httpx.ExtractIP(c, &cfg.Server)
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		result, err := information.QueryIP(ctx, ip)
		if err != nil || result == nil || result.Source == "disabled" {
			return c.Next()
		}
		risky := result.Proxy || result.Abuse
		_, err = manager.store().UpdateTrafficSubject(manager.durableSubject(subject), func(payload []byte) ([]byte, error) {
			stored, err := decodeSubjectState(payload)
			if err != nil {
				return nil, err
			}
			if authenticated {
				advanceRisk(stored, risky, time.Now().UnixMilli())
			} else if risky {
				stored.AnonymousRisk = true
			}
			return proto.Marshal(stored)
		})
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		if result.Hosting {
			if network, multiplier := sharedHostingNetwork(ip, result.Network, cfg.TrafficLimit.Enhanced); network != "" {
				c.Locals("traffic_network", network)
				c.Locals("traffic_network_multiplier", multiplier)
			}
		}
		return c.Next()
	}
}
