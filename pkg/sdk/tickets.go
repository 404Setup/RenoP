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

// ListTicketsOptions specifies filter criteria for listing review and support tickets.
type ListTicketsOptions struct {
	View   string
	Status string
	Types  string
	Limit  int
	Offset int
}

// ListTickets retrieves paginated review or support tickets visible to the caller.
func (c *Client) ListTickets(ctx context.Context, opts ListTicketsOptions) (*pb.ReviewTaskListResponse, error) {
	params := url.Values{}
	if opts.View != "" {
		params.Set("view", opts.View)
	}
	if opts.Status != "" {
		params.Set("status", opts.Status)
	}
	if opts.Types != "" {
		params.Set("types", opts.Types)
	}
	if opts.Limit > 0 {
		params.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Offset > 0 {
		params.Set("offset", strconv.Itoa(opts.Offset))
	}

	reqPath := "/api/tickets"
	if qs := params.Encode(); qs != "" {
		reqPath += "?" + qs
	}

	var resp pb.ReviewTaskListResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTicket retrieves a single review task or support ticket by ID.
func (c *Client) GetTicket(ctx context.Context, id string) (*pb.ReviewTaskDto, error) {
	reqPath := fmt.Sprintf("/api/tickets/%s", url.PathEscape(id))
	var resp pb.ReviewTaskDto
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTicket submits a new support ticket or publication review request.
func (c *Client) CreateTicket(ctx context.Context, req *pb.CreateTicketRequest) (*pb.ReviewTaskDto, error) {
	var resp pb.ReviewTaskDto
	if err := c.DoProto(ctx, http.MethodPost, "/api/tickets", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// TicketAction performs a lifecycle state transition on a ticket (e.g. claim, release, cancel, close).
func (c *Client) TicketAction(ctx context.Context, id string, req *pb.TicketActionRequest) (*pb.ReviewTaskDto, error) {
	reqPath := fmt.Sprintf("/api/tickets/%s/action", url.PathEscape(id))
	var resp pb.ReviewTaskDto
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReviewDecision records an approval or rejection decision on a review task.
func (c *Client) ReviewDecision(ctx context.Context, id string, req *pb.ReviewDecisionRequest) (*pb.ReviewTaskDto, error) {
	reqPath := fmt.Sprintf("/api/tickets/%s/decision", url.PathEscape(id))
	var resp pb.ReviewTaskDto
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// TransferReview requests or executes a review ownership transfer to a super team.
func (c *Client) TransferReview(ctx context.Context, id string, req *pb.SuperTeamTransferReviewRequest) (*pb.ReviewTaskDto, error) {
	reqPath := fmt.Sprintf("/api/tickets/%s/transfer", url.PathEscape(id))
	var resp pb.ReviewTaskDto
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListTicketFiles retrieves the files staged under a publication review ticket.
func (c *Client) ListTicketFiles(ctx context.Context, id string) (*pb.ReviewFileListResponse, error) {
	reqPath := fmt.Sprintf("/api/tickets/%s/files", url.PathEscape(id))
	var resp pb.ReviewFileListResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListTicketMessages retrieves the discussion messages associated with a review ticket.
func (c *Client) ListTicketMessages(ctx context.Context, id, cursor string, limit int) (*pb.ReviewMessageListResponse, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	reqPath := fmt.Sprintf("/api/tickets/%s/messages", url.PathEscape(id))
	if qs := params.Encode(); qs != "" {
		reqPath += "?" + qs
	}
	var resp pb.ReviewMessageListResponse
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateTicketMessage posts a new comment message on a ticket.
func (c *Client) CreateTicketMessage(ctx context.Context, id string, req *pb.CreateReviewMessageRequest) (*pb.ReviewMessageDto, error) {
	reqPath := fmt.Sprintf("/api/tickets/%s/messages", url.PathEscape(id))
	var resp pb.ReviewMessageDto
	if err := c.DoProto(ctx, http.MethodPost, reqPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
