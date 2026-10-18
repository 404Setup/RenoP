/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/klauspost/cpuid/v2"
	"google.golang.org/protobuf/proto"

	"renop/internal/utils"
	"renop/pkg/securenet"
	"renop/pkg/sysmem"
	"renop/pkg/version"

	"github.com/404Setup/RenoP/pkg/pb"
)

const maxRemoteBody = 1 << 20

var sharedCheckClient lazyHTTPClient

func newCheckHTTPClient() *http.Client {
	return &http.Client{
		CheckRedirect: securenet.WrapCheckRedirect(checkMetadataRedirect),
		Transport:     newCheckTransport(),
		Timeout:       15 * time.Second,
	}
}

// checkHTTPClient returns the process-wide bounded client used by update checks.
// The transport is initialized only when an update operation first needs it.
func checkHTTPClient() *http.Client {
	sharedCheckClient.Do(func() {
		sharedCheckClient.client = newCheckHTTPClient()
	})
	return sharedCheckClient.client
}

func checkHTTPSRedirect(req *http.Request, via []*http.Request) error {
	return checkOfficialDownloadRedirect(req, via)
}

func newCheckTransport() *http.Transport {
	return securenet.HardenTransport(&http.Transport{
		Proxy:                  securenet.WrapProxyFunc(http.ProxyFromEnvironment),
		DialContext:            securenet.DialContext(10*time.Second, 30*time.Second),
		TLSClientConfig:        utils.SecureTLSConfig(),
		ForceAttemptHTTP2:      true,
		DisableKeepAlives:      false,
		MaxIdleConns:           2,
		MaxIdleConnsPerHost:    1,
		MaxConnsPerHost:        2,
		IdleConnTimeout:        15 * time.Second,
		TLSHandshakeTimeout:    10 * time.Second,
		ResponseHeaderTimeout:  15 * time.Second,
		ExpectContinueTimeout:  1 * time.Second,
		MaxResponseHeaderBytes: 256 << 10,
	})
}

func unusedCheckTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout: 10 * time.Second,
		}).DialContext,
		TLSClientConfig:        utils.SecureTLSConfig(),
		ForceAttemptHTTP2:      true,
		DisableKeepAlives:      false,
		MaxIdleConns:           2,
		MaxIdleConnsPerHost:    1,
		MaxConnsPerHost:        2,
		IdleConnTimeout:        15 * time.Second,
		TLSHandshakeTimeout:    10 * time.Second,
		ResponseHeaderTimeout:  15 * time.Second,
		ExpectContinueTimeout:  1 * time.Second,
		MaxResponseHeaderBytes: 256 << 10,
	}
}

// CheckUpdate queries the official update service using info.pb.
func CheckUpdate(ctx context.Context, channel Channel) (*CheckResult, error) {
	if inContainer() {
		return nil, ErrContainerManaged
	}
	client := checkHTTPClient()
	defer sysmem.ScheduleNetworkWorkingSetTrim()

	return checkUpdatePb(ctx, client, channel)
}

func clipString(s string, max int) string {
	if max > 0 && len(s) > max {
		s = s[:max]
	}
	return strings.Clone(s)
}

func normalizeVersionID(v string) string {
	curr := strings.TrimSpace(v)
	curr = strings.TrimPrefix(curr, "v")
	curr = strings.TrimPrefix(curr, "nightly-")
	return strings.TrimSpace(curr)
}

// looksLikeSemver reports whether s looks like a standard semantic version string.
func looksLikeSemver(s string) bool {
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return false
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			c := p[i]
			if c < '0' || c > '9' {
				if i > 0 {
					break
				}
				return false
			}
		}
	}
	return true
}

