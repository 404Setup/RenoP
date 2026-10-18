/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package pbconv

import (
	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"
)

func APITokenTargetsFromMessage(targets map[string]*pb.APITokenTargetValues) map[string][]string {
	if len(targets) == 0 {
		return nil
	}
	result := make(map[string][]string, len(targets))
	for scope, values := range targets {
		if values != nil {
			result[scope] = append([]string(nil), values.GetValues()...)
		}
	}
	return result
}

func APITokenMessage(token *core.APIToken) *pb.APITokenDetails {
	if token == nil {
		return nil
	}
	result := &pb.APITokenDetails{
		Id:        token.ID,
		Name:      token.Name,
		Scopes:    append([]string(nil), token.Scopes...),
		CreatedAt: token.CreatedAt,
		Disabled:  token.Disabled,
	}
	if token.IPPolicy != nil {
		result.IpPolicy = IPPolicyMessage(token.IPPolicy)
	}
	if token.ExpiresAt != nil {
		val := *token.ExpiresAt
		result.ExpiresAt = &val
	}
	if len(token.Targets) != 0 {
		result.Targets = make(map[string]*pb.APITokenTargetValues, len(token.Targets))
		for scope, values := range token.Targets {
			result.Targets[scope] = &pb.APITokenTargetValues{Values: append([]string(nil), values...)}
		}
	}
	return result
}
