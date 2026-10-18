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
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	atomic2 "sync/atomic/v2"
	"testing"

	"renop/internal/config"
	"renop/internal/core"
	"renop/pkg/version"

	"github.com/404Setup/RenoP/pkg/pb"

	"google.golang.org/protobuf/proto"
)

func largeBodyHandler(size int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.Header().Set("Content-Length", strconv.Itoa(size))
		w.WriteHeader(http.StatusOK)
		chunk := bytes.Repeat([]byte("A"), 64*1024)
		left := size
		for left > 0 {
			n := min(len(chunk), left)
			_, _ = w.Write(chunk[:n])
			left -= n
		}
	})
}

func TestDoPbGetRejectsOversizedContentLength(t *testing.T) {
	const size = 40 << 20
	ts := httptest.NewServer(largeBodyHandler(size))
	t.Cleanup(ts.Close)

	var dst pb.UpdateInfo
	_, err := doPbGet(context.Background(), nil, ts.URL, &dst)
	if err == nil {
		t.Fatal("expected error for oversized Content-Length")
	}
	if !strings.Contains(err.Error(), "too large") && !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected size-limit error, got: %v", err)
	}
}

func TestClipStringDoesNotRetainFullBacking(t *testing.T) {
	clipped := func() string {
		return clipString(strings.Repeat("n", 4<<20), 64)
	}()
	if len(clipped) != 64 {
		t.Fatalf("len=%d", len(clipped))
	}
	runtime.GC()
	if clipped != strings.Repeat("n", 64) {
		t.Fatal("clip content mismatch")
	}
}

func TestClipStringSmallDoesNotRetainFullBacking(t *testing.T) {
	clipped := func() string {
		big := strings.Repeat("a", 1<<20)
		return clipString(big[:10], 32768)
	}()
	if clipped != "aaaaaaaaaa" {
		t.Fatalf("got %q", clipped)
	}
	runtime.GC()
	if clipped != "aaaaaaaaaa" {
		t.Fatal("clip content mismatch")
	}
}

func TestCheckClientClosesIdleConnections(t *testing.T) {
	info := &pb.UpdateInfo{
		Releases: []*pb.UpdateReleaseEntry{
			{Version: "1.0.0", Commit: "abc1234567890"},
		},
	}
	data, _ := proto.Marshal(info)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-protobuf")
		_, _ = w.Write(data)
	}))
	t.Cleanup(ts.Close)

	client := newCheckHTTPClient()
	var fetched pb.UpdateInfo
	status, err := doPbGet(context.Background(), client, ts.URL, &fetched)
	if err != nil || status != 200 {
		t.Fatalf("status=%d err=%v", status, err)
	}

	client.CloseIdleConnections()
}

func TestCheckClientUsesBoundedConnectionReuse(t *testing.T) {
	var connections atomic.Int32
	info := &pb.UpdateInfo{}
	data, _ := proto.Marshal(info)

	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-protobuf")
		_, _ = w.Write(data)
	}))
	ts.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	ts.Start()
	t.Cleanup(ts.Close)

	client := newCheckHTTPClient()
	t.Cleanup(client.CloseIdleConnections)
	for range 3 {
		var dst pb.UpdateInfo
		if status, err := doPbGet(context.Background(), client, ts.URL, &dst); err != nil || status != http.StatusOK {
			t.Fatalf("status=%d err=%v", status, err)
		}
	}
	if connections.Load() != 1 {
		t.Fatalf("connections=%d; checker should reuse one connection per host", connections.Load())
	}

	transport := client.Transport.(*http.Transport)
	if transport.DisableKeepAlives || transport.MaxIdleConns != 2 || transport.MaxIdleConnsPerHost != 1 ||
		transport.MaxConnsPerHost != 2 || transport.MaxResponseHeaderBytes != 256<<10 {
		t.Fatalf("unexpected checker transport bounds: %+v", transport)
	}
}

func TestCheckHTTPSRedirect(t *testing.T) {
	secure, _ := http.NewRequest(http.MethodGet, OfficialUpdateBase+"/stable/v1/renop.br", nil)
	if err := checkHTTPSRedirect(secure, nil); err != nil {
		t.Fatalf("secure redirect rejected: %v", err)
	}

	plain, _ := http.NewRequest(http.MethodGet, "http://cdn.example/update.zip", nil)
	if err := checkHTTPSRedirect(plain, nil); err == nil {
		t.Fatal("plain HTTP redirect was allowed")
	}

	withUser, _ := http.NewRequest(http.MethodGet, "https://user:secret@cdn.example/update.zip", nil)
	if err := checkHTTPSRedirect(withUser, nil); err == nil {
		t.Fatal("redirect URL with user info was allowed")
	}
}

