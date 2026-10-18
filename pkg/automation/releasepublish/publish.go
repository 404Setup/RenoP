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
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-json"
	"google.golang.org/protobuf/proto"

	"renop/pkg/automation/network"
	"renop/pkg/hex"

	"github.com/404Setup/RenoP/pkg/pb"
)

const nightlyPackageRetention = 1

var packageNamePattern = regexp.MustCompile(`^renop-.+?-([a-z0-9]+)-([a-z0-9]+)\.br$`)

type manifestPayload struct {
	Version        string        `json:"version"`
	Commit         string        `json:"commit"`
	PreviousCommit string        `json:"previous_commit"`
	Targets        []TargetEntry `json:"targets"`
}

type legacyInfoPayload struct {
	Version        string         `json:"version"`
	Commit         string         `json:"commit"`
	PreviousCommit string         `json:"previous_commit"`
	Channel        string         `json:"channel"`
	Development    bool           `json:"development"`
	PublishedAt    string         `json:"published_at"`
	Changelog      string         `json:"changelog"`
	Targets        []TargetEntry  `json:"targets"`
	Releases       []ReleaseEntry `json:"releases"`
}

type uploadTarget struct {
	TargetEntry
	path string
}

// Run executes the publish-update workflow step.
func Run(arguments []string) error {
	fs := flag.NewFlagSet("publish-update", flag.ContinueOnError)
	channel := fs.String("channel", "", "Publication channel (nightly or stable)")
	channelAlias := fs.String("Channel", "", "Alias for channel")
	distDir := fs.String("dist-dir", "", "Directory containing .br packages and optional manifest.json")
	distDirAlias := fs.String("DistDir", "", "Alias for dist-dir")
	version := fs.String("version", "", "Channel version directory name")
	versionAlias := fs.String("Version", "", "Alias for version")
	commit := fs.String("commit", "", "Full git commit SHA")
	commitAlias := fs.String("Commit", "", "Alias for commit")
	previousCommit := fs.String("previous-commit", "", "Full git commit SHA of preceding release")
	previousCommitAlias := fs.String("PreviousCommit", "", "Alias for previous-commit")
	changelog := fs.String("changelog", "", "Release notes or commit messages")
	changelogAlias := fs.String("Changelog", "", "Alias for changelog")
	changelogFile := fs.String("changelog-file", "", "Path to file containing changelog text")
	changelogFileAlias := fs.String("ChangelogFile", "", "Alias for changelog-file")
	indexTool := fs.String("index-tool", "", "Path to renop-actions executable")
	indexToolAlias := fs.String("IndexTool", "", "Alias for index-tool")
	baseURL := fs.String("base-url", "https://mvnc.pkg.one", "Update host origin")
	baseURLAlias := fs.String("BaseUrl", "", "Alias for base-url")
	force := fs.Bool("force", false, "Force nightly publication")
	forceAlias := fs.Bool("Force", false, "Alias for force")

	if err := fs.Parse(arguments); err != nil {
		return err
	}

	ch := firstNonEmpty(*channel, *channelAlias)
	if ch != "nightly" && ch != "stable" {
		return fmt.Errorf("channel must be nightly or stable, got %q", ch)
	}
	dDir := firstNonEmpty(*distDir, *distDirAlias)
	if dDir == "" {
		return errors.New("dist-dir is required")
	}
	absDistDir, err := filepath.Abs(dDir)
	if err != nil {
		return err
	}
	ver := strings.TrimSpace(firstNonEmpty(*version, *versionAlias))
	if !safeDirectoryVersionPattern.MatchString(ver) {
		return errors.New("Version must be a single safe directory name")
	}
	com := strings.TrimSpace(firstNonEmpty(*commit, *commitAlias))
	prevCom := strings.TrimSpace(firstNonEmpty(*previousCommit, *previousCommitAlias))
	cl := firstNonEmpty(*changelog, *changelogAlias)
	clFile := firstNonEmpty(*changelogFile, *changelogFileAlias)
	toolPath := firstNonEmpty(*indexTool, *indexToolAlias)
	bURL := strings.TrimRight(strings.TrimSpace(firstNonEmpty(*baseURLAlias, *baseURL)), "/")
	forceFlag := *force || *forceAlias

	token := strings.TrimSpace(os.Getenv("RENOP_PUBLISH_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("MVNC_TOKEN"))
	}
	if token == "" {
		return errors.New("RENOP_PUBLISH_TOKEN (or MVNC_TOKEN) is required")
	}

	if strings.TrimSpace(cl) == "" && clFile != "" {
		if data, err := os.ReadFile(clFile); err == nil {
			cl = string(data)
		}
	}
	if strings.TrimSpace(cl) == "" && toolPath != "" {
		if resolvedTool, err := filepath.Abs(toolPath); err == nil {
			ref := com
			if ref == "" {
				ref = "HEAD"
			}
			if out, err := exec.Command(resolvedTool, "-step", "changelog", "-Commit", ref).Output(); err == nil {
				cl = string(out)
			}
		}
	}
	cl = strings.TrimSpace(cl)
	if cl != "" && ch == "stable" {
		lines := strings.Split(strings.ReplaceAll(cl, "\r\n", "\n"), "\n")
		formatted := make([]string, 0, len(lines))
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "#") {
				formatted = append(formatted, line)
			} else {
				formatted = append(formatted, "- "+trimmed)
			}
		}
		cl = strings.TrimSpace(strings.Join(formatted, "\n"))
	}

	entries, err := os.ReadDir(absDistDir)
	if err != nil {
		return err
	}
	var packageNames []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".br") {
			packageNames = append(packageNames, entry.Name())
		}
	}
	slices.Sort(packageNames)
	if len(packageNames) == 0 {
		return fmt.Errorf("No .br packages found in %s", absDistDir)
	}

	var manifest manifestPayload
	if data, err := os.ReadFile(filepath.Join(absDistDir, "manifest.json")); err == nil {
		_ = json.UnmarshalOf(data, &manifest)
		if com == "" && manifest.Commit != "" {
			com = manifest.Commit
		}
		if prevCom == "" && manifest.PreviousCommit != "" {
			prevCom = manifest.PreviousCommit
		}
	}
	if com == "" {
		if out, err := exec.Command("git", "rev-parse", "HEAD").Output(); err == nil {
			com = strings.TrimSpace(string(out))
		}
	}
	if ch == "stable" && prevCom == "" && com != "" {
		if out, err := exec.Command("git", "log", "-1", "--format=%H", "-i", "--grep=^\\[release\\]", com+"^").Output(); err == nil {
			prevCom = strings.TrimSpace(string(out))
		}
		if prevCom == "" {
			if tagOut, err := exec.Command("git", "describe", "--tags", "--abbrev=0", com+"^").Output(); err == nil {
				tag := strings.TrimSpace(string(tagOut))
				if tag != "" {
					if revOut, err := exec.Command("git", "rev-parse", tag+"^{commit}").Output(); err == nil {
						prevCom = strings.TrimSpace(string(revOut))
					}
				}
			}
		}
	}

	channelRoot := "update/renop/" + ch
	infoURL := bURL + "/update/renop/info.pb"

	targets := make([]uploadTarget, 0, len(packageNames))
	currentReleaseTargets := make([]TargetEntry, 0, len(packageNames))
	for _, name := range packageNames {
		fullPath := filepath.Join(absDistDir, name)
		var matched *TargetEntry
		for i := range manifest.Targets {
			if manifest.Targets[i].File == name {
				matched = &manifest.Targets[i]
				break
			}
		}
		var entry TargetEntry
		if matched != nil {
			entry = *matched
			if entry.Format == "" {
				entry.Format = "brotli"
			}
			if entry.Executable == "" {
				if entry.OS == "windows" {
					entry.Executable = "renop.exe"
				} else {
					entry.Executable = "renop"
				}
			}
		} else {
			m := packageNamePattern.FindStringSubmatch(name)
			if len(m) == 3 {
				entry.OS = m[1]
				entry.Arch = m[2]
			}
			entry.File = name
			entry.Format = "brotli"
			if entry.OS == "windows" {
				entry.Executable = "renop.exe"
			} else {
				entry.Executable = "renop"
			}
		}
		if entry.OS == "" || entry.Arch == "" {
			return fmt.Errorf("Cannot derive os/arch for package %s", name)
		}
		if entry.SHA256 == "" || entry.Size <= 0 {
			sha, size, err := hashAndSize(fullPath)
			if err != nil {
				return err
			}
			entry.SHA256 = sha
			entry.Size = size
		}
		entry.DownloadURL = fmt.Sprintf("%s/%s/%s/%s", bURL, channelRoot, ver, name)
		targets = append(targets, uploadTarget{TargetEntry: entry, path: fullPath})
		currentReleaseTargets = append(currentReleaseTargets, entry)
	}

	fmt.Printf("Publishing channel=%s version=%s packages=%d base=%s\n", ch, ver, len(targets), bURL)

	currentRelease := ReleaseEntry{
		Version:     ver,
		Commit:      com,
		Channel:     ch,
		Development: ch == "nightly",
		PublishedAt: time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		Changelog:   cl,
		Targets:     currentReleaseTargets,
	}
	if ch == "stable" {
		currentRelease.PreviousCommit = prevCom
	}

	client := network.NewNoRedirectClient(600 * time.Second)

	existingReleases, err := fetchRemoteReleases(context.Background(), client, infoURL, token)
	if err != nil {
		return err
	}

	var updatedReleases []ReleaseEntry
	if ch == "nightly" {
		updatedReleases, err = GetNightlyReleases("", currentRelease, existingReleases)
		if err != nil {
			return err
		}
	} else {
		seen := map[string]struct{}{strings.ToLower(ver): {}}
		updatedReleases = append(updatedReleases, currentRelease)
		for _, r := range existingReleases {
			key := strings.ToLower(strings.TrimSpace(r.Version))
			if key != "" {
				if _, ok := seen[key]; !ok {
					seen[key] = struct{}{}
					updatedReleases = append(updatedReleases, r)
				}
			}
		}
		for i := range updatedReleases {
			rel := &updatedReleases[i]
			tag := rel.Version
			if !strings.HasPrefix(tag, "v") {
				tag = "v" + tag
			}
			for j := range rel.Targets {
				file := rel.Targets[j].File
				if i <= 1 {
					rel.Targets[j].DownloadURL = fmt.Sprintf("%s/%s/%s/%s", bURL, channelRoot, rel.Version, file)
				} else {
					rel.Targets[j].DownloadURL = fmt.Sprintf("https://github.com/404Setup/RenoP/releases/download/%s/%s", tag, file)
				}
			}
		}
	}

	retention := 2
	if ch == "nightly" {
		retention = nightlyPackageRetention
	}

	var resolvedIndexTool string
	if toolPath != "" {
		resolvedIndexTool, err = filepath.Abs(toolPath)
		if err != nil {
			return err
		}
	} else {
		resolvedIndexTool, _ = os.Executable()
	}

	getPackageDirectories := func() ([]string, error) {
		invURL := fmt.Sprintf("%s/api/repositories/details/%s", bURL, channelRoot)
		if resolvedIndexTool != "" {
			cmd := exec.Command(resolvedIndexTool, "-url", invURL)
			out, err := cmd.Output()
			if err != nil {
				return nil, errors.New("Could not read the remote package inventory")
			}
			var dirs []string
			if err := json.UnmarshalOf(out, &dirs); err != nil {
				return nil, err
			}
			return dirs, nil
		}
		return nil, errors.New("index tool is required")
	}

	directories, err := getPackageDirectories()
	if err != nil {
		return err
	}
	candidatesToDelete, err := GetObsoletePackageVersions(updatedReleases, directories, ch, retention)
	if err != nil {
		return err
	}
	fmt.Printf("Inventory: %d version directories; %d obsolete; retention=%d\n", len(directories), len(candidatesToDelete), retention)

	type fileUpload struct {
		file        string
		path        string
		size        int64
		contentType string
	}
	uploads := make([]fileUpload, 0, len(targets))
	for _, target := range targets {
		uploads = append(uploads, fileUpload{
			file:        target.File,
			path:        target.path,
			size:        target.Size,
			contentType: "application/x-brotli",
		})
	}

	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	var uploadErr error
	var errOnce sync.Once
	for _, item := range uploads {
		wg.Add(1)
		sem <- struct{}{}
		go func(u fileUpload) {
			defer wg.Done()
			defer func() { <-sem }()
			dest := fmt.Sprintf("%s/%s/%s/%s", bURL, channelRoot, ver, u.file)
			fmt.Printf("PUT %s -> %s (%d bytes)\n", u.file, dest, u.size)
			if err := putFile(context.Background(), client, dest, u.path, u.contentType, token); err != nil {
				errOnce.Do(func() { uploadErr = err })
			}
		}(item)
	}
	wg.Wait()
	if uploadErr != nil {
		return uploadErr
	}

	var cMsg string
	if com != "" {
		if out, err := exec.Command("git", "log", "-1", "--format=%B", com).Output(); err == nil {
			cMsg = string(out)
		}
	}
	chName := "nightly"
	if ch == "stable" {
		chName = "release"
	}
	infoArgs := []string{
		"-step", "build-info-pb",
		"-dist", absDistDir,
		"-channel", chName,
		"-version", ver,
		"-commit", com,
		"-existing-info", infoURL,
		"-commit-message", cMsg,
	}
	if forceFlag {
		infoArgs = append(infoArgs, "-force")
	}
	if out, err := exec.Command(resolvedIndexTool, infoArgs...).CombinedOutput(); err != nil {
		return fmt.Errorf("Failed to generate info.pb using renop-actions: %s", strings.TrimSpace(string(out)))
	}
	infoPbPath := filepath.Join(absDistDir, "info.pb")
	if err := putFile(context.Background(), client, infoURL, infoPbPath, "application/x-protobuf", token); err != nil {
		return err
	}
	fmt.Printf("Published %s %s (%d targets) to %s/%s/\n", ch, ver, len(targets), bURL, channelRoot)

	removed, err := RemoveObsoletePackageVersions(candidatesToDelete, func(oldVersion string) (int, error) {
		dirURL := fmt.Sprintf("%s/%s/%s", bURL, channelRoot, oldVersion)
		req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete, dirURL, nil)
		if err != nil {
			return 0, err
		}
		req.Header.Set("User-Agent", "RenoP-Publish")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		return resp.StatusCode, nil
	}, 5, 100)
	if err != nil {
		return err
	}
	if len(removed) > 0 {
		remainingDirs, err := getPackageDirectories()
		if err != nil {
			return err
		}
		remainingSet := make(map[string]struct{}, len(remainingDirs))
		for _, d := range remainingDirs {
			remainingSet[d] = struct{}{}
		}
		var stillPresent []string
		for _, r := range removed {
			if _, ok := remainingSet[r]; ok {
				stillPresent = append(stillPresent, r)
			}
		}
		if len(stillPresent) > 0 {
			return fmt.Errorf("Package deletion did not remove the directory: %s", strings.Join(stillPresent, ", "))
		}
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func hashAndSize(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func fetchRemoteReleases(ctx context.Context, client *http.Client, url, token string) ([]ReleaseEntry, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "RenoP-Publish")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Read info.json returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, errors.New("Remote info.json is empty")
	}
	var legacy legacyInfoPayload
	if err := json.UnmarshalOf(body, &legacy); err == nil && (len(legacy.Releases) > 0 || legacy.Version != "") {
		if len(legacy.Releases) > 0 {
			return legacy.Releases, nil
		}
		return []ReleaseEntry{{
			Version:        legacy.Version,
			Commit:         legacy.Commit,
			PreviousCommit: legacy.PreviousCommit,
			Channel:        legacy.Channel,
			Development:    legacy.Development,
			PublishedAt:    legacy.PublishedAt,
			Changelog:      legacy.Changelog,
			Targets:        legacy.Targets,
		}}, nil
	}
	var pbInfo pb.UpdateInfo
	if err := proto.Unmarshal(body, &pbInfo); err == nil {
		releases := make([]ReleaseEntry, 0, len(pbInfo.Releases))
		for _, r := range pbInfo.Releases {
			targets := make([]TargetEntry, 0, len(r.SupportedTargets))
			for _, t := range r.SupportedTargets {
				targets = append(targets, TargetEntry{
					OS:               t.Os,
					Arch:             t.Arch,
					File:             t.File,
					SHA256:           t.Sha256,
					Size:             t.Size,
					UncompressedSize: t.UncompressedSize,
					Format:           t.Format,
					Executable:       t.Executable,
				})
			}
			releases = append(releases, ReleaseEntry{
				Version:     r.Version,
				Commit:      r.Commit,
				Channel:     r.Channel,
				Development: r.Channel == "nightly",
				PublishedAt: r.PublishedAt,
				Changelog:   r.Changelog,
				Targets:     targets,
			})
		}
		return releases, nil
	}
	return nil, errors.New("could not decode remote update metadata")
}

func putFile(ctx context.Context, client *http.Client, url, path, contentType, token string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", "RenoP-Publish")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("PUT %s returned unexpected status %d", url, resp.StatusCode)
	}
	return nil
}
