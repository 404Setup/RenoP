/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/status"
	"renop/internal/service/token"
	"renop/pkg/id"
)

func setupAdminPermissionTestRouter(t *testing.T) (*fiber.App, *core.AppState, string, string, string) {
	t.Helper()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	configPath := filepath.Join(dir, "config.yaml")
	cfg := config.DefaultConfig()
	cfg.Database.Dsn = dbPath
	cfg.StoragePath = filepath.Join(dir, "storage")
	cfg.JavadocExtractPath = filepath.Join(dir, "javadocs")
	data, err := yaml.Marshal(cfg)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(configPath, data, 0600))

	t.Setenv("RENOP_CONFIG", configPath)
	t.Setenv("RENOP_REPOSITORIES", filepath.Join(dir, "repos.yaml"))
	t.Setenv("RENOP_INDEX", filepath.Join(dir, "index.json"))

	state, _ := Initialize()
	require.NotNil(t, state)
	db, ok := state.GetDB().(*database.DB)
	require.True(t, ok)
	t.Cleanup(func() {
		status.InitDebugMode(false)
		_ = db.Close()
	})

	status.InitDebugMode(true)

	now := time.Now().UnixMilli()
	createAccount := func(username string, roles []string) string {
		tok := &core.AccessToken{
			Identifier:  core.AccessTokenIdentifier{Type: core.Persistent, Value: 1},
			Name:        username,
			Permissions: roles,
			CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		}
		require.NoError(t, db.CreateToken(tok, username, now))

		sessToken := "sess-" + username + "-" + id.New()
		sess := &core.Session{
			PublicID:  id.New(),
			Username:  username,
			IP:        "127.0.0.1",
			UserAgent: "PermissionTestBrowser/1.0",
			CreatedAt: now,
		}
		sess.LastActive.Store(now)
		require.NoError(t, state.SaveSession(sess, sessToken))
		return sessToken
	}

	normalSess := createAccount("normaluser", []string{"base"})
	moderatorSess := createAccount("moduser", []string{"base", "canmoderate:releases"})
	adminSess := createAccount("adminuser", []string{"admin"})
	state.Inner.TokensCount.Store(3)

	opChan := make(chan token.TokenOp, 32)
	app := newHTTPApp(state, state.Inner.Config.Load())
	registerRoutes(app, state, state.Inner.Config.Load(), opChan)

	return app, state, normalSess, moderatorSess, adminSess
}