func TestVersionsMatch(t *testing.T) {
	const short = "f306a38"
	const full = "f306a3851931578435b2b214cf89b0c7c0a0a39d"

	if versionsMatch("0.0.1", short, full) {
		t.Fatal("stable must not match nightly sha")
	}
	if !versionsMatch(short, short, full) {
		t.Fatal("short sha should match")
	}
	if !versionsMatch("nightly-"+short, short, full) {
		t.Fatal("nightly- prefix should match")
	}
	if !versionsMatch(full, short, full) {
		t.Fatal("full sha should match")
	}
	if !versionsMatch(full[:12], short, full) {
		t.Fatal("abbrev of full should match")
	}
	if versionsMatch("deadbee", short, full) {
		t.Fatal("other sha must not match")
	}
}

func TestCommitIdentitiesMatch(t *testing.T) {
	const full = "f306a3851931578435b2b214cf89b0c7c0a0a39d"
	const short = "f306a38"
	if !commitIdentitiesMatch(full, short) {
		t.Fatal("full vs short")
	}
	if !commitIdentitiesMatch(full, full) {
		t.Fatal("full vs full")
	}
	if !commitIdentitiesMatch(full, full[:12]) {
		t.Fatal("full vs abbrev12")
	}
	if commitIdentitiesMatch(full, "deadbee") {
		t.Fatal("unrelated must not match")
	}
	if commitIdentitiesMatch("", short) {
		t.Fatal("empty sha")
	}
}

func TestFindTargetPb(t *testing.T) {
	targets := []*pb.UpdateTarget{
		{Os: "linux", Arch: "amd64", File: "renop-linux-amd64.br", Size: 10},
		{Os: "windows", Arch: "amd64", File: "renop-windows-amd64.br", Size: 20},
	}
	got := findTargetPb(targets, "windows", "amd64")
	if got == nil || got.Size != 20 {
		t.Fatalf("expected windows amd64: %+v", got)
	}
	if findTargetPb(targets, "openbsd", "arm64") != nil {
		t.Fatal("missing platform should be nil")
	}

	targetsFallback := []*pb.UpdateTarget{
		{File: "renop-x-freebsd-arm64.br", Size: 3},
	}
	if findTargetPb(targetsFallback, "freebsd", "arm64") == nil {
		t.Fatal("filename fallback failed")
	}
}

func TestMatchAMD64TargetPbForLevel(t *testing.T) {
	targets := []*pb.UpdateTarget{
		{Os: "linux", Arch: "amd64", File: "renop-linux-amd64.br", Size: 1},
		{Os: "linux", Arch: "amd64v2", File: "renop-linux-amd64v2.br", Size: 2},
		{Os: "linux", Arch: "amd64v3", File: "renop-linux-amd64v3.br", Size: 3},
		{Os: "linux", Arch: "amd64v4", File: "renop-linux-amd64v4.br", Size: 4},
	}

	for l := 1; l <= 4; l++ {
		matched := matchAMD64TargetPbForLevel(targets, "linux", l)
		if matched == nil || matched.Size != int64(l) {
			t.Fatalf("expected level %d target, got %+v", l, matched)
		}
	}

	targetsPartial := []*pb.UpdateTarget{
		{Os: "linux", Arch: "amd64", File: "renop-linux-amd64.br", Size: 10},
		{Os: "linux", Arch: "amd64v2", File: "renop-linux-amd64v2.br", Size: 20},
	}

	l4 := matchAMD64TargetPbForLevel(targetsPartial, "linux", 4)
	if l4 != nil {
		t.Fatalf("expected nil for level 4 when unavailable, got %+v", l4)
	}

	l2 := matchAMD64TargetPbForLevel(targetsPartial, "linux", 2)
	if l2 == nil || l2.Size != 20 {
		t.Fatalf("expected level 2 target, got %+v", l2)
	}
}

