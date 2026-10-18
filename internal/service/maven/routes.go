/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package maven owns verified publishing domains, domain teams, and the Maven catalog.
package maven

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/maven/javadocs"
	"renop/internal/service/storage"
	"renop/internal/storage/repositorygate"
	"renop/internal/utils"

	"github.com/404Setup/RenoP/pkg/pb"
)

const (
	maxManagementRequestSize   = 16 << 10
	maxMavenReadmeBytes        = 512 << 10
	maxMavenReadmeRequestBytes = maxMavenReadmeBytes + (16 << 10)
	verificationInterval       = 5 * time.Second
)

type createDomainRequest struct {
	Domain          string `json:"domain"`
	SuperTeamPrefix string `json:"super_team_prefix"`
}

type updateArtifactRequest struct {
	Description *string `json:"description"`
	Readme      *string `json:"readme"`
}

type domainClaimReviewRequest struct {
	Decision string `json:"decision"`
}

func wireStorageHooks() {
	storage.ConfigureMavenHooks(storage.MavenHooks{
		UploadChallenge: requireNewPackageCaptcha,
		MutationAuthorizer: func(state *core.AppState, user *config.User, repo *config.Repository, path string, requiredLevel int) error {
			_, err := AuthorizeMutation(state, user, repo, path, requiredLevel)
			return err
		},
		MutationGuard: EnsurePathMutable,
		ReadLocks:     HandleReadLocks,
		PublicationQuotaOwner: func(state *core.AppState, username string, repo *config.Repository, path string) (string, error) {
			domain, err := AuthorizeMutation(state, &config.User{Username: username}, repo, path, core.MavenPermissionPublish)
			if err != nil {
				return "", err
			}
			return domain.SuperTeamPrefix, nil
		},
		ReadAuthorizer:             CanReadRepository,
		PublicationReviewCandidate: IsPublicationReviewCandidate,
		PublicationProcessor:       ProcessPublishedFiles,
		MirrorRecorder:             RecordMirroredPath,
	})
}

// RegisterPlugin wires Maven domain hooks and mounts Maven API and javadocs routes on the storage protocol plugin.
func RegisterPlugin() {
	wireStorageHooks()
	storage.UpdateProtocol(config.RepositoryFormatMaven, func(p *storage.Protocol) {
		p.MountAPIRoutes = SetupRoutes
		p.MountPublicRoutes = func(app fiber.Router, state *core.AppState, _ *config.Config) {
			javadocs.SetupJavadocRoutes(app, state)
		}
	})
}

// SetupRoutes registers Maven domain and catalog management APIs.
func SetupRoutes(router fiber.Router, state *core.AppState) {
	wireStorageHooks()
	global := router.Group("/maven")
	registerDomainRoutes(global, state)
	global.Put("/domains/:domain/locks", func(c fiber.Ctx) error { return setDomainLock(c, state) })
	global.Delete("/domains/:domain/locks", func(c fiber.Ctx) error { return setDomainLock(c, state) })
	global.Post("/domains/:domain/redeem", func(c fiber.Ctx) error { return redeemDomain(c, state) })
	global.Get("/domains/:domain/packages", func(c fiber.Ctx) error { return listDomainArtifacts(c, state) })
	base := router.Group("/maven/repositories/:repo_name")
	base.Use(func(c fiber.Ctx) error {
		if _, err := repository(c, state); err != nil {
			return apiError(c, err)
		}
		return c.Next()
	})
	registerDomainRoutes(base, state)
	base.Get("/packages", func(c fiber.Ctx) error { return listArtifacts(c, state) })
	base.Get("/package", func(c fiber.Ctx) error { return getArtifact(c, state) })
	base.Put("/package", func(c fiber.Ctx) error { return updateArtifact(c, state) })
	base.Put("/package/locks", func(c fiber.Ctx) error { return setResourceLockAPI(c, state) })
	base.Delete("/package/locks", func(c fiber.Ctx) error { return setResourceLockAPI(c, state) })
	base.Put("/package/deprecate", func(c fiber.Ctx) error { return deprecateArtifact(c, state) })
	base.Delete("/versions", func(c fiber.Ctx) error { return deleteVersion(c, state) })
}

