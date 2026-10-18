/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package statistics

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/auth"
)

func requireStatisticsAPIToken(c fiber.Ctx, scope string) error {
	if !auth.CurrentCredentialIsAPIToken(c) {
		c.Set(fiber.HeaderWWWAuthenticate, `Bearer realm="RenoP statistics"`)
		return c.Status(fiber.StatusUnauthorized).SendString("An API token is required for statistics queries")
	}
	if !auth.CurrentCredentialHasScope(c, scope) {
		return c.Status(fiber.StatusForbidden).SendString("API token scope is insufficient")
	}
	return nil
}

func statisticsQuery(c fiber.Ctx, groupDefault string) (core.DownloadStatisticsQuery, error) {
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return core.DownloadStatisticsQuery{}, fiber.ErrBadRequest
	}
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil || offset < 0 || offset > core.MaxDownloadStatisticsOffset {
		return core.DownloadStatisticsQuery{}, fiber.ErrBadRequest
	}
	query := core.DownloadStatisticsQuery{
		Repository: strings.ToLower(strings.TrimSpace(c.Query("repository"))),
		Format:     strings.ToLower(strings.TrimSpace(c.Query("format"))),
		Namespace:  strings.ToLower(strings.TrimSpace(c.Query("namespace"))),
		Package:    strings.TrimSpace(c.Query("package")),
		Version:    strings.TrimSpace(c.Query("version")),
		GroupBy:    strings.ToLower(strings.TrimSpace(c.Query("group_by", groupDefault))),
		Limit:      limit, Offset: offset,
	}
	for _, filter := range []struct {
		value   string
		maximum int
	}{
		{value: query.Repository, maximum: 64},
		{value: query.Format, maximum: 32},
		{value: query.Namespace, maximum: 253},
		{value: query.Package, maximum: 512},
		{value: query.Version, maximum: 255},
	} {
		if len(filter.value) > filter.maximum {
			return core.DownloadStatisticsQuery{}, fiber.ErrBadRequest
		}
	}
	allowedGroup := query.GroupBy == "user" || query.GroupBy == "repository" || query.GroupBy == "namespace" ||
		query.GroupBy == "package" || query.GroupBy == "version"
	if !allowedGroup {
		return core.DownloadStatisticsQuery{}, fiber.ErrBadRequest
	}
	if query.Format != "" && !config.IsSupportedRepositoryFormat(query.Format) {
		return core.DownloadStatisticsQuery{}, fiber.ErrBadRequest
	}
	return query, nil
}

func flushStatistics(state *core.AppState) error {
	if state.IsDemo() {
		return nil
	}
	counter := GetCounter(state)
	if counter == nil {
		return core.ErrDatabaseUnavailable
	}
	return counter.Flush()
}

func writeStatisticsPage(c fiber.Ctx, state *core.AppState, query core.DownloadStatisticsQuery) error {
	if err := flushStatistics(state); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Download statistics are temporarily unavailable")
	}
	page, err := state.GetDB().QueryDownloadStatistics(query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to query download statistics")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromDownloadStatisticsPage(page))
}

func currentUserStatistics(c fiber.Ctx, state *core.AppState) error {
	if err := requireStatisticsAPIToken(c, core.APITokenScopeStatisticsRead); err != nil {
		return err
	}
	user := auth.GetUser(c)
	if user == nil || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	profile, err := state.GetDB().GetUserProfile(user.Username)
	if err != nil || profile == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("User profile is unavailable")
	}
	query, err := statisticsQuery(c, "repository")
	if err != nil || query.GroupBy == "user" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics query")
	}
	query.UserID = profile.UserID
	return writeStatisticsPage(c, state, query)
}

func userStatistics(c fiber.Ctx, state *core.AppState) error {
	if err := requireStatisticsAPIToken(c, core.APITokenScopeStatisticsRead); err != nil {
		return err
	}
	requested := strings.ToLower(strings.TrimSpace(c.Params("username")))
	current := auth.GetUser(c)
	if requested == "" || current == nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics user")
	}
	if !strings.EqualFold(requested, current.Username) &&
		(!current.IsManager() || !auth.CurrentCredentialHasScope(c, core.APITokenScopeAdminStatistics)) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	profile, err := state.GetDB().GetUserProfile(requested)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("User profile is unavailable")
	}
	if profile == nil {
		return c.Status(fiber.StatusNotFound).SendString("User not found")
	}
	query, err := statisticsQuery(c, "repository")
	if err != nil || query.GroupBy == "user" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics query")
	}
	query.UserID = profile.UserID
	return writeStatisticsPage(c, state, query)
}

