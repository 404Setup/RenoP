/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package traffic implements high-concurrency download rate limiting with rolling recovery windows.
package traffic

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/llxisdsh/pb"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/auth"

	renopPb "github.com/404Setup/RenoP/pkg/pb"
)

// PreDeductionErrorMessage is the exact client-facing rejection text for insufficient traffic quota.
const PreDeductionErrorMessage = "Traffic pre-deduction failed: insufficient remaining window quota to complete download"

// TrafficManager coordinates download quota tracking, rolling window recovery, and stream accounting.
type TrafficManager struct {
	state              *core.AppState
	buckets            pb.MapOf[string, *Bucket]
	activeDownloads    pb.MapOf[string, *atomic.Int64]
	revokedBreakpoints pb.MapOf[string, int64]
	activeMu           sync.Mutex
}

// NewManager creates a TrafficManager instance.
func NewManager(state *core.AppState) *TrafficManager {
	return &TrafficManager{
		state: state,
	}
}

// GetManager retrieves or instantiates the TrafficManager on AppState.
func GetManager(state *core.AppState) *TrafficManager {
	if state == nil || state.Inner == nil {
		return nil
	}
	state.Inner.TrafficManagerMutex.Lock()
	defer state.Inner.TrafficManagerMutex.Unlock()
	if tm, ok := state.Inner.TrafficManager.(*TrafficManager); ok && tm != nil {
		return tm
	}
	tm := NewManager(state)
	state.Inner.TrafficManager = tm
	return tm
}

// ExtractSubject extracts the quota subject for the request.
// Authenticated requests (Basic, Bearer, Cookie) resolve to "user:<username>".
// Unauthenticated visitor requests resolve to "ip:<ip>".
func (m *TrafficManager) ExtractSubject(c fiber.Ctx) (string, bool) {
	user := auth.GetUser(c)
	if user != nil && user.Username != "" && !strings.EqualFold(user.Username, "guest") {
		return "user:" + strings.ToLower(user.Username), true
	}
	cfg := m.state.Inner.Config.Load()
	ip := httpx.ExtractIP(c, &cfg.Server)
	return "ip:" + ip, false
}

// EffectiveTier resolves configuration and database overrides for a given subject.
func (m *TrafficManager) baseTier(subject string) EffectiveTier {
	cfg := m.state.Inner.Config.Load()
	now := time.Now().UnixMilli()
	_ = now

	if after, ok := strings.CutPrefix(subject, "user:"); ok {
		username := after
		baseTier := cfg.TrafficLimit.Authenticated

		tier := EffectiveTier{
			HourlyLimitBytes:    config.MBToBytes(baseTier.HourlyLimitMB),
			DailyLimitBytes:     config.MBToBytes(baseTier.DailyLimitMB),
			MonthlyLimitBytes:   config.MBToBytes(baseTier.MonthlyLimitMB),
			HourlyEnabled:       baseTier.HourlyEnabled,
			DailyEnabled:        baseTier.DailyEnabled,
			MonthlyEnabled:      baseTier.MonthlyEnabled,
			RecoveryAmountBytes: config.MBToBytes(baseTier.RecoveryAmountMB),
			RecoveryIntervalS:   baseTier.RecoveryIntervalS,
			Unlimited:           baseTier.IsUnlimited(),
		}

		if m.state != nil && m.state.GetDB() != nil {
			override, err := m.state.GetDB().GetTrafficQuotaUserOverride(username)
			if err == nil && override != nil {
				if override.Unlimited {
					tier.Unlimited = true
					return tier
				}
				if override.HourlyLimitBytes >= 0 {
					tier.HourlyLimitBytes = override.HourlyLimitBytes
				}
				if override.DailyLimitBytes >= 0 {
					tier.DailyLimitBytes = override.DailyLimitBytes
				}
				if override.MonthlyLimitBytes >= 0 {
					tier.MonthlyLimitBytes = override.MonthlyLimitBytes
				}
				if override.HourlyEnabled >= 0 {
					tier.HourlyEnabled = override.HourlyEnabled == 1
				}
				if override.DailyEnabled >= 0 {
					tier.DailyEnabled = override.DailyEnabled == 1
				}
				if override.MonthlyEnabled >= 0 {
					tier.MonthlyEnabled = override.MonthlyEnabled == 1
				}
				if override.RecoveryAmountBytes >= 0 {
					tier.RecoveryAmountBytes = override.RecoveryAmountBytes
				}
				if override.RecoveryIntervalS >= 0 {
					tier.RecoveryIntervalS = override.RecoveryIntervalS
				}
				tier.Unlimited = !tier.HourlyEnabled && !tier.DailyEnabled && !tier.MonthlyEnabled
			}
		}
		return tier
	}

	// Unauthenticated tier
	baseTier := cfg.TrafficLimit.Unauthenticated
	return EffectiveTier{
		HourlyLimitBytes:    config.MBToBytes(baseTier.HourlyLimitMB),
		DailyLimitBytes:     config.MBToBytes(baseTier.DailyLimitMB),
		MonthlyLimitBytes:   config.MBToBytes(baseTier.MonthlyLimitMB),
		HourlyEnabled:       baseTier.HourlyEnabled,
		DailyEnabled:        baseTier.DailyEnabled,
		MonthlyEnabled:      baseTier.MonthlyEnabled,
		RecoveryAmountBytes: config.MBToBytes(baseTier.RecoveryAmountMB),
		RecoveryIntervalS:   baseTier.RecoveryIntervalS,
		Unlimited:           baseTier.IsUnlimited(),
	}
}

