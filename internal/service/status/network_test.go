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
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"

	"github.com/404Setup/RenoP/pkg/pb"
)

func resetDefaultNetworkCollectorForTest() {
	defaultNetworkCollector.mu.Lock()
	defer defaultNetworkCollector.mu.Unlock()
	defaultNetworkCollector.sessionInbound.Store(0)
	defaultNetworkCollector.sessionOutbound.Store(0)
	defaultNetworkCollector.totalConnections.Store(0)
	defaultNetworkCollector.wrappedListeners.Store(0)
	defaultNetworkCollector.activeConnections.Store(0)
	defaultNetworkCollector.activeRequests.Store(0)
	defaultNetworkCollector.peakActiveConnections.Store(0)
	defaultNetworkCollector.lastSampleTime = time.Time{}
	defaultNetworkCollector.lastSampleIn = 0
	defaultNetworkCollector.lastSampleOut = 0
	defaultNetworkCollector.curInRateBps = 0
	defaultNetworkCollector.curOutRateBps = 0
	defaultNetworkCollector.peakInRateBps = 0
	defaultNetworkCollector.peakOutRateBps = 0
	defaultNetworkCollector.flushedIn = 0
	defaultNetworkCollector.flushedOut = 0
	defaultNetworkCollector.flushedConns = 0
	defaultNetworkCollector.samples = defaultNetworkCollector.samples[:0]
}

