/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/internal/security"
	"renop/internal/service/mailqueue"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"
)

func securityTestState(t *testing.T) (*core.AppState, *database.DB) {
	t.Helper()
	state := core.NewAppState()
	db := newTestAuthDB(t)
	state.Inner.DB = db
	state.Inner.Config.Store(config.DefaultConfig())
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", Permissions: []string{"base"}}))
	return state, db
}

func TestSessionEnvironmentBindsLegacyAndRevokesChanges(t *testing.T) {
	for _, changed := range []string{"language", "languages", "client", "ip"} {
		t.Run(changed, func(t *testing.T) {
			state, db := securityTestState(t)
			cfg := state.Inner.Config.Load().DeepCopy()
			cfg.Server.TrustedProxies, cfg.Server.CdnIPHeader = []string{"0.0.0.0/0"}, "X-Forwarded-For"
			cfg.Server.ParseTrustedProxies()
			state.Inner.Config.Store(cfg)
			session := &core.Session{Username: "alice", PublicID: id.New(), IP: "192.0.2.1", UserAgent: "browser"}
			session.LastActive.Store(time.Now().UnixMilli())
			require.NoError(t, state.SaveSession(session, "environment-test"))
			app := fiber.New()
			app.Get("/probe", func(c fiber.Ctx) error {
				if err := validateSessionEnvironment(c, state, "environment-test"); err != nil {
					return err
				}
				return c.SendStatus(http.StatusNoContent)
			})
			request := func(change bool) int {
				req := httptest.NewRequest(http.MethodGet, "/probe", nil)
				headers := map[string]string{"X-Renop-Display-Language": "en-US", "X-Renop-Languages": "en-US,fr", "User-Agent": "browser", "X-Forwarded-For": "192.0.2.1"}
				if change {
					key := map[string]string{"language": "X-Renop-Display-Language", "languages": "X-Renop-Languages", "client": "User-Agent", "ip": "X-Forwarded-For"}[changed]
					headers[key] = map[string]string{"language": "fr", "languages": "en-US", "client": "other", "ip": "192.0.2.2"}[changed]
				}
				for key, value := range headers {
					req.Header.Set(key, value)
				}
				response, err := app.Test(req)
				require.NoError(t, err)
				require.NoError(t, response.Body.Close())
				return response.StatusCode
			}
			require.Equal(t, http.StatusNoContent, request(false))
			var environment string
			require.NoError(t, db.QueryRow(`SELECT environment FROM sessions WHERE session_token = ?`, "environment-test").Scan(&environment))
			require.Len(t, environment, 64)
			require.Equal(t, http.StatusNoContent, request(false))
			if changed == "client" {
				require.Equal(t, http.StatusUnauthorized, request(true))
				require.Nil(t, state.GetSession("environment-test"))
			} else {
				require.Equal(t, http.StatusNoContent, request(true))
				require.NotNil(t, state.GetSession("environment-test"))
			}
		})
	}
}

type securityLocationService struct{ response *pb.IPQueryResponse }

func (service securityLocationService) QueryIP(context.Context, string) (*pb.IPQueryResponse, error) {
	return service.response, nil
}

