/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package releasepublish

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var safeDirectoryVersionPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

// PackageVersionMatchesRelease reports whether a storage directory version matches a release entry,
// including historical short-SHA prefixes for 40-char commit hashes.
func PackageVersionMatchesRelease(version string, release ReleaseEntry) bool {
	if version == release.Version {
		return true
	}
	if !shortCommitPattern.MatchString(version) || !fullCommitPattern.MatchString(release.Commit) {
		return false
	}
	return len(release.Commit) >= len(version) && strings.EqualFold(release.Commit[:len(version)], version)
}

// GetObsoletePackageVersions returns directory versions eligible for deletion after retaining the newest releases.
func GetObsoletePackageVersions(releases []ReleaseEntry, directoryVersions []string, channel string, retention int) ([]string, error) {
	if retention < 1 {
		return nil, errors.New("Package retention must be positive")
	}
	if channel != "nightly" && channel != "stable" {
		return nil, fmt.Errorf("unsupported channel: %s", channel)
	}
	retainedCount := min(retention, len(releases))
	retained := releases[:retainedCount]

	remaining := make(map[string]string)
	for _, version := range directoryVersions {
		valid := false
		if channel == "nightly" {
			valid = shortCommitPattern.MatchString(version)
		} else {
			valid = safeDirectoryVersionPattern.MatchString(version)
		}
		if !valid {
			fmt.Printf("Skipping non-version directory: %s\n", version)
			continue
		}
		if channel == "stable" {
			tracked := false
			for _, release := range releases {
				if PackageVersionMatchesRelease(version, release) {
					tracked = true
					break
				}
			}
			if !tracked {
				fmt.Printf("Skipping untracked stable directory: %s\n", version)
				continue
			}
		}
		isRetained := false
		for _, release := range retained {
			if PackageVersionMatchesRelease(version, release) {
				isRetained = true
				break
			}
		}
		if !isRetained {
			key := strings.ToLower(version)
			if _, exists := remaining[key]; !exists {
				remaining[key] = version
			}
		}
	}

	sortedRemaining := func() []string {
		values := make([]string, 0, len(remaining))
		for _, v := range remaining {
			values = append(values, v)
		}
		slices.SortFunc(values, func(a, b string) int {
			if cmp := strings.Compare(strings.ToLower(a), strings.ToLower(b)); cmp != 0 {
				return cmp
			}
			return strings.Compare(a, b)
		})
		return values
	}

	var result []string
	if len(releases) > retention {
		for _, release := range releases[retention:] {
			for _, version := range sortedRemaining() {
				if PackageVersionMatchesRelease(version, release) {
					delete(remaining, strings.ToLower(version))
					result = append(result, version)
				}
			}
		}
	}
	result = append(result, sortedRemaining()...)
	return result, nil
}

// RemoveObsoletePackageVersions deletes up to deleteLimit obsolete package directories (probing at most probeLimit).
func RemoveObsoletePackageVersions(versions []string, deleteVersion func(string) (int, error), deleteLimit, probeLimit int) ([]string, error) {
	if deleteLimit <= 0 {
		deleteLimit = 5
	}
	if probeLimit <= 0 {
		probeLimit = 100
	}
	deleted := 0
	missing := 0
	attempted := 0
	removed := make([]string, 0, min(len(versions), probeLimit))
	for _, version := range versions {
		if deleted >= deleteLimit || attempted >= probeLimit {
			break
		}
		attempted++
		code, err := deleteVersion(version)
		if err != nil {
			return nil, err
		}
		if code == 404 {
			missing++
			removed = append(removed, version)
			continue
		}
		if code != 200 && code != 204 {
			return nil, fmt.Errorf("DELETE package version %s returned HTTP %d", version, code)
		}
		deleted++
		removed = append(removed, version)
		fmt.Printf("Deleted obsolete package version: %s\n", version)
	}
	fmt.Printf("Cleanup: %d deleted, %d already missing, %d deferred.\n", deleted, missing, len(versions)-attempted)
	return removed, nil
}
