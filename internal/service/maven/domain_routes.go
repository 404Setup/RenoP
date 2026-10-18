/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package maven

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/captcha"
	"renop/internal/storage/repositorygate"
)

func redactMavenDomainForViewer(domain *core.MavenDomain, administrator, globalArtifactCount bool) {
	if domain == nil || administrator {
		return
	}
	if domain.PermissionLevel < core.MavenPermissionManage {
		domain.VerificationCode = ""
	}
	if !domain.Member {
		domain.RepositoryCount = 0
		if globalArtifactCount {
			domain.ArtifactCount = 0
		}
	}
}

func managedDomainListOptions(c fiber.Ctx, user *config.User) (core.MavenDomainListOptions, error) {
	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		return core.MavenDomainListOptions{}, fiber.ErrBadRequest
	}
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil || offset < 0 {
		return core.MavenDomainListOptions{}, fiber.ErrBadRequest
	}
	administrator := user.IsManager()
	options := core.MavenDomainListOptions{
		Username: user.Username, Administrator: administrator, Limit: limit, Offset: offset,
	}
	levelsValue := strings.TrimSpace(c.Query("levels"))
	statesValue := strings.TrimSpace(c.Query("states"))
	options.Filtered = levelsValue != "" || statesValue != ""
	seenLevels := make(map[int]struct{}, 5)
	if levelsValue != "" {
		for value := range strings.SplitSeq(levelsValue, ",") {
			level, parseErr := strconv.Atoi(strings.TrimSpace(value))
			if parseErr != nil || level < core.MavenPermissionRead || level > core.MavenPermissionOwner ||
				(administrator && level == core.MavenPermissionRead) {
				return core.MavenDomainListOptions{}, fiber.ErrBadRequest
			}
			if _, exists := seenLevels[level]; exists {
				continue
			}
			seenLevels[level] = struct{}{}
			options.PermissionLevels = append(options.PermissionLevels, level)
		}
	}
	if statesValue != "" {
		if !administrator {
			return core.MavenDomainListOptions{}, core.ErrMavenPermissionDenied
		}
		seenStates := make(map[string]struct{}, 3)
		for value := range strings.SplitSeq(statesValue, ",") {
			state := strings.ToLower(strings.TrimSpace(value))
			if _, exists := seenStates[state]; exists {
				continue
			}
			seenStates[state] = struct{}{}
			switch state {
			case "unverified":
				options.IncludeUnverified = true
			case "mirror":
				options.IncludeMirrored = true
			case "review":
				options.IncludeClaimReview = true
			default:
				return core.MavenDomainListOptions{}, fiber.ErrBadRequest
			}
		}
	}
	return options, nil
}

func listManagedDomains(c fiber.Ctx, state *core.AppState) error {
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	options, err := managedDomainListOptions(c, user)
	if err != nil {
		return apiError(c, err)
	}
	domains, total, err := state.GetDB().ListManagedMavenDomains(options)
	if err != nil {
		return apiError(c, err)
	}
	for _, domain := range domains {
		redactMavenDomainForViewer(domain, options.Administrator, true)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{
		"domains": domains, "total": total, "limit": options.Limit, "offset": options.Offset,
		"administrator": options.Administrator,
	})
}

func listDomains(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	username := ""
	administrator := false
	if user != nil {
		username = user.Username
		administrator = user.IsManager()
	}
	if c.Params("repo_name") != "" {
		repo, err := repository(c, state)
		if err != nil {
			return apiError(c, err)
		}
		if err := authorizeRepositoryRead(c, state, repo); err != nil {
			return apiError(c, err)
		}
		if err := UpgradeLegacyRepository(state, repo.Name); err != nil {
			return apiError(c, err)
		}
		domains, err := state.GetDB().ListMavenRepositoryDomains(repo.Name, username, user.CheckModeratePermission(repo.Name))
		if err != nil {
			return apiError(c, err)
		}
		for _, domain := range domains {
			redactMavenDomainForViewer(domain, administrator, false)
		}
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.JSON(fiber.Map{"repository": repo.Name, "domains": domains})
	}
	view := strings.TrimSpace(c.Query("view"))
	if view == "managed" {
		return listManagedDomains(c, state)
	}
	if view != "" {
		return apiError(c, fiber.ErrBadRequest)
	}
	domains, err := state.GetDB().ListMavenDomains(username, administrator)
	if err != nil {
		return apiError(c, err)
	}
	domains = slices.DeleteFunc(domains, func(domain *core.MavenDomain) bool {
		return core.ReadLocked(domain.Locks) && !domain.Member && (user == nil || !user.CheckModeratePermission(""))
	})
	for _, domain := range domains {
		redactMavenDomainForViewer(domain, administrator, true)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"domains": domains})
}

