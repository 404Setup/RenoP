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
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

func newTestCommit(t *testing.T, dir, message string) string {
	t.Helper()
	cmd := exec.Command("git", "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false",
		"commit", "--quiet", "--allow-empty", "-m", message)
	cmd.Dir = dir
	require.NoError(t, cmd.Run())
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
}

func TestNightlyReleasesRebuildsTargetsAndMissingReleasesInGitOrder(t *testing.T) {
	testRoot := t.TempDir()
	require.NoError(t, exec.Command("git", "-C", testRoot, "init", "--quiet").Run())

	commits := make([]string, 0, 105)
	for i := range 105 {
		commits = append(commits, newTestCommit(t, testRoot, fmt.Sprintf("feat: history %d", i)))
	}
	for _, msg := range []string{
		"[web] website",
		"[SKIP CI] maintenance",
		"maintenance [ci skip]",
		"[no ci] maintenance",
		"[skip actions] maintenance",
		"[actions skip] maintenance",
		"chore: trailer\n\n\nskip-checks: true",
		"[release] v1.0.0",
	} {
		_ = newTestCommit(t, testRoot, msg)
	}
	missing := newTestCommit(t, testRoot, "fix: previously missed\n\n[web] in the body does not skip a build")
	head := newTestCommit(t, testRoot, "fix: current build")

	headShortOut, err := exec.Command("git", "-C", testRoot, "rev-parse", "--short", "HEAD").Output()
	require.NoError(t, err)
	headVersion := strings.TrimSpace(string(headShortOut))

	legacyShortOut, err := exec.Command("git", "-C", testRoot, "rev-parse", "--short", commits[104]).Output()
	require.NoError(t, err)
	legacyVersion := strings.TrimSpace(string(legacyShortOut))

	current := ReleaseEntry{
		Version:     headVersion,
		Commit:      head,
		Channel:     "nightly",
		Development: true,
		PublishedAt: "2026-09-07T00:00:00Z",
		Changelog:   "Current build",
		Targets:     []TargetEntry{{File: "fresh.br", SHA256: "fresh"}},
	}
	existing := []ReleaseEntry{
		{Version: commits[5][:7], Commit: commits[5], Targets: []TargetEntry{{File: "stale.br"}}},
		{Version: legacyVersion, Changelog: "Preserved legacy notes", Targets: []TargetEntry{{File: "stale.br"}}},
		{Version: headVersion, Commit: head, Targets: []TargetEntry{{File: "old-current.br"}}},
		{Version: "unknown", Commit: strings.Repeat("a", 40), Targets: []TargetEntry{{File: "invalid.br"}}},
	}

	result, err := GetNightlyReleases(testRoot, current, existing)
	require.NoError(t, err)
	require.Len(t, result, 100)
	require.Equal(t, head, result[0].Commit)
	require.Equal(t, missing, result[1].Commit)
	require.Equal(t, "fix: previously missed", result[1].Changelog)
	require.NotEmpty(t, result[1].PublishedAt)
	require.Equal(t, "Preserved legacy notes", result[2].Changelog)
	require.Equal(t, "fresh.br", result[0].Targets[0].File)
	for i := 1; i < len(result); i++ {
		require.Empty(t, result[i].Targets)
	}
	for i := 2; i < len(result); i++ {
		require.Equal(t, commits[106-i], result[i].Commit)
	}
	require.Equal(t, "stale.br", existing[0].Targets[0].File)

	serialized, err := json.MarshalOf(result)
	require.NoError(t, err)
	var decoded []ReleaseEntry
	require.NoError(t, json.UnmarshalOf(serialized, &decoded))
	repeated, err := GetNightlyReleases(testRoot, current, decoded)
	require.NoError(t, err)
	repeatedBytes, err := json.MarshalOf(repeated)
	require.NoError(t, err)
	require.Equal(t, string(serialized), string(repeatedBytes))

	empty, err := GetNightlyReleases(testRoot, current, nil)
	require.NoError(t, err)
	require.Len(t, empty, 100)
	require.Equal(t, "fresh.br", empty[0].Targets[0].File)

	old := ReleaseEntry{Version: legacyVersion, Commit: commits[104]}
	_, err = GetNightlyReleases(testRoot, old, []ReleaseEntry{current})
	require.EqualError(t, err, "A newer nightly commit has already been published")

	_, err = GetNightlyReleases(testRoot, ReleaseEntry{Commit: strings.Repeat("b", 40)}, nil)
	require.Error(t, err)
}

func TestPackageRetentionAndCleanup(t *testing.T) {
	c1 := strings.Repeat("1", 40)
	c2 := strings.Repeat("2", 40)
	c3 := strings.Repeat("3", 40)
	releases := []ReleaseEntry{
		{Version: c1[:7], Commit: c1},
		{Version: c2[:7], Commit: c2},
		{Version: c3[:7], Commit: c3},
	}
	dirs := []string{c1[:8], c2[:8], c3[:8], "deadbeef", "not-a-sha!"}
	obsolete, err := GetObsoletePackageVersions(releases, dirs, "nightly", 1)
	require.NoError(t, err)
	require.Equal(t, []string{c2[:8], c3[:8], "deadbeef"}, obsolete)
}
