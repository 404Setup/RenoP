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
	"bytes"
	"context"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestRiskTimelineRecoveryAndRelapse(t *testing.T) {
	start := int64(1000)
	state := &pb.TrafficSubjectState{}
	advanceRisk(state, true, start)
	advanceRisk(state, true, start+7*riskDay)
	require.Equal(t, []uint32{60}, state.PenaltyFactors)
	advanceRisk(state, true, start+38*riskDay)
	require.Equal(t, []uint32{60, 50}, state.PenaltyFactors)
	clean := start + 39*riskDay
	advanceRisk(state, false, clean)
	advanceRisk(state, false, clean+18*riskDay)
	require.Equal(t, uint32(1), state.ActivePenalties)
	advanceRisk(state, false, clean+36*riskDay)
	require.Zero(t, state.ActivePenalties)
	advanceRisk(state, true, clean+37*riskDay)
	require.Equal(t, []uint32{60, 50, 30}, state.PenaltyFactors)
	require.Equal(t, uint32(3), state.ActivePenalties)
	tier := EffectiveTier{MonthlyLimitBytes: 200_000_000_000}
	for _, factor := range state.PenaltyFactors {
		tier = scaleTier(tier, factor)
	}
	require.Equal(t, int64(18_000_000_000), tier.MonthlyLimitBytes)
}

func TestRiskIdleRecoveryExecutesOnlyOneStep(t *testing.T) {
	state := &pb.TrafficSubjectState{PenaltyFactors: []uint32{60, 50, 30}, ActivePenalties: 3}
	advanceRisk(state, false, 1000)
	advanceRisk(state, false, 1000+90*riskDay)
	require.Equal(t, uint32(2), state.ActivePenalties)
	advanceRisk(state, false, 1000+90*riskDay)
	require.Equal(t, uint32(2), state.ActivePenalties)
	advanceRisk(state, false, 1000+108*riskDay)
	advanceRisk(state, false, 1000+126*riskDay)
	advanceRisk(state, true, 1000+140*riskDay)
	require.Empty(t, state.PenaltyFactors)
	require.Zero(t, state.ActivePenalties)
}

func TestRiskRelapseDoesNotBypassSecondScheduledPenalty(t *testing.T) {
	start := int64(1000)
	state := &pb.TrafficSubjectState{}
	advanceRisk(state, true, start)
	advanceRisk(state, true, start+7*riskDay)
	advanceRisk(state, false, start+8*riskDay)
	advanceRisk(state, true, start+9*riskDay)
	require.Equal(t, []uint32{60, 30}, state.PenaltyFactors)
	advanceRisk(state, true, start+38*riskDay)
	require.Equal(t, []uint32{60, 30, 50}, state.PenaltyFactors)
	advanceRisk(state, true, start+99*riskDay)
	require.Len(t, state.PenaltyFactors, 3)
}

func TestQuotaResizePreservesUsageAndOverflowSafety(t *testing.T) {
	for _, limit := range []int64{10, 1000, 0, 1, 100} {
		bucket := &Bucket{}
		tier := EffectiveTier{MonthlyLimitBytes: 100, MonthlyEnabled: true}
		require.True(t, bucket.CheckAndDeductAtomic(1000, tier, 1))
		tier.MonthlyLimitBytes = limit
		_, _, remaining, _, _, used := bucket.Snapshot(1000, tier)
		require.Equal(t, max(int64(0), limit-1), remaining)
		require.Equal(t, int64(1), used)
	}
	bucket := &Bucket{}
	tier := EffectiveTier{MonthlyLimitBytes: 100, MonthlyEnabled: true}
	require.True(t, bucket.CheckAndDeductAtomic(1000, tier, 40))
	tier.MonthlyLimitBytes = 10
	bucket.Snapshot(1000, tier)
	tier.MonthlyLimitBytes = 1000
	_, _, remaining, _, _, used := bucket.Snapshot(1000, tier)
	require.Equal(t, int64(960), remaining)
	require.Equal(t, int64(40), used)
	require.Equal(t, int64(math.MaxInt64), saturatedMultiply(math.MaxInt64, 1200))
	require.Equal(t, int64(math.MaxInt64), saturatedAdd(math.MaxInt64-1, 100))
	require.Equal(t, int64(math.MaxInt64), config.MBToBytes(math.Inf(1)))
}

