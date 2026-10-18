/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/storage/index"
	"renop/pkg/testutil"
)

func TestDeduplicateExistingRefreshesIndexAndDB(t *testing.T) {
	storageRoot := testutil.TempDir(t)
	repoRoot := filepath.Join(storageRoot, "releases", "com", "example", "demo", "1.0.0")
	require.NoError(t, os.MkdirAll(repoRoot, 0o755))

	payload := bytes.Repeat([]byte("dedup-payload-"), 128)
	first := filepath.Join(repoRoot, "a.jar")
	second := filepath.Join(repoRoot, "b.jar")
	require.NoError(t, os.WriteFile(first, payload, 0o600))
	require.NoError(t, os.WriteFile(second, payload, 0o600))

	firstTime := time.Unix(1700000100, 0).UTC()
	secondTime := time.Unix(1700000200, 0).UTC()
	require.NoError(t, os.Chtimes(first, firstTime, firstTime))
	require.NoError(t, os.Chtimes(second, secondTime, secondTime))

	db, err := database.InitDB(config.DatabaseConfig{
		Driver: "sqlite3",
		Dsn:    filepath.Join(testutil.TempDir(t), "dedup.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	state := core.NewAppState()
	cfg := config.DefaultConfig()
	cfg.StoragePath = storageRoot
	cfg.Maven.Repositories = map[string]*config.Repository{
		"releases": {Name: "releases", Format: config.RepositoryFormatMaven},
	}
	state.Inner.Config.Store(cfg)
	state.Inner.DB = db
	state.Inner.FileIndex = index.NewFileIndex()
	require.NoError(t, state.Inner.FileIndex.AttachPersistentStore(db))

	firstSlash := filepath.ToSlash(first)
	secondSlash := filepath.ToSlash(second)
	state.Inner.FileIndex.InsertFile(firstSlash, index.FileInfo{Size: int64(len(payload)), ModTime: firstTime.UnixNano()})
	state.Inner.FileIndex.InsertFile(secondSlash, index.FileInfo{Size: int64(len(payload)), ModTime: secondTime.UnixNano()})

	DeduplicateExisting(context.Background(), state)

	infoSecond, err := os.Stat(second)
	require.NoError(t, err)
	rec, found, err := db.GetStorageFile(secondSlash)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, infoSecond.Size(), rec.Size)
	require.Equal(t, infoSecond.ModTime().UnixNano(), rec.ModTime)
}
