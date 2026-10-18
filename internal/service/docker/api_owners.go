/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package docker

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/utils"
	"renop/pkg/id"
)

// ListDockerOwnersAPI handles GET /api/docker/repositories/:repo_name/owners?image=...
func ListDockerOwnersAPI(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	imageName := strings.Trim(c.Query("image"), "/")
	if !utils.IsValidRepositoryName(repoName) || imageName == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid parameters")
	}

	cfg := state.Inner.Config.Load()
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists || repo.NormalizedFormat() != config.RepositoryFormatDocker {
		return c.Status(fiber.StatusNotFound).SendString("Repository not found")
	}

	user := auth.GetUser(c)
	if !CanReadDocker(state, user, repo, repoName+"/"+imageName) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}

	members, err := db.ListDockerMembers(repoName, imageName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to list members")
	}

	c.Set(fiber.HeaderContentType, "application/json; charset=utf-8")
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"users": members,
	})
}

type dockerInviteRequest struct {
	Users []string `json:"users"`
	Level int      `json:"level"`
}

// InviteDockerOwnersAPI handles POST /api/docker/repositories/:repo_name/owners?image=...
func InviteDockerOwnersAPI(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	imageName := strings.Trim(c.Query("image"), "/")
	if !utils.IsValidRepositoryName(repoName) || imageName == "" {
		return dockerAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid parameters")
	}

	cfg := state.Inner.Config.Load()
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists || repo.NormalizedFormat() != config.RepositoryFormatDocker {
		return dockerAPIError(c, fiber.StatusNotFound, "repository_not_found", "Repository not found")
	}

	db := state.GetDB()
	if db == nil {
		return dockerAPIError(c, fiber.StatusServiceUnavailable, "service_unavailable", "Database unavailable")
	}
	if err := ensureDockerImageMutable(state, repoName, imageName); err != nil {
		return dockerImageMutationError(c, err)
	}

	user := auth.GetUser(c)
	isAdmin := user.IsManager() || user.CheckUpdatePermission(repoName)
	memberLevel, err := db.GetDockerMemberLevel(repoName, imageName, user.Username)
	if err != nil {
		return dockerAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to inspect member permission")
	}
	canManage := isAdmin || memberLevel >= core.DockerPermissionTeam
	if !canManage {
		return dockerAPIError(c, fiber.StatusForbidden, "permission_denied", "Forbidden")
	}

	var req dockerInviteRequest
	if err := c.Bind().Body(&req); err != nil || len(req.Users) == 0 || len(req.Users) > 20 {
		return dockerAPIError(c, fiber.StatusBadRequest, "invalid_request", "Choose between 1 and 20 members to invite")
	}

	if req.Level < core.DockerPermissionRead || req.Level > core.DockerPermissionOwner {
		return dockerAPIError(c, fiber.StatusBadRequest, "invalid_permission_level", "Permission level must be between 0 and 4")
	}

	if isAdmin {
		validUsers := make([]string, 0, len(req.Users))
		seen := make(map[string]struct{}, len(req.Users))
		for _, candidate := range req.Users {
			recipient := strings.ToLower(strings.TrimSpace(candidate))
			if recipient == "" || len(recipient) > 255 {
				continue
			}
			if _, dup := seen[recipient]; dup {
				continue
			}
			seen[recipient] = struct{}{}

			token, err := db.GetTokenByName(recipient)
			if err != nil || token == nil {
				return dockerAPIError(c, fiber.StatusBadRequest, "user_not_found", fmt.Sprintf("User %s does not exist", recipient))
			}
			validUsers = append(validUsers, recipient)
		}

		if len(validUsers) == 0 {
			return dockerAPIError(c, fiber.StatusBadRequest, "invalid_request", "No valid recipients provided")
		}

		if err := db.ForceAddDockerMembers(repoName, imageName, user.Username, validUsers, req.Level); err != nil {
			if errors.Is(err, core.ErrDockerMemberExists) {
				return dockerAPIError(c, fiber.StatusConflict, "member_exists", "User is already a member of this image team")
			}
			return dockerAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to add members directly")
		}

		logDockerAudit(c, state, audit.ActionDockerTeamAdd, fmt.Sprintf("Repository: %s, image: %s, members: %d, level: L%d", repoName, imageName, len(validUsers), req.Level))

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"ok":      true,
			"message": fmt.Sprintf("Added %d user(s) to %s", len(validUsers), imageName),
		})
	}

	now := time.Now().UnixMilli()
	invitations := make([]*core.DockerInvitation, 0, len(req.Users))
	messages := make([]*core.UserMessage, 0, len(req.Users))
	seen := make(map[string]struct{}, len(req.Users))

	for _, candidate := range req.Users {
		recipient := strings.ToLower(strings.TrimSpace(candidate))
		if recipient == "" || len(recipient) > 255 {
			continue
		}
		if recipient == strings.ToLower(user.Username) {
			return dockerAPIError(c, fiber.StatusBadRequest, "cannot_invite_self", "Cannot invite yourself")
		}
		if _, dup := seen[recipient]; dup {
			continue
		}
		seen[recipient] = struct{}{}

		token, err := db.GetTokenByName(recipient)
		if err != nil || token == nil {
			return dockerAPIError(c, fiber.StatusBadRequest, "user_not_found", fmt.Sprintf("User %s does not exist", recipient))
		}

		invID := id.New()
		payloadBytes, _ := json.MarshalOf(fiber.Map{
			"repository": repoName,
			"image":      imageName,
			"inviter":    user.Username,
			"level":      req.Level,
		})

		invitations = append(invitations, &core.DockerInvitation{
			ID:         invID,
			Repository: repoName,
			ImageName:  imageName,
			Inviter:    user.Username,
			Recipient:  recipient,
			Level:      req.Level,
			CreatedAt:  now,
		})

		messages = append(messages, &core.UserMessage{
			ID:           invID,
			Recipient:    recipient,
			Sender:       strings.ToLower(user.Username),
			Kind:         "docker_image_invite",
			Severity:     "info",
			Title:        "Docker container image invitation",
			Body:         fmt.Sprintf("%s invited you to collaborate on %s with L%d permission.", user.Username, imageName, req.Level),
			Payload:      payloadBytes,
			ActionKind:   "docker_image_invite",
			ActionStatus: core.MessageActionPending,
			CreatedAt:    now,
			ExpiresAt:    now + 7*24*3600*1000,
		})
	}

	if len(invitations) == 0 {
		return dockerAPIError(c, fiber.StatusBadRequest, "invalid_request", "No valid recipients provided")
	}

	if err := db.CreateDockerInvitations(invitations, messages); err != nil {
		if errors.Is(err, core.ErrDockerPermissionDenied) {
			return dockerAPIError(c, fiber.StatusForbidden, "permission_denied", "Permission denied")
		}
		if errors.Is(err, core.ErrDockerMemberExists) {
			return dockerAPIError(c, fiber.StatusConflict, "member_exists", "User is already a member of this image team")
		}
		if errors.Is(err, core.ErrDockerInvitationExists) {
			return dockerAPIError(c, fiber.StatusConflict, "invitation_pending", "An active invitation is already pending for this user")
		}
		return dockerAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to create invitations")
	}

	logDockerAudit(c, state, audit.ActionDockerTeamInvite, fmt.Sprintf("Repository: %s, image: %s, recipients: %d, level: L%d", repoName, imageName, len(invitations), req.Level))

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": fmt.Sprintf("Invited %d user(s) to %s", len(invitations), imageName),
	})
}

