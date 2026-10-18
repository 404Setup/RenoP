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
	"strings"
	"testing"

	"renop/internal/config"
	"renop/internal/database"
	"renop/internal/storage/index"
	"renop/pkg/testutil"

	"github.com/stretchr/testify/require"
)

func TestFileIndexPersistsAllFilesAndS3MetadataToDatabase(t *testing.T) {
	cfg := config.DatabaseConfig{
		Driver: "sqlite3",
		Dsn:    filepath.Join(testutil.TempDir(t), "storage-files.db"),
	}
	db, err := database.InitDB(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	idx := index.NewFileIndex()
	require.NoError(t, idx.AttachPersistentStore(db))

	fileOne := "storage/releases/com/example/app-1.0.jar"
	fileTwo := "storage/releases/com/example/app-1.0.pom"
	idx.EnsureParentDirs(fileOne)
	idx.InsertFile(fileOne, index.FileInfo{Size: 1024, ModTime: 111})
	idx.InsertFile(fileTwo, index.FileInfo{Size: 256, ModTime: 222})

	digest := strings.Repeat("a", 64)
	contentKey := "bucket\x00releases/com/example/app-1.0.jar"
	idx.PutContent(contentKey, index.ContentInfo{
		Digest:        digest,
		ETag:          "etag-1",
		Size:          1024,
		ObjectSize:    97,
		ModTime:       111,
		Reference:     true,
		PreservedTime: true,
	})
	garbageKey := "bucket\x00" + strings.Repeat("b", 64)
	idx.MarkContentGarbage(garbageKey, 500)

	// Recreate a fresh empty FileIndex (as if restarting without index.json) and hydrate from DB.
	restarted := index.NewFileIndex()
	require.NoError(t, restarted.AttachPersistentStore(db))

	require.True(t, restarted.HasFile(fileOne))
	info, ok := restarted.GetFileInfo(fileOne)
	require.True(t, ok)
	require.Equal(t, int64(1024), info.Size)
	require.Equal(t, int64(111), info.ModTime)
	require.True(t, restarted.HasDir("storage/releases/com/example"))

	cInfo, ok := restarted.GetContent(contentKey)
	require.True(t, ok)
	require.Equal(t, digest, cInfo.Digest)
	require.True(t, cInfo.Reference)
	require.Equal(t, int64(1024), cInfo.Size)

	gList := restarted.ContentGarbage("bucket", 10, 1000)
	require.Len(t, gList, 1)
	require.Equal(t, strings.Repeat("b", 64), gList[0].Digest)

	// Delete fileOne + prefix cleanup
	restarted.RemoveFile(fileOne)
	restarted.RemoveContent(contentKey)
	restarted.ForgetContentGarbage("bucket\x00"+strings.Repeat("b", 64), 500)
	restarted.RemoveDir("storage/releases")

	afterDelete := index.NewFileIndex()
	require.NoError(t, afterDelete.AttachPersistentStore(db))
	require.False(t, afterDelete.HasFile(fileOne))
	require.False(t, afterDelete.HasFile(fileTwo))
	_, ok = afterDelete.GetContent(contentKey)
	require.False(t, ok)
}

func TestAttachPersistentStoreBackfillsLegacyIndexWhenDBEmpty(t *testing.T) {
	cfg := config.DatabaseConfig{
		Driver: "sqlite3",
		Dsn:    filepath.Join(testutil.TempDir(t), "legacy-backfill.db"),
	}
	db, err := database.InitDB(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	legacy := index.NewFileIndex()
	legacy.EnsureParentDirs("storage/npm/pkg/pkg-1.0.0.tgz")
	legacy.InsertFile("storage/npm/pkg/pkg-1.0.0.tgz", index.FileInfo{Size: 512, ModTime: 777})

	require.NoError(t, legacy.AttachPersistentStore(db))

	rows, err := db.ListStorageFiles()
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "storage/npm/pkg/pkg-1.0.0.tgz", rows[0].Path)
	require.Equal(t, int64(512), rows[0].Size)
}

func TestStorageFileBatchOperationsAndCacheMissFallback(t *testing.T) {
	cfg := config.DatabaseConfig{
		Driver: "sqlite3",
		Dsn:    filepath.Join(testutil.TempDir(t), "storage-batch.db"),
	}
	db, err := database.InitDB(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	// Populate more than 1 batch chunk (>150 rows) to verify multi-row batch splitting and lookup.
	records := make([]index.StorageFileRecord, 0, 320)
	for i := range 320 {
		records = append(records, index.StorageFileRecord{
			Path:    filepath.ToSlash(filepath.Join("storage/releases/com/example/v1", strings.Repeat("p", 1+(i%4)), string(rune('a'+(i%26)))+string(rune('0'+(i/26)))+".jar")),
			Size:    int64(100 + i),
			ModTime: int64(1000 + i),
		})
	}
	require.NoError(t, db.UpsertStorageFiles(records))

	got, found, err := db.GetStorageFile(records[175].Path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, records[175].Size, got.Size)
	require.Equal(t, records[175].ModTime, got.ModTime)

	prefixed, err := db.ListStorageFilesByPrefix("storage/releases/com/example/v1")
	require.NoError(t, err)
	require.Len(t, prefixed, 320)

	require.NoError(t, db.UpsertS3Contents([]index.S3ContentRecord{
		{
			Key: "bucket\x00path/a.tgz",
			Content: index.ContentInfo{
				Digest:    strings.Repeat("d", 64),
				Size:      2048,
				Reference: true,
			},
		},
	}))
	require.NoError(t, db.UpsertS3GarbageBatch(map[string]int64{
		"bucket\x00" + strings.Repeat("e", 64): 4242,
	}))

	// Cold in-memory FileIndex attached directly to store (simulating evicted/unloaded entry):
	// LookupFileInfo and LookupDirChildren must transparently resolve from DB and warm memory cache.
	cold := index.NewFileIndex()
	cold.SetPersistentStore(db)
	info, ok := cold.LookupFileInfo(records[175].Path)
	require.True(t, ok)
	require.Equal(t, records[175].Size, info.Size)
	require.True(t, cold.HasFile(records[175].Path), "cache miss should warm FileIndex in memory")

	children, dirOK := cold.LookupDirChildren("storage/releases/com/example/v1")
	require.True(t, dirOK)
	require.NotEmpty(t, children)

	// Batch deletion removes across chunks cleanly.
	require.NoError(t, db.DeleteStorageFiles([]string{records[0].Path, records[175].Path}))
	_, stillThere, err := db.GetStorageFile(records[175].Path)
	require.NoError(t, err)
	require.False(t, stillThere)
}