func TestHostingNetworkAllowlist(t *testing.T) {
	cfg := config.DefaultEnhancedTrafficConfig()
	for _, test := range []struct {
		ip, network string
		multiplier  int64
	}{
		{"8.8.8.8", "8.8.8.0/24", 120}, {"8.8.8.8", "8.8.8.0/23", 200}, {"8.8.8.8", "8.8.0.0/16", 1200},
		{"8.8.8.8", "8.8.8.8/32", 0}, {"8.8.8.8", "8.8.8.8/30", 0}, {"8.8.8.8", "8.0.0.0/8", 0},
		{"8.8.8.8", "1.1.1.0/24", 0}, {"2001:4860::1", "2001:4860::/64", 2},
		{"2001:4860::1", "2001:4860::/56", 28}, {"2001:4860::1", "2001:4860::/48", 48},
		{"2001:4860::1", "2001:4860::/32", 300}, {"2001:4860::1", "2001:4860::1/128", 0},
	} {
		_, multiplier := sharedHostingNetwork(test.ip, test.network, cfg)
		require.Equal(t, test.multiplier, multiplier, test.network)
	}
}

func TestDurablePoolSurvivesManagerRestartAndResize(t *testing.T) {
	_, state := setupTestApp(t)
	manager := NewManager(state)
	tier := EffectiveTier{MonthlyLimitBytes: 100, MonthlyEnabled: true}
	accepted, err := manager.updatePool("ip:8.8.8.8", 1000, tier, func(bucket *Bucket) bool { return bucket.CheckAndDeductAtomic(1000, tier, 40) })
	require.NoError(t, err)
	require.True(t, accepted)
	manager = NewManager(state)
	tier.MonthlyLimitBytes = 1000
	accepted, err = manager.updatePool("ip:8.8.8.8", 1000, tier, func(bucket *Bucket) bool { return bucket.CheckAndDeductAtomic(1000, tier, 900) })
	require.NoError(t, err)
	require.True(t, accepted)
	stored, err := manager.loadSubject("ip:8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, int64(940), stored.UsedMonth)
}

func TestResetKindsAndBenefitExpiry(t *testing.T) {
	start := int64(1000)
	for _, kind := range []string{"hourly", "daily", "monthly", "complete", "penalty"} {
		stored := &pb.TrafficSubjectState{UsedHour: 1, UsedDay: 2, UsedMonth: 3, PenaltyFactors: []uint32{60, 50}, ActivePenalties: 2}
		payload, err := proto.Marshal(stored)
		require.NoError(t, err)
		card, err := proto.Marshal(&pb.TrafficResetCard{Kind: kind, Penalties: 3})
		require.NoError(t, err)
		updated, err := applyResetCard(payload, card, start)
		require.NoError(t, err)
		stored, err = decodeSubjectState(updated)
		require.NoError(t, err)
		if kind != "penalty" {
			require.Zero(t, stored.UsedHour)
		}
		if kind == "daily" || kind == "monthly" || kind == "complete" {
			require.Zero(t, stored.UsedDay)
		}
		if kind == "monthly" || kind == "complete" {
			require.Zero(t, stored.UsedMonth)
		}
		if kind == "penalty" || kind == "complete" {
			require.Empty(t, stored.PenaltyFactors)
			require.Zero(t, stored.ObservationUntil)
		}
	}
	card, err := proto.Marshal(&pb.TrafficResetCard{Kind: "unlimited", ExtraValiditySeconds: 60})
	require.NoError(t, err)
	payload, err := applyResetCard(nil, card, start)
	require.NoError(t, err)
	_, err = applyResetCard(payload, card, start)
	require.ErrorIs(t, err, core.ErrTrafficCardUnavailable)
	_, err = applyResetCard(payload, card, start+60000)
	require.NoError(t, err)
}

func TestResetCardConcurrentClaimAndTransactionalUse(t *testing.T) {
	_, state := setupTestApp(t)
	manager := GetManager(state)
	definition, err := proto.Marshal(&pb.TrafficResetCard{Id: "card-one", Kind: "monthly"})
	require.NoError(t, err)
	require.NoError(t, manager.store().CreateTrafficCard(core.TrafficCardRecord{ID: "card-one", CodeHash: "hash", Payload: definition}))
	var successes atomic.Int64
	var workers sync.WaitGroup
	for index := range 16 {
		workers.Go(func() {
			_, err := manager.store().ClaimTrafficCard("hash", string(rune('a'+index)), 1000, nil)
			if err == nil {
				successes.Add(1)
			}
		})
	}
	workers.Wait()
	require.Equal(t, int64(1), successes.Load())
	_, err = manager.store().FindTrafficCard("hash", 1000)
	require.ErrorIs(t, err, core.ErrTrafficCardUnavailable)
	card := core.TrafficCardRecord{ID: "automatic", OwnerID: "owner", Payload: definition}
	require.NoError(t, manager.store().DeliverTrafficCards([]core.TrafficCardRecord{card}, 1000, func(payload, card []byte) ([]byte, error) { return applyResetCard(payload, card, 1000) }))
	err = manager.store().UseTrafficCard("automatic", "owner", 1000, func(payload, card []byte) ([]byte, error) { return applyResetCard(payload, card, 1000) })
	require.ErrorIs(t, err, core.ErrTrafficCardUnavailable)
}

func TestResetCardProtobufRoutesAndUnlimitedGuard(t *testing.T) {
	_, state := setupTestApp(t)
	for _, username := range []string{"admin", "alice"} {
		require.NoError(t, state.GetDB().SaveToken(&core.AccessToken{Name: username, Permissions: []string{"base"}, PasswordHash: "test"}))
	}
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		username := c.Get("X-Test-User")
		roles := []string{"base"}
		if username == "admin" {
			roles = append(roles, "manager")
		}
		if username != "" {
			c.Locals("user", &config.User{Username: username, Roles: roles})
			c.Locals("current_session_id", "test")
		}
		return c.Next()
	})
	SetupRoutes(app.Group("/api"), state)
	request := func(method, path, username string, message proto.Message) *http.Response {
		var body []byte
		var err error
		if message != nil {
			body, err = proto.Marshal(message)
			require.NoError(t, err)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", protohttp.ContentType)
		req.Header.Set("X-Test-User", username)
		response, err := app.Test(req)
		require.NoError(t, err)
		t.Cleanup(func() { response.Body.Close() })
		return response
	}
	response := request("POST", "/api/traffic-quota/cards", "admin", &pb.TrafficResetCardRequest{Cdkey: true, Card: &pb.TrafficResetCard{Kind: "monthly"}})
	require.Equal(t, 200, response.StatusCode)
	created := &pb.TrafficResetCardList{}
	data, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(data, created))
	require.Len(t, created.Cdkey, 48)
	response = request("POST", "/api/traffic-quota/cards/claim", "alice", &pb.TrafficResetCardClaim{Cdkey: created.Cdkey})
	require.Equal(t, 200, response.StatusCode)
	response = request("POST", "/api/traffic-quota/cards/claim", "alice", &pb.TrafficResetCardClaim{Cdkey: created.Cdkey, Confirm: true})
	require.Equal(t, 200, response.StatusCode)
	response = request("POST", "/api/traffic-quota/cards/"+created.Cards[0].Id+"/use", "alice", nil)
	require.Equal(t, 200, response.StatusCode)
	response = request("POST", "/api/traffic-quota/cards/"+created.Cards[0].Id+"/use", "alice", nil)
	require.Equal(t, 409, response.StatusCode)
	cfg := state.Inner.Config.Load().DeepCopy()
	cfg.TrafficLimit.Authenticated = config.TrafficQuotaTier{}
	cfg.TrafficLimit.Unauthenticated = config.TrafficQuotaTier{}
	state.Inner.Config.Store(cfg)
	response = request("POST", "/api/traffic-quota/cards", "admin", &pb.TrafficResetCardRequest{Cdkey: true, Card: &pb.TrafficResetCard{Kind: "monthly"}})
	require.Equal(t, 409, response.StatusCode)
}

