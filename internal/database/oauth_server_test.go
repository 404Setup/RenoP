/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/database/drivercheck"
	"renop/pkg/testutil"

	"github.com/stretchr/testify/require"
)

func TestOAuthServerDriverContract(t *testing.T) {
	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "oauth.db"), MaxOpenConns: 2})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	require.NoError(t, drivercheck.CheckOAuthServer(db, "sqlite", time.Now().UnixMilli()))
}

func TestOAuthServerConcurrentExchangeAndRestart(t *testing.T) {
	path := filepath.Join(testutil.TempDir(t), "oauth-atomic.db")
	open := func() *database.DB {
		db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: path, MaxOpenConns: 4})
		require.NoError(t, err)
		return db
	}
	db := open()
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	now := time.Now().UnixMilli()
	owner := "atomic-owner"
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: owner, Permissions: []string{"manager"}, CreatedAt: time.Now().UTC().Format(time.RFC3339)}))
	session := &core.Session{PublicID: "atomic-public", Username: owner, CreatedAt: now}
	session.LastActive.Store(now)
	require.NoError(t, db.SaveSession(session, "atomic-session"))
	metadata := config.OAuthClientMetadata{Name: "Atomic client", WebsiteURL: "https://client.test", PrivacyURL: "https://client.test/privacy", RedirectURIs: []string{"https://client.test/callback"}, Scopes: []string{"profile"}, PublicClient: true}
	application, err := db.CreateOAuthApplication(owner, "atomic-session", "", metadata, now)
	require.NoError(t, err)
	application, err = db.ChangeOAuthApplication(owner, "atomic-session", application.ID, 1, "approve", "", nil, true, now)
	require.NoError(t, err)
	authorization := core.OAuthAuthorization{ClientID: application.ID, Revision: application.Revision, Generation: "generation", RedirectURI: metadata.RedirectURIs[0], Challenge: "challenge", Scopes: metadata.Scopes}
	require.NoError(t, db.CreateOAuthConsent(owner, "atomic-session", drivercheck.OAuthCheckHash("intent"), authorization, now))
	_, err = db.AuthorizeOAuthConsent(owner, "atomic-session", drivercheck.OAuthCheckHash("intent"), drivercheck.OAuthCheckHash("code"), "generation", true, now)
	require.NoError(t, err)
	require.NoError(t, db.Close())
	db = open()
	_, err = db.Exec(`CREATE TRIGGER oauth_fail_token BEFORE INSERT ON oauth_server_records WHEN NEW.kind = 'token' BEGIN SELECT RAISE(ABORT, 'injected token write failure'); END`)
	require.NoError(t, err)
	_, err = db.ExchangeOAuthCode(drivercheck.OAuthCheckHash("code"), application.ID, drivercheck.OAuthCheckHash(""), metadata.RedirectURIs[0], "challenge", drivercheck.OAuthCheckHash("rolled-back-token"), "generation", now)
	require.Error(t, err)
	require.NotErrorIs(t, err, core.ErrOAuthGrant)
	_, err = db.Exec(`DROP TRIGGER oauth_fail_token`)
	require.NoError(t, err)
	results := make(chan error, 2)
	var wait sync.WaitGroup
	for index := range 2 {
		wait.Go(func() {
			_, err := db.ExchangeOAuthCode(drivercheck.OAuthCheckHash("code"), application.ID, drivercheck.OAuthCheckHash(""), metadata.RedirectURIs[0], "challenge", drivercheck.OAuthCheckHash(fmt.Sprintf("token-%d", index)), "generation", now)
			results <- err
		})
	}
	wait.Wait()
	close(results)
	successes, replays := 0, 0
	for err := range results {
		if err == nil {
			successes++
		} else if errors.Is(err, core.ErrOAuthGrant) {
			replays++
		} else {
			t.Fatal(err)
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, replays)
	for index := range 2 {
		_, _, err := db.ResolveOAuthServerIdentity(drivercheck.OAuthCheckHash(fmt.Sprintf("token-%d", index)), "generation", now)
		require.ErrorIs(t, err, core.ErrOAuthGrant)
	}
	require.NoError(t, db.CreateOAuthConsent(owner, "atomic-session", drivercheck.OAuthCheckHash("expiring-intent"), authorization, now))
	_, err = db.AuthorizeOAuthConsent(owner, "atomic-session", drivercheck.OAuthCheckHash("expiring-intent"), drivercheck.OAuthCheckHash("expiring-code"), "generation", true, now+int64((5*time.Minute)/time.Millisecond))
	require.ErrorIs(t, err, core.ErrOAuthGrant)
	require.NoError(t, db.CreateOAuthConsent(owner, "atomic-session", drivercheck.OAuthCheckHash("lifetime-intent"), authorization, now))
	_, err = db.AuthorizeOAuthConsent(owner, "atomic-session", drivercheck.OAuthCheckHash("lifetime-intent"), drivercheck.OAuthCheckHash("lifetime-code"), "generation", true, now)
	require.NoError(t, err)
	_, err = db.ExchangeOAuthCode(drivercheck.OAuthCheckHash("lifetime-code"), application.ID, drivercheck.OAuthCheckHash(""), metadata.RedirectURIs[0], "challenge", drivercheck.OAuthCheckHash("lifetime-token"), "generation", now+int64((2*time.Minute)/time.Millisecond))
	require.ErrorIs(t, err, core.ErrOAuthGrant)
	_, err = db.ExchangeOAuthCode(drivercheck.OAuthCheckHash("lifetime-code"), application.ID, drivercheck.OAuthCheckHash(""), metadata.RedirectURIs[0], "challenge", drivercheck.OAuthCheckHash("lifetime-token"), "generation", now)
	require.NoError(t, err)
	_, _, err = db.ResolveOAuthServerIdentity(drivercheck.OAuthCheckHash("lifetime-token"), "generation", now+int64((15*time.Minute)/time.Millisecond))
	require.ErrorIs(t, err, core.ErrOAuthGrant)
	for range 31 {
		_, err := db.CreateOAuthApplication(owner, "atomic-session", "", metadata, now)
		require.NoError(t, err)
	}
	_, err = db.CreateOAuthApplication(owner, "atomic-session", "", metadata, now)
	require.ErrorIs(t, err, core.ErrOAuthLimit)
	_, err = db.Exec(`UPDATE oauth_server_records SET payload = ? WHERE record_id = ?`, "invalid-json", "app:"+application.ID)
	require.NoError(t, err)
	err = db.AuthenticateOAuthClient(application.ID, drivercheck.OAuthCheckHash(""))
	require.Error(t, err)
	require.NotErrorIs(t, err, core.ErrOAuthGrant)
}
