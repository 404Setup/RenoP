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
	"testing"

	"github.com/stretchr/testify/require"

	"renop/internal/core"
	"renop/internal/security"
)

func TestAPITokenMetadataConversion(t *testing.T) {
	expiresAt := int64(1735689600000)
	token := &core.APIToken{
		ID:        "tok_123",
		Name:      "deploy",
		Scopes:    []string{"pkg:read", "pkg:write"},
		Targets:   map[string][]string{"pkg:read": {"repo-a", "repo-b"}},
		CreatedAt: 1700000000000,
		ExpiresAt: &expiresAt,
		Disabled:  true,
		IPPolicy: &security.IPPolicy{
			Enabled:      true,
			CommonNearby: true,
			Rules: []security.Rule{
				{Kind: "cidr", Value: "192.0.2.0/24"},
				{Kind: "radius", Latitude: 37.7749, Longitude: -122.4194, RadiusKM: 50},
			},
		},
	}

	msg := APITokenMessage(token)
	require.NotNil(t, msg)
	require.Equal(t, token.ID, msg.GetId())
	require.Equal(t, token.Name, msg.GetName())
	require.Equal(t, token.Scopes, msg.GetScopes())
	require.True(t, msg.GetDisabled())
	require.Equal(t, expiresAt, msg.GetExpiresAt())
	require.Equal(t, map[string][]string{"pkg:read": {"repo-a", "repo-b"}}, APITokenTargetsFromMessage(msg.GetTargets()))

	require.NotNil(t, msg.GetIpPolicy())
	policy := IPPolicyFromMessage(msg.GetIpPolicy())
	require.True(t, policy.Enabled)
	require.True(t, policy.CommonNearby)
	require.Len(t, policy.Rules, 2)
	require.Equal(t, "cidr", policy.Rules[0].Kind)
	require.Equal(t, 50.0, policy.Rules[1].RadiusKM)
}