func registerDomainRoutes(base fiber.Router, state *core.AppState) {
	base.Get("/domains", func(c fiber.Ctx) error { return listDomains(c, state) })
	base.Post("/domains", func(c fiber.Ctx) error { return createDomain(c, state) })
	base.Get("/domains/:domain", func(c fiber.Ctx) error { return getDomain(c, state) })
	base.Delete("/domains/:domain/force", func(c fiber.Ctx) error { return forceDeleteDomain(c, state) })
	base.Post("/domains/:domain/verify", func(c fiber.Ctx) error { return verifyDomain(c, state) })
	base.Post("/domains/:domain/verify/force", func(c fiber.Ctx) error { return forceVerifyDomain(c, state) })
	base.Post("/domains/:domain/close", func(c fiber.Ctx) error { return closeDomain(c, state) })
	base.Put("/domains/:domain/claim", func(c fiber.Ctx) error { return reviewDomainClaim(c, state) })
	base.Get("/domains/:domain/members", func(c fiber.Ctx) error { return listMembers(c, state) })
	base.Post("/domains/:domain/members", func(c fiber.Ctx) error { return inviteMembers(c, state) })
	base.Put("/domains/:domain/members/:username", func(c fiber.Ctx) error { return setMemberLevel(c, state) })
	base.Delete("/domains/:domain/members/:username", func(c fiber.Ctx) error { return removeMember(c, state) })
	base.Post("/invitations/:id/:decision", func(c fiber.Ctx) error { return respondInvitation(c, state) })
}

func repository(c fiber.Ctx, state *core.AppState) (*config.Repository, error) {
	if state == nil || state.Inner == nil {
		return nil, fiber.ErrServiceUnavailable
	}
	name := c.Params("repo_name")
	if !utils.IsValidRepositoryName(name) {
		return nil, fiber.ErrBadRequest
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return nil, fiber.ErrServiceUnavailable
	}
	repo := cfg.Maven.Repositories[name]
	if repo == nil || repo.NormalizedFormat() != config.RepositoryFormatMaven {
		return nil, fiber.ErrNotFound
	}
	return repo, nil
}

func authenticated(c fiber.Ctx) (*config.User, error) {
	user := auth.GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return nil, fiber.ErrUnauthorized
	}
	return user, nil
}

