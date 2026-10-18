/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package version

import (
	"strings"
	"testing"
)

func TestSummary(t *testing.T) {
	for _, field := range []string{"RenoP " + Version, "Release: " + ReleaseVersion, "Build: " + BuildVersion, "Software: " + SoftwareVersion} {
		if !strings.Contains(Summary(), field) {
			t.Fatalf("missing %q in version summary", field)
		}
	}
}

func TestCompareBuildVersions(t *testing.T) {
	tests := []struct {
		v1, v2   string
		expected int
	}{
		{"2026.100", "2026.100", 0},
		{"2026.100", "2026.101", -1},
		{"2026.101", "2026.100", 1},
		{"2025.500", "2026.10", -1},
		{"2026.10", "2025.500", 1},
		{"dev", "2026.100", -1},
		{"2026.100", "dev", 1},
		{"dev", "dev", 0},
		{"", "2026.100", -1},
		{"2026.100", "", 1},
	}

	for _, tt := range tests {
		got := CompareBuildVersions(tt.v1, tt.v2)
		if got != tt.expected {
			t.Errorf("CompareBuildVersions(%q, %q) = %d, expected %d", tt.v1, tt.v2, got, tt.expected)
		}
	}
}
