/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package npm

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/storage/repositorygate"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"
)

type inviteRequest struct {
	Users []string `json:"users"`
	Level int      `json:"level"`
}

func teamAccess(state *core.AppState, repo *config.Repository, packageName string, user *config.User) (
	administrator bool, member bool, level int, err error,
) {
	username := ""
	if user != nil {
		administrator = user.IsManager() || user.CheckUpdatePermission(repo.Name)
		username = user.Username
	}
	_, _, _, member, level, err = state.GetDB().GetNPMPackageAccess(repo.Name, packageName, username)
	if err == nil && !member && (user == nil || !user.CheckModeratePermission(repo.Name)) {
		var locks []*core.ResourceLock
		locks, err = state.GetDB().GetResourceLocks(npmLockTarget(repo.Name, packageName, ""), false)
		if core.ReadLocked(locks) {
			err = core.ErrNPMPermissionDenied
		}
	}
	return administrator, member, level, err
}

func listMembersAPI(c fiber.Ctx, state *core.AppState) error {
	repo, err := npmRepository(c, state)
	packageName, valid := npmPackageQuery(c)
	if err != nil || !valid {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid npm package")
	}
	user := auth.GetUser(c)
	administrator, _, level, err := teamAccess(state, repo, packageName, user)
	if err != nil || !administrator && level < core.NPMPermissionTeam {
		return npmAPIError(c, fiber.StatusForbidden, "permission_denied", "Package team permission is required")
	}
	members, err := state.GetDB().ListNPMMembers(repo.Name, packageName)
	if err != nil {
		return npmAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to list npm package members")
	}
	return c.JSON(fiber.Map{"users": members})
}

func inviteMembersAPI(c fiber.Ctx, state *core.AppState) error {
	repo, err := npmRepository(c, state)
	packageName, valid := npmPackageQuery(c)
	if err != nil || !valid {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid npm package")
	}
	release, err := beginNPMPackageMutation(state, repo, packageName)
	if err != nil {
		return npmManagementError(c, err)
	}
	defer release()
	var request inviteRequest
	if err := httpx.ReadJSONLimited(c, &request, 8192); err != nil || len(request.Users) == 0 || len(request.Users) > 20 ||
		request.Level < core.NPMPermissionRead || request.Level > core.NPMPermissionOwner {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Choose 1 to 20 users and an L0-L4 permission")
	}
	user := auth.GetUser(c)
	administrator, _, level, err := teamAccess(state, repo, packageName, user)
	if err != nil || !administrator && level < core.NPMPermissionTeam {
		return npmAPIError(c, fiber.StatusForbidden, "permission_denied", "Package team permission is required")
	}
	validUsers := make([]string, 0, len(request.Users))
	seen := make(map[string]struct{}, len(request.Users))
	for _, candidate := range request.Users {
		recipient := strings.ToLower(strings.TrimSpace(candidate))
		if recipient == "" || len(recipient) > 255 {
			continue
		}
		if _, duplicate := seen[recipient]; duplicate {
			continue
		}
		seen[recipient] = struct{}{}
		if token, lookupErr := state.GetDB().GetTokenByName(recipient); lookupErr != nil || token == nil {
			return npmAPIError(c, fiber.StatusBadRequest, "user_not_found", "Invited user does not exist")
		}
		validUsers = append(validUsers, recipient)
	}
	if len(validUsers) == 0 {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "No valid users were provided")
	}
	if administrator {
		if err := state.GetDB().ForceAddNPMMembers(repo.Name, packageName, user.Username, validUsers, request.Level); err != nil {
			return npmManagementError(c, err)
		}
		logNPMAudit(c, state, audit.ActionNPMTeamAdd,
			fmt.Sprintf("Repository: %s, package: %s, members: %d, level: L%d", repo.Name, packageName, len(validUsers), request.Level))
		return protohttp.Write(c, pb.StatusOkSuccess())
	}
	now := time.Now().UnixMilli()
	invitations := make([]*core.NPMInvitation, 0, len(validUsers))
	messages := make([]*core.UserMessage, 0, len(validUsers))
	for _, recipient := range validUsers {
		if strings.EqualFold(recipient, user.Username) {
			return npmAPIError(c, fiber.StatusBadRequest, "cannot_invite_self", "Cannot invite yourself")
		}
		id := id.New()
		payload, _ := json.MarshalOf(fiber.Map{
			"repository": repo.Name, "package": packageName, "inviter": user.Username, "level": request.Level,
		})
		invitations = append(invitations, &core.NPMInvitation{
			ID: id, Repository: repo.Name, Package: packageName, Inviter: user.Username,
			Recipient: recipient, Level: request.Level, CreatedAt: now,
		})
		messages = append(messages, &core.UserMessage{
			ID: id, Recipient: recipient, Sender: strings.ToLower(user.Username), Kind: "npm_package_invite",
			Severity: "info", Title: "npm package invitation",
			Body:    fmt.Sprintf("%s invited you to collaborate on %s with L%d permission.", user.Username, packageName, request.Level),
			Payload: payload, ActionKind: "npm_package_invite", ActionStatus: core.MessageActionPending,
			CreatedAt: now, ExpiresAt: now + 7*24*3600*1000,
		})
	}
	if err := state.GetDB().CreateNPMInvitations(invitations, messages); err != nil {
		if errors.Is(err, core.ErrNPMInvitationExists) {
			return npmAPIError(c, fiber.StatusConflict, "invitation_pending", "An invitation is already pending")
		}
		return npmManagementError(c, err)
	}
	logNPMAudit(c, state, audit.ActionNPMTeamInvite,
		fmt.Sprintf("Repository: %s, package: %s, recipients: %d, level: L%d", repo.Name, packageName, len(invitations), request.Level))
	return protohttp.Write(c, pb.StatusOkSuccess())
}