type dockerLevelRequest struct {
	Level int `json:"level"`
}

func resolveDockerMemberReference(db core.StateDB, reference string) (string, error) {
	reference = strings.TrimSpace(reference)
	if id.Validate(reference) != nil {
		return reference, nil
	}
	profile, err := db.GetUserProfileByID(reference)
	if err != nil {
		return "", err
	}
	return profile.Username, nil
}

// SetDockerOwnerLevelAPI handles PUT /api/docker/repositories/:repo_name/owners/:username?image=...
func SetDockerOwnerLevelAPI(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	targetReference := strings.TrimSpace(c.Params("username"))
	imageName := strings.Trim(c.Query("image"), "/")

	if !utils.IsValidRepositoryName(repoName) || imageName == "" || targetReference == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid parameters")
	}

	cfg := state.Inner.Config.Load()
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists || repo.NormalizedFormat() != config.RepositoryFormatDocker {
		return c.Status(fiber.StatusNotFound).SendString("Repository not found")
	}

	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	if err := ensureDockerImageMutable(state, repoName, imageName); err != nil {
		return dockerImageMutationError(c, err)
	}
	targetUsername, err := resolveDockerMemberReference(db, targetReference)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("Member not found")
	}

	user := auth.GetUser(c)
	isAdmin := user.IsManager() || user.CheckUpdatePermission(repoName)
	memberLevel, err := db.GetDockerMemberLevel(repoName, imageName, user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to inspect member permission")
	}
	canManage := isAdmin || memberLevel >= core.DockerPermissionTeam
	if !canManage {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	var req dockerLevelRequest
	if err := c.Bind().Body(&req); err != nil || req.Level < core.DockerPermissionRead || req.Level > core.DockerPermissionOwner {
		return c.Status(fiber.StatusBadRequest).SendString("Permission level must be between 0 and 4")
	}

	actor := user.Username
	if isAdmin && !(req.Level == core.DockerPermissionOwner && memberLevel == core.DockerPermissionOwner &&
		!strings.EqualFold(targetUsername, user.Username)) {
		actor = ""
	}

	if err := db.SetDockerMemberLevel(repoName, imageName, actor, targetUsername, req.Level); err != nil {
		if errors.Is(err, core.ErrDockerLastFullMember) || errors.Is(err, core.ErrDockerOwnerCannotLeave) {
			return c.Status(fiber.StatusBadRequest).SendString("Cannot demote the last L4 owner of this image")
		}
		if errors.Is(err, core.ErrDockerPermissionDenied) {
			return c.Status(fiber.StatusForbidden).SendString("Only the current L4 owner can transfer ownership")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update member level")
	}

	logDockerAudit(c, state, audit.ActionDockerTeamLevel, fmt.Sprintf("Repository: %s, image: %s, member: %s, level: L%d", repoName, imageName, targetUsername, req.Level))

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "Permission level updated",
	})
}

