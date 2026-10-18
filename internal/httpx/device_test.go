/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package httpx

import "testing"

func TestFormatUserAgentDevice(t *testing.T) {
	tests := []struct {
		ua   string
		want string
	}{
		{"", "Unknown Device"},
		{"Unknown", "Unknown Device"},
		{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Windows (Chrome)",
		},
		{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:109.0) Gecko/20100101 Firefox/119.0",
			"Windows (Firefox)",
		},
		{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0",
			"Windows (Edge)",
		},
		{
			"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
			"macOS (Safari)",
		},
		{
			"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			"iPhone (Safari)",
		},
		{
			"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
			"Android (Chrome)",
		},
		{
			"curl/7.88.1",
			"cURL 7.88.1",
		},
		{
			"cargo 1.78.0 (143a0f177 2024-04-30) x86_64-unknown-linux-gnu",
			"Cargo 1.78.0 (Linux, x86_64)",
		},
		{
			"npm/10.5.0 node/v20.12.0 linux x64",
			"npm 10.5.0 (Linux, x64, Node v20.12.0)",
		},
		{
			"docker/24.0.7 os/linux arch/amd64",
			"Docker 24.0.7 (Linux, amd64)",
		},
		{
			"git/2.43.0.windows.1",
			"Git 2.43.0.windows.1 (Windows)",
		},
		{
			"Apache-Maven/3.9.6 (Java 21.0.2; Windows 11 10.0)",
			"Apache Maven 3.9.6 (Windows, Java 21.0.2)",
		},
		{
			"CustomClient",
			"CustomClient",
		},
	}

	for _, tc := range tests {
		got := FormatUserAgentDevice(tc.ua)
		if got != tc.want {
			t.Errorf("FormatUserAgentDevice(%q) = %q, want %q", tc.ua, got, tc.want)
		}
	}
}
