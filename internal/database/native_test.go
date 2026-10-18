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
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/database/drivercheck"
	"renop/pkg/testutil"
)

func TestNativeResourcePermissionsAndReview(t *testing.T) {
	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "native.db"), MaxOpenConns: 1, MaxIdleConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := drivercheck.CheckNativeResources(db, "unit"); err != nil {
		t.Fatal(err)
	}
}

func TestNativeResourceDeletionRemovesLocksAndRollsBackOnFailure(t *testing.T) {
	for _, failCleanup := range []bool{false, true} {
		t.Run(map[bool]string{false: "remove locks", true: "rollback cleanup failure"}[failCleanup], func(t *testing.T) {
			db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "native-delete.db"), MaxOpenConns: 1})
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, db.Close()) })
			require.NoError(t, db.SaveToken(&core.AccessToken{Name: "owner", Permissions: []string{"base", "canupdate:native-delete"}}))
			_, err = db.CreateNativeResource("native-delete", config.RepositoryFormatConda, "example", "owner", time.Now().UnixMilli())
			require.NoError(t, err)
			require.NoError(t, db.SetResourceLock(&core.ResourceLock{Format: "conda", Repository: "native-delete", Name: "example",
				Source: core.ResourceLockSystem, Mode: core.ResourceLockRead, Reason: "abuse", LockedAt: time.Now().UnixMilli()}, "", ""))
			if failCleanup {
				_, err = db.Exec(`CREATE TRIGGER deny_lock_cleanup BEFORE DELETE ON resource_locks BEGIN SELECT RAISE(ABORT, 'cleanup failed'); END`)
				require.NoError(t, err)
			}
			err = db.DeleteNativeResource("native-delete", "example", "owner")
			if failCleanup {
				require.Error(t, err)
				require.NoError(t, db.CheckNativePermission("native-delete", "example", "owner", core.NativePermissionOwner))
			} else {
				require.NoError(t, err)
				var count int
				require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM resource_locks WHERE format = 'conda' AND repository = 'native-delete' AND resource_name = 'example'`).Scan(&count))
				require.Zero(t, count)
			}
		})
	}
}