func TestLoginApprovalBlocksUntilSingleUseDecision(t *testing.T) {
	for _, allow := range []bool{true, false} {
		t.Run(map[bool]string{true: "allow", false: "deny"}[allow], func(t *testing.T) {
			state, db := securityTestState(t)
			cfg := state.Inner.Config.Load().DeepCopy()
			cfg.Mail.Enabled, cfg.Mail.PublicURL = true, "https://renop.example"
			require.NoError(t, cfg.Mail.EnsureKey())
			account := mail.Presets()[0].Account
			account.ID, account.From = "primary", "sender@example.com"
			cfg.Mail.Accounts = []mail.Account{account}
			state.Inner.Config.Store(cfg)
			_, err := db.UpdateAccountEmail("alice", "alice@example.com", time.Now().UnixMilli())
			require.NoError(t, err)
			profile, err := db.GetUserProfile("alice")
			require.NoError(t, err)
			location := security.Location{IP: "192.0.2.1", Country: "US", Region: "Illinois", City: "Chicago", ASN: 123}
			now := time.Now().UnixMilli()
			require.NoError(t, db.UpdateLoginSecurity("alice", func(record *security.LoginProfile) error {
				record.Addresses = []security.KnownAddress{{Location: location, Count: 3, LastSeen: now}}
				return nil
			}))
			state.Inner.IPQueryService = securityLocationService{&pb.IPQueryResponse{CountryCode: "DE", City: "Berlin", Proxy: true}}
			app := fiber.New()
			app.Post("/attempt", func(c fiber.Ctx) error {
				_, err := prepareLoginSecurity(c, state, "alice")
				if errors.Is(err, errLoginApprovalRequired) {
					return c.SendStatus(http.StatusForbidden)
				}
				if err != nil {
					return err
				}
				return c.SendStatus(http.StatusNoContent)
			})
			setupLoginSecurityRoutes(app.Group("/api/auth"), state)
			attempt := func() int {
				response, err := app.Test(httptest.NewRequest(http.MethodPost, "/attempt", nil))
				require.NoError(t, err)
				require.NoError(t, response.Body.Close())
				return response.StatusCode
			}
			require.Equal(t, http.StatusForbidden, attempt())
			require.Equal(t, http.StatusForbidden, attempt())
			jobs, total, err := db.ListMailJobs(profile.UserID, "", cfg.Mail.EncryptionKey, 10, 0)
			require.NoError(t, err)
			require.Equal(t, 1, total)
			require.Len(t, jobs, 1)
			job, err := db.GetMailJob(jobs[0].ID, cfg.Mail.EncryptionKey)
			require.NoError(t, err)
			require.Contains(t, job.Message.Text, "#account=alice&challenge=")
			start := strings.Index(job.Message.Text, "challenge=") + len("challenge=")
			challenge := job.Message.Text[start : start+43]
			body, err := proto.Marshal(&pb.LoginApprovalRequest{Account: "alice", Challenge: challenge, Allow: allow})
			require.NoError(t, err)
			decide := func() int {
				request := httptest.NewRequest(http.MethodPost, "/api/auth/login-approval", bytes.NewReader(body))
				request.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
				response, err := app.Test(request)
				require.NoError(t, err)
				require.NoError(t, response.Body.Close())
				return response.StatusCode
			}
			require.Equal(t, http.StatusNoContent, decide())
			require.Equal(t, http.StatusBadRequest, decide())
			if allow {
				require.Equal(t, http.StatusNoContent, attempt())
			} else {
				require.Equal(t, http.StatusForbidden, attempt())
			}
		})
	}
}

func TestAPITokenPolicyAppliesToCachedBearerAndBasic(t *testing.T) {
	state, db := securityTestState(t)
	cfg := state.Inner.Config.Load().DeepCopy()
	cfg.Server.TrustedProxies, cfg.Server.CdnIPHeader = []string{"0.0.0.0/0"}, "X-Forwarded-For"
	cfg.Server.ParseTrustedProxies()
	cfg.Maven.Repositories = map[string]*config.Repository{"files": {Name: "files", Format: config.RepositoryFormatFiles, Visibility: "PUBLIC"}}
	state.Inner.Config.Store(cfg)
	secret, err := core.GenerateAPITokenSecret()
	require.NoError(t, err)
	token := &core.APIToken{ID: id.New(), Name: "restricted", Scopes: []string{core.APITokenScopeRepositoryRead}, CreatedAt: time.Now().UnixMilli(), IPPolicy: &security.IPPolicy{Enabled: true, Rules: []security.Rule{{Kind: "cidr", Value: "192.0.2.0/24"}}}}
	require.NoError(t, db.CreateAPIToken("alice", token, core.HashAPITokenSecret(secret)))
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	app.Get("/files/test", func(c fiber.Ctx) error { return c.SendStatus(http.StatusNoContent) })
	for _, basic := range []bool{false, true} {
		for _, ip := range []string{"192.0.2.1", "198.51.100.1", "192.0.2.2"} {
			request := httptest.NewRequest(http.MethodGet, "/files/test", nil)
			request.Header.Set("X-Forwarded-For", ip)
			if basic {
				request.SetBasicAuth("alice", secret)
			} else {
				request.Header.Set(fiber.HeaderAuthorization, "Bearer "+secret)
			}
			response, err := app.Test(request)
			require.NoError(t, err)
			expected := http.StatusNoContent
			if ip == "198.51.100.1" {
				expected = http.StatusForbidden
			}
			require.Equal(t, expected, response.StatusCode)
			require.NoError(t, response.Body.Close())
		}
	}
}

