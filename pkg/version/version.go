/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package version exposes build-time RenoP version metadata.
package version

import (
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
)

// SoftwareVersion is the current commit hash embedded at build time.
var SoftwareVersion = "dev"

// ReleaseVersion is the current main release version (e.g. v2.1.0).
var ReleaseVersion = "v2.1.0"

// BuildVersion is <year>.<Nth commit of year> (e.g. 2026.171).
var BuildVersion = "dev"

// Version is the release version or the full source revision used for a
// development build.
var Version = "dev"

// Development is set to "true" for development builds. It is a string so it
// can be replaced by the Go linker's -X flag.
var Development = "true"

// Commit is the full source revision embedded by the release build.
var Commit = "dev"

// PreviousCommit is the preceding formal release revision when one exists.
var PreviousCommit = ""

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && (Commit == "" || Commit == "dev") {
				Commit = setting.Value
			}
		}
	}
	if SoftwareVersion == "" || SoftwareVersion == "dev" {
		SoftwareVersion = Commit
	}
	if (Version == "" || Version == "dev") && Commit != "" && Commit != "dev" {
		Version = Commit
	}
}

func Summary() string {
	return fmt.Sprintf("RenoP %s\nRelease: %s\nBuild: %s\nSoftware: %s\nDevelopment: %t", Version, ReleaseVersion, BuildVersion, SoftwareVersion, IsDevelopment())
}

// IsDevelopment reports whether this binary was built as a development build.
func IsDevelopment() bool {
	value, err := strconv.ParseBool(Development)
	return err == nil && value
}

// CompareBuildVersions compares two build versions in the format "<year>.<sequence>".
// Returns:
//
//	-1 if v1 < v2
//	 1 if v1 > v2
//	 0 if v1 == v2
func CompareBuildVersions(v1, v2 string) int {
	v1 = strings.TrimSpace(v1)
	v2 = strings.TrimSpace(v2)
	if v1 == v2 {
		return 0
	}
	if v1 == "" || v1 == "dev" {
		return -1
	}
	if v2 == "" || v2 == "dev" {
		return 1
	}

	parts1 := strings.SplitN(v1, ".", 2)
	parts2 := strings.SplitN(v2, ".", 2)
	if len(parts1) != 2 || len(parts2) != 2 {
		if v1 < v2 {
			return -1
		} else if v1 > v2 {
			return 1
		}
		return 0
	}

	y1, err1 := strconv.Atoi(parts1[0])
	s1, err2 := strconv.Atoi(parts1[1])
	y2, err3 := strconv.Atoi(parts2[0])
	s2, err4 := strconv.Atoi(parts2[1])

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		if v1 < v2 {
			return -1
		} else if v1 > v2 {
			return 1
		}
		return 0
	}

	if y1 != y2 {
		if y1 < y2 {
			return -1
		}
		return 1
	}
	if s1 != s2 {
		if s1 < s2 {
			return -1
		}
		return 1
	}
	return 0
}
