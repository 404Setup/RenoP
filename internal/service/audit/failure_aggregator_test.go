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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"renop/internal/core"
)

func TestFailureAggregatorMergesSameIPAndUser(t *testing.T) {
	state := core.NewAppState()
	received := make(chan *core.AuditLogEntry, 10)
	go func() {
		for entry := range state.Inner.AuditLogChan {
			received <- entry
		}
	}()

	aggregator := &FailureAggregator{
		entries: make(map[failureKey]*failureEntry),
		window:  50 * time.Millisecond,
	}

	// 3 failures for alice from 192.0.2.1
	aggregator.Record(state, "alice", "192.0.2.1", "BasicAuth", "curl/7.88.1")
	aggregator.Record(state, "alice", "192.0.2.1", "BasicAuth", "curl/7.88.1")
	aggregator.Record(state, "alice", "192.0.2.1", "BasicAuth", "curl/7.88.1")

	// 1 failure for bob from 192.0.2.2
	aggregator.Record(state, "bob", "192.0.2.2", "Password", "Mozilla/5.0")

	// Wait for window to expire
	time.Sleep(100 * time.Millisecond)

	var entries []*core.AuditLogEntry
	timeout := time.After(500 * time.Millisecond)
collect:
	for len(entries) < 2 {
		select {
		case e := <-received:
			entries = append(entries, e)
		case <-timeout:
			break collect
		}
	}

	require.Len(t, entries, 2)

	var aliceEntry, bobEntry *core.AuditLogEntry
	for _, e := range entries {
		if e.Username == "alice" {
			aliceEntry = e
		} else if e.Username == "bob" {
			bobEntry = e
		}
	}

	require.NotNil(t, aliceEntry)
	assert.Equal(t, ActionAuthFailed, aliceEntry.Action)
	assert.Contains(t, aliceEntry.Details, "3 attempts")
	assert.Equal(t, "192.0.2.1", aliceEntry.IP)
	assert.Equal(t, "BasicAuth", aliceEntry.AuthMethod)

	require.NotNil(t, bobEntry)
	assert.Equal(t, ActionAuthFailed, bobEntry.Action)
	assert.Equal(t, "Authentication failed via Password", bobEntry.Details)
	assert.Equal(t, "192.0.2.2", bobEntry.IP)
}
