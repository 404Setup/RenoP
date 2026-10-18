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
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"
	"renop/internal/service/token"

	"github.com/404Setup/RenoP/pkg/pb"
)

type userProfileUpdateRequest struct {
	Username *string `json:"username"`
	Nickname *string `json:"nickname"`
}

type userProfileResponse struct {
	Private                      bool                         `json:"private"`
	UserID                       string                       `json:"user_id"`
	Username                     string                       `json:"username"`
	Nickname                     string                       `json:"nickname"`
	CreatedAt                    string                       `json:"created_at"`
	OwnProfile                   bool                         `json:"own_profile"`
	PrivateDetails               bool                         `json:"private_details,omitempty"`
	AdministratorView            bool                         `json:"administrator_view,omitempty"`
	UsernameChangesRemaining     int                          `json:"username_changes_remaining"`
	UsernameChangeWindowResetsAt int64                        `json:"username_change_window_resets_at,omitempty"`
	MavenDomainCount             int                          `json:"maven_domain_count"`
	CargoPackageCount            int                          `json:"cargo_package_count"`
	DockerImageCount             int                          `json:"docker_image_count"`
	NPMPackageCount              int                          `json:"npm_package_count"`
	Links                        core.UserProfileLinks        `json:"links"`
	AvatarURL                    string                       `json:"avatar_url,omitempty"`
	AvatarMaxSizeBytes           uint32                       `json:"avatar_max_size_bytes,omitempty"`
	GitHub                       *githubProfileStatus         `json:"github,omitempty"`
	SuperTeamLimits              *core.SuperTeamLimitStatus   `json:"super_team_limits,omitempty"`
	PublicationQuota             *core.PublicationQuotaStatus `json:"publication_quota,omitempty"`
	DeletedAt                    int64                        `json:"deleted_at,omitempty"`
}

func updateOwnUserProfileLinks(c fiber.Ctx, state *core.AppState) error {
	user := GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	var request pb.UserProfileLinks
	var valid bool
	if err := protohttp.ReadLimit(c, &request, 10<<10); err != nil {
		return err
	}
	links := core.UserProfileLinks{Website: request.Website, GitHub: request.Github,
		Discord: request.Discord, CustomName: request.CustomName, CustomURL: request.CustomUrl}
	if request.Visibility != nil {
		links.Visibility = &core.ProfileLinkVisibility{GitHub: request.Visibility.Github, GitLab: request.Visibility.Gitlab}
	}
	if len(request.Providers) != 0 {
		return fiber.ErrBadRequest
	}
	if links, valid = core.NormalizeUserProfileLinks(links); !valid {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid profile links")
	}
	db := state.GetDB()
	if db == nil {
		return fiber.ErrServiceUnavailable
	}
	updated, err := db.UpdateUserProfileLinks(user.Username, links, time.Now().UnixMilli())
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return c.Status(fiber.StatusNotFound).SendString("User profile not found")
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update profile links")
	}
	_, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: updated.Username, Operator: operator, Action: audit.ActionProfileUpdate,
		Details: "Public profile links updated", AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	c.Set(fiber.HeaderCacheControl, "no-store")
	publicLinks, err := userProfileLinks(state, updated, true)
	if err != nil {
		return c.SendStatus(fiber.StatusServiceUnavailable)
	}
	return protohttp.Write(c, toPBUserProfileLinks(publicLinks))
}

func publicUserProfile(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	username := strings.ToLower(strings.TrimSpace(c.Params("username")))
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	profile, err := db.GetUserProfile(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return c.Status(fiber.StatusNotFound).SendString("User profile not found")
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load user profile")
	}
	current := GetUser(c)
	if !canReadUserProfile(current, profile) {
		return c.SendStatus(fiber.StatusNotFound)
	}
	own := current != nil && strings.EqualFold(current.Username, profile.Username)
	administrator := current != nil && current.IsManager()
	mavenMemberships, err := visibleUserPackageMemberships(c, state, profile, config.RepositoryFormatMaven)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load Maven memberships")
	}
	cargoMemberships, err := visibleUserPackageMemberships(c, state, profile, config.RepositoryFormatCargo)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load Cargo memberships")
	}
	dockerMemberships, err := visibleUserPackageMemberships(c, state, profile, config.RepositoryFormatDocker)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load Docker memberships")
	}
	npmMemberships, err := visibleUserPackageMemberships(c, state, profile, config.RepositoryFormatNPM)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load npm memberships")
	}
	response, err := profileResponseWithPrivateDetails(state, profile, own, own || administrator, time.Now().UnixMilli())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load private profile details")
	}
	response.AdministratorView = administrator
	response.MavenDomainCount = len(mavenMemberships)
	response.CargoPackageCount = len(cargoMemberships)
	response.DockerImageCount = len(dockerMemberships)
	response.NPMPackageCount = len(npmMemberships)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, toPBUserProfileDto(response))
}