func systemStatistics(c fiber.Ctx, state *core.AppState) error {
	if err := requireStatisticsAPIToken(c, core.APITokenScopeAdminStatistics); err != nil {
		return err
	}
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() || !auth.CurrentCredentialHasScope(c, core.APITokenScopeAdminStatistics) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	query, err := statisticsQuery(c, "repository")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics query")
	}
	requestedUser := strings.ToLower(strings.TrimSpace(c.Query("username")))
	if requestedUser != "" {
		if len(requestedUser) > 255 {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics user")
		}
		profile, profileErr := state.GetDB().GetUserProfile(requestedUser)
		if profileErr != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("User profile is unavailable")
		}
		if profile == nil {
			return c.Status(fiber.StatusNotFound).SendString("User not found")
		}
		query.UserID = profile.UserID
	}
	return writeStatisticsPage(c, state, query)
}

func configuredRepositoryNames(state *core.AppState) []string {
	if state == nil || state.Inner == nil {
		return nil
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil || len(cfg.Maven.Repositories) == 0 {
		return nil
	}
	out := make([]string, 0, len(cfg.Maven.Repositories))
	for name := range cfg.Maven.Repositories {
		if norm := strings.ToLower(strings.TrimSpace(name)); norm != "" {
			out = append(out, norm)
		}
	}
	sort.Strings(out)
	return out
}

func uniqueSortedStrings(items ...[]string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0)
	for _, list := range items {
		for _, item := range list {
			norm := strings.ToLower(strings.TrimSpace(item))
			if norm == "" {
				continue
			}
			if _, ok := seen[norm]; ok {
				continue
			}
			seen[norm] = struct{}{}
			out = append(out, norm)
		}
	}
	sort.Strings(out)
	return out
}

func resolveRequesterUserID(state *core.AppState, username string) string {
	db := state.GetDB()
	if db == nil {
		return ""
	}
	profile, err := db.GetUserProfile(username)
	if err != nil || profile == nil {
		return ""
	}
	return profile.UserID
}

func accessibleStatisticsRepositories(state *core.AppState, user *config.User) ([]string, bool) {
	isManager := user.IsManager()
	modAll, modRepos := user.ModerationScope()
	if isManager || modAll {
		known, _ := state.GetDB().ListKnownStatisticsRepositories()
		return uniqueSortedStrings(configuredRepositoryNames(state), known), true
	}
	return uniqueSortedStrings(modRepos), false
}

func packageScopeMatches(owned *core.StatisticsScopePackage, format, repo, namespace, pkg string) bool {
	if owned == nil {
		return false
	}
	if format != "" && owned.Format != format {
		return false
	}
	if owned.Repository != "" && repo != "" && owned.Repository != repo {
		return false
	}
	if owned.Repository != "" && repo == "" {
		return false
	}
	if owned.PackageName == "" {
		return namespace != "" && strings.EqualFold(owned.Namespace, namespace)
	}
	if namespace != "" && owned.Namespace != "" && !strings.EqualFold(owned.Namespace, namespace) {
		return false
	}
	if pkg == "" {
		return false
	}
	if owned.Format == config.RepositoryFormatCargo {
		return strings.ReplaceAll(strings.ToLower(owned.PackageName), "_", "-") ==
			strings.ReplaceAll(strings.ToLower(pkg), "_", "-")
	}
	return owned.PackageName == pkg
}

func detailedStatisticsScopes(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	if err := flushStatistics(state); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Download statistics are temporarily unavailable")
	}

	userID := resolveRequesterUserID(state, user.Username)
	repos, allRepos := accessibleStatisticsRepositories(state, user)
	teams, packages, err := db.ListUserOwnedStatisticsScopes(userID, user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load analytics scopes")
	}
	hasData, err := db.ResolveStatisticsDefaultHasData(allRepos, repos, packages)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to inspect analytics availability")
	}

	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromStatisticsScopes(&core.StatisticsScopesResponse{
		CanViewGlobal:  user.IsManager(),
		Repositories:   repos,
		Teams:          teams,
		Packages:       packages,
		DefaultHasData: hasData,
	}))
}

