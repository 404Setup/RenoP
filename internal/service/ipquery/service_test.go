/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package ipquery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	atomic2 "sync/atomic/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"
)

func newTestState(t *testing.T, cfg config.Config) *core.AppState {
	dbFile := filepath.Join(testutil.TempDir(t), "ip_test.db")
	db, err := database.InitDB(config.DatabaseConfig{
		Driver:       "sqlite3",
		Dsn:          dbFile,
		MaxOpenConns: 5,
		MaxIdleConns: 5,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var cfgAtomic atomic2.Value[*config.Config]
	cfgAtomic.Store(&cfg)

	return &core.AppState{
		Inner: &core.AppStateInner{
			DB:     db,
			Config: &cfgAtomic,
		},
	}
}

func TestConcurrentIPLookupsCoalesceAndDoNotShareMutableResponses(t *testing.T) {
	var calls atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		_, _ = w.Write([]byte(`{"countryCode":"US","city":"Chicago"}`))
	}))
	defer server.Close()
	cfg := config.DefaultConfig()
	cfg.IPDatabase = config.IPDatabaseConfig{Mode: "api", Vendor: "custom", APIEndpoint: server.URL + "/%s", CacheTTLSeconds: 60}
	service, err := NewService(newTestState(t, *cfg))
	require.NoError(t, err)
	var wait sync.WaitGroup
	results := make([]*pb.IPQueryResponse, 24)
	errors := make([]error, len(results))
	for index := range results {
		wait.Go(func() {
			results[index], errors[index] = service.QueryIP(context.Background(), "8.8.8.8")
		})
	}
	<-started
	time.Sleep(30 * time.Millisecond)
	close(release)
	wait.Wait()
	for _, err := range errors {
		require.NoError(t, err)
	}
	require.Equal(t, int32(1), calls.Load())
	results[0].City = "changed"
	require.Equal(t, "Chicago", results[1].City)
}