func TestParseChannelAndMode(t *testing.T) {
	if ParseChannel("nightly") != ChannelNightly {
		t.Fatal("nightly")
	}
	if ParseChannel("") != ChannelRelease {
		t.Fatal("default release")
	}
	if ParseUpdateMode("auto_check") != ModeAutoCheck {
		t.Fatal("auto_check")
	}
	if ParseUpdateMode("") != ModeManual {
		t.Fatal("default manual")
	}
}

func TestResolveCheckChannelFromConfig(t *testing.T) {
	var cfgAtomic atomic2.Value[*config.Config]
	cfgAtomic.Store(&config.Config{
		Updater: config.UpdaterConfig{Channel: "nightly", Mode: "manual"},
	})
	state := &core.AppState{Inner: &core.AppStateInner{Config: &cfgAtomic}}

	if got := resolveCheckChannel("", state); got != ChannelNightly {
		t.Fatalf("config channel nightly: got %s", got)
	}
	if got := resolveCheckChannel("release", state); got != ChannelRelease {
		t.Fatalf("query override: got %s", got)
	}
}

func TestEstimateTargetDiskSpacePb(t *testing.T) {
	target := &pb.UpdateTarget{Size: 20 << 20, UncompressedSize: 80 << 20}
	if got, want := estimateTargetDiskSpacePb(target), int64(180<<20); got != want {
		t.Fatalf("estimateTargetDiskSpacePb() = %d, want %d", got, want)
	}
	legacy := &pb.UpdateTarget{Size: 20 << 20}
	if got, want := estimateTargetDiskSpacePb(legacy), int64(60<<20); got != want {
		t.Fatalf("legacy estimateTargetDiskSpacePb() = %d, want %d", got, want)
	}
}

func TestLooksLikeCommitID(t *testing.T) {
	if !looksLikeCommitID("f306a38") {
		t.Fatal("short sha")
	}
	if !looksLikeCommitID("nightly-f306a38") {
		t.Fatal("nightly-prefixed sha")
	}
	if looksLikeCommitID("0.0.1") {
		t.Fatal("semver is not a commit id")
	}
	if looksLikeCommitID("dev") {
		t.Fatal("dev is not a commit id")
	}
	if looksLikeCommitID("v1.2.3") {
		t.Fatal("v-semver is not a commit id")
	}
}

func TestLooksLikeSemver(t *testing.T) {
	if !looksLikeSemver("1.2.3") {
		t.Fatal("semver")
	}
	if !looksLikeSemver("v1.2.3") {
		t.Fatal("v-prefixed semver")
	}
	if looksLikeSemver("abc1234") {
		t.Fatal("sha is not semver")
	}
	if looksLikeSemver("dev") {
		t.Fatal("dev is not semver")
	}
}

func TestResolveTargetRelease(t *testing.T) {
	info := &pb.UpdateInfo{
		LatestReleaseIndex:        0,
		LatestReleaseBuildVersion: "2026.200",
		LatestNightlyIndex:        1,
		LatestNightlyBuildVersion: "2026.205",
		Releases: []*pb.UpdateReleaseEntry{
			{Version: "v2.2.0", Channel: "release", BuildVersion: "2026.200"},
			{Version: "abc1234", Channel: "nightly", BuildVersion: "2026.205"},
		},
	}

	rel := resolveTargetRelease(info, ChannelRelease)
	if rel == nil || rel.Version != "v2.2.0" {
		t.Fatalf("expected v2.2.0, got %+v", rel)
	}

	nightly := resolveTargetRelease(info, ChannelNightly)
	if nightly == nil || nightly.Version != "abc1234" {
		t.Fatalf("expected abc1234, got %+v", nightly)
	}
}

func TestDecideHasUpdatePbBuildVersion(t *testing.T) {
	origVer := version.Version
	origCommit := version.Commit
	origBuild := version.BuildVersion
	defer func() {
		version.Version = origVer
		version.Commit = origCommit
		version.BuildVersion = origBuild
	}()

	version.BuildVersion = "2026.100"
	target := &pb.UpdateTarget{Os: runtime.GOOS, Arch: runtime.GOARCH}

	newerEntry := &pb.UpdateReleaseEntry{
		Version:      "v2.1.0",
		BuildVersion: "2026.150",
	}
	if !decideHasUpdatePb(newerEntry, target) {
		t.Fatal("expected hasUpdate=true when target build version is newer")
	}

	sameEntry := &pb.UpdateReleaseEntry{
		Version:      "v2.0.0",
		BuildVersion: "2026.100",
	}
	if decideHasUpdatePb(sameEntry, target) {
		t.Fatal("expected hasUpdate=false when target build version is identical")
	}

	olderEntry := &pb.UpdateReleaseEntry{
		Version:      "v1.9.0",
		BuildVersion: "2026.50",
	}
	if decideHasUpdatePb(olderEntry, target) {
		t.Fatal("expected hasUpdate=false when target build version is older")
	}
}