func TestNetworkTelemetryWrapListenerFlushAndRoutes(t *testing.T) {
	resetDefaultNetworkCollectorForTest()
	t.Cleanup(resetDefaultNetworkCollectorForTest)

	dir := t.TempDir()
	db, err := database.InitDB(config.DatabaseConfig{
		Driver: "sqlite",
		Dsn:    filepath.Join(dir, "network.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	state := core.NewAppState()
	cfg := config.DefaultConfig()
	cfg.StoragePath = filepath.Join(dir, "storage")
	state.Inner.Config.Store(cfg)
	state.Inner.DB = db

	// Seed an older day row to test period queries ("24h" vs "7d" vs "all").
	now := time.Now().UTC()
	fiveDaysAgoDay := core.UTCStartOfDayMillis(now.Add(-5 * 24 * time.Hour).UnixMilli())
	fortyDaysAgoDay := core.UTCStartOfDayMillis(now.Add(-40 * 24 * time.Hour).UnixMilli())
	require.NoError(t, db.FlushNetworkTraffic(1000, 2000, 5, fiveDaysAgoDay, fiveDaysAgoDay))
	require.NoError(t, db.FlushNetworkTraffic(500, 700, 2, fortyDaysAgoDay, fortyDaysAgoDay))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	wrapped := WrapListener(ln)
	defer func() { _ = wrapped.Close() }()

	doneAccept := make(chan struct{})
	go func() {
		defer close(doneAccept)
		conn, acceptErr := wrapped.Accept()
		if acceptErr != nil {
			return
		}
		buf := make([]byte, 64)
		n, _ := conn.Read(buf)
		_, _ = conn.Write([]byte("reply:" + string(buf[:n])))
		// Closing twice must not underflow activeConnections.
		_ = conn.Close()
		_ = conn.Close()
	}()

	clientConn, err := net.Dial("tcp", wrapped.Addr().String())
	require.NoError(t, err)
	_, err = clientConn.Write([]byte("hello-wire"))
	require.NoError(t, err)
	replyBuf, err := io.ReadAll(clientConn)
	require.NoError(t, err)
	_ = clientConn.Close()
	<-doneAccept

	require.Equal(t, "reply:hello-wire", string(replyBuf))
	require.Equal(t, int64(0), defaultNetworkCollector.activeConnections.Load())
	require.GreaterOrEqual(t, defaultNetworkCollector.sessionInbound.Load(), uint64(len("hello-wire")))
	require.GreaterOrEqual(t, defaultNetworkCollector.sessionOutbound.Load(), uint64(len("reply:hello-wire")))
	require.Equal(t, uint64(1), defaultNetworkCollector.totalConnections.Load())
	require.GreaterOrEqual(t, defaultNetworkCollector.peakActiveConnections.Load(), uint64(1))

	// Sample two ticks spaced by 1s to compute bandwidth rates.
	base := time.Now()
	defaultNetworkCollector.sampleTick(base)
	defaultNetworkCollector.sessionInbound.Add(2048)
	defaultNetworkCollector.sessionOutbound.Add(4096)
	defaultNetworkCollector.sampleTick(base.Add(time.Second))

	// Flush telemetry to DB and check totals persist cleanly.
	require.NoError(t, FlushNetworkTraffic(state))

	// Expose status API behind simple test user context injector.
	app := fiber.New()
	app.Use(NetworkRequestMiddleware())
	app.Use(func(c fiber.Ctx) error {
		switch c.Get("X-Test-Role") {
		case "manager":
			c.Locals("user", &config.User{Username: "admin", Roles: []string{"manager"}})
		case "user":
			c.Locals("user", &config.User{Username: "alice", Roles: []string{"base"}})
		}
		return c.Next()
	})
	SetupRoutes(app.Group("/api"), state)

	// Guest and normal user are rejected from /api/status/network.
	for _, tc := range []struct {
		role   string
		status int
	}{
		{"", http.StatusUnauthorized},
		{"user", http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/status/network", nil)
		if tc.role != "" {
			req.Header.Set("X-Test-Role", tc.role)
		}
		resp, err := app.Test(req)
		require.NoError(t, err)
		_ = resp.Body.Close()
		require.Equal(t, tc.status, resp.StatusCode)
	}

	// Guest /api/status/instance omits network metrics.
	guestInstReq := httptest.NewRequest(http.MethodGet, "/api/status/instance", nil)
	guestInstResp, err := app.Test(guestInstReq)
	require.NoError(t, err)
	guestInstRaw, _ := io.ReadAll(guestInstResp.Body)
	_ = guestInstResp.Body.Close()
	require.Equal(t, http.StatusOK, guestInstResp.StatusCode)
	var guestInst pb.InstanceStatus
	require.NoError(t, proto.Unmarshal(guestInstRaw, &guestInst))
	require.Zero(t, guestInst.NetworkInboundBytes)
	require.Zero(t, guestInst.NetworkOutboundBytes)

	// Manager /api/status/instance includes cumulative network totals & live rate.
	mgrInstReq := httptest.NewRequest(http.MethodGet, "/api/status/instance", nil)
	mgrInstReq.Header.Set("X-Test-Role", "manager")
	mgrInstResp, err := app.Test(mgrInstReq)
	require.NoError(t, err)
	mgrInstRaw, _ := io.ReadAll(mgrInstResp.Body)
	_ = mgrInstResp.Body.Close()
	require.Equal(t, http.StatusOK, mgrInstResp.StatusCode)
	var mgrInst pb.InstanceStatus
	require.NoError(t, proto.Unmarshal(mgrInstRaw, &mgrInst))
	require.Greater(t, mgrInst.NetworkInboundBytes, uint64(3000))
	require.Greater(t, mgrInst.NetworkOutboundBytes, uint64(6000))
	require.Greater(t, mgrInst.NetworkInboundRateBps, uint64(0))
	require.Greater(t, mgrInst.NetworkOutboundRateBps, uint64(0))

	// Manager /api/status/network?period=7d excludes the 40-day-old row from period totals/daily.
	netReq := httptest.NewRequest(http.MethodGet, "/api/status/network?period=7d", nil)
	netReq.Header.Set("X-Test-Role", "manager")
	netResp, err := app.Test(netReq)
	require.NoError(t, err)
	netRaw, _ := io.ReadAll(netResp.Body)
	_ = netResp.Body.Close()
	require.Equal(t, http.StatusOK, netResp.StatusCode)
	var details pb.NetworkTrafficDetailsResponse
	require.NoError(t, proto.Unmarshal(netRaw, &details))
	require.Equal(t, "7d", details.Period)
	require.Greater(t, details.TotalInboundBytes, details.PeriodInboundBytes)
	require.Equal(t, details.PeriodInboundBytes+500, details.TotalInboundBytes)
	require.Equal(t, details.PeriodOutboundBytes+700, details.TotalOutboundBytes)
	require.Len(t, details.Samples, 2)
	require.GreaterOrEqual(t, len(details.Daily), 2)
	require.Greater(t, details.PeakInboundRateBps, uint64(0))
	require.Greater(t, details.TotalConnections, uint64(5))
}
