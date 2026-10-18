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
	"strconv"

	"github.com/404Setup/RenoP/pkg/pb"
)

// ListMessages retrieves a paginated list of messages for the authenticated user.
func (c *Client) ListMessages(ctx context.Context, limit int, cursor string) (*pb.UserMessageList, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}

	path := "/api/messages"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var resp pb.UserMessageList
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUnreadCount retrieves the number of unread messages for the active session.
func (c *Client) GetUnreadCount(ctx context.Context) (int64, error) {
	var resp pb.UnreadCountResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/messages/unread-count", nil, &resp); err != nil {
		return 0, err
	}
	return int64(resp.UnreadCount), nil
}

// MarkMessageRead marks a single message as read.
func (c *Client) MarkMessageRead(ctx context.Context, messageID string) error {
	path := fmt.Sprintf("/api/messages/%s/read", url.PathEscape(messageID))
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodPost, path, nil, &resp)
}

// MarkAllMessagesRead marks all unread messages as read.
func (c *Client) MarkAllMessagesRead(ctx context.Context) (*pb.MarkAllReadResponse, error) {
	var resp pb.MarkAllReadResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/messages/read-all", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ClearMessages clears all messages.
func (c *Client) ClearMessages(ctx context.Context) (*pb.ClearMessagesResponse, error) {
	var resp pb.ClearMessagesResponse
	if err := c.DoProto(ctx, http.MethodDelete, "/api/messages", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
