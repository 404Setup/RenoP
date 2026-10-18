/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package status

import (
	"errors"
	"net"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v3"
	gonet "github.com/shirou/gopsutil/v3/net"
	"google.golang.org/protobuf/proto"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"

	"github.com/404Setup/RenoP/pkg/pb"
)

const (
	maxNetworkSamples    = 300
	networkOSCacheWindow = 2 * time.Second
)

type networkCollector struct {
	sessionInbound        atomic.Uint64
	sessionOutbound       atomic.Uint64
	totalConnections      atomic.Uint64
	wrappedListeners      atomic.Uint64
	activeConnections     atomic.Int64
	activeRequests        atomic.Int64
	peakActiveConnections atomic.Uint64

	mu             sync.Mutex
	lastSampleTime time.Time
	lastSampleIn   uint64
	lastSampleOut  uint64
	curInRateBps   uint64
	curOutRateBps  uint64
	peakInRateBps  uint64
	peakOutRateBps uint64
	samples        []*pb.NetworkTrafficSample

	flushedIn    uint64
	flushedOut   uint64
	flushedConns uint64

	osCachedAt     time.Time
	osInterfaces   []*pb.NetworkInterfaceStat
	osSocketStates []*pb.NetworkSocketStateCount
}

var defaultNetworkCollector = &networkCollector{
	samples: make([]*pb.NetworkTrafficSample, 0, maxNetworkSamples),
}

// WrapListener wraps a net.Listener to count wire inbound/outbound bytes and active connections.
func WrapListener(ln net.Listener) net.Listener {
	if ln == nil {
		return nil
	}
	defaultNetworkCollector.wrappedListeners.Add(1)
	return &telemetryListener{
		Listener:  ln,
		collector: defaultNetworkCollector,
	}
}

type telemetryListener struct {
	net.Listener
	collector *networkCollector
}

func (l *telemetryListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	l.collector.totalConnections.Add(1)
	active := l.collector.activeConnections.Add(1)
	if active > 0 {
		updatePeakUint64(&l.collector.peakActiveConnections, uint64(active))
	}
	return &telemetryConn{
		Conn:      conn,
		collector: l.collector,
	}, nil
}

type telemetryConn struct {
	net.Conn
	collector *networkCollector
	closeOnce sync.Once
}

func (c *telemetryConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.collector.sessionInbound.Add(uint64(n))
	}
	return n, err
}

func (c *telemetryConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	if n > 0 {
		c.collector.sessionOutbound.Add(uint64(n))
	}
	return n, err
}

func (c *telemetryConn) Close() error {
	c.closeOnce.Do(func() {
		if c.collector.activeConnections.Add(-1) < 0 {
			c.collector.activeConnections.Store(0)
		}
	})
	return c.Conn.Close()
}

// NetworkRequestMiddleware tracks active HTTP requests and estimates wire bytes when no wrapped listener is active.
func NetworkRequestMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		col := defaultNetworkCollector
		col.activeRequests.Add(1)
		defer func() {
			if col.activeRequests.Add(-1) < 0 {
				col.activeRequests.Store(0)
			}
		}()

		err := c.Next()

		if col.wrappedListeners.Load() == 0 {
			inBytes := uint64(len(c.Request().Header.Header()) + len(c.Body()))
			outBytes := uint64(len(c.Response().Header.Header()) + len(c.Response().Body()))
			if inBytes > 0 {
				col.sessionInbound.Add(inBytes)
			}
			if outBytes > 0 {
				col.sessionOutbound.Add(outBytes)
			}
		}
		return err
	}
}

// SampleNetworkTick records a 1-second bandwidth and concurrency telemetry sample.
func SampleNetworkTick() {
	defaultNetworkCollector.sampleTick(time.Now())
}

// FlushNetworkTraffic persists un-flushed network traffic deltas to the database.
func FlushNetworkTraffic(state *core.AppState) error {
	return defaultNetworkCollector.flush(state, time.Now().UnixMilli())
}

