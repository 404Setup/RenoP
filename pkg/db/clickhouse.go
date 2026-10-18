/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	chdriver "github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"renop/pkg/id"
)

// ClickHouseOptions configures native ClickHouse schema initialization and transaction tracking.
type ClickHouseOptions struct {
	JournalTable     string
	KeysTable        string
	SnapshotPrefix   string
	RowKeyColumn     string
	IgnoreCommentTag string
	LookupKeyColumns func(table string) ([]string, bool)
	InitSchema       func(ctx context.Context, conn chdriver.Conn, database string) error
}

func (o ClickHouseOptions) withDefaults() ClickHouseOptions {
	if o.JournalTable == "" {
		o.JournalTable = "_tx_journal"
	}
	if o.KeysTable == "" {
		o.KeysTable = "_tx_keys"
	}
	if o.SnapshotPrefix == "" {
		o.SnapshotPrefix = "_tx_"
	}
	if o.RowKeyColumn == "" {
		o.RowKeyColumn = "_row_key"
	}
	return o
}

// ClickHouseBackend executes queries and snapshot-backed transactions over native clickhouse-go/v2.
type ClickHouseBackend struct {
	conn     chdriver.Conn
	database string
	opts     ClickHouseOptions
	lock     sync.RWMutex
}

// ClickHouseTransaction isolates write operations with snapshot rollback support on ClickHouse.
type ClickHouseTransaction struct {
	backend   *ClickHouseBackend
	id        string
	snapshots map[string]string
	closed    bool
}

type clickHouseResult struct {
	affected int64
}

func (result clickHouseResult) LastInsertId() (int64, error) {
	return 0, nil
}

func (result clickHouseResult) RowsAffected() (int64, error) {
	return result.affected, nil
}

type clickHouseLockedRows struct {
	chdriver.Rows
	unlock sync.Once
	done   func()
}

func (rows *clickHouseLockedRows) Scan(dest ...any) error {
	return ScanClickHouseValues(rows.Rows, dest...)
}

func (rows *clickHouseLockedRows) release() {
	rows.unlock.Do(rows.done)
}

func (rows *clickHouseLockedRows) Next() bool {
	next := rows.Rows.Next()
	if !next {
		rows.release()
	}
	return next
}

func (rows *clickHouseLockedRows) Close() error {
	err := rows.Rows.Close()
	rows.release()
	return err
}

type clickHouseLockedRow struct {
	rows   chdriver.Rows
	err    error
	unlock sync.Once
	done   func()
}