// RemoveDockerOwnerAPI handles DELETE /api/docker/repositories/:repo_name/owners/:username?image=...
func RemoveDockerOwnerAPI(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	targetReference := strings.TrimSpace(c.Params("username"))
	imageName := strings.Trim(c.Query("image"), "/")

	if !utils.IsValidRepositoryName(repoName) || imageName == "" || targetReference == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid parameters")
	}

	cfg := state.Inner.Config.Load()
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists || repo.NormalizedFormat() != config.RepositoryFormatDocker {
		return c.Status(fiber.StatusNotFound).SendString("Repository not found")
	}

	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	if err := ensureDockerImageMutable(state, repoName, imageName); err != nil {
		return dockerImageMutationError(c, err)
	}
	targetUsername, err := resolveDockerMemberReference(db, targetReference)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("Member not found")
	}

	user := auth.GetUser(c)
	isAdmin := user.IsManager() || user.CheckUpdatePermission(repoName)
	imageExists, _, _, member, memberLevel, err := db.GetDockerImageAccess(repoName, imageName, user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to inspect member permission")
	}
	if !imageExists {
		return c.Status(fiber.StatusNotFound).SendString("Image not found")
	}
	isSelf := strings.EqualFold(targetUsername, user.Username)
	canManage := isAdmin || memberLevel >= core.DockerPermissionTeam || (isSelf && member)
	if !canManage {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	actor := user.Username
	if isAdmin && !isSelf {
		actor = ""
	}

	if err := db.RemoveDockerMember(repoName, imageName, actor, targetUsername); err != nil {
		if errors.Is(err, core.ErrDockerLastFullMember) {
			return c.Status(fiber.StatusBadRequest).SendString("Cannot remove the last L4 owner of this image")
		}
		if errors.Is(err, core.ErrDockerOwnerCannotLeave) {
			return c.Status(fiber.StatusBadRequest).SendString("L4 owners must transfer ownership before leaving")
		}
		if errors.Is(err, core.ErrDockerPermissionDenied) {
			return c.Status(fiber.StatusForbidden).SendString("Forbidden")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to remove member")
	}

	logDockerAudit(c, state, audit.ActionDockerTeamRemove, fmt.Sprintf("Repository: %s, image: %s, member: %s", repoName, imageName, targetUsername))

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "Member removed",
	})
}

// SearchDockerUsersAPI handles GET /api/docker/repositories/:repo_name/users/search?q=...
func SearchDockerUsersAPI(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	query := strings.TrimSpace(c.Query("q"))
	if !utils.IsValidRepositoryName(repoName) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid parameters")
	}

	user := auth.GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}

	users, err := db.SearchTokenNames(query, 10, time.Now().UnixMilli(), user.CanViewPrivateProfiles())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to search users")
	}

	return protohttp.Write(c, pbconv.FromUserSearch(users))
}

// RespondDockerInvitationAPI handles POST /api/docker/repositories/:repo_name/invitations/:id/:decision
func RespondDockerInvitationAPI(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	invitationID := strings.TrimSpace(c.Params("id"))
	decision := strings.ToLower(strings.TrimSpace(c.Params("decision")))

	if !utils.IsValidRepositoryName(repoName) || invitationID == "" || (decision != "accept" && decision != "reject") {
		return dockerAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid parameters")
	}

	user := auth.GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return dockerAPIError(c, fiber.StatusUnauthorized, "authentication_required", "Authentication required")
	}

	db := state.GetDB()
	if db == nil {
		return dockerAPIError(c, fiber.StatusServiceUnavailable, "service_unavailable", "Database unavailable")
	}

	accept := decision == "accept"
	now := time.Now().UnixMilli()
	if err := db.RespondDockerInvitation(invitationID, user.Username, repoName, accept, now); err != nil {
		if errors.Is(err, core.ErrDockerInvitationInvalid) {
			return dockerAPIError(c, fiber.StatusBadRequest, "invitation_invalid", "Invitation is invalid or has expired")
		}
		return dockerAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to process invitation response")
	}

	action := audit.ActionDockerInviteReject
	if decision == "accept" {
		action = audit.ActionDockerInviteAccept
	}
	logDockerAudit(c, state, action, fmt.Sprintf("Repository: %s, invitation: %s", repoName, invitationID))

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": fmt.Sprintf("Invitation %sed", decision),
	})
}
