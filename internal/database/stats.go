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
	"errors"
	"fmt"
	"strings"
	"time"

	"renop/internal/core"
)

var candidateTables = []struct {
	name        string
	reclaimable bool
}{
	{"sessions", true},
	{"audit_logs", true},
	{"mail_jobs", true},
	{"account_registrations", true},
	{"registration_ips", true},
	{"user_email_changes", true},
	{"traffic_deduction_logs", true},
	{"user_messages", true},
	{"tokens", false},
	{"user_profiles", false},
	{"user_email_addresses", false},
	{"fido_devices", false},
	{"gpg_public_keys", false},
	{"gpg_signatures", false},
	{"maven_domains", false},
	{"maven_domain_members", false},
	{"maven_artifacts", false},
	{"maven_versions", false},
	{"npm_packages", false},
	{"npm_versions", false},
	{"npm_dist_tags", false},
	{"cargo_packages", false},
	{"cargo_versions", false},
	{"docker_images", false},
	{"docker_tags", false},
	{"docker_manifests", false},
	{"docker_blobs", false},
	{"review_tasks", false},
	{"ticket_state", false},
	{"ticket_messages", false},
	{"super_teams", false},
	{"super_team_members", false},
	{"resource_locks", false},
	{"package_deprecations", false},
}

func (db *DB) GetDatabaseStats() (*core.DatabaseStats, error) {
	if db == nil {
		return &core.DatabaseStats{}, nil
	}
	driverName := "sqlite"
	if db.Dialect != nil {
		driverName = db.Dialect.Name()
	}

	stats := &core.DatabaseStats{
		Driver: driverName,
		Tables: make([]core.TableStat, 0, len(candidateTables)),
	}
	var statisticsErrors []error
	readCount := func(query string, destination *int64, args ...any) bool {
		if err := db.QueryRow(query, args...).Scan(destination); err != nil {
			statisticsErrors = append(statisticsErrors, fmt.Errorf("database statistics: %w", err))
			return false
		}
		return true
	}

	// Calculate SQLite database size if sqlite
	if strings.Contains(strings.ToLower(driverName), "sqlite") && db.SQLDB != nil {
		var pageCount, pageSize int64
		readCount("PRAGMA page_count;", &pageCount)
		readCount("PRAGMA page_size;", &pageSize)
		stats.TotalSizeBytes = uint64(pageCount * pageSize)
	}

	now := time.Now().UnixMilli()
	var totalRows int64
	for _, t := range candidateTables {
		if db.SQLDB == nil {
			continue
		}
		var count int64
		if !readCount("SELECT COUNT(*) FROM "+t.name, &count) {
			continue
		}
		totalRows += count

		var reclaimableCount int64
		if t.reclaimable {
			switch t.name {
			case "sessions":
				readCount("SELECT COUNT(*) FROM sessions WHERE last_active < ?", &reclaimableCount, now-core.SessionIdleTimeoutMillis)
			case "audit_logs":
				cutoff := now - int64(30*24*time.Hour/time.Millisecond)
				retirementCutoff := now - core.AccountAuditRetentionMillis
				readCount(`SELECT COUNT(*) FROM audit_logs WHERE created_at < ? AND username NOT IN
					(SELECT name FROM tokens WHERE deleted_at > ? AND audit_purged_at = 0)
					AND operator NOT IN (SELECT name FROM tokens WHERE deleted_at > ? AND audit_purged_at = 0)
					AND initiator NOT IN (SELECT name FROM tokens WHERE deleted_at > ? AND audit_purged_at = 0)`, &reclaimableCount, cutoff, retirementCutoff, retirementCutoff, retirementCutoff)
			case "traffic_deduction_logs":
				cutoff := now - int64(30*24*time.Hour/time.Millisecond)
				readCount("SELECT COUNT(*) FROM "+t.name+" WHERE created_at < ?", &reclaimableCount, cutoff)
			case "mail_jobs":
				readCount("SELECT COUNT(*) FROM mail_jobs WHERE status IN ('sent', 'failed', 'delivered')", &reclaimableCount)
			case "account_registrations":
				readCount("SELECT COUNT(*) FROM account_registrations WHERE cooldown_until <= ? OR (expires_at > 0 AND expires_at <= ?)", &reclaimableCount, now, now)
			case "registration_ips":
				readCount("SELECT COUNT(*) FROM registration_ips WHERE expires_at <= ?", &reclaimableCount, now)
			case "user_email_changes":
				readCount("SELECT COUNT(*) FROM user_email_changes WHERE expires_at <= ?", &reclaimableCount, now)
			case "user_messages":
				readCount("SELECT COUNT(*) FROM user_messages WHERE expires_at > 0 AND expires_at <= ?", &reclaimableCount, now)
			default:
				reclaimableCount = count
			}
			stats.ReclaimableRows += reclaimableCount
		}

		stats.Tables = append(stats.Tables, core.TableStat{
			Name:        t.name,
			RowCount:    count,
			Reclaimable: t.reclaimable && reclaimableCount > 0,
		})
	}

	// Estimate per-table size if totalSizeBytes > 0
	if stats.TotalSizeBytes > 0 && totalRows > 0 {
		avgRowBytes := float64(stats.TotalSizeBytes) / float64(totalRows)
		for i := range stats.Tables {
			stats.Tables[i].SizeBytes = int64(float64(stats.Tables[i].RowCount) * avgRowBytes)
		}
		stats.ReclaimableBytes = uint64(float64(stats.ReclaimableRows) * avgRowBytes)
	} else if stats.TotalSizeBytes == 0 {
		stats.TotalSizeBytes = uint64(totalRows * 256)
		for i := range stats.Tables {
			stats.Tables[i].SizeBytes = stats.Tables[i].RowCount * 256
		}
		stats.ReclaimableBytes = uint64(stats.ReclaimableRows * 256)
	}

	return stats, errors.Join(statisticsErrors...)
}