func publicUserMemberships(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	username := strings.ToLower(strings.TrimSpace(c.Params("username")))
	format := strings.ToLower(strings.TrimSpace(c.Query("format")))
	if format != config.RepositoryFormatMaven && format != config.RepositoryFormatCargo &&
		format != config.RepositoryFormatDocker && format != config.RepositoryFormatNPM {
		return c.Status(fiber.StatusBadRequest).SendString("Package format must be maven, cargo, docker, or npm")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	profile, err := db.GetUserProfile(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return c.Status(fiber.StatusNotFound).SendString("User profile not found")
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load user profile")
	}
	if !canReadUserProfile(GetUser(c), profile) {
		return c.SendStatus(fiber.StatusNotFound)
	}
	memberships, err := visibleUserPackageMemberships(c, state, profile, format)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load package memberships")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromUserPackageMemberships(memberships))
}

func publicUserSuperTeams(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	username := strings.ToLower(strings.TrimSpace(c.Params("username")))
	profile, err := state.GetDB().GetUserProfile(username)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return c.Status(fiber.StatusNotFound).SendString("User profile not found")
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load user profile")
	}
	if !canReadUserProfile(GetUser(c), profile) {
		return c.SendStatus(fiber.StatusNotFound)
	}
	limit, _ := strconv.Atoi(c.Query("limit", "12"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit < 1 || limit > 100 || offset < 0 {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid global team page")
	}
	viewer := GetUser(c)
	viewerName := ""
	administrator := false
	if viewer != nil && !strings.EqualFold(viewer.Username, "guest") {
		viewerName = viewer.Username
		administrator = viewer.IsManager()
	}
	teams, total, err := state.GetDB().ListVisibleUserSuperTeams(
		profile.UserID, viewerName, administrator, viewer != nil && viewer.CheckModeratePermission(""), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load global team memberships")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromUserSuperTeams(teams, total, limit, offset))
}

func visibleUserPackageMemberships(c fiber.Ctx, state *core.AppState, profile *core.UserProfile, format string) ([]*core.UserPackageMembership, error) {
	db := state.GetDB()
	viewer := GetUser(c)
	moderated := make([]string, 0)
	if cfg := state.Inner.Config.Load(); cfg != nil && viewer != nil {
		for name := range cfg.Maven.Repositories {
			if viewer.CheckModeratePermission(name) {
				moderated = append(moderated, name)
			}
		}
	}
	memberships, err := db.ListUserPackageMemberships(profile.UserID, format, viewer.Username, moderated)
	if err != nil {
		return nil, err
	}
	if format == config.RepositoryFormatMaven {
		return memberships, nil
	}
	ownProfile := viewer != nil && strings.EqualFold(viewer.Username, profile.Username)
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return nil, errors.New("repository configuration is unavailable")
	}
	visible := make([]*core.UserPackageMembership, 0, len(memberships))
	for _, membership := range memberships {
		repository := cfg.Maven.Repositories[membership.Repository]
		if repository == nil || repository.NormalizedFormat() != format {
			continue
		}
		if strings.EqualFold(repository.Visibility, "HIDDEN") &&
			(viewer == nil || !viewer.IsManager() &&
				!viewer.CheckReadPermission(membership.Repository, "", repository.Visibility, true)) {
			continue
		}
		if ownProfile {
			visible = append(visible, membership)
			continue
		}
		if format == config.RepositoryFormatDocker {
			viewerName := ""
			if viewer != nil {
				viewerName = viewer.Username
			}
			exists, private, _, member, _, err := db.GetDockerImageAccess(
				membership.Repository, membership.Name, viewerName)
			if err != nil {
				return nil, err
			}
			if exists && private {
				if member || (viewer != nil && (viewer.IsManager() || viewer.CheckUpdatePermission(membership.Repository))) {
					visible = append(visible, membership)
				}
				continue
			}
		}
		if format == config.RepositoryFormatNPM {
			viewerName := ""
			if viewer != nil {
				viewerName = viewer.Username
			}
			exists, private, _, member, _, err := db.GetNPMPackageAccess(
				membership.Repository, membership.Name, viewerName)
			if err != nil {
				return nil, err
			}
			if exists && private {
				if member || (viewer != nil && (viewer.IsManager() || viewer.CheckUpdatePermission(membership.Repository))) {
					visible = append(visible, membership)
				}
				continue
			}
		}
		if viewer != nil && viewer.CheckReadPermission(membership.Repository, membership.Name, repository.Visibility, false) {
			visible = append(visible, membership)
		}
	}
	return visible, nil
}

func toPBUserProfileLinks(l core.UserProfileLinks) *pb.UserProfileLinks {
	var providers []*pb.ProviderProfileLink
	for _, p := range l.Providers {
		providers = append(providers, &pb.ProviderProfileLink{Name: p.Name, Url: p.URL})
	}
	var vis *pb.ProfileLinkVisibility
	if l.Visibility != nil {
		vis = &pb.ProfileLinkVisibility{Github: l.Visibility.GitHub, Gitlab: l.Visibility.GitLab}
	}
	return &pb.UserProfileLinks{
		Website:    l.Website,
		Github:     l.GitHub,
		Discord:    l.Discord,
		CustomName: l.CustomName,
		CustomUrl:  l.CustomURL,
		Providers:  providers,
		Visibility: vis,
	}
}

func toPBUserProfileDto(r userProfileResponse) *pb.UserProfileDto {
	var gh *pb.GitHubProfileStatus
	if r.GitHub != nil {
		gh = &pb.GitHubProfileStatus{
			GithubLogin:    r.GitHub.GitHubLogin,
			AuthorizedAt:   r.GitHub.AuthorizedAt,
			PrincipalCount: int32(r.GitHub.PrincipalCount),
			Configured:     r.GitHub.Configured,
			Linked:         r.GitHub.Linked,
			CanDisconnect:  r.GitHub.CanDisconnect,
		}
	}
	var st *pb.SuperTeamLimitStatus
	if r.SuperTeamLimits != nil {
		st = &pb.SuperTeamLimitStatus{
			CreateLimit:          int32(r.SuperTeamLimits.CreateLimit),
			JoinLimit:            int32(r.SuperTeamLimits.JoinLimit),
			CreatedCount:         int32(r.SuperTeamLimits.CreatedCount),
			JoinedCount:          int32(r.SuperTeamLimits.JoinedCount),
			CreateLimitInherited: r.SuperTeamLimits.CreateLimitInherited,
			JoinLimitInherited:   r.SuperTeamLimits.JoinLimitInherited,
		}
	}
	var pq *pb.PublicationQuotaStatus
	if r.PublicationQuota != nil {
		pq = &pb.PublicationQuotaStatus{
			OwnerType:            r.PublicationQuota.OwnerType,
			OwnerKey:             r.PublicationQuota.OwnerKey,
			FileLimit:            r.PublicationQuota.FileLimit,
			ByteLimit:            r.PublicationQuota.ByteLimit,
			PublicationLimit:     r.PublicationQuota.PublicationLimit,
			Period:               r.PublicationQuota.Period,
			PeriodStart:          r.PublicationQuota.PeriodStart,
			PeriodEnd:            r.PublicationQuota.PeriodEnd,
			FilesUsed:            r.PublicationQuota.FilesUsed,
			BytesUsed:            r.PublicationQuota.BytesUsed,
			PublicationsUsed:     r.PublicationQuota.PublicationsUsed,
			FilesReserved:        r.PublicationQuota.FilesReserved,
			BytesReserved:        r.PublicationQuota.BytesReserved,
			PublicationsReserved: r.PublicationQuota.PublicationsReserved,
			Inherited:            r.PublicationQuota.Inherited,
			Unlimited:            r.PublicationQuota.Unlimited,
		}
	}
	return &pb.UserProfileDto{
		Private:                      r.Private,
		UserId:                       r.UserID,
		Username:                     r.Username,
		Nickname:                     r.Nickname,
		CreatedAt:                    r.CreatedAt,
		OwnProfile:                   r.OwnProfile,
		PrivateDetails:               r.PrivateDetails,
		AdministratorView:            r.AdministratorView,
		UsernameChangesRemaining:     int32(r.UsernameChangesRemaining),
		UsernameChangeWindowResetsAt: r.UsernameChangeWindowResetsAt,
		MavenDomainCount:             int32(r.MavenDomainCount),
		CargoPackageCount:            int32(r.CargoPackageCount),
		DockerImageCount:             int32(r.DockerImageCount),
		NpmPackageCount:              int32(r.NPMPackageCount),
		Links:                        toPBUserProfileLinks(r.Links),
		AvatarUrl:                    r.AvatarURL,
		AvatarMaxSizeBytes:           r.AvatarMaxSizeBytes,
		DeletedAt:                    r.DeletedAt,
		Github:                       gh,
		SuperTeamLimits:              st,
		PublicationQuota:             pq,
	}
}

func toPBUserProfilesResponse(profiles []userProfileResponse) *pb.UserProfilesResponse {
	dtos := make([]*pb.UserProfileDto, len(profiles))
	for i, p := range profiles {
		dtos[i] = toPBUserProfileDto(p)
	}
	return &pb.UserProfilesResponse{Profiles: dtos}
}

func publicUserProfiles(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	rawNames := strings.TrimSpace(c.Query("names"))
	if rawNames == "" || len(rawNames) > 4096 {
		return c.Status(fiber.StatusBadRequest).SendString("Choose between 1 and 50 usernames")
	}
	usernames := strings.Split(rawNames, ",")
	if len(usernames) == 0 || len(usernames) > 50 {
		return c.Status(fiber.StatusBadRequest).SendString("Choose between 1 and 50 usernames")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	profiles, err := db.GetUserProfiles(usernames)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load user profiles")
	}
	current := GetUser(c)
	response := make([]userProfileResponse, 0, len(profiles))
	for _, username := range usernames {
		profile := profiles[strings.ToLower(strings.TrimSpace(username))]
		if profile == nil {
			continue
		}
		if !canReadUserProfile(current, profile) {
			resp := profileResponse(profile, false, time.Now().UnixMilli())
			resp.Links = core.UserProfileLinks{}
			response = append(response, resp)
			continue
		}
		own := current != nil && strings.EqualFold(current.Username, profile.Username)
		response = append(response, profileResponse(profile, own, time.Now().UnixMilli()))
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, toPBUserProfilesResponse(response))
}

func ownUserProfile(c fiber.Ctx, state *core.AppState) error {
	user := GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	profile, err := db.GetUserProfile(user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load user profile")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	response, err := profileResponseWithPrivateDetails(state, profile, true, true, time.Now().UnixMilli())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load private profile details")
	}
	response.AdministratorView = user.IsManager()
	return protohttp.Write(c, toPBUserProfileDto(response))
}

func updateOwnUserProfile(c fiber.Ctx, state *core.AppState, opChan chan<- token.TokenOp) error {
	user := GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	if len(c.Body()) > 1024 {
		return c.Status(fiber.StatusRequestEntityTooLarge).SendString("Profile update is too large")
	}
	var request pb.UpdateUserProfileRequest
	if err := protohttp.ReadLimit(c, &request, 1024); err != nil || (request.Username == nil && request.Nickname == nil) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid profile update")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	current, err := db.GetUserProfile(user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load user profile")
	}

	newUsername := current.Username
	if request.Username != nil {
		requestedUsername := strings.ToLower(strings.TrimSpace(*request.Username))
		if requestedUsername != current.Username {
			newUsername, err = normalizeProfileUsername(requestedUsername)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).SendString(err.Error())
			}
		}
	}
	nickname := current.Nickname
	if request.Nickname != nil {
		var valid bool
		nickname, valid = core.NormalizeNickname(*request.Nickname)
		if !valid {
			err := errors.New("nickname must not exceed 36 characters or contain control characters")
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
	}
	if newUsername == current.Username && nickname == current.Nickname {
		response, err := profileResponseWithPrivateDetails(state, current, true, true, time.Now().UnixMilli())
		if err != nil {
			return c.SendStatus(fiber.StatusServiceUnavailable)
		}
		response.AdministratorView = user.IsManager()
		c.Set(fiber.HeaderCacheControl, "no-store")
		return protohttp.Write(c, toPBUserProfileDto(response))
	}

	changedAt := time.Now().UnixMilli()
	if err := token.UpdateUserProfileSync(opChan, current.Username, newUsername, nickname, changedAt); err != nil {
		var rateError *core.UsernameChangeRateError
		switch {
		case errors.As(err, &rateError):
			retrySeconds := max((rateError.RetryAt-changedAt+999)/1000, 1)
			c.Set(fiber.HeaderRetryAfter, strconv.FormatInt(retrySeconds, 10))
			return c.Status(fiber.StatusTooManyRequests).SendString("Username can only be changed twice per 24-hour window")
		case errors.Is(err, core.ErrUsernameAlreadyExists):
			return c.Status(fiber.StatusConflict).SendString("Username is already in use")
		case errors.Is(err, core.ErrUserProfileNotFound):
			return c.Status(fiber.StatusNotFound).SendString("User profile not found")
		default:
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to update user profile")
		}
	}
	updated, err := db.GetUserProfile(newUsername)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Profile updated but could not be reloaded")
	}
	logProfileUpdate(c, state, current, updated)
	c.Set(fiber.HeaderCacheControl, "no-store")
	response, err := profileResponseWithPrivateDetails(state, updated, true, true, changedAt)
	if err != nil {
		return c.SendStatus(fiber.StatusServiceUnavailable)
	}
	response.AdministratorView = user.IsManager()
	return protohttp.Write(c, toPBUserProfileDto(response))
}

