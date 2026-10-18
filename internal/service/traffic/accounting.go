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
	"errors"
	"log"
	"time"

	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"

	"google.golang.org/protobuf/proto"
)

var errPoolExhausted = errors.New("traffic quota exhausted")

type poolChange struct {
	subject string
	tier    EffectiveTier
}

type poolStamp struct {
	hour, day, month                int64
	hourReset, dayReset, monthReset uint64
}

func stampPool(bucket *Bucket, stored *pb.TrafficSubjectState) poolStamp {
	stamp := poolStamp{hour: bucket.HourWindowStart, day: bucket.DayWindowStart, month: bucket.MonthWindowStart}
	if stored != nil {
		stamp.hourReset, stamp.dayReset, stamp.monthReset = stored.HourReset, stored.DayReset, stored.MonthReset
	}
	return stamp
}

func guardedRefundTier(tier EffectiveTier, bucket *Bucket, stored *pb.TrafficSubjectState, stamp poolStamp) EffectiveTier {
	current := stampPool(bucket, stored)
	tier.HourlyEnabled = tier.HourlyEnabled && current.hour == stamp.hour && current.hourReset == stamp.hourReset
	tier.DailyEnabled = tier.DailyEnabled && current.day == stamp.day && current.dayReset == stamp.dayReset
	tier.MonthlyEnabled = tier.MonthlyEnabled && current.month == stamp.month && current.monthReset == stamp.monthReset
	return tier
}

func (m *TrafficManager) sharedTier(multiplier int64) EffectiveTier {
	tier := m.baseTier("ip:")
	tier.HourlyLimitBytes = saturatedMultiply(tier.HourlyLimitBytes, multiplier)
	tier.DailyLimitBytes = saturatedMultiply(tier.DailyLimitBytes, multiplier)
	tier.MonthlyLimitBytes = saturatedMultiply(tier.MonthlyLimitBytes, multiplier)
	tier.RecoveryAmountBytes = saturatedMultiply(tier.RecoveryAmountBytes, multiplier)
	return tier
}

func (m *TrafficManager) accountDownload(pools []poolChange, amount int64, refund bool, entry *pb.TrafficDeductionLog, stamps ...map[string]poolStamp) error {
	var captured map[string]poolStamp
	if len(stamps) != 0 {
		captured = stamps[0]
	}
	store := m.store()
	if store == nil {
		for _, pool := range pools {
			bucket := m.getOrCreateBucket(pool.subject)
			if refund {
				if stamp, ok := captured[pool.subject]; ok {
					bucket.mu.Lock()
					bucket.updateLazy(time.Now().UnixMilli(), pool.tier)
					pool.tier = guardedRefundTier(pool.tier, bucket, nil, stamp)
					bucket.mu.Unlock()
				}
				bucket.RefundAtomic(time.Now().UnixMilli(), pool.tier, amount)
			} else if !bucket.CheckAndDeductAtomic(time.Now().UnixMilli(), pool.tier, amount) {
				return errPoolExhausted
			}
			if !refund && captured != nil {
				bucket.mu.Lock()
				captured[pool.subject] = stampPool(bucket, nil)
				bucket.mu.Unlock()
			}
		}
		return nil
	}
	subjects := make([]string, len(pools))
	for index := range pools {
		subjects[index] = m.durableSubject(pools[index].subject)
	}
	now := time.Now().UnixMilli()
	err := store.UpdateTrafficPools(append([]string(nil), subjects...), func(payloads map[string][]byte) (map[string][]byte, *core.TrafficLogRecord, error) {
		updated := make(map[string][]byte, len(pools))
		for index, pool := range pools {
			stored, err := decodeSubjectState(payloads[subjects[index]])
			if err != nil {
				return nil, nil, err
			}
			bucket := bucketFromState(stored)
			if refund {
				bucket.updateLazy(now, pool.tier)
				if stamp, ok := captured[pool.subject]; ok {
					pool.tier = guardedRefundTier(pool.tier, bucket, stored, stamp)
				}
				bucket.RefundAtomic(now, pool.tier, amount)
			} else if !bucket.CheckAndDeductAtomic(now, pool.tier, amount) {
				return nil, nil, errPoolExhausted
			}
			bucket.writeState(stored)
			if !refund && captured != nil {
				captured[pool.subject] = stampPool(bucket, stored)
			}
			payload, err := proto.Marshal(stored)
			if err != nil {
				return nil, nil, err
			}
			updated[subjects[index]] = payload
		}
		var record *core.TrafficLogRecord
		if entry != nil {
			payload, err := proto.Marshal(entry)
			if err != nil {
				return nil, nil, err
			}
			record = &core.TrafficLogRecord{ID: entry.Id, Payload: payload, CreatedAt: entry.CreatedAt}
		}
		return updated, record, nil
	}, now-int64(logRetention/time.Millisecond))
	if err != nil {
		return err
	}
	for _, pool := range pools {
		if err := m.refreshPoolCache(pool.subject); err != nil {
			log.Printf("Failed to refresh traffic pool cache: %v", err)
		}
	}
	return nil
}