func apiError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, core.ErrResourceLocked):
		c.Set("X-Renop-Error-Code", "resource_locked")
		return c.Status(fiber.StatusLocked).SendString("Maven resource is locked")
	case errors.Is(err, core.ErrResourceLockInvalid):
		c.Set("X-Renop-Error-Code", "resource_lock_invalid")
		return c.Status(fiber.StatusBadRequest).SendString("Invalid resource lock")
	case errors.Is(err, core.ErrResourceLockPermission):
		c.Set("X-Renop-Error-Code", "resource_lock_permission")
		return c.Status(fiber.StatusForbidden).SendString("Resource lock permission denied")
	case errors.Is(err, core.ErrSuperTeamBindingRequired):
		c.Set("X-Renop-Error-Code", "super_team_required")
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	case errors.Is(err, core.ErrSuperTeamBindingMismatch):
		c.Set("X-Renop-Error-Code", "super_team_mismatch")
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	case errors.Is(err, core.ErrSuperTeamBindingPermission):
		c.Set("X-Renop-Error-Code", "super_team_permission")
		return c.Status(fiber.StatusForbidden).SendString(err.Error())
	case errors.Is(err, fiber.ErrBadRequest):
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Maven request")
	case errors.Is(err, core.ErrUserProfileNotFound):
		c.Set("X-RenoP-Error-Code", "MAVEN_USER_NOT_FOUND")
		return c.Status(fiber.StatusBadRequest).SendString("Maven user does not exist")
	case errors.Is(err, fiber.ErrUnauthorized):
		return c.Status(fiber.StatusUnauthorized).SendString("Authentication required")
	case errors.Is(err, fiber.ErrNotFound), errors.Is(err, core.ErrMavenDomainNotFound), errors.Is(err, core.ErrMavenArtifactNotFound), errors.Is(err, core.ErrMavenVersionNotFound):
		return c.Status(fiber.StatusNotFound).SendString("Maven resource not found")
	case errors.Is(err, core.ErrMavenDomainExists), errors.Is(err, core.ErrMavenMemberExists), errors.Is(err, core.ErrMavenInvitationExists):
		return c.Status(fiber.StatusConflict).SendString(err.Error())
	case errors.Is(err, core.ErrMavenDomainUnverified), errors.Is(err, core.ErrMavenVerificationFailed),
		errors.Is(err, core.ErrMavenLastFullMember), errors.Is(err, core.ErrMavenOwnerCannotLeave),
		errors.Is(err, core.ErrMavenInvitationInvalid):
		return c.Status(fiber.StatusConflict).SendString(err.Error())
	case errors.Is(err, core.ErrMavenDomainClosed):
		c.Set("X-Renop-Error-Code", "maven_domain_closed")
		return c.Status(fiber.StatusConflict).SendString(err.Error())
	case errors.Is(err, core.ErrMavenDomainLocked):
		c.Set("X-Renop-Error-Code", "maven_domain_locked")
		return c.Status(fiber.StatusLocked).SendString(err.Error())
	case errors.Is(err, core.ErrMavenDomainReviewPending):
		c.Set("X-Renop-Error-Code", "maven_domain_review_pending")
		return c.Status(fiber.StatusConflict).SendString(err.Error())
	case errors.Is(err, core.ErrMavenClaimReviewInvalid):
		c.Set("X-Renop-Error-Code", "maven_claim_review_invalid")
		return c.Status(fiber.StatusConflict).SendString(err.Error())
	case errors.Is(err, core.ErrMavenVerificationRateLimit):
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(verificationInterval/time.Second)))
		return c.Status(fiber.StatusTooManyRequests).SendString(err.Error())
	case errors.Is(err, core.ErrMavenPermissionDenied):
		return c.Status(fiber.StatusForbidden).SendString("Maven domain permission denied")
	case errors.Is(err, core.ErrPackageDeprecated):
		c.Set("X-Renop-Error-Code", "package_deprecated")
		return c.Status(fiber.StatusConflict).SendString("Maven artifact is permanently deprecated and read-only")
	case errors.Is(err, core.ErrPackageDeprecationPending):
		c.Set("X-Renop-Error-Code", "review_pending")
		return c.Status(fiber.StatusConflict).SendString("Resolve pending reviews before deprecating this artifact")
	case errors.Is(err, core.ErrDatabaseUnavailable), errors.Is(err, fiber.ErrServiceUnavailable):
		return c.Status(fiber.StatusServiceUnavailable).SendString("Maven metadata is unavailable")
	default:
		return c.Status(fiber.StatusInternalServerError).SendString("Maven operation failed")
	}
}

func logAudit(c fiber.Ctx, state *core.AppState, action, details string) {
	username, operator, method, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, AuthMethod: method, SessionID: sessionID,
		IP: ip, Action: action, Details: details, CreatedAt: time.Now().UnixMilli(),
	})
}

func authorizeRepositoryRead(c fiber.Ctx, state *core.AppState, repo *config.Repository) error {
	if repo != nil && strings.EqualFold(repo.Visibility, "HIDDEN") {
		return nil
	}
	allowed, err := CanReadRepository(state, auth.GetUser(c), repo, "", true)
	if err != nil {
		return err
	}
	if !allowed {
		return core.ErrMavenPermissionDenied
	}
	return nil
}