type fakeIPInformation struct{ risky bool }

func (service *fakeIPInformation) QueryIP(context.Context, string) (*pb.IPQueryResponse, error) {
	return &pb.IPQueryResponse{Source: "api", Proxy: service.risky}, nil
}

func TestRiskObservationOnOrdinaryAuthenticatedRequest(t *testing.T) {
	_, state := setupTestApp(t)
	require.NoError(t, state.GetDB().SaveToken(&core.AccessToken{Name: "alice", PasswordHash: "test", Permissions: []string{"base"}}))
	cfg := state.Inner.Config.Load().DeepCopy()
	cfg.IPDatabase.Mode = "api"
	cfg.TrafficLimit.Enhanced.Enabled = true
	state.Inner.Config.Store(cfg)
	service := &fakeIPInformation{risky: true}
	state.Inner.IPQueryService = service
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error { c.Locals("user", &config.User{Username: "alice"}); return c.Next() })
	app.Use(ObserveRequests(state))
	app.Get("/", func(c fiber.Ctx) error { return c.SendStatus(200) })
	response, err := app.Test(httptest.NewRequest("GET", "/", nil))
	require.NoError(t, err)
	response.Body.Close()
	stored, err := GetManager(state).loadSubject("user:alice")
	require.NoError(t, err)
	require.Positive(t, stored.RiskStartedAt)
	require.Empty(t, stored.PenaltyFactors)
}

