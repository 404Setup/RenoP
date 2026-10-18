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

import (
	"fmt"
	"strings"

	"renop/internal/security"
)

// FormatUserAgentDevice parses a raw User-Agent header into a clean, human-readable device/browser/tool label.
// Examples: "Windows (Chrome)", "Cargo 1.78.0 (Linux, x86_64)", "Docker 24.0.7 (Linux, amd64)", "npm 10.5.0 (Linux, x64)".
func FormatUserAgentDevice(ua string) string {
	ua = strings.TrimSpace(ua)
	if ua == "" || strings.EqualFold(ua, "unknown") {
		return "Unknown Device"
	}

	// 1. Detect developer tools, package managers, and automation CLI clients
	if tool := security.DetectToolInfo(ua); tool != nil {
		namePart := tool.Name
		if tool.Version != "" {
			namePart += " " + tool.Version
		}
		var meta []string
		if tool.OS != "" {
			meta = append(meta, tool.OS)
		}
		if tool.Architecture != "" {
			meta = append(meta, tool.Architecture)
		}
		if tool.Runtime != "" {
			meta = append(meta, tool.Runtime)
		}
		if len(meta) > 0 {
			return fmt.Sprintf("%s (%s)", namePart, strings.Join(meta, ", "))
		}
		return namePart
	}

	// Detect Operating System
	os := "Unknown OS"
	switch {
	case strings.Contains(ua, "iPhone"):
		os = "iPhone"
	case strings.Contains(ua, "iPad"):
		os = "iPad"
	case strings.Contains(ua, "Android"):
		os = "Android"
	case strings.Contains(ua, "Windows NT") || strings.Contains(ua, "Windows"):
		os = "Windows"
	case strings.Contains(ua, "Macintosh") || strings.Contains(ua, "Mac OS X"):
		os = "macOS"
	case strings.Contains(ua, "Linux"):
		os = "Linux"
	case strings.Contains(ua, "CrOS"):
		os = "ChromeOS"
	}

	// Detect Browser or Client
	browser := ""
	switch {
	case strings.Contains(ua, "Edg/") || strings.Contains(ua, "Edge/"):
		browser = "Edge"
	case strings.Contains(ua, "OPR/") || strings.Contains(ua, "Opera/"):
		browser = "Opera"
	case strings.Contains(ua, "Chrome/") && !strings.Contains(ua, "Chromium/"):
		browser = "Chrome"
	case strings.Contains(ua, "Firefox/"):
		browser = "Firefox"
	case strings.Contains(ua, "Safari/") && !strings.Contains(ua, "Chrome/"):
		browser = "Safari"
	case strings.Contains(ua, "curl/"):
		browser = "cURL"
	case strings.Contains(ua, "PostmanRuntime/"):
		browser = "Postman"
	}

	if os != "Unknown OS" && browser != "" {
		return fmt.Sprintf("%s (%s)", os, browser)
	}
	if os != "Unknown OS" {
		return os
	}
	if browser != "" {
		return browser
	}

	if len(ua) > 60 {
		return ua[:57] + "..."
	}
	return ua
}