func createDomain(c fiber.Ctx, state *core.AppState) error {
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	if len(c.Body()) > maxManagementRequestSize {
		return c.SendStatus(fiber.StatusRequestEntityTooLarge)
	}
	var request createDomainRequest
	if err := c.Bind().Body(&request); err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	domain, err := NormalizeDomain(request.Domain)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	if !auth.CurrentCredentialHasScopeTarget(c, core.APITokenScopeDomainCreate, domain) &&
		!auth.CurrentCredentialHasScope(c, core.APITokenScopeDomainManage) {
		c.Set("X-Renop-Required-Scope", core.APITokenScopeDomainCreate)
		return c.Status(fiber.StatusForbidden).SendString("API token target is not permitted")
	}
	if err := captcha.Require(c, state, config.CaptchaDomainCreate); err != nil {
		return err
	}
	verificationType, verificationHost, err := VerificationTarget(domain)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	code, err := NewVerificationCode()
	if err != nil {
		return apiError(c, err)
	}
	now := time.Now().UnixMilli()
	record := &core.MavenDomain{
		Domain: domain, VerificationType: verificationType,
		VerificationHost: verificationHost, VerificationCode: code,
		SuperTeamPrefix: strings.ToLower(strings.TrimSpace(request.SuperTeamPrefix)), CreatedAt: now,
		PermissionLevel: core.MavenPermissionOwner, Member: true,
	}
	if record.SuperTeamPrefix != "" {
		var bindingValid bool
		record.SuperTeamPrefix, bindingValid = core.NormalizeSuperTeamPrefix(record.SuperTeamPrefix)
		if !bindingValid {
			return apiError(c, core.ErrSuperTeamBindingMismatch)
		}
	}
	if record.SuperTeamPrefix != "" && !auth.CurrentCredentialHasScopeTarget(
		c, core.APITokenScopeTeamManage, "global/"+record.SuperTeamPrefix) {
		c.Set("X-Renop-Required-Scope", core.APITokenScopeTeamManage)
		return apiError(c, core.ErrSuperTeamBindingPermission)
	}
	if verificationType == core.MavenVerificationGitHub {
		principal, authErr := state.GetDB().GetRecentGitHubPrincipal(user.Username, verificationHost,
			now-core.GitHubPrincipalFreshnessMillis)
		if authErr != nil {
			return apiError(c, authErr)
		}
		if principal != nil {
			record.Verified = true
			record.VerifiedAt = now
			record.Health = &core.MavenDomainHealth{ProviderType: principal.Type, ProviderID: strconv.FormatInt(principal.GitHubID, 10),
				Status: "active", CheckedAt: now, NextCheckAt: now + domainHealthInterval.Milliseconds()}
		}
	}
	if verificationType == core.MavenVerificationGitLab {
		identities, err := state.GetDB().GetOAuthIdentities(user.Username)
		if err != nil {
			return apiError(c, err)
		}
		for _, identity := range identities {
			provider, configured := state.Inner.Config.Load().Server.OAuthProvider(identity.ProviderID)
			if configured && provider.Type == "gitlab" && provider.UserInfoURL == "https://gitlab.com/oauth/userinfo" &&
				identity.Authority == provider.Authority("https://gitlab.com") && identity.AuthorizedAt >= now-core.GitHubPrincipalFreshnessMillis &&
				slices.Contains(identity.Namespaces, verificationHost) {
				health, healthErr := checkDomainHealth(c.Context(), state.Inner.Config.Load(), record)
				if healthErr == nil && health.Status == "active" &&
					(health.ProviderType != core.GitHubPrincipalUser || health.ProviderID == identity.Subject) {
					record.Verified, record.VerifiedAt = true, now
					health.CheckedAt, health.NextCheckAt = now, now+domainHealthInterval.Milliseconds()
					record.Health = health
				}
				break
			}
		}
	}
	release := repositorygate.AcquireAllMigrations()
	defer release()
	previous, err := state.GetDB().GetMavenDomainDetails(domain, user.Username)
	if err != nil && !errors.Is(err, core.ErrMavenDomainNotFound) {
		return apiError(c, err)
	}
	if previous != nil && previous.Domain.Released {
		if err := reconcileReleasedDomain(c.Context(), state, previous.Domain); err != nil {
			return apiError(c, err)
		}
	}
	if err := state.GetDB().CreateMavenDomain(record, user.Username); err != nil {
		return apiError(c, err)
	}
	logAudit(c, state, audit.ActionMavenDomainCreate, fmt.Sprintf("Domain: %s", domain))
	if record.ClaimStatus == core.MavenDomainClaimPending {
		return c.Status(fiber.StatusAccepted).JSON(record)
	}
	return c.Status(fiber.StatusCreated).JSON(record)
}