func (m *TrafficManager) EffectiveTier(subject string) EffectiveTier {
	tier := m.baseTier(subject)
	if tier.Unlimited {
		return tier
	}
	if m.enhancedEnabled() {
		stored, err := m.loadSubject(subject)
		if err == nil {
			if stored.AnonymousRisk && strings.HasPrefix(subject, "ip:") {
				tier = scaleTier(tier, m.state.Inner.Config.Load().TrafficLimit.Enhanced.AnonymousPercent)
			}
			for index, factor := range stored.PenaltyFactors {
				if uint32(index) >= stored.ActivePenalties {
					break
				}
				tier = scaleTier(tier, factor)
			}
		}
	}
	if username, ok := strings.CutPrefix(subject, "user:"); ok {
		for _, benefit := range benefits(m.state, username) {
			switch benefit.Kind {
			case "unlimited":
				tier.Unlimited = true
			case "traffic_credit":
				tier.HourlyLimitBytes = saturatedAdd(tier.HourlyLimitBytes, benefit.HourlyBytes)
				tier.DailyLimitBytes = saturatedAdd(tier.DailyLimitBytes, benefit.DailyBytes)
				tier.MonthlyLimitBytes = saturatedAdd(tier.MonthlyLimitBytes, benefit.MonthlyBytes)
			}
		}
	}
	return tier
}

func scaleTier(tier EffectiveTier, percent uint32) EffectiveTier {
	tier.HourlyLimitBytes = percentage(tier.HourlyLimitBytes, percent)
	tier.DailyLimitBytes = percentage(tier.DailyLimitBytes, percent)
	tier.MonthlyLimitBytes = percentage(tier.MonthlyLimitBytes, percent)
	tier.RecoveryAmountBytes = percentage(tier.RecoveryAmountBytes, percent)
	return tier
}

func (m *TrafficManager) getOrCreateBucket(subject string) *Bucket {
	if b, ok := m.buckets.Load(subject); ok && b != nil {
		return b
	}
	b := &Bucket{}
	if stored, err := m.loadSubject(subject); err == nil {
		b = bucketFromState(stored)
	}
	actual, _ := m.buckets.LoadOrStore(subject, b)
	return actual
}