func (row *clickHouseLockedRow) Scan(dest ...any) error {
	defer row.unlock.Do(row.done)
	if row.err != nil {
		return row.err
	}
	defer row.rows.Close()
	if !row.rows.Next() {
		if err := row.rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return ScanClickHouseValues(row.rows, dest...)
}

// OpenClickHouse opens a native ClickHouse connection via clickhouse.Open, initializes schema, and recovers interrupted transactions.
func OpenClickHouse(cfg Config, dsn string, opts ClickHouseOptions) (*ClickHouseBackend, error) {
	opts = opts.withDefaults()
	options, err := clickhouse.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse ClickHouse DSN: %w", err)
	}
	if options.Auth.Database == "" {
		options.Auth.Database = "default"
	}
	if options.MaxOpenConns <= 0 {
		options.MaxOpenConns = max(cfg.MaxOpenConns, 4)
	}
	if options.MaxIdleConns <= 0 {
		options.MaxIdleConns = max(cfg.MaxIdleConns, 2)
	}
	if cfg.ConnMaxLifetimeSec > 0 {
		options.ConnMaxLifetime = time.Duration(cfg.ConnMaxLifetimeSec) * time.Second
	}
	if options.Settings == nil {
		options.Settings = clickhouse.Settings{}
	}
	options.Settings["mutations_sync"] = 2
	options.Settings["lightweight_deletes_sync"] = 2
	options.Settings["join_use_nulls"] = 1
	options.Settings["optimize_trivial_approximate_count_query"] = 0
	if options.Compression == nil {
		options.Compression = &clickhouse.Compression{Method: clickhouse.CompressionLZ4}
	}
	conn, err := clickhouse.Open(options)
	if err != nil {
		return nil, fmt.Errorf("open native ClickHouse connection: %w", err)
	}
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := conn.Ping(pingCtx); err != nil {
		pingCancel()
		_ = conn.Close()
		return nil, fmt.Errorf("ping native ClickHouse connection: %w", err)
	}
	pingCancel()
	migrationCtx, migrationCancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer migrationCancel()
	if opts.InitSchema != nil {
		if err := opts.InitSchema(migrationCtx, conn, options.Auth.Database); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	backend := &ClickHouseBackend{conn: conn, database: options.Auth.Database, opts: opts}
	if err := backend.recoverTransactions(migrationCtx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("recover ClickHouse transaction journal: %w", err)
	}
	return backend, nil
}

// Conn returns the underlying native ClickHouse connection.
func (backend *ClickHouseBackend) Conn() chdriver.Conn {
	return backend.conn
}

// Database returns the target ClickHouse database name.
func (backend *ClickHouseBackend) Database() string {
	return backend.database
}

// Close closes the underlying ClickHouse connection under write lock.
func (backend *ClickHouseBackend) Close() error {
	backend.lock.Lock()
	defer backend.lock.Unlock()
	return backend.conn.Close()
}

// Exec runs a write statement synchronously under the backend write lock.
func (backend *ClickHouseBackend) Exec(query string, args ...any) (Result, error) {
	backend.lock.Lock()
	defer backend.lock.Unlock()
	return backend.execUnlocked(query, args...)
}

func (backend *ClickHouseBackend) execUnlocked(query string, args ...any) (Result, error) {
	args = NormalizeClickHouseArguments(args)
	affected, affectedKnown, err := backend.countMutationRows(query, args)
	if err != nil {
		return nil, err
	}
	var wroteRows atomic.Uint64
	ctx := clickhouse.Context(context.Background(), clickhouse.WithProgress(func(progress *clickhouse.Progress) {
		wroteRows.Add(progress.WroteRows)
	}))
	if err := backend.conn.Exec(ctx, query, args...); err != nil {
		return nil, err
	}
	if affectedKnown {
		return clickHouseResult{affected: affected}, nil
	}
	written := int64(wroteRows.Load())
	if written == 0 && strings.HasPrefix(strings.ToUpper(StripLeadingSQLComments(query)), "INSERT ") &&
		(backend.opts.IgnoreCommentTag == "" || !strings.Contains(query, backend.opts.IgnoreCommentTag)) {
		written = 1
	}
	return clickHouseResult{affected: written}, nil
}

// Query runs a multi-row read query under a shared read lock.
func (backend *ClickHouseBackend) Query(query string, args ...any) (Rows, error) {
	backend.lock.RLock()
	result, err := backend.conn.Query(context.Background(), query, NormalizeClickHouseArguments(args)...)
	if err != nil {
		backend.lock.RUnlock()
		return nil, err
	}
	return &clickHouseLockedRows{Rows: result, done: backend.lock.RUnlock}, nil
}

// QueryRow runs a single-row read query under a shared read lock.
func (backend *ClickHouseBackend) QueryRow(query string, args ...any) Row {
	backend.lock.RLock()
	result, err := backend.conn.Query(context.Background(), query, NormalizeClickHouseArguments(args)...)
	return &clickHouseLockedRow{rows: result, err: err, done: backend.lock.RUnlock}
}

// Begin starts a snapshot-backed ClickHouse transaction.
func (backend *ClickHouseBackend) Begin() (*ClickHouseTransaction, error) {
	backend.lock.Lock()
	return &ClickHouseTransaction{
		backend: backend, id: id.New(), snapshots: make(map[string]string),
	}, nil
}

// Exec executes a statement inside the transaction after snapshotting affected keys.
func (tx *ClickHouseTransaction) Exec(query string, args ...any) (Result, error) {
	if tx.closed {
		return nil, sql.ErrTxDone
	}
	if table := ClickHouseMutationTable(query); table != "" && table != tx.backend.opts.JournalTable &&
		table != tx.backend.opts.KeysTable &&
		!strings.HasPrefix(table, tx.backend.opts.SnapshotPrefix) {
		if err := tx.ensureSnapshot(table, query, args); err != nil {
			return nil, err
		}
	}
	return tx.backend.execUnlocked(query, args...)
}

// Query executes a multi-row read inside the transaction.
func (tx *ClickHouseTransaction) Query(query string, args ...any) (Rows, error) {
	if tx.closed {
		return nil, sql.ErrTxDone
	}
	return tx.backend.conn.Query(context.Background(), query, NormalizeClickHouseArguments(args)...)
}

// QueryRow executes a single-row read inside the transaction.
func (tx *ClickHouseTransaction) QueryRow(query string, args ...any) Row {
	if tx.closed {
		return ErrorRow{Err: sql.ErrTxDone}
	}
	result, err := tx.backend.conn.Query(context.Background(), query, NormalizeClickHouseArguments(args)...)
	return &clickHouseTransactionRow{rows: result, err: err}
}

type clickHouseTransactionRow struct {
	rows chdriver.Rows
	err  error
}

func (row *clickHouseTransactionRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	defer row.rows.Close()
	if !row.rows.Next() {
		if err := row.rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return ScanClickHouseValues(row.rows, dest...)
}
