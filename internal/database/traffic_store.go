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
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/MoeForge/moego/base64"
	"google.golang.org/protobuf/proto"

	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"
)

var trafficStoreMu sync.Mutex

func accountTrafficErasedTx(tx *Tx, userID, username string) (bool, error) {
	var count int
	err := tx.QueryRow(`SELECT COUNT(*) FROM tokens account JOIN user_profiles profile ON profile.username = account.name
		WHERE account.deleted_at > 0 AND account.audit_purged_at > 0 AND (profile.user_id = ? OR profile.username = ?)`, userID, username).Scan(&count)
	return count > 0, err
}

func erasedTrafficLogTx(tx *Tx, payload []byte) (bool, error) {
	var entry pb.TrafficDeductionLog
	if err := proto.Unmarshal(payload, &entry); err != nil {
		return false, err
	}
	if entry.UserId == "" && entry.Username == "" {
		return false, nil
	}
	return accountTrafficErasedTx(tx, entry.UserId, entry.Username)
}

func eraseAccountTrafficTx(tx *Tx, userID, username string) error {
	for _, subject := range []string{"user-id:" + userID, "user:" + username} {
		if _, err := tx.Exec(`DELETE FROM traffic_subjects WHERE subject = ?`, subject); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM traffic_reset_cards WHERE owner_id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM traffic_quota_user_overrides WHERE username = ?`, username); err != nil {
		return err
	}
	cursor := ""
	for {
		rows, err := tx.Query(`SELECT id, payload FROM traffic_deduction_logs WHERE id > ? ORDER BY id LIMIT 128`, cursor)
		if err != nil {
			return err
		}
		var remove []string
		count := 0
		for rows.Next() {
			var entryID, encoded string
			if err := rows.Scan(&entryID, &encoded); err != nil {
				_ = rows.Close()
				return err
			}
			cursor = entryID
			count++
			payload, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				_ = rows.Close()
				return err
			}
			var entry pb.TrafficDeductionLog
			if err := proto.Unmarshal(payload, &entry); err != nil {
				_ = rows.Close()
				return err
			}
			if entry.UserId == userID || entry.Username == username {
				remove = append(remove, entryID)
			}
		}
		err = rows.Err()
		closeErr := rows.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		for _, entryID := range remove {
			if _, err := tx.Exec(`DELETE FROM traffic_deduction_logs WHERE id = ?`, entryID); err != nil {
				return err
			}
		}
		if count < 128 {
			return nil
		}
	}
}

func (db *DB) TrafficAccountID(username string) (string, error) {
	return db.userIDForExistingAccount(username)
}

func loadTrafficSubjectTx(tx *Tx, subject string) ([]byte, error) {
	var encoded string
	err := tx.QueryRow(`SELECT payload FROM traffic_subjects WHERE subject = ?`, subject).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(encoded)
}

func saveTrafficSubjectTx(tx *Tx, subject string, payload []byte) error {
	userID, identified := strings.CutPrefix(subject, "user-id:")
	username, legacy := strings.CutPrefix(subject, "user:")
	if !identified {
		userID = ""
	}
	if !legacy {
		username = ""
	}
	if identified || legacy {
		erased, err := accountTrafficErasedTx(tx, userID, username)
		if err != nil {
			return err
		}
		if erased {
			return core.ErrAccountDeleted
		}
	}
	if _, err := tx.Exec(`DELETE FROM traffic_subjects WHERE subject = ?`, subject); err != nil {
		return err
	}
	_, err := tx.Exec(`INSERT INTO traffic_subjects (subject, payload) VALUES (?, ?)`, subject, base64.StdEncoding.EncodeToString(payload))
	return err
}

func (db *DB) LoadTrafficSubject(subject string) ([]byte, error) {
	var encoded string
	err := db.QueryRow(`SELECT payload FROM traffic_subjects WHERE subject = ?`, subject).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(encoded)
}

func (db *DB) UpdateTrafficSubject(subject string, mutate func([]byte) ([]byte, error)) ([]byte, error) {
	if db.ReadOnly {
		return nil, core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	payload, err := loadTrafficSubjectTx(tx, subject)
	if err != nil {
		return nil, err
	}
	payload, err = mutate(payload)
	if err != nil {
		return nil, err
	}
	if err = saveTrafficSubjectTx(tx, subject, payload); err != nil {
		return nil, err
	}
	return payload, tx.Commit()
}

func (db *DB) UpdateTrafficPools(subjects []string, mutate func(map[string][]byte) (map[string][]byte, *core.TrafficLogRecord, error), cutoff int64) error {
	if db.ReadOnly {
		return core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	sort.Strings(subjects)
	stored := make(map[string][]byte, len(subjects))
	for _, subject := range subjects {
		payload, err := loadTrafficSubjectTx(tx, subject)
		if err != nil {
			return err
		}
		stored[subject] = payload
	}
	updated, entry, err := mutate(stored)
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		if err := saveTrafficSubjectTx(tx, subject, updated[subject]); err != nil {
			return err
		}
	}
	if entry != nil {
		erased, err := erasedTrafficLogTx(tx, entry.Payload)
		if err != nil {
			return err
		}
		if erased {
			return tx.Commit()
		}
		if _, err := tx.Exec(`DELETE FROM traffic_deduction_logs WHERE created_at < ?`, cutoff); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM traffic_deduction_logs WHERE id = ?`, entry.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO traffic_deduction_logs (id, payload, created_at) VALUES (?, ?, ?)`, entry.ID, base64.StdEncoding.EncodeToString(entry.Payload), entry.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (db *DB) CreateTrafficCard(card core.TrafficCardRecord) error {
	if db.ReadOnly {
		return core.ErrDatabaseUnavailable
	}
	_, err := db.Exec(`INSERT INTO traffic_reset_cards (id, code_hash, owner_id, payload, expires_at, used_at) VALUES (?, ?, ?, ?, ?, ?)`,
		card.ID, card.CodeHash, card.OwnerID, base64.StdEncoding.EncodeToString(card.Payload), card.ExpiresAt, card.UsedAt)
	return err
}

func (db *DB) DeliverTrafficCards(cards []core.TrafficCardRecord, now int64, apply func([]byte, []byte) ([]byte, error)) error {
	if db.ReadOnly {
		return core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	publicationQuotaMutationLock.Lock()
	defer publicationQuotaMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, card := range cards {
		if err := applyTrafficCardTx(tx, &card, card.OwnerID, now, apply); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanTrafficCard(record row) (*core.TrafficCardRecord, error) {
	var card core.TrafficCardRecord
	var encoded string
	err := record.Scan(&card.ID, &card.CodeHash, &card.OwnerID, &encoded, &card.ExpiresAt, &card.UsedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrTrafficCardUnavailable
	}
	if err != nil {
		return nil, err
	}
	card.Payload, err = base64.StdEncoding.DecodeString(encoded)
	return &card, err
}

func (db *DB) FindTrafficCard(codeHash string, now int64) (*core.TrafficCardRecord, error) {
	card, err := scanTrafficCard(db.QueryRow(`SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards WHERE code_hash = ? AND owner_id = ''`, codeHash))
	if err != nil {
		return nil, err
	}
	if card.UsedAt != 0 || (card.ExpiresAt != 0 && now >= card.ExpiresAt) {
		return nil, core.ErrTrafficCardUnavailable
	}
	return card, nil
}

func (db *DB) ListTrafficCards(ownerID string, now int64) ([]core.TrafficCardRecord, error) {
	var query string
	var args []any
	if now > 0 {
		query = `SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards WHERE owner_id = ? AND used_at = 0 AND (expires_at = 0 OR expires_at > ?) ORDER BY id DESC LIMIT 500`
		args = []any{ownerID, now}
	} else {
		query = `SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards WHERE owner_id = ? ORDER BY id DESC LIMIT 500`
		args = []any{ownerID}
	}
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cards := []core.TrafficCardRecord{}
	for rows.Next() {
		card, err := scanTrafficCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, *card)
	}
	return cards, rows.Err()
}

func (db *DB) ListAllTrafficCards(limit int) ([]core.TrafficCardRecord, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	rows, err := db.Query(`SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cards := []core.TrafficCardRecord{}
	for rows.Next() {
		card, err := scanTrafficCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, *card)
	}
	return cards, rows.Err()
}

