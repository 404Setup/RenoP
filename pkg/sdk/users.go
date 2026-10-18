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
	"strings"

	"github.com/404Setup/RenoP/pkg/pb"
)

// GetOwnProfile retrieves the full profile of the currently signed-in user.
func (c *Client) GetOwnProfile(ctx context.Context) (*pb.UserProfileDto, error) {
	var resp pb.UserProfileDto
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateProfile updates the profile information for the authenticated account.
func (c *Client) UpdateProfile(ctx context.Context, req *pb.UserProfileDto) (*pb.UserProfileDto, error) {
	var resp pb.UserProfileDto
	if err := c.DoProto(ctx, http.MethodPut, "/api/auth/profile", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateProfileLinks updates external profile URLs/links for the authenticated account.
func (c *Client) UpdateProfileLinks(ctx context.Context, links *pb.UserProfileLinks) (*pb.UserProfileDto, error) {
	var resp pb.UserProfileDto
	if err := c.DoProto(ctx, http.MethodPut, "/api/auth/profile/links", links, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateProfilePrivacy updates public profile visibility preferences for the authenticated account.
func (c *Client) UpdateProfilePrivacy(ctx context.Context, req *pb.UpdateProfilePrivacyRequest) (*pb.UserProfileDto, error) {
	var resp pb.UserProfileDto
	if err := c.DoProto(ctx, http.MethodPut, "/api/auth/profile/privacy", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteOwnAvatar removes the authenticated user's profile avatar.
func (c *Client) DeleteOwnAvatar(ctx context.Context) (*pb.UserProfileDto, error) {
	var resp pb.UserProfileDto
	if err := c.DoProto(ctx, http.MethodDelete, "/api/auth/profile/avatar", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SyncGitHubAvatar synchronizes the authenticated user's avatar from their linked GitHub account.
func (c *Client) SyncGitHubAvatar(ctx context.Context) (*pb.UserProfileDto, error) {
	var resp pb.UserProfileDto
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/avatar/github", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserProfiles fetches public profile information for up to 50 usernames.
func (c *Client) GetUserProfiles(ctx context.Context, usernames []string) (*pb.UserProfilesResponse, error) {
	if len(usernames) == 0 {
		return &pb.UserProfilesResponse{}, nil
	}
	reqPath := fmt.Sprintf("/api/auth/users/profiles?names=%s", url.QueryEscape(strings.Join(usernames, ",")))
	var resp pb.UserProfilesResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchUsers searches users by username prefix (manager/admin permission required).
func (c *Client) SearchUsers(ctx context.Context, query string) (*pb.UserSearchResponse, error) {
	reqPath := fmt.Sprintf("/api/messages/admin/users?q=%s", url.QueryEscape(query))
	var resp pb.UserSearchResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAccountRetirementPlan retrieves the impact analysis of closing the authenticated account.
func (c *Client) GetAccountRetirementPlan(ctx context.Context) (*pb.AccountRetirementPlan, error) {
	var resp pb.AccountRetirementPlan
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/retirement", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RequestAccountRetirement permanently schedules retirement and deletion of the authenticated account.
func (c *Client) RequestAccountRetirement(ctx context.Context, req *pb.AccountRetirementRequest) (*pb.StatusOk, error) {
	var resp pb.StatusOk
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/retirement", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAccountBanStatus retrieves the suspension status of a specific user.
func (c *Client) GetAccountBanStatus(ctx context.Context, username string) (*pb.AccountBanStatus, error) {
	reqPath := fmt.Sprintf("/api/users/%s/ban", url.PathEscape(username))
	var resp pb.AccountBanStatus
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetAccountBan sets or updates an account suspension (manager privileges required).
func (c *Client) SetAccountBan(ctx context.Context, username string, req *pb.AccountBanRequest) (*pb.AccountBanResponse, error) {
	reqPath := fmt.Sprintf("/api/users/%s/ban", url.PathEscape(username))
	var resp pb.AccountBanResponse
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// LiftAccountBan clears an account suspension (manager privileges required).
func (c *Client) LiftAccountBan(ctx context.Context, username string) error {
	reqPath := fmt.Sprintf("/api/users/%s/ban", url.PathEscape(username))
	return c.DoProto(ctx, http.MethodDelete, reqPath, nil, nil)
}

// GetAccountRetention retrieves retention deadlines for a retired account (manager privileges required).
func (c *Client) GetAccountRetention(ctx context.Context, username string) (*pb.AccountRetirementStatus, error) {
	reqPath := fmt.Sprintf("/api/users/%s/retention", url.PathEscape(username))
	var resp pb.AccountRetirementStatus
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReleaseAccountEmail ends a retired account's email hold early (manager privileges required).
func (c *Client) ReleaseAccountEmail(ctx context.Context, username string) error {
	reqPath := fmt.Sprintf("/api/users/%s/retention/email", url.PathEscape(username))
	return c.DoProto(ctx, http.MethodDelete, reqPath, nil, nil)
}

// PurgeAccountAudit purges a retired account's activity log early (manager privileges required).
func (c *Client) PurgeAccountAudit(ctx context.Context, username string) error {
	reqPath := fmt.Sprintf("/api/users/%s/retention/audit", url.PathEscape(username))
	return c.DoProto(ctx, http.MethodDelete, reqPath, nil, nil)
}
