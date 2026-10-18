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
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// Result abstracts a write query result across SQL and ClickHouse backends.
type Result interface {
	LastInsertId() (int64, error)
	RowsAffected() (int64, error)
}

// Rows abstracts multi-row query iteration across SQL and ClickHouse backends.
type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Close() error
	Err() error
}

// Row abstracts single-row query scanning across SQL and ClickHouse backends.
type Row interface {
	Scan(dest ...any) error
}

// ErrorRow returns a deferred error when Scan is invoked.
type ErrorRow struct {
	Err error
}

// Scan implements Row by returning the wrapped error.
func (row ErrorRow) Scan(_ ...any) error {
	return row.Err
}

// Engine executes dialect-rebound queries against either *sql.DB or native ClickHouse.
type Engine struct {
	DialectName string
	ReadOnly    bool
	SQLDB       *sql.DB
	ClickHouse  *ClickHouseBackend
	RebindFn    func(string) string
}

// Dialect returns the configured dialect name for the transaction's engine.
func (tx *Tx) DialectName() string {
	if tx == nil || tx.engine == nil {
		return ""
	}
	return tx.engine.DialectName
}

// Tx wraps an active SQL or ClickHouse transaction.
type Tx struct {
	sqlTx      *sql.Tx
	clickHouse *ClickHouseTransaction
	engine     *Engine
}

// Rebind translates placeholders and dialect syntax for the configured backend.
func (e *Engine) Rebind(query string) string {
	if e == nil || e.RebindFn == nil {
		return query
	}
	return e.RebindFn(query)
}

// Exec runs a write statement through the active backend.
func (e *Engine) Exec(query string, args ...any) (Result, error) {
	if e != nil && e.ClickHouse != nil {
		return e.ClickHouse.Exec(e.Rebind(query), args...)
	}
	return e.SQLDB.Exec(e.Rebind(query), args...)
}

// Query runs a read query returning multiple rows.
func (e *Engine) Query(query string, args ...any) (Rows, error) {
	if e != nil && e.ClickHouse != nil {
		return e.ClickHouse.Query(e.Rebind(query), args...)
	}
	return e.SQLDB.Query(e.Rebind(query), args...)
}

// QueryRow runs a query expected to return at most one row.
func (e *Engine) QueryRow(query string, args ...any) Row {
	if e != nil && e.ClickHouse != nil {
		return e.ClickHouse.QueryRow(e.Rebind(query), args...)
	}
	return e.SQLDB.QueryRow(e.Rebind(query), args...)
}

// Begin starts a backend transaction.
func (e *Engine) Begin() (*Tx, error) {
	if e != nil && e.ClickHouse != nil {
		tx, err := e.ClickHouse.Begin()
		if err != nil {
			return nil, err
		}
		return &Tx{clickHouse: tx, engine: e}, nil
	}
	tx, err := e.SQLDB.Begin()
	if err != nil {
		return nil, err
	}
	return &Tx{sqlTx: tx, engine: e}, nil
}

// Exec runs a write statement within the transaction.
func (tx *Tx) Exec(query string, args ...any) (Result, error) {
	if tx.clickHouse != nil {
		return tx.clickHouse.Exec(tx.engine.Rebind(query), args...)
	}
	return tx.sqlTx.Exec(tx.engine.Rebind(query), args...)
}

// Query runs a multi-row query within the transaction.
func (tx *Tx) Query(query string, args ...any) (Rows, error) {
	if tx.clickHouse != nil {
		return tx.clickHouse.Query(tx.engine.Rebind(query), args...)
	}
	return tx.sqlTx.Query(tx.engine.Rebind(query), args...)
}

// QueryRow runs a single-row query within the transaction.
func (tx *Tx) QueryRow(query string, args ...any) Row {
	if tx.clickHouse != nil {
		return tx.clickHouse.QueryRow(tx.engine.Rebind(query), args...)
	}
	return tx.sqlTx.QueryRow(tx.engine.Rebind(query), args...)
}

// Commit commits the transaction.
func (tx *Tx) Commit() error {
	if tx.clickHouse != nil {
		return tx.clickHouse.Commit()
	}
	return tx.sqlTx.Commit()
}

// Rollback aborts the transaction and restores snapshots on ClickHouse.
func (tx *Tx) Rollback() error {
	if tx.clickHouse != nil {
		return tx.clickHouse.Rollback()
	}
	return tx.sqlTx.Rollback()
}