func (m *TrafficManager) activeDownloadKey(subject, fileKey string) string {
	return subject + "\x00" + fileKey
}

func (m *TrafficManager) incrementActiveDownload(subject, fileKey string) int64 {
	m.activeMu.Lock()
	defer m.activeMu.Unlock()
	key := m.activeDownloadKey(subject, fileKey)
	counter, _ := m.activeDownloads.LoadOrStore(key, &atomic.Int64{})
	return counter.Add(1)
}

func (m *TrafficManager) decrementActiveDownload(subject, fileKey string) {
	m.activeMu.Lock()
	defer m.activeMu.Unlock()
	key := m.activeDownloadKey(subject, fileKey)
	if counter, ok := m.activeDownloads.Load(key); ok {
		if counter.Add(-1) <= 0 {
			m.activeDownloads.Delete(key)
		}
	}
}

// IsBreakpointRevoked checks whether breakpoint resumption was revoked due to an aborted download.
func (m *TrafficManager) IsBreakpointRevoked(subject, fileKey string) bool {
	key := m.activeDownloadKey(subject, fileKey)
	_, revoked := m.revokedBreakpoints.Load(key)
	return revoked
}

// RevokeBreakpointResume marks breakpoint resumption as revoked for a subject and file.
func (m *TrafficManager) RevokeBreakpointResume(subject, fileKey string) {
	key := m.activeDownloadKey(subject, fileKey)
	m.revokedBreakpoints.Store(key, time.Now().UnixMilli())
}

// ClearBreakpointRevocation clears any breakpoint revocation when restarting download from byte 0.
func (m *TrafficManager) ClearBreakpointRevocation(subject, fileKey string) {
	key := m.activeDownloadKey(subject, fileKey)
	m.revokedBreakpoints.Delete(key)
}

// Refund atomically adds refunded bytes back to the quota pool.
func (m *TrafficManager) Refund(subject string, refundBytes int64) {
	if refundBytes <= 0 {
		return
	}
	tier := m.EffectiveTier(subject)
	now := time.Now().UnixMilli()
	_, _ = m.updatePool(subject, now, tier, func(bucket *Bucket) bool { bucket.RefundAtomic(now, tier, refundBytes); return true })
}

