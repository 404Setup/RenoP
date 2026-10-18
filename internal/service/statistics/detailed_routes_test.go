/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package statistics_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/service/auth"
	"renop/internal/service/statistics"
	"renop/pkg/id"
	"renop/pkg/testutil"
)

func setupDetailedStatisticsTestApp(t *testing.T) (*fiber.App, *core.AppState, map[string]string) {
	t.Helper()
	db, err := database.InitDB(config.DatabaseConfig{
		Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "detailed-stats.db"),
		MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	cfg := config.DefaultConfig()
	cfg.Maven.Repositories = map[string]*config.Repository{
		"releases":   {Name: "releases", Format: config.RepositoryFormatMaven, Visibility: "PUBLIC"},
		"npm-main":   {Name: "npm-main", Format: config.RepositoryFormatNPM, Visibility: "PUBLIC"},
		"containers": {Name: "containers", Format: config.RepositoryFormatDocker, Visibility: "PUBLIC"},
	}

	state := core.NewAppState()
	state.Inner.DB = db
	state.Inner.Config.Store(cfg)

	now := time.Now().UnixMilli()
	sessions := make(map[string]string)
	seedUser := func(name string, perms []string) {
		require.NoError(t, db.SaveToken(&core.AccessToken{Name: name, Permissions: perms}))
		sessToken := "sess-" + name + "-" + id.New()
		sess := &core.Session{
			PublicID: id.New(), Username: name, CreatedAt: now,
		}
		sess.LastActive.Store(now)
		require.NoError(t, db.SaveSession(sess, sessToken))
		require.NoError(t, state.SaveSession(sess, sessToken))
		sessions[name] = sessToken
	}

	seedUser("admin", []string{"admin"})
	seedUser("modrel", []string{"base", "canmoderate:releases"})
	seedUser("owner", []string{"base"})
	seedUser("teammate", []string{"base"})
	seedUser("plain", []string{"base"})

	require.NoError(t, db.CreateSuperTeam(&core.SuperTeam{
		Prefix: "acme", Name: "Acme", CreatedAt: now,
	}, "owner", 5, 5))
	require.NoError(t, db.ForceAddSuperTeamMembers("acme", "owner", []string{"teammate"}, core.SuperTeamRoleWrite, 5, 5, now))
	_, err = db.CreateNPMPackageForTeam("npm-main", "@acme/lib", "owner", "acme", false, now)
	require.NoError(t, err)

	_, err = db.CreateDockerImage("containers", "owner/app", "owner", false, now)
	require.NoError(t, err)
	_, err = db.CreateDockerImage("containers", "other/img", "admin", false, now)
	require.NoError(t, err)

	// Legacy seeded record in releases + active batch writes across repos.
	require.NoError(t, execDetailedSQL(db, `INSERT INTO download_statistics
		(id, user_id, username, repository, format, namespace, package_name, version, download_count, download_bytes, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"legacy-rel-1", "", "guest", "releases", config.RepositoryFormatMaven,
		"com.demo", "com.demo:api", "1.0.0", 6, 6000, now))
	require.NoError(t, db.BatchIncrementDownloadStatistics([]*core.DownloadStatisticDelta{
		{Username: "guest", Repository: "npm-main", Format: config.RepositoryFormatNPM, Namespace: "@acme", Package: "@acme/lib", Version: "2.0.0", Count: 11, Bytes: 11000, UpdatedAt: now},
		{Username: "plain", Repository: "containers", Format: config.RepositoryFormatDocker, Package: "owner/app", Version: "v1", Count: 8, Bytes: 8000, UpdatedAt: now},
		{Username: "guest", Repository: "containers", Format: config.RepositoryFormatDocker, Package: "other/img", Version: "latest", Count: 50, Bytes: 50000, UpdatedAt: now},
	}))

	app := fiber.New()
	app.Use(auth.AuthMiddleware(state))
	statistics.SetupRoutes(app.Group("/api"), state)
	return app, state, sessions
}

func execDetailedSQL(db *database.DB, query string, args ...any) error {
	_, err := db.Exec(query, args...)
	return err
}

func doStatsRequest(t *testing.T, app *fiber.App, urlPath, sessionCookie string, out proto.Message) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, urlPath, nil)
	if sessionCookie != "" {
		req.AddCookie(&http.Cookie{Name: "renop_session", Value: sessionCookie})
	}
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	if out != nil && resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.NoError(t, proto.Unmarshal(body, out))
	}
	return resp.StatusCode
}

func TestDetailedStatisticsRBACAndScopes(t *testing.T) {
	app, _, sessions := setupDetailedStatisticsTestApp(t)

	// Guest rejected with 401.
	assert.Equal(t, http.StatusUnauthorized, doStatsRequest(t, app, "/api/statistics/scopes", "", nil))
	assert.Equal(t, http.StatusUnauthorized, doStatsRequest(t, app, "/api/statistics/report?scope=global", "", nil))

	// Admin can inspect global stats including migrated legacy releases + active packages.
	var adminScopes pb.StatisticsScopesResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/scopes", sessions["admin"], &adminScopes))
	assert.True(t, adminScopes.CanViewGlobal)
	assert.True(t, adminScopes.DefaultHasData)
	assert.Contains(t, adminScopes.Repositories, "releases")

	var adminReport pb.StatisticsReportResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/report?scope=global&range=7d&group_by=package", sessions["admin"], &adminReport))
	assert.Equal(t, int64(75), adminReport.Summary.TotalDownloads)
	assert.Equal(t, int64(1), adminReport.Summary.MigratedLegacyRecords)

	// Repository moderator sees only releases repository and cannot view global or containers.
	var modScopes pb.StatisticsScopesResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/scopes", sessions["modrel"], &modScopes))
	assert.False(t, modScopes.CanViewGlobal)
	assert.Equal(t, []string{"releases"}, modScopes.Repositories)
	assert.Equal(t, http.StatusForbidden, doStatsRequest(t, app, "/api/statistics/report?scope=global", sessions["modrel"], nil))
	assert.Equal(t, http.StatusForbidden, doStatsRequest(t, app, "/api/statistics/report?scope=repository&target=containers", sessions["modrel"], nil))

	var modReport pb.StatisticsReportResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/report?scope=repository&target=releases&group_by=user", sessions["modrel"], &modReport))
	assert.Equal(t, int64(6), modReport.Summary.TotalDownloads)

	// Team member sees team and @acme/lib across all downloaders, blocked from user breakdown or global/repo/unowned pkg.
	var teamScopes pb.StatisticsScopesResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/scopes", sessions["teammate"], &teamScopes))
	assert.False(t, teamScopes.CanViewGlobal)
	require.Len(t, teamScopes.Teams, 1)
	assert.Equal(t, "acme", teamScopes.Teams[0].Prefix)

	var teamReport pb.StatisticsReportResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/report?scope=team&target=acme", sessions["teammate"], &teamReport))
	assert.Equal(t, int64(11), teamReport.Summary.TotalDownloads)
	assert.Equal(t, http.StatusForbidden, doStatsRequest(t, app, "/api/statistics/report?scope=team&target=acme&group_by=user", sessions["teammate"], nil))
	assert.Equal(t, http.StatusForbidden, doStatsRequest(t, app, "/api/statistics/report?scope=package&format=docker&repository=containers&package=other/img", sessions["teammate"], nil))

	// Package owner can view owned package across downloaders and aggregate owned scope, blocked from unowned other/img.
	var ownerReport pb.StatisticsReportResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/report?scope=package&format=docker&repository=containers&package=owner/app", sessions["owner"], &ownerReport))
	assert.Equal(t, int64(8), ownerReport.Summary.TotalDownloads)
	var ownerAll pb.StatisticsReportResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/report?scope=owned", sessions["owner"], &ownerAll))
	assert.Equal(t, int64(19), ownerAll.Summary.TotalDownloads) // 11 (@acme/lib) + 8 (owner/app)

	// Plain user with no packages gets empty owned report and 403 on team/repo/global/other package.
	var plainAll pb.StatisticsReportResponse
	require.Equal(t, http.StatusOK, doStatsRequest(t, app, "/api/statistics/report?scope=owned", sessions["plain"], &plainAll))
	assert.Equal(t, int64(0), plainAll.Summary.TotalDownloads)
	assert.Equal(t, http.StatusForbidden, doStatsRequest(t, app, "/api/statistics/report?scope=team&target=acme", sessions["plain"], nil))
	assert.Equal(t, http.StatusForbidden, doStatsRequest(t, app, "/api/statistics/report?scope=repository&target=releases", sessions["plain"], nil))
}
