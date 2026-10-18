/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package audit

import (
	"fmt"
	"sync"
	"time"

	"renop/internal/core"
)

type failureKey struct {
	username   string
	ip         string
	authMethod string
}

type failureEntry struct {
	state      *core.AppState
	username   string
	ip         string
	authMethod string
	userAgent  string
	count      int
	firstAt    int64
	lastAt     int64
	timer      *time.Timer
}

// FailureAggregator aggregates multiple authentication failures for the same user and IP within a sliding window.
type FailureAggregator struct {
	mu      sync.Mutex
	entries map[failureKey]*failureEntry
	window  time.Duration
}

var defaultAggregator = &FailureAggregator{
	entries: make(map[failureKey]*failureEntry),
	window:  15 * time.Second,
}

// RecordAuthFailure buffers a failed authentication attempt.
// Multiple failures for the same (username, ip, authMethod) within the aggregation window
// are combined into a single audit log entry.
func RecordAuthFailure(state *core.AppState, username, ip, authMethod, userAgent string) {
	if state == nil || username == "" || username == "guest" || username == "__invalid__" {
		return
	}
	defaultAggregator.Record(state, username, ip, authMethod, userAgent)
}

// FlushAuthFailures flushes any buffered authentication failures immediately (useful for shutdown & tests).
func FlushAuthFailures() {
	defaultAggregator.FlushAll()
}

// Record aggregates a failed authentication attempt.
func (a *FailureAggregator) Record(state *core.AppState, username, ip, authMethod, userAgent string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	key := failureKey{username: username, ip: ip, authMethod: authMethod}
	now := time.Now().UnixMilli()

	if entry, exists := a.entries[key]; exists {
		entry.count++
		entry.lastAt = now
		if userAgent != "" {
			entry.userAgent = userAgent
		}
		return
	}

	entry := &failureEntry{
		state:      state,
		username:   username,
		ip:         ip,
		authMethod: authMethod,
		userAgent:  userAgent,
		count:      1,
		firstAt:    now,
		lastAt:     now,
	}
	entry.timer = time.AfterFunc(a.window, func() {
		a.flushKey(key)
	})
	a.entries[key] = entry
}

func (a *FailureAggregator) flushKey(key failureKey) {
	a.mu.Lock()
	entry, exists := a.entries[key]
	if !exists {
		a.mu.Unlock()
		return
	}
	delete(a.entries, key)
	a.mu.Unlock()

	a.emit(entry)
}

// FlushAll immediately flushes all pending aggregated failures.
func (a *FailureAggregator) FlushAll() {
	a.mu.Lock()
	entries := make([]*failureEntry, 0, len(a.entries))
	for key, entry := range a.entries {
		if entry.timer != nil {
			entry.timer.Stop()
		}
		entries = append(entries, entry)
		delete(a.entries, key)
	}
	a.mu.Unlock()

	for _, entry := range entries {
		a.emit(entry)
	}
}

func (a *FailureAggregator) emit(entry *failureEntry) {
	if entry == nil || entry.state == nil {
		return
	}
	method := entry.authMethod
	if method == "" {
		method = "Password"
	}
	details := fmt.Sprintf("Authentication failed via %s", method)
	if entry.count > 1 {
		details = fmt.Sprintf("Authentication failed (%d attempts via %s)", entry.count, method)
	}
	Log(entry.state, &core.AuditLogEntry{
		Username:   entry.username,
		Operator:   entry.username,
		Action:     ActionAuthFailed,
		Details:    details,
		AuthMethod: method,
		IP:         entry.ip,
		CreatedAt:  entry.lastAt,
	})
}
