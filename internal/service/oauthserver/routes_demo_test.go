/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

//go:build demo

package oauthserver

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOAuthServerDemoNeverMutatesAuthorizationRecords(t *testing.T) {
	fixture := fixture(t)
	client := application(t, fixture, true)
	configuration := fixture.state.Inner.Config.Load().DeepCopy()
	configuration.Runtime.Demo = true
	fixture.state.Inner.Config.Store(configuration)
	var before, after int
	require.NoError(t, fixture.db.QueryRow(`SELECT COUNT(*) FROM oauth_server_records`).Scan(&before))
	for _, path := range []string{"/api/oauth/applications", "/api/oauth/grants", "/api/oauth/authorization?client_id=" + client.Application.Id} {
		status, _, _ := request(t, fixture.app, "GET", path, "alice", "", nil)
		require.Equal(t, 403, status, path)
	}
	for _, path := range []string{"/oauth/token", "/oauth/revoke"} {
		status, _, _ := request(t, fixture.app, "POST", path, "", "", url.Values{"client_id": {client.Application.Id}})
		require.Equal(t, 403, status, path)
	}
	status, _, _ := request(t, fixture.app, "GET", "/oauth/userinfo", "", "Bearer "+strings.Repeat("x", 43), nil)
	require.Equal(t, 403, status)
	status, _, _ = request(t, fixture.app, "GET", "/.well-known/oauth-authorization-server", "", "", nil)
	require.Equal(t, 404, status)
	require.NoError(t, fixture.db.QueryRow(`SELECT COUNT(*) FROM oauth_server_records`).Scan(&after))
	require.Equal(t, before, after)
}
