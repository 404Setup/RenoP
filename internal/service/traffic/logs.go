/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package traffic

import (
	"fmt"
	"strings"
	"time"

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/auth"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"
)

const logRetention = 14 * 24 * time.Hour

func (m *TrafficManager) newLog(c fiber.Ctx, subject, fileKey string, amount, threads, now int64) *pb.TrafficDeductionLog {
	cfg := m.state.Inner.Config.Load()
	repository, _, _ := strings.Cut(strings.TrimPrefix(c.Path(), "/"), "/")
	if repository == "v2" {
		repository, _, _ = strings.Cut(strings.TrimPrefix(c.Path(), "/v2/"), "/")
	}
	entry := &pb.TrafficDeductionLog{Id: fmt.Sprintf("%019d-%s", now, id.New()), Ip: httpx.ExtractIP(c, &cfg.Server), File: fileKey,
		Repository: repository, Path: c.Path(), DeductedBytes: amount, Threads: threads, Resumed: strings.HasPrefix(c.Get("Range"), "bytes=") && !strings.HasPrefix(c.Get("Range"), "bytes=0-"), CreatedAt: now}
	if user := auth.GetUser(c); user != nil && strings.HasPrefix(subject, "user:") {
		entry.Username = user.Username
		entry.UserId = strings.TrimPrefix(m.durableSubject(subject), "user-id:")
	}
	return entry
}

func (m *TrafficManager) saveLog(entry *pb.TrafficDeductionLog) error {
	if m.store() == nil {
		return nil
	}
	payload, err := proto.Marshal(entry)
	if err != nil {
		return err
	}
	return m.store().SaveTrafficLog(core.TrafficLogRecord{ID: entry.Id, Payload: payload, CreatedAt: entry.CreatedAt}, time.Now().Add(-logRetention).UnixMilli())
}

func CleanExpiredLogs(state *core.AppState) error {
	manager := GetManager(state)
	if manager == nil || manager.store() == nil {
		return nil
	}
	_, err := manager.store().ListTrafficLogs("", 1, time.Now().Add(-logRetention).UnixMilli())
	return err
}