func (col *networkCollector) sampleTick(now time.Time) {
	curIn := col.sessionInbound.Load()
	curOut := col.sessionOutbound.Load()
	activeConn := clampNonNegativeUint64(col.activeConnections.Load())
	activeReq := clampNonNegativeUint64(col.activeRequests.Load())

	col.mu.Lock()
	defer col.mu.Unlock()

	var inRate, outRate uint64
	if !col.lastSampleTime.IsZero() {
		elapsed := now.Sub(col.lastSampleTime).Seconds()
		if elapsed >= 0.05 {
			if curIn >= col.lastSampleIn {
				inRate = uint64(float64(curIn-col.lastSampleIn) / elapsed)
			}
			if curOut >= col.lastSampleOut {
				outRate = uint64(float64(curOut-col.lastSampleOut) / elapsed)
			}
		}
	}
	col.lastSampleTime = now
	col.lastSampleIn = curIn
	col.lastSampleOut = curOut
	col.curInRateBps = inRate
	col.curOutRateBps = outRate
	if inRate > col.peakInRateBps {
		col.peakInRateBps = inRate
	}
	if outRate > col.peakOutRateBps {
		col.peakOutRateBps = outRate
	}

	sample := &pb.NetworkTrafficSample{
		Timestamp:         now.UnixMilli(),
		InboundRateBps:    inRate,
		OutboundRateBps:   outRate,
		ActiveConnections: activeConn,
		ActiveRequests:    activeReq,
	}
	if len(col.samples) >= maxNetworkSamples {
		copy(col.samples, col.samples[1:])
		col.samples[len(col.samples)-1] = sample
	} else {
		col.samples = append(col.samples, sample)
	}
}

func (col *networkCollector) flush(state *core.AppState, nowMs int64) error {
	if state == nil {
		return nil
	}
	db, ok := state.GetDB().(core.NetworkTrafficDB)
	if !ok || db == nil {
		return nil
	}

	col.mu.Lock()
	curIn := col.sessionInbound.Load()
	curOut := col.sessionOutbound.Load()
	curConn := col.totalConnections.Load()

	var deltaIn, deltaOut, deltaConn int64
	if curIn > col.flushedIn {
		deltaIn = int64(curIn - col.flushedIn)
	}
	if curOut > col.flushedOut {
		deltaOut = int64(curOut - col.flushedOut)
	}
	if curConn > col.flushedConns {
		deltaConn = int64(curConn - col.flushedConns)
	}
	if deltaIn == 0 && deltaOut == 0 && deltaConn == 0 {
		col.mu.Unlock()
		return nil
	}
	// Release mutex before DB transaction if needed; serialize flushes by advancing only after success.
	err := db.FlushNetworkTraffic(deltaIn, deltaOut, deltaConn, core.UTCStartOfDayMillis(nowMs), nowMs)
	if err == nil {
		col.flushedIn = curIn
		col.flushedOut = curOut
		col.flushedConns = curConn
	}
	col.mu.Unlock()
	return err
}

func (col *networkCollector) summary(state *core.AppState) (totalIn, totalOut, inRate, outRate, activeConns uint64) {
	col.mu.Lock()
	curIn := col.sessionInbound.Load()
	curOut := col.sessionOutbound.Load()
	pendingIn := uint64(0)
	pendingOut := uint64(0)
	if curIn > col.flushedIn {
		pendingIn = curIn - col.flushedIn
	}
	if curOut > col.flushedOut {
		pendingOut = curOut - col.flushedOut
	}
	inRate = col.curInRateBps
	outRate = col.curOutRateBps
	col.mu.Unlock()

	activeConns = clampNonNegativeUint64(col.activeConnections.Load())
	var persistedIn, persistedOut uint64
	if state != nil {
		if db, ok := state.GetDB().(core.NetworkTrafficDB); ok && db != nil {
			if totals, _, err := db.LoadNetworkTrafficSummary(0, 0); err == nil {
				persistedIn = totals.InboundBytes
				persistedOut = totals.OutboundBytes
			}
		}
	}
	return persistedIn + pendingIn, persistedOut + pendingOut, inRate, outRate, activeConns
}

