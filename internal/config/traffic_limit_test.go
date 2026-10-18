/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package config

import (
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestTrafficSettingsPreserveExplicitZeroAndUnlimitedAcrossReloads(t *testing.T) {
	original := DefaultConfig()
	original.TrafficLimit.Authenticated = TrafficQuotaTier{}
	original.TrafficLimit.Unauthenticated = TrafficQuotaTier{}
	original.TrafficLimit.Enhanced.Enabled = true
	original.IPDatabase.Mode = "api"
	jsonData, err := json.MarshalOf(original)
	require.NoError(t, err)
	yamlData, err := yaml.Marshal(original)
	require.NoError(t, err)
	for _, decode := range []func(*Config) error{
		func(next *Config) error { return json.UnmarshalOf(jsonData, next) },
		func(next *Config) error { return yaml.Unmarshal(yamlData, next) },
	} {
		var next Config
		require.NoError(t, decode(&next))
		require.True(t, next.TrafficLimit.Authenticated.IsUnlimited())
		require.True(t, next.TrafficLimit.Unauthenticated.IsUnlimited())
		require.Zero(t, next.TrafficLimit.Authenticated.RecoveryAmountMB)
		require.Zero(t, next.TrafficLimit.Unauthenticated.MonthlyLimitMB)
		require.False(t, next.TrafficLimit.Enhanced.Enabled)
	}
	original = DefaultConfig()
	original.TrafficLimit.Authenticated.RecoveryAmountMB = 0
	original.TrafficLimit.Authenticated.MonthlyLimitMB = 0
	original.IPDatabase.Mode = "disabled"
	original.TrafficLimit.Enhanced.Enabled = true
	data, err := json.MarshalOf(original)
	require.NoError(t, err)
	var next Config
	require.NoError(t, json.UnmarshalOf(data, &next))
	require.Zero(t, next.TrafficLimit.Authenticated.RecoveryAmountMB)
	require.Zero(t, next.TrafficLimit.Authenticated.MonthlyLimitMB)
	require.True(t, next.TrafficLimit.Authenticated.MonthlyEnabled)
	require.False(t, next.TrafficLimit.Enhanced.Enabled)
}
