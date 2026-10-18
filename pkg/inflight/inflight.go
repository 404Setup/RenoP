/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package inflight coordinates concurrent operations keyed by path to coalesce or serialize work.
package inflight

import (
	"sync"
	"time"
)

// Download represents one in-flight operation tracked by a Manager.
type Download struct {
	Done    chan struct{}
	Success bool
}

// Manager tracks and serializes in-flight operations keyed by path.
type Manager struct {
	mu sync.Mutex
	m  map[string]*Download
}

// NewManager creates an initialized in-flight coordinator.
func NewManager() *Manager {
	return &Manager{
		m: make(map[string]*Download),
	}
}

// LockPath acquires an in-flight entry for path, returning the existing entry and loaded=true if already active.
func (mgr *Manager) LockPath(path string) (*Download, bool) {
	mgr.mu.Lock()
	defer mgr.mu.Unlock()

	if dl, ok := mgr.m[path]; ok {
		return dl, true
	}

	dl := &Download{
		Done:    make(chan struct{}),
		Success: false,
	}
	mgr.m[path] = dl
	return dl, false
}

// AcquirePath repeatedly attempts to lock path, waiting for any in-flight holder
// to finish before acquiring the lock for the caller.
func (mgr *Manager) AcquirePath(path string) *Download {
	for {
		dl, loaded := mgr.LockPath(path)
		if !loaded {
			return dl
		}
		mgr.Wait(dl)
	}
}

// UnlockPath completes the operation and wakes all waiters.
func (mgr *Manager) UnlockPath(path string, dl *Download, success bool) {
	mgr.mu.Lock()
	defer mgr.mu.Unlock()

	if current, ok := mgr.m[path]; ok && current == dl {
		dl.Success = success
		close(dl.Done)
		delete(mgr.m, path)
	}
}

// Wait blocks until the in-flight operation finishes.
func (mgr *Manager) Wait(dl *Download) {
	<-dl.Done
}

// WaitTimeout waits up to timeout for the operation to finish, reporting whether it completed.
func (mgr *Manager) WaitTimeout(dl *Download, timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-dl.Done:
		return true
	case <-timer.C:
		return false
	}
}