func (col *networkCollector) buildDetails(state *core.AppState, period string, now time.Time) (*pb.NetworkTrafficDetailsResponse, error) {
	normalizedPeriod, fromDayTS, toDayTS, fromTS, toTS := resolveNetworkPeriod(period, now)

	var persistedTotals core.NetworkTrafficTotals
	var dailyRows []core.NetworkDailyTraffic
	if state != nil {
		if db, ok := state.GetDB().(core.NetworkTrafficDB); ok && db != nil {
			var err error
			persistedTotals, dailyRows, err = db.LoadNetworkTrafficSummary(fromDayTS, toDayTS)
			if err != nil && !errors.Is(err, core.ErrDatabaseUnavailable) {
				return nil, err
			}
		}
	}

	col.mu.Lock()
	curIn := col.sessionInbound.Load()
	curOut := col.sessionOutbound.Load()
	curConn := col.totalConnections.Load()

	var pendingIn, pendingOut, pendingConn uint64
	if curIn > col.flushedIn {
		pendingIn = curIn - col.flushedIn
	}
	if curOut > col.flushedOut {
		pendingOut = curOut - col.flushedOut
	}
	if curConn > col.flushedConns {
		pendingConn = curConn - col.flushedConns
	}

	samplesCopy := make([]*pb.NetworkTrafficSample, len(col.samples))
	for i, s := range col.samples {
		samplesCopy[i] = &pb.NetworkTrafficSample{
			Timestamp:         s.Timestamp,
			InboundRateBps:    s.InboundRateBps,
			OutboundRateBps:   s.OutboundRateBps,
			ActiveConnections: s.ActiveConnections,
			ActiveRequests:    s.ActiveRequests,
		}
	}
	curInRate := col.curInRateBps
	curOutRate := col.curOutRateBps
	peakInRate := col.peakInRateBps
	peakOutRate := col.peakOutRateBps
	interfaces, socketStates := col.readOSNetStatsLocked(now)
	col.mu.Unlock()

	todayDayTS := core.UTCStartOfDayMillis(now.UnixMilli())
	dailyMap := make(map[int64]*pb.NetworkDailyTraffic, len(dailyRows)+1)
	for _, row := range dailyRows {
		dailyMap[row.DayTS] = &pb.NetworkDailyTraffic{
			DayTs:            row.DayTS,
			InboundBytes:     row.InboundBytes,
			OutboundBytes:    row.OutboundBytes,
			TotalConnections: row.TotalConnections,
		}
	}
	if (fromDayTS == 0 || todayDayTS >= fromDayTS) && (toDayTS == 0 || todayDayTS <= toDayTS) {
		todayEntry, ok := dailyMap[todayDayTS]
		if !ok {
			todayEntry = &pb.NetworkDailyTraffic{DayTs: todayDayTS}
			dailyMap[todayDayTS] = todayEntry
		}
		todayEntry.InboundBytes += pendingIn
		todayEntry.OutboundBytes += pendingOut
		todayEntry.TotalConnections += pendingConn
	}

	dailyList := make([]*pb.NetworkDailyTraffic, 0, len(dailyMap))
	var periodIn, periodOut uint64
	for _, item := range dailyMap {
		periodIn += item.InboundBytes
		periodOut += item.OutboundBytes
		dailyList = append(dailyList, item)
	}
	sort.Slice(dailyList, func(i, j int) bool {
		return dailyList[i].DayTs < dailyList[j].DayTs
	})

	return &pb.NetworkTrafficDetailsResponse{
		TotalInboundBytes:     persistedTotals.InboundBytes + pendingIn,
		TotalOutboundBytes:    persistedTotals.OutboundBytes + pendingOut,
		SessionInboundBytes:   curIn,
		SessionOutboundBytes:  curOut,
		PeriodInboundBytes:    periodIn,
		PeriodOutboundBytes:   periodOut,
		CurrentInboundRateBps: curInRate,
		CurrentOutboundRateBps: curOutRate,
		PeakInboundRateBps:    peakInRate,
		PeakOutboundRateBps:   peakOutRate,
		ActiveConnections:     clampNonNegativeUint64(col.activeConnections.Load()),
		PeakActiveConnections: col.peakActiveConnections.Load(),
		TotalConnections:      persistedTotals.TotalConnections + pendingConn,
		ActiveRequests:        clampNonNegativeUint64(col.activeRequests.Load()),
		Period:                normalizedPeriod,
		FromTs:                fromTS,
		ToTs:                  toTS,
		Samples:               samplesCopy,
		Daily:                 dailyList,
		Interfaces:            interfaces,
		SocketStates:          socketStates,
		UpdatedAt:             now.UnixMilli(),
	}, nil
}