func TestSecurityEmailQueueRequiresConfiguredState(t *testing.T) {
	state := core.NewAppState()
	state.Inner.DB = newTestAuthDB(t)
	_, err := mailqueue.Enqueue(state, mailqueue.Request{Username: "alice"})
	require.ErrorIs(t, err, core.ErrDatabaseUnavailable)
}

func TestLoginSecurityCoordinatesRemainAdministratorOnly(t *testing.T) {
	state, db := securityTestState(t)
	now := time.Now().UnixMilli()
	require.NoError(t, db.UpdateLoginSecurity("alice", func(profile *security.LoginProfile) error {
		profile.ProxyObserved = true
		profile.Addresses = []security.KnownAddress{{Location: security.Location{IP: "192.0.2.1", Country: "US", Coordinates: true, Latitude: 41.88, Longitude: -87.63}, Count: 3, LastSeen: now}}
		return nil
	}))
	for _, manager := range []bool{false, true} {
		app := fiber.New()
		app.Use(func(c fiber.Ctx) error {
			roles := []string{"base"}
			if manager {
				roles = append(roles, "manager")
			}
			c.Locals("user", &config.User{Username: "alice", Roles: roles})
			c.Locals("current_session_id", "privacy-probe")
			return c.Next()
		})
		setupLoginSecurityRoutes(app.Group("/api/auth"), state)
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/auth/profile/login-security", nil))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, response.StatusCode)
		var status pb.LoginSecurityStatus
		payload, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, proto.Unmarshal(payload, &status))
		require.NoError(t, response.Body.Close())
		require.Len(t, status.Addresses, 1)
		require.Equal(t, manager, status.Addresses[0].Location.Coordinates)
		require.Equal(t, manager, status.ProxyObserved)
		if manager {
			require.Len(t, status.InferredRealLocations, 1)
		} else {
			require.Empty(t, status.InferredRealLocations)
			response, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/auth/profile/login-security?account=bob", nil))
			require.NoError(t, err)
			require.Equal(t, http.StatusForbidden, response.StatusCode)
			require.NoError(t, response.Body.Close())
		}
	}
}

func TestValidateSessionEnvironmentDetectsHeadlessAndSpoofing(t *testing.T) {
	state, _ := securityTestState(t)
	session := &core.Session{Username: "alice", PublicID: id.New(), IP: "192.0.2.1", UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36", OS: "Windows 10"}
	session.LastActive.Store(time.Now().UnixMilli())
	require.NoError(t, state.SaveSession(session, "session-headless-test"))

	app := fiber.New()
	app.Get("/probe", func(c fiber.Ctx) error {
		return validateSessionEnvironment(c, state, "session-headless-test")
	})

	// 1. Headless browser test: should return 403 Forbidden with HEADLESS_BROWSER_RESTRICTED and revoke session
	reqHeadless := httptest.NewRequest(http.MethodGet, "/probe", nil)
	reqHeadless.Header.Set("User-Agent", "Mozilla/5.0 HeadlessChrome/120.0.0.0")
	respHeadless, err := app.Test(reqHeadless)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, respHeadless.StatusCode)
	require.Equal(t, "HEADLESS_BROWSER_RESTRICTED", respHeadless.Header.Get("X-Renop-Error-Code"))
	require.Nil(t, state.GetSession("session-headless-test"))

	// 2. UA spoofing test
	session2 := &core.Session{Username: "alice", PublicID: id.New(), IP: "192.0.2.1", UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"}
	session2.LastActive.Store(time.Now().UnixMilli())
	require.NoError(t, state.SaveSession(session2, "session-spoof-test"))

	app2 := fiber.New()
	app2.Get("/probe", func(c fiber.Ctx) error {
		return validateSessionEnvironment(c, state, "session-spoof-test")
	})

	// Request has Chrome Sec-CH-UA but Firefox User-Agent (spoofed)
	reqSpoof := httptest.NewRequest(http.MethodGet, "/probe", nil)
	reqSpoof.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:120.0) Gecko/20100101 Firefox/120.0")
	reqSpoof.Header.Set("Sec-CH-UA", `"Google Chrome";v="120", "Chromium";v="120"`)
	respSpoof, err := app2.Test(reqSpoof)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, respSpoof.StatusCode)
	require.Equal(t, "UA_SPOOF_DETECTED", respSpoof.Header.Get("X-Renop-Error-Code"))
}
