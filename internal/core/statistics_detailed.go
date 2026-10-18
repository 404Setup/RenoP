/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package core

import "time"

const (
	StatisticsScopeKindGlobal     = "global"
	StatisticsScopeKindRepository = "repository"
	StatisticsScopeKindTeam       = "team"
	StatisticsScopeKindPackage    = "package"
	StatisticsScopeKindOwned      = "owned"
)

// StatisticsScopePackage describes one package or domain accessible for analytics.
type StatisticsScopePackage struct {
	Format      string
	Repository  string
	Namespace   string
	PackageName string
	Role        string
	TeamPrefix  string
	// MatchPaths holds artifact paths for native ecosystems where download_statistics
	// stores the served artifact path instead of the top-level package name.
	MatchPaths []string
}

// StatisticsScopeTeam describes one super team whose analytics a user may inspect.
type StatisticsScopeTeam struct {
	Prefix      string
	DisplayName string
	Role        string
}

// StatisticsScopesResponse lists all analytics scopes available to the current user.
type StatisticsScopesResponse struct {
	CanViewGlobal  bool
	Repositories   []string
	Teams          []*StatisticsScopeTeam
	Packages       []*StatisticsScopePackage
	DefaultHasData bool
}

// StatisticsReportQuery configures an authorized detailed download analytics report.
type StatisticsReportQuery struct {
	Scope             string
	ScopeTarget       string
	Range             string
	GroupBy           string
	Repository        string
	Format            string
	Namespace         string
	Package           string
	Version           string
	Search            string
	Cursor            string
	Limit             int
	Offset            int
	AllRepositories   bool
	AllowedRepos      []string
	RestrictedPackages []*StatisticsScopePackage
	Now               time.Time
}

// StatisticsSummary contains high-level KPI totals for the active scope and window.
type StatisticsSummary struct {
	TotalDownloads        int64
	TotalBytes            int64
	PeriodDownloads       int64
	PeriodBytes           int64
	PrevPeriodDownloads   int64
	PrevPeriodBytes       int64
	UniquePackages        int64
	UniqueUsers           int64
	UniqueRepositories    int64
	UniqueVersions        int64
	MigratedLegacyRecords int64
	LastActivityAt        int64
}

// StatisticsTimePoint is one UTC day bucket inside a statistics timeline.
type StatisticsTimePoint struct {
	DayTS     int64
	Downloads int64
	Bytes     int64
}

// StatisticsBreakdownItem is one grouped breakdown row in a statistics report.
type StatisticsBreakdownItem struct {
	Key            string
	Label          string
	Format         string
	Repository     string
	Namespace      string
	PackageName    string
	Version        string
	Username       string
	Downloads      int64
	Bytes          int64
	VersionsCount  int64
	LastDownloadAt int64
	SharePercent   float64
}

// StatisticsReport holds the full analytics payload for one authorized report query.
type StatisticsReport struct {
	Scope        string
	ScopeTarget  string
	Range        string
	GroupBy      string
	FromTS       int64
	ToTS         int64
	Summary      *StatisticsSummary
	Timeline     []*StatisticsTimePoint
	Formats      []*StatisticsBreakdownItem
	Repositories []*StatisticsBreakdownItem
	Items        []*StatisticsBreakdownItem
	NextCursor   string
	TotalItems   int64
}
