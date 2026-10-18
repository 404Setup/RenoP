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
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOfficialUpdateSources(t *testing.T) {
	for _, address := range []string{
		OfficialUpdateBase + "/stable/v1/renop.br",
		"https://github.com/404Setup/RenoP/releases/download/v1/renop.br",
	} {
		parsed, err := url.Parse(address)
		require.NoError(t, err)
		require.NoError(t, validateOfficialUpdateSource(parsed))
	}
	for _, address := range []string{
		"https://updates.example/renop.br",
		"https://mvnc.pkg.one.evil.example/update/renop/renop.br",
		"https://mvnc.pkg.one:8443/update/renop/renop.br",
		"https://mvnc.pkg.one/update/other/renop.br",
		OfficialUpdateBase + "/../other/renop.br",
		OfficialUpdateBase + "/%2e%2e/other/renop.br",
		"https://github.com/attacker/RenoP/releases/download/v1/renop.br",
		"https://objects.githubusercontent.com/renop.br",
		OfficialUpdateBase + "/renop.br#ignored",
	} {
		t.Run(address, func(t *testing.T) {
			parsed, err := url.Parse(address)
			require.NoError(t, err)
			require.Error(t, validateOfficialUpdateSource(parsed))
		})
	}
}

func TestOfficialUpdateRedirects(t *testing.T) {
	service, err := http.NewRequest(http.MethodGet, OfficialUpdateBase+"/info.pb", nil)
	require.NoError(t, err)
	release, err := http.NewRequest(http.MethodGet, "https://github.com/404Setup/RenoP/releases/download/v1/renop.br", nil)
	require.NoError(t, err)
	asset, err := http.NewRequest(http.MethodGet, "https://release-assets.githubusercontent.com/asset?signature=value", nil)
	require.NoError(t, err)
	require.NoError(t, checkHTTPSRedirect(asset, []*http.Request{release}))
	require.Error(t, checkHTTPSRedirect(asset, []*http.Request{service}))
	require.Error(t, checkHTTPSRedirect(asset, nil))
	require.Error(t, checkMetadataRedirect(asset, []*http.Request{service}))
	require.NoError(t, checkMetadataRedirect(service, nil))
	foreign, err := http.NewRequest(http.MethodGet, "https://evil.example/renop.br", nil)
	require.NoError(t, err)
	require.Error(t, checkHTTPSRedirect(foreign, []*http.Request{release}))
	require.Error(t, checkHTTPSRedirect(service, make([]*http.Request, 10)))
}
