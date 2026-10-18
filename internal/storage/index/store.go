/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package index

import (
	"strings"
	"sync"
)

// StorageFileRecord represents a durable file metadata row in database storage.
type StorageFileRecord struct {
	Path    string
	Size    int64
	ModTime int64
}

// S3ContentRecord represents a durable S3 deduplication metadata entry in database storage.
type S3ContentRecord struct {
	Key     string
	Content ContentInfo
}

// PersistentFileStore persists file metadata and S3 deduplication records in a durable database.
// FileIndex treats this store as the source of truth and keeps in-memory maps as an acceleration cache.
type PersistentFileStore interface {
	UpsertStorageFile(path string, size, modTime int64) error
	DeleteStorageFile(path string) error
	DeleteStorageFilePrefix(prefix string) error
	ListStorageFiles() ([]StorageFileRecord, error)
	UpsertS3Content(key string, value ContentInfo) error
	DeleteS3Content(key string) error
	ListS3Contents() ([]S3ContentRecord, error)
	UpsertS3Garbage(key string, since int64) error
	DeleteS3Garbage(key string) error
	ListS3Garbage() (map[string]int64, error)
}

// PersistentFileLookupStore supports targeted database fallback queries when the in-memory index cache misses.
type PersistentFileLookupStore interface {
	PersistentFileStore
	GetStorageFile(path string) (StorageFileRecord, bool, error)
	ListStorageFilesByPrefix(prefix string) ([]StorageFileRecord, error)
}

// PersistentFileBatchStore accelerates bulk file, S3 content, and GC synchronization using database batches.
type PersistentFileBatchStore interface {
	PersistentFileStore
	UpsertStorageFiles(records []StorageFileRecord) error
	DeleteStorageFiles(paths []string) error
	UpsertS3Contents(records []S3ContentRecord) error
	UpsertS3GarbageBatch(entries map[string]int64) error
}

type persistentStoreHolder struct {
	mu    sync.RWMutex
	store PersistentFileStore
}

// SetPersistentStore binds or clears the durable backing store used to persist file mutations.
func (idx *FileIndex) SetPersistentStore(store PersistentFileStore) {
	if idx == nil {
		return
	}
	idx.persistMu.Lock()
	idx.persistentStore = store
	idx.persistMu.Unlock()
}

func (idx *FileIndex) loadPersistentStore() PersistentFileStore {
	if idx == nil {
		return nil
	}
	idx.persistMu.RLock()
	store := idx.persistentStore
	idx.persistMu.RUnlock()
	return store
}

// AttachPersistentStore hydrates idx from durable database records, backfills legacy index-only
// entries on first upgrade if the database has no file records yet, and binds store for future writes.
func (idx *FileIndex) AttachPersistentStore(store PersistentFileStore) error {
	if idx == nil || store == nil {
		return nil
	}

	files, err := store.ListStorageFiles()
	if err != nil {
		return err
	}
	contents, err := store.ListS3Contents()
	if err != nil {
		return err
	}
	garbage, err := store.ListS3Garbage()
	if err != nil {
		return err
	}

	for _, rec := range files {
		normalized := toSlashFast(rec.Path)
		if normalized == "" {
			continue
		}
		idx.EnsureParentDirs(normalized)
		idx.mutationMu.Lock()
		if !idx.IsBlocked(normalized) {
			idx.putFile(normalized, FileInfo{Size: rec.Size, ModTime: rec.ModTime})
		}
		idx.mutationMu.Unlock()
	}

	for _, rec := range contents {
		if rec.Key == "" {
			continue
		}
		idx.putContentMemory(rec.Key, rec.Content)
	}

	for key, since := range garbage {
		if key == "" {
			continue
		}
		idx.ensureContentGarbageMemory(key, since)
	}

	if len(files) == 0 && idx.FilesCount.Load() > 0 {
		snapshot := make([]StorageFileRecord, 0, idx.FilesCount.Load())
		idx.Files.Range(func(path string, info FileInfo) bool {
			snapshot = append(snapshot, StorageFileRecord{
				Path:    path,
				Size:    info.Size,
				ModTime: info.ModTime,
			})
			return true
		})
		if err := persistStorageFileUpserts(store, snapshot); err != nil {
			return err
		}
	}

	if len(contents) == 0 {
		var contentSnapshot []S3ContentRecord
		idx.contents.Range(func(key string, value ContentInfo) bool {
			contentSnapshot = append(contentSnapshot, S3ContentRecord{Key: key, Content: value})
			return true
		})
		if len(contentSnapshot) > 0 {
			if batchStore, ok := store.(PersistentFileBatchStore); ok {
				if err := batchStore.UpsertS3Contents(contentSnapshot); err != nil {
					return err
				}
			} else {
				for _, rec := range contentSnapshot {
					if err := store.UpsertS3Content(rec.Key, rec.Content); err != nil {
						return err
					}
				}
			}
		}
	}

	if len(garbage) == 0 {
		garbageSnapshot := map[string]int64{}
		idx.contentGarbage.Range(func(key string, since int64) bool {
			garbageSnapshot[key] = since
			return true
		})
		if len(garbageSnapshot) > 0 {
			if batchStore, ok := store.(PersistentFileBatchStore); ok {
				if err := batchStore.UpsertS3GarbageBatch(garbageSnapshot); err != nil {
					return err
				}
			} else {
				for key, since := range garbageSnapshot {
					if err := store.UpsertS3Garbage(key, since); err != nil {
						return err
					}
				}
			}
		}
	}

	idx.SetPersistentStore(store)
	return nil
}

