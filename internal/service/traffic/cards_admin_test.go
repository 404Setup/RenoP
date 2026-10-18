/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package traffic

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"

	"github.com/404Setup/RenoP/pkg/pb"
)

func TestResetCardAdminLifecycleRevokeRegenerateAssign(t *testing.T) {
	_, state := setupTestApp(t)
	for _, username := range []string{"admin", "alice", "bob"} {
		require.NoError(t, state.GetDB().SaveToken(&core.AccessToken{
			Identifier:   core.AccessTokenIdentifier{Type: core.Persistent, Value: 1},
			Name:         username,
			Permissions:  []string{"base"},
			PasswordHash: "test",
		}))
	}

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		username := c.Get("X-Test-User")
		if username == "" {
			return c.Next()
		}
		roles := []string{"base"}
		if username == "admin" {
			roles = append(roles, "manager")
		}
		c.Locals("user", &config.User{Username: username, Roles: roles})
		c.Locals("current_session_id", "test-session")
		return c.Next()
	})
	SetupRoutes(app.Group("/api"), state)

	doProto := func(method, path, username string, message proto.Message) (*http.Response, []byte) {
		var body []byte
		if message != nil {
			var err error
			body, err = proto.Marshal(message)
			require.NoError(t, err)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", protohttp.ContentType)
		if username != "" {
			req.Header.Set("X-Test-User", username)
		}
		resp, err := app.Test(req)
		require.NoError(t, err)
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		_ = resp.Body.Close()
		return resp, data
	}

	// 1. Create a CDKEY card and confirm list reports has_key=true.
	resp, raw := doProto(http.MethodPost, "/api/traffic-quota/cards", "admin", &pb.TrafficResetCardRequest{
		Cdkey: true,
		Card:  &pb.TrafficResetCard{Kind: "monthly"},
	})
	require.Equal(t, http.StatusOK, resp.StatusCode)
	created := &pb.TrafficResetCardList{}
	require.NoError(t, proto.Unmarshal(raw, created))
	require.Len(t, created.Cards, 1)
	cardID := created.Cards[0].Id
	firstKey := created.Cdkey
	require.Len(t, firstKey, 48)

	resp, raw = doProto(http.MethodGet, "/api/traffic-quota/cards?all=true", "admin", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	listed := &pb.TrafficResetCardList{}
	require.NoError(t, proto.Unmarshal(raw, listed))
	require.Len(t, listed.Cards, 1)
	require.True(t, listed.Cards[0].HasKey)
	require.False(t, listed.Cards[0].Claimed)

	// 2. Non-managers and guests cannot invoke revoke / regenerate-key / assign.
	for _, user := range []string{"", "alice"} {
		expectedStatus := http.StatusUnauthorized
		if user != "" {
			expectedStatus = http.StatusForbidden
		}
		r1, _ := doProto(http.MethodDelete, "/api/traffic-quota/cards/"+cardID, user, nil)
		require.Equal(t, expectedStatus, r1.StatusCode)
		r2, _ := doProto(http.MethodPost, "/api/traffic-quota/cards/"+cardID+"/regenerate-key", user, nil)
		require.Equal(t, expectedStatus, r2.StatusCode)
		r3, _ := doProto(http.MethodPost, "/api/traffic-quota/cards/"+cardID+"/assign", user, &pb.TrafficResetCardAssignRequest{Username: "bob"})
		require.Equal(t, expectedStatus, r3.StatusCode)
	}

	// 3. Regenerate KEY invalidates old CDKEY and produces a usable new 48-char CDKEY.
	resp, raw = doProto(http.MethodPost, "/api/traffic-quota/cards/"+cardID+"/regenerate-key", "admin", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	regenResp := &pb.TrafficResetCardActionResponse{}
	require.NoError(t, proto.Unmarshal(raw, regenResp))
	require.Len(t, regenResp.Cdkey, 48)
	require.NotEqual(t, firstKey, regenResp.Cdkey)
	require.True(t, regenResp.Card.HasKey)

	resp, _ = doProto(http.MethodPost, "/api/traffic-quota/cards/claim", "alice", &pb.TrafficResetCardClaim{Cdkey: firstKey})
	require.Equal(t, http.StatusConflict, resp.StatusCode)

	// 4. Assign card to bob: clears CDKEY and gives ownership to bob + sends message.
	resp, raw = doProto(http.MethodPost, "/api/traffic-quota/cards/"+cardID+"/assign", "admin", &pb.TrafficResetCardAssignRequest{Username: "bob"})
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assignResp := &pb.TrafficResetCardActionResponse{}
	require.NoError(t, proto.Unmarshal(raw, assignResp))
	require.False(t, assignResp.Card.HasKey)
	require.True(t, assignResp.Card.Claimed)
	require.Equal(t, "bob", assignResp.Card.OwnerUsername)
	require.False(t, assignResp.Card.Used)

	// New CDKEY should no longer claim because card is assigned.
	resp, _ = doProto(http.MethodPost, "/api/traffic-quota/cards/claim", "alice", &pb.TrafficResetCardClaim{Cdkey: regenResp.Cdkey})
	require.Equal(t, http.StatusConflict, resp.StatusCode)

	// Assigning to unknown user returns 404.
	resp, _ = doProto(http.MethodPost, "/api/traffic-quota/cards/"+cardID+"/assign", "admin", &pb.TrafficResetCardAssignRequest{Username: "nobody"})
	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	// Regenerate KEY again reclaims an unused assigned card back into an unclaimed KEY card.
	resp, raw = doProto(http.MethodPost, "/api/traffic-quota/cards/"+cardID+"/regenerate-key", "admin", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	regenResp2 := &pb.TrafficResetCardActionResponse{}
	require.NoError(t, proto.Unmarshal(raw, regenResp2))
	require.False(t, regenResp2.Card.Claimed)
	require.Empty(t, regenResp2.Card.OwnerUsername)
	require.True(t, regenResp2.Card.HasKey)

	// 5. Revoke deletes unused card cleanly; second revoke returns 404.
	resp, raw = doProto(http.MethodDelete, "/api/traffic-quota/cards/"+cardID, "admin", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	revokedResp := &pb.TrafficResetCardActionResponse{}
	require.NoError(t, proto.Unmarshal(raw, revokedResp))
	require.True(t, revokedResp.Revoked)

	resp, _ = doProto(http.MethodDelete, "/api/traffic-quota/cards/"+cardID, "admin", nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	// 6. Automatic card assign auto-applies immediately and blocks subsequent revoke / regenerate / reassign.
	resp, raw = doProto(http.MethodPost, "/api/traffic-quota/cards", "admin", &pb.TrafficResetCardRequest{
		Cdkey: true,
		Card:  &pb.TrafficResetCard{Kind: "daily", Automatic: true},
	})
	require.Equal(t, http.StatusOK, resp.StatusCode)
	autoCreated := &pb.TrafficResetCardList{}
	require.NoError(t, proto.Unmarshal(raw, autoCreated))
	autoID := autoCreated.Cards[0].Id

	resp, raw = doProto(http.MethodPost, "/api/traffic-quota/cards/"+autoID+"/assign", "admin", &pb.TrafficResetCardAssignRequest{Username: "alice"})
	require.Equal(t, http.StatusOK, resp.StatusCode)
	autoAssigned := &pb.TrafficResetCardActionResponse{}
	require.NoError(t, proto.Unmarshal(raw, autoAssigned))
	require.True(t, autoAssigned.Card.Used)
	require.NotZero(t, autoAssigned.Card.UsedAt)
	require.Equal(t, "alice", autoAssigned.Card.OwnerUsername)

	resp, _ = doProto(http.MethodDelete, "/api/traffic-quota/cards/"+autoID, "admin", nil)
	require.Equal(t, http.StatusConflict, resp.StatusCode)
	resp, _ = doProto(http.MethodPost, "/api/traffic-quota/cards/"+autoID+"/regenerate-key", "admin", nil)
	require.Equal(t, http.StatusConflict, resp.StatusCode)
	resp, _ = doProto(http.MethodPost, "/api/traffic-quota/cards/"+autoID+"/assign", "admin", &pb.TrafficResetCardAssignRequest{Username: "bob"})
	require.Equal(t, http.StatusConflict, resp.StatusCode)
}
