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

// GetStatistics retrieves a paginated page of download statistics for the authenticated caller.
func (c *Client) GetStatistics(ctx context.Context, page, limit int32) (*pb.DownloadStatisticsPage, error) {
	reqPath := fmt.Sprintf("/api/statistics?page=%d&limit=%d", page, limit)
	var resp pb.DownloadStatisticsPage
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserStatistics retrieves download statistics for a specific user (manager/admin privileges required).
func (c *Client) GetUserStatistics(ctx context.Context, username string, page, limit int32) (*pb.DownloadStatisticsPage, error) {
	reqPath := fmt.Sprintf("/api/statistics/users/%s?page=%d&limit=%d", url.PathEscape(username), page, limit)
	var resp pb.DownloadStatisticsPage
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSystemStatistics retrieves system-wide download statistics (manager/admin privileges required).
func (c *Client) GetSystemStatistics(ctx context.Context, page, limit int32) (*pb.DownloadStatisticsPage, error) {
	reqPath := fmt.Sprintf("/api/statistics/system?page=%d&limit=%d", page, limit)
	var resp pb.DownloadStatisticsPage
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
