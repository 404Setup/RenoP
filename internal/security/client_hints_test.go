/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package security

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseClientInfoWindows11(t *testing.T) {
	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	secCHUA := `"Google Chrome";v="125", "Chromium";v="125", "Not.A/Brand";v="24"`
	secCHPlatform := `"Windows"`
	secCHPlatformVersion := `"15.0.0"`
	secCHArch := `"x86"`
	secCHBitness := `"64"`

	info := ParseClientInfo(ua, secCHUA, "?0", secCHPlatform, secCHPlatformVersion, secCHArch, secCHBitness, "")
	require.Equal(t, "Windows 11", info.OSName)
	require.Equal(t, "11 (15.0.0)", info.OSVersion)
	require.Equal(t, "Google Chrome", info.Browser)
	require.Equal(t, "125", info.BrowserVersion)
	require.Equal(t, "x86", info.Architecture)
	require.Equal(t, "64", info.Bitness)
	require.False(t, info.IsMobile)
	require.False(t, info.IsHeadless)
	require.False(t, info.UASpoofed)
}

func TestParseClientInfoWindows10(t *testing.T) {
	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	secCHUA := `"Google Chrome";v="125", "Chromium";v="125"`
	secCHPlatform := `"Windows"`
	secCHPlatformVersion := `"10.0.0"`

	info := ParseClientInfo(ua, secCHUA, "?0", secCHPlatform, secCHPlatformVersion, "x86", "64", "")
	require.Equal(t, "Windows 10", info.OSName)
	require.Equal(t, "10 (10.0.0)", info.OSVersion)
	require.False(t, info.UASpoofed)
}

func TestParseClientInfoMacOS(t *testing.T) {
	ua := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	secCHUA := `"Google Chrome";v="125", "Chromium";v="125"`
	secCHPlatform := `"macOS"`
	secCHPlatformVersion := `"14.4.1"`

	info := ParseClientInfo(ua, secCHUA, "?0", secCHPlatform, secCHPlatformVersion, "arm", "64", "")
	require.Equal(t, "macOS Sonoma", info.OSName)
	require.Equal(t, "14.4.1", info.OSVersion)
	require.False(t, info.UASpoofed)
}

func TestParseClientInfoUASpoofing(t *testing.T) {
	// Sec-CH-UA-Platform says Windows, but User-Agent claims Macintosh!
	ua := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Safari/605.1.15"
	secCHUA := `"Google Chrome";v="125", "Chromium";v="125"`
	secCHPlatform := `"Windows"`
	secCHPlatformVersion := `"15.0.0"`

	info := ParseClientInfo(ua, secCHUA, "?0", secCHPlatform, secCHPlatformVersion, "x86", "64", "")
	require.True(t, info.UASpoofed)
	require.Contains(t, info.SpoofReason, "platform_mismatch")
}

func TestParseClientInfoHeadless(t *testing.T) {
	ua := "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/125.0.6422.60 Safari/537.36"
	info := ParseClientInfo(ua, "", "?0", "Linux", "", "", "", "")
	require.True(t, info.IsHeadless)

	// Python script
	uaScript := "python-requests/2.31.0"
	infoScript := ParseClientInfo(uaScript, "", "?0", "", "", "", "", "")
	require.True(t, infoScript.IsHeadless)
}
