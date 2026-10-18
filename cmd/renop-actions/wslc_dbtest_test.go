/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package main

import (
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"
)

func TestWSLCRejectsInvalidOptionsBeforeLaunching(t *testing.T) {
	for _, arguments := range [][]string{
		{"-drivers", ""},
		{"-drivers", "unsupported"},
		{"-mysql-port", "80"},
		{"-postgres-port", "65536"},
		{"-ready-timeout", "1"},
	} {
		if err := runTestDatabasesWSLC(arguments); err == nil {
			t.Fatalf("invalid options were accepted: %v", arguments)
		}
	}
}

func TestWSLCReadinessIsBounded(t *testing.T) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	err = waitWSLCDatabase(context.Background(), goPath, "invalid-probe", nil, 20*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("readiness failure did not respect its deadline: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitWSLCDatabase(ctx, goPath, "invalid-probe", nil, time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("readiness did not respect parent cancellation: %v", err)
	}
}
