/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database_test

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/pkg/testutil"

	"github.com/stretchr/testify/require"
)

func TestFlushNetworkTrafficAccumulatesAtomicallyAcrossConcurrentSQLiteWriters(t *testing.T) {
	dsn := filepath.Join(testutil.TempDir(t), "network-traffic.db")
	db1, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite3", Dsn: dsn})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db1.Close() })

	db2, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite3", Dsn: dsn})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db2.Close() })

	dayTS := core.UTCStartOfDayMillis(time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC).UnixMilli())

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := range 20 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			target := db1
			if idx%2 == 1 {
				target = db2
			}
			errs <- target.FlushNetworkTraffic(100, 250, 2, dayTS, dayTS+int64(idx*1000))
		}(i)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		require.NoError(t, err)
	}

	totals, daily, err := db1.LoadNetworkTrafficSummary(dayTS, dayTS)
	require.NoError(t, err)
	require.Equal(t, uint64(2000), totals.InboundBytes)
	require.Equal(t, uint64(5000), totals.OutboundBytes)
	require.Equal(t, uint64(40), totals.TotalConnections)
	require.Len(t, daily, 1)
	require.Equal(t, uint64(2000), daily[0].InboundBytes)
	require.Equal(t, uint64(5000), daily[0].OutboundBytes)
	require.Equal(t, uint64(40), daily[0].TotalConnections)
}
