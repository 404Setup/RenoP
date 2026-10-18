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
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/security"
	"renop/pkg/id"
)

type countedSessionDatabase struct {
	*database.DB
	renewals atomic.Int64
}

func (db *countedSessionDatabase) UpdateSessionLastActive(token string, lastActive int64) error {
	db.renewals.Add(1)
	return db.DB.UpdateSessionLastActive(token, lastActive)
}

func TestConcurrentSessionRenewalPersistsOnceAndDoesNotRegress(t *testing.T) {
	state, db := securityTestState(t)
	counted := &countedSessionDatabase{DB: db}
	state.Inner.DB = counted
	previous := time.Now().UnixMilli() - core.SessionRenewalIntervalMillis - 1
	session := &core.Session{Username: "alice", PublicID: id.New()}
	session.LastActive.Store(previous)
	require.NoError(t, state.SaveSession(session, "parallel-renewal"))
	var workers sync.WaitGroup
	results := make(chan string, 128)
	for range 128 {
		workers.Go(func() { results <- ValidateAndRenewSession(state, "parallel-renewal") })
	}
	workers.Wait()
	close(results)
	for username := range results {
		require.Equal(t, "alice", username)
	}
	require.Equal(t, int64(1), counted.renewals.Load())
	current := session.LastActive.Load()
	require.Greater(t, current, previous)
	require.NoError(t, db.UpdateSessionLastActive("parallel-renewal", previous))
	var persisted int64
	require.NoError(t, db.QueryRow(`SELECT last_active FROM sessions WHERE session_token = ?`, "parallel-renewal").Scan(&persisted))
	require.Equal(t, current, persisted)
	require.Equal(t, current, session.LastActive.Load())
}

func TestSessionRenewalFailureDoesNotExtendActivity(t *testing.T) {
	state, db := securityTestState(t)
	previous := time.Now().UnixMilli() - core.SessionRenewalIntervalMillis - 1
	session := &core.Session{Username: "alice", PublicID: id.New()}
	session.LastActive.Store(previous)
	require.NoError(t, state.SaveSession(session, "failed-renewal"))
	require.NoError(t, db.Close())
	require.Empty(t, ValidateAndRenewSession(state, "failed-renewal"))
	require.Equal(t, previous, session.LastActive.Load())
}

func TestConcurrentAuthenticationKeepsTokenPoliciesAndSessionBindings(t *testing.T) {
	state, db := securityTestState(t)
	configuration := state.Inner.Config.Load().DeepCopy()
	configuration.Server.TrustedProxies, configuration.Server.CdnIPHeader = []string{"0.0.0.0/0"}, "X-Forwarded-For"
	configuration.Server.ParseTrustedProxies()
	configuration.Maven.Repositories = map[string]*config.Repository{"files": {Name: "files", Format: config.RepositoryFormatFiles, Visibility: "PUBLIC"}}
	state.Inner.Config.Store(configuration)
	secret, err := core.GenerateAPITokenSecret()
	require.NoError(t, err)
	apiToken := &core.APIToken{ID: id.New(), Name: "parallel", Scopes: []string{core.APITokenScopeRepositoryRead},
		CreatedAt: time.Now().UnixMilli(), IPPolicy: &security.IPPolicy{Enabled: true, Rules: []security.Rule{{Kind: "cidr", Value: "192.0.2.0/24"}}}}
	require.NoError(t, db.CreateAPIToken("alice", apiToken, core.HashAPITokenSecret(secret)))
	session := &core.Session{Username: "alice", PublicID: id.New(), IP: "192.0.2.1", UserAgent: "parallel-browser"}
	session.LastActive.Store(time.Now().UnixMilli())
	require.NoError(t, state.SaveSession(session, "parallel-session"))
	app := fiber.New()
	app.Use(AuthMiddleware(state))
	app.Get("/files/test", func(context fiber.Ctx) error { return context.SendStatus(http.StatusNoContent) })
	request := func(kind int) error {
		probe := httptest.NewRequest(http.MethodGet, "/files/test", nil)
		probe.Header.Set("X-Forwarded-For", "192.0.2.1")
		probe.Header.Set("User-Agent", "parallel-browser")
		probe.Header.Set("X-Renop-Display-Language", "en-US")
		probe.Header.Set("X-Renop-Languages", "en-US,fr")
		if kind == 0 {
			probe.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "parallel-session"})
		} else if kind == 1 {
			probe.Header.Set(fiber.HeaderAuthorization, "Bearer "+secret)
		} else {
			probe.SetBasicAuth("alice", secret)
		}
		if kind == 3 {
			probe.Header.Set("X-Forwarded-For", "198.51.100.1")
		}
		response, err := app.Test(probe, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			return err
		}
		defer response.Body.Close()
		expected := http.StatusNoContent
		if kind == 3 {
			expected = http.StatusForbidden
		}
		if response.StatusCode != expected {
			return fmt.Errorf("authentication kind %d returned %d, expected %d", kind, response.StatusCode, expected)
		}
		return nil
	}
	require.NoError(t, request(0))
	var workers sync.WaitGroup
	errors := make(chan error, 128)
	for index := range 128 {
		workers.Go(func() {
			if err := request(index % 4); err != nil {
				errors <- err
			}
		})
	}
	workers.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	require.NotNil(t, state.GetSession("parallel-session"))
	var environment string
	require.NoError(t, db.QueryRow(`SELECT environment FROM sessions WHERE session_token = ?`, "parallel-session").Scan(&environment))
	require.Len(t, environment, 64)
}
