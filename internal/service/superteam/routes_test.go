/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package superteam

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx/protohttp"
	"renop/pkg/testutil"

	"github.com/404Setup/RenoP/pkg/pb"
)

func setupSuperTeamApp(t *testing.T) (*fiber.App, *core.AppState) {
	t.Helper()
	db, err := database.InitDB(config.DatabaseConfig{
		Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "super-teams.db"), MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	for _, username := range []string{"alice", "bob", "admin"} {
		require.NoError(t, db.SaveToken(&core.AccessToken{Name: username, CreatedAt: time.Now().Format(time.RFC3339)}))
	}
	state := core.NewAppState()
	state.Inner.DB = db
	cfg := config.DefaultConfig()
	cfg.SuperTeams = config.SuperTeamConfig{CreateLimit: 1, JoinLimit: 3}
	state.Inner.Config.Store(cfg)
	app := fiber.New()
	t.Cleanup(func() { require.NoError(t, app.Shutdown()) })
	app.Use(func(c fiber.Ctx) error {
		username := c.Get("X-Test-User")
		roles := []string{"base"}
		if username == "admin" {
			roles = []string{"base", "manager"}
		}
		if username == "" {
			username = "guest"
		}
		c.Locals("user", &config.User{Username: username, Roles: roles})
		return c.Next()
	})
	SetupRoutes(app.Group("/api"), state)
	return app, state
}

func superTeamRequest(t *testing.T, app *fiber.App, method, path, username string, body proto.Message) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := proto.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != nil {
		request.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
	}
	request.Header.Set(fiber.HeaderAccept, protohttp.ContentType)
	if username != "" {
		request.Header.Set("X-Test-User", username)
	}
	response, err := app.Test(request)
	require.NoError(t, err)
	return response
}

func decodeSuperTeamResponse(t *testing.T, response *http.Response, destination proto.Message) {
	t.Helper()
	defer response.Body.Close()
	b, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.NoError(t, proto.Unmarshal(b, destination))
}

