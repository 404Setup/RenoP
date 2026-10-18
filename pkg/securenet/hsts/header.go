/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package hsts

import (
	"strings"
	"time"
)

const maxPolicyTTL = 2 * 365 * 24 * time.Hour

// parseHeader parses Strict-Transport-Security response header values in accordance with RFC 6797 §6.1.
// Per RFC 6797 §8.1, only the first syntactically valid STS header field is processed.
func parseHeader(values []string) (maxAge time.Duration, includeSubDomains bool, ok bool) {
	for _, raw := range values {
		age, sub, valid := parseSingleHeader(raw)
		if valid {
			return age, sub, true
		}
	}
	return 0, false, false
}

func parseSingleHeader(raw string) (maxAge time.Duration, includeSubDomains bool, ok bool) {
	if strings.TrimSpace(raw) == "" {
		return 0, false, false
	}
	var (
		sawMaxAge     bool
		sawSubDomains bool
		seenTokens    [8]string
		seenCount     int
	)
	rest := raw
	for rest != "" {
		var part string
		if semi := strings.IndexByte(rest, ';'); semi >= 0 {
			part = rest[:semi]
			rest = rest[semi+1:]
		} else {
			part = rest
			rest = ""
		}
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name := part
		val := ""
		hasVal := false
		if eq := strings.IndexByte(part, '='); eq >= 0 {
			name = strings.TrimSpace(part[:eq])
			val = strings.TrimSpace(part[eq+1:])
			hasVal = true
		}
		if !isValidToken(name) {
			return 0, false, false
		}
		lowerName := strings.ToLower(name)
		for i := 0; i < seenCount; i++ {
			if seenTokens[i] == lowerName {
				// RFC 6797 §6.1: directives MUST NOT appear more than once in an STS field.
				return 0, false, false
			}
		}
		if seenCount < len(seenTokens) {
			seenTokens[seenCount] = lowerName
			seenCount++
		}
		switch lowerName {
		case "max-age":
			if !hasVal || sawMaxAge {
				return 0, false, false
			}
			unquoted, validVal := unquoteDirectiveValue(val)
			if !validVal {
				return 0, false, false
			}
			seconds, validInt := parseDeltaSeconds(unquoted)
			if !validInt {
				return 0, false, false
			}
			sawMaxAge = true
			if seconds > uint64(maxPolicyTTL/time.Second) {
				maxAge = maxPolicyTTL
			} else {
				maxAge = time.Duration(seconds) * time.Second
			}
		case "includesubdomains":
			if hasVal || sawSubDomains {
				return 0, false, false
			}
			sawSubDomains = true
			includeSubDomains = true
		default:
			if hasVal {
				if _, validVal := unquoteDirectiveValue(val); !validVal {
					return 0, false, false
				}
			}
		}
	}
	if !sawMaxAge {
		return 0, false, false
	}
	return maxAge, includeSubDomains, true
}

func unquoteDirectiveValue(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	if s[0] != '"' {
		if strings.IndexByte(s, '"') >= 0 {
			return "", false
		}
		return s, isValidToken(s)
	}
	if len(s) < 2 || s[len(s)-1] != '"' {
		return "", false
	}
	inner := s[1 : len(s)-1]
	if strings.IndexByte(inner, '"') >= 0 {
		return "", false
	}
	return inner, true
}

func parseDeltaSeconds(s string) (uint64, bool) {
	if s == "" {
		return 0, false
	}
	var n uint64
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0, false
		}
		digit := uint64(ch - '0')
		if n > (uint64(maxPolicyTTL/time.Second))/10 {
			n = uint64(maxPolicyTTL / time.Second)
		} else {
			n = n*10 + digit
		}
	}
	return n, true
}

func isValidToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch <= 0x20 || ch >= 0x7f {
			return false
		}
		switch ch {
		case '(', ')', '<', '>', '@', ',', ';', ':', '\\', '"', '/', '[', ']', '?', '=', '{', '}':
			return false
		}
	}
	return true
}
