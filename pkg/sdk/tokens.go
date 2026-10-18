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

// ListTokens returns all API tokens belonging to the authenticated account.
func (c *Client) ListTokens(ctx context.Context) (*pb.APITokenList, error) {
	var resp pb.APITokenList
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/tokens", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateToken creates a new fine-grained API token.
func (c *Client) CreateToken(ctx context.Context, req *pb.APITokenRequest) (*pb.APITokenDetails, error) {
	var resp pb.APITokenDetails
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/tokens", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RevokeToken revokes an API token by ID.
func (c *Client) RevokeToken(ctx context.Context, tokenID string) error {
	path := fmt.Sprintf("/api/auth/tokens/%s", url.PathEscape(tokenID))
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodDelete, path, nil, &resp)
}

// ListProfileTokens lists profile API tokens belonging to the authenticated account.
func (c *Client) ListProfileTokens(ctx context.Context) (*pb.APITokenList, error) {
	var resp pb.APITokenList
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/api-tokens", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetProfileTokenScopes retrieves available API token scopes and target constraints.
func (c *Client) GetProfileTokenScopes(ctx context.Context) (*pb.APITokenScopes, error) {
	var resp pb.APITokenScopes
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/api-tokens/scopes", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateProfileToken creates a new scoped profile API token.
func (c *Client) CreateProfileToken(ctx context.Context, req *pb.APITokenRequest) (*pb.APITokenResult, error) {
	var resp pb.APITokenResult
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/api-tokens", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateProfileToken updates an existing profile API token.
func (c *Client) UpdateProfileToken(ctx context.Context, tokenID string, req *pb.APITokenRequest) (*pb.APITokenResult, error) {
	path := fmt.Sprintf("/api/auth/profile/api-tokens/%s", url.PathEscape(tokenID))
	var resp pb.APITokenResult
	if err := c.DoProto(ctx, http.MethodPut, path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteProfileToken permanently deletes a profile API token.
func (c *Client) DeleteProfileToken(ctx context.Context, tokenID string) error {
	path := fmt.Sprintf("/api/auth/profile/api-tokens/%s", url.PathEscape(tokenID))
	return c.DoProto(ctx, http.MethodDelete, path, nil, nil)
}

// RotateProfileToken rotates the secret of a profile API token.
func (c *Client) RotateProfileToken(ctx context.Context, tokenID string) (*pb.APITokenResult, error) {
	path := fmt.Sprintf("/api/auth/profile/api-tokens/%s/rotate", url.PathEscape(tokenID))
	var resp pb.APITokenResult
	if err := c.DoProto(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetProfileTokenState enables or disables a profile API token.
func (c *Client) SetProfileTokenState(ctx context.Context, tokenID string, disabled bool) (*pb.APITokenState, error) {
	path := fmt.Sprintf("/api/auth/profile/api-tokens/%s/state", url.PathEscape(tokenID))
	req := &pb.APITokenState{Disabled: &disabled}
	var resp pb.APITokenState
	if err := c.DoProto(ctx, http.MethodPut, path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetProfileTokenIPPolicy retrieves the IP policy for a profile API token.
func (c *Client) GetProfileTokenIPPolicy(ctx context.Context, tokenID string) (*pb.APITokenIPPolicy, error) {
	path := fmt.Sprintf("/api/auth/profile/api-tokens/%s/ip-policy", url.PathEscape(tokenID))
	var resp pb.APITokenIPPolicy
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetProfileTokenIPPolicy updates the IP policy for a profile API token.
func (c *Client) SetProfileTokenIPPolicy(ctx context.Context, tokenID string, policy *pb.APITokenIPPolicy) (*pb.APITokenIPPolicy, error) {
	path := fmt.Sprintf("/api/auth/profile/api-tokens/%s/ip-policy", url.PathEscape(tokenID))
	var resp pb.APITokenIPPolicy
	if err := c.DoProto(ctx, http.MethodPut, path, policy, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
