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
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"renop/internal/storage/index"
)

var (
	_ index.PersistentFileStore       = (*DB)(nil)
	_ index.PersistentFileLookupStore = (*DB)(nil)
	_ index.PersistentFileBatchStore  = (*DB)(nil)
)

const (
	storageFilesBatchSize      = 150
	storageS3ContentsBatchSize = 90
	storageS3GarbageBatchSize  = 250
	storageDeleteBatchSize     = 200
)

func initStorageFileTables(db *sql.DB, dialectName string) error {
	storageFilesTable := `
	CREATE TABLE IF NOT EXISTS storage_files (
		path_hash CHAR(64) PRIMARY KEY,
		path TEXT NOT NULL,
		size BIGINT NOT NULL DEFAULT 0,
		mod_time BIGINT NOT NULL DEFAULT 0,
		updated_at BIGINT NOT NULL DEFAULT 0
	);`

	storageS3ContentsTable := `
	CREATE TABLE IF NOT EXISTS storage_s3_contents (
		key_hash CHAR(64) PRIMARY KEY,
		key_path TEXT NOT NULL,
		digest VARCHAR(128) NOT NULL DEFAULT '',
		etag VARCHAR(128) NOT NULL DEFAULT '',
		size BIGINT NOT NULL DEFAULT 0,
		object_size BIGINT NOT NULL DEFAULT 0,
		mod_time BIGINT NOT NULL DEFAULT 0,
		reference INT NOT NULL DEFAULT 0,
		preserved_time INT NOT NULL DEFAULT 0,
		updated_at BIGINT NOT NULL DEFAULT 0
	);`

	storageS3GarbageTable := `
	CREATE TABLE IF NOT EXISTS storage_s3_garbage (
		key_hash CHAR(64) PRIMARY KEY,
		garbage_key TEXT NOT NULL,
		since BIGINT NOT NULL DEFAULT 0
	);`

	for _, ddl := range []string{storageFilesTable, storageS3ContentsTable, storageS3GarbageTable} {
		if _, err := db.Exec(ddl); err != nil {
			return err
		}
	}
	if dialectName == "mysql" {
		if _, err := db.Exec(`CREATE INDEX idx_storage_files_path ON storage_files(path(255));`); err != nil &&
			!strings.Contains(strings.ToLower(err.Error()), "duplicate key name") {
			return err
		}
	} else {
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_storage_files_path ON storage_files(path);`); err != nil {
			return err
		}
	}
	return nil
}

func storageKeyHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (db *DB) withBusyRetry(fn func() error) error {
	var err error
	for attempt := range 5 {
		err = fn()
		if err == nil || !isSQLiteBusyError(err) {
			return err
		}
		time.Sleep(time.Duration(15*(1<<attempt)) * time.Millisecond)
	}
	return err
}

func (db *DB) execWithBusyRetry(query string, args ...any) error {
	return db.withBusyRetry(func() error {
		_, err := db.Exec(query, args...)
		return err
	})
}

func (db *DB) dialectName() string {
	if db == nil || db.Dialect == nil {
		return ""
	}
	return db.Dialect.Name()
}

// UpsertStorageFile persists a file's metadata into the durable storage_files table.
func (db *DB) UpsertStorageFile(path string, size, modTime int64) error {
	if db == nil || db.ReadOnly || path == "" {
		return nil
	}
	path = strings.ReplaceAll(path, "\\", "/")
	hash := storageKeyHash(path)
	now := time.Now().UnixNano()

	switch db.dialectName() {
	case "mysql":
		return db.execWithBusyRetry(
			`INSERT INTO storage_files (path_hash, path, size, mod_time, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE
			   path = VALUES(path),
			   size = VALUES(size),
			   mod_time = VALUES(mod_time),
			   updated_at = VALUES(updated_at)`,
			hash, path, size, modTime, now,
		)
	case "clickhouse":
		return db.execWithBusyRetry(
			`/* renop:upsert */ INSERT INTO storage_files (path_hash, path, size, mod_time, updated_at)
			 VALUES (?, ?, ?, ?, ?)`,
			hash, path, size, modTime, now,
		)
	default:
		return db.execWithBusyRetry(
			`INSERT INTO storage_files (path_hash, path, size, mod_time, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(path_hash) DO UPDATE SET
			   path = excluded.path,
			   size = excluded.size,
			   mod_time = excluded.mod_time,
			   updated_at = excluded.updated_at`,
			hash, path, size, modTime, now,
		)
	}
}

// DeleteStorageFile removes a single file record by exact path from storage_files.
func (db *DB) DeleteStorageFile(path string) error {
	if db == nil || db.ReadOnly || path == "" {
		return nil
	}
	path = strings.ReplaceAll(path, "\\", "/")
	return db.execWithBusyRetry(`DELETE FROM storage_files WHERE path_hash = ?`, storageKeyHash(path))
}

// DeleteStorageFilePrefix removes a directory path and all nested file records under it.
func (db *DB) DeleteStorageFilePrefix(prefix string) error {
	if db == nil || db.ReadOnly {
		return nil
	}
	prefix = strings.TrimSuffix(strings.ReplaceAll(prefix, "\\", "/"), "/")
	if prefix == "" || prefix == "." || prefix == "/" {
		return nil
	}
	pattern := escapeLikePrefix(prefix+"/") + "%"
	return db.execWithBusyRetry(
		`DELETE FROM storage_files WHERE (path = ? OR path LIKE ? ESCAPE '!')`,
		prefix, pattern,
	)
}

// GetStorageFile retrieves a single file record by normalized path using its indexed path hash.
func (db *DB) GetStorageFile(path string) (index.StorageFileRecord, bool, error) {
	if db == nil || path == "" {
		return index.StorageFileRecord{}, false, nil
	}
	path = strings.ReplaceAll(path, "\\", "/")
	var rec index.StorageFileRecord
	err := db.QueryRow(
		`SELECT path, size, mod_time FROM storage_files WHERE path_hash = ? LIMIT 1`,
		storageKeyHash(path),
	).Scan(&rec.Path, &rec.Size, &rec.ModTime)
	if errors.Is(err, sql.ErrNoRows) {
		return index.StorageFileRecord{}, false, nil
	}
	if err != nil {
		return index.StorageFileRecord{}, false, err
	}
	return rec, true, nil
}

// ListStorageFilesByPrefix returns all persisted storage file records at or beneath prefix.
func (db *DB) ListStorageFilesByPrefix(prefix string) ([]index.StorageFileRecord, error) {
	if db == nil {
		return nil, nil
	}
	prefix = strings.TrimSuffix(strings.ReplaceAll(prefix, "\\", "/"), "/")
	if prefix == "" || prefix == "." || prefix == "/" {
		return nil, nil
	}
	pattern := escapeLikePrefix(prefix+"/") + "%"
	rows, err := db.Query(
		`SELECT path, size, mod_time FROM storage_files WHERE (path = ? OR path LIKE ? ESCAPE '!')`,
		prefix, pattern,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []index.StorageFileRecord
	for rows.Next() {
		var rec index.StorageFileRecord
		if err := rows.Scan(&rec.Path, &rec.Size, &rec.ModTime); err != nil {
			return nil, err
		}
		result = append(result, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// UpsertStorageFiles persists a batch of storage file records in chunked transactions.
func (db *DB) UpsertStorageFiles(records []index.StorageFileRecord) error {
	if db == nil || db.ReadOnly || len(records) == 0 {
		return nil
	}
	return db.withBusyRetry(func() error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		now := time.Now().UnixNano()
		dialect := db.dialectName()
		for start := 0; start < len(records); start += storageFilesBatchSize {
			end := min(start+storageFilesBatchSize, len(records))
			batch := records[start:end]
			placeholders := make([]string, 0, len(batch))
			args := make([]any, 0, len(batch)*5)
			for _, rec := range batch {
				norm := strings.ReplaceAll(rec.Path, "\\", "/")
				if norm == "" {
					continue
				}
				placeholders = append(placeholders, "(?, ?, ?, ?, ?)")
				args = append(args, storageKeyHash(norm), norm, rec.Size, rec.ModTime, now)
			}
			if len(placeholders) == 0 {
				continue
			}
			valuesClause := strings.Join(placeholders, ", ")
			var query string
			switch dialect {
			case "mysql":
				query = `INSERT INTO storage_files (path_hash, path, size, mod_time, updated_at) VALUES ` + valuesClause + `
					ON DUPLICATE KEY UPDATE path = VALUES(path), size = VALUES(size), mod_time = VALUES(mod_time), updated_at = VALUES(updated_at)`
			case "clickhouse":
				query = `/* renop:upsert */ INSERT INTO storage_files (path_hash, path, size, mod_time, updated_at) VALUES ` + valuesClause
			default:
				query = `INSERT INTO storage_files (path_hash, path, size, mod_time, updated_at) VALUES ` + valuesClause + `
					ON CONFLICT(path_hash) DO UPDATE SET path = excluded.path, size = excluded.size, mod_time = excluded.mod_time, updated_at = excluded.updated_at`
			}
			if _, err := tx.Exec(query, args...); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

// DeleteStorageFiles removes multiple file records by path in chunked transactions.
func (db *DB) DeleteStorageFiles(paths []string) error {
	if db == nil || db.ReadOnly || len(paths) == 0 {
		return nil
	}
	hashes := make([]string, 0, len(paths))
	for _, p := range paths {
		norm := strings.ReplaceAll(p, "\\", "/")
		if norm == "" {
			continue
		}
		hashes = append(hashes, storageKeyHash(norm))
	}
	if len(hashes) == 0 {
		return nil
	}
	return db.withBusyRetry(func() error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		if db.dialectName() == "clickhouse" {
			for _, h := range hashes {
				if _, err := tx.Exec(`DELETE FROM storage_files WHERE path_hash = ?`, h); err != nil {
					return err
				}
			}
			return tx.Commit()
		}

		for start := 0; start < len(hashes); start += storageDeleteBatchSize {
			end := min(start+storageDeleteBatchSize, len(hashes))
			chunk := hashes[start:end]
			placeholders := strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")
			args := make([]any, len(chunk))
			for i, h := range chunk {
				args[i] = h
			}
			if _, err := tx.Exec(`DELETE FROM storage_files WHERE path_hash IN (`+placeholders+`)`, args...); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

// ListStorageFiles returns every persisted storage file record.
func (db *DB) ListStorageFiles() ([]index.StorageFileRecord, error) {
	if db == nil {
		return nil, nil
	}
	rows, err := db.Query(`SELECT path, size, mod_time FROM storage_files`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []index.StorageFileRecord
	for rows.Next() {
		var rec index.StorageFileRecord
		if err := rows.Scan(&rec.Path, &rec.Size, &rec.ModTime); err != nil {
			return nil, err
		}
		result = append(result, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// UpsertS3Content persists S3 deduplication/reference metadata for a logical object key.
func (db *DB) UpsertS3Content(key string, value index.ContentInfo) error {
	if db == nil || db.ReadOnly || key == "" {
		return nil
	}
	hash := storageKeyHash(key)
	now := time.Now().UnixNano()
	refInt := 0
	if value.Reference {
		refInt = 1
	}
	preservedInt := 0
	if value.PreservedTime {
		preservedInt = 1
	}

	switch db.dialectName() {
	case "mysql":
		return db.execWithBusyRetry(
			`INSERT INTO storage_s3_contents (key_hash, key_path, digest, etag, size, object_size, mod_time, reference, preserved_time, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE
			   key_path = VALUES(key_path),
			   digest = VALUES(digest),
			   etag = VALUES(etag),
			   size = VALUES(size),
			   object_size = VALUES(object_size),
			   mod_time = VALUES(mod_time),
			   reference = VALUES(reference),
			   preserved_time = VALUES(preserved_time),
			   updated_at = VALUES(updated_at)`,
			hash, key, value.Digest, value.ETag, value.Size, value.ObjectSize, value.ModTime, refInt, preservedInt, now,
		)
	case "clickhouse":
		return db.execWithBusyRetry(
			`/* renop:upsert */ INSERT INTO storage_s3_contents (key_hash, key_path, digest, etag, size, object_size, mod_time, reference, preserved_time, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			hash, key, value.Digest, value.ETag, value.Size, value.ObjectSize, value.ModTime, refInt, preservedInt, now,
		)
	default:
		return db.execWithBusyRetry(
			`INSERT INTO storage_s3_contents (key_hash, key_path, digest, etag, size, object_size, mod_time, reference, preserved_time, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(key_hash) DO UPDATE SET
			   key_path = excluded.key_path,
			   digest = excluded.digest,
			   etag = excluded.etag,
			   size = excluded.size,
			   object_size = excluded.object_size,
			   mod_time = excluded.mod_time,
			   reference = excluded.reference,
			   preserved_time = excluded.preserved_time,
			   updated_at = excluded.updated_at`,
			hash, key, value.Digest, value.ETag, value.Size, value.ObjectSize, value.ModTime, refInt, preservedInt, now,
		)
	}
}

// DeleteS3Content removes S3 content metadata for a logical object key.
func (db *DB) DeleteS3Content(key string) error {
	if db == nil || db.ReadOnly || key == "" {
		return nil
	}
	return db.execWithBusyRetry(`DELETE FROM storage_s3_contents WHERE key_hash = ?`, storageKeyHash(key))
}

// ListS3Contents returns all persisted S3 deduplication metadata entries.
func (db *DB) ListS3Contents() ([]index.S3ContentRecord, error) {
	if db == nil {
		return nil, nil
	}
	rows, err := db.Query(`SELECT key_path, digest, etag, size, object_size, mod_time, reference, preserved_time FROM storage_s3_contents`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []index.S3ContentRecord
	for rows.Next() {
		var rec index.S3ContentRecord
		var refInt, preservedInt int
		if err := rows.Scan(&rec.Key, &rec.Content.Digest, &rec.Content.ETag, &rec.Content.Size, &rec.Content.ObjectSize, &rec.Content.ModTime, &refInt, &preservedInt); err != nil {
			return nil, err
		}
		rec.Content.Reference = refInt != 0
		rec.Content.PreservedTime = preservedInt != 0
		result = append(result, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// UpsertS3Garbage persists a deduplicated S3 content garbage collection marker.
func (db *DB) UpsertS3Garbage(key string, since int64) error {
	if db == nil || db.ReadOnly || key == "" {
		return nil
	}
	hash := storageKeyHash(key)

	switch db.dialectName() {
	case "mysql":
		return db.execWithBusyRetry(
			`INSERT INTO storage_s3_garbage (key_hash, garbage_key, since)
			 VALUES (?, ?, ?)
			 ON DUPLICATE KEY UPDATE
			   garbage_key = VALUES(garbage_key),
			   since = CASE WHEN VALUES(since) > since THEN VALUES(since) ELSE since END`,
			hash, key, since,
		)
	case "clickhouse":
		return db.execWithBusyRetry(
			`/* renop:upsert */ INSERT INTO storage_s3_garbage (key_hash, garbage_key, since)
			 VALUES (?, ?, ?)`,
			hash, key, since,
		)
	default:
		return db.execWithBusyRetry(
			`INSERT INTO storage_s3_garbage (key_hash, garbage_key, since)
			 VALUES (?, ?, ?)
			 ON CONFLICT(key_hash) DO UPDATE SET
			   garbage_key = excluded.garbage_key,
			   since = CASE WHEN excluded.since > storage_s3_garbage.since THEN excluded.since ELSE storage_s3_garbage.since END`,
			hash, key, since,
		)
	}
}

// DeleteS3Garbage removes a garbage collection marker after reclamation or re-reference.
func (db *DB) DeleteS3Garbage(key string) error {
	if db == nil || db.ReadOnly || key == "" {
		return nil
	}
	return db.execWithBusyRetry(`DELETE FROM storage_s3_garbage WHERE key_hash = ?`, storageKeyHash(key))
}

// UpsertS3Contents persists a batch of S3 deduplication metadata entries inside one transaction.
func (db *DB) UpsertS3Contents(records []index.S3ContentRecord) error {
	if db == nil || db.ReadOnly || len(records) == 0 {
		return nil
	}
	return db.withBusyRetry(func() error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		now := time.Now().UnixNano()
		dialect := db.dialectName()
		for start := 0; start < len(records); start += storageS3ContentsBatchSize {
			end := min(start+storageS3ContentsBatchSize, len(records))
			batch := records[start:end]
			placeholders := make([]string, 0, len(batch))
			args := make([]any, 0, len(batch)*10)
			for _, rec := range batch {
				if rec.Key == "" {
					continue
				}
				refInt, preservedInt := 0, 0
				if rec.Content.Reference {
					refInt = 1
				}
				if rec.Content.PreservedTime {
					preservedInt = 1
				}
				placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
				args = append(args,
					storageKeyHash(rec.Key), rec.Key, rec.Content.Digest, rec.Content.ETag,
					rec.Content.Size, rec.Content.ObjectSize, rec.Content.ModTime,
					refInt, preservedInt, now,
				)
			}
			if len(placeholders) == 0 {
				continue
			}
			valuesClause := strings.Join(placeholders, ", ")
			var query string
			switch dialect {
			case "mysql":
				query = `INSERT INTO storage_s3_contents (key_hash, key_path, digest, etag, size, object_size, mod_time, reference, preserved_time, updated_at) VALUES ` + valuesClause + `
					ON DUPLICATE KEY UPDATE key_path = VALUES(key_path), digest = VALUES(digest), etag = VALUES(etag), size = VALUES(size), object_size = VALUES(object_size), mod_time = VALUES(mod_time), reference = VALUES(reference), preserved_time = VALUES(preserved_time), updated_at = VALUES(updated_at)`
			case "clickhouse":
				query = `/* renop:upsert */ INSERT INTO storage_s3_contents (key_hash, key_path, digest, etag, size, object_size, mod_time, reference, preserved_time, updated_at) VALUES ` + valuesClause
			default:
				query = `INSERT INTO storage_s3_contents (key_hash, key_path, digest, etag, size, object_size, mod_time, reference, preserved_time, updated_at) VALUES ` + valuesClause + `
					ON CONFLICT(key_hash) DO UPDATE SET key_path = excluded.key_path, digest = excluded.digest, etag = excluded.etag, size = excluded.size, object_size = excluded.object_size, mod_time = excluded.mod_time, reference = excluded.reference, preserved_time = excluded.preserved_time, updated_at = excluded.updated_at`
			}
			if _, err := tx.Exec(query, args...); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

// UpsertS3GarbageBatch persists multiple S3 garbage markers inside one transaction.
func (db *DB) UpsertS3GarbageBatch(entries map[string]int64) error {
	if db == nil || db.ReadOnly || len(entries) == 0 {
		return nil
	}
	type item struct {
		key   string
		since int64
	}
	list := make([]item, 0, len(entries))
	for key, since := range entries {
		if key != "" {
			list = append(list, item{key: key, since: since})
		}
	}
	if len(list) == 0 {
		return nil
	}
	return db.withBusyRetry(func() error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		dialect := db.dialectName()
		for start := 0; start < len(list); start += storageS3GarbageBatchSize {
			end := min(start+storageS3GarbageBatchSize, len(list))
			batch := list[start:end]
			placeholders := make([]string, 0, len(batch))
			args := make([]any, 0, len(batch)*3)
			for _, it := range batch {
				placeholders = append(placeholders, "(?, ?, ?)")
				args = append(args, storageKeyHash(it.key), it.key, it.since)
			}
			valuesClause := strings.Join(placeholders, ", ")
			var query string
			switch dialect {
			case "mysql":
				query = `INSERT INTO storage_s3_garbage (key_hash, garbage_key, since) VALUES ` + valuesClause + `
					ON DUPLICATE KEY UPDATE garbage_key = VALUES(garbage_key), since = CASE WHEN VALUES(since) > since THEN VALUES(since) ELSE since END`
			case "clickhouse":
				query = `/* renop:upsert */ INSERT INTO storage_s3_garbage (key_hash, garbage_key, since) VALUES ` + valuesClause
			default:
				query = `INSERT INTO storage_s3_garbage (key_hash, garbage_key, since) VALUES ` + valuesClause + `
					ON CONFLICT(key_hash) DO UPDATE SET garbage_key = excluded.garbage_key, since = CASE WHEN excluded.since > storage_s3_garbage.since THEN excluded.since ELSE storage_s3_garbage.since END`
			}
			if _, err := tx.Exec(query, args...); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

// ListS3Garbage returns all persisted S3 content garbage collection markers.
func (db *DB) ListS3Garbage() (map[string]int64, error) {
	if db == nil {
		return nil, nil
	}
	rows, err := db.Query(`SELECT garbage_key, since FROM storage_s3_garbage`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := map[string]int64{}
	for rows.Next() {
		var key string
		var since int64
		if err := rows.Scan(&key, &since); err != nil {
			return nil, err
		}
		result[key] = since
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
