/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package api

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestOAuthServerOpenAPIWireContract(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "openapi.yaml"))
	require.NoError(t, err)
	var document map[string]any
	require.NoError(t, yaml.Unmarshal(data, &document))
	paths := document["paths"].(map[string]any)
	for _, endpoint := range []struct{ path, method string }{{"/api/oauth/status", "get"}, {"/api/oauth/applications", "get"}, {"/api/oauth/applications", "post"}, {"/api/oauth/applications/{id}", "put"}, {"/api/oauth/applications/{id}/actions", "post"}, {"/api/oauth/authorization", "get"}, {"/api/oauth/consent", "post"}, {"/api/oauth/grants", "get"}, {"/api/settings/oauth-server", "get"}, {"/api/settings/oauth-server", "put"}} {
		operation := paths[endpoint.path].(map[string]any)[endpoint.method].(map[string]any)
		if request, ok := operation["requestBody"].(map[string]any); ok {
			require.Contains(t, request["content"], "application/x-protobuf")
			require.NotContains(t, request["content"], "application/json")
		}
		responses := operation["responses"].(map[string]any)
		for status, value := range responses {
			if status == "200" || status == "201" {
				response := value.(map[string]any)
				require.Contains(t, response["content"], "application/x-protobuf")
			}
		}
	}
	for _, path := range []string{"/oauth/token", "/oauth/revoke"} {
		operation := paths[path].(map[string]any)["post"].(map[string]any)
		require.Contains(t, operation["requestBody"].(map[string]any)["content"], "application/x-www-form-urlencoded")
	}
}