// CheckAndDeduct performs pre-deduction and download session initialization for a download request.
func (m *TrafficManager) CheckAndDeduct(c fiber.Ctx, requestedSize, totalFileSize int64, fileKey string, isS3Redirect bool) (*DownloadSession, error) {
	if totalFileSize <= 0 {
		totalFileSize = requestedSize
	}
	if requestedSize <= 0 {
		return &DownloadSession{
			Manager: m, FileKey: fileKey, FileSize: totalFileSize, RequestedSize: requestedSize, IsS3Redirect: isS3Redirect,
		}, nil
	}

	subject, _ := m.ExtractSubject(c)
	tier := m.EffectiveTier(subject)
	if tier.Unlimited {
		return &DownloadSession{
			Manager: m, Subject: subject, FileKey: fileKey, FileSize: totalFileSize, RequestedSize: requestedSize, IsS3Redirect: isS3Redirect,
		}, nil
	}

	cfg := m.state.Inner.Config.Load()
	now := time.Now().UnixMilli()

	isMultiThread := false
	threads := int64(1)
	multiplier := 1.0

	// Multi-thread detection applies when storage engine is NOT S3-Redirect
	if !isS3Redirect {
		currentActive := m.incrementActiveDownload(subject, fileKey)
		threads = currentActive
		if currentActive > 1 {
			isMultiThread = true
			if cfg.TrafficLimit.MultiThreadMultiplier > 0 {
				multiplier = cfg.TrafficLimit.MultiThreadMultiplier
			} else {
				multiplier = config.DefaultMultiThreadMultiplier
			}
		}
	}

	if math.IsNaN(multiplier) || math.IsInf(multiplier, 0) || multiplier < 1 || float64(requestedSize)*multiplier >= float64(math.MaxInt64) {
		if !isS3Redirect {
			m.decrementActiveDownload(subject, fileKey)
		}
		return nil, fiber.ErrRequestEntityTooLarge
	}
	deductAmount := int64(math.Ceil(float64(requestedSize) * multiplier))

	network, _ := c.Locals("traffic_network").(string)
	multiple, _ := c.Locals("traffic_network_multiplier").(int64)
	pools := []poolChange{{subject: subject, tier: tier}}
	if network != "" {
		pools = append(pools, poolChange{subject: network, tier: m.sharedTier(multiple)})
	}
	log := m.newLog(c, subject, fileKey, deductAmount, threads, now)
	stamps := make(map[string]poolStamp, len(pools))
	poolErr := m.accountDownload(pools, deductAmount, false, log, stamps)
	if poolErr != nil {
		if !isS3Redirect {
			m.decrementActiveDownload(subject, fileKey)
		}
		if !errors.Is(poolErr, errPoolExhausted) {
			return nil, fiber.ErrServiceUnavailable
		}
		c.Set("X-Renop-Error-Code", "traffic_quota_exceeded")
		return nil, fiber.NewError(fiber.StatusTooManyRequests, PreDeductionErrorMessage)
	}

	return &DownloadSession{
		Manager:           m,
		Subject:           subject,
		FileKey:           fileKey,
		FileSize:          totalFileSize,
		RequestedSize:     requestedSize,
		DeductedAmount:    deductAmount,
		Multiplier:        multiplier,
		IsMultiThread:     isMultiThread,
		IsS3Redirect:      isS3Redirect,
		Network:           network,
		NetworkMultiplier: multiple,
		Log:               log,
		stamps:            stamps,
	}, nil
}

// GetStatus returns the current quota status for an IP or User.
func (m *TrafficManager) GetStatus(subject string) *renopPb.TrafficQuotaStatus {
	tier := m.EffectiveTier(subject)
	cfg := m.state.Inner.Config.Load()
	now := time.Now().UnixMilli()

	subjectType := "ip"
	subjectKey := strings.TrimPrefix(subject, "ip:")
	if strings.HasPrefix(subject, "user:") {
		subjectType = "user"
		subjectKey = strings.TrimPrefix(subject, "user:")
	}

	multiplier := cfg.TrafficLimit.MultiThreadMultiplier
	if multiplier <= 0 {
		multiplier = config.DefaultMultiThreadMultiplier
	}

	if tier.Unlimited {
		return &renopPb.TrafficQuotaStatus{
			SubjectType:           subjectType,
			SubjectKey:            subjectKey,
			Unlimited:             true,
			Hourly:                &renopPb.TrafficTierDto{Enabled: false},
			Daily:                 &renopPb.TrafficTierDto{Enabled: false},
			Monthly:               &renopPb.TrafficTierDto{Enabled: false},
			RecoveryAmountMb:      config.BytesToMB(tier.RecoveryAmountBytes),
			RecoveryIntervalS:     tier.RecoveryIntervalS,
			MultiThreadMultiplier: multiplier,
		}
	}

	_, _ = m.updatePool(subject, now, tier, func(bucket *Bucket) bool { return true })
	bucket := m.getOrCreateBucket(subject)
	remHour, remDay, remMonth, usedHour, usedDay, usedMonth := bucket.Snapshot(now, tier)

	return &renopPb.TrafficQuotaStatus{
		SubjectType: subjectType,
		SubjectKey:  subjectKey,
		Unlimited:   false,
		Hourly: &renopPb.TrafficTierDto{
			LimitMb:     config.BytesToMB(tier.HourlyLimitBytes),
			RemainingMb: config.BytesToMB(remHour),
			UsedMb:      config.BytesToMB(usedHour),
			Enabled:     tier.HourlyEnabled,
		},
		Daily: &renopPb.TrafficTierDto{
			LimitMb:     config.BytesToMB(tier.DailyLimitBytes),
			RemainingMb: config.BytesToMB(remDay),
			UsedMb:      config.BytesToMB(usedDay),
			Enabled:     tier.DailyEnabled,
		},
		Monthly: &renopPb.TrafficTierDto{
			LimitMb:     config.BytesToMB(tier.MonthlyLimitBytes),
			RemainingMb: config.BytesToMB(remMonth),
			UsedMb:      config.BytesToMB(usedMonth),
			Enabled:     tier.MonthlyEnabled,
		},
		RecoveryAmountMb:      config.BytesToMB(tier.RecoveryAmountBytes),
		RecoveryIntervalS:     tier.RecoveryIntervalS,
		MultiThreadMultiplier: multiplier,
	}
}

