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
	"crypto/sha256"
	"renop/pkg/hex"
	"strconv"
	"strings"
)

// ClientInfo holds structured device, OS, and browser metadata inspected from Client Hints and User-Agent.
type ClientInfo struct {
	UserAgent       string `json:"user_agent"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	OSName          string `json:"os_name"`
	OSVersion       string `json:"os_version"`
	Browser         string `json:"browser"`
	BrowserVersion  string `json:"browser_version"`
	Architecture    string `json:"architecture"`
	Bitness         string `json:"bitness"`
	Model           string `json:"model"`
	IsMobile        bool   `json:"is_mobile"`
	IsHeadless      bool   `json:"is_headless"`
	UASpoofed       bool   `json:"ua_spoofed"`
	SpoofReason     string `json:"spoof_reason,omitempty"`
}

// CleanHint removes surrounding quotes and whitespace from Client Hint values.
func CleanHint(val string) string {
	val = strings.TrimSpace(val)
	val = strings.TrimPrefix(val, `"`)
	val = strings.TrimSuffix(val, `"`)
	return strings.TrimSpace(val)
}

// ParseMajorVersion parses the leading integer from a semver-like version string.
func ParseMajorVersion(v string) int {
	v = strings.TrimSpace(v)
	if idx := strings.IndexAny(v, ".-_ "); idx != -1 {
		v = v[:idx]
	}
	n, _ := strconv.Atoi(v)
	return n
}

// DetectHeadlessBrowser checks whether the request headers indicate an automated or headless browser.
func DetectHeadlessBrowser(ua, secCHUA string) (bool, string) {
	uaLower := strings.ToLower(ua)
	secLower := strings.ToLower(secCHUA)

	// Explicit headless browser tokens
	headlessTokens := []string{
		"headlesschrome",
		"headless",
		"phantomjs",
		"puppeteer",
		"playwright",
		"selenium",
		"webdriver",
		"nightwatch",
		"cypress",
	}
	for _, tok := range headlessTokens {
		if strings.Contains(uaLower, tok) {
			return true, "ua_headless_token:" + tok
		}
		if strings.Contains(secLower, tok) {
			return true, "ch_headless_token:" + tok
		}
	}

	// Non-browser automation / script clients presenting as browser session
	scriptClients := []string{
		"curl/",
		"python-requests/",
		"python-urllib",
		"aiohttp/",
		"go-http-client/",
		"wget/",
		"postmanruntime/",
		"httpie/",
		"axios/",
		"node-fetch/",
		"undici/",
		"java/",
		"apache-httpclient/",
	}
	for _, client := range scriptClients {
		if strings.HasPrefix(uaLower, client) || strings.Contains(uaLower, " "+client) {
			return true, "script_client:" + client
		}
	}

	return false, ""
}

// ParseClientInfo extracts OS version, browser, hardware architecture, and checks for spoofing.
func ParseClientInfo(ua, secCHUA, secCHMobile, secCHPlatform, secCHPlatformVersion, secCHArch, secCHBitness, secCHModel string) ClientInfo {
	info := ClientInfo{
		UserAgent:       ua,
		Platform:        CleanHint(secCHPlatform),
		PlatformVersion: CleanHint(secCHPlatformVersion),
		Architecture:    CleanHint(secCHArch),
		Bitness:         CleanHint(secCHBitness),
		Model:           CleanHint(secCHModel),
		IsMobile:        secCHMobile == "?1",
	}

	// Check for headless browser
	if isHeadless, reason := DetectHeadlessBrowser(ua, secCHUA); isHeadless {
		info.IsHeadless = true
		info.SpoofReason = reason
	}

	// Parse OS and OS version
	parseOSDetails(&info)

	// Parse Browser and Browser version
	parseBrowserDetails(&info, secCHUA)

	// Cross-check for User-Agent spoofing
	detectUASpoofing(&info, secCHUA, secCHMobile)

	return info
}

