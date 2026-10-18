/*
 *    Copyright 2026 404Setup
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

package rpsdk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/404Setup/RenoP/pkg/pb"
)

// ListSuperTeams retrieves paginated global teams visible to the caller.
func (c *Client) ListSuperTeams(ctx context.Context, limit, offset int) (*pb.SuperTeamListResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	reqPath := fmt.Sprintf("/api/super-teams?limit=%d&offset=%d", limit, offset)
	var resp pb.SuperTeamListResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSuperTeam retrieves details of a specific super team by ID or prefix.
func (c *Client) GetSuperTeam(ctx context.Context, id string) (*pb.SuperTeamDetailsResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s", url.PathEscape(id))
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateSuperTeam creates a new super team.
func (c *Client) CreateSuperTeam(ctx context.Context, req *pb.CreateSuperTeamRequest) (*pb.SuperTeamDetailsResponse, error) {
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/super-teams", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateSuperTeam updates super team details.
func (c *Client) UpdateSuperTeam(ctx context.Context, id string, req *pb.UpdateSuperTeamRequest) (*pb.SuperTeamDetailsResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s", url.PathEscape(id))
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteSuperTeam deletes a super team.
func (c *Client) DeleteSuperTeam(ctx context.Context, id string) error {
	reqPath := fmt.Sprintf("/api/super-teams/%s", url.PathEscape(id))
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodDelete, reqPath, nil, &resp)
}

// GetSuperTeamLimits returns the global super team creation and membership limits for the caller.
func (c *Client) GetSuperTeamLimits(ctx context.Context) (*pb.SuperTeamLimitStatus, error) {
	var resp pb.SuperTeamLimitStatus
	if err := c.DoProto(ctx, http.MethodGet, "/api/super-teams/limits", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserSuperTeamLimits returns limits for a specific user (administrator view).
func (c *Client) GetUserSuperTeamLimits(ctx context.Context, username string) (*pb.SuperTeamLimitStatus, error) {
	reqPath := fmt.Sprintf("/api/super-teams/users/%s/limits", url.PathEscape(username))
	var resp pb.SuperTeamLimitStatus
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetUserSuperTeamLimits updates super team limits for a specific user (administrator action).
func (c *Client) SetUserSuperTeamLimits(ctx context.Context, username string, req *pb.SuperTeamLimitOverrideRequest) (*pb.SuperTeamLimitStatus, error) {
	reqPath := fmt.Sprintf("/api/super-teams/users/%s/limits", url.PathEscape(username))
	var resp pb.SuperTeamLimitStatus
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSuperTeamEligible returns membership candidates for a team.
func (c *Client) GetSuperTeamEligible(ctx context.Context, id string) (*pb.SuperTeamEligibleResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/eligible", url.PathEscape(id))
	var resp pb.SuperTeamEligibleResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AddSuperTeamMembers invites or adds members to a super team.
func (c *Client) AddSuperTeamMembers(ctx context.Context, id string, req *pb.SuperTeamMembersRequest) (*pb.SuperTeamDetailsResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/members", url.PathEscape(id))
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RemoveSuperTeamMember removes a member from a super team.
func (c *Client) RemoveSuperTeamMember(ctx context.Context, id, username string) (*pb.SuperTeamDetailsResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/members/%s", url.PathEscape(id), url.PathEscape(username))
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodDelete, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetSuperTeamMemberLevel updates a member's role level within a super team.
func (c *Client) SetSuperTeamMemberLevel(ctx context.Context, id, username string, req *pb.SuperTeamMemberLevelRequest) (*pb.SuperTeamDetailsResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/members/%s/level", url.PathEscape(id), url.PathEscape(username))
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetSuperTeamMemberVisibility updates whether a membership is publicly visible.
func (c *Client) SetSuperTeamMemberVisibility(ctx context.Context, id, username string, req *pb.SuperTeamMembershipVisibilityRequest) (*pb.SuperTeamDetailsResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/members/%s/visibility", url.PathEscape(id), url.PathEscape(username))
	var resp pb.SuperTeamDetailsResponse
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSuperTeamResources lists resources bound to a super team.
func (c *Client) GetSuperTeamResources(ctx context.Context, id string) (*pb.SuperTeamResourcesResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/resources", url.PathEscape(id))
	var resp pb.SuperTeamResourcesResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BindSuperTeamResource binds a package or container resource to a super team.
func (c *Client) BindSuperTeamResource(ctx context.Context, id string, req *pb.ResourceLockRequest) (*pb.ResourceLockDto, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/resources/bind", url.PathEscape(id))
	var resp pb.ResourceLockDto
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UnbindSuperTeamResource releases a resource lock from a super team.
func (c *Client) UnbindSuperTeamResource(ctx context.Context, id string, req *pb.ResourceLockRequest) (*pb.ResourceLockDto, error) {
	reqPath := fmt.Sprintf("/api/super-teams/%s/resources/unbind", url.PathEscape(id))
	var resp pb.ResourceLockDto
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserSuperTeams retrieves all super teams the current user belongs to.
func (c *Client) GetUserSuperTeams(ctx context.Context) (*pb.UserSuperTeamsResponse, error) {
	var resp pb.UserSuperTeamsResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/super-teams/memberships", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchSuperTeamUsers searches users for invitation to a super team.
func (c *Client) SearchSuperTeamUsers(ctx context.Context, query string) (*pb.SuperTeamUserSearchResponse, error) {
	reqPath := fmt.Sprintf("/api/super-teams/search-users?query=%s", url.QueryEscape(query))
	var resp pb.SuperTeamUserSearchResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
