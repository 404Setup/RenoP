/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package database provides dialect-aware persistence for RenoP domains.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/pkg/cache"
	pkgdb "renop/pkg/db"
)

type DB struct {
	pkgdb.Engine
	Dialect          Dialect
	tokenCache       *TTLCache[string, *core.AccessToken]
	tokenSecretCache *TTLCache[string, *core.AccessToken]
	sessionCache     *TTLCache[string, *core.Session]
	userIDCache      *TTLCache[string, string]
	profileCache     *TTLCache[string, core.UserProfile]
	ipBanCache       *TTLCache[string, int64]
	apiTokenCache    *TTLCache[string, *core.APITokenCredential]
	remoteCache      *cache.Remote
	auditWriteMu     sync.Mutex
	mailWriteMu      sync.Mutex
	ipCacheWriteMu   sync.Mutex
	statsWriteMu     sync.Mutex
}

// Tx wraps an active SQL or ClickHouse database transaction.
type Tx = pkgdb.Tx

type (
	result = pkgdb.Result
	rows   = pkgdb.Rows
	row    = pkgdb.Row
)

// SanitizeInputString trims null bytes and invalid UTF-8 control characters from SQL inputs.
var SanitizeInputString = pkgdb.SanitizeInputString

// UseRemoteCache moves cached query results to the shared external backend.
// Account names remain local so revocation never depends on a remote read.
// IP suspension decisions remain local for the same reason.
func (db *DB) UseRemoteCache(remote *cache.Remote) {
	db.remoteCache = remote
	projectToken := func(token *core.AccessToken) *core.AccessToken {
		if token == nil {
			return nil
		}
		return &core.AccessToken{Name: token.Name}
	}
	db.tokenCache.UseRemote(remote, projectToken)
	db.tokenSecretCache.UseRemote(remote, projectToken)
	db.sessionCache.UseRemote(remote, func(session *core.Session) *core.Session {
		if session == nil {
			return nil
		}
		return &core.Session{Username: session.Username}
	})
	db.userIDCache.UseRemote(remote, nil)
	db.profileCache.UseRemote(remote, nil)
	if db.apiTokenCache != nil {
		db.apiTokenCache.UseRemote(remote, nil)
	}
}

// InvalidateCaches purges in-memory caches and flushes external Redis/Valkey cache if configured.
func (db *DB) InvalidateCaches() {
	if db == nil {
		return
	}
	if db.tokenCache != nil {
		db.tokenCache.Clear()
	}
	if db.tokenSecretCache != nil {
		db.tokenSecretCache.Clear()
	}
	if db.sessionCache != nil {
		db.sessionCache.Clear()
	}
	if db.userIDCache != nil {
		db.userIDCache.Clear()
	}
	if db.profileCache != nil {
		db.profileCache.Clear()
	}
	if db.ipBanCache != nil {
		db.ipBanCache.Clear()
	}
	if db.apiTokenCache != nil {
		db.apiTokenCache.Clear()
	}
	if db.remoteCache != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = db.remoteCache.Flush(ctx)
		cancel()
	}
}