func authorizedDomain(c fiber.Ctx, state *core.AppState, required int) (*config.User, *core.MavenDomainDetails, error) {
	user, err := authenticated(c)
	if err != nil {
		return nil, nil, err
	}
	domain, err := NormalizeDomain(c.Params("domain"))
	if err != nil {
		return nil, nil, fiber.ErrBadRequest
	}
	details, err := state.GetDB().GetMavenDomainDetails(domain, user.Username)
	if err != nil {
		return nil, nil, err
	}
	administrator := user.IsManager()
	if !administrator {
		if !details.Domain.Member || details.Domain.PermissionLevel < required {
			return nil, nil, core.ErrMavenPermissionDenied
		}
	} else {
		details.Administrator = true
	}
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead && len(details.Domain.Locks) > 0 {
		return nil, nil, core.ErrResourceLocked
	}
	return user, details, nil
}

func visibleDomain(c fiber.Ctx, state *core.AppState) (*core.MavenDomainDetails, error) {
	user := auth.GetUser(c)
	username := ""
	administrator := false
	if user != nil {
		username = user.Username
		administrator = user.IsManager()
	}
	domain, err := NormalizeDomain(c.Params("domain"))
	if err != nil {
		return nil, fiber.ErrBadRequest
	}
	details, err := state.GetDB().GetMavenDomainDetails(domain, username)
	if err != nil {
		return nil, err
	}
	if core.ReadLocked(details.Domain.Locks) && !details.Domain.Member &&
		(user == nil || !user.CheckModeratePermission("")) {
		return nil, core.ErrMavenDomainNotFound
	}
	if !details.Domain.Verified && details.Domain.ClosedAt == 0 && !administrator && !details.Domain.Member {
		return nil, core.ErrMavenDomainNotFound
	}
	if administrator {
		details.Administrator = true
	}
	details.Moderator = user != nil && user.CheckModeratePermission("")
	redactMavenDomainForViewer(details.Domain, administrator, true)
	if !administrator && details.Domain.PermissionLevel < core.MavenPermissionManage {
		details.Members = nil
	}
	return details, nil
}

func getDomain(c fiber.Ctx, state *core.AppState) error {
	details, err := visibleDomain(c, state)
	if err != nil {
		return apiError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(details)
}

func listDomainArtifacts(c fiber.Ctx, state *core.AppState) error {
	if _, err := visibleDomain(c, state); err != nil {
		return apiError(c, err)
	}
	limit, err := strconv.Atoi(c.Query("limit", "30"))
	if err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return apiError(c, fiber.ErrServiceUnavailable)
	}
	repositories := make([]string, 0, len(cfg.Maven.Repositories))
	for name, repo := range cfg.Maven.Repositories {
		if repo == nil || repo.NormalizedFormat() != config.RepositoryFormatMaven {
			continue
		}
		allowed, readErr := CanReadRepository(state, auth.GetUser(c), repo, "", true)
		if readErr != nil {
			return apiError(c, readErr)
		}
		if allowed {
			repositories = append(repositories, name)
		}
	}
	slices.Sort(repositories)
	user := auth.GetUser(c)
	moderated := make([]string, 0, len(repositories))
	for _, name := range repositories {
		if user.CheckModeratePermission(name) {
			moderated = append(moderated, name)
		}
	}
	artifacts, total, err := state.GetDB().ListReadableMavenArtifacts(repositories, c.Params("domain"), "", user.Username, moderated, limit, offset)
	if err != nil {
		return apiError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"artifacts": artifacts, "total": total})
}