func TestSuperTeamRoutesLifecycleInvitationAndVisibility(t *testing.T) {
	app, state := setupSuperTeamApp(t)
	response := superTeamRequest(t, app, http.MethodGet, "/api/super-teams", "", nil)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode)
	response.Body.Close()

	response = superTeamRequest(t, app, http.MethodPost, "/api/super-teams", "alice", &pb.CreateSuperTeamRequest{
		Prefix: "platform", Name: "Platform", Description: "Shared packages",
		Links: &pb.UserProfileLinks{Website: "https://platform.example", Github: "https://github.com/platform"},
	})
	require.Equal(t, http.StatusCreated, response.StatusCode)
	var created pb.SuperTeamDto
	decodeSuperTeamResponse(t, response, &created)
	assert.Equal(t, "platform", created.Prefix)
	assert.Equal(t, "https://platform.example", created.Links.Website)
	assert.Equal(t, int32(core.SuperTeamRoleOwner), created.RoleLevel)
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform", "", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var publicDetails pb.SuperTeamDetailsResponse
	decodeSuperTeamResponse(t, response, &publicDetails)
	assert.Zero(t, publicDetails.Team.RoleLevel)
	assert.False(t, publicDetails.Administrator)
	assert.Equal(t, "https://github.com/platform", publicDetails.Team.Links.Github)
	require.Len(t, publicDetails.Members, 1)
	assert.Equal(t, "alice", publicDetails.Members[0].Username)
	response = superTeamRequest(t, app, http.MethodGet,
		"/api/super-teams/eligible?minimum_role=3&limit=10&offset=0", "alice", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var eligible pb.SuperTeamEligibleResponse
	decodeSuperTeamResponse(t, response, &eligible)
	require.Len(t, eligible.Teams, 1)
	assert.Equal(t, int64(1), eligible.Total)
	response = superTeamRequest(t, app, http.MethodGet,
		"/api/super-teams/eligible?minimum_role=3&limit=10&offset=0", "bob", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &eligible)
	assert.Empty(t, eligible.Teams)
	assert.Zero(t, eligible.Total)

	response = superTeamRequest(t, app, http.MethodPost, "/api/super-teams", "alice", &pb.CreateSuperTeamRequest{
		Prefix: "second", Name: "Second", Description: "",
	})
	assert.Equal(t, http.StatusConflict, response.StatusCode)
	assert.Equal(t, "create_limit", response.Header.Get("X-Renop-Error-Code"))
	response.Body.Close()

	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams", "bob", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var bobList pb.SuperTeamListResponse
	decodeSuperTeamResponse(t, response, &bobList)
	assert.Empty(t, bobList.Teams)
	assert.Zero(t, bobList.Total)

	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams", "admin", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var adminList pb.SuperTeamListResponse
	decodeSuperTeamResponse(t, response, &adminList)
	require.Len(t, adminList.Teams, 1)
	assert.Equal(t, int64(1), adminList.Total)

	response = superTeamRequest(t, app, http.MethodPost, "/api/super-teams/platform/members", "alice", &pb.SuperTeamMembersRequest{
		Users: []string{"bob"}, Level: int32(core.SuperTeamRoleWrite),
	})
	require.Equal(t, http.StatusCreated, response.StatusCode)
	response.Body.Close()
	messages, err := state.GetDB().ListMessages("bob", 10, 0, "", time.Now().UnixMilli(), "")
	require.NoError(t, err)
	require.Len(t, messages, 1)
	assert.Equal(t, "super_team_invite", messages[0].ActionKind)

	response = superTeamRequest(t, app, http.MethodPost,
		"/api/super-teams/invitations/"+messages[0].ID+"/accept", "bob", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform", "bob", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var details pb.SuperTeamDetailsResponse
	decodeSuperTeamResponse(t, response, &details)
	assert.Equal(t, int32(core.SuperTeamRoleWrite), details.Team.RoleLevel)
	require.Len(t, details.Members, 2)

	response = superTeamRequest(t, app, http.MethodPut,
		"/api/super-teams/platform/membership/visibility", "bob", &pb.SuperTeamMembershipVisibilityRequest{Visible: false})
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform", "", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &publicDetails)
	require.Len(t, publicDetails.Members, 1)
	require.Equal(t, int32(1), publicDetails.Team.MemberCount)
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform", "bob", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &details)
	require.Len(t, details.Members, 1)
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform?manage=true", "bob", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &details)
	require.Len(t, details.Members, 2)
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform", "alice", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &details)
	require.Len(t, details.Members, 2)
	require.Equal(t, int32(2), details.Team.MemberCount)
	for _, member := range details.Members {
		if member.Username == "bob" {
			require.False(t, member.Visible)
		}
	}
	response = superTeamRequest(t, app, http.MethodPut,
		"/api/super-teams/platform/membership/visibility", "alice", &pb.SuperTeamMembershipVisibilityRequest{Visible: false})
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform", "", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &publicDetails)
	require.Empty(t, publicDetails.Team.CreatedBy)
	require.Empty(t, publicDetails.Members)
	response = superTeamRequest(t, app, http.MethodPut,
		"/api/super-teams/platform/membership/visibility", "alice", &pb.SuperTeamMembershipVisibilityRequest{Visible: true})
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()

	response = superTeamRequest(t, app, http.MethodGet, "/api/super-teams/platform/users/search?q=a", "bob", nil)
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
	response.Body.Close()

	response = superTeamRequest(t, app, http.MethodPut, "/api/super-teams/platform/members/bob", "alice",
		&pb.SuperTeamMemberLevelRequest{Level: int32(core.SuperTeamRoleOwner)})
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodDelete, "/api/super-teams/platform/membership", "alice", nil)
	require.Equal(t, http.StatusConflict, response.StatusCode)
	assert.Equal(t, "owner_cannot_leave", response.Header.Get("X-Renop-Error-Code"))
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodPut, "/api/super-teams/platform/members/alice", "alice",
		&pb.SuperTeamMemberLevelRequest{Level: int32(core.SuperTeamRoleManage)})
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodDelete, "/api/super-teams/platform/members/alice", "alice", nil)
	require.Equal(t, http.StatusBadRequest, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodDelete, "/api/super-teams/platform/membership", "alice", nil)
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	response.Body.Close()
}

