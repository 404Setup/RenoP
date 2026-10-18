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

type EnhancedTrafficConfig struct {
	Enabled          bool   `json:"enabled" yaml:"enabled"`
	AnonymousPercent uint32 `json:"anonymous_percent" yaml:"anonymous_percent"`
	IPv4Slash24      uint32 `json:"ipv4_slash24" yaml:"ipv4_slash24"`
	IPv4Slash23      uint32 `json:"ipv4_slash23" yaml:"ipv4_slash23"`
	IPv4Slash16      uint32 `json:"ipv4_slash16" yaml:"ipv4_slash16"`
}

func DefaultEnhancedTrafficConfig() EnhancedTrafficConfig {
	return EnhancedTrafficConfig{AnonymousPercent: 20, IPv4Slash24: 120, IPv4Slash23: 200, IPv4Slash16: 1200}
}

func (cfg *EnhancedTrafficConfig) setDefaults() {
	defaults := DefaultEnhancedTrafficConfig()
	if cfg.AnonymousPercent == 0 {
		cfg.AnonymousPercent = defaults.AnonymousPercent
	}
	if cfg.IPv4Slash24 == 0 {
		cfg.IPv4Slash24 = defaults.IPv4Slash24
	}
	if cfg.IPv4Slash23 == 0 {
		cfg.IPv4Slash23 = defaults.IPv4Slash23
	}
	if cfg.IPv4Slash16 == 0 {
		cfg.IPv4Slash16 = defaults.IPv4Slash16
	}
}
