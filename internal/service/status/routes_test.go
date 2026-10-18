/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package status

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"
)

func TestGetInstanceStatusIncludesUpdateState(t *testing.T) {
	app := fiber.New()
	state := core.NewAppState()

	app.Get("/api/status/instance", func(c fiber.Ctx) error {
		c.Locals("user", &config.User{Username: "admin", Roles: []string{"manager"}})
		return GetInstanceStatus(c, state)
	})

	req := httptest.NewRequest("GET", "/api/status/instance", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	var statusResp pb.InstanceStatus
	if err := proto.Unmarshal(body, &statusResp); err != nil {
		t.Fatalf("failed to unmarshal protobuf response: %v", err)
	}

	if statusResp.GetUpdateState() == nil {
		t.Fatalf("expected update_state to be present in response, got nil")
	}
	if statusResp.GetUpdateState().GetStatus() != "idle" {
		t.Fatalf("expected default update state status 'idle', got '%s'", statusResp.GetUpdateState().GetStatus())
	}
	if statusResp.GetUsedMemory() == 0 && statusResp.GetVssMemory() == 0 {
		t.Fatalf("expected non-zero process memory (RSS or VSS), got both zero")
	}
	if statusResp.GetUsedMemory() > 0 && statusResp.GetUsedMemory() < 1024*1024 {
		t.Fatalf("used_memory looks too small for bytes (got %d); unit regression?", statusResp.GetUsedMemory())
	}
	if statusResp.GetTotalMemory() < 64*1024*1024 {
		t.Fatalf("expected total system memory in bytes (>=64MiB), got %d", statusResp.GetTotalMemory())
	}
}

func TestGetInstanceStatusGuestReturnsTrimmed(t *testing.T) {
	app := fiber.New()
	state := core.NewAppState()

	app.Get("/api/status", func(c fiber.Ctx) error {
		return GetInstanceStatus(c, state)
	})
	app.Get("/api/status/instance", func(c fiber.Ctx) error {
		return GetInstanceStatus(c, state)
	})

	req := httptest.NewRequest("GET", "/api/status/instance", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	var statusResp pb.InstanceStatus
	if err := proto.Unmarshal(body, &statusResp); err != nil {
		t.Fatalf("failed to unmarshal protobuf response: %v", err)
	}

	if statusResp.GetUpdateState() != nil {
		t.Fatalf("expected update_state to be nil for guest, got %v", statusResp.GetUpdateState())
	}
	if statusResp.GetUsedMemory() != 0 {
		t.Fatalf("expected used_memory to be 0 for guest, got %d", statusResp.GetUsedMemory())
	}
	if statusResp.GetDiskTotal() == 0 {
		t.Fatalf("expected disk_total to be non-zero for guest, got 0")
	}

	statusReq := httptest.NewRequest("GET", "/api/status", nil)
	statusRespHttp, err := app.Test(statusReq)
	if err != nil || statusRespHttp.StatusCode != 200 {
		t.Fatalf("expected /api/status to return 200, got %v (err=%v)", statusRespHttp.StatusCode, err)
	}
	bodyStatus, _ := io.ReadAll(statusRespHttp.Body)
	var respFromStatus pb.InstanceStatus
	if err := proto.Unmarshal(bodyStatus, &respFromStatus); err != nil {
		t.Fatalf("failed to unmarshal /api/status response: %v", err)
	}
	if respFromStatus.GetDiskTotal() == 0 {
		t.Fatalf("expected disk_total to be non-zero from /api/status")
	}
}

func TestProcessMemoryBytesNonZero(t *testing.T) {
	rss, vss := processMemoryBytes()
	if rss == 0 && vss == 0 {
		t.Fatal("processMemoryBytes returned zeros")
	}
	t.Logf("RSS=%d (%.2f MiB) VSS=%d (%.2f MiB)", rss, float64(rss)/(1024*1024), vss, float64(vss)/(1024*1024))
	if rss > 2*1024*1024*1024 {
		t.Fatalf("RSS unreasonably large: %d", rss)
	}
}
