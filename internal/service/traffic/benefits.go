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
	"renop/internal/core"
	"time"

	"github.com/404Setup/RenoP/pkg/pb"

	"google.golang.org/protobuf/proto"
)

func benefits(state *core.AppState, username string) []*pb.TrafficResetBenefit {
	if state == nil || state.GetDB() == nil {
		return nil
	}
	store, ok := state.GetDB().(core.TrafficStoreDB)
	if !ok {
		return nil
	}
	accountID, err := store.TrafficAccountID(username)
	if err != nil {
		return nil
	}
	payload, err := store.LoadTrafficSubject("user-id:" + accountID)
	if err != nil {
		return nil
	}
	stored := &pb.TrafficSubjectState{}
	if proto.Unmarshal(payload, stored) != nil {
		return nil
	}
	active := []*pb.TrafficResetBenefit{}
	now := time.Now().UnixMilli()
	for _, benefit := range stored.Benefits {
		if benefit.ExpiresAt == 0 || benefit.ExpiresAt > now {
			active = append(active, benefit)
		}
	}
	return active
}