func (db *DB) TrafficAccountUsername(ownerID string) string {
	if ownerID == "" {
		return ""
	}
	cacheKey := "id:" + ownerID
	if db.userIDCache != nil {
		if username, ok := db.userIDCache.Get(cacheKey); ok {
			return username
		}
	}
	var username string
	_ = db.QueryRow(`SELECT username FROM user_profiles WHERE user_id = ?`, ownerID).Scan(&username)
	if username != "" && db.userIDCache != nil {
		db.userIDCache.Set(cacheKey, username, 30*time.Minute)
	}
	return username
}

func replaceTrafficCardTx(tx *Tx, card *core.TrafficCardRecord) error {
	if _, err := tx.Exec(`DELETE FROM traffic_reset_cards WHERE id = ?`, card.ID); err != nil {
		return err
	}
	_, err := tx.Exec(`INSERT INTO traffic_reset_cards (id, code_hash, owner_id, payload, expires_at, used_at) VALUES (?, ?, ?, ?, ?, ?)`,
		card.ID, card.CodeHash, card.OwnerID, base64.StdEncoding.EncodeToString(card.Payload), card.ExpiresAt, card.UsedAt)
	return err
}

func loadTrafficCardForAdminTx(tx *Tx, cardID string) (*core.TrafficCardRecord, error) {
	card, err := scanTrafficCard(tx.QueryRow(`SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards WHERE id = ?`, cardID))
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, core.ErrTrafficCardUnavailable) {
		return nil, core.ErrTrafficCardNotFound
	}
	return card, err
}

