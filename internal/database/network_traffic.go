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
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"renop/internal/core"
)

var networkTrafficMu sync.Mutex

// FlushNetworkTraffic atomically adds byte and connection deltas into the global
// totals row and the matching UTC daily rollup row.
func (db *DB) FlushNetworkTraffic(inboundDelta, outboundDelta, connectionsDelta int64, dayTS, now int64) error {
	if db == nil || db.ReadOnly {
		return nil
	}
	if inboundDelta <= 0 && outboundDelta <= 0 && connectionsDelta <= 0 {
		return nil
	}
	if inboundDelta < 0 {
		inboundDelta = 0
	}
	if outboundDelta < 0 {
		outboundDelta = 0
	}
	if connectionsDelta < 0 {
		connectionsDelta = 0
	}
	dayTS = core.UTCStartOfDayMillis(dayTS)
	if now <= 0 {
		now = dayTS
	}

	networkTrafficMu.Lock()
	defer networkTrafficMu.Unlock()

	var err error
	for attempt := range 5 {
		err = db.flushNetworkTrafficOnce(inboundDelta, outboundDelta, connectionsDelta, dayTS, now)
		if err == nil || !isSQLiteBusyError(err) {
			return err
		}
		time.Sleep(time.Duration(15*(1<<attempt)) * time.Millisecond)
	}
	return err
}

func (db *DB) flushNetworkTrafficOnce(inboundDelta, outboundDelta, connectionsDelta int64, dayTS, now int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	switch tx.DialectName() {
	case "sqlite", "sqlite3", "postgres":
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_totals (id, inbound_bytes, outbound_bytes, total_connections, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET
			   inbound_bytes = network_traffic_totals.inbound_bytes + excluded.inbound_bytes,
			   outbound_bytes = network_traffic_totals.outbound_bytes + excluded.outbound_bytes,
			   total_connections = network_traffic_totals.total_connections + excluded.total_connections,
			   updated_at = CASE WHEN excluded.updated_at > network_traffic_totals.updated_at THEN excluded.updated_at ELSE network_traffic_totals.updated_at END`,
			"global", inboundDelta, outboundDelta, connectionsDelta, now,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_daily (day_ts, inbound_bytes, outbound_bytes, total_connections, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(day_ts) DO UPDATE SET
			   inbound_bytes = network_traffic_daily.inbound_bytes + excluded.inbound_bytes,
			   outbound_bytes = network_traffic_daily.outbound_bytes + excluded.outbound_bytes,
			   total_connections = network_traffic_daily.total_connections + excluded.total_connections,
			   updated_at = CASE WHEN excluded.updated_at > network_traffic_daily.updated_at THEN excluded.updated_at ELSE network_traffic_daily.updated_at END`,
			dayTS, inboundDelta, outboundDelta, connectionsDelta, now,
		); err != nil {
			return err
		}
	case "mysql":
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_totals (id, inbound_bytes, outbound_bytes, total_connections, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE
			   inbound_bytes = inbound_bytes + VALUES(inbound_bytes),
			   outbound_bytes = outbound_bytes + VALUES(outbound_bytes),
			   total_connections = total_connections + VALUES(total_connections),
			   updated_at = CASE WHEN VALUES(updated_at) > updated_at THEN VALUES(updated_at) ELSE updated_at END`,
			"global", inboundDelta, outboundDelta, connectionsDelta, now,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_daily (day_ts, inbound_bytes, outbound_bytes, total_connections, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE
			   inbound_bytes = inbound_bytes + VALUES(inbound_bytes),
			   outbound_bytes = outbound_bytes + VALUES(outbound_bytes),
			   total_connections = total_connections + VALUES(total_connections),
			   updated_at = CASE WHEN VALUES(updated_at) > updated_at THEN VALUES(updated_at) ELSE updated_at END`,
			dayTS, inboundDelta, outboundDelta, connectionsDelta, now,
		); err != nil {
			return err
		}
	default:
		if err := flushNetworkTrafficFallback(tx, inboundDelta, outboundDelta, connectionsDelta, dayTS, now); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func flushNetworkTrafficFallback(tx *Tx, inboundDelta, outboundDelta, connectionsDelta int64, dayTS, now int64) error {
	var totalIn, totalOut, totalConn int64
	err := tx.QueryRow(`SELECT inbound_bytes, outbound_bytes, total_connections FROM network_traffic_totals WHERE id = 'global'`).Scan(&totalIn, &totalOut, &totalConn)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_totals (id, inbound_bytes, outbound_bytes, total_connections, updated_at) VALUES (?, ?, ?, ?, ?)`,
			"global", inboundDelta, outboundDelta, connectionsDelta, now,
		); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(`DELETE FROM network_traffic_totals WHERE id = 'global'`); err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_totals (id, inbound_bytes, outbound_bytes, total_connections, updated_at) VALUES (?, ?, ?, ?, ?)`,
			"global", totalIn+inboundDelta, totalOut+outboundDelta, totalConn+connectionsDelta, now,
		); err != nil {
			return err
		}
	}

	var dayIn, dayOut, dayConn int64
	err = tx.QueryRow(`SELECT inbound_bytes, outbound_bytes, total_connections FROM network_traffic_daily WHERE day_ts = ?`, dayTS).Scan(&dayIn, &dayOut, &dayConn)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_daily (day_ts, inbound_bytes, outbound_bytes, total_connections, updated_at) VALUES (?, ?, ?, ?, ?)`,
			dayTS, inboundDelta, outboundDelta, connectionsDelta, now,
		); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(`DELETE FROM network_traffic_daily WHERE day_ts = ?`, dayTS); err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO network_traffic_daily (day_ts, inbound_bytes, outbound_bytes, total_connections, updated_at) VALUES (?, ?, ?, ?, ?)`,
			dayTS, dayIn+inboundDelta, dayOut+outboundDelta, dayConn+connectionsDelta, now,
		); err != nil {
			return err
		}
	}
	return nil
}

