/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package inputs

import (
	"os"
	"path/filepath"
	"regexp"
)

type Target struct {
	GOOS   string
	GOARCH string
}

var targetPattern = regexp.MustCompile(`GOOS\s*=\s*'([^']+)';\s*GOARCH\s*=\s*'([^']+)'`)

func DefaultTargets() []Target {
	return []Target{
		{GOOS: "darwin", GOARCH: "amd64"},
		{GOOS: "darwin", GOARCH: "amd64v2"},
		{GOOS: "darwin", GOARCH: "amd64v3"},
		{GOOS: "darwin", GOARCH: "amd64v4"},
		{GOOS: "darwin", GOARCH: "arm64"},
		{GOOS: "freebsd", GOARCH: "amd64"},
		{GOOS: "freebsd", GOARCH: "amd64v2"},
		{GOOS: "freebsd", GOARCH: "amd64v3"},
		{GOOS: "freebsd", GOARCH: "amd64v4"},
		{GOOS: "freebsd", GOARCH: "arm64"},
		{GOOS: "linux", GOARCH: "amd64"},
		{GOOS: "linux", GOARCH: "amd64v2"},
		{GOOS: "linux", GOARCH: "amd64v3"},
		{GOOS: "linux", GOARCH: "amd64v4"},
		{GOOS: "linux", GOARCH: "arm64"},
		{GOOS: "netbsd", GOARCH: "amd64"},
		{GOOS: "netbsd", GOARCH: "amd64v2"},
		{GOOS: "netbsd", GOARCH: "amd64v3"},
		{GOOS: "netbsd", GOARCH: "amd64v4"},
		{GOOS: "openbsd", GOARCH: "amd64"},
		{GOOS: "openbsd", GOARCH: "amd64v2"},
		{GOOS: "openbsd", GOARCH: "amd64v3"},
		{GOOS: "openbsd", GOARCH: "amd64v4"},
		{GOOS: "openbsd", GOARCH: "arm64"},
		{GOOS: "windows", GOARCH: "amd64"},
		{GOOS: "windows", GOARCH: "amd64v2"},
		{GOOS: "windows", GOARCH: "amd64v3"},
		{GOOS: "windows", GOARCH: "amd64v4"},
		{GOOS: "windows", GOARCH: "arm64"},
	}
}

func LoadTargets(targetsFile string) ([]Target, error) {
	if targetsFile != "" {
		if data, err := os.ReadFile(targetsFile); err == nil {
			if parsed := parseTargets(string(data)); len(parsed) > 0 {
				return parsed, nil
			}
		}
	}
	for _, candidate := range []string{"scripts/build-targets.psd1", "../../scripts/build-targets.psd1"} {
		if data, err := os.ReadFile(candidate); err == nil {
			if parsed := parseTargets(string(data)); len(parsed) > 0 {
				return parsed, nil
			}
		}
	}
	if directory, err := os.Getwd(); err == nil {
		for range 5 {
			candidate := filepath.Join(directory, "scripts", "build-targets.psd1")
			if data, err := os.ReadFile(candidate); err == nil {
				if parsed := parseTargets(string(data)); len(parsed) > 0 {
					return parsed, nil
				}
			}
			parent := filepath.Dir(directory)
			if parent == directory {
				break
			}
			directory = parent
		}
	}
	return DefaultTargets(), nil
}

func parseTargets(content string) []Target {
	matches := targetPattern.FindAllStringSubmatch(content, -1)
	targets := make([]Target, 0, len(matches))
	for _, match := range matches {
		targets = append(targets, Target{GOOS: match[1], GOARCH: match[2]})
	}
	return targets
}
