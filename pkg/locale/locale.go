/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package locale matches account and request languages to RenoP's supported catalogs.
package locale

import (
	"errors"
	"sort"
	"strings"

	"golang.org/x/text/language"
)

// Default is the fallback language for accounts and mail.
const Default = "en-US"

// ErrUnsupported indicates a preference that has no matching catalog.
var ErrUnsupported = errors.New("unsupported account language")

// Codes follows the canonical identifiers used by the frontend catalogs.
var Codes = [...]string{"en-US", "zh-Hans", "zh-Hant", "ko-KR", "ja-JP", "de-DE", "fr-FR", "ru-RU", "es-ES", "pt-PT"}

var legacyCodes = map[string][]string{
	"zh-Hans": {"zh-CN", "zh-SG"},
	"zh-Hant": {"zh-TW", "zh-HK", "zh-MO", "zh-YUE", "yue", "yue-HK"},
}

var matcher = language.NewMatcher(func() []language.Tag {
	tags := make([]language.Tag, len(Codes))
	for i, code := range Codes {
		tags[i] = language.Make(code)
	}
	return tags
}())

// Match canonicalizes a supported language or returns an empty string.
func Match(value string) string {
	if len(value) > 64 || strings.TrimSpace(value) == "" {
		return ""
	}
	value = strings.ReplaceAll(strings.TrimSpace(value), "_", "-")
	for canonical, aliases := range legacyCodes {
		for _, alias := range aliases {
			if strings.EqualFold(value, alias) {
				return canonical
			}
		}
	}
	for _, code := range Codes {
		if strings.EqualFold(value, code) {
			return code
		}
	}
	tag, err := language.Parse(value)
	if err != nil {
		return ""
	}
	base, _ := tag.Base()
	if base.String() == "yue" {
		script, _ := tag.Script()
		if script.String() == "Hans" {
			return "zh-Hans"
		}
		return "zh-Hant"
	}
	_, index, confidence := matcher.Match(tag)
	if confidence == language.No {
		return ""
	}
	return Codes[index]
}

// Resolve uses English when no supported account preference is available.
func Resolve(value string) string {
	if code := Match(value); code != "" {
		return code
	}
	return Default
}

// FromHeader respects Accept-Language quality weights and bounds parsing work.
func FromHeader(value string) string {
	if len(value) > 1024 {
		return Default
	}
	preferences := strings.Split(value, ",")
	for index, preference := range preferences {
		parts := strings.SplitN(preference, ";", 2)
		if code := Match(parts[0]); code != "" {
			parts[0] = code
			preferences[index] = strings.Join(parts, ";")
		}
	}
	tags, _, err := language.ParseAcceptLanguage(strings.Join(preferences, ","))
	if err != nil {
		return Default
	}
	_, index, _ := matcher.Match(tags...)
	return Codes[index]
}

// LocalizedName resolves a provider name map without imposing a fixed locale.
func LocalizedName(names map[string]string, requested string) string {
	for _, code := range []string{Resolve(requested), Default} {
		if value := names[code]; value != "" {
			return value
		}
		for _, alias := range legacyCodes[code] {
			if value := names[alias]; value != "" {
				return value
			}
		}
		base, _ := language.Make(code).Base()
		if value := names[base.String()]; value != "" {
			return value
		}
	}
	keys := make([]string, 0, len(names))
	for key := range names {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if names[key] != "" {
			return names[key]
		}
	}
	return ""
}
