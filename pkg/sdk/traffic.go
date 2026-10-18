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

// GetTrafficStatus retrieves traffic quota and usage statistics for the user or IP.
func (c *Client) GetTrafficStatus(ctx context.Context) (*pb.TrafficQuotaStatus, error) {
	var resp pb.TrafficQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, "/api/traffic-quota", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RedeemTrafficCard redeems a traffic top-up card by code.
func (c *Client) RedeemTrafficCard(ctx context.Context, code string) (*pb.TrafficResetCardClaim, error) {
	req := &pb.TrafficResetCardClaim{
		Cdkey:   code,
		Confirm: true,
	}
	var resp pb.TrafficResetCardClaim
	if err := c.DoProto(ctx, http.MethodPost, "/api/traffic/cards/redeem", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTrafficLogs retrieves traffic deduction logs (manager permission required).
func (c *Client) GetTrafficLogs(ctx context.Context, cursor string) (*pb.TrafficLogList, error) {
	path := "/api/traffic-quota/logs"
	if cursor != "" {
		path += fmt.Sprintf("?cursor=%s", url.QueryEscape(cursor))
	}
	var resp pb.TrafficLogList
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListResetCards lists traffic reset cards.
func (c *Client) ListResetCards(ctx context.Context, all bool) (*pb.TrafficResetCardList, error) {
	path := "/api/traffic-quota/cards"
	if all {
		path += "?all=1"
	}
	var resp pb.TrafficResetCardList
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateResetCards generates new traffic reset cards (manager permission required).
func (c *Client) CreateResetCards(ctx context.Context, req *pb.TrafficResetCardRequest) (*pb.TrafficResetCardList, error) {
	var resp pb.TrafficResetCardList
	if err := c.DoProto(ctx, http.MethodPost, "/api/traffic-quota/cards", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ClaimResetCard claims a traffic reset card using its unique code.
func (c *Client) ClaimResetCard(ctx context.Context, req *pb.TrafficResetCardClaim) (*pb.TrafficResetCardList, error) {
	var resp pb.TrafficResetCardList
	if err := c.DoProto(ctx, http.MethodPost, "/api/traffic-quota/cards/claim", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UseResetCard uses an available traffic reset card.
func (c *Client) UseResetCard(ctx context.Context, cardID string) (*pb.TrafficQuotaStatus, error) {
	path := fmt.Sprintf("/api/traffic-quota/cards/%s/use", url.PathEscape(cardID))
	var resp pb.TrafficQuotaStatus
	if err := c.DoProto(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetOwnQuota retrieves current own traffic quota status.
func (c *Client) GetOwnQuota(ctx context.Context) (*pb.TrafficQuotaStatus, error) {
	var resp pb.TrafficQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, "/api/traffic-quota", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserQuota retrieves traffic quota status for a specific user.
func (c *Client) GetUserQuota(ctx context.Context, username string) (*pb.TrafficQuotaStatus, error) {
	path := fmt.Sprintf("/api/traffic-quota/users/%s", url.PathEscape(username))
	var resp pb.TrafficQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetUserQuota updates the traffic quota override for a user.
func (c *Client) SetUserQuota(ctx context.Context, username string, req *pb.TrafficQuotaUserOverrideRequest) (*pb.TrafficQuotaStatus, error) {
	path := fmt.Sprintf("/api/traffic-quota/users/%s", url.PathEscape(username))
	var resp pb.TrafficQuotaStatus
	if err := c.DoProto(ctx, http.MethodPut, path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetIPQuota retrieves traffic quota status for a specific IP.
func (c *Client) GetIPQuota(ctx context.Context, ip string) (*pb.TrafficQuotaStatus, error) {
	path := "/api/traffic-quota/ips"
	if ip != "" {
		path = fmt.Sprintf("/api/traffic-quota/ips/%s", url.PathEscape(ip))
	}
	var resp pb.TrafficQuotaStatus
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