func persistStorageFileUpserts(store PersistentFileStore, records []StorageFileRecord) error {
	if store == nil || len(records) == 0 {
		return nil
	}
	if batchStore, ok := store.(PersistentFileBatchStore); ok {
		return batchStore.UpsertStorageFiles(records)
	}
	for _, rec := range records {
		if err := store.UpsertStorageFile(rec.Path, rec.Size, rec.ModTime); err != nil {
			return err
		}
	}
	return nil
}

func persistStorageFileDeletes(store PersistentFileStore, paths []string) error {
	if store == nil || len(paths) == 0 {
		return nil
	}
	if batchStore, ok := store.(PersistentFileBatchStore); ok {
		return batchStore.DeleteStorageFiles(paths)
	}
	for _, p := range paths {
		if err := store.DeleteStorageFile(p); err != nil {
			return err
		}
	}
	return nil
}

// LookupFileInfo returns cached file metadata from FileIndex, falling back to the durable DB store on cache miss.
func (idx *FileIndex) LookupFileInfo(pathStr string) (FileInfo, bool) {
	if idx == nil || pathStr == "" {
		return FileInfo{}, false
	}
	if info, ok := idx.GetFileInfo(pathStr); ok {
		return info, true
	}
	normalized := toSlashFast(pathStr)
	if idx.IsBlocked(normalized) {
		return FileInfo{}, false
	}
	lookup, ok := idx.loadPersistentStore().(PersistentFileLookupStore)
	if !ok {
		return FileInfo{}, false
	}
	rec, found, err := lookup.GetStorageFile(normalized)
	if err != nil || !found {
		return FileInfo{}, false
	}
	info := FileInfo{Size: rec.Size, ModTime: rec.ModTime}
	idx.EnsureParentDirs(normalized)
	idx.mutationMu.Lock()
	blocked := idx.IsBlocked(normalized)
	if !blocked {
		idx.putFile(normalized, info)
	}
	idx.mutationMu.Unlock()
	if blocked {
		return FileInfo{}, false
	}
	idx.clearNotFound(normalized)
	return info, true
}

// LookupDirChildren returns cached directory children or warms the directory hierarchy from durable DB storage on miss.
func (idx *FileIndex) LookupDirChildren(dirPath string) ([]string, bool) {
	if idx == nil || dirPath == "" {
		return nil, false
	}
	normalizedDir := cleanPathFast(toSlashFast(dirPath))
	if idx.HasDir(normalizedDir) {
		return idx.GetChildren(normalizedDir), true
	}
	lookup, ok := idx.loadPersistentStore().(PersistentFileLookupStore)
	if !ok {
		return nil, false
	}
	records, err := lookup.ListStorageFilesByPrefix(normalizedDir)
	if err != nil || len(records) == 0 {
		return nil, false
	}
	prefixSlash := strings.TrimSuffix(normalizedDir, "/") + "/"
	foundDescendant := false
	for _, rec := range records {
		recPath := toSlashFast(rec.Path)
		if !strings.HasPrefix(recPath, prefixSlash) || idx.IsBlocked(recPath) {
			continue
		}
		foundDescendant = true
		idx.EnsureParentDirs(recPath)
		idx.mutationMu.Lock()
		if !idx.IsBlocked(recPath) {
			idx.putFile(recPath, FileInfo{Size: rec.Size, ModTime: rec.ModTime})
		}
		idx.mutationMu.Unlock()
	}
	if !foundDescendant || !idx.HasDir(normalizedDir) {
		return nil, false
	}
	return idx.GetChildren(normalizedDir), true
}
