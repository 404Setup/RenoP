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
	"os/exec"
	"regexp"
	"strings"
)

// TargetEntry describes a published binary package for a single OS/Arch target.
type TargetEntry struct {
	OS               string `json:"os"`
	Arch             string `json:"arch"`
	File             string `json:"file"`
	SHA256           string `json:"sha256"`
	Size             int64  `json:"size"`
	UncompressedSize int64  `json:"uncompressed_size"`
	Format           string `json:"format"`
	Executable       string `json:"executable"`
	DownloadURL      string `json:"download_url,omitempty"`
}

// ReleaseEntry describes a single release or nightly entry in update metadata.
type ReleaseEntry struct {
	Version        string        `json:"version"`
	Commit         string        `json:"commit"`
	PreviousCommit string        `json:"previous_commit"`
	Channel        string        `json:"channel"`
	Development    bool          `json:"development"`
	PublishedAt    string        `json:"published_at"`
	Changelog      string        `json:"changelog"`
	Targets        []TargetEntry `json:"targets,omitempty"`
}

var (
	fullCommitPattern  = regexp.MustCompile(`^(?i)[0-9a-f]{40}$`)
	shortCommitPattern = regexp.MustCompile(`^(?i)[0-9a-f]{7,40}$`)
	skipPrefixPattern  = regexp.MustCompile(`^(?i)\[(web|release)\]`)
)

// GetNightlyReleases rebuilds the 100-entry nightly release list from the publishing commit's reachable Git history.
func GetNightlyReleases(gitDir string, currentRelease ReleaseEntry, existingReleases []ReleaseEntry) ([]ReleaseEntry, error) {
	commit := strings.TrimSpace(currentRelease.Commit)
	if !fullCommitPattern.MatchString(commit) {
		return nil, errors.New("Nightly publication requires a full commit SHA")
	}

	history := make([]ReleaseEntry, 0, 100)
	for offset := 0; len(history) < 100; offset += 100 {
		cmd := exec.Command("git", "log", "--topo-order", "--max-count=100", fmt.Sprintf("--skip=%d", offset),
			"--format=%H\x1f%h\x1f%cI\x1f%s",
			"--extended-regexp", "--regexp-ignore-case", "--invert-grep",
			`--grep=\[(skip ci|ci skip|no ci|skip actions|actions skip)\]`,
			`--grep=^skip-checks: *true *$`,
			commit, "--")
		if gitDir != "" {
			cmd.Dir = gitDir
		}
		output, err := cmd.Output()
		if err != nil {
			return nil, errors.New("Could not read nightly Git history")
		}
		trimmed := strings.TrimRight(string(output), "\r\n")
		if trimmed == "" {
			break
		}
		rawLines := strings.Split(trimmed, "\n")
		for _, line := range rawLines {
			line = strings.TrimRight(line, "\r")
			if line == "" {
				continue
			}
			fields := strings.SplitN(line, "\x1f", 4)
			if len(fields) != 4 {
				continue
			}
			if skipPrefixPattern.MatchString(strings.TrimSpace(fields[3])) {
				continue
			}
			history = append(history, ReleaseEntry{
				Version:        fields[1],
				Commit:         fields[0],
				PreviousCommit: "",
				Channel:        "nightly",
				Development:    true,
				PublishedAt:    fields[2],
				Changelog:      fields[3],
			})
			if len(history) == 100 {
				break
			}
		}
		if len(rawLines) < 100 {
			break
		}
	}

	if len(history) == 0 || !strings.EqualFold(history[0].Commit, commit) {
		return nil, errors.New("The publishing commit must be a CI-eligible nightly commit with a full SHA")
	}

	historyCommits := make(map[string]struct{}, len(history)*2)
	for _, entry := range history {
		historyCommits[strings.ToLower(entry.Commit)] = struct{}{}
		historyCommits[strings.ToLower(entry.Version)] = struct{}{}
	}

	byCommit := make(map[string]ReleaseEntry, len(existingReleases)+1)
	for _, release := range existingReleases {
		sha := strings.TrimSpace(release.Commit)
		if sha == "" {
			sha = strings.TrimSpace(release.Version)
		}
		if !shortCommitPattern.MatchString(sha) {
			continue
		}
		if _, ok := historyCommits[strings.ToLower(sha)]; !ok {
			ancCmd := exec.Command("git", "merge-base", "--is-ancestor", commit, sha)
			if gitDir != "" {
				ancCmd.Dir = gitDir
			}
			if err := ancCmd.Run(); err == nil {
				return nil, errors.New("A newer nightly commit has already been published")
			}
		}
		byCommit[strings.ToLower(sha)] = ReleaseEntry{
			Version:        release.Version,
			Commit:         release.Commit,
			PreviousCommit: release.PreviousCommit,
			Channel:        "nightly",
			Development:    true,
			PublishedAt:    release.PublishedAt,
			Changelog:      release.Changelog,
		}
	}

	currentCopy := currentRelease
	currentCopy.Channel = "nightly"
	currentCopy.Development = true
	if len(currentRelease.Targets) > 0 {
		currentCopy.Targets = append([]TargetEntry(nil), currentRelease.Targets...)
	}
	byCommit[strings.ToLower(commit)] = currentCopy

	sorted := make([]ReleaseEntry, 0, len(history))
	for _, entry := range history {
		release, ok := byCommit[strings.ToLower(entry.Commit)]
		if !ok {
			release, ok = byCommit[strings.ToLower(entry.Version)]
		}
		if ok {
			release.Commit = entry.Commit
			if release.Version == "" {
				release.Version = entry.Version
			}
			if release.PublishedAt == "" {
				release.PublishedAt = entry.PublishedAt
			}
			if release.Changelog == "" {
				release.Changelog = entry.Changelog
			}
			sorted = append(sorted, release)
		}
	}
	for i := 0; i < len(history); i++ {
		if i >= len(sorted) || !strings.EqualFold(sorted[i].Commit, history[i].Commit) {
			sorted = append(sorted[:i], append([]ReleaseEntry{history[i]}, sorted[i:]...)...)
		}
	}
	if len(sorted) > len(history) {
		sorted = sorted[:len(history)]
	}
	for i := 1; i < len(sorted); i++ {
		sorted[i].Targets = nil
	}
	return sorted, nil
}