func TestTrafficLogRetentionAndDownloadAccounting(t *testing.T) {
	app, state := setupTestApp(t)
	manager := GetManager(state)
	ctx := dummyCtx(app)
	session, err := manager.CheckAndDeduct(ctx, 10000, 10000, "package.tar", false)
	require.NoError(t, err)
	session.CompleteBuffered()
	logs, err := manager.store().ListTrafficLogs("", 100, 0)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	entry := &pb.TrafficDeductionLog{}
	require.NoError(t, proto.Unmarshal(logs[0].Payload, entry))
	require.Equal(t, int64(10000), entry.DeductedBytes)
	require.Equal(t, int64(1), entry.Threads)
	second, err := manager.CheckAndDeduct(ctx, 10000, 10000, "package.tar", false)
	require.NoError(t, err)
	require.False(t, second.IsMultiThread)
	second.CompleteBuffered()
	logs, err = manager.store().ListTrafficLogs("", 100, logs[0].CreatedAt+1)
	require.NoError(t, err)
	for _, log := range logs {
		require.GreaterOrEqual(t, log.CreatedAt, session.Log.CreatedAt+1)
	}
}

func TestSharedPoolDeductionRollsBackIndividualPool(t *testing.T) {
	_, state := setupTestApp(t)
	manager := GetManager(state)
	now := time.Now().UnixMilli()
	pools := []poolChange{{subject: "ip:8.8.8.8", tier: EffectiveTier{MonthlyLimitBytes: 1000, MonthlyEnabled: true}},
		{subject: "network:8.8.8.0/24", tier: EffectiveTier{MonthlyLimitBytes: 10, MonthlyEnabled: true}}}
	entry := &pb.TrafficDeductionLog{Id: "transactional", CreatedAt: now, DeductedBytes: 20}
	err := manager.accountDownload(pools, 20, false, entry)
	require.ErrorIs(t, err, errPoolExhausted)
	stored, err := manager.loadSubject("ip:8.8.8.8")
	require.NoError(t, err)
	require.Zero(t, stored.UsedMonth)
	logs, err := manager.store().ListTrafficLogs("", 100, 0)
	require.NoError(t, err)
	require.Empty(t, logs)
	pools[1].tier.MonthlyLimitBytes = 100
	require.NoError(t, manager.accountDownload(pools, 20, false, entry))
	entry.DeductedBytes = 10
	require.NoError(t, manager.accountDownload(pools, 10, true, entry))
	for _, pool := range pools {
		stored, err := manager.loadSubject(pool.subject)
		require.NoError(t, err)
		require.Equal(t, int64(10), stored.UsedMonth)
	}
}

func TestResetCardPreventsOldDownloadRefundFromErasingNewUsage(t *testing.T) {
	_, state := setupTestApp(t)
	manager := GetManager(state)
	tier := EffectiveTier{HourlyLimitBytes: 1000, DailyLimitBytes: 1000, MonthlyLimitBytes: 1000, HourlyEnabled: true, DailyEnabled: true, MonthlyEnabled: true}
	pools := []poolChange{{subject: "user:alice", tier: tier}}
	stamps := make(map[string]poolStamp)
	require.NoError(t, manager.accountDownload(pools, 100, false, nil, stamps))
	_, err := manager.store().UpdateTrafficSubject("user:alice", func(payload []byte) ([]byte, error) {
		card, err := proto.Marshal(&pb.TrafficResetCard{Kind: "hourly"})
		if err != nil {
			return nil, err
		}
		return applyResetCard(payload, card, time.Now().UnixMilli())
	})
	require.NoError(t, err)
	require.NoError(t, manager.accountDownload(pools, 20, false, nil))
	require.NoError(t, manager.accountDownload(pools, 80, true, nil, stamps))
	stored, err := manager.loadSubject("user:alice")
	require.NoError(t, err)
	require.Equal(t, int64(20), stored.UsedHour)
	require.Equal(t, int64(40), stored.UsedDay)
	require.Equal(t, int64(40), stored.UsedMonth)
}

