/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package ticket exposes support requests, reports, and publication and ownership workflows.
package ticket

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/cargo"
	"renop/internal/service/docker"
	"renop/internal/service/maven"
	"renop/internal/service/npm"
	"renop/internal/service/ticket/notify"
	"renop/internal/storage/repositorygate"
	"renop/internal/utils"

	"github.com/404Setup/RenoP/pkg/pb"
)

const maxReviewRequestBytes = 16 << 10

var ticketMutationLock sync.Mutex

type decisionRequest struct {
	Decision                         string `json:"decision"`
	ReasonCode                       string `json:"reason_code"`
	Reason                           string `json:"reason"`
	AdjustedMaxVersionSizeBytes      *int64 `json:"adjusted_max_version_size_bytes,omitempty"`
	AdjustedMaxDailyTrafficBytes     *int64 `json:"adjusted_max_daily_traffic_bytes,omitempty"`
	AdjustedRetainLatestWorkflowRuns *bool  `json:"adjusted_retain_latest_workflow_runs,omitempty"`
	AdjustedRetainLatestReleases     *bool  `json:"adjusted_retain_latest_releases,omitempty"`
}

func reviewError(c fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	code := "review_failed"
	switch {
	case errors.Is(err, core.ErrTicketClaimRequired):
		status, code = fiber.StatusConflict, "ticket_claim_required"
	case errors.Is(err, core.ErrTicketOccupied):
		status, code = fiber.StatusConflict, "ticket_occupied"
	case errors.Is(err, core.ErrTicketEscalationLimit):
		status, code = fiber.StatusConflict, "ticket_escalation_limit"
	case errors.Is(err, core.ErrResourceLocked):
		status, code = fiber.StatusLocked, "resource_locked"
	case errors.Is(err, fiber.ErrBadRequest):
		status, code = fiber.StatusBadRequest, "invalid_request"
	case errors.Is(err, fiber.ErrUnauthorized):
		status, code = fiber.StatusUnauthorized, "authentication_required"
	case errors.Is(err, core.ErrReviewTaskNotFound):
		status, code = fiber.StatusNotFound, "review_not_found"
	case errors.Is(err, core.ErrReviewTaskExists):
		status, code = fiber.StatusConflict, "review_exists"
	case errors.Is(err, core.ErrReviewTaskConflict):
		status, code = fiber.StatusConflict, "review_decided"
	case errors.Is(err, core.ErrReviewPublicationActive):
		status, code = fiber.StatusConflict, "publication_active"
	case errors.Is(err, core.ErrReviewPublicationSealed):
		status, code = fiber.StatusConflict, "publication_sealed"
	case errors.Is(err, core.ErrReviewFileNotFound):
		status, code = fiber.StatusNotFound, "review_file_not_found"
	case errors.Is(err, core.ErrReviewFileLimit):
		status, code = fiber.StatusTooManyRequests, "review_limit"
	case errors.Is(err, core.ErrReviewInvalidRequest), errors.Is(err, core.ErrNativeInvalid), errors.Is(err, core.ErrNativeSignature):
		status, code = fiber.StatusBadRequest, "invalid_request"
	case errors.Is(err, core.ErrReviewPermissionDenied), errors.Is(err, core.ErrSuperTeamBindingPermission), errors.Is(err, core.ErrNativePermission):
		status, code = fiber.StatusForbidden, "review_permission"
	case errors.Is(err, core.ErrReviewTransferRestricted):
		status, code = fiber.StatusConflict, "transfer_restricted"
	case errors.Is(err, core.ErrReviewResourceConflict):
		status, code = fiber.StatusConflict, "resource_changed"
	case errors.Is(err, core.ErrPackageDeprecated):
		status, code = fiber.StatusConflict, "package_deprecated"
	case errors.Is(err, core.ErrResourceLocked):
		status, code = fiber.StatusLocked, "resource_locked"
	case errors.Is(err, core.ErrMavenDomainClosed):
		status, code = fiber.StatusConflict, "maven_domain_closed"
	case errors.Is(err, core.ErrSuperTeamBindingMismatch):
		status, code = fiber.StatusBadRequest, "super_team_mismatch"
	case errors.Is(err, docker.ErrUpstreamImageProbeUnavailable):
		status, code = fiber.StatusServiceUnavailable, "service_unavailable"
	case errors.Is(err, core.ErrDatabaseUnavailable):
		status, code = fiber.StatusServiceUnavailable, "service_unavailable"
	}
	c.Set("X-Renop-Error-Code", code)
	return c.Status(status).SendString(code)
}

