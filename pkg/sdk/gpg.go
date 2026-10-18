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

// ListGPGKeys retrieves the caller's registered OpenPGP/GPG signing keys.
func (c *Client) ListGPGKeys(ctx context.Context) (*pb.GpgKeyList, error) {
	var resp pb.GpgKeyList
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/gpg", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AddGPGKey imports a GPG key reference by key ID or fingerprint.
func (c *Client) AddGPGKey(ctx context.Context, req *pb.GpgKeyReferenceRequest) error {
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodPost, "/api/auth/profile/gpg", req, &resp)
}

// DeleteGPGKey revokes/removes a registered GPG key by its fingerprint.
func (c *Client) DeleteGPGKey(ctx context.Context, fingerprint string) error {
	reqPath := fmt.Sprintf("/api/auth/profile/gpg/%s", url.PathEscape(fingerprint))
	var resp pb.StatusOk
	return c.DoProto(ctx, http.MethodDelete, reqPath, nil, &resp)
}

// ListGPGReleases retrieves GPG publication verification releases.
func (c *Client) ListGPGReleases(ctx context.Context, limit, offset int, username ...string) (*pb.GpgReleaseList, error) {
	if limit <= 0 {
		limit = 20
	}
	reqPath := fmt.Sprintf("/api/auth/profile/gpg/releases?limit=%d&offset=%d", limit, offset)
	if len(username) > 0 && username[0] != "" {
		reqPath += fmt.Sprintf("&username=%s", url.QueryEscape(username[0]))
	}
	var resp pb.GpgReleaseList
	if err := c.DoProto(ctx, http.MethodGet, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
