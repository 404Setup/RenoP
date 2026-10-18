/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package config

import (
	"errors"
	"net"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

type OAuthServerConfig struct {
	Enabled    bool   `json:"enabled" yaml:"enabled"`
	Issuer     string `json:"issuer" yaml:"issuer"`
	Generation string `json:"generation" yaml:"generation"`
	SubjectKey string `json:"subject_key" yaml:"subject_key"`
}

type OAuthClientMetadata struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	WebsiteURL   string   `json:"website_url"`
	PrivacyURL   string   `json:"privacy_url"`
	RedirectURIs []string `json:"redirect_uris"`
	Scopes       []string `json:"scopes"`
	PublicClient bool     `json:"public_client"`
}

func ValidOAuthServerURL(value string, loopback bool) bool {
	if value == "" || len(value) > 2048 || strings.ContainsAny(value, "\r\n\t ") {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" || parsed.Opaque != "" {
		return false
	}
	if parsed.Scheme == "https" {
		return true
	}
	address := net.ParseIP(parsed.Hostname())
	return loopback && parsed.Scheme == "http" && (parsed.Hostname() == "localhost" || address != nil && address.IsLoopback())
}

func (metadata OAuthClientMetadata) Validate() error {
	if strings.TrimSpace(metadata.Name) == "" || len(metadata.Name) > 144 || len(metadata.Description) > 2048 {
		return errors.New("Invalid application description")
	}
	for _, text := range []string{metadata.Name, metadata.Description} {
		if strings.IndexFunc(text, unicode.IsControl) >= 0 {
			return errors.New("Invalid application description")
		}
	}
	if !ValidOAuthServerURL(metadata.WebsiteURL, false) || !ValidOAuthServerURL(metadata.PrivacyURL, false) {
		return errors.New("Application website and privacy URLs require HTTPS")
	}
	if len(metadata.RedirectURIs) == 0 || len(metadata.RedirectURIs) > 8 || len(metadata.Scopes) == 0 || len(metadata.Scopes) > 2 {
		return errors.New("Invalid application redirects or scopes")
	}
	for index, redirect := range metadata.RedirectURIs {
		parsed, err := url.Parse(redirect)
		if !ValidOAuthServerURL(redirect, metadata.PublicClient) || err != nil || parsed.RawQuery != "" || slices.Contains(metadata.RedirectURIs[:index], redirect) {
			return errors.New("Invalid application redirect URI")
		}
	}
	for index, scope := range metadata.Scopes {
		if scope != "profile" && scope != "email" || slices.Contains(metadata.Scopes[:index], scope) {
			return errors.New("Invalid application scope")
		}
	}
	return nil
}
