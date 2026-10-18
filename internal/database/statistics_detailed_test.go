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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
)

func TestDetailedStatisticsSeamlessLegacyMigrationNoDoubleCount(t *testing.T) {
	db := newMavenDB(t)
	now := time.Now().UTC().Truncate(time.Hour)
	nowMs := now.UnixMilli()
	threeDaysAgoMs := now.Add(-72 * time.Hour).UnixMilli()

	// Seed legacy download_statistics directly as if upgraded from an older installation.
	_, err := db.Exec(`INSERT INTO download_statistics
		(id, user_id, username, repository, format, namespace, package_name, version, download_count, download_bytes, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"legacy-row-1", "u-alice", "alice", "releases", config.RepositoryFormatMaven,
		"com.example", "com.example:sdk", "1.0.0", 7, 7000, threeDaysAgoMs)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO download_statistics
		(id, user_id, username, repository, format, namespace, package_name, version, download_count, download_bytes, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"legacy-row-2", "u-bob", "bob", "npm-main", config.RepositoryFormatNPM,
		"@acme", "@acme/cli", "2.1.0", 5, 2500, nowMs)
	require.NoError(t, err)

	// First batch write triggers seamless migration once before inserting new events.
	require.NoError(t, db.BatchIncrementDownloadStatistics([]*core.DownloadStatisticDelta{
		{
			Username:   "alice",
			Repository: "releases",
			Format:     config.RepositoryFormatMaven,
			Namespace:  "com.example",
			Package:    "com.example:sdk",
			Version:    "1.0.0",
			Count:      3,
			Bytes:      3000,
			UpdatedAt:  nowMs,
		},
	}))

	// Second query must not re-migrate legacy rows.
	report, err := db.QueryDetailedStatisticsReport(core.StatisticsReportQuery{
		Scope:           core.StatisticsScopeKindGlobal,
		Range:           "7d",
		GroupBy:         "package",
		Limit:           25,
		AllRepositories: true,
		Now:             now,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(2), report.Summary.MigratedLegacyRecords)
	assert.Equal(t, int64(15), report.Summary.TotalDownloads)
	assert.Equal(t, int64(12500), report.Summary.TotalBytes)
	assert.Equal(t, int64(15), report.Summary.PeriodDownloads)
	assert.Equal(t, int64(2), report.Summary.UniquePackages)
	assert.Len(t, report.Timeline, 7)

	// Verify 24h range focuses on today's bucket while comparing against yesterday's bucket.
	dayReport, err := db.QueryDetailedStatisticsReport(core.StatisticsReportQuery{
		Scope:           core.StatisticsScopeKindGlobal,
		Range:           "24h",
		GroupBy:         "version",
		Limit:           25,
		AllRepositories: true,
		Now:             now,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(15), dayReport.Summary.TotalDownloads)
	assert.Equal(t, int64(8), dayReport.Summary.PeriodDownloads)
	assert.Equal(t, int64(5500), dayReport.Summary.PeriodBytes)
}

func TestDetailedStatisticsNewWritesDoNotDoubleMigrateLater(t *testing.T) {
	db := newMavenDB(t)
	now := time.Now().UTC()
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "alice", Permissions: []string{"base"}}))

	require.NoError(t, db.BatchIncrementDownloadStatistics([]*core.DownloadStatisticDelta{
		{
			Username:   "alice",
			Repository: "cargo-main",
			Format:     config.RepositoryFormatCargo,
			Package:    "fast-crate",
			Version:    "0.1.0",
			Count:      4,
			Bytes:      1600,
			UpdatedAt:  now.UnixMilli(),
		},
	}))

	report, err := db.QueryDetailedStatisticsReport(core.StatisticsReportQuery{
		Scope:           core.StatisticsScopeKindGlobal,
		Range:           "30d",
		GroupBy:         "package",
		Limit:           25,
		AllRepositories: true,
		Now:             now,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(0), report.Summary.MigratedLegacyRecords)
	assert.Equal(t, int64(4), report.Summary.TotalDownloads)
	assert.Equal(t, int64(1600), report.Summary.TotalBytes)
}

func TestDetailedStatisticsOwnershipTeamsAndBreakdown(t *testing.T) {
	db := newMavenDB(t)
	now := time.Now().UnixMilli()

	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "owneruser", Permissions: []string{"base"}}))
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "teammate", Permissions: []string{"base"}}))
	require.NoError(t, db.SaveToken(&core.AccessToken{Name: "outsider", Permissions: []string{"base"}}))

	require.NoError(t, db.CreateSuperTeam(&core.SuperTeam{
		Prefix: "acme", Name: "Acme Corp", CreatedAt: now,
	}, "owneruser", 5, 5))
	require.NoError(t, db.ForceAddSuperTeamMembers("acme", "owneruser", []string{"teammate"}, core.SuperTeamRoleRead, 5, 5, now))

	_, err := db.CreateNPMPackageForTeam("npm-main", "@acme/sdk", "owneruser", "acme", false, now)
	require.NoError(t, err)
	require.NoError(t, db.CreateMavenDomain(&core.MavenDomain{
		Domain: "io.owner", VerificationType: core.MavenVerificationDNS,
		VerificationHost: "owner.io", VerificationCode: "tok", CreatedAt: now,
	}, "owneruser"))
	require.NoError(t, db.MarkMavenDomainVerified("io.owner", "tok", now, nil))
	require.NoError(t, db.RecordMavenPublication(&core.MavenArtifact{
		Repository: "releases", Domain: "io.owner", GroupID: "io.owner.app", ArtifactID: "core",
		Publisher: "owneruser", LatestVersion: "1.0.0", CreatedAt: now, UpdatedAt: now,
	}, &core.MavenVersion{
		Repository: "releases", GroupID: "io.owner.app", ArtifactID: "core", Version: "1.0.0", CreatedAt: now,
	}))
	_, err = db.CreateDockerImage("containers", "other/private", "outsider", false, now)
	require.NoError(t, err)

	ownerProfile, err := db.GetUserProfile("owneruser")
	require.NoError(t, err)
	teammateProfile, err := db.GetUserProfile("teammate")
	require.NoError(t, err)

	ownerTeams, ownerPkgs, err := db.ListUserOwnedStatisticsScopes(ownerProfile.UserID, "owneruser")
	require.NoError(t, err)
	require.Len(t, ownerTeams, 1)
	assert.Equal(t, "acme", ownerTeams[0].Prefix)
	assert.NotEmpty(t, ownerPkgs)

	teamAllowed, teamPkgs, err := db.ResolveTeamStatisticsPackages(teammateProfile.UserID, "teammate", false, "acme")
	require.NoError(t, err)
	assert.True(t, teamAllowed)
	require.Len(t, teamPkgs, 1)
	assert.Equal(t, "@acme/sdk", teamPkgs[0].PackageName)

	outsiderProfile, err := db.GetUserProfile("outsider")
	require.NoError(t, err)
	outsiderAllowed, _, err := db.ResolveTeamStatisticsPackages(outsiderProfile.UserID, "outsider", false, "acme")
	require.NoError(t, err)
	assert.False(t, outsiderAllowed)

	require.NoError(t, db.BatchIncrementDownloadStatistics([]*core.DownloadStatisticDelta{
		{Username: "guest", Repository: "npm-main", Format: config.RepositoryFormatNPM, Namespace: "@acme", Package: "@acme/sdk", Version: "1.0.0", Count: 10, Bytes: 5000, UpdatedAt: now},
		{Username: "outsider", Repository: "releases", Format: config.RepositoryFormatMaven, Namespace: "io.owner", Package: "io.owner.app:core", Version: "1.0.0", Count: 4, Bytes: 4000, UpdatedAt: now},
		{Username: "guest", Repository: "containers", Format: config.RepositoryFormatDocker, Package: "other/private", Version: "latest", Count: 99, Bytes: 99000, UpdatedAt: now},
	}))

	teamReport, err := db.QueryDetailedStatisticsReport(core.StatisticsReportQuery{
		Scope:              core.StatisticsScopeKindTeam,
		ScopeTarget:        "acme",
		Range:              "7d",
		GroupBy:            "package",
		Limit:              25,
		RestrictedPackages: teamPkgs,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(10), teamReport.Summary.TotalDownloads)
	assert.Equal(t, int64(5000), teamReport.Summary.TotalBytes)
	require.Len(t, teamReport.Items, 1)
	assert.Equal(t, "@acme/sdk", teamReport.Items[0].PackageName)
}
