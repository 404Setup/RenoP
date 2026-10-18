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
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

type lazyHTTPClient struct {
	sync.Once
	client *http.Client
}

type UpdateMode string

const (
	ModeManual      UpdateMode = "manual"
	ModeAutoCheck   UpdateMode = "auto_check"
	ModeAutoInstall UpdateMode = "auto_install"
	ModeSafeInstall UpdateMode = "safe_install"
)

type Channel string

const (
	ChannelRelease Channel = "release"
	ChannelNightly Channel = "nightly"
)

const OfficialUpdateBase = "https://mvnc.pkg.one/update/renop"

// ParseChannel normalizes a channel string. Unknown values fall back to release.
func ParseChannel(s string) Channel {
	switch Channel(strings.ToLower(strings.TrimSpace(s))) {
	case ChannelNightly:
		return ChannelNightly
	default:
		return ChannelRelease
	}
}

// ParseUpdateMode normalizes an update mode string. Unknown values fall back to manual.
func ParseUpdateMode(s string) UpdateMode {
	switch UpdateMode(strings.ToLower(strings.TrimSpace(s))) {
	case ModeAutoCheck:
		return ModeAutoCheck
	case ModeAutoInstall:
		return ModeAutoInstall
	case ModeSafeInstall:
		return ModeSafeInstall
	default:
		return ModeManual
	}
}

// OfficialChannelPath is the path segment under OfficialUpdateBase for a channel.
func OfficialChannelPath(ch Channel) string {
	if ch == ChannelNightly {
		return "nightly"
	}
	return "stable"
}

type UpdateState struct {
	Status             string `json:"status"` // idle, checking, available, downloading, ready_to_restart, error
	LatestVersion      string `json:"latest_version"`
	DownloadURL        string `json:"download_url"`
	Progress           int    `json:"progress"`
	ErrorMessage       string `json:"error_message,omitempty"`
	Size               int64  `json:"size,omitempty"`
	EstimatedDiskSpace int64  `json:"estimated_disk_space,omitempty"`
	ReleaseDate        string `json:"release_date,omitempty"`
	ReleaseNotes       string `json:"release_notes,omitempty"`
	CommitSha          string `json:"commit_sha,omitempty"`
	SHA256             string `json:"-"`
	IsRelease          bool   `json:"is_release"`
}

type CheckResult struct {
	CurrentVersion     string `json:"current_version"`
	LatestVersion      string `json:"latest_version"`
	DownloadURL        string `json:"download_url"`
	Channel            string `json:"channel"`
	ReleaseDate        string `json:"release_date"`
	ReleaseNotes       string `json:"release_notes"`
	CommitSha          string `json:"commit_sha"`
	SHA256             string `json:"sha256"`
	Size               int64  `json:"size"`
	EstimatedDiskSpace int64  `json:"estimated_disk_space"`
	HasUpdate          bool   `json:"has_update"`
	IsRelease          bool   `json:"is_release"`
}

var currentStatePtr atomic.Pointer[UpdateState]

func GetUpdateState() *UpdateState {
	if inContainer() {
		return &UpdateState{Status: "disabled"}
	}
	s := currentStatePtr.Load()
	if s == nil {
		return &UpdateState{Status: "idle"}
	}
	return s
}

func updateStateFields(mutate func(s *UpdateState)) {
	for {
		curr := currentStatePtr.Load()
		var copyState UpdateState
		if curr != nil {
			copyState = *curr
		} else {
			copyState = UpdateState{Status: "idle"}
		}
		mutate(&copyState)
		if currentStatePtr.CompareAndSwap(curr, &copyState) {
			break
		}
	}
}