func listArtifacts(c fiber.Ctx, state *core.AppState) error {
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
	limit, err := strconv.Atoi(c.Query("limit", "30"))
	if err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil {
		return apiError(c, fiber.ErrBadRequest)
	}
	domain := strings.ToLower(strings.TrimSpace(c.Query("domain")))
	query := strings.TrimSpace(c.Query("q"))
	user := auth.GetUser(c)
	var moderated []string
	if user.CheckModeratePermission(repo.Name) {
		moderated = []string{repo.Name}
	}
	artifacts, total, err := state.GetDB().ListReadableMavenArtifacts([]string{repo.Name}, domain, query, user.Username, moderated, limit, offset)
	if err != nil {
		return apiError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"repository": repo.Name, "artifacts": artifacts, "total": total})
}

func getArtifact(c fiber.Ctx, state *core.AppState) error {
	repo, err := repository(c, state)
	if err != nil {
		return apiError(c, err)
	}
	if err := authorizeRepositoryRead(c, state, repo); err != nil {
		return apiError(c, err)
	}
	groupID, artifactID := strings.TrimSpace(c.Query("group")), strings.TrimSpace(c.Query("artifact"))
	if groupID == "" || artifactID == "" {
		return apiError(c, fiber.ErrBadRequest)
	}
	details, err := state.GetDB().GetMavenArtifactDetails(repo.Name, groupID, artifactID)
	if err != nil {
		return apiError(c, err)
	}
	deprecated, err := state.GetDB().IsPackageDeprecated(config.RepositoryFormatMaven, repo.Name,
		groupID+":"+artifactID)
	if err != nil {
		return apiError(c, err)
	}
	details.Artifact.Deprecated = deprecated
	user := auth.GetUser(c)
	details.Moderator = user != nil && user.CheckModeratePermission(repo.Name)
	if details.Artifact.ReclaimHoldAt > 0 && !deprecated && !details.Artifact.Mirrored && user != nil && auth.CurrentCredentialKind(c) == "session" {
		domain, err := state.GetDB().GetMavenDomainDetails(details.Artifact.Domain, user.Username)
		if err != nil {
			return apiError(c, err)
		}
		details.CanRequestRestore = domain.Domain.Verified && domain.Domain.Member &&
			domain.Domain.PermissionLevel >= core.MavenPermissionOwner && len(domain.Domain.Locks) == 0
	}
	if user != nil && !strings.EqualFold(user.Username, "guest") {
		details.Member, err = state.GetDB().IsMavenArtifactMember(repo.Name, groupID, artifactID, user.Username)
		if err != nil {
			return apiError(c, err)
		}
		if domain, authErr := AuthorizeArtifact(
			state, user, repo, groupID, artifactID, core.MavenPermissionRead, true); authErr == nil {
			details.Artifact.PermissionLevel = domain.PermissionLevel
			details.Administrator = user.IsManager() || user.CheckUpdatePermission(repo.Name)
			if err := AddPendingPublicationVersions(state, details); err != nil {
				return apiError(c, err)
			}
		} else if user.CheckModeratePermission(repo.Name) {
			if err := AddPendingPublicationVersions(state, details); err != nil {
				return apiError(c, err)
			}
		}
	}
	if err := applyArtifactLocks(state, details); err != nil {
		return apiError(c, err)
	}
	if err := enrichMavenArtifactDetails(state, repo.Name, details); err != nil {
		log.Printf("failed to enrich Maven artifact %s:%s in %s: %v", groupID, artifactID, repo.Name, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(details)
}

func deprecateArtifact(c fiber.Ctx, state *core.AppState) error {
	repo, err := repository(c, state)
	if err != nil {
		return apiError(c, err)
	}
	groupID, artifactID := strings.TrimSpace(c.Query("group")), strings.TrimSpace(c.Query("artifact"))
	if groupID == "" || artifactID == "" {
		return apiError(c, fiber.ErrBadRequest)
	}
	release := repositorygate.AcquireMutation(repo.Name)
	defer release()
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	if _, err := AuthorizeArtifact(state, user, repo, groupID, artifactID,
		core.MavenPermissionManage, true); err != nil {
		return apiError(c, err)
	}
	details, err := state.GetDB().GetMavenArtifactDetails(repo.Name, groupID, artifactID)
	if err != nil || details == nil || details.Artifact == nil {
		return apiError(c, core.ErrMavenArtifactNotFound)
	}
	if details.Artifact.Mirrored {
		return apiError(c, core.ErrMavenPermissionDenied)
	}
	if err := state.GetDB().DeprecatePackage(config.RepositoryFormatMaven, repo.Name,
		groupID+":"+artifactID, time.Now().UnixMilli()); err != nil {
		return apiError(c, err)
	}
	logAudit(c, state, audit.ActionPackageDeprecate,
		fmt.Sprintf("Format: maven, repository: %s, package: %s:%s", repo.Name, groupID, artifactID))
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func updateArtifact(c fiber.Ctx, state *core.AppState) error {
	repo, err := repository(c, state)
	if err != nil {
		return apiError(c, err)
	}
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	groupID, artifactID := strings.TrimSpace(c.Query("group")), strings.TrimSpace(c.Query("artifact"))
	if groupID == "" || artifactID == "" {
		return apiError(c, fiber.ErrBadRequest)
	}
	release := repositorygate.AcquireMutation(repo.Name)
	defer release()
	if err := state.GetDB().EnsurePackageMutable(config.RepositoryFormatMaven, repo.Name,
		groupID+":"+artifactID); err != nil {
		return apiError(c, err)
	}
	if _, err := AuthorizeArtifact(
		state, user, repo, groupID, artifactID, core.MavenPermissionVersion, true); err != nil {
		return apiError(c, err)
	}
	var request updateArtifactRequest
	if err := httpx.ReadJSONLimited(c, &request, maxMavenReadmeRequestBytes); errors.Is(err, fiber.ErrRequestEntityTooLarge) {
		return c.SendStatus(fiber.StatusRequestEntityTooLarge)
	} else if err != nil || (request.Description == nil) == (request.Readme == nil) ||
		request.Description != nil && len(*request.Description) > 4000 ||
		request.Readme != nil && len(*request.Readme) > maxMavenReadmeBytes {
		return apiError(c, fiber.ErrBadRequest)
	}
	if request.Description != nil {
		err = state.GetDB().UpdateMavenArtifactDescription(repo.Name, groupID, artifactID, *request.Description)
	} else {
		err = state.GetDB().UpdateMavenArtifactReadme(repo.Name, groupID, artifactID, *request.Readme)
	}
	if err != nil {
		return apiError(c, err)
	}
	logAudit(c, state, audit.ActionMavenArtifactUpdate, fmt.Sprintf("Repository: %s, artifact: %s:%s", repo.Name, groupID, artifactID))
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func deleteVersion(c fiber.Ctx, state *core.AppState) error {
	repo, err := repository(c, state)
	if err != nil {
		return apiError(c, err)
	}
	user, err := authenticated(c)
	if err != nil {
		return apiError(c, err)
	}
	groupID := strings.TrimSpace(c.Query("group"))
	artifactID := strings.TrimSpace(c.Query("artifact"))
	version := strings.TrimSpace(c.Query("version"))
	if groupID == "" || artifactID == "" || version == "" {
		return apiError(c, fiber.ErrBadRequest)
	}
	if _, err := AuthorizeArtifact(
		state, user, repo, groupID, artifactID, core.MavenPermissionVersion, true); err != nil {
		return apiError(c, err)
	}
	if err := storage.RemoveMavenVersion(state, repo.Name, groupID, artifactID, version); err != nil {
		return apiError(c, err)
	}
	if err := state.GetDB().DeleteMavenVersionMetadata(repo.Name, groupID, artifactID, version); err != nil {
		return apiError(c, err)
	}
	logAudit(c, state, audit.ActionMavenVersionDelete, fmt.Sprintf("Repository: %s, artifact: %s:%s, version: %s", repo.Name, groupID, artifactID, version))
	return c.SendStatus(fiber.StatusNoContent)
}
