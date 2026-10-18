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
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
)

type apiTokenRequirement struct {
	Scope        string
	Alternatives []string
	Target       string
	DeferTarget  bool
}

func (requirement apiTokenRequirement) allows(scopes []string, targets map[string][]string) bool {
	if requirement.Scope == "" {
		return true
	}
	if requirement.DeferTarget {
		if slices.Contains(scopes, requirement.Scope) {
			return true
		}
		for _, alternative := range requirement.Alternatives {
			if slices.Contains(scopes, alternative) {
				return true
			}
		}
		return false
	}
	if apiTokenAuthorizationAllows(scopes, targets, requirement.Scope, requirement.Target) {
		return true
	}
	for _, alternative := range requirement.Alternatives {
		if apiTokenAuthorizationAllows(scopes, targets, alternative, requirement.Target) {
			return true
		}
	}
	return false
}

func requireAPITokenScope(scope string, alternatives ...string) apiTokenRequirement {
	return apiTokenRequirement{Scope: scope, Alternatives: alternatives}
}

func requireAPITokenTarget(scope, target string, alternatives ...string) apiTokenRequirement {
	return apiTokenRequirement{Scope: scope, Alternatives: alternatives, Target: target}
}

func requireAPITokenDeferredTarget(scope string, alternatives ...string) apiTokenRequirement {
	return apiTokenRequirement{Scope: scope, Alternatives: alternatives, DeferTarget: true}
}

func repositoryTargetFromPath(path string) string {
	path = strings.TrimPrefix(path, "/")
	repository, _, _ := strings.Cut(path, "/")
	return repository
}

func cargoPackageTarget(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 5 && parts[1] == "api" && parts[2] == "v1" && parts[3] == "crates" {
		return parts[0] + "/" + parts[4]
	}
	return ""
}

func packageAPIRepository(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 4 && parts[0] == "api" &&
		(parts[1] == "docker" || parts[1] == "npm") && parts[2] == "repositories" {
		return parts[3]
	}
	return ""
}

func packageAPITarget(c fiber.Ctx) string {
	repository := packageAPIRepository(c.Path())
	if repository == "" {
		return ""
	}
	image := strings.Trim(c.Query("image"), "/")
	if image == "" {
		image = strings.Trim(c.Query("package"), "/")
	}
	if image == "" {
		parts := strings.Split(strings.Trim(c.Path(), "/"), "/")
		if len(parts) >= 6 && (parts[4] == "images" || parts[4] == "manifests" || parts[4] == "tags") {
			image = strings.Join(parts[5:], "/")
		}
	}
	if image == "" {
		return ""
	}
	return repository + "/" + image
}

func packageManagementRequirement(c fiber.Ctx) apiTokenRequirement {
	path, method := c.Path(), c.Method()
	repository := packageAPIRepository(path)
	packageTarget := packageAPITarget(c)
	if strings.Contains(path, "/owners") || strings.Contains(path, "/users/search") ||
		strings.Contains(path, "/invitations/") {
		teamTarget := ""
		if packageTarget != "" {
			teamTarget = "package/" + packageTarget
		}
		return requireAPITokenTarget(APITokenScopeTeamManage, teamTarget, APITokenScopePackageManage)
	}
	if strings.Contains(path, "/versions") || method == fiber.MethodDelete && strings.Contains(path, "/packages") {
		return requireAPITokenTarget(APITokenScopePackageLifecycle, packageTarget, APITokenScopePackageManage)
	}
	switch method {
	case fiber.MethodGet, fiber.MethodHead:
		return requireAPITokenTarget(APITokenScopeRepositoryRead, repository)
	case fiber.MethodDelete:
		return requireAPITokenTarget(APITokenScopeRepositoryDelete, repository)
	case fiber.MethodPost:
		return requireAPITokenTarget(APITokenScopePackageCreate, repository, APITokenScopePackageManage)
	default:
		return requireAPITokenTarget(APITokenScopePackageMetadata, packageTarget, APITokenScopePackageManage)
	}
}