func reviewPackageFormat(resourceType string) string {
	switch resourceType {
	case core.ReviewResourceCargoPackage:
		return config.RepositoryFormatCargo
	case core.ReviewResourceNPMPackage:
		return config.RepositoryFormatNPM
	case core.ReviewResourceDockerImage:
		return config.RepositoryFormatDocker
	case core.ReviewResourceMavenArtifact:
		return config.RepositoryFormatMaven
	default:
		return ""
	}
}

func currentUser(c fiber.Ctx) (string, bool, error) {
	user := auth.GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return "", false, fiber.ErrUnauthorized
	}
	if auth.CurrentCredentialKind(c) != "session" || auth.CurrentSessionToken(c) == "" || c.Cookies("renop_session") != auth.CurrentSessionToken(c) {
		return "", false, core.ErrReviewPermissionDenied
	}
	return user.Username, user.IsManager(), nil
}

func normalizeTransferRequest(request *core.SuperTeamTransferRequest) bool {
	if request == nil {
		return false
	}
	request.ResourceType = strings.ToLower(strings.TrimSpace(request.ResourceType))
	request.Repository = strings.ToLower(strings.TrimSpace(request.Repository))
	request.ResourceKey = strings.TrimSpace(request.ResourceKey)
	switch request.ResourceType {
	case core.ReviewResourceDockerImage:
		value, valid := docker.NormalizeImageName(request.ResourceKey)
		request.ResourceKey = value
		return valid && utils.IsValidRepositoryName(request.Repository)
	case core.ReviewResourceNPMPackage:
		value, valid := npm.NormalizePackageName(request.ResourceKey)
		request.ResourceKey = value
		return valid && utils.IsValidRepositoryName(request.Repository)
	case core.ReviewResourceCargoPackage:
		value, valid := cargo.NormalizeCrateName(request.ResourceKey)
		request.ResourceKey = value
		return valid && utils.IsValidRepositoryName(request.Repository)
	case core.ReviewResourceMavenDomain:
		value, err := maven.NormalizeDomain(request.ResourceKey)
		request.ResourceKey = value
		request.Repository = ""
		return err == nil
	case core.ReviewResourceMavenArtifact:
		separator := strings.LastIndexByte(request.ResourceKey, ':')
		if separator <= 0 || separator == len(request.ResourceKey)-1 ||
			!utils.IsValidRepositoryName(request.Repository) {
			return false
		}
		groupID, err := maven.NormalizeDomain(request.ResourceKey[:separator])
		artifactID := strings.TrimSpace(request.ResourceKey[separator+1:])
		if err != nil || artifactID == "" || len(artifactID) > 255 || strings.ContainsAny(artifactID, "\x00\r\n/:\\") {
			return false
		}
		request.ResourceKey = groupID + ":" + artifactID
		return true
	default:
		return false
	}
}

func validReviewResourceType(value string) bool {
	switch value {
	case core.ReviewResourceDockerImage, core.ReviewResourceNPMPackage, core.ReviewResourceCargoPackage,
		core.ReviewResourceMavenArtifact, core.ReviewResourceMavenDomain, core.ReviewResourceNativePackage:
		return true
	default:
		return false
	}
}

func logReviewAudit(c fiber.Ctx, state *core.AppState, action, details string) {
	username, operator, method, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, AuthMethod: method, SessionID: sessionID,
		IP: ip, Action: action, Details: details, CreatedAt: time.Now().UnixMilli(),
	})
}

func createTransfer(c fiber.Ctx, state *core.AppState) error {
	username, administrator, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	var pbReq pb.SuperTeamTransferReviewRequest
	if err := protohttp.ReadLimit(c, &pbReq, maxReviewRequestBytes); err != nil {
		return reviewError(c, fiber.ErrBadRequest)
	}
	request := pbconv.ToSuperTeamTransferRequest(&pbReq)
	if !normalizeTransferRequest(&request) {
		return reviewError(c, fiber.ErrBadRequest)
	}
	if !administrator && request.Repository != "" {
		administrator = auth.GetUser(c).CheckUpdatePermission(request.Repository)
	}
	if format := reviewPackageFormat(request.ResourceType); format != "" {
		release := repositorygate.AcquireMutation(request.Repository)
		defer release()
		if err := state.GetDB().EnsurePackageMutable(format, request.Repository, request.ResourceKey); err != nil {
			return reviewError(c, err)
		}
	}
	task, err := state.GetDB().CreateSuperTeamTransferReview(
		request, username, administrator, time.Now().UnixMilli())
	if err != nil {
		return reviewError(c, err)
	}
	ticketnotify.DeliverTask(state, task)
	logReviewAudit(c, state, audit.ActionReviewRequest,
		fmt.Sprintf("Type: %s, repository: %s, resource: %s, team: %s",
			task.ResourceType, task.Repository, task.ResourceName, task.ReviewTeamPrefix))
	c.Set(fiber.HeaderLocation, "/api/tickets/"+task.ID)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.WriteStatus(c, fiber.StatusCreated, pbconv.FromReviewTask(task))
}

