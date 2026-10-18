/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package core

import "errors"

var (
	ErrTrafficCardUnavailable = errors.New("traffic reset card is unavailable")
	ErrTrafficCardNotFound    = errors.New("traffic reset card not found")
	ErrTrafficCardAlreadyUsed = errors.New("traffic reset card already used")
	ErrTrafficCardExpired     = errors.New("traffic reset card expired")
)

type TrafficCardRecord struct {
	ID        string
	CodeHash  string
	OwnerID   string
	Payload   []byte
	ExpiresAt int64
	UsedAt    int64
}

type TrafficLogRecord struct {
	ID        string
	Payload   []byte
	CreatedAt int64
}

type TrafficStoreDB interface {
	TrafficAccountID(username string) (string, error)
	LoadTrafficSubject(subject string) ([]byte, error)
	UpdateTrafficSubject(subject string, mutate func([]byte) ([]byte, error)) ([]byte, error)
	UpdateTrafficPools(subjects []string, mutate func(map[string][]byte) (map[string][]byte, *TrafficLogRecord, error), cutoff int64) error
	CreateTrafficCard(card TrafficCardRecord) error
	DeliverTrafficCards(cards []TrafficCardRecord, now int64, apply func([]byte, []byte) ([]byte, error)) error
	ListTrafficCards(ownerID string, now int64) ([]TrafficCardRecord, error)
	ListAllTrafficCards(limit int) ([]TrafficCardRecord, error)
	TrafficAccountUsername(ownerID string) string
	FindTrafficCard(codeHash string, now int64) (*TrafficCardRecord, error)
	ClaimTrafficCard(codeHash, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) (*TrafficCardRecord, error)
	UseTrafficCard(cardID, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) error
	RevokeTrafficCard(cardID string) error
	RegenerateTrafficCardKey(cardID, newCodeHash string, now int64) (*TrafficCardRecord, error)
	AssignTrafficCard(cardID, ownerID string, now int64, apply func([]byte, []byte) ([]byte, error)) (*TrafficCardRecord, error)
	SaveTrafficLog(record TrafficLogRecord, cutoff int64) error
	ListTrafficLogs(cursor string, limit int, cutoff int64) ([]TrafficLogRecord, error)
}