func InitDB(cfg config.DatabaseConfig) (*DB, error) {
	driver := strings.TrimSpace(cfg.Driver)
	if driver == "" {
		driver = "sqlite3"
	}

	dsn := strings.TrimSpace(cfg.Dsn)
	if dsn == "" {
		if strings.HasPrefix(driver, "sqlite") {
			dsn = "renop.db"
		} else if strings.EqualFold(driver, "clickhouse") || strings.EqualFold(driver, "ch") {
			dsn = "clickhouse://default@localhost:9000/default"
		}
	}

	lowerDriver := strings.ToLower(driver)
	if lowerDriver == "clickhouse" || lowerDriver == "ch" {
		backend, err := pkgdb.OpenClickHouse(cfg, dsn, pkgdb.ClickHouseOptions{
			JournalTable:     clickHouseTransactionJournal,
			KeysTable:        clickHouseTransactionKeys,
			SnapshotPrefix:   "_renop_tx_",
			RowKeyColumn:     "_renop_key",
			IgnoreCommentTag: "renop:ignore-if-exists",
			LookupKeyColumns: clickHouseKeyColumns,
			InitSchema:       initializeClickHouseSchema,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to initialize database (%s): %w", driver, err)
		}
		dialect := NewDialect("clickhouse")
		db := newDatabaseCaches(&DB{
			DialectName: dialect.Name(),
			SQLDB:       new(sql.DB),
			ClickHouse:  backend,
			RebindFn:    dialect.Rebind,
			Dialect:     dialect,
		})
		if err := db.initializePersistentMigrations(); err != nil {
			_ = backend.Close()
			return nil, err
		}
		log.Printf("Database initialized successfully (driver: clickhouse, dsn: %s)", pkgdb.SanitizeDSN(dsn))
		return db, nil
	}

	sqlDB, actualDriver, err := pkgdb.OpenSQL(driver, dsn, cfg)
	if err != nil {
		return nil, err
	}

	dialect := NewDialect(actualDriver)

	db := newDatabaseCaches(&DB{
		DialectName: dialect.Name(),
		SQLDB:       sqlDB,
		RebindFn:    dialect.Rebind,
		Dialect:     dialect,
	})

	if err := db.Dialect.InitTables(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to initialize database tables: %w", err)
	}
	if err := db.initializePersistentMigrations(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	log.Printf("Database initialized successfully (driver: %s, dsn: %s)", actualDriver, pkgdb.SanitizeDSN(dsn))
	return db, nil
}

func newDatabaseCaches(db *DB) *DB {
	db.tokenCache = NewTTLCacheWithCapacity[string, *core.AccessToken](10*time.Minute, 4096)
	db.tokenSecretCache = NewTTLCacheWithCapacity[string, *core.AccessToken](10*time.Minute, 8192)
	db.sessionCache = NewTTLCacheWithCapacity[string, *core.Session](15*time.Minute, 32768)
	db.userIDCache = NewTTLCacheWithCapacity[string, string](30*time.Minute, 8192)
	db.profileCache = NewTTLCacheWithCapacity[string, core.UserProfile](10*time.Minute, 8192)
	db.ipBanCache = NewTTLCacheWithCapacity[string, int64](30*time.Second, 8192)
	db.apiTokenCache = NewTTLCacheWithCapacity[string, *core.APITokenCredential](10*time.Minute, 8192)
	return db
}

func (db *DB) initializePersistentMigrations() error {
	if err := db.initializeOAuthServer(); err != nil {
		return fmt.Errorf("initialize OAuth server: %w", err)
	}
	if err := db.initializeLoginSecurity(); err != nil {
		return fmt.Errorf("initialize login security: %w", err)
	}
	if err := db.ensureMailControl(); err != nil {
		return fmt.Errorf("initialize mail queue: %w", err)
	}
	if err := db.initializeUserIdentities(); err != nil {
		return fmt.Errorf("failed to initialize stable user identities: %w", err)
	}
	if err := db.migrateAccountEmails(); err != nil {
		return fmt.Errorf("initialize account email ownership: %w", err)
	}
	if err := db.migrateLegacyAPITokens(); err != nil {
		return fmt.Errorf("failed to migrate legacy API tokens: %w", err)
	}
	if err := db.migrateGlobalMavenDomains(); err != nil {
		return fmt.Errorf("failed to migrate global Maven domains: %w", err)
	}
	return nil
}

func sessionTokenPrefix(s string) string {
	if len(s) <= 8 {
		return s
	}
	return s[:8]
}

// Close closes the underlying database connection pool.
func (db *DB) Close() error {
	if db == nil {
		return nil
	}
	isSQLite := db.Dialect != nil && strings.HasPrefix(db.Dialect.Name(), "sqlite")
	return db.Engine.Close(isSQLite)
}

// EvictExpiredCaches removes expired entries from all database lookup caches.
func (db *DB) EvictExpiredCaches() {
	if db == nil {
		return
	}
	if db.tokenCache != nil {
		db.tokenCache.EvictExpired()
	}
	if db.tokenSecretCache != nil {
		db.tokenSecretCache.EvictExpired()
	}
	if db.sessionCache != nil {
		db.sessionCache.EvictExpired()
	}
	if db.userIDCache != nil {
		db.userIDCache.EvictExpired()
	}
	if db.profileCache != nil {
		db.profileCache.EvictExpired()
	}
	if db.ipBanCache != nil {
		db.ipBanCache.EvictExpired()
	}
	if db.apiTokenCache != nil {
		db.apiTokenCache.EvictExpired()
	}
}

// GetCacheStats returns the total number of entries and estimated byte size of in-memory intermediate caches.
func (db *DB) GetCacheStats() (int, uint64) {
	if db == nil {
		return 0, 0
	}
	var totalEntries int
	var totalBytes uint64

	if db.tokenCache != nil {
		totalEntries += db.tokenCache.Len()
		totalBytes += db.tokenCache.ByteSize()
	}
	if db.tokenSecretCache != nil {
		totalEntries += db.tokenSecretCache.Len()
		totalBytes += db.tokenSecretCache.ByteSize()
	}
	if db.sessionCache != nil {
		totalEntries += db.sessionCache.Len()
		totalBytes += db.sessionCache.ByteSize()
	}
	if db.userIDCache != nil {
		totalEntries += db.userIDCache.Len()
		totalBytes += db.userIDCache.ByteSize()
	}
	if db.profileCache != nil {
		totalEntries += db.profileCache.Len()
		totalBytes += db.profileCache.ByteSize()
	}
	if db.ipBanCache != nil {
		totalEntries += db.ipBanCache.Len()
		totalBytes += db.ipBanCache.ByteSize()
	}
	if db.apiTokenCache != nil {
		totalEntries += db.apiTokenCache.Len()
		totalBytes += db.apiTokenCache.ByteSize()
	}

	return totalEntries, totalBytes
}