// looksLikeCommitID reports whether s looks like a git commit identity
// rather than a semver or other label.
func looksLikeCommitID(s string) bool {
	s = normalizeVersionID(s)
	if s == "" || s == "dev" || looksLikeSemver(s) {
		return false
	}
	if len(s) < 7 || len(s) > 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

func versionsMatch(curr, remoteVersion, remoteCommit string) bool {
	curr = normalizeVersionID(curr)
	if curr == "" {
		return false
	}
	rv := normalizeVersionID(remoteVersion)
	rc := strings.TrimSpace(remoteCommit)
	if rv != "" && (curr == rv || curr == "nightly-"+rv) {
		return true
	}
	if rc != "" {
		if curr == rc {
			return true
		}
		if len(curr) >= 7 && len(curr) < len(rc) && strings.HasPrefix(rc, curr) {
			return true
		}
		if len(rc) >= 7 && len(rc) < len(curr) && strings.HasPrefix(curr, rc) {
			return true
		}
	}
	return false
}

func commitIdentitiesMatch(left, right string) bool {
	left = normalizeVersionID(left)
	right = normalizeVersionID(right)
	if len(left) < 7 || len(right) < 7 {
		return false
	}
	return left == right || strings.HasPrefix(left, right) || strings.HasPrefix(right, left)
}

func getHostAMD64Level() int {
	if runtime.GOARCH != "amd64" {
		return 0
	}
	lvl := cpuid.CPU.X64Level()
	if lvl < 1 {
		return 1
	}
	if lvl > 4 {
		return 4
	}
	return lvl
}

func infoPbURL() string {
	return OfficialUpdateBase + "/info.pb"
}

func doPbGet(ctx context.Context, client *http.Client, url string, dst proto.Message) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "RenoP-Updater")
	req.Header.Set("Accept", "application/x-protobuf, application/octet-stream")
	if client == nil {
		client = checkHTTPClient()
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer utils.DrainAndClose(resp.Body)

	statusCode := resp.StatusCode
	if statusCode != http.StatusOK {
		return statusCode, fmt.Errorf("status %d", statusCode)
	}

	if resp.ContentLength > maxRemoteBody {
		return statusCode, fmt.Errorf("response too large: Content-Length=%d", resp.ContentLength)
	}

	lr := &io.LimitedReader{R: resp.Body, N: maxRemoteBody + 1}
	data, err := io.ReadAll(lr)
	if err != nil {
		return statusCode, err
	}
	if lr.N <= 0 {
		return statusCode, utils.ErrResponseTooLarge
	}

	if err := proto.Unmarshal(data, dst); err != nil {
		return statusCode, err
	}
	return statusCode, nil
}

func fetchUpdateInfo(ctx context.Context, client *http.Client) (*pb.UpdateInfo, error) {
	var info pb.UpdateInfo
	status, err := doPbGet(ctx, client, infoPbURL(), &info)
	if err != nil {
		if status == http.StatusNotFound {
			return nil, errors.New("official update host has no info.pb yet")
		}
		if status != 0 && status != http.StatusOK {
			return nil, fmt.Errorf("official update host returned %d", status)
		}
		return nil, fmt.Errorf("official update check failed: %w", err)
	}
	if len(info.Releases) == 0 {
		return nil, errors.New("official info.pb missing releases")
	}
	return &info, nil
}

func resolveTargetRelease(info *pb.UpdateInfo, channel Channel) *pb.UpdateReleaseEntry {
	if info == nil || len(info.Releases) == 0 {
		return nil
	}
	if channel == ChannelRelease {
		if info.LatestReleaseIndex >= 0 && int(info.LatestReleaseIndex) < len(info.Releases) {
			return info.Releases[info.LatestReleaseIndex]
		}
		for _, r := range info.Releases {
			if r.Channel == "release" || r.Channel == "stable" {
				return r
			}
		}
		return nil
	}
	if channel == ChannelNightly {
		if info.LatestNightlyIndex >= 0 && int(info.LatestNightlyIndex) < len(info.Releases) {
			return info.Releases[info.LatestNightlyIndex]
		}
		for _, r := range info.Releases {
			if r.Channel == "nightly" {
				return r
			}
		}
		return nil
	}
	return nil
}