func TestAdminAPIPermissions(t *testing.T) {
	app, _, normalSess, moderatorSess, adminSess := setupAdminPermissionTestRouter(t)

	type adminEndpoint struct {
		method         string
		path           string
		verifyAdminGET bool
	}

	endpoints := []adminEndpoint{
		// Status & debug
		{http.MethodGet, "/api/status/snapshots", true},
		{http.MethodGet, "/api/status/network", true},
		{http.MethodGet, "/api/status/storage", true},
		{http.MethodPost, "/api/status/storage/cleanup", false},
		{http.MethodGet, "/api/status/database", true},
		{http.MethodPost, "/api/status/database/cleanup", false},
		{http.MethodGet, "/api/status/cache", true},
		{http.MethodPost, "/api/status/cache/cleanup", false},
		{http.MethodGet, "/api/debug/memory/heap", false},
		{http.MethodGet, "/api/debug/memory/allocs", false},
		{http.MethodGet, "/api/debug/memory/goroutine", false},
		{http.MethodGet, "/api/debug/memory/runtime", true},

		// Updater
		{http.MethodGet, "/api/updater/status", true},
		{http.MethodPost, "/api/updater/check", false},
		{http.MethodPost, "/api/updater/install", false},
		{http.MethodPost, "/api/updater/upload", false},
		{http.MethodPost, "/api/updater/restart", false},

		// IP query & settings
		{http.MethodGet, "/api/ip-query/1.1.1.1", false},
		{http.MethodGet, "/api/settings/ip-database", true},
		{http.MethodPut, "/api/settings/ip-database", false},
		{http.MethodPost, "/api/settings/ip-database/mmdb", false},

		// Traffic admin endpoints
		{http.MethodGet, "/api/traffic-quota/logs", true},
		{http.MethodGet, "/api/traffic-quota/cards?all=true", true},
		{http.MethodPost, "/api/traffic-quota/cards", false},
		{http.MethodDelete, "/api/traffic-quota/cards/card-1", false},
		{http.MethodPost, "/api/traffic-quota/cards/card-1/regenerate-key", false},
		{http.MethodPost, "/api/traffic-quota/cards/card-1/assign", false},
		{http.MethodPut, "/api/traffic-quota/users/normaluser", false},
		{http.MethodGet, "/api/traffic-quota/ips/127.0.0.1", true},

		// Audit admin endpoints
		{http.MethodGet, "/api/auth/logs", true},
		{http.MethodDelete, "/api/auth/logs", false},
		{http.MethodGet, "/api/auth/users/normaluser/audit-logs", true},
		{http.MethodDelete, "/api/auth/users/normaluser/audit-logs", false},

		// Token / user management endpoints
		{http.MethodGet, "/api/tokens", true},
		{http.MethodGet, "/api/tokens/normaluser", true},
		{http.MethodPut, "/api/tokens/otheruser", false},
		{http.MethodDelete, "/api/tokens/otheruser", false},
		{http.MethodPut, "/api/tokens/normaluser/ban", false},
		{http.MethodGet, "/api/tokens/normaluser/ban", true},
		{http.MethodDelete, "/api/tokens/normaluser/ban", false},
		{http.MethodGet, "/api/tokens/normaluser/retention", true},
		{http.MethodDelete, "/api/tokens/normaluser/retention/email", false},
		{http.MethodDelete, "/api/tokens/normaluser/retention/audit", false},
		{http.MethodGet, "/api/tokens/normaluser/sessions", true},
		{http.MethodPost, "/api/tokens/normaluser/sessions/revoke-all", false},
		{http.MethodDelete, "/api/tokens/normaluser/sessions/nonexistent", false},

		// Admin message / notification broadcast endpoints
		{http.MethodGet, "/api/messages/admin/sessions", true},
		{http.MethodGet, "/api/messages/admin/users", true},
		{http.MethodPost, "/api/messages/admin", false},

		// Statistics system / other user endpoints
		{http.MethodGet, "/api/statistics/system", false},
		{http.MethodGet, "/api/statistics/users/adminuser", false},
		{http.MethodGet, "/api/statistics/report?scope=global", true},

		// Quota & SuperTeam cross-user / admin management
		{http.MethodGet, "/api/publication-quota/users/adminuser", true},
		{http.MethodPut, "/api/publication-quota/users/normaluser", false},
		{http.MethodPut, "/api/publication-quota/super-teams/com.example", false},
		{http.MethodGet, "/api/super-teams/users/adminuser/limits", true},
		{http.MethodPut, "/api/super-teams/users/normaluser/limits", false},

		// System Settings
		{http.MethodGet, "/api/settings/captcha", true},
		{http.MethodPut, "/api/settings/captcha", false},
		{http.MethodGet, "/api/settings/legal", true},
		{http.MethodPut, "/api/settings/legal", false},
		{http.MethodGet, "/api/settings/maven-domains", true},
		{http.MethodPut, "/api/settings/maven-domains", false},
		{http.MethodGet, "/api/settings/registration", true},
		{http.MethodPut, "/api/settings/registration", false},
		{http.MethodGet, "/api/settings/mail", true},
		{http.MethodPut, "/api/settings/mail", false},
		{http.MethodGet, "/api/settings/mail/presets", true},
		{http.MethodPost, "/api/settings/mail/test", false},
		{http.MethodGet, "/api/settings/mail/accounts/acc1", true},
		{http.MethodGet, "/api/settings/mail/jobs", true},
		{http.MethodGet, "/api/settings/mail/templates/register", true},
		{http.MethodGet, "/api/settings/cache", true},
		{http.MethodPut, "/api/settings/cache", false},
		{http.MethodPost, "/api/settings/cache/test", false},
		{http.MethodGet, "/api/settings/github-oauth", true},
		{http.MethodPut, "/api/settings/github-oauth", false},
		{http.MethodGet, "/api/settings/oauth-providers", true},
		{http.MethodPut, "/api/settings/oauth-providers", false},
		{http.MethodGet, "/api/settings/oauth-server", true},
		{http.MethodPut, "/api/settings/oauth-server", false},
		{http.MethodPost, "/api/settings/oauth-server", false},
		{http.MethodGet, "/api/settings/super-teams", true},
		{http.MethodPut, "/api/settings/super-teams", false},
		{http.MethodGet, "/api/settings/publication-quota", true},
		{http.MethodPut, "/api/settings/publication-quota", false},
		{http.MethodGet, "/api/settings/traffic-limit", true},
		{http.MethodPut, "/api/settings/traffic-limit", false},
		{http.MethodPost, "/api/settings/index/rebuild", false},
		{http.MethodGet, "/api/settings/domains", true},
		{http.MethodGet, "/api/settings/domain/com.example", true},
		{http.MethodPut, "/api/settings/domain/com.example", false},
		{http.MethodGet, "/api/settings/repositories", true},
		{http.MethodGet, "/api/settings/repositories/download-statistics", true},
		{http.MethodGet, "/api/settings/repositories/publication-reviews", true},
		{http.MethodPut, "/api/settings/repositories/releases/publication-review", false},
		{http.MethodPut, "/api/settings/repositories/releases/download-statistics", false},
		{http.MethodDelete, "/api/settings/repositories/releases/download-statistics", false},
		{http.MethodPut, "/api/settings/repositories/releases", false},
		{http.MethodPost, "/api/settings/repositories/releases/migrate/memory", false},
		{http.MethodDelete, "/api/settings/repositories/releases", false},
	}

	doRequest := func(method, path, sessToken string) int {
		var body *bytes.Reader
		if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
			body = bytes.NewReader([]byte{})
		} else {
			body = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, body)
		req.Header.Set("User-Agent", "PermissionTestBrowser/1.0")
		req.Header.Set("Origin", "http://example.com")
		req.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
		if sessToken != "" {
			req.AddCookie(&http.Cookie{Name: "renop_session", Value: sessToken})
		}
		resp, err := app.Test(req)
		require.NoError(t, err, "%s %s", method, path)
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	for _, ep := range endpoints {
		t.Run("guest_"+ep.method+"_"+ep.path, func(t *testing.T) {
			code := doRequest(ep.method, ep.path, "")
			if code != http.StatusUnauthorized && code != http.StatusForbidden {
				t.Fatalf("guest %s %s returned status %d, want 401 or 403", ep.method, ep.path, code)
			}
		})
		t.Run("normaluser_"+ep.method+"_"+ep.path, func(t *testing.T) {
			code := doRequest(ep.method, ep.path, normalSess)
			if code != http.StatusUnauthorized && code != http.StatusForbidden {
				t.Fatalf("normaluser %s %s returned status %d, want 401 or 403", ep.method, ep.path, code)
			}
		})
		t.Run("moderator_"+ep.method+"_"+ep.path, func(t *testing.T) {
			code := doRequest(ep.method, ep.path, moderatorSess)
			if code != http.StatusUnauthorized && code != http.StatusForbidden {
				t.Fatalf("moderator %s %s returned status %d, want 401 or 403", ep.method, ep.path, code)
			}
		})
		if ep.verifyAdminGET {
			t.Run("admin_"+ep.method+"_"+ep.path, func(t *testing.T) {
				code := doRequest(ep.method, ep.path, adminSess)
				if code == http.StatusUnauthorized || code == http.StatusForbidden {
					t.Fatalf("admin %s %s returned unexpected %d", ep.method, ep.path, code)
				}
			})
		}
	}
}
