/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package storage

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
)

func TestBuiltinProtocolsRegisteredAndAliased(t *testing.T) {
	expected := []string{
		config.RepositoryFormatMaven,
		config.RepositoryFormatMavenClassic,
		config.RepositoryFormatFiles,
		config.RepositoryFormatCargo,
		config.RepositoryFormatNPM,
		config.RepositoryFormatDocker,
		config.RepositoryFormatConda,
		config.RepositoryFormatCondaNative,
		config.RepositoryFormatConan,
		config.RepositoryFormatAPK,
		config.RepositoryFormatAPT,
		config.RepositoryFormatRPM,
		config.RepositoryFormatYUM,
		config.RepositoryFormatGithub,
		config.RepositoryFormatGitLab,
	}
	for _, format := range expected {
		proto, ok := LookupProtocol(format)
		if !ok {
			t.Fatalf("expected built-in protocol %q to be registered", format)
		}
		if proto.Read == nil {
			t.Fatalf("expected built-in protocol %q to provide Read handler", format)
		}
		if _, engOK := config.LookupRepositoryEngine(format); !engOK {
			t.Fatalf("expected config engine %q to be registered", format)
		}
	}

	canonical := ListProtocols()
	if len(canonical) < 12 {
		t.Fatalf("expected at least 12 canonical protocols, got %d", len(canonical))
	}
	for _, proto := range canonical {
		if proto.ID == config.RepositoryFormatMavenClassic || proto.ID == config.RepositoryFormatCondaNative || proto.ID == config.RepositoryFormatYUM {
			t.Fatalf("expected alias %q not to appear in canonical ListProtocols()", proto.ID)
		}
	}
}

func TestCustomProtocolRegistrationAndUpdate(t *testing.T) {
	const customID = "test-custom-plugin"
	const customAlias = "test-custom-alias"

	t.Cleanup(func() {
		protocolRegistryMu.Lock()
		delete(protocolRegistry, customID)
		delete(protocolRegistry, customAlias)
		for i, id := range protocolOrder {
			if id == customID {
				protocolOrder = append(protocolOrder[:i], protocolOrder[i+1:]...)
				break
			}
		}
		protocolRegistryMu.Unlock()
	})

	custom := filesBaseProtocol(customID)
	custom.Aliases = []string{customAlias}
	custom.Engine = config.RepositoryEngine{
		ID:           customID,
		Protocol:     customID,
		Aliases:      []string{customAlias},
		Redeployment: true,
		DirectUpload: true,
	}
	RegisterProtocol(custom)

	resolved, ok := LookupProtocol(customAlias)
	if !ok || resolved.Engine.Protocol != customID || !resolved.Engine.DirectUpload {
		t.Fatalf("unexpected resolved custom protocol via alias: %+v (ok=%v)", resolved, ok)
	}

	mounted := false
	updated := UpdateProtocol(customAlias, func(p *Protocol) {
		p.MountAPIRoutes = func(api fiber.Router, _ *core.AppState) {
			mounted = true
			api.Get("/custom-ping", func(c fiber.Ctx) error {
				return c.SendString("pong")
			})
		}
	})
	if !updated {
		t.Fatalf("expected UpdateProtocol via alias to succeed")
	}

	app := fiber.New()
	resolvedUpdated, ok := LookupProtocol(customID)
	if !ok || resolvedUpdated.MountAPIRoutes == nil {
		t.Fatalf("expected MountAPIRoutes to be installed on %q", customID)
	}
	resolvedUpdated.MountAPIRoutes(app.Group("/api"), nil)
	if !mounted {
		t.Fatalf("expected MountAPIRoutes to mount custom plugin route")
	}
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/custom-ping", nil))
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from custom plugin route, got %d", resp.StatusCode)
	}
}
