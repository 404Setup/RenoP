/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package containerpublish

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MoeForge/moego/base64"
	"github.com/stretchr/testify/require"
)

func TestPrepareContainerUsesExistingAccountScope(t *testing.T) {
	t.Setenv("RENOP_PUBLISH_TOKEN", "test-publisher")
	grant := `{"sub":"publisher","access":[{"type":"repository","name":"oci/renop","actions":["pull","push"]}]}`
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, "Bearer test-publisher", request.Header.Get("Authorization"))
		switch request.URL.Path {
		case "/api/docker/repositories/oci/images/renop":
			writer.WriteHeader(http.StatusOK)
		case "/v2/token":
			require.Equal(t, "repository:oci/renop:pull,push", request.URL.Query().Get("scope"))
			_, _ = writer.Write([]byte(`{"token":"header.` + base64.RawURLEncoding.EncodeToString([]byte(grant)) + `.signature"}`))
		default:
			t.Errorf("unexpected registry request %s", request.URL.Path)
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	output := filepath.Join(t.TempDir(), "output")
	require.NoError(t, Run([]string{"-base-url", server.URL, "-output-file", output}))
	data, err := os.ReadFile(output)
	require.NoError(t, err)
	require.Equal(t, "username=publisher\n", string(data))
}

func TestPrepareContainerRejectsCredentialRedirectsAndOversizedReplies(t *testing.T) {
	t.Setenv("RENOP_PUBLISH_TOKEN", "test-publisher")
	for _, oversized := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if oversized {
				_, _ = writer.Write([]byte(strings.Repeat("x", 65537)))
			} else {
				http.Redirect(writer, request, "https://evil.example/credential", http.StatusFound)
			}
		}))
		require.Error(t, Run([]string{"-base-url", server.URL, "-output-file", filepath.Join(t.TempDir(), "output")}))
		server.Close()
	}
	for _, address := range []string{"http://registry.example", "https://user:secret@registry.example", "https://registry.example/path", "https://registry.example?query=1"} {
		require.Error(t, Run([]string{"-base-url", address}))
	}
}
