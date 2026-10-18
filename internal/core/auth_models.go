/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package core

import (
	"sync/atomic"
	"sync/v2"

	"github.com/goccy/go-json"
)

const (
	SessionIdleTimeoutMillis     int64 = 7 * 24 * 60 * 60 * 1000
	SessionRenewalIntervalMillis int64 = 5 * 60 * 1000
)

type AccessTokenPermission struct {
	Identifier string `json:"identifier"`
	Shortcut   string `json:"shortcut"`
}

type FidoDevice struct {
	ID              string `json:"id"`
	Username        string `json:"username"`
	Name            string `json:"name"`
	AttestationType string `json:"attestation_type"`
	CredentialID    []byte `json:"credential_id"`
	PublicKey       []byte `json:"public_key"`
	AAGUID          []byte `json:"aaguid"`
	CreatedAt       int64  `json:"created_at"`
	SignCount       uint32 `json:"sign_count"`
	UserPresent     bool   `json:"user_present"`
	UserVerified    bool   `json:"user_verified"`
	BackupEligible  bool   `json:"backup_eligible"`
	BackupState     bool   `json:"backup_state"`
}

type FidoDeviceDto struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
}

type RoutePermission struct {
	Identifier string `json:"identifier"`
	Shortcut   string `json:"shortcut"`
}

type Route struct {
	Path       string          `json:"path"`
	Permission RoutePermission `json:"permission"`
}

type SessionDetails struct {
	AccessToken  AccessTokenDto          `json:"access_token"`
	Permissions  []AccessTokenPermission `json:"permissions"`
	Routes       []Route                 `json:"routes"`
	SessionToken string                  `json:"session_token"`
	Profile      *UserProfile            `json:"profile,omitempty"`
	UserID       string                  `json:"user_id,omitempty"`
	Locale       string                  `json:"locale,omitempty"`
	UnreadCount  *int64                  `json:"unread_count,omitempty"`
}

type LoginRequest struct {
	Name   string `json:"name"`
	Secret string `json:"secret"`
}

type Session struct {
	RenewalMu              sync.Mutex
	Environment            string
	BoundEnvironment       atomic.Pointer[string]
	OAuthGrant             *SessionOAuthGrant
	AuthenticationSnapshot string
	FidoCredentialID       []byte
	PublicID               string
	Username               string
	IP                     string
	UserAgent              string
	CreatedAt              int64
	LastActive             atomic.Int64
	LoginMethod            string
	OS                     string
	OSVersion              string
	Browser                string
	BrowserVersion         string
	DeviceModel            string
	Architecture           string
}

func (session *Session) AdvanceLastActive(lastActive int64) {
	for previous := session.LastActive.Load(); previous < lastActive; previous = session.LastActive.Load() {
		if session.LastActive.CompareAndSwap(previous, lastActive) {
			return
		}
	}
}

// SessionDBDto is the database persistence representation of a session.
type SessionDBDto struct {
	Environment    string `json:"environment,omitempty"`
	PublicID       string `json:"public_id"`
	SessionToken   string `json:"session_token"`
	Username       string `json:"username"`
	IP             string `json:"ip"`
	UserAgent      string `json:"user_agent"`
	CreatedAt      int64  `json:"created_at"`
	LastActive     int64  `json:"last_active"`
	LoginMethod    string `json:"login_method"`
	OS             string `json:"os,omitempty"`
	OSVersion      string `json:"os_version,omitempty"`
	Browser        string `json:"browser,omitempty"`
	BrowserVersion string `json:"browser_version,omitempty"`
	DeviceModel    string `json:"device_model,omitempty"`
	Architecture   string `json:"architecture,omitempty"`
}

// MarshalJSON snapshots atomic activity state for external cache serialization.
func (s *Session) MarshalJSON() ([]byte, error) {
	return json.MarshalOf(SessionDBDto{Environment: s.Environment, PublicID: s.PublicID, Username: s.Username, IP: s.IP,
		UserAgent: s.UserAgent, CreatedAt: s.CreatedAt, LastActive: s.LastActive.Load(), LoginMethod: s.LoginMethod, OS: s.OS, OSVersion: s.OSVersion, Browser: s.Browser, BrowserVersion: s.BrowserVersion, DeviceModel: s.DeviceModel, Architecture: s.Architecture})
}

// UnmarshalJSON restores a session snapshot without copying atomic values.
func (s *Session) UnmarshalJSON(data []byte) error {
	var dto SessionDBDto
	if err := json.UnmarshalOf(data, &dto); err != nil {
		return err
	}
	s.PublicID, s.Username, s.IP, s.UserAgent = dto.PublicID, dto.Username, dto.IP, dto.UserAgent
	s.Environment = dto.Environment
	s.CreatedAt, s.LoginMethod = dto.CreatedAt, dto.LoginMethod
	s.OS, s.OSVersion = dto.OS, dto.OSVersion
	s.Browser, s.BrowserVersion = dto.Browser, dto.BrowserVersion
	s.DeviceModel, s.Architecture = dto.DeviceModel, dto.Architecture
	s.LastActive.Store(dto.LastActive)
	return nil
}

type SessionDto struct {
	PublicID       string   `json:"public_id"`
	Username       string   `json:"username"`
	IP             string   `json:"ip"`
	UserAgent      string   `json:"user_agent"`
	CreatedAt      int64    `json:"created_at"`
	LastActive     int64    `json:"last_active"`
	ExpiresAt      int64    `json:"expires_at"`
	Current        bool     `json:"current"`
	LoginMethod    string   `json:"login_method"`
	RecentIPs      []string `json:"recent_ips,omitempty"`
	OS             string   `json:"os,omitempty"`
	OSVersion      string   `json:"os_version,omitempty"`
	Browser        string   `json:"browser,omitempty"`
	BrowserVersion string   `json:"browser_version,omitempty"`
	DeviceModel    string   `json:"device_model,omitempty"`
	Architecture   string   `json:"architecture,omitempty"`
}

// CurrentSessionID identifies the session attached to the current request.
type CurrentSessionID struct {
	ID string
}