func (col *networkCollector) readOSNetStatsLocked(now time.Time) ([]*pb.NetworkInterfaceStat, []*pb.NetworkSocketStateCount) {
	if !col.osCachedAt.IsZero() && now.Sub(col.osCachedAt) < networkOSCacheWindow {
		return cloneProtoMessages(col.osInterfaces), cloneProtoMessages(col.osSocketStates)
	}

	var ifaces []*pb.NetworkInterfaceStat
	if counters, err := gonet.IOCounters(true); err == nil {
		for _, item := range counters {
			if strings.TrimSpace(item.Name) == "" {
				continue
			}
			ifaces = append(ifaces, &pb.NetworkInterfaceStat{
				Name:        item.Name,
				BytesSent:   item.BytesSent,
				BytesRecv:   item.BytesRecv,
				PacketsSent: item.PacketsSent,
				PacketsRecv: item.PacketsRecv,
				Errin:       item.Errin,
				Errout:      item.Errout,
				Dropin:      item.Dropin,
				Dropout:     item.Dropout,
			})
		}
		sort.Slice(ifaces, func(i, j int) bool {
			left := ifaces[i].BytesSent + ifaces[i].BytesRecv
			right := ifaces[j].BytesSent + ifaces[j].BytesRecv
			if left != right {
				return left > right
			}
			return ifaces[i].Name < ifaces[j].Name
		})
	}

	var states []*pb.NetworkSocketStateCount
	if conns, err := gonet.Connections("tcp"); err == nil {
		counts := make(map[string]uint64, 8)
		for _, conn := range conns {
			statusName := strings.TrimSpace(conn.Status)
			if statusName == "" {
				statusName = "NONE"
			}
			counts[statusName]++
		}
		for statusName, cnt := range counts {
			states = append(states, &pb.NetworkSocketStateCount{
				Status: statusName,
				Count:  cnt,
			})
		}
		sort.Slice(states, func(i, j int) bool {
			if states[i].Count != states[j].Count {
				return states[i].Count > states[j].Count
			}
			return states[i].Status < states[j].Status
		})
	}

	col.osCachedAt = now
	col.osInterfaces = ifaces
	col.osSocketStates = states
	return cloneProtoMessages(ifaces), cloneProtoMessages(states)
}

func cloneProtoMessages[T proto.Message](items []T) []T {
	out := make([]T, len(items))
	for i, item := range items {
		if cloned := proto.Clone(item); cloned != nil {
			out[i] = cloned.(T)
		}
	}
	return out
}

func resolveNetworkPeriod(period string, now time.Time) (normalized string, fromDayTS, toDayTS, fromTS, toTS int64) {
	nowMs := now.UnixMilli()
	todayDay := core.UTCStartOfDayMillis(nowMs)
	toDayTS = todayDay
	toTS = nowMs
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "24h", "1d":
		normalized = "24h"
		fromTS = now.Add(-24 * time.Hour).UnixMilli()
		fromDayTS = core.UTCStartOfDayMillis(fromTS)
	case "7d":
		normalized = "7d"
		fromDayTS = todayDay - 6*24*int64(time.Hour/time.Millisecond)
		fromTS = fromDayTS
	case "90d":
		normalized = "90d"
		fromDayTS = todayDay - 89*24*int64(time.Hour/time.Millisecond)
		fromTS = fromDayTS
	case "all":
		normalized = "all"
		fromDayTS = 0
		fromTS = 0
	default:
		normalized = "30d"
		fromDayTS = todayDay - 29*24*int64(time.Hour/time.Millisecond)
		fromTS = fromDayTS
	}
	return normalized, fromDayTS, toDayTS, fromTS, toTS
}

func updatePeakUint64(target *atomic.Uint64, candidate uint64) {
	for {
		prev := target.Load()
		if candidate <= prev {
			return
		}
		if target.CompareAndSwap(prev, candidate) {
			return
		}
	}
}

func clampNonNegativeUint64(v int64) uint64 {
	if v <= 0 {
		return 0
	}
	return uint64(v)
}

// GetNetworkTraffic returns manager-only network bandwidth, totals, daily rollups, and host NIC metrics.
func GetNetworkTraffic(c fiber.Ctx, state *core.AppState) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	payload, err := defaultNetworkCollector.buildDetails(state, c.Query("period"), time.Now())
	if err != nil {
		return fiber.ErrInternalServerError
	}
	return protohttp.Write(c, payload)
}