func TestAPIModeVendorIsolatedCache(t *testing.T) {
	var vendor1Calls, vendor2Calls atomic.Int32

	ts1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vendor1Calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status": "success",
			"country": "United States",
			"countryCode": "US",
			"regionName": "California",
			"city": "Mountain View",
			"isp": "VendorOne ISP"
		}`))
	}))
	t.Cleanup(ts1.Close)

	ts2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vendor2Calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status": "success",
			"country": "Japan",
			"countryCode": "JP",
			"regionName": "Tokyo",
			"city": "Tokyo",
			"isp": "VendorTwo ISP"
		}`))
	}))
	t.Cleanup(ts2.Close)

	baseCfg := config.Config{
		IPDatabase: config.IPDatabaseConfig{
			Mode:            "api",
			Vendor:          "vendor1",
			APIEndpoint:     ts1.URL + "/%s",
			CacheTTLSeconds: 3600,
		},
	}
	state := newTestState(t, baseCfg)
	svc, err := NewService(state)
	require.NoError(t, err)

	// 1. First query to vendor1: hits API
	resp1, err := svc.QueryIP(context.Background(), "8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, "8.8.8.8", resp1.Ip)
	require.Equal(t, "United States", resp1.Country)
	require.Equal(t, "Mountain View", resp1.City)
	require.Equal(t, "VendorOne ISP", resp1.Isp)
	require.Equal(t, "api", resp1.Source)
	require.Equal(t, "vendor1", resp1.Vendor)
	require.Equal(t, int32(1), vendor1Calls.Load())

	// 2. Second query for same IP and vendor1: hits database cache!
	resp2, err := svc.QueryIP(context.Background(), "8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, "cache", resp2.Source)
	require.Equal(t, "vendor1", resp2.Vendor)
	require.Equal(t, "United States", resp2.Country)
	require.Equal(t, int32(1), vendor1Calls.Load()) // no extra call

	// 3. Switch vendor to vendor2: cache must be isolated!
	cfg2 := baseCfg
	cfg2.IPDatabase.Vendor = "vendor2"
	cfg2.IPDatabase.APIEndpoint = ts2.URL + "/%s"
	state.Inner.Config.Store(&cfg2)

	// Query same IP under vendor2: must call vendor2 API, NOT return vendor1's cache!
	resp3, err := svc.QueryIP(context.Background(), "8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, "8.8.8.8", resp3.Ip)
	require.Equal(t, "Japan", resp3.Country)
	require.Equal(t, "Tokyo", resp3.City)
	require.Equal(t, "VendorTwo ISP", resp3.Isp)
	require.Equal(t, "api", resp3.Source)
	require.Equal(t, "vendor2", resp3.Vendor)
	require.Equal(t, int32(1), vendor2Calls.Load())

	// 4. Query again under vendor2: hits vendor2's cache!
	resp4, err := svc.QueryIP(context.Background(), "8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, "cache", resp4.Source)
	require.Equal(t, "vendor2", resp4.Vendor)
	require.Equal(t, "Japan", resp4.Country)
	require.Equal(t, int32(1), vendor2Calls.Load())

	// 5. Switch back to vendor1: vendor1's cache is still intact and returned!
	state.Inner.Config.Store(&baseCfg)
	resp5, err := svc.QueryIP(context.Background(), "8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, "cache", resp5.Source)
	require.Equal(t, "vendor1", resp5.Vendor)
	require.Equal(t, "United States", resp5.Country)
	require.Equal(t, int32(1), vendor1Calls.Load()) // vendor1 API still wasn't called again!
}

func TestAPIModeCacheExpiration(t *testing.T) {
	var calls atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"country": "Germany", "city": "Frankfurt"}`))
	}))
	t.Cleanup(ts.Close)

	baseCfg := config.Config{
		IPDatabase: config.IPDatabaseConfig{
			Mode:            "api",
			Vendor:          "custom",
			APIEndpoint:     ts.URL + "/%s",
			CacheTTLSeconds: 1, // 1 second TTL
		},
	}
	state := newTestState(t, baseCfg)
	svc, err := NewService(state)
	require.NoError(t, err)

	// Call 1: misses cache
	r1, err := svc.QueryIP(context.Background(), "1.2.3.4")
	require.NoError(t, err)
	require.Equal(t, "api", r1.Source)
	require.Equal(t, int32(1), calls.Load())

	// Call 2: within TTL, hits cache
	r2, err := svc.QueryIP(context.Background(), "1.2.3.4")
	require.NoError(t, err)
	require.Equal(t, "cache", r2.Source)
	require.Equal(t, int32(1), calls.Load())

	// Artificially expire the cache record in the database
	err = state.GetDB().SaveCachedIP(&core.IPCacheRecord{
		Vendor:    apiCacheVendor(svc.getConfig(), "en-US"),
		IP:        "1.2.3.4",
		Country:   "Germany",
		City:      "Frankfurt",
		ExpiresAt: time.Now().UnixMilli() - 1000,
	})
	require.NoError(t, err)

	// Call 3: expired, queries API again!
	r3, err := svc.QueryIP(context.Background(), "1.2.3.4")
	require.NoError(t, err)
	require.Equal(t, "api", r3.Source)
	require.Equal(t, int32(2), calls.Load())
}

func TestUploadMMDBRejectsInvalidBytes(t *testing.T) {
	baseCfg := config.Config{
		IPDatabase: config.IPDatabaseConfig{
			Mode: "disabled",
		},
	}
	state := newTestState(t, baseCfg)
	svc, err := NewService(state)
	require.NoError(t, err)

	err = svc.UploadMMDB("corrupt.mmdb", []byte("not a valid mmdb"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid MMDB")
}

func TestIPCacheInvalidatesWhenSameVendorConfigurationChanges(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		if request.URL.Path == "/unsafe/8.8.8.8" {
			_, _ = response.Write([]byte(`{"countryCode":"DE","proxy":true}`))
			return
		}
		_, _ = response.Write([]byte(`{"countryCode":"US"}`))
	}))
	t.Cleanup(server.Close)
	cfg := config.DefaultConfig()
	cfg.IPDatabase = config.IPDatabaseConfig{Mode: "api", Vendor: "custom", APIEndpoint: server.URL + "/safe/%s", CacheTTLSeconds: 3600}
	state := newTestState(t, *cfg)
	service, err := NewService(state)
	require.NoError(t, err)
	result, err := service.QueryIP(t.Context(), "8.8.8.8")
	require.NoError(t, err)
	require.False(t, result.Proxy)
	updated := cfg.DeepCopy()
	updated.IPDatabase.APIEndpoint = server.URL + "/unsafe/%s"
	state.Inner.Config.Store(updated)
	result, err = service.QueryIP(t.Context(), "8.8.8.8")
	require.NoError(t, err)
	require.True(t, result.Proxy)
	require.Equal(t, "DE", result.CountryCode)
	updated = updated.DeepCopy()
	updated.IPDatabase.APIKey = "new-credential"
	state.Inner.Config.Store(updated)
	_, err = service.QueryIP(t.Context(), "8.8.8.8")
	require.NoError(t, err)
	require.Equal(t, int32(3), calls.Load())
}

func TestQueryIPPrivateAndLoopbackWithoutNetwork(t *testing.T) {
	baseCfg := config.Config{
		IPDatabase: config.IPDatabaseConfig{
			Mode:   "api",
			Vendor: "ip-api",
		},
	}
	state := newTestState(t, baseCfg)
	svc, err := NewService(state)
	require.NoError(t, err)

	privateIPs := []string{
		"127.0.0.1",
		"10.0.0.1",
		"192.168.1.1",
		"172.16.0.1",
		"169.254.169.254",
		"::1",
	}

	for _, ip := range privateIPs {
		resp, err := svc.QueryIP(context.Background(), ip)
		require.NoError(t, err)
		require.Equal(t, ip, resp.Ip)
		require.Equal(t, "private", resp.Source)
		require.Equal(t, "LAN", resp.CountryCode)
	}
}

func TestUpdateSettingsValidatesEndpoint(t *testing.T) {
	baseCfg := config.Config{
		IPDatabase: config.IPDatabaseConfig{
			Mode: "api",
		},
	}
	state := newTestState(t, baseCfg)
	svc, err := NewService(state)
	require.NoError(t, err)

	err = svc.UpdateSettings(&pb.IPDatabaseConfig{
		ApiEndpoint: "ftp://malicious.host/exploit",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "valid http or https URL")

	err = svc.UpdateSettings(&pb.IPDatabaseConfig{
		ApiEndpoint: "javascript:alert(1)",
	})
	require.Error(t, err)

	err = svc.UpdateSettings(&pb.IPDatabaseConfig{
		ApiEndpoint: "https://api.custom.com/json/%s",
	})
	require.NoError(t, err)
	require.Equal(t, "https://api.custom.com/json/%s", svc.getConfig().APIEndpoint)
}

func TestVendorRiskLabelsAndNetworkAreCached(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte(`{"country":"Example","country_code":"EX","security":{"is_proxy":true,"is_abuser":true,"is_datacenter":true},"asn":{"route":"8.8.8.0/24"}}`))
	}))
	defer server.Close()
	state := newTestState(t, config.Config{IPDatabase: config.IPDatabaseConfig{Mode: "api", Vendor: "custom", APIEndpoint: server.URL + "/%s", CacheTTLSeconds: 3600}})
	service, err := NewService(state)
	require.NoError(t, err)
	for range 2 {
		result, err := service.QueryIP(context.Background(), "8.8.8.8")
		require.NoError(t, err)
		require.True(t, result.Proxy)
		require.True(t, result.Abuse)
		require.True(t, result.Hosting)
		require.Equal(t, "8.8.8.0/24", result.Network)
	}
}

func TestVendorLocalizedFieldsDoNotLeakBetweenLanguages(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		_, _ = writer.Write([]byte(`{"country":{"names":{"ja":"日本","de":"Japan"}},"city":{"ja":"東京","de":"Tokio"},"country_code":"JP"}`))
	}))
	t.Cleanup(server.Close)
	state := newTestState(t, config.Config{IPDatabase: config.IPDatabaseConfig{Mode: "api", Vendor: "custom", APIEndpoint: server.URL + "/%s", CacheTTLSeconds: 60}})
	service, err := NewService(state)
	require.NoError(t, err)
	for _, language := range []string{"ja-JP", "de-DE", "ja-JP", "de-DE"} {
		result, err := service.QueryIPLanguage(context.Background(), "8.8.8.8", language)
		require.NoError(t, err)
		require.Equal(t, "custom", result.Vendor)
		if language == "ja-JP" {
			require.Equal(t, "日本", result.Country)
			require.Equal(t, "東京", result.City)
		} else {
			require.Equal(t, "Japan", result.Country)
			require.Equal(t, "Tokio", result.City)
		}
	}
	require.Equal(t, int32(2), calls.Load())
}