func profileResponseWithPrivateDetails(state *core.AppState, profile *core.UserProfile, own, private bool,
	now int64) (userProfileResponse, error) {
	response := profileResponse(profile, own, now)
	if account := state.GetTokenByName(profile.Username); account != nil && account.DeletedAt > 0 {
		return userProfileResponse{Username: profile.Username, DeletedAt: account.DeletedAt}, nil
	}
	links, err := userProfileLinks(state, profile, own)
	if err != nil {
		return userProfileResponse{}, err
	}
	response.Links = links
	if own {
		github, err := githubProfileStatusForAccount(state, profile.Username)
		if err != nil {
			return userProfileResponse{}, err
		}
		response.GitHub = &github
		limit := state.Inner.Config.Load().Server.AvatarMaxSizeBytes
		if limit < config.MinAvatarMaxSizeBytes || limit > config.MaxAvatarMaxSizeBytes || limit == 1048576 {
			limit = config.DefaultAvatarMaxSizeBytes
		}
		response.AvatarMaxSizeBytes = limit
	}
	if !private {
		return response, nil
	}
	response.PrivateDetails = true
	limits := state.Inner.Config.Load().SuperTeams
	response.SuperTeamLimits, err = state.GetDB().GetSuperTeamLimitStatus(
		profile.Username, limits.CreateLimit, limits.JoinLimit)
	if err != nil {
		return userProfileResponse{}, err
	}
	response.PublicationQuota, err = profilePublicationQuotaStatus(state, profile.Username, now)
	if err != nil {
		return userProfileResponse{}, err
	}
	return response, nil
}

