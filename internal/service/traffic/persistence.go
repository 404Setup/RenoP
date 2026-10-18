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
	"github.com/404Setup/RenoP/pkg/pb"

	"google.golang.org/protobuf/proto"
)

func bucketFromState(state *pb.TrafficSubjectState) *Bucket {
	return &Bucket{
		initialized: state.HourStartedAt != 0,
		usedHour:    state.UsedHour, usedDay: state.UsedDay, usedMonth: state.UsedMonth,
		HourWindowStart: state.HourStartedAt, DayWindowStart: state.DayStartedAt, MonthWindowStart: state.MonthStartedAt,
		LastRecoveredAt: state.RecoveredAt,
	}
}

func (bucket *Bucket) writeState(state *pb.TrafficSubjectState) {
	state.UsedHour, state.UsedDay, state.UsedMonth = bucket.usedHour, bucket.usedDay, bucket.usedMonth
	state.HourStartedAt, state.DayStartedAt, state.MonthStartedAt = bucket.HourWindowStart, bucket.DayWindowStart, bucket.MonthWindowStart
	state.RecoveredAt = bucket.LastRecoveredAt
}

func (m *TrafficManager) refreshPoolCache(subject string) error {
	stored, err := m.loadSubject(subject)
	if err != nil {
		return err
	}
	bucket := m.getOrCreateBucket(subject)
	bucket.mu.Lock()
	bucket.usedHour, bucket.usedDay, bucket.usedMonth = stored.UsedHour, stored.UsedDay, stored.UsedMonth
	bucket.HourWindowStart, bucket.DayWindowStart, bucket.MonthWindowStart = stored.HourStartedAt, stored.DayStartedAt, stored.MonthStartedAt
	bucket.LastRecoveredAt, bucket.initialized = stored.RecoveredAt, stored.HourStartedAt != 0
	bucket.mu.Unlock()
	return nil
}

func (m *TrafficManager) updatePool(subject string, now int64, tier EffectiveTier, mutate func(*Bucket) bool) (bool, error) {
	if store := m.store(); store != nil {
		accepted := false
		payload, err := store.UpdateTrafficSubject(m.durableSubject(subject), func(payload []byte) ([]byte, error) {
			stored, err := decodeSubjectState(payload)
			if err != nil {
				return nil, err
			}
			bucket := bucketFromState(stored)
			bucket.updateLazy(now, tier)
			accepted = mutate(bucket)
			bucket.writeState(stored)
			return proto.Marshal(stored)
		})
		if err != nil {
			return false, err
		}
		stored, err := decodeSubjectState(payload)
		if err != nil {
			return false, err
		}
		bucket := m.getOrCreateBucket(subject)
		bucket.mu.Lock()
		bucket.usedHour, bucket.usedDay, bucket.usedMonth = stored.UsedHour, stored.UsedDay, stored.UsedMonth
		bucket.HourWindowStart, bucket.DayWindowStart, bucket.MonthWindowStart = stored.HourStartedAt, stored.DayStartedAt, stored.MonthStartedAt
		bucket.LastRecoveredAt, bucket.initialized = stored.RecoveredAt, stored.HourStartedAt != 0
		bucket.mu.Unlock()
		return accepted, nil
	}
	return mutate(m.getOrCreateBucket(subject)), nil
}