// SetUserOverride updates a user's quota overrides in the database.
func (m *TrafficManager) SetUserOverride(username string, req *renopPb.TrafficQuotaUserOverrideRequest) error {
	if m.state == nil || m.state.GetDB() == nil {
		return core.ErrDatabaseUnavailable
	}
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		return core.ErrUserProfileNotFound
	}
	if req == nil {
		return fmt.Errorf("empty quota override")
	}
	for _, amount := range []*float64{req.HourlyLimitMb, req.DailyLimitMb, req.MonthlyLimitMb, req.RecoveryAmountMb} {
		if amount != nil && (math.IsNaN(*amount) || math.IsInf(*amount, 0) || *amount < 0 || *amount >= float64(math.MaxInt64)/(1024*1024)) {
			return fmt.Errorf("invalid quota amount")
		}
	}
	if req.RecoveryIntervalS != nil && (*req.RecoveryIntervalS < 0 || *req.RecoveryIntervalS > math.MaxInt64/1000) {
		return fmt.Errorf("invalid recovery interval")
	}

	override := &core.TrafficQuotaUserOverride{
		Username:            username,
		HourlyLimitBytes:    -1,
		DailyLimitBytes:     -1,
		MonthlyLimitBytes:   -1,
		HourlyEnabled:       -1,
		DailyEnabled:        -1,
		MonthlyEnabled:      -1,
		RecoveryAmountBytes: -1,
		RecoveryIntervalS:   -1,
		Unlimited:           req.GetUnlimited(),
		UpdatedAt:           time.Now().UnixMilli(),
	}

	if req.HourlyLimitMb != nil {
		override.HourlyLimitBytes = config.MBToBytes(*req.HourlyLimitMb)
	}
	if req.DailyLimitMb != nil {
		override.DailyLimitBytes = config.MBToBytes(*req.DailyLimitMb)
	}
	if req.MonthlyLimitMb != nil {
		override.MonthlyLimitBytes = config.MBToBytes(*req.MonthlyLimitMb)
	}
	if req.HourlyEnabled != nil {
		if *req.HourlyEnabled {
			override.HourlyEnabled = 1
		} else {
			override.HourlyEnabled = 0
		}
	}
	if req.DailyEnabled != nil {
		if *req.DailyEnabled {
			override.DailyEnabled = 1
		} else {
			override.DailyEnabled = 0
		}
	}
	if req.MonthlyEnabled != nil {
		if *req.MonthlyEnabled {
			override.MonthlyEnabled = 1
		} else {
			override.MonthlyEnabled = 0
		}
	}
	if req.RecoveryAmountMb != nil {
		override.RecoveryAmountBytes = config.MBToBytes(*req.RecoveryAmountMb)
	}
	if req.RecoveryIntervalS != nil {
		override.RecoveryIntervalS = *req.RecoveryIntervalS
	}

	err := m.state.GetDB().SetTrafficQuotaUserOverride(username, override, time.Now().UnixMilli())
	return err
}
