/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package security

import (
	"crypto/sha256"
	"renop/pkg/hex"
	"slices"
)

const DayMillis int64 = 24 * 60 * 60 * 1000

type KnownAddress struct {
	Location    Location `json:"location"`
	Count       int      `json:"count"`
	LastSeen    int64    `json:"last_seen"`
	LastCounted int64    `json:"last_counted"`
}

type DeviceApproval struct {
	Fingerprint string `json:"fingerprint"`
	ExpiresAt   int64  `json:"expires_at"`
}

type LoginChallenge struct {
	Hash        string   `json:"hash"`
	Fingerprint string   `json:"fingerprint"`
	Location    Location `json:"location"`
	ExpiresAt   int64    `json:"expires_at"`
	Denied      bool     `json:"denied"`
}

type LoginProfile struct {
	Addresses     []KnownAddress   `json:"addresses,omitempty"`
	Approvals     []DeviceApproval `json:"approvals,omitempty"`
	Challenges    []LoginChallenge `json:"challenges,omitempty"`
	ProxyObserved bool             `json:"proxy_observed,omitempty"`
}

func Fingerprint(language, languages, client, ip string) string {
	value := sha256.Sum256([]byte(language + "\x00" + languages + "\x00" + client + "\x00" + ip))
	return hex.EncodeToString(value[:])
}

func (profile *LoginProfile) Prune(now int64) {
	profile.Addresses = slices.DeleteFunc(profile.Addresses, func(address KnownAddress) bool {
		return now-address.LastSeen > 90*DayMillis || address.Location.Unsafe()
	})
	profile.Approvals = slices.DeleteFunc(profile.Approvals, func(approval DeviceApproval) bool { return approval.ExpiresAt <= now })
	profile.Challenges = slices.DeleteFunc(profile.Challenges, func(challenge LoginChallenge) bool { return challenge.ExpiresAt <= now })
}

func (profile *LoginProfile) Common(now int64) []Location {
	var locations []Location
	for _, address := range profile.Addresses {
		if address.Count >= 3 && now-address.LastSeen <= 90*DayMillis && !address.Location.Unsafe() {
			locations = append(locations, address.Location)
		}
	}
	return locations
}

func (profile *LoginProfile) InferredRealLocations(now int64) []Location {
	if !profile.ProxyObserved {
		return nil
	}
	var locations []Location
	for _, candidate := range profile.Common(now) {
		if !candidate.Coordinates {
			continue
		}
		if slices.ContainsFunc(locations, func(known Location) bool { return Nearby(known, candidate, 100) && SameProvider(known, candidate) }) {
			continue
		}
		locations = append(locations, candidate)
	}
	return locations
}

func (profile *LoginProfile) Risky(location Location, fingerprint string, now int64) bool {
	profile.Prune(now)
	if slices.ContainsFunc(profile.Approvals, func(approval DeviceApproval) bool {
		return approval.Fingerprint == fingerprint && approval.ExpiresAt > now
	}) {
		return false
	}
	if slices.ContainsFunc(profile.Challenges, func(challenge LoginChallenge) bool {
		return challenge.Fingerprint == fingerprint && challenge.ExpiresAt > now
	}) {
		return true
	}
	if location.Unsafe() {
		return true
	}
	if len(profile.Addresses) == 0 {
		return false
	}
	for _, address := range profile.Addresses {
		if location.IP != "" && location.IP == address.Location.IP || address.Count >= 3 && Nearby(address.Location, location, 100) && SameProvider(address.Location, location) {
			return false
		}
	}
	return true
}

func (profile *LoginProfile) Learn(location Location, now int64) {
	profile.Prune(now)
	if location.Unsafe() {
		profile.ProxyObserved = profile.ProxyObserved || location.Proxy
		return
	}
	if location.IP == "" {
		return
	}
	for index := range profile.Addresses {
		address := &profile.Addresses[index]
		if address.Location.IP == location.IP {
			if now/DayMillis > address.LastCounted/DayMillis {
				address.Count++
				address.LastCounted = now
			}
			address.LastSeen = now
			address.Location = location
			return
		}
	}
	if len(profile.Addresses) >= 32 {
		profile.Addresses = profile.Addresses[1:]
	}
	profile.Addresses = append(profile.Addresses, KnownAddress{Location: location, Count: 1, LastSeen: now, LastCounted: now})
}
