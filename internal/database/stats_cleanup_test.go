/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/pkg/testutil"
)

func TestCleanupRetainsRecentLogs(t *testing.T) {
	db, err := InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "cleanup.db")})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	now := time.Now().UnixMilli()
	old := now - int64(31*24*time.Hour/time.Millisecond)
	for _, record := range []struct {
		id        string
		createdAt int64
	}{{"old", old}, {"recent", now}} {
		_, err := db.Exec("INSERT INTO traffic_deduction_logs (id, payload, created_at) VALUES (?, '', ?)", record.id, record.createdAt)
		require.NoError(t, err)
	}
	stats, err := db.GetDatabaseStats()
	require.NoError(t, err)
	require.Positive(t, stats.ReclaimableRows)
	result, err := db.CleanupUnimportantData()
	require.NoError(t, err)
	require.Positive(t, result.CleanedRows)
	var remaining string
	require.NoError(t, db.QueryRow("SELECT id FROM traffic_deduction_logs").Scan(&remaining))
	require.Equal(t, "recent", remaining)
}

func TestCleanupPreservesRetirementWindowAndRecentSystemLogs(t *testing.T) {
	db := newAccountRetirementDB(t)
	now := time.Now().UnixMilli()
	old := now - int64(31*24*time.Hour/time.Millisecond)
	for _, entry := range []*core.AuditLogEntry{
		{Username: "alice", Operator: "alice", Action: "LOGIN", CreatedAt: old},
		{Username: "active", Operator: "active", Action: "LOGIN", CreatedAt: old},
		{Kind: "system", Action: "DIAGNOSTIC", CreatedAt: now},
	} {
		require.NoError(t, db.SaveAuditLog(entry))
	}
	require.NoError(t, db.RetireAccount("alice", now))
	_, err := db.CleanupUnimportantData()
	require.NoError(t, err)
	var retained int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE username = 'alice'").Scan(&retained))
	require.Equal(t, 1, retained)
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE username = 'active'").Scan(&retained))
	require.Zero(t, retained)
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE kind = 'system'").Scan(&retained))
	require.Equal(t, 1, retained)
}

func TestCleanupReportsDatabaseErrors(t *testing.T) {
	db, err := InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "closed.db")})
	require.NoError(t, err)
	require.NoError(t, db.Close())
	_, err = db.GetDatabaseStats()
	require.Error(t, err)
	_, err = db.CleanupUnimportantData()
	require.Error(t, err)
}