func detailedStatisticsReport(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	if err := flushStatistics(state); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Download statistics are temporarily unavailable")
	}

	userID := resolveRequesterUserID(state, user.Username)
	repos, allRepos := accessibleStatisticsRepositories(state, user)

	scope := strings.ToLower(strings.TrimSpace(c.Query("scope")))
	target := strings.TrimSpace(c.Query("target"))
	repoFilter := strings.ToLower(strings.TrimSpace(c.Query("repository")))
	formatFilter := strings.ToLower(strings.TrimSpace(c.Query("format")))
	namespaceFilter := strings.TrimSpace(c.Query("namespace"))
	packageFilter := strings.TrimSpace(c.Query("package"))
	if packageFilter == "" {
		packageFilter = strings.TrimSpace(c.Query("package_name"))
	}
	versionFilter := strings.TrimSpace(c.Query("version"))
	searchFilter := strings.TrimSpace(c.Query("search"))
	rangeVal := strings.ToLower(strings.TrimSpace(c.Query("range", "7d")))
	groupBy := strings.ToLower(strings.TrimSpace(c.Query("group_by", "package")))

	limit, err := strconv.Atoi(c.Query("limit", "25"))
	if err != nil || limit < 1 || limit > 100 {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics limit")
	}
	offsetStr := strings.TrimSpace(c.Query("offset"))
	cursor := strings.TrimSpace(c.Query("cursor"))
	offset := -1
	if offsetStr != "" {
		parsed, parseErr := strconv.Atoi(offsetStr)
		if parseErr != nil || parsed < 0 || parsed > core.MaxDownloadStatisticsOffset {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics offset")
		}
		offset = parsed
	} else if cursor == "" {
		offset = 0
	}

	switch groupBy {
	case "package", "version", "repository", "format", "namespace", "user":
	default:
		return c.Status(fiber.StatusBadRequest).SendString("Invalid group_by value")
	}
	if formatFilter != "" && !config.IsSupportedRepositoryFormat(formatFilter) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid format filter")
	}
	for _, item := range []struct {
		v   string
		max int
	}{
		{target, 255}, {repoFilter, 64}, {namespaceFilter, 253}, {packageFilter, 512}, {versionFilter, 255}, {searchFilter, 255},
	} {
		if len(item.v) > item.max {
			return c.Status(fiber.StatusBadRequest).SendString("Statistics filter exceeds maximum length")
		}
	}

	if scope == "" || scope == "auto" {
		switch {
		case user.IsManager():
			scope = core.StatisticsScopeKindGlobal
		case allRepos || len(repos) > 0:
			scope = core.StatisticsScopeKindRepository
			if len(repos) == 1 {
				target = repos[0]
			}
		default:
			teams, _, _ := db.ListUserOwnedStatisticsScopes(userID, user.Username)
			if len(teams) > 0 {
				scope = core.StatisticsScopeKindTeam
				target = teams[0].Prefix
			} else {
				scope = core.StatisticsScopeKindOwned
			}
		}
	}

	query := core.StatisticsReportQuery{
		Scope:       scope,
		ScopeTarget: target,
		Range:       rangeVal,
		GroupBy:     groupBy,
		Repository:  repoFilter,
		Format:      formatFilter,
		Namespace:   namespaceFilter,
		Package:     packageFilter,
		Version:     versionFilter,
		Search:      searchFilter,
		Cursor:      cursor,
		Limit:       limit,
		Offset:      offset,
	}

	switch scope {
	case core.StatisticsScopeKindGlobal:
		if !user.IsManager() {
			return c.Status(fiber.StatusForbidden).SendString("Forbidden")
		}
		if auth.CurrentCredentialIsAPIToken(c) && !auth.CurrentCredentialHasScope(c, core.APITokenScopeAdminStatistics) {
			return c.Status(fiber.StatusForbidden).SendString("API token scope is insufficient")
		}
		query.AllRepositories = true
	case core.StatisticsScopeKindRepository:
		repoTarget := strings.ToLower(target)
		if repoTarget == "" {
			repoTarget = repoFilter
		}
		if repoTarget != "" {
			if !user.CheckModeratePermission(repoTarget) {
				return c.Status(fiber.StatusForbidden).SendString("Forbidden")
			}
			query.ScopeTarget = repoTarget
			query.AllowedRepos = []string{repoTarget}
		} else {
			if !allRepos && len(repos) == 0 {
				return c.Status(fiber.StatusForbidden).SendString("Forbidden")
			}
			if allRepos {
				query.AllRepositories = true
			} else {
				query.AllowedRepos = repos
			}
		}
	case core.StatisticsScopeKindTeam:
		if groupBy == "user" {
			return c.Status(fiber.StatusForbidden).SendString("User breakdown requires repository moderator or manager access")
		}
		if target == "" {
			return c.Status(fiber.StatusBadRequest).SendString("Team prefix target is required")
		}
		allowed, teamPkgs, teamErr := db.ResolveTeamStatisticsPackages(userID, user.Username, user.IsManager(), target)
		if teamErr != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to resolve team analytics scope")
		}
		if !allowed {
			return c.Status(fiber.StatusForbidden).SendString("Forbidden")
		}
		query.RestrictedPackages = teamPkgs
	case core.StatisticsScopeKindPackage:
		if groupBy == "user" {
			return c.Status(fiber.StatusForbidden).SendString("User breakdown requires repository moderator or manager access")
		}
		if packageFilter == "" && !(formatFilter == config.RepositoryFormatMaven && namespaceFilter != "") {
			return c.Status(fiber.StatusBadRequest).SendString("Package identifier is required")
		}
		canModRepo := user.IsManager() || (repoFilter != "" && user.CheckModeratePermission(repoFilter))
		if canModRepo {
			query.AllRepositories = true
			if formatFilter != "" {
				query.Format = formatFilter
			}
		} else {
			_, ownedPkgs, scopeErr := db.ListUserOwnedStatisticsScopes(userID, user.Username)
			if scopeErr != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Failed to verify package ownership")
			}
			var matched []*core.StatisticsScopePackage
			for _, p := range ownedPkgs {
				if packageScopeMatches(p, formatFilter, repoFilter, namespaceFilter, packageFilter) {
					matched = append(matched, p)
				}
			}
			if len(matched) == 0 {
				return c.Status(fiber.StatusForbidden).SendString("Forbidden")
			}
			for _, m := range matched {
				if len(m.MatchPaths) > 0 {
					query.Package = ""
					break
				}
			}
			query.RestrictedPackages = matched
		}
		if query.ScopeTarget == "" {
			query.ScopeTarget = packageFilter
			if query.ScopeTarget == "" {
				query.ScopeTarget = namespaceFilter
			}
		}
	case core.StatisticsScopeKindOwned:
		if groupBy == "user" {
			return c.Status(fiber.StatusForbidden).SendString("User breakdown requires repository moderator or manager access")
		}
		_, ownedPkgs, scopeErr := db.ListUserOwnedStatisticsScopes(userID, user.Username)
		if scopeErr != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to resolve user package scopes")
		}
		query.RestrictedPackages = ownedPkgs
	default:
		return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics scope")
	}

	report, err := db.QueryDetailedStatisticsReport(query)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "bounds") {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid statistics query")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to query detailed statistics")
	}

	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromStatisticsReport(report))
}

// SetupRoutes registers API-token-only download-statistics and detailed analytics query routes.
func SetupRoutes(router fiber.Router, state *core.AppState) {
	router.Get("/statistics", func(c fiber.Ctx) error { return currentUserStatistics(c, state) })
	router.Get("/statistics/users/:username", func(c fiber.Ctx) error { return userStatistics(c, state) })
	router.Get("/statistics/system", func(c fiber.Ctx) error { return systemStatistics(c, state) })
	router.Get("/statistics/scopes", func(c fiber.Ctx) error { return detailedStatisticsScopes(c, state) })
	router.Get("/statistics/report", func(c fiber.Ctx) error { return detailedStatisticsReport(c, state) })
}