func createMavenRestore(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	session := auth.CurrentSessionToken(c)
	if session == "" || c.Cookies("renop_session") != session {
		return reviewError(c, core.ErrReviewPermissionDenied)
	}
	var pbReq pb.SuperTeamTransferReviewRequest
	if err := protohttp.ReadLimit(c, &pbReq, maxReviewRequestBytes); err != nil {
		return reviewError(c, fiber.ErrBadRequest)
	}
	request := pbconv.ToSuperTeamTransferRequest(&pbReq)
	if request.ResourceType != core.ReviewResourceMavenArtifact || !normalizeTransferRequest(&request) {
		return reviewError(c, fiber.ErrBadRequest)
	}
	repo := state.Inner.Config.Load().Maven.Repositories[request.Repository]
	if repo == nil || repo.NormalizedFormat() != config.RepositoryFormatMaven {
		return reviewError(c, core.ErrReviewResourceConflict)
	}
	separator := strings.LastIndexByte(request.ResourceKey, ':')
	release := repositorygate.AcquireAllMigrations()
	task, err := state.GetDB().CreateMavenRestoreReview(request.Repository, request.ResourceKey[:separator],
		request.ResourceKey[separator+1:], username, session, time.Now().UnixMilli())
	release()
	if err != nil {
		return reviewError(c, err)
	}
	ticketnotify.DeliverTask(state, task)
	logReviewAudit(c, state, audit.ActionReviewRequest, "Restore reclaimed Maven artifact: "+task.Repository+"/"+task.ResourceKey)
	c.Set(fiber.HeaderLocation, "/api/tickets/"+task.ID)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.WriteStatus(c, fiber.StatusCreated, pbconv.FromReviewTask(task))
}

func listTasks(c fiber.Ctx, state *core.AppState) error {
	username, administrator, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		return reviewError(c, fiber.ErrBadRequest)
	}
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil || offset < 0 {
		return reviewError(c, fiber.ErrBadRequest)
	}
	view := strings.ToLower(strings.TrimSpace(c.Query("view", "reviewer")))
	if view != "reviewer" && view != "requested" {
		return reviewError(c, fiber.ErrBadRequest)
	}
	status := strings.ToLower(strings.TrimSpace(c.Query("status", "all")))
	if !core.ValidTicketStatus(status) {
		return reviewError(c, fiber.ErrBadRequest)
	}
	types := make([]string, 0, 5)
	for value := range strings.SplitSeq(c.Query("types"), ",") {
		if value = strings.ToLower(strings.TrimSpace(value)); value != "" {
			if !validReviewResourceType(value) && !slices.Contains([]string{"support", "user", "superteam", "maven-domain", "maven", "cargo", "npm", "docker"}, value) {
				return reviewError(c, fiber.ErrBadRequest)
			}
			types = append(types, value)
		}
	}
	moderatedRepositories := make([]string, 0)
	moderateAll := false
	if !administrator {
		user := auth.GetUser(c)
		if user != nil {
			moderateAll, moderatedRepositories = user.ModerationScope()
		}
	}
	tasks, total, err := state.GetDB().ListReviewTasks(core.ReviewTaskListOptions{
		Username: username, RequestedView: view == "requested", Administrator: administrator, ResourceTypes: types,
		ModerateAll: moderateAll, ModeratedRepositories: moderatedRepositories,
		TicketStatus: status, Limit: limit, Offset: offset,
	})
	if err != nil {
		return reviewError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromReviewTaskList(tasks, int64(total), limit, offset))
}