func findTargetPb(targets []*pb.UpdateTarget, goos, goarch string) *pb.UpdateTarget {
	if len(targets) == 0 {
		return nil
	}
	goos = strings.ToLower(goos)
	goarch = strings.ToLower(goarch)

	if goarch == "amd64" {
		level := getHostAMD64Level()
		for l := level; l >= 1; l-- {
			if t := matchAMD64TargetPbForLevel(targets, goos, l); t != nil {
				return t
			}
		}
		return nil
	}

	for _, t := range targets {
		if strings.EqualFold(t.Os, goos) && strings.EqualFold(t.Arch, goarch) {
			return t
		}
	}
	marker := goos + "-" + goarch
	for _, t := range targets {
		name := strings.ToLower(t.File)
		if strings.Contains(name, marker) {
			return t
		}
	}
	return nil
}

func matchAMD64TargetPbForLevel(targets []*pb.UpdateTarget, goos string, level int) *pb.UpdateTarget {
	targetArch := "amd64"
	if level > 1 {
		targetArch = fmt.Sprintf("amd64v%d", level)
	}

	for _, t := range targets {
		if strings.EqualFold(t.Os, goos) {
			if level == 1 {
				if strings.EqualFold(t.Arch, "amd64") || strings.EqualFold(t.Arch, "amd64v1") {
					return t
				}
			} else {
				if strings.EqualFold(t.Arch, targetArch) {
					return t
				}
			}
		}
	}

	for _, t := range targets {
		if !strings.EqualFold(t.Os, goos) {
			continue
		}
		name := strings.ToLower(t.File)
		if level == 1 {
			if strings.Contains(name, goos+"-amd64v1") ||
				(strings.Contains(name, goos+"-amd64") &&
					!strings.Contains(name, "amd64v2") &&
					!strings.Contains(name, "amd64v3") &&
					!strings.Contains(name, "amd64v4")) {
				return t
			}
		} else {
			if strings.Contains(name, goos+"-"+targetArch) {
				return t
			}
		}
	}

	return nil
}

func estimateTargetDiskSpacePb(target *pb.UpdateTarget) int64 {
	if target == nil || target.Size <= 0 {
		return 0
	}
	const maxInt64 = int64(^uint64(0) >> 1)
	if target.UncompressedSize > 0 {
		if target.UncompressedSize > (maxInt64-target.Size)/2 {
			return maxInt64
		}
		return target.Size + target.UncompressedSize*2
	}
	if target.Size > maxInt64/3 {
		return maxInt64
	}
	return target.Size * 3
}

func resolveDownloadURL(entry *pb.UpdateReleaseEntry, target *pb.UpdateTarget) string {
	if target == nil {
		return ""
	}
	if entry.Downloadable {
		ch := ParseChannel(entry.Channel)
		return OfficialUpdateBase + "/" + OfficialChannelPath(ch) + "/" + strings.Trim(entry.Version, "/") + "/" + strings.Trim(target.File, "/")
	}
	tag := strings.TrimSpace(entry.Version)
	if !strings.HasPrefix(tag, "v") && looksLikeSemver(tag) {
		tag = "v" + tag
	}
	return fmt.Sprintf("https://github.com/404Setup/RenoP/releases/download/%s/%s", tag, target.File)
}

func decideHasUpdatePb(targetEntry *pb.UpdateReleaseEntry, target *pb.UpdateTarget) bool {
	if targetEntry == nil || target == nil {
		return false
	}

	currBuild := strings.TrimSpace(version.BuildVersion)
	targetBuild := strings.TrimSpace(targetEntry.BuildVersion)

	if currBuild != "" && targetBuild != "" {
		return version.CompareBuildVersions(targetBuild, currBuild) > 0
	}

	currentCommit := strings.TrimSpace(version.Commit)
	currentVersion := strings.TrimSpace(version.Version)
	if versionsMatch(currentVersion, targetEntry.Version, targetEntry.Commit) ||
		(looksLikeCommitID(currentCommit) && commitIdentitiesMatch(currentCommit, targetEntry.Commit)) {
		return false
	}
	currN := normalizeVersionID(currentVersion)
	remoteN := normalizeVersionID(targetEntry.Version)
	if looksLikeSemver(currN) && looksLikeSemver(remoteN) {
		return utils.CompareVersions(remoteN, currN) > 0
	}
	return true
}

