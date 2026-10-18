/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package core

import "time"

// NetworkTrafficTotals holds cumulative persistent network telemetry.
type NetworkTrafficTotals struct {
	InboundBytes     uint64
	OutboundBytes    uint64
	TotalConnections uint64
	UpdatedAt        int64
}

// NetworkDailyTraffic holds one UTC calendar day of aggregated network telemetry.
type NetworkDailyTraffic struct {
	DayTS            int64
	InboundBytes     uint64
	OutboundBytes    uint64
	TotalConnections uint64
	UpdatedAt        int64
}

// NetworkTrafficDB persists and queries cumulative and daily server network traffic.
type NetworkTrafficDB interface {
	FlushNetworkTraffic(inboundDelta, outboundDelta, connectionsDelta int64, dayTS, now int64) error
	LoadNetworkTrafficSummary(fromDayTS, toDayTS int64) (NetworkTrafficTotals, []NetworkDailyTraffic, error)
}

// UTCStartOfDayMillis normalizes a Unix millisecond timestamp to 00:00:00.000 UTC of that day.
func UTCStartOfDayMillis(tsMillis int64) int64 {
	if tsMillis <= 0 {
		tsMillis = time.Now().UnixMilli()
	}
	t := time.UnixMilli(tsMillis).UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).UnixMilli()
}
