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
	"renop/internal/security"
	"strings"

	"github.com/goccy/go-json"

	"renop/internal/core"
)

// GetCachedIP retrieves a cached IP lookup result for a vendor.
func (db *DB) GetCachedIP(vendor, ip string) (*core.IPCacheRecord, error) {
	if db == nil || (db.SQLDB == nil && db.ClickHouse == nil) {
		return nil, core.ErrDatabaseUnavailable
	}
	vendor = strings.ToLower(strings.TrimSpace(vendor))
	ip = strings.TrimSpace(ip)
	if vendor == "" || ip == "" {
		return nil, nil
	}

	row := db.QueryRow(`
		SELECT vendor, ip, country, country_code, region, city, isp, created_at, expires_at, proxy, abuse, hosting, network, security_json
		FROM ip_query_cache
		WHERE vendor = ? AND ip = ?
	`, vendor, ip)

	var rec core.IPCacheRecord
	var proxy, abuse, hosting int
	var detail sql.NullString
	err := row.Scan(
		&rec.Vendor,
		&rec.IP,
		&rec.Country,
		&rec.CountryCode,
		&rec.Region,
		&rec.City,
		&rec.ISP,
		&rec.CreatedAt,
		&rec.ExpiresAt,
		&proxy, &abuse, &hosting, &rec.Network, &detail,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.Proxy, rec.Abuse, rec.Hosting = proxy != 0, abuse != 0, hosting != 0
	if detail.Valid && detail.String != "" {
		var location security.Location
		if err := json.UnmarshalOf([]byte(detail.String), &location); err != nil {
			return nil, err
		}
		rec.Security = &location
	}
	return &rec, nil
}

// SaveCachedIP writes a cached IP lookup result.
func (db *DB) SaveCachedIP(record *core.IPCacheRecord) error {
	if db == nil || (db.SQLDB == nil && db.ClickHouse == nil) {
		return core.ErrDatabaseUnavailable
	}
	if record == nil {
		return nil
	}
	vendor := strings.ToLower(strings.TrimSpace(record.Vendor))
	ip := strings.TrimSpace(record.IP)
	if vendor == "" || ip == "" {
		return nil
	}
	detail, err := json.MarshalOf(record.Security)
	if err != nil {
		return err
	}

	// Delete existing row first for clean cross-dialect idempotency
	db.ipCacheWriteMu.Lock()
	defer db.ipCacheWriteMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM ip_query_cache WHERE vendor = ? AND ip = ?`, vendor, ip); err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO ip_query_cache
		(vendor, ip, country, country_code, region, city, isp, created_at, expires_at, proxy, abuse, hosting, network, security_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, vendor, ip, record.Country, record.CountryCode, record.Region, record.City, record.ISP, record.CreatedAt, record.ExpiresAt, boolInt(record.Proxy), boolInt(record.Abuse), boolInt(record.Hosting), record.Network, string(detail))
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ClearIPQueryCache removes cached entries for a vendor, or all entries if vendor is empty.
func (db *DB) ClearIPQueryCache(vendor string) error {
	if db == nil || (db.SQLDB == nil && db.ClickHouse == nil) {
		return core.ErrDatabaseUnavailable
	}
	db.ipCacheWriteMu.Lock()
	defer db.ipCacheWriteMu.Unlock()
	vendor = strings.ToLower(strings.TrimSpace(vendor))
	if vendor == "" {
		_, err := db.Exec(`DELETE FROM ip_query_cache WHERE 1 = 1`)
		return err
	}
	_, err := db.Exec(`DELETE FROM ip_query_cache WHERE vendor = ?`, vendor)
	return err
}
