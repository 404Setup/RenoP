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
	"errors"
	"net/http"
	"net/url"
	"path"
	"strings"
)

func validateUpdateURL(address *url.URL) error {
	if address == nil || address.Scheme != "https" || address.Host == "" || address.User != nil {
		return errors.New("update source must be an HTTPS URL without user info")
	}
	if address.Opaque != "" || address.Fragment != "" || address.Port() != "" && address.Port() != "443" ||
		strings.ContainsAny(address.Path, `\`) || path.Clean(address.Path) != address.Path || address.RawPath != "" {
		return errors.New("update source URL is not canonical")
	}
	return nil
}

func officialUpdateService(address *url.URL) bool {
	return strings.EqualFold(address.Hostname(), "mvnc.pkg.one") && strings.HasPrefix(address.Path, "/update/renop/")
}

func officialGitHubRelease(address *url.URL) bool {
	return strings.EqualFold(address.Hostname(), "github.com") &&
		strings.HasPrefix(address.Path, "/404Setup/RenoP/releases/download/")
}

func validateOfficialUpdateSource(address *url.URL) error {
	if err := validateUpdateURL(address); err != nil {
		return err
	}
	if !officialUpdateService(address) && !officialGitHubRelease(address) {
		return errors.New("update download must originate from an official RenoP source")
	}
	return nil
}

func checkMetadataRedirect(request *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if err := validateUpdateURL(request.URL); err != nil {
		return err
	}
	if !officialUpdateService(request.URL) {
		return errors.New("update metadata redirect is not an official RenoP source")
	}
	return nil
}

func checkOfficialDownloadRedirect(request *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if err := validateUpdateURL(request.URL); err != nil {
		return err
	}
	if len(via) == 0 {
		return validateOfficialUpdateSource(request.URL)
	}
	if err := validateOfficialUpdateSource(via[0].URL); err != nil {
		return err
	}
	if officialUpdateService(via[0].URL) {
		if officialUpdateService(request.URL) {
			return nil
		}
	} else if officialGitHubRelease(request.URL) {
		return nil
	} else {
		switch strings.ToLower(request.URL.Hostname()) {
		case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
			return nil
		}
	}
	return errors.New("update download redirect is not a trusted release source")
}
