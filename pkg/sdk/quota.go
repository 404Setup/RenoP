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

// GetOwnPublicationQuota retrieves the publication quota status for the authenticated user.
func (c *Client) GetOwnPublicationQuota(ctx context.Context) (*pb.PublicationQuotaStatus, error) {
	var resp pb.PublicationQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, "/api/publication-quota", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserPublicationQuota retrieves the publication quota status for a specified user (requires manager/admin privileges).
func (c *Client) GetUserPublicationQuota(ctx context.Context, username string) (*pb.PublicationQuotaStatus, error) {
	reqPath := fmt.Sprintf("/api/publication-quota/users/%s", url.PathEscape(username))
	var resp pb.PublicationQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetUserPublicationQuota sets or clears a publication quota override for a specified user.
func (c *Client) SetUserPublicationQuota(ctx context.Context, username string, req *pb.PublicationQuotaOverrideRequest) (*pb.PublicationQuotaStatus, error) {
	reqPath := fmt.Sprintf("/api/publication-quota/users/%s", url.PathEscape(username))
	var resp pb.PublicationQuotaStatus
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSuperTeamPublicationQuota retrieves the publication quota status for a global team by prefix.
func (c *Client) GetSuperTeamPublicationQuota(ctx context.Context, prefix string) (*pb.PublicationQuotaStatus, error) {
	reqPath := fmt.Sprintf("/api/publication-quota/super-teams/%s", url.PathEscape(prefix))
	var resp pb.PublicationQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetSuperTeamPublicationQuota sets or clears a publication quota override for a global team by prefix.
func (c *Client) SetSuperTeamPublicationQuota(ctx context.Context, prefix string, req *pb.PublicationQuotaOverrideRequest) (*pb.PublicationQuotaStatus, error) {
	reqPath := fmt.Sprintf("/api/publication-quota/super-teams/%s", url.PathEscape(prefix))
	var resp pb.PublicationQuotaStatus
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetPublicationQuotaSettings retrieves the system-wide publication quota settings (manager privileges required).
func (c *Client) GetPublicationQuotaSettings(ctx context.Context) (*pb.PublicationQuotaConfig, error) {
	var resp pb.PublicationQuotaConfig
	if err := c.DoProto(ctx, http.MethodGet, "/api/settings/publication-quota", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdatePublicationQuotaSettings updates the system-wide publication quota settings (manager privileges required).
func (c *Client) UpdatePublicationQuotaSettings(ctx context.Context, cfg *pb.PublicationQuotaConfig) (*pb.PublicationQuotaConfig, error) {
	var resp pb.PublicationQuotaConfig
	if err := c.DoProto(ctx, http.MethodPut, "/api/settings/publication-quota", cfg, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