func TestPublicationCardsApplyToUserOnlyAndResetAtomically(t *testing.T) {
	_, state := setupTestApp(t)
	manager := GetManager(state)
	require.NoError(t, state.GetDB().SaveToken(&core.AccessToken{Name: "alice", PasswordHash: "test", Permissions: []string{"base"}}))
	owner, err := manager.store().TrafficAccountID("alice")
	require.NoError(t, err)
	now := time.Now().UnixMilli()
	defaults := core.PublicationQuotaLimits{FileLimit: 100, ByteLimit: 1000, PublicationLimit: 10, Period: "month"}
	subject := core.PublicationQuotaSubject{OwnerType: "user", OwnerKey: "alice"}
	reservation, err := state.GetDB().ReservePublicationQuota(subject, defaults, core.PublicationQuotaDelta{Files: 1, Bytes: 10, Publications: 1}, now, now+60000)
	require.NoError(t, err)
	require.NoError(t, state.GetDB().CommitPublicationQuotaReservation(reservation.ID, now))
	for _, kind := range []string{"publication_credit", "publication_reset", "publication_unlimited"} {
		card := &pb.TrafficResetCard{Kind: kind, FileLimit: 20, ByteLimit: 200, PublicationLimit: 2}
		payload, err := proto.Marshal(card)
		require.NoError(t, err)
		record := core.TrafficCardRecord{ID: kind, OwnerID: owner, Payload: payload}
		require.NoError(t, manager.store().DeliverTrafficCards([]core.TrafficCardRecord{record}, now,
			func(state, definition []byte) ([]byte, error) { return applyResetCard(state, definition, now) }))
		status, err := state.GetDB().GetPublicationQuotaStatus(subject, defaults, now)
		require.NoError(t, err)
		require.Equal(t, int64(120), status.FileLimit)
		require.Equal(t, int64(1200), status.ByteLimit)
		require.Equal(t, int64(12), status.PublicationLimit)
		if kind == "publication_reset" {
			require.Zero(t, status.FilesUsed)
			require.Zero(t, status.BytesUsed)
			require.Zero(t, status.PublicationsUsed)
		}
		if kind == "publication_unlimited" {
			require.True(t, status.Unlimited)
		}
	}
}

func TestAnonymousRiskSurvivesResetAndUnlimitedAccountIsExempt(t *testing.T) {
	_, state := setupTestApp(t)
	manager := GetManager(state)
	cfg := state.Inner.Config.Load().DeepCopy()
	cfg.IPDatabase.Mode = "api"
	cfg.TrafficLimit.Enhanced.Enabled = true
	state.Inner.Config.Store(cfg)
	_, err := manager.store().UpdateTrafficSubject("ip:8.8.8.8", func([]byte) ([]byte, error) { return proto.Marshal(&pb.TrafficSubjectState{AnonymousRisk: true}) })
	require.NoError(t, err)
	tier := manager.EffectiveTier("ip:8.8.8.8")
	require.Equal(t, percentage(config.MBToBytes(cfg.TrafficLimit.Unauthenticated.MonthlyLimitMB), 20), tier.MonthlyLimitBytes)
	now := time.Now().UnixMilli()
	_, err = manager.updatePool("ip:8.8.8.8", now, tier, func(bucket *Bucket) bool { return bucket.CheckAndDeductAtomic(now, tier, 1000) })
	require.NoError(t, err)
	_, err = manager.updatePool("ip:8.8.8.8", now+31*riskDay, tier, func(bucket *Bucket) bool { return true })
	require.NoError(t, err)
	require.Equal(t, tier.MonthlyLimitBytes, manager.EffectiveTier("ip:8.8.8.8").MonthlyLimitBytes)
	require.NoError(t, state.GetDB().SaveToken(&core.AccessToken{Name: "alice", PasswordHash: "test", Permissions: []string{"base"}}))
	require.NoError(t, manager.SetUserOverride("alice", &pb.TrafficQuotaUserOverrideRequest{Unlimited: new(true)}))
	_, err = manager.cardOwner("alice")
	require.ErrorIs(t, err, core.ErrTrafficCardUnavailable)
}
