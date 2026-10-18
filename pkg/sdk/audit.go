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

// GetUserAuditLogs retrieves audit activity logs for a specific account (manager permission required).
func (c *Client) GetUserAuditLogs(ctx context.Context, username string, page, pageSize int32) (*pb.AuditLogList, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	reqPath := fmt.Sprintf("/api/auth/users/%s/audit-logs?page=%d&page_size=%d", url.PathEscape(username), page, pageSize)
	var resp pb.AuditLogList
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetGlobalAuditLogs retrieves system-wide audit activity logs (administrator permission required).
func (c *Client) GetGlobalAuditLogs(ctx context.Context, page, pageSize int32) (*pb.AuditLogList, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	reqPath := fmt.Sprintf("/api/auth/logs?page=%d&page_size=%d", page, pageSize)
	var resp pb.AuditLogList
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteSelfAuditLogs requests deletion of personal audit logs (if permitted).
func (c *Client) DeleteSelfAuditLogs(ctx context.Context) error {
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodDelete, "/api/auth/profile/audit-logs", nil, &resp)
}

// DeleteUserAuditLogs purges audit logs for a specific account (administrator permission required).
func (c *Client) DeleteUserAuditLogs(ctx context.Context, username string) error {
	reqPath := fmt.Sprintf("/api/auth/users/%s/audit-logs", url.PathEscape(username))
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodDelete, reqPath, nil, &resp)
}

// DeleteGlobalAuditLogs purges all global system audit logs (administrator permission required).
func (c *Client) DeleteGlobalAuditLogs(ctx context.Context) error {
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodDelete, "/api/auth/logs", nil, &resp)
}
