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

	"go.yaml.in/yaml/v4"
)

func TestOpenAPIContractParsesAndIncludesPublicationReviewRoutes(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Paths map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatalf("parse OpenAPI contract: %v", err)
	}
	for _, path := range []string{
		"/api/tickets",
		"/api/tickets/{id}",
		"/api/tickets/{id}/action",
		"/api/tickets/maven-restorations",
		"/api/tickets/{id}/files",
		"/api/tickets/{id}/files/{file_id}",
		"/api/settings/repositories/publication-reviews",
		"/api/settings/repositories/{name}/publication-review",
	} {
		if _, exists := document.Paths[path]; !exists {
			t.Fatalf("OpenAPI contract is missing %s", path)
		}
	}
}

func TestOpenAPITokenAndSecurityVerificationWireContracts(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	type contentBody struct {
		Content map[string]any `yaml:"content"`
	}
	type operation struct {
		RequestBody contentBody            `yaml:"requestBody"`
		Responses   map[string]contentBody `yaml:"responses"`
		Parameters  []struct {
			Ref string `yaml:"$ref"`
		} `yaml:"parameters"`
	}
	var document struct {
		Paths      map[string]map[string]any `yaml:"paths"`
		Components struct {
			Schemas map[string]map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	for _, contract := range []struct {
		path, method, status string
		body, mutation       bool
	}{
		{"/api/auth/profile/api-tokens", "get", "200", false, false},
		{"/api/auth/profile/api-tokens", "post", "201", true, true},
		{"/api/auth/profile/api-tokens/scopes", "get", "200", false, false},
		{"/api/auth/profile/api-tokens/{token_id}", "put", "200", true, true},
		{"/api/auth/profile/api-tokens/{token_id}", "delete", "204", false, true},
		{"/api/auth/profile/api-tokens/{token_id}/rotate", "post", "200", false, true},
		{"/api/auth/profile/api-tokens/{token_id}/state", "put", "200", true, true},
		{"/api/auth/profile/api-tokens/{token_id}/ip-policy", "get", "200", false, false},
		{"/api/auth/profile/api-tokens/{token_id}/ip-policy", "put", "200", true, true},
		{"/api/auth/profile/security/verify", "post", "200", true, false},
		{"/api/auth/profile/security/passkey/begin", "post", "200", true, false},
	} {
		rawOperation, exists := document.Paths[contract.path][contract.method]
		if !exists {
			t.Fatalf("missing %s %s", contract.method, contract.path)
		}
		encodedOperation, err := yaml.Marshal(rawOperation)
		if err != nil {
			t.Fatal(err)
		}
		var operation operation
		if err := yaml.Unmarshal(encodedOperation, &operation); err != nil {
			t.Fatal(err)
		}
		checkBinary := func(content map[string]any) {
			t.Helper()
			if _, exists := content["application/x-protobuf"]; !exists || len(content) != 1 {
				t.Fatalf("%s %s is not binary protobuf only: %v", contract.method, contract.path, content)
			}
		}
		if contract.body {
			checkBinary(operation.RequestBody.Content)
		}
		if contract.status != "204" {
			checkBinary(operation.Responses[contract.status].Content)
		}
		if contract.mutation {
			if _, exists := operation.Responses["428"]; !exists {
				t.Fatalf("%s %s omits security verification", contract.method, contract.path)
			}
			foundHeader := false
			for _, parameter := range operation.Parameters {
				foundHeader = foundHeader || parameter.Ref == "#/components/parameters/SecurityVerification"
			}
			if !foundHeader {
				t.Fatalf("%s %s omits the proof header", contract.method, contract.path)
			}
		}
	}
	for schema, message := range map[string]string{
		"CreateAPITokenRequest":       "APITokenRequest",
		"CreateAPITokenResponse":      "APITokenResult",
		"APITokenListResponse":        "APITokenList",
		"APITokenScopesResponse":      "APITokenScopes",
		"SecurityVerificationRequest": "SecurityVerificationRequest",
	} {
		if document.Components.Schemas[schema]["x-protobuf-message"] != "renop.api.v1."+message {
			t.Fatalf("%s omits its protobuf message mapping", schema)
		}
	}
	targetValues := document.Components.Schemas["APITokenTargets"]["additionalProperties"].(map[string]any)
	if targetValues["type"] != "object" || targetValues["properties"].(map[string]any)["values"] == nil {
		t.Fatal("token targets must use the protobuf values wrapper")
	}
}