func applyTrafficCardTx(tx *Tx, card *core.TrafficCardRecord, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) error {
	if card.UsedAt != 0 || (card.ExpiresAt != 0 && now >= card.ExpiresAt) {
		return core.ErrTrafficCardUnavailable
	}
	if apply != nil {
		definition := &pb.TrafficResetCard{}
		if err := proto.Unmarshal(card.Payload, definition); err != nil {
			return err
		}
		if definition.Kind == "publication_reset" {
			if _, err := tx.Exec(`DELETE FROM publication_quota_usage WHERE owner_type = 'user' AND owner_key = ?`, ownerID); err != nil {
				return err
			}
		}
		subject := "user-id:" + ownerID
		payload, err := loadTrafficSubjectTx(tx, subject)
		if err != nil {
			return err
		}
		payload, err = apply(payload, card.Payload)
		if err != nil {
			return err
		}
		if err = saveTrafficSubjectTx(tx, subject, payload); err != nil {
			return err
		}
		card.UsedAt = now
	}
	card.OwnerID = ownerID
	return replaceTrafficCardTx(tx, card)
}

func (db *DB) ClaimTrafficCard(codeHash, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) (*core.TrafficCardRecord, error) {
	if db.ReadOnly {
		return nil, core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	publicationQuotaMutationLock.Lock()
	defer publicationQuotaMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	card, err := scanTrafficCard(tx.QueryRow(`SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards WHERE code_hash = ? AND owner_id = ''`, codeHash))
	if err != nil {
		return nil, err
	}
	if err = applyTrafficCardTx(tx, card, ownerID, now, apply); err != nil {
		return nil, err
	}
	return card, tx.Commit()
}

func (db *DB) UseTrafficCard(cardID, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) error {
	if db.ReadOnly {
		return core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	publicationQuotaMutationLock.Lock()
	defer publicationQuotaMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	card, err := scanTrafficCard(tx.QueryRow(`SELECT id, code_hash, owner_id, payload, expires_at, used_at FROM traffic_reset_cards WHERE id = ? AND owner_id = ?`, cardID, ownerID))
	if err != nil {
		return err
	}
	if err = applyTrafficCardTx(tx, card, ownerID, now, apply); err != nil {
		return err
	}
	return tx.Commit()
}

// RevokeTrafficCard deletes an unused traffic reset card by ID.
func (db *DB) RevokeTrafficCard(cardID string) error {
	if db.ReadOnly {
		return core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	card, err := loadTrafficCardForAdminTx(tx, cardID)
	if err != nil {
		return err
	}
	if card.UsedAt != 0 {
		return core.ErrTrafficCardAlreadyUsed
	}
	if _, err := tx.Exec(`DELETE FROM traffic_reset_cards WHERE id = ?`, cardID); err != nil {
		return err
	}
	return tx.Commit()
}

// RegenerateTrafficCardKey replaces an unused, unexpired card's CDKEY hash and converts it to an unclaimed key card.
func (db *DB) RegenerateTrafficCardKey(cardID, newCodeHash string, now int64) (*core.TrafficCardRecord, error) {
	if db.ReadOnly {
		return nil, core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	card, err := loadTrafficCardForAdminTx(tx, cardID)
	if err != nil {
		return nil, err
	}
	if card.UsedAt != 0 {
		return nil, core.ErrTrafficCardAlreadyUsed
	}
	if card.ExpiresAt != 0 && now >= card.ExpiresAt {
		return nil, core.ErrTrafficCardExpired
	}
	card.CodeHash = newCodeHash
	card.OwnerID = ""
	if err := replaceTrafficCardTx(tx, card); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return card, nil
}

// AssignTrafficCard assigns an unused, unexpired reset card to a user and auto-applies automatic cards.
func (db *DB) AssignTrafficCard(cardID, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) (*core.TrafficCardRecord, error) {
	if db.ReadOnly {
		return nil, core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	publicationQuotaMutationLock.Lock()
	defer publicationQuotaMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	card, err := loadTrafficCardForAdminTx(tx, cardID)
	if err != nil {
		return nil, err
	}
	if card.UsedAt != 0 {
		return nil, core.ErrTrafficCardAlreadyUsed
	}
	if card.ExpiresAt != 0 && now >= card.ExpiresAt {
		return nil, core.ErrTrafficCardExpired
	}
	definition := &pb.TrafficResetCard{}
	if err := proto.Unmarshal(card.Payload, definition); err != nil {
		return nil, err
	}
	var applyFn func([]byte, []byte) ([]byte, error)
	if definition.Automatic {
		applyFn = apply
	}
	card.CodeHash = ""
	if err := applyTrafficCardTx(tx, card, ownerID, now, applyFn); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return card, nil
}

func (db *DB) SaveTrafficLog(record core.TrafficLogRecord, cutoff int64) error {
	if db.ReadOnly {
		return core.ErrDatabaseUnavailable
	}
	trafficStoreMu.Lock()
	defer trafficStoreMu.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	erased, err := erasedTrafficLogTx(tx, record.Payload)
	if err != nil {
		return err
	}
	if erased {
		return nil
	}
	if _, err = tx.Exec(`DELETE FROM traffic_deduction_logs WHERE created_at < ?`, cutoff); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM traffic_deduction_logs WHERE id = ?`, record.ID); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO traffic_deduction_logs (id, payload, created_at) VALUES (?, ?, ?)`, record.ID, base64.StdEncoding.EncodeToString(record.Payload), record.CreatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) ListTrafficLogs(cursor string, limit int, cutoff int64) ([]core.TrafficLogRecord, error) {
	if limit < 1 || limit > 100 {
		limit = 100
	}
	if _, err := db.Exec(`DELETE FROM traffic_deduction_logs WHERE created_at < ?`, cutoff); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, payload, created_at FROM traffic_deduction_logs WHERE created_at >= ? AND (? = '' OR id < ?) ORDER BY id DESC LIMIT ?`, cutoff, cursor, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := []core.TrafficLogRecord{}
	for rows.Next() {
		var record core.TrafficLogRecord
		var encoded string
		if err := rows.Scan(&record.ID, &encoded, &record.CreatedAt); err != nil {
			return nil, err
		}
		record.Payload, err = base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, err
		}
		logs = append(logs, record)
	}
	return logs, rows.Err()
}
