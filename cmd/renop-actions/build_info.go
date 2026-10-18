/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"renop/pkg/automation/network"
	"renop/pkg/hex"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"google.golang.org/protobuf/proto"

	"github.com/404Setup/RenoP/pkg/pb"
)

func runBuildInfoPb(args []string) error {
	fs := flag.NewFlagSet("build-info-pb", flag.ContinueOnError)
	distDir := fs.String("dist", "dist", "Path to dist directory containing manifest.json")
	DistDir := fs.String("DistDir", "", "Alias for dist")
	channel := fs.String("channel", "", "Target channel (release or nightly)")
	Channel := fs.String("Channel", "", "Alias for channel")
	ver := fs.String("version", "", "Version string")
	Version := fs.String("Version", "", "Alias for version")
	commit := fs.String("commit", "", "Commit SHA")
	Commit := fs.String("Commit", "", "Alias for commit")
	buildVer := fs.String("build-version", "", "Build version (<year>.<sequence>)")
	BuildVersion := fs.String("BuildVersion", "", "Alias for build-version")
	outPath := fs.String("out", "", "Output path for info.pb (defaults to dist/info.pb)")
	Out := fs.String("Out", "", "Alias for out")
	downloadable := fs.Bool("downloadable", true, "Whether this version is downloadable on official host")
	changelogDir := fs.String("changelog-dir", "changelog", "Path to changelog directory")
	existingInfo := fs.String("existing-info", "", "Optional path or URL to existing info.pb")
	commitMsg := fs.String("commit-message", "", "Commit message for checking nightly trigger")
	force := fs.Bool("force", false, "Force build even if trigger condition is not met")
	Force := fs.Bool("Force", false, "Alias for force")

	if err := fs.Parse(args); err != nil {
		return err
	}

	dDir := *distDir
	if *DistDir != "" {
		dDir = *DistDir
	}
	ch := strings.ToLower(strings.TrimSpace(*channel))
	if *Channel != "" {
		ch = strings.ToLower(strings.TrimSpace(*Channel))
	}
	if ch == "stable" {
		ch = "release"
	}
	if ch != "release" && ch != "nightly" {
		return fmt.Errorf("invalid channel %q, must be 'release' or 'nightly'", ch)
	}

	v := strings.TrimSpace(*ver)
	if *Version != "" {
		v = strings.TrimSpace(*Version)
	}
	c := strings.TrimSpace(*commit)
	if *Commit != "" {
		c = strings.TrimSpace(*Commit)
	}
	bVer := strings.TrimSpace(*buildVer)
	if *BuildVersion != "" {
		bVer = strings.TrimSpace(*BuildVersion)
	}
	out := strings.TrimSpace(*outPath)
	if *Out != "" {
		out = strings.TrimSpace(*Out)
	}
	if out == "" {
		out = filepath.Join(dDir, "info.pb")
	}

	msg := *commitMsg
	if msg == "" && c != "" {
		outBytes, _ := exec.Command("git", "log", "-1", "--format=%B", c).Output()
		msg = string(outBytes)
	}

	// Task 14: Nightly build requirement
	if ch == "nightly" && !(*force || *Force) {
		lowerMsg := strings.ToLower(msg)
		if !strings.Contains(lowerMsg, "run: create nightly") {
			fmt.Println("Skipping nightly release: commit message does not contain 'run: create nightly'")
			return nil
		}
	}

	// Read manifest.json for targets, or scan dist directory
	var supportedTargets []*pb.UpdateTarget
	manifestFile := filepath.Join(dDir, "manifest.json")
	if manifestData, err := os.ReadFile(manifestFile); err == nil {
		var manifest Manifest
		if err := json.UnmarshalOf(manifestData, &manifest); err == nil {
			if v == "" {
				v = manifest.Version
			}
			if c == "" {
				c = manifest.Commit
			}
			for _, t := range manifest.Targets {
				supportedTargets = append(supportedTargets, &pb.UpdateTarget{
					Os:               t.OS,
					Arch:             t.Arch,
					File:             t.File,
					Sha256:           t.SHA256,
					Size:             t.Size,
					UncompressedSize: t.UncompressedSize,
					Format:           t.Format,
					Executable:       t.Executable,
				})
			}
		}
	}

	if len(supportedTargets) == 0 {
		entries, _ := os.ReadDir(dDir)
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".br") {
				continue
			}
			name := entry.Name()
			parts := strings.Split(strings.TrimSuffix(name, ".br"), "-")
			targetOS := "linux"
			targetArch := "amd64"
			if len(parts) >= 2 {
				targetOS = parts[len(parts)-2]
				targetArch = parts[len(parts)-1]
			}
			filePath := filepath.Join(dDir, name)
			content, readErr := os.ReadFile(filePath)
			if readErr != nil {
				continue
			}
			sum := sha256.Sum256(content)
			sha := hex.EncodeToString(sum[:])
			execName := "renop"
			if targetOS == "windows" {
				execName = "renop.exe"
			}
			supportedTargets = append(supportedTargets, &pb.UpdateTarget{
				Os:         targetOS,
				Arch:       targetArch,
				File:       name,
				Sha256:     sha,
				Size:       int64(len(content)),
				Format:     "brotli",
				Executable: execName,
			})
		}
	}

	if v == "" {
		v = "unknown"
	}
	if c == "" {
		cBytes, _ := exec.Command("git", "rev-parse", "HEAD").Output()
		c = strings.TrimSpace(string(cBytes))
	}

	// Compute build version if empty: <year>.<commit_count_in_year>
	if bVer == "" {
		year := time.Now().Year()
		since := fmt.Sprintf("%d-01-01T00:00:00", year)
		countBytes, err := exec.Command("git", "rev-list", "--count", "--since="+since, "HEAD").Output()
		if err == nil {
			countStr := strings.TrimSpace(string(countBytes))
			bVer = fmt.Sprintf("%d.%s", year, countStr)
		} else {
			bVer = fmt.Sprintf("%d.1", year)
		}
	}

	// Read changelog (Task 12 & 13)
	isNightly := ch == "nightly"
	defaultChangelog, localizedChangelogs := ReadVersionChangelogs(*changelogDir, v, isNightly)

	entry := &pb.UpdateReleaseEntry{
		Version:          v,
		Commit:           c,
		BuildVersion:     bVer,
		Channel:          ch,
		PublishedAt:      time.Now().UTC().Format(time.RFC3339),
		Changelog:        defaultChangelog,
		Changelogs:       localizedChangelogs,
		Downloadable:     *downloadable,
		SupportedTargets: supportedTargets,
	}

	// Load existing UpdateInfo if available
	var info pb.UpdateInfo
	if *existingInfo != "" {
		if strings.HasPrefix(*existingInfo, "http://") || strings.HasPrefix(*existingInfo, "https://") {
			client := network.NewClient(30 * time.Second)
			resp, err := client.Get(*existingInfo)
			if err == nil && resp.StatusCode == http.StatusOK {
				data, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				_ = proto.Unmarshal(data, &info)
			}
		} else {
			if data, err := os.ReadFile(*existingInfo); err == nil {
				_ = proto.Unmarshal(data, &info)
			}
		}
	} else if _, err := os.Stat(out); err == nil {
		if data, err := os.ReadFile(out); err == nil {
			_ = proto.Unmarshal(data, &info)
		}
	}

	// Prepend new entry, removing any duplicate with same version/commit and channel
	filtered := make([]*pb.UpdateReleaseEntry, 0, len(info.Releases)+1)
	filtered = append(filtered, entry)
	for _, old := range info.Releases {
		if old.Channel == ch && (old.Version == v || old.Commit == c) {
			continue
		}
		filtered = append(filtered, old)
	}
	info.Releases = filtered

	// Update fast index pointers (Task 8)
	info.LatestReleaseIndex = -1
	info.LatestReleaseBuildVersion = ""
	info.LatestNightlyIndex = -1
	info.LatestNightlyBuildVersion = ""

	for idx, r := range info.Releases {
		if (r.Channel == "release" || r.Channel == "stable") && info.LatestReleaseIndex == -1 {
			info.LatestReleaseIndex = int32(idx)
			info.LatestReleaseBuildVersion = r.BuildVersion
		}
		if r.Channel == "nightly" && info.LatestNightlyIndex == -1 {
			info.LatestNightlyIndex = int32(idx)
			info.LatestNightlyBuildVersion = r.BuildVersion
		}
	}

	// Marshal to info.pb
	marshaled, err := proto.Marshal(&info)
	if err != nil {
		return fmt.Errorf("failed to marshal info.pb: %w", err)
	}

	if parent := filepath.Dir(out); parent != "" {
		os.MkdirAll(parent, 0755)
	}
	if err := os.WriteFile(out, marshaled, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", out, err)
	}

	fmt.Printf("Successfully generated %s (%d releases, release=[%s@%d], nightly=[%s@%d])\n",
		out, len(info.Releases),
		info.LatestReleaseBuildVersion, info.LatestReleaseIndex,
		info.LatestNightlyBuildVersion, info.LatestNightlyIndex,
	)
	return nil
}