func verifyDomain(c fiber.Ctx, state *core.AppState) error {
	user, details, err := authorizedDomain(c, state, core.MavenPermissionOwner)
	if err != nil {
		return apiError(c, err)
	}
	if details.Domain.Verified {
		return c.JSON(details.Domain)
	}
	if details.Domain.ClosedAt != 0 {
		return apiError(c, core.ErrMavenDomainClosed)
	}
	if details.Domain.ClaimStatus == core.MavenDomainClaimPending {
		return c.Status(fiber.StatusAccepted).JSON(details.Domain)
	}
	now := time.Now()
	if err := state.GetDB().ReserveMavenVerificationAttempt(details.Domain.Domain, user.Username,
		details.Administrator, now.UnixMilli(), now.Add(-verificationInterval).UnixMilli()); err != nil {
		return apiError(c, err)
	}
	health, err := VerifyDomainProof(c.Context(), state.Inner.Config.Load(), details.Domain)
	if err != nil {
		if errors.Is(err, core.ErrMavenVerificationFailed) {
			return apiError(c, err)
		}
		log.Printf("Maven domain verification failed for %s: %v", details.Domain.Domain, err)
		return c.Status(fiber.StatusBadGateway).SendString("Maven verification provider is unavailable")
	}
	release := repositorygate.AcquireAllMigrations()
	defer release()
	health.CheckedAt, health.NextCheckAt = time.Now().UnixMilli(), time.Now().Add(domainHealthInterval).UnixMilli()
	if err := state.GetDB().MarkMavenDomainVerified(details.Domain.Domain,
		details.Domain.VerificationCode, health.CheckedAt, health); err != nil {
		return apiError(c, err)
	}
	details, err = state.GetDB().GetMavenDomainDetails(details.Domain.Domain, user.Username)
	if err != nil {
		return apiError(c, err)
	}
	if details.Domain.Verified {
		if err := ReconcileGlobalDomainCatalog(state, details.Domain.Domain, user.Username); err != nil {
			log.Printf("failed to reconcile Maven catalog for %s: %v", details.Domain.Domain, err)
		}
	}
	logAudit(c, state, audit.ActionMavenDomainVerify, fmt.Sprintf("Domain: %s", details.Domain.Domain))
	if details.Domain.ClaimStatus == core.MavenDomainClaimPending {
		return c.Status(fiber.StatusAccepted).JSON(details.Domain)
	}
	return c.JSON(details.Domain)
}

func forceVerifyDomain(c fiber.Ctx, state *core.AppState) error {
	user, details, err := authorizedDomain(c, state, core.MavenPermissionOwner)
	if err != nil {
		return apiError(c, err)
	}
	if !user.IsManager() {
		return apiError(c, core.ErrMavenPermissionDenied)
	}
	if details.Domain.Verified {
		return c.JSON(details.Domain)
	}
	var health *core.MavenDomainHealth
	if details.Domain.VerificationType != core.MavenVerificationMirror && details.Domain.VerificationType != core.MavenVerificationLegacy {
		health, err = checkDomainHealth(c.Context(), state.Inner.Config.Load(), details.Domain)
		if err != nil {
			log.Printf("Maven force verify failed: checkDomainHealth error for domain %s: %v", details.Domain.Domain, err)
			return c.Status(fiber.StatusBadGateway).SendString("Maven verification provider is unavailable")
		}
		if health.Status != "active" {
			log.Printf("Maven force verify failed: domain %s health status is %q (expected active, lock_reason=%s, provider_type=%s, provider_id=%s)",
				details.Domain.Domain, health.Status, health.LockReason, health.ProviderType, health.ProviderID)
			return apiError(c, core.ErrMavenVerificationFailed)
		}
	}
	now := time.Now().UnixMilli()
	if health != nil {
		health.CheckedAt, health.NextCheckAt = now, now+domainHealthInterval.Milliseconds()
	}
	release := repositorygate.AcquireAllMigrations()
	defer release()
	if details.Domain.ClaimStatus != core.MavenDomainClaimPending {
		if err := state.GetDB().MarkMavenDomainVerified(details.Domain.Domain,
			details.Domain.VerificationCode, now, health); err != nil {
			log.Printf("Maven force verify failed: MarkMavenDomainVerified for domain %s: %v", details.Domain.Domain, err)
			return apiError(c, err)
		}
		details, err = state.GetDB().GetMavenDomainDetails(details.Domain.Domain, user.Username)
		if err != nil {
			log.Printf("Maven force verify failed: GetMavenDomainDetails for domain %s: %v", details.Domain.Domain, err)
			return apiError(c, err)
		}
	}
	if details.Domain.ClaimStatus == core.MavenDomainClaimPending {
		if err := state.GetDB().ReviewMavenDomainClaim(details.Domain, health, user.Username,
			core.ReviewStatusApproved, now); err != nil {
			log.Printf("Maven force verify failed: ReviewMavenDomainClaim for domain %s: %v", details.Domain.Domain, err)
			return apiError(c, err)
		}
	}
	details, err = state.GetDB().GetMavenDomainDetails(details.Domain.Domain, user.Username)
	if err != nil {
		log.Printf("Maven force verify failed: reload GetMavenDomainDetails for domain %s: %v", details.Domain.Domain, err)
		return apiError(c, err)
	}
	if err := ReconcileGlobalDomainCatalog(state, details.Domain.Domain, user.Username); err != nil {
		log.Printf("failed to reconcile force-verified Maven catalog for %s: %v", details.Domain.Domain, err)
	}
	logAudit(c, state, audit.ActionMavenDomainForceVerify,
		fmt.Sprintf("Domain: %s", details.Domain.Domain))
	return c.JSON(details.Domain)
}