func profilePublicationQuotaStatus(state *core.AppState, username string, now int64) (*core.PublicationQuotaStatus, error) {
	quota := state.Inner.Config.Load().PublicationQuota
	return state.GetDB().GetPublicationQuotaStatus(core.PublicationQuotaSubject{
		OwnerType: core.PublicationQuotaOwnerUser, OwnerKey: username,
	}, core.PublicationQuotaLimits{
		FileLimit: quota.FileLimit, ByteLimit: quota.ByteLimit,
		PublicationLimit: quota.PublicationLimit, Period: quota.Period,
	}, now)
}

func profileResponse(profile *core.UserProfile, own bool, now int64) userProfileResponse {
	response := userProfileResponse{
		Private: profile.Private,
		UserID:  profile.UserID, Username: profile.Username, Nickname: profile.Nickname,
		CreatedAt: profile.CreatedAt, OwnProfile: own,
		MavenDomainCount: profile.MavenDomainCount, CargoPackageCount: profile.CargoPackageCount,
		DockerImageCount: profile.DockerImageCount, NPMPackageCount: profile.NPMPackageCount,
		Links: profile.Links,
	}
	if profile.AvatarHash != "" {
		response.AvatarURL = "/api/users/" + profile.Username + "/avatar?v=" + profile.AvatarHash
	}
	if !own {
		response.Links.Visibility = nil
		return response
	}
	windowActive := profile.UsernameChangeWindowAt > 0 && now >= profile.UsernameChangeWindowAt &&
		now-profile.UsernameChangeWindowAt < core.UsernameChangeWindowMillis
	if windowActive {
		response.UsernameChangesRemaining = max(core.MaxUsernameChangesPerDay-profile.UsernameChangeCount, 0)
		response.UsernameChangeWindowResetsAt = profile.UsernameChangeWindowAt + core.UsernameChangeWindowMillis
	} else {
		response.UsernameChangesRemaining = core.MaxUsernameChangesPerDay
	}
	return response
}

func normalizeProfileUsername(username string) (string, error) {
	normalized, valid := core.NormalizeUsername(username)
	if !valid {
		return "", errors.New("username must contain 4 to 18 letters, numbers, or underscores")
	}
	return normalized, nil
}

func logProfileUpdate(c fiber.Ctx, state *core.AppState, before, after *core.UserProfile) {
	_, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	if strings.EqualFold(operator, before.Username) {
		operator = after.Username
	}
	details := "Account nickname updated"
	if before.Username != after.Username {
		details = "Account username changed from " + before.Username + " to " + after.Username
	}
	audit.Log(state, &core.AuditLogEntry{
		Username: after.Username, Operator: operator, Action: audit.ActionProfileUpdate, Details: details,
		AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
}
