/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package locale

import (
	"strings"
	"testing"
)

func TestSupportedLanguagesAndHeaderPreference(t *testing.T) {
	for _, code := range Codes {
		if got := Match(strings.ToLower(code)); got != code {
			t.Fatalf("Match(%q) = %q", code, got)
		}
	}
	for input, want := range map[string]string{"fr": "fr-FR", "pt-BR": "pt-PT", "zh-Hant": "zh-Hant", "yue-HK": "zh-Hant", "invalid/value": "", "": ""} {
		if got := Match(input); got != want {
			t.Errorf("Match(%q) = %q, want %q", input, got, want)
		}
	}
	if got := FromHeader("en-US;q=0.2, ja-JP;q=0.9"); got != "ja-JP" {
		t.Fatalf("weighted language = %q", got)
	}
	for _, value := range []string{"", "invalid/value", strings.Repeat("fr,", 600)} {
		if got := FromHeader(value); got != Default {
			t.Errorf("invalid header selected %q", got)
		}
	}
}

func TestChineseCatalogMigration(testContext *testing.T) {
	for input, expected := range map[string]string{
		"zh": "zh-Hans", "zh-CN": "zh-Hans", "ZH_cn": "zh-Hans", "zh-SG": "zh-Hans",
		"zh-TW": "zh-Hant", "zh-HK": "zh-Hant", "zh-MO": "zh-Hant", "zh-YUE": "zh-Hant",
		"yue": "zh-Hant", "yue-HK": "zh-Hant", "zh-Hans-HK": "zh-Hans", "zh-Hant-SG": "zh-Hant",
	} {
		if actual := Match(input); actual != expected {
			testContext.Errorf("Match(%q) = %q, want %q", input, actual, expected)
		}
	}
	for header, expected := range map[string]string{
		"zh-YUE;q=0.9, en-US;q=0.1":       "zh-Hant",
		"zh-HK;q=0.4, fr;q=0.8":           "fr-FR",
		"zh-CN;q=0, zh-TW;q=0.8":          "zh-Hant",
		"zh-Hans-HK;q=0.9, zh-Hant;q=0.1": "zh-Hans",
	} {
		if actual := FromHeader(header); actual != expected {
			testContext.Errorf("FromHeader(%q) = %q, want %q", header, actual, expected)
		}
	}
	if len(Codes) != 10 {
		testContext.Fatalf("canonical catalog count = %d", len(Codes))
	}
	for _, code := range Codes {
		if code == "zh-CN" || code == "zh-TW" || code == "zh-HK" || code == "zh-YUE" {
			testContext.Fatalf("legacy catalog remains canonical: %s", code)
		}
	}
}

func TestProviderNamesPreserveLegacyChineseMaps(testContext *testing.T) {
	names := map[string]string{"zh-CN": "简体名称", "zh-HK": "繁體名稱", "en-US": "English name"}
	if actual := LocalizedName(names, "zh-Hans"); actual != "简体名称" {
		testContext.Fatalf("simplified provider name = %q", actual)
	}
	if actual := LocalizedName(names, "zh-Hant"); actual != "繁體名稱" {
		testContext.Fatalf("traditional provider name = %q", actual)
	}
	names["zh-Hans"] = "规范名称"
	if actual := LocalizedName(names, "zh-CN"); actual != "规范名称" {
		testContext.Fatalf("canonical provider name = %q", actual)
	}
}

func TestProviderNamesRespectRequestedLanguage(t *testing.T) {
	names := map[string]string{"fr": "Paris", "ja": "パリ", "de": "Paris-DE"}
	if value := LocalizedName(names, "ja-JP"); value != "パリ" {
		t.Fatalf("unexpected provider name %q", value)
	}
	if value := LocalizedName(names, "de-DE"); value != "Paris-DE" {
		t.Fatalf("unexpected provider name %q", value)
	}
	if value := LocalizedName(nil, "ja-JP"); value != "" {
		t.Fatalf("unexpected missing name %q", value)
	}
}