func isSQLiteBusyError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "database is locked") || strings.Contains(msg, "SQLITE_BUSY") || strings.Contains(msg, "busy")
}

// LoadNetworkTrafficSummary returns persistent global totals and daily rollup rows within [fromDayTS, toDayTS].
func (db *DB) LoadNetworkTrafficSummary(fromDayTS, toDayTS int64) (core.NetworkTrafficTotals, []core.NetworkDailyTraffic, error) {
	var totals core.NetworkTrafficTotals
	if db == nil {
		return totals, nil, nil
	}

	var rawIn, rawOut, rawConn int64
	err := db.QueryRow(`SELECT inbound_bytes, outbound_bytes, total_connections, updated_at FROM network_traffic_totals WHERE id = 'global'`).
		Scan(&rawIn, &rawOut, &rawConn, &totals.UpdatedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return totals, nil, err
	}
	if err == nil {
		totals.InboundBytes = uint64(maxInt64Zero(rawIn))
		totals.OutboundBytes = uint64(maxInt64Zero(rawOut))
		totals.TotalConnections = uint64(maxInt64Zero(rawConn))
	}

	query := `SELECT day_ts, inbound_bytes, outbound_bytes, total_connections, updated_at FROM network_traffic_daily`
	var args []any
	switch {
	case fromDayTS > 0 && toDayTS > 0:
		query += ` WHERE day_ts >= ? AND day_ts <= ?`
		args = append(args, fromDayTS, toDayTS)
	case fromDayTS > 0:
		query += ` WHERE day_ts >= ?`
		args = append(args, fromDayTS)
	case toDayTS > 0:
		query += ` WHERE day_ts <= ?`
		args = append(args, toDayTS)
	}
	query += ` ORDER BY day_ts ASC LIMIT 730`

	rows, err := db.Query(query, args...)
	if err != nil {
		return totals, nil, err
	}
	defer rows.Close()

	daily := make([]core.NetworkDailyTraffic, 0, 32)
	for rows.Next() {
		var row core.NetworkDailyTraffic
		var inBytes, outBytes, conns int64
		if err := rows.Scan(&row.DayTS, &inBytes, &outBytes, &conns, &row.UpdatedAt); err != nil {
			return totals, nil, err
		}
		row.InboundBytes = uint64(maxInt64Zero(inBytes))
		row.OutboundBytes = uint64(maxInt64Zero(outBytes))
		row.TotalConnections = uint64(maxInt64Zero(conns))
		daily = append(daily, row)
	}
	if err := rows.Err(); err != nil {
		return totals, nil, err
	}
	return totals, daily, nil
}

func maxInt64Zero(v int64) int64 {
	if v < 0 {
		return 0
	}
	return v
}