// Close closes the underlying backend, checkpointing writable SQLite connections first.
func (e *Engine) Close(isSQLite bool) error {
	if e == nil {
		return nil
	}
	if e.ClickHouse != nil {
		return e.ClickHouse.Close()
	}
	if e.SQLDB == nil {
		return nil
	}
	if !e.ReadOnly && isSQLite {
		_, _ = e.SQLDB.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
		_, _ = e.SQLDB.Exec("PRAGMA journal_mode=DELETE;")
	}
	return e.SQLDB.Close()
}

// OpenSQL opens and tunes a standard database/sql pool for sqlite, postgres, or mysql.
func OpenSQL(driver, dsn string, cfg Config) (*sql.DB, string, error) {
	lowerDriver := strings.ToLower(strings.TrimSpace(driver))
	actualDriver := driver
	var sqlDB *sql.DB
	var err error

	switch {
	case strings.HasPrefix(lowerDriver, "sqlite"):
		dsn = BuildSQLiteDSN(dsn)
		sqlDB, err = OpenAndPing("sqlite3", dsn, cfg)
		if err != nil {
			actualDriver = "sqlite"
			sqlDB, err = OpenAndPing("sqlite", dsn, cfg)
		}
	case lowerDriver == "postgres" || lowerDriver == "postgresql" || lowerDriver == "pgx" || lowerDriver == "pg":
		actualDriver = "postgres"
		sqlDB, err = OpenAndPing("pgx", dsn, cfg)
	default:
		sqlDB, err = OpenAndPing(driver, dsn, cfg)
	}
	if err != nil {
		return nil, actualDriver, fmt.Errorf("failed to initialize database (%s): %w", driver, err)
	}
	return sqlDB, actualDriver, nil
}

// OpenAndPing opens one SQL pool, configures pool sizing, pings it, and applies SQLite pragmas.
func OpenAndPing(driver, dsn string, cfg Config) (*sql.DB, error) {
	sqlDB, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}

	isSQLite := strings.HasPrefix(strings.ToLower(driver), "sqlite")

	maxOpen := cfg.MaxOpenConns
	if maxOpen <= 0 {
		if isSQLite {
			maxOpen = 10
		} else {
			maxOpen = 25
		}
	}
	sqlDB.SetMaxOpenConns(maxOpen)

	maxIdle := cfg.MaxIdleConns
	if maxIdle <= 0 {
		if isSQLite {
			maxIdle = min(4, maxOpen)
		} else {
			maxIdle = min(5, maxOpen)
		}
	}
	sqlDB.SetMaxIdleConns(maxIdle)

	lifetimeSec := cfg.ConnMaxLifetimeSec
	if lifetimeSec <= 0 {
		lifetimeSec = 300
	}
	sqlDB.SetConnMaxLifetime(time.Duration(lifetimeSec) * time.Second)
	idleTime := min(time.Duration(lifetimeSec/2)*time.Second, 2*time.Minute)
	sqlDB.SetConnMaxIdleTime(idleTime)

	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	if isSQLite {
		pragmas := []string{
			"PRAGMA foreign_keys = ON;",
			"PRAGMA journal_mode = WAL;",
			"PRAGMA busy_timeout = 5000;",
			"PRAGMA synchronous = NORMAL;",
			"PRAGMA cache_size = -4096;",
			"PRAGMA temp_store = MEMORY;",
			"PRAGMA mmap_size = 268435456;",
			"PRAGMA trusted_schema = OFF;",
			"PRAGMA cell_size_check = ON;",
		}
		for _, pragma := range pragmas {
			if _, err := sqlDB.Exec(pragma); err != nil {
				log.Printf("[WARN] SQLite pragma failed (%s): %v", pragma, err)
			}
		}
	}

	return sqlDB, nil
}

// OpenReadOnlySQLite opens an existing SQLite database in strict read-only mode.
func OpenReadOnlySQLite(path string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uriPath := filepath.ToSlash(abs)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	u := url.URL{Scheme: "file", Path: uriPath}
	query := u.Query()
	query.Set("mode", "ro")
	query.Add("_pragma", "query_only(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "trusted_schema(0)")
	u.RawQuery = query.Encode()
	connection, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	connection.SetMaxOpenConns(4)
	connection.SetMaxIdleConns(4)
	if err := connection.Ping(); err != nil {
		_ = connection.Close()
		return nil, err
	}
	return connection, nil
}