func (db *DB) CleanupUnimportantData() (*core.DatabaseCleanupResult, error) {
	if db == nil {
		return &core.DatabaseCleanupResult{}, nil
	}
	now := time.Now().UnixMilli()
	var cleanedRows int64
	var cleanupErrors []error
	remove := func(query string, args ...any) {
		result, err := db.Exec(query, args...)
		if err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("database cleanup: %w", err))
			return
		}
		if result != nil {
			count, err := result.RowsAffected()
			if err != nil {
				cleanupErrors = append(cleanupErrors, err)
			} else {
				cleanedRows += count
			}
		}
	}

	driverName := ""
	if db.Dialect != nil {
		driverName = strings.ToLower(db.Dialect.Name())
	}
	isSQLite := strings.Contains(driverName, "sqlite") && db.SQLDB != nil

	var sizeBefore int64
	readSQLiteSize := func() (int64, bool) {
		var pageCount, pageSize int64
		if err := db.SQLDB.QueryRow("PRAGMA page_count;").Scan(&pageCount); err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("read SQLite page count: %w", err))
			return 0, false
		}
		if err := db.SQLDB.QueryRow("PRAGMA page_size;").Scan(&pageSize); err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("read SQLite page size: %w", err))
			return 0, false
		}
		return pageCount * pageSize, true
	}
	sizeBeforeValid := false
	if isSQLite {
		sizeBefore, sizeBeforeValid = readSQLiteSize()
	}

	// 1. Expired sessions
	sessionCutoff := now - core.SessionIdleTimeoutMillis
	remove("DELETE FROM sessions WHERE last_active < ?", sessionCutoff)
	if db.sessionCache != nil {
		db.sessionCache.EvictExpired()
	}
	if err := db.pruneOAuthRevocations(now); err != nil {
		cleanupErrors = append(cleanupErrors, err)
	}

	// 2. Expired pending registrations & temporary tables
	remove("DELETE FROM account_registrations WHERE cooldown_until <= ? OR (expires_at > 0 AND expires_at <= ?)", now, now)
	remove("DELETE FROM registration_ips WHERE expires_at <= ?", now)
	remove("DELETE FROM user_email_changes WHERE expires_at <= ?", now)

	// 3. Sent / failed mail jobs
	remove("DELETE FROM mail_jobs WHERE status IN ('sent', 'failed', 'delivered')")

	// 4. Old audit logs (keep last 30 days)
	cutoff := now - int64(30*24*time.Hour/time.Millisecond)
	remove("DELETE FROM traffic_deduction_logs WHERE created_at < ?", cutoff)
	retirementCutoff := now - core.AccountAuditRetentionMillis
	remove(`DELETE FROM audit_logs WHERE created_at < ? AND username NOT IN
		(SELECT name FROM tokens WHERE deleted_at > ? AND audit_purged_at = 0)
		AND operator NOT IN (SELECT name FROM tokens WHERE deleted_at > ? AND audit_purged_at = 0)
		AND initiator NOT IN (SELECT name FROM tokens WHERE deleted_at > ? AND audit_purged_at = 0)`,
		cutoff, retirementCutoff, retirementCutoff, retirementCutoff)

	// 5. Expired user messages
	remove("DELETE FROM user_messages WHERE expires_at > 0 AND expires_at <= ?", now)

	// 6. Invalidate caches
	db.InvalidateCaches()

	// 7. VACUUM SQLite to reclaim file space
	var reclaimedBytes uint64
	if isSQLite {
		if _, err := db.SQLDB.Exec("VACUUM;"); err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("compact SQLite database: %w", err))
		}
		sizeAfter, sizeAfterValid := readSQLiteSize()
		if sizeBeforeValid && sizeAfterValid && sizeBefore > sizeAfter {
			reclaimedBytes = uint64(sizeBefore - sizeAfter)
		}
	}

	if reclaimedBytes == 0 && cleanedRows > 0 {
		reclaimedBytes = uint64(cleanedRows * 256)
	}

	return &core.DatabaseCleanupResult{
		CleanedRows:    cleanedRows,
		ReclaimedBytes: reclaimedBytes,
	}, errors.Join(cleanupErrors...)
}