func closeDomain(c fiber.Ctx, state *core.AppState) error {
	user, details, err := authorizedDomain(c, state, core.MavenPermissionOwner)
	if err != nil {
		return apiError(c, err)
	}
	closedAt := time.Now().UnixMilli()
	if err := state.GetDB().CloseMavenDomain(details.Domain.Domain, user.Username,
		details.Administrator, closedAt); err != nil {
		return apiError(c, err)
	}
	logAudit(c, state, audit.ActionMavenDomainClose, fmt.Sprintf("Domain: %s", details.Domain.Domain))
	details.Domain.Verified = false
	details.Domain.ClosedAt = closedAt
	details.Domain.ReleaseAt = closedAt + core.MavenDomainReleaseLockMillis
	details.Domain.ClaimStatus = ""
	details.Domain.ClaimVerifiedAt = 0
	return c.JSON(details.Domain)
}

func forceDeleteDomain(c fiber.Ctx, state *core.AppState) error {
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	if !user.IsManager() {
		return apiError(c, core.ErrMavenPermissionDenied)
	}
	domain, err := NormalizeDomain(c.Params("domain"))
	if err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	if err := state.GetDB().ForceDeleteMavenDomain(domain, user.Username); err != nil {
		return apiError(c, err)
	}
	logAudit(c, state, audit.ActionMavenDomainForceDelete, fmt.Sprintf("Domain: %s", domain))
	return c.SendStatus(fiber.StatusNoContent)
}

func reviewDomainClaim(c fiber.Ctx, state *core.AppState) error {
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	if !user.IsManager() {
		return apiError(c, core.ErrMavenPermissionDenied)
	}
	domain, err := NormalizeDomain(c.Params("domain"))
	if err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	var request domainClaimReviewRequest
	if err := httpx.ReadJSONLimited(c, &request, 1024); err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	decision := strings.ToLower(strings.TrimSpace(request.Decision))
	if decision != core.ReviewStatusApproved && decision != core.ReviewStatusRejected {
		return apiError(c, fiber.ErrBadRequest)
	}
	details, err := state.GetDB().GetMavenDomainDetails(domain, user.Username)
	if err != nil {
		return apiError(c, err)
	}
	var health *core.MavenDomainHealth
	if decision == core.ReviewStatusApproved {
		health, err = checkDomainHealth(c.Context(), state.Inner.Config.Load(), details.Domain)
		if err != nil {
			return c.Status(fiber.StatusBadGateway).SendString("Maven verification provider is unavailable")
		}
		if health.Status != "active" {
			return apiError(c, core.ErrMavenVerificationFailed)
		}
	}
	reviewedAt := time.Now().UnixMilli()
	if health != nil {
		health.CheckedAt, health.NextCheckAt = reviewedAt, reviewedAt+domainHealthInterval.Milliseconds()
	}
	release := repositorygate.AcquireAllMigrations()
	defer release()
	if err := state.GetDB().ReviewMavenDomainClaim(details.Domain, health, user.Username, decision, reviewedAt); err != nil {
		return apiError(c, err)
	}
	action := audit.ActionMavenDomainClaimApprove
	if decision == core.ReviewStatusRejected {
		action = audit.ActionMavenDomainClaimReject
	}
	logAudit(c, state, action, fmt.Sprintf("Domain: %s", domain))
	if decision == core.ReviewStatusApproved {
		if err := ReconcileGlobalDomainCatalog(state, domain, user.Username); err != nil {
			log.Printf("failed to reconcile approved Maven domain claim %s: %v", domain, err)
		}
	}
	details, err = state.GetDB().GetMavenDomainDetails(domain, user.Username)
	if err != nil {
		return apiError(c, err)
	}
	details.Administrator = true
	return c.JSON(details.Domain)
}
