/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package publicationquota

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

func setupPublicationQuotaApp(t *testing.T) (*fiber.App, *core.AppState) {
	t.Helper()
	db, err := database.InitDB(config.DatabaseConfig{
		Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "publication-quota.db"), MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	for _, username := range []string{"alice", "bob", "admin"} {
		require.NoError(t, db.SaveToken(&core.AccessToken{Name: username, CreatedAt: time.Now().Format(time.RFC3339)}))
	}
	now := time.Now().UnixMilli()
	require.NoError(t, db.CreateSuperTeam(&core.SuperTeam{Prefix: "platform", Name: "Platform", CreatedAt: now},
		"alice", 5, 20))
	state := core.NewAppState()
	state.Inner.DB = db
	state.Inner.Config.Store(config.DefaultConfig())
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		username := c.Get("X-Test-User")
		roles := []string{"base"}
		if username == "admin" {
			roles = append(roles, "manager")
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

func quotaRequest(t *testing.T, app *fiber.App, method, path, username string, body proto.Message) *http.Response {
	t.Helper()
	var encoded []byte
	if body != nil {
		var err error
		encoded, err = proto.Marshal(body)
		require.NoError(t, err)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(encoded))
	if body != nil {
		request.Header.Set(fiber.HeaderContentType, protohttp.ContentType)
	}
	if username != "" {
		request.Header.Set("X-Test-User", username)
	}
	response, err := app.Test(request)
	require.NoError(t, err)
	return response
}

func decodeQuotaStatus(t *testing.T, response *http.Response) *pb.PublicationQuotaStatus {
	t.Helper()
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	var status pb.PublicationQuotaStatus
	require.NoError(t, proto.Unmarshal(body, &status))
	return &status
}

func TestPublicationQuotaRoutesEnforceVisibilityAndAdministratorOverrides(t *testing.T) {
	app, state := setupPublicationQuotaApp(t)
	response := quotaRequest(t, app, http.MethodGet, "/api/publication-quota", "", nil)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode)
	response.Body.Close()

	response = quotaRequest(t, app, http.MethodGet, "/api/publication-quota", "alice", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	status := decodeQuotaStatus(t, response)
	assert.True(t, status.Inherited)
	assert.EqualValues(t, config.DefaultPublicationFileLimit, status.FileLimit)

	response = quotaRequest(t, app, http.MethodGet, "/api/publication-quota/users/bob", "alice", nil)
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
	response.Body.Close()
	response = quotaRequest(t, app, http.MethodGet, "/api/publication-quota/super-teams/platform", "alice", nil)
	require.Equal(t, http.StatusOK, response.StatusCode)
	response.Body.Close()
	response = quotaRequest(t, app, http.MethodGet, "/api/publication-quota/super-teams/platform", "bob", nil)
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
	response.Body.Close()

	file10 := int64(10)
	byte2048 := int64(2048)
	pub3 := int64(3)
	week := "week"
	trueVal := true
	falseVal := false
	zero64 := int64(0)
	day := "day"
	lifetime := "lifetime"
	year := "year"

	response = quotaRequest(t, app, http.MethodPut, "/api/publication-quota/users/bob", "alice", &pb.PublicationQuotaOverrideRequest{
		FileLimit: &file10,
	})
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
	response.Body.Close()
	response = quotaRequest(t, app, http.MethodPut, "/api/publication-quota/users/bob", "admin", &pb.PublicationQuotaOverrideRequest{
		FileLimit: &file10, ByteLimit: &byte2048, PublicationLimit: &pub3, Period: &week, Unlimited: &trueVal,
	})
	require.Equal(t, http.StatusOK, response.StatusCode)
	status = decodeQuotaStatus(t, response)
	assert.False(t, status.Inherited)
	assert.True(t, status.Unlimited)
	assert.EqualValues(t, 10, status.FileLimit)
	assert.Equal(t, "week", status.Period)

	response = quotaRequest(t, app, http.MethodPut, "/api/publication-quota/users/bob", "admin", &pb.PublicationQuotaOverrideRequest{})
	require.Equal(t, http.StatusOK, response.StatusCode)
	status = decodeQuotaStatus(t, response)
	assert.True(t, status.Inherited)
	assert.False(t, status.Unlimited)

	response = quotaRequest(t, app, http.MethodPut, "/api/publication-quota/users/bob", "admin", &pb.PublicationQuotaOverrideRequest{
		Period: &lifetime,
	})
	require.Equal(t, http.StatusOK, response.StatusCode)
	status = decodeQuotaStatus(t, response)
	assert.Equal(t, "lifetime", status.Period)
	assert.Zero(t, status.PeriodStart)
	assert.Zero(t, status.PeriodEnd)
	assert.False(t, status.Unlimited)

	response = quotaRequest(t, app, http.MethodPut, "/api/publication-quota/super-teams/platform", "admin", &pb.PublicationQuotaOverrideRequest{
		FileLimit: &zero64, ByteLimit: &zero64, PublicationLimit: &zero64, Period: &day, Unlimited: &falseVal,
	})
	require.Equal(t, http.StatusOK, response.StatusCode)
	status = decodeQuotaStatus(t, response)
	assert.Zero(t, status.FileLimit)
	assert.Equal(t, "day", status.Period)

	response = quotaRequest(t, app, http.MethodPut, "/api/publication-quota/users/bob", "admin", &pb.PublicationQuotaOverrideRequest{
		Period: &year,
	})
	assert.Equal(t, http.StatusBadRequest, response.StatusCode)
	response.Body.Close()
	response = quotaRequest(t, app, http.MethodGet, "/api/publication-quota/users/missing", "admin", nil)
	assert.Equal(t, http.StatusNotFound, response.StatusCode)
	response.Body.Close()
	_, err := state.GetDB().GetUserProfile("missing")
	require.ErrorIs(t, err, core.ErrUserProfileNotFound)
}