type levelRequest struct {
	Level int `json:"level"`
}

func resolveMemberReference(db core.StateDB, reference string) (string, error) {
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

func setMemberLevelAPI(c fiber.Ctx, state *core.AppState) error {
	repo, err := npmRepository(c, state)
	packageName, valid := npmPackageQuery(c)
	target, resolveErr := resolveMemberReference(state.GetDB(), c.Params("username"))
	if err != nil || !valid || resolveErr != nil {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid npm package member")
	}
	release, err := beginNPMPackageMutation(state, repo, packageName)
	if err != nil {
		return npmManagementError(c, err)
	}
	defer release()
	var request levelRequest
	if err := httpx.ReadJSONLimited(c, &request, 1024); err != nil ||
		request.Level < core.NPMPermissionRead || request.Level > core.NPMPermissionOwner {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Permission must be between L0 and L4")
	}
	user := auth.GetUser(c)
	administrator, _, level, err := teamAccess(state, repo, packageName, user)
	if err != nil || !administrator && level < core.NPMPermissionTeam {
		return npmAPIError(c, fiber.StatusForbidden, "permission_denied", "Package team permission is required")
	}
	actor := user.Username
	if administrator {
		actor = ""
	}
	if err := state.GetDB().SetNPMMemberLevel(repo.Name, packageName, actor, target, request.Level); err != nil {
		return npmManagementError(c, err)
	}
	logNPMAudit(c, state, audit.ActionNPMTeamLevel,
		fmt.Sprintf("Repository: %s, package: %s, member: %s, level: L%d", repo.Name, packageName, target, request.Level))
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func removeMemberAPI(c fiber.Ctx, state *core.AppState) error {
	repo, err := npmRepository(c, state)
	packageName, valid := npmPackageQuery(c)
	target, resolveErr := resolveMemberReference(state.GetDB(), c.Params("username"))
	if err != nil || !valid || resolveErr != nil {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid npm package member")
	}
	release, err := beginNPMPackageMutation(state, repo, packageName)
	if err != nil {
		return npmManagementError(c, err)
	}
	defer release()
	user := auth.GetUser(c)
	administrator, member, level, err := teamAccess(state, repo, packageName, user)
	isSelf := strings.EqualFold(target, user.Username)
	if err != nil || !administrator && level < core.NPMPermissionTeam && !(isSelf && member) {
		return npmAPIError(c, fiber.StatusForbidden, "permission_denied", "Package team permission is required")
	}
	actor := user.Username
	if administrator && !isSelf {
		actor = ""
	}
	if err := state.GetDB().RemoveNPMMember(repo.Name, packageName, actor, target); err != nil {
		return npmManagementError(c, err)
	}
	logNPMAudit(c, state, audit.ActionNPMTeamRemove,
		"Repository: "+repo.Name+", package: "+packageName+", member: "+target)
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func searchUsersAPI(c fiber.Ctx, state *core.AppState) error {
	repo, err := npmRepository(c, state)
	packageName, valid := npmPackageQuery(c)
	if err != nil || !valid {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid npm package")
	}
	user := auth.GetUser(c)
	administrator, _, level, err := teamAccess(state, repo, packageName, user)
	if err != nil || !administrator && level < core.NPMPermissionTeam {
		return npmAPIError(c, fiber.StatusForbidden, "permission_denied", "Package team permission is required")
	}
	users, err := state.GetDB().SearchTokenNames(strings.TrimSpace(c.Query("q")), 10, time.Now().UnixMilli(), user.CanViewPrivateProfiles())
	if err != nil {
		return npmAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to search users")
	}
	return c.JSON(fiber.Map{"users": users})
}

func respondInvitationAPI(c fiber.Ctx, state *core.AppState) error {
	repo, err := npmRepository(c, state)
	decision := strings.ToLower(strings.TrimSpace(c.Params("decision")))
	id := strings.TrimSpace(c.Params("id"))
	if err != nil || id == "" || decision != "accept" && decision != "reject" {
		return npmAPIError(c, fiber.StatusBadRequest, "invalid_request", "Invalid invitation response")
	}
	user := auth.GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return npmAPIError(c, fiber.StatusUnauthorized, "authentication_required", "Authentication required")
	}
	release := repositorygate.AcquireMutation(repo.Name)
	defer release()
	if err := state.GetDB().RespondNPMInvitation(id, user.Username, repo.Name,
		decision == "accept", time.Now().UnixMilli()); err != nil {
		if errors.Is(err, core.ErrNPMInvitationInvalid) {
			return npmAPIError(c, fiber.StatusBadRequest, "invitation_invalid", "Invitation is invalid or expired")
		}
		return npmManagementError(c, err)
	}
	action := audit.ActionNPMInviteReject
	if decision == "accept" {
		action = audit.ActionNPMInviteAccept
	}
	logNPMAudit(c, state, action, "Repository: "+repo.Name+", invitation: "+id)
	return c.JSON(operationResponse{OK: true})
}

// SetupRoutes registers browser-management APIs for npm repositories.
