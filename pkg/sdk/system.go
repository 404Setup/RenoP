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

// GetInstanceStatus retrieves operational health, version, and component status of the RenoP instance.
func (c *Client) GetInstanceStatus(ctx context.Context) (*pb.InstanceStatus, error) {
	var resp pb.InstanceStatus
	if err := c.DoProto(ctx, http.MethodGet, "/api/status/instance", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSelfAuditLogs fetches a paginated audit trail of actions performed by or on the current account.
func (c *Client) GetSelfAuditLogs(ctx context.Context, page, pageSize int32) (*pb.AuditLogList, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	reqPath := fmt.Sprintf("/api/auth/profile/audit-logs?page=%d&page_size=%d", page, pageSize)
	var resp pb.AuditLogList
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetRegistrationSettings retrieves the instance-wide account registration and rate-limiting policy.
func (c *Client) GetRegistrationSettings(ctx context.Context) (*pb.RegistrationConfig, error) {
	var resp pb.RegistrationConfig
	if err := c.DoProto(ctx, http.MethodGet, "/api/settings/registration", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateRegistrationSettings updates the instance registration policy (manager/admin permission required).
func (c *Client) UpdateRegistrationSettings(ctx context.Context, cfg *pb.RegistrationConfig) (*pb.RegistrationConfig, error) {
	var resp pb.RegistrationConfig
	if err := c.DoProto(ctx, http.MethodPut, "/api/settings/registration", cfg, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDownloadStatistics retrieves repository download counting toggles.
func (c *Client) GetDownloadStatistics(ctx context.Context) (*pb.RepositoryDownloadStatisticsResponse, error) {
	var resp pb.RepositoryDownloadStatisticsResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/settings/repositories/download-statistics", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateDownloadStatistics toggles download counting for a specific repository.
func (c *Client) UpdateDownloadStatistics(ctx context.Context, repo string, enabled bool) (*pb.RepositoryDownloadStatisticsEntry, error) {
	req := &pb.UpdateRepositoryDownloadStatisticsRequest{Enabled: enabled}
	reqPath := fmt.Sprintf("/api/settings/repositories/%s/download-statistics", url.PathEscape(repo))
	var resp pb.RepositoryDownloadStatisticsEntry
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetPublicationReviews retrieves package publication review requirements per repository.
func (c *Client) GetPublicationReviews(ctx context.Context) (*pb.RepositoryPublicationReviewsResponse, error) {
	var resp pb.RepositoryPublicationReviewsResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/settings/repositories/publication-reviews", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdatePublicationReview configures publication review requirements for a repository.
func (c *Client) UpdatePublicationReview(ctx context.Context, repo, policy string) (*pb.RepositoryPublicationReviewEntry, error) {
	req := &pb.UpdateRepositoryPublicationReviewRequest{Policy: policy}
	reqPath := fmt.Sprintf("/api/settings/repositories/%s/publication-reviews", url.PathEscape(repo))
	var resp pb.RepositoryPublicationReviewEntry
	if err := c.DoProto(ctx, http.MethodPut, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSuperTeamSettings retrieves global team limits and policies (manager privileges required).
func (c *Client) GetSuperTeamSettings(ctx context.Context) (*pb.SuperTeamConfig, error) {
	var resp pb.SuperTeamConfig
	if err := c.DoProto(ctx, http.MethodGet, "/api/settings/super-teams", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateSuperTeamSettings updates global team limits and policies (manager privileges required).
func (c *Client) UpdateSuperTeamSettings(ctx context.Context, cfg *pb.SuperTeamConfig) (*pb.SuperTeamConfig, error) {
	var resp pb.SuperTeamConfig
	if err := c.DoProto(ctx, http.MethodPut, "/api/settings/super-teams", cfg, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUpdateStatus retrieves the current server update status.
func (c *Client) GetUpdateStatus(ctx context.Context) (*pb.UpdateState, error) {
	var resp pb.UpdateState
	if err := c.DoProto(ctx, http.MethodGet, "/api/updater/status", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CheckUpdates triggers a check for new server updates.
func (c *Client) CheckUpdates(ctx context.Context) (*pb.UpdateState, error) {
	var resp pb.UpdateState
	if err := c.DoProto(ctx, http.MethodPost, "/api/updater/check", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// InstallUpdate downloads and prepares the latest server update.
func (c *Client) InstallUpdate(ctx context.Context) (*pb.UpdateState, error) {
	var resp pb.UpdateState
	if err := c.DoProto(ctx, http.MethodPost, "/api/updater/install", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RestartAfterUpdate triggers a server restart to apply the prepared update.
func (c *Client) RestartAfterUpdate(ctx context.Context) (*pb.UpdateState, error) {
	var resp pb.UpdateState
	if err := c.DoProto(ctx, http.MethodPost, "/api/updater/restart", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