func parseOSDetails(info *ClientInfo) {
	uaLower := strings.ToLower(info.UserAgent)
	platform := info.Platform
	platformVer := info.PlatformVersion

	if platform == "" {
		// Infer platform from UA
		switch {
		case strings.Contains(uaLower, "windows"):
			platform = "Windows"
		case strings.Contains(uaLower, "macintosh") || strings.Contains(uaLower, "mac os x"):
			platform = "macOS"
		case strings.Contains(uaLower, "android"):
			platform = "Android"
		case strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "ipad"):
			platform = "iOS"
		case strings.Contains(uaLower, "linux"):
			platform = "Linux"
		}
		info.Platform = platform
	}

	switch platform {
	case "Windows":
		// Precise Windows 11 vs Windows 10 detection using sec-ch-ua-platform-version
		if platformVer != "" {
			major := ParseMajorVersion(platformVer)
			if major >= 13 {
				info.OSName = "Windows 11"
				info.OSVersion = "11 (" + platformVer + ")"
			} else if major >= 1 || strings.HasPrefix(platformVer, "10.") {
				info.OSName = "Windows 10"
				info.OSVersion = "10 (" + platformVer + ")"
			} else if strings.HasPrefix(platformVer, "0.3") {
				info.OSName = "Windows 8.1"
				info.OSVersion = "8.1"
			} else if strings.HasPrefix(platformVer, "0.2") {
				info.OSName = "Windows 8"
				info.OSVersion = "8"
			} else if strings.HasPrefix(platformVer, "0.1") {
				info.OSName = "Windows 7"
				info.OSVersion = "7"
			} else {
				info.OSName = "Windows"
				info.OSVersion = platformVer
			}
		} else {
			// Fallback to UA matching
			switch {
			case strings.Contains(uaLower, "windows nt 10.0"):
				info.OSName = "Windows 10/11"
				info.OSVersion = "10.0"
			case strings.Contains(uaLower, "windows nt 6.3"):
				info.OSName = "Windows 8.1"
				info.OSVersion = "6.3"
			case strings.Contains(uaLower, "windows nt 6.2"):
				info.OSName = "Windows 8"
				info.OSVersion = "6.2"
			case strings.Contains(uaLower, "windows nt 6.1"):
				info.OSName = "Windows 7"
				info.OSVersion = "6.1"
			default:
				info.OSName = "Windows"
				info.OSVersion = "Unknown"
			}
		}

	case "macOS":
		if platformVer != "" {
			major := ParseMajorVersion(platformVer)
			switch major {
			case 15:
				info.OSName = "macOS Sequoia"
			case 14:
				info.OSName = "macOS Sonoma"
			case 13:
				info.OSName = "macOS Ventura"
			case 12:
				info.OSName = "macOS Monterey"
			case 11:
				info.OSName = "macOS Big Sur"
			default:
				info.OSName = "macOS"
			}
			info.OSVersion = platformVer
		} else {
			info.OSName = "macOS"
			if _, after, ok := strings.Cut(uaLower, "mac os x "); ok {
				verPart := after
				if end := strings.IndexAny(verPart, "); "); end != -1 {
					verPart = verPart[:end]
				}
				info.OSVersion = strings.ReplaceAll(verPart, "_", ".")
			}
		}

	case "Android":
		if platformVer != "" {
			major := ParseMajorVersion(platformVer)
			if major > 0 {
				info.OSName = "Android " + strconv.Itoa(major)
				info.OSVersion = platformVer
			} else {
				info.OSName = "Android"
				info.OSVersion = platformVer
			}
		} else {
			info.OSName = "Android"
			if _, after, ok := strings.Cut(uaLower, "android "); ok {
				verPart := after
				if end := strings.IndexAny(verPart, ";)"); end != -1 {
					verPart = verPart[:end]
				}
				info.OSVersion = strings.TrimSpace(verPart)
			}
		}

	case "iOS":
		info.OSName = "iOS"
		info.OSVersion = platformVer
		if info.OSVersion == "" && strings.Contains(uaLower, "os ") {
			if _, after, ok := strings.Cut(uaLower, "os "); ok {
				verPart := after
				if end := strings.IndexAny(verPart, " _like;)"); end != -1 {
					verPart = verPart[:end]
				}
				info.OSVersion = strings.ReplaceAll(verPart, "_", ".")
			}
		}

	case "Linux":
		info.OSName = "Linux"
		info.OSVersion = platformVer
		if strings.Contains(uaLower, "ubuntu") {
			info.OSName = "Ubuntu Linux"
		} else if strings.Contains(uaLower, "fedora") {
			info.OSName = "Fedora Linux"
		} else if strings.Contains(uaLower, "debian") {
			info.OSName = "Debian Linux"
		}

	default:
		info.OSName = platform
		if info.OSName == "" || info.OSName == "Unknown" {
			if tool := DetectToolInfo(info.UserAgent); tool != nil && tool.OS != "" {
				info.OSName = tool.OS
			} else {
				info.OSName = "Unknown"
			}
		}
		info.OSVersion = platformVer
	}
}