func mavenPackageTarget(c fiber.Ctx) string {
	parts := strings.Split(strings.Trim(c.Path(), "/"), "/")
	if len(parts) < 5 || parts[0] != "api" || parts[1] != "maven" || parts[2] != "repositories" {
		return ""
	}
	groupID := strings.Trim(c.Query("group"), "/")
	artifactID := strings.Trim(c.Query("artifact"), "/")
	if groupID == "" || artifactID == "" {
		return ""
	}
	return parts[3] + "/" + groupID + "/" + artifactID
}

func mavenAPIRepository(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 4 && parts[0] == "api" && parts[1] == "maven" && parts[2] == "repositories" {
		return parts[3]
	}
	return ""
}

func mavenDomainTarget(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for index, part := range parts {
		if part == "domains" && index+1 < len(parts) {
			return strings.ToLower(parts[index+1])
		}
	}
	return ""
}

func mavenAPITokenRequirement(c fiber.Ctx) apiTokenRequirement {
	path, method := c.Path(), c.Method()
	if strings.HasPrefix(path, "/api/maven/details") ||
		strings.HasPrefix(path, "/api/maven/repo-details") ||
		strings.HasPrefix(path, "/api/maven/signatures") ||
		strings.HasPrefix(path, "/api/maven/versions") ||
		strings.HasPrefix(path, "/api/maven/latest/") ||
		strings.HasPrefix(path, "/api/maven/generate/pom/") {
		return requireAPITokenScope(APITokenScopeRepositoryRead)
	}
	if strings.Contains(path, "/invitations/") || strings.Contains(path, "/members") {
		domain := mavenDomainTarget(path)
		teamTarget := ""
		if domain != "" {
			teamTarget = "domain/" + domain
		}
		return requireAPITokenTarget(APITokenScopeTeamManage, teamTarget, APITokenScopeDomainManage)
	}
	if _, after, ok := strings.Cut(path, "/domains"); ok {
		domainTail := strings.Trim(after, "/")
		domain := mavenDomainTarget(path)
		switch {
		case strings.Contains(domainTail, "/verify"):
			return requireAPITokenTarget(APITokenScopeDomainVerify, domain, APITokenScopeDomainManage)
		case method == fiber.MethodDelete || strings.HasSuffix(domainTail, "/close") ||
			strings.HasSuffix(domainTail, "/claim"):
			return requireAPITokenTarget(APITokenScopeDomainLifecycle, domain,
				APITokenScopeDomainDelete, APITokenScopeDomainManage)
		case method == fiber.MethodPost && domainTail == "":
			return requireAPITokenDeferredTarget(APITokenScopeDomainCreate, APITokenScopeDomainManage)
		default:
			return requireAPITokenTarget(APITokenScopeDomainRead, domain, APITokenScopeDomainManage)
		}
	}
	if strings.HasPrefix(path, "/api/maven/repositories/") {
		repository := mavenAPIRepository(path)
		switch {
		case method == fiber.MethodGet || method == fiber.MethodHead:
			return requireAPITokenTarget(APITokenScopeRepositoryRead, repository)
		case method == fiber.MethodDelete:
			return requireAPITokenTarget(APITokenScopeRepositoryDelete, repository)
		case strings.HasSuffix(path, "/package"):
			return requireAPITokenTarget(APITokenScopePackageMetadata, mavenPackageTarget(c), APITokenScopePackageManage)
		}
	}
	return requireAPITokenScope(APITokenScopeDomainRead, APITokenScopeDomainManage)
}

