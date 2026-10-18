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

// Search performs a package search across configured repositories.
func (c *Client) Search(ctx context.Context, query, repo string) (*pb.RepositorySearchResponse, error) {
	q := url.Values{}
	if query != "" {
		q.Set("q", query)
	}
	if repo != "" {
		q.Set("repo", repo)
	}

	path := "/api/search"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}

	var resp pb.RepositorySearchResponse
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetRepoDetails retrieves repository details including configuration and statistics.
func (c *Client) GetRepoDetails(ctx context.Context, repo string) (*pb.RepoDetailsResponse, error) {
	path := fmt.Sprintf("/api/repositories/%s", url.PathEscape(repo))
	var resp pb.RepoDetailsResponse
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetVersions lists package versions for a repository package.
func (c *Client) GetVersions(ctx context.Context, repo, pkg string) (*pb.VersionsResponse, error) {
	path := fmt.Sprintf("/api/repositories/%s/packages/%s/versions", url.PathEscape(repo), url.PathEscape(pkg))
	var resp pb.VersionsResponse
	if err := c.DoProto(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