func TestSuperTeamAdministratorLimitOverrides(t *testing.T) {
	app, _ := setupSuperTeamApp(t)
	response := superTeamRequest(t, app, http.MethodPut, "/api/super-teams/users/bob/limits", "alice", &pb.SuperTeamLimitOverrideRequest{
		CreateLimit: proto.Int32(0), JoinLimit: proto.Int32(0),
	})
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
	response.Body.Close()

	response = superTeamRequest(t, app, http.MethodPut, "/api/super-teams/users/bob/limits", "admin", &pb.SuperTeamLimitOverrideRequest{
		CreateLimit: proto.Int32(0), JoinLimit: proto.Int32(1),
	})
	require.Equal(t, http.StatusOK, response.StatusCode)
	var status pb.SuperTeamLimitStatus
	decodeSuperTeamResponse(t, response, &status)
	assert.Zero(t, status.CreateLimit)
	assert.Equal(t, int32(1), status.JoinLimit)
	assert.False(t, status.CreateLimitInherited)
	assert.False(t, status.JoinLimitInherited)

	response = superTeamRequest(t, app, http.MethodPut, "/api/super-teams/users/bob/limits", "admin", &pb.SuperTeamLimitOverrideRequest{
		CreateLimit: proto.Int32(-1), JoinLimit: proto.Int32(-1),
	})
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &status)
	assert.Equal(t, int32(1), status.CreateLimit)
	assert.Equal(t, int32(3), status.JoinLimit)
	assert.True(t, status.CreateLimitInherited)
	assert.True(t, status.JoinLimitInherited)
}