func decideTask(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	var pbReq pb.ReviewDecisionRequest
	if err := protohttp.ReadLimit(c, &pbReq, maxReviewRequestBytes); err != nil {
		return reviewError(c, fiber.ErrBadRequest)
	}
	request := decisionRequest{
		Decision:                         pbReq.Decision,
		ReasonCode:                       pbReq.ReasonCode,
		Reason:                           pbReq.Reason,
		AdjustedMaxVersionSizeBytes:      pbReq.AdjustedMaxVersionSizeBytes,
		AdjustedMaxDailyTrafficBytes:     pbReq.AdjustedMaxDailyTrafficBytes,
		AdjustedRetainLatestWorkflowRuns: pbReq.AdjustedRetainLatestWorkflowRuns,
		AdjustedRetainLatestReleases:     pbReq.AdjustedRetainLatestReleases,
	}
	ticketMutationLock.Lock()
	defer ticketMutationLock.Unlock()
	visible, err := state.GetDB().GetTicket(c.Params("id"), username)
	if err != nil {
		return reviewError(c, err)
	}
	if visible.Status != core.ReviewStatusPending {
		return reviewError(c, core.ErrReviewTaskConflict)
	}
	if !slices.Contains(visible.Actions, "decision") {
		if visible.AssigneeID == "" && !slices.Contains(visible.Actions, "claim") {
			return reviewError(c, core.ErrReviewPermissionDenied)
		}
		return reviewError(c, core.ErrTicketClaimRequired)
	}
	existing, err := state.GetDB().GetReviewTask(c.Params("id"))
	if err != nil {
		return reviewError(c, err)
	}
	var task *core.ReviewTask
	if existing.Kind == core.ReviewKindPublication {
		task, err = decidePublicationTask(c, state, username, existing, request)
	} else if existing.Kind == core.ReviewKindMavenRestore {
		release := repositorygate.AcquireAllMigrations()
		task, err = state.GetDB().DecideReviewTask(existing.ID, username, request.Decision, request.Reason, time.Now().UnixMilli())
		release()
	} else if existing.Kind == core.ReviewKindGitRepoRegistration || existing.Kind == core.ReviewKindGitRepoQuota {
		task, err = decideGitRepoTask(c, state, username, existing, request)
	} else {
		task, err = state.GetDB().DecideReviewTask(
			existing.ID, username, request.Decision, request.Reason, time.Now().UnixMilli())
	}
	if err != nil {
		if task != nil && errors.Is(err, core.ErrReviewResourceConflict) {
			if task.Status != core.ReviewStatusPending {
				ticketnotify.DeliverDecision(state, task)
			}
			visible, viewErr := state.GetDB().GetTicket(task.ID, username)
			if viewErr != nil {
				return reviewError(c, viewErr)
			}
			c.Set("X-Renop-Error-Code", "resource_changed")
			return protohttp.WriteStatus(c, fiber.StatusConflict, pbconv.FromReviewTask(visible))
		}
		return reviewError(c, err)
	}
	forwarded := existing.Kind == core.ReviewKindPublication && existing.ReviewTeamPrefix != "" &&
		task.Status == core.ReviewStatusPending && task.ReviewTeamPrefix == ""
	if forwarded {
		ticketnotify.DeliverPendingTransition(state, task)
	} else {
		ticketnotify.DeliverDecision(state, task)
	}
	logReviewAudit(c, state, audit.ActionReviewDecision,
		fmt.Sprintf("Review: %s, decision: %s, type: %s", task.ID, task.Status, task.ResourceType))
	if forwarded {
		// The successful handoff can remove the actor's access to the next stage.
		task.Actions = nil
		task.Assignee, task.EscalatedBy, task.DecidedBy = "", "", ""
		return protohttp.Write(c, pbconv.FromReviewTask(task))
	}
	return getTask(c, state)
}

func cancelTask(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	ticketMutationLock.Lock()
	defer ticketMutationLock.Unlock()
	task, err := state.GetDB().CancelReviewTask(c.Params("id"), username, time.Now().UnixMilli())
	if err != nil {
		return reviewError(c, err)
	}
	ticketnotify.DeliverDecision(state, task)
	logSupportAudit(c, state, task, audit.ActionReviewCancel, "Ticket: "+task.ID)
	return getTask(c, state)
}

// SetupRoutes registers cookie-session ticket and workflow APIs.
func SetupRoutes(router fiber.Router, state *core.AppState) {
	base := router.Group("/tickets", ticketAdmission(state))
	base.Get("", func(c fiber.Ctx) error { return listTasks(c, state) })
	base.Post("", func(c fiber.Ctx) error { return createTask(c, state) })
	base.Get("/:id", func(c fiber.Ctx) error { return getTask(c, state) })
	base.Post("/:id/action", func(c fiber.Ctx) error { return transitionTask(c, state) })
	base.Post("/super-team-transfers", func(c fiber.Ctx) error { return createTransfer(c, state) })
	base.Post("/maven-restorations", func(c fiber.Ctx) error { return createMavenRestore(c, state) })
	base.Get("/:id/files", func(c fiber.Ctx) error { return reviewFiles(c, state) })
	base.Get("/:id/files/:file_id", func(c fiber.Ctx) error { return downloadReviewFile(c, state) })
	base.Post("/:id/decision", func(c fiber.Ctx) error { return decideTask(c, state) })
	base.Post("/:id/close", func(c fiber.Ctx) error { return closeTask(c, state) })
	base.Get("/:id/messages", func(c fiber.Ctx) error { return listMessages(c, state) })
	base.Post("/:id/messages", func(c fiber.Ctx) error { return createMessage(c, state) })
	base.Delete("/:id", func(c fiber.Ctx) error { return cancelTask(c, state) })
}