func superTeamAPITokenRequirement(c fiber.Ctx) apiTokenRequirement {
	path, method := c.Path(), c.Method()
	if path == "/api/super-teams/limits" {
		return requireAPITokenScope(APITokenScopeAccountRead)
	}
	if path == "/api/super-teams/eligible" {
		return requireAPITokenScope(APITokenScopeTeamManage)
	}
	if strings.HasPrefix(path, "/api/super-teams/users/") {
		return requireAPITokenScope(APITokenScopeAdminUsers)
	}
	if path == "/api/super-teams" || path == "/api/super-teams/" {
		if method == fiber.MethodPost {
			return requireAPITokenDeferredTarget(APITokenScopeTeamManage)
		}
		return requireAPITokenScope(APITokenScopeTeamManage)
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 3 && parts[0] == "api" && parts[1] == "super-teams" && parts[2] != "invitations" {
		if prefix, ok := core.NormalizeSuperTeamPrefix(parts[2]); ok {
			return requireAPITokenTarget(APITokenScopeTeamManage, "global/"+prefix)
		}
	}
	return requireAPITokenScope(APITokenScopeTeamManage)
}

func publicationQuotaAPITokenRequirement(c fiber.Ctx) apiTokenRequirement {
	path, method := c.Path(), c.Method()
	if path == "/api/publication-quota" || path == "/api/publication-quota/" {
		return requireAPITokenScope(APITokenScopeAccountRead)
	}
	if strings.HasPrefix(path, "/api/publication-quota/users/") {
		if method == fiber.MethodGet || method == fiber.MethodHead {
			return requireAPITokenScope(APITokenScopeAccountRead, APITokenScopeAdminUsers)
		}
		return requireAPITokenScope(APITokenScopeAdminUsers)
	}
	if strings.HasPrefix(path, "/api/publication-quota/super-teams/") {
		if method != fiber.MethodGet && method != fiber.MethodHead {
			return requireAPITokenScope(APITokenScopeAdminSettings)
		}
		prefix := strings.TrimPrefix(path, "/api/publication-quota/super-teams/")
		if normalized, valid := core.NormalizeSuperTeamPrefix(prefix); valid {
			return requireAPITokenTarget(APITokenScopeTeamManage, "global/"+normalized)
		}
		return requireAPITokenScope(APITokenScopeTeamManage)
	}
	return requireAPITokenScope(APITokenScopeAccountRead)
}

func requiredAPITokenScope(c fiber.Ctx, state *core.AppState) apiTokenRequirement {
	path := c.Path()
	method := c.Method()
	if isRepositoryRequest(c, state) {
		lowerPath := strings.ToLower(c.Path())
		repository := repositoryTargetFromPath(c.Path())
		cfg := state.Inner.Config.Load()
		repo := cfg.Maven.Repositories[repository]
		if repo != nil && repo.NormalizedFormat() == config.RepositoryFormatNPM {
			switch method {
			case fiber.MethodGet, fiber.MethodHead:
				return requireAPITokenTarget(APITokenScopeRepositoryRead, repository)
			case fiber.MethodPut:
				return requireAPITokenScope(APITokenScopeRepositoryPublish,
					APITokenScopePackageLifecycle, APITokenScopePackageManage)
			case fiber.MethodDelete:
				return requireAPITokenScope(APITokenScopePackageLifecycle, APITokenScopePackageManage)
			}
		}
		packageTarget := cargoPackageTarget(c.Path())
		if strings.Contains(lowerPath, "/api/v1/invitations/") || strings.Contains(lowerPath, "/owners") {
			teamTarget := ""
			if packageTarget != "" {
				teamTarget = "package/" + packageTarget
			}
			return requireAPITokenTarget(APITokenScopeTeamManage, teamTarget, APITokenScopePackageManage)
		}
		if strings.HasSuffix(lowerPath, "/archive") || strings.HasSuffix(lowerPath, "/yank") ||
			strings.HasSuffix(lowerPath, "/unyank") {
			return requireAPITokenTarget(APITokenScopePackageLifecycle, packageTarget, APITokenScopePackageManage)
		}
		switch method {
		case fiber.MethodGet, fiber.MethodHead:
			return requireAPITokenTarget(APITokenScopeRepositoryRead, repository)
		case fiber.MethodDelete:
			return requireAPITokenTarget(APITokenScopeRepositoryDelete, repository)
		default:
			return requireAPITokenTarget(APITokenScopeRepositoryPublish, repository)
		}
	}
	switch {
	case strings.HasPrefix(path, "/v2") || path == "/api/status/instance" || path == "/api/status":
		return apiTokenRequirement{}
	case strings.HasPrefix(path, "/api/settings/repositories") ||
		strings.HasPrefix(path, "/api/settings/maven/repositories") ||
		strings.HasPrefix(path, "/api/settings/index/"):
		return requireAPITokenScope(APITokenScopeAdminRepositories)
	case strings.HasPrefix(path, "/api/settings") || strings.HasPrefix(path, "/api/debug"):
		return requireAPITokenScope(APITokenScopeAdminSettings)
	case path == "/api/auth/logs" || (strings.HasPrefix(path, "/api/auth/users/") && strings.Contains(path, "/audit-logs")):
		return requireAPITokenScope(APITokenScopeAdminAudit)
	case isUserManagementPath(path) || strings.HasPrefix(path, "/api/auth/users/"):
		return requireAPITokenScope(APITokenScopeAdminUsers)
	case strings.HasPrefix(path, "/api/updater"):
		return requireAPITokenScope(APITokenScopeAdminUpdates)
	case path == "/api/status/snapshots" ||
		strings.HasPrefix(path, "/api/status/storage") ||
		strings.HasPrefix(path, "/api/status/database") ||
		strings.HasPrefix(path, "/api/status/cache"):
		return requireAPITokenScope(APITokenScopeAdminAudit)
	case strings.HasPrefix(path, "/api/messages/admin"):
		return requireAPITokenScope(APITokenScopeAdminNotifications)
	case strings.HasPrefix(path, "/api/messages"):
		return requireAPITokenScope(APITokenScopeMessagesRead)
	case strings.HasPrefix(path, "/api/statistics/admin") || strings.HasPrefix(path, "/api/statistics/system"):
		return requireAPITokenScope(APITokenScopeAdminStatistics)
	case strings.HasPrefix(path, "/api/statistics"):
		return requireAPITokenScope(APITokenScopeStatisticsRead)
	case strings.HasPrefix(path, "/api/super-teams"):
		return superTeamAPITokenRequirement(c)
	case strings.HasPrefix(path, "/api/publication-quota"):
		return publicationQuotaAPITokenRequirement(c)
	case strings.HasPrefix(path, "/api/maven"):
		return mavenAPITokenRequirement(c)
	case strings.HasPrefix(path, "/api/native/repositories/"):
		if method == fiber.MethodGet || method == fiber.MethodHead {
			parts := strings.Split(strings.Trim(path, "/"), "/")
			if len(parts) >= 4 {
				return requireAPITokenTarget(APITokenScopeRepositoryRead, parts[3])
			}
		}
		return requireAPITokenScope(APITokenScopeRepositoryPublish)
	case strings.HasPrefix(path, "/api/cargo") || strings.HasPrefix(path, "/api/docker") ||
		strings.HasPrefix(path, "/api/npm"):
		return packageManagementRequirement(c)
	case strings.HasPrefix(path, "/api/upload/chunked"):
		return requireAPITokenDeferredTarget(APITokenScopeRepositoryPublish)
	case path == "/api/auth/me":
		return requireAPITokenScope(APITokenScopeAccountRead)
	case path == "/api/auth/profile" && (method == fiber.MethodGet || method == fiber.MethodHead):
		return requireAPITokenScope(APITokenScopeAccountRead)
	case path == "/api/auth/profile":
		return requireAPITokenScope(APITokenScopeAccountWrite)
	case strings.HasPrefix(path, "/api/auth/profile/audit-logs"):
		if method == fiber.MethodGet || method == fiber.MethodHead {
			return requireAPITokenScope(APITokenScopeAccountRead)
		}
		return requireAPITokenScope(APITokenScopeAccountWrite)
	case strings.HasPrefix(path, "/api/repositories"):
		if method == fiber.MethodGet || method == fiber.MethodHead {
			return requireAPITokenScope(APITokenScopeRepositoryRead)
		}
		return requireAPITokenScope(APITokenScopeAdminRepositories)
	case method == fiber.MethodGet || method == fiber.MethodHead:
		return requireAPITokenScope(APITokenScopeRepositoryRead)
	default:
		return requireAPITokenScope(APITokenScopeRepositoryPublish)
	}
}

func sendInsufficientScope(c fiber.Ctx, scope string) error {
	c.Set("X-Renop-Required-Scope", scope)
	c.Set(fiber.HeaderWWWAuthenticate, `Bearer error="insufficient_scope", scope="`+scope+`"`)
	return c.Status(fiber.StatusForbidden).SendString("API token scope is insufficient")
}