func TestSuperTeamResourceRoutesFilterPrivatePackages(t *testing.T) {
	app, state := setupSuperTeamApp(t)
	cfg := state.Inner.Config.Load().DeepCopy()
	cfg.Maven.Repositories["npm-public"] = &config.Repository{
		Name: "npm-public", Format: config.RepositoryFormatNPM, Visibility: "PUBLIC",
	}
	state.Inner.Config.Store(cfg)
	now := time.Now().UnixMilli()
	require.NoError(t, state.GetDB().CreateSuperTeam(&core.SuperTeam{
		Prefix: "platform", Name: "Platform", CreatedAt: now,
	}, "alice", cfg.SuperTeams.CreateLimit, cfg.SuperTeams.JoinLimit))
	_, err := state.GetDB().CreateNPMPackageForTeam(
		"npm-public", "@platform/public", "alice", "platform", false, now)
	require.NoError(t, err)
	_, err = state.GetDB().CreateNPMPackageForTeam(
		"npm-public", "@platform/private", "alice", "platform", true, now+1)
	require.NoError(t, err)

	response := superTeamRequest(t, app, http.MethodGet,
		"/api/super-teams/platform/resources?format=npm&limit=10&offset=0", "", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	var page pb.SuperTeamResourcesResponse
	decodeSuperTeamResponse(t, response, &page)
	require.Equal(t, int64(1), page.Total)
	require.Len(t, page.Resources, 1)
	assert.Equal(t, "@platform/public", page.Resources[0].Name)

	response = superTeamRequest(t, app, http.MethodGet,
		"/api/super-teams/platform/resources?format=npm&limit=10&offset=0", "alice", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	decodeSuperTeamResponse(t, response, &page)
	require.Equal(t, int64(2), page.Total)
	require.Len(t, page.Resources, 2)
	response = superTeamRequest(t, app, http.MethodGet,
		"/api/super-teams/missing/resources?format=npm", "", nil)
	require.Equal(t, http.StatusNotFound, response.StatusCode)
	response.Body.Close()
	response = superTeamRequest(t, app, http.MethodGet,
		"/api/super-teams/platform/resources?format=unknown", "", nil)
	require.Equal(t, http.StatusBadRequest, response.StatusCode)
	response.Body.Close()
}

func TestSuperTeamLocksRequireLiveCookieAuthorityAndPreserveMetadata(t *testing.T) {
	_, state := setupSuperTeamApp(t)
	db := state.GetDB()
	now := time.Now().UnixMilli()
	users := map[string]*config.User{
		"alice": {Username: "alice"}, "admin": {Username: "admin", Roles: []string{"admin"}},
		"staff":    {Username: "staff", Roles: []string{"canmoderate:*"}},
		"regional": {Username: "regional", Roles: []string{"canmoderate:releases"}},
		"scoped":   {Username: "staff", Roles: []string{"canview:releases"}},
		"guest":    {Username: "guest"},
	}
	for name, user := range users {
		if name == "guest" || name == "scoped" {
			continue
		}
		require.NoError(t, db.SaveToken(&core.AccessToken{Name: name, Permissions: user.Roles}))
		session := &core.Session{PublicID: name, Username: name, CreatedAt: now}
		session.LastActive.Store(now)
		require.NoError(t, db.SaveSession(session, name+"-session"))
	}
	team := &core.SuperTeam{Prefix: "locked", Name: "Locked", CreatedAt: now}
	require.NoError(t, db.CreateSuperTeam(team, "alice", 5, 10))
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		name := c.Get("X-Test-User", "guest")
		c.Locals("user", users[name])
		c.Locals("current_session_id", name+"-session")
		c.Locals("auth_credential_kind", "session")
		return c.Next()
	})
	SetupRoutes(app.Group("/api"), state)
	request := func(method, path, name string, cookie bool) *http.Response {
		t.Helper()
		msg := &pb.ResourceLockRequest{Mode: "read", Reason: "abuse"}
		data, err := proto.Marshal(msg)
		require.NoError(t, err)
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("X-Test-User", name)
		req.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
		req.Header.Set(fiber.HeaderAccept, protohttp.ContentType)
		if cookie {
			req.AddCookie(&http.Cookie{Name: "renop_session", Value: name + "-session"})
		}
		response, err := app.Test(req)
		require.NoError(t, err)
		t.Cleanup(func() { _ = response.Body.Close() })
		return response
	}
	for _, name := range []string{"alice", "regional", "scoped", "guest"} {
		require.Equal(t, http.StatusForbidden, request(http.MethodPut, "/api/super-teams/locked/locks", name, true).StatusCode)
	}
	require.Equal(t, http.StatusForbidden, request(http.MethodPut, "/api/super-teams/locked/locks", "staff", false).StatusCode)
	require.Equal(t, http.StatusNoContent, request(http.MethodPut, "/api/super-teams/locked/locks", "staff", true).StatusCode)
	for _, name := range []string{"alice", "staff", "admin", "guest", "scoped", "regional"} {
		want := http.StatusNotFound
		if name == "alice" || name == "staff" || name == "admin" {
			want = http.StatusOK
		}
		response := request(http.MethodGet, "/api/super-teams/locked", name, true)
		require.Equal(t, want, response.StatusCode, name)
		if want == http.StatusOK {
			var details pb.SuperTeamDetailsResponse
			decodeSuperTeamResponse(t, response, &details)
			require.Len(t, details.Team.Locks, 1)
			require.Equal(t, name != "alice", details.Moderator)
		}
	}
	require.Equal(t, http.StatusLocked, request(http.MethodDelete, "/api/super-teams/locked", "admin", true).StatusCode)
	require.NoError(t, db.DeleteSession("staff-session"))
	require.Equal(t, http.StatusForbidden, request(http.MethodDelete, "/api/super-teams/locked/locks", "staff", true).StatusCode)
	require.Equal(t, http.StatusNoContent, request(http.MethodDelete, "/api/super-teams/locked/locks", "admin", true).StatusCode)
	require.Equal(t, http.StatusOK, request(http.MethodGet, "/api/super-teams/locked", "guest", false).StatusCode)
}
