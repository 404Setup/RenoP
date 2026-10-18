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
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

func TestOAuthServerConfigurationRoundTripAndClientBounds(t *testing.T) {
	configuration := DefaultConfig()
	require.False(t, configuration.Server.OAuthServer.Enabled)
	configuration.Server.OAuthServer = OAuthServerConfig{Enabled: true, Issuer: "https://issuer.test", Generation: "generation", SubjectKey: "private-key"}
	require.Equal(t, configuration.Server.OAuthServer, configuration.DeepCopy().Server.OAuthServer)
	encoded, err := json.MarshalOf(configuration)
	require.NoError(t, err)
	var restored Config
	require.NoError(t, json.UnmarshalOf(encoded, &restored))
	require.Equal(t, configuration.Server.OAuthServer, restored.Server.OAuthServer)
	metadata := OAuthClientMetadata{Name: "Client", WebsiteURL: "https://client.test", PrivacyURL: "https://client.test/privacy", RedirectURIs: []string{"http://127.0.0.1:1234/callback"}, Scopes: []string{"profile"}, PublicClient: true}
	require.NoError(t, metadata.Validate())
	metadata.PublicClient = false
	require.Error(t, metadata.Validate())
	metadata.PublicClient = true
	for _, redirect := range []string{"https://client.test/callback#fragment", "https://user@client.test/callback", "http://client.test/callback", "https://client.test/callback?wildcard=*"} {
		metadata.RedirectURIs = []string{redirect}
		require.Error(t, metadata.Validate(), redirect)
	}
}