func parseBrowserDetails(info *ClientInfo, secCHUA string) {
	uaLower := strings.ToLower(info.UserAgent)

	// Check Client Hints first
	if secCHUA != "" {
		brands := parseBrandList(secCHUA)
		// Prefer specific recognizable browsers over generic "Chromium" or "Not.A/Brand"
		for _, b := range brands {
			nameLower := strings.ToLower(b.Name)
			if strings.Contains(nameLower, "not") || strings.Contains(nameLower, "brand") {
				continue
			}
			if strings.Contains(nameLower, "edge") {
				info.Browser = "Microsoft Edge"
				info.BrowserVersion = b.Version
				return
			}
			if strings.Contains(nameLower, "chrome") {
				info.Browser = "Google Chrome"
				info.BrowserVersion = b.Version
				return
			}
			if strings.Contains(nameLower, "brave") {
				info.Browser = "Brave"
				info.BrowserVersion = b.Version
				return
			}
			if strings.Contains(nameLower, "opera") {
				info.Browser = "Opera"
				info.BrowserVersion = b.Version
				return
			}
			if strings.Contains(nameLower, "chromium") {
				info.Browser = "Chromium"
				info.BrowserVersion = b.Version
			}
		}
		if info.Browser != "" {
			return
		}
	}

	// Fallback to User-Agent
	switch {
	case strings.Contains(uaLower, "edg/"):
		info.Browser = "Microsoft Edge"
		info.BrowserVersion = extractUAVersion(info.UserAgent, "Edg/")
	case strings.Contains(uaLower, "chrome/") && !strings.Contains(uaLower, "edg/"):
		info.Browser = "Google Chrome"
		info.BrowserVersion = extractUAVersion(info.UserAgent, "Chrome/")
	case strings.Contains(uaLower, "firefox/"):
		info.Browser = "Firefox"
		info.BrowserVersion = extractUAVersion(info.UserAgent, "Firefox/")
	case strings.Contains(uaLower, "safari/") && !strings.Contains(uaLower, "chrome/"):
		info.Browser = "Safari"
		info.BrowserVersion = extractUAVersion(info.UserAgent, "Version/")
	default:
		if tool := DetectToolInfo(info.UserAgent); tool != nil {
			info.Browser = tool.Name
			info.BrowserVersion = tool.Version
			if info.OSName == "" || info.OSName == "Unknown" {
				info.OSName = tool.OS
			}
			if info.Architecture == "" {
				info.Architecture = tool.Architecture
			}
		} else {
			info.Browser = "Unknown"
		}
	}
}

type brandItem struct {
	Name    string
	Version string
}

func parseBrandList(header string) []brandItem {
	var items []brandItem
	parts := strings.SplitSeq(header, ",")
	for p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		// e.g. "Google Chrome";v="125"
		sub := strings.Split(p, ";")
		name := CleanHint(sub[0])
		ver := ""
		if len(sub) > 1 {
			ver = CleanHint(strings.TrimPrefix(strings.TrimSpace(sub[1]), "v="))
		}
		if name != "" {
			items = append(items, brandItem{Name: name, Version: ver})
		}
	}
	return items
}

func extractUAVersion(ua, prefix string) string {
	_, after, ok := strings.Cut(ua, prefix)
	if !ok {
		return ""
	}
	sub := after
	if end := strings.IndexAny(sub, " )"); end != -1 {
		return sub[:end]
	}
	return sub
}

func detectUASpoofing(info *ClientInfo, secCHUA, secCHMobile string) {
	if info.UASpoofed || info.Platform == "" || info.UserAgent == "" {
		return
	}
	uaLower := strings.ToLower(info.UserAgent)

	// Platform spoof checks:
	switch info.Platform {
	case "Windows":
		if strings.Contains(uaLower, "macintosh") || strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "android") {
			info.UASpoofed = true
			info.SpoofReason = "platform_mismatch_windows_vs_ua"
			return
		}
	case "macOS":
		if strings.Contains(uaLower, "windows nt") || strings.Contains(uaLower, "android") || strings.Contains(uaLower, "iphone") {
			info.UASpoofed = true
			info.SpoofReason = "platform_mismatch_macos_vs_ua"
			return
		}
	case "Linux":
		if strings.Contains(uaLower, "windows nt") || strings.Contains(uaLower, "macintosh") {
			info.UASpoofed = true
			info.SpoofReason = "platform_mismatch_linux_vs_ua"
			return
		}
	case "Android":
		if strings.Contains(uaLower, "iphone") || (strings.Contains(uaLower, "windows nt") && !strings.Contains(uaLower, "android")) {
			info.UASpoofed = true
			info.SpoofReason = "platform_mismatch_android_vs_ua"
			return
		}
	case "iOS":
		if strings.Contains(uaLower, "android") || strings.Contains(uaLower, "windows nt") {
			info.UASpoofed = true
			info.SpoofReason = "platform_mismatch_ios_vs_ua"
			return
		}
	}

	// Mobile flag spoof checks
	if secCHMobile == "?1" && strings.Contains(uaLower, "windows nt") && !strings.Contains(uaLower, "mobile") && !strings.Contains(uaLower, "phone") {
		info.UASpoofed = true
		info.SpoofReason = "mobile_flag_mismatch"
		return
	}
	if secCHMobile == "?0" && strings.Contains(uaLower, "android") && strings.Contains(uaLower, "mobile") {
		info.UASpoofed = true
		info.SpoofReason = "desktop_flag_mismatch"
		return
	}

	// Browser brand spoof checks
	if secCHUA != "" {
		secLower := strings.ToLower(secCHUA)
		if (strings.Contains(secLower, "chrome") || strings.Contains(secLower, "chromium")) &&
			strings.Contains(uaLower, "firefox/") && !strings.Contains(uaLower, "chrome/") {
			info.UASpoofed = true
			info.SpoofReason = "brand_mismatch_chromium_ch_with_firefox_ua"
			return
		}
	}
}

// FingerprintWithHints generates an enhanced fingerprint incorporating Client Hints when available.
func FingerprintWithHints(language, languages, client, ip string, hints ClientInfo) string {
	parts := []string{
		language,
		languages,
		client,
		ip,
		hints.Platform,
		hints.PlatformVersion,
		hints.Architecture,
		hints.Model,
	}
	digest := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(digest[:])
}
