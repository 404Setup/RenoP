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
	"errors"
	"renop/internal/config"
)

var (
	ErrOAuthNotFound = errors.New("OAuth resource not found")
	ErrOAuthConflict = errors.New("OAuth application changed")
	ErrOAuthLimit    = errors.New("OAuth resource limit reached")
	ErrOAuthGrant    = errors.New("OAuth grant is invalid")
)

type OAuthApplication struct {
	ID            string                      `json:"id"`
	OwnerID       string                      `json:"owner_id"`
	OwnerUsername string                      `json:"-"`
	OwnerNickname string                      `json:"-"`
	Revision      int64                       `json:"revision"`
	Approved      *config.OAuthClientMetadata `json:"approved,omitempty"`
	Pending       *config.OAuthClientMetadata `json:"pending,omitempty"`
	Disabled      bool                        `json:"disabled"`
	SecretHash    string                      `json:"secret_hash"`
	CreatedAt     int64                       `json:"created_at"`
}

type OAuthAuthorization struct {
	ClientID        string   `json:"client_id"`
	UserID          string   `json:"user_id"`
	Revision        int64    `json:"revision"`
	Generation      string   `json:"generation"`
	RedirectURI     string   `json:"redirect_uri"`
	Challenge       string   `json:"challenge"`
	Scopes          []string `json:"scopes"`
	SecurityVersion int64    `json:"security_version"`
	CreatedAt       int64    `json:"created_at"`
	ExpiresAt       int64    `json:"expires_at"`
	TokenHash       string   `json:"token_hash,omitempty"`
	GrantID         string   `json:"grant_id"`
	State           string   `json:"state,omitempty"`
	SessionHash     string   `json:"session_hash,omitempty"`
}

type OAuthServerIdentity struct {
	UserID          string
	Username        string
	Nickname        string
	Email           string
	SecurityVersion int64
}