func TestDecideHasUpdatePbCrossChannel(t *testing.T) {
	origVer := version.Version
	origCommit := version.Commit
	origBuild := version.BuildVersion
	defer func() {
		version.Version = origVer
		version.Commit = origCommit
		version.BuildVersion = origBuild
	}()

	target := &pb.UpdateTarget{Os: runtime.GOOS, Arch: runtime.GOARCH}

	version.Version = "nightly-abc123"
	version.BuildVersion = "2026.150"
	releaseEntry := &pb.UpdateReleaseEntry{
		Version:      "v2.1.0",
		Channel:      "release",
		BuildVersion: "2026.160",
	}
	if !decideHasUpdatePb(releaseEntry, target) {
		t.Fatal("nightly should upgrade to newer release build version")
	}

	version.Version = "v2.1.0"
	version.BuildVersion = "2026.160"
	nightlyEntry := &pb.UpdateReleaseEntry{
		Version:      "def4567",
		Channel:      "nightly",
		BuildVersion: "2026.170",
	}
	if !decideHasUpdatePb(nightlyEntry, target) {
		t.Fatal("release should upgrade to newer nightly build version")
	}
}

func TestResolveDownloadURL(t *testing.T) {
	target := &pb.UpdateTarget{
		Os:   "windows",
		Arch: "amd64",
		File: "renop-v2.1.0-windows-amd64.br",
	}

	entryMvnc := &pb.UpdateReleaseEntry{
		Version:      "v2.1.0",
		Channel:      "release",
		Downloadable: true,
	}
	urlMvnc := resolveDownloadURL(entryMvnc, target)
	expectedMvnc := OfficialUpdateBase + "/stable/v2.1.0/renop-v2.1.0-windows-amd64.br"
	if urlMvnc != expectedMvnc {
		t.Fatalf("expected %q, got %q", expectedMvnc, urlMvnc)
	}

	entryGH := &pb.UpdateReleaseEntry{
		Version:      "v2.1.0",
		Channel:      "release",
		Downloadable: false,
	}
	urlGH := resolveDownloadURL(entryGH, target)
	expectedGH := "https://github.com/404Setup/RenoP/releases/download/v2.1.0/renop-v2.1.0-windows-amd64.br"
	if urlGH != expectedGH {
		t.Fatalf("expected %q, got %q", expectedGH, urlGH)
	}
}

func TestCollectAvailableReleaseNotesPb(t *testing.T) {
	releases := []*pb.UpdateReleaseEntry{
		{Version: "v3.0.0", Channel: "release", BuildVersion: "2026.300", Changelog: "third change"},
		{Version: "v2.0.0", Channel: "release", BuildVersion: "2026.200", Changelog: "second change"},
		{Version: "v1.0.0", Channel: "release", BuildVersion: "2026.100", Changelog: "first change"},
	}

	notes := collectAvailableReleaseNotesPb(releases, ChannelRelease, "2026.100", "2026.300")
	expected := "## v2.0.0\nsecond change\n\n## v3.0.0\nthird change"
	if notes != expected {
		t.Fatalf("expected %q, got %q", expected, notes)
	}
}

func TestDoPbGetAndFetchUpdateInfo(t *testing.T) {
	info := &pb.UpdateInfo{
		LatestReleaseIndex:        0,
		LatestReleaseBuildVersion: "2026.10",
		Releases: []*pb.UpdateReleaseEntry{
			{Version: "v1.0.0", Channel: "release", BuildVersion: "2026.10"},
		},
	}
	marshaled, err := proto.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-protobuf")
		_, _ = w.Write(marshaled)
	}))
	t.Cleanup(ts.Close)

	var fetched pb.UpdateInfo
	status, err := doPbGet(context.Background(), nil, ts.URL, &fetched)
	if err != nil || status != 200 {
		t.Fatalf("doPbGet failed: status=%d err=%v", status, err)
	}
	if len(fetched.Releases) != 1 || fetched.Releases[0].Version != "v1.0.0" {
		t.Fatalf("unexpected fetched info: %+v", &fetched)
	}
}