func collectAvailableReleaseNotesPb(releases []*pb.UpdateReleaseEntry, channel Channel, currentBuild, targetBuild string) string {
	var relevant []*pb.UpdateReleaseEntry
	chStr := string(channel)
	for _, r := range releases {
		if r.Channel == chStr || (channel == ChannelRelease && r.Channel == "stable") {
			if currentBuild != "" && r.BuildVersion != "" {
				if version.CompareBuildVersions(r.BuildVersion, currentBuild) > 0 &&
					version.CompareBuildVersions(r.BuildVersion, targetBuild) <= 0 {
					relevant = append(relevant, r)
				}
			}
		}
	}
	if len(relevant) == 0 {
		return ""
	}
	var notesBuilder strings.Builder
	notesBuilder.Grow(min(maxRemoteBody, len(relevant)*256))
	for _, r := range slices.Backward(relevant) {
		if notesBuilder.Len() > 0 {
			notesBuilder.WriteString("\n\n")
		}
		notesBuilder.WriteString("## ")
		notesBuilder.WriteString(strings.TrimSpace(r.Version))
		if notes := strings.TrimSpace(r.Changelog); notes != "" {
			notesBuilder.WriteByte('\n')
			notesBuilder.WriteString(notes)
		}
	}
	return clipString(notesBuilder.String(), maxRemoteBody)
}

func checkUpdatePb(ctx context.Context, client *http.Client, channel Channel) (*CheckResult, error) {
	checkCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	info, err := fetchUpdateInfo(checkCtx, client)
	if err != nil {
		return nil, err
	}

	entry := resolveTargetRelease(info, channel)
	if entry == nil {
		return nil, fmt.Errorf("official update info has no %s release", channel)
	}

	target := findTargetPb(entry.SupportedTargets, runtime.GOOS, runtime.GOARCH)

	downloadURL := ""
	var size int64
	var sha256Digest string
	if target != nil {
		downloadURL = resolveDownloadURL(entry, target)
		size = target.Size
		sha256Digest = strings.TrimSpace(target.Sha256)
	}

	hasUpdate := decideHasUpdatePb(entry, target)
	relNotes := ""
	if hasUpdate {
		relNotes = collectAvailableReleaseNotesPb(info.Releases, channel, version.BuildVersion, entry.BuildVersion)
		if relNotes == "" {
			relNotes = entry.Changelog
		}
	}
	relNotes = clipString(relNotes, maxRemoteBody)

	latestVersion := entry.Version
	if channel == ChannelNightly {
		if !strings.HasPrefix(latestVersion, "nightly-") {
			latestVersion = "nightly-" + normalizeVersionID(latestVersion)
		}
	} else {
		if !strings.HasPrefix(latestVersion, "v") && looksLikeSemver(latestVersion) {
			latestVersion = "v" + latestVersion
		}
	}

	return &CheckResult{
		HasUpdate:          hasUpdate,
		CurrentVersion:     strings.Clone(version.Version),
		LatestVersion:      strings.Clone(latestVersion),
		DownloadURL:        strings.Clone(downloadURL),
		Channel:            string(channel),
		Size:               size,
		EstimatedDiskSpace: estimateTargetDiskSpacePb(target),
		ReleaseDate:        strings.Clone(entry.PublishedAt),
		ReleaseNotes:       strings.Clone(relNotes),
		CommitSha:          strings.Clone(entry.Commit),
		SHA256:             strings.Clone(sha256Digest),
		IsRelease:          channel == ChannelRelease,
	}, nil
}
