/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package storage

import (
	"context"
	"crypto/sha256"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"renop/pkg/hex"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
)

type gitBrowserResult struct {
	Status int    `json:"status"`
	Bytes  int    `json:"bytes"`
	Digest string `json:"digest"`
}

func runGitBrowserDownloads(testState *testing.T, app *fiber.App, paths []string) []gitBrowserResult {
	testState.Helper()
	app.Get("/", func(request fiber.Ctx) error {
		return request.Type("html").SendString("<!doctype html><title>Isolated Git download probe</title>")
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(testState, err)
	finished := make(chan error, 1)
	go func() { finished <- app.Listener(listener) }()
	testState.Cleanup(func() {
		require.NoError(testState, app.ShutdownWithTimeout(5*time.Second))
		require.NoError(testState, <-finished)
	})
	arguments, err := json.MarshalOf(paths)
	require.NoError(testState, err)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "node", filepath.Join("testdata", "git-browser-client.mjs"),
		os.Getenv("RENOP_TEST_GIT_BROWSER_CDP"), "http://"+listener.Addr().String(), string(arguments))
	output, err := command.CombinedOutput()
	require.NoError(testState, err, "%s", output)
	var results []gitBrowserResult
	require.NoError(testState, json.UnmarshalOf(output, &results), "%s", output)
	require.Len(testState, results, len(paths))
	return results
}

func TestGitArtifactBrowserStreaming(testState *testing.T) {
	if os.Getenv("RENOP_TEST_GIT_BROWSER_CDP") == "" {
		testState.Skip("Set a loopback RENOP_TEST_GIT_BROWSER_CDP endpoint for isolated browser contracts.")
	}
	for _, provider := range []string{config.RepositoryFormatGithub, config.RepositoryFormatGitLab} {
		testState.Run(provider, func(testState *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if strings.HasSuffix(request.URL.Path, "/empty.zip") || strings.Contains(request.URL.Path, "/456/") {
					writer.Header().Set("Content-Length", "0")
					return
				}
				if !strings.HasSuffix(request.URL.Path, "/fixed.zip") {
					writer.WriteHeader(http.StatusOK)
					writer.(http.Flusher).Flush()
				}
				_, _ = io.WriteString(writer, "archive bytes")
			}))
			testState.Cleanup(upstream.Close)
			policy := config.DefaultGitRepoPolicy()
			policy.RegisteredRepos = []string{"owner/repo"}
			app, _, _ := newGitRouteTestApp(testState, provider, policy, upstream.URL, false)
			paths := []string{
				"/git-mirror/owner/repo/releases/v1/fixed.zip", "/git-mirror/owner/repo/releases/v1/file.zip",
				"/git-mirror/owner/repo/releases/v1/empty.zip", "/git-mirror/owner/repo/actions/123/fixed.zip",
				"/git-mirror/owner/repo/actions/123/file.zip", "/git-mirror/owner/repo/actions/456/empty.zip",
			}
			results := runGitBrowserDownloads(testState, app, paths)
			for index, result := range results {
				require.Equal(testState, http.StatusOK, result.Status, paths[index])
				expected := []byte("archive bytes")
				if strings.HasSuffix(paths[index], "/empty.zip") {
					expected = nil
				}
				digest := sha256.Sum256(expected)
				require.Equal(testState, len(expected), result.Bytes, paths[index])
				require.Equal(testState, hex.EncodeToString(digest[:]), result.Digest, paths[index])
			}
		})
	}
	for _, provider := range []string{config.RepositoryFormatGithub, config.RepositoryFormatGitLab} {
		variable := "RENOP_TEST_GIT_GITHUB_ARTIFACT"
		if provider == config.RepositoryFormatGitLab {
			variable = "RENOP_TEST_GIT_GITLAB_ARTIFACT"
		}
		artifact := os.Getenv(variable)
		if artifact == "" {
			continue
		}
		testState.Run(provider+"/live", func(testState *testing.T) {
			parsed, err := url.Parse(artifact)
			require.NoError(testState, err)
			require.Equal(testState, "https", parsed.Scheme)
			require.Nil(testState, parsed.User)
			require.Empty(testState, parsed.RawQuery)
			require.Empty(testState, parsed.Fragment)
			expectedHost := "github.com"
			if provider == config.RepositoryFormatGitLab {
				expectedHost = "gitlab.com"
			}
			require.Equal(testState, expectedHost, parsed.Host)
			parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
			require.GreaterOrEqual(testState, len(parts), 6)
			remainder := parts[3:]
			if provider == config.RepositoryFormatGitLab {
				require.Equal(testState, "-", parts[2])
				require.Equal(testState, "releases", parts[3])
				remainder = parts[4:]
			} else {
				require.Equal(testState, "releases", parts[2])
			}
			upstreamConfig := config.DefaultConfig()
			proxySelection := "direct"
			if endpoint := os.Getenv("RENOP_TEST_GIT_UPSTREAM_PROXY"); endpoint != "" {
				proxyURL, err := url.Parse(endpoint)
				require.NoError(testState, err)
				require.Contains(testState, []string{"http", "https", "socks5", "socks5h"}, proxyURL.Scheme)
				require.True(testState, net.ParseIP(proxyURL.Hostname()).IsLoopback(), "The test proxy must use a loopback IP address.")
				require.NotEmpty(testState, proxyURL.Port())
				require.Nil(testState, proxyURL.User)
				require.Empty(testState, proxyURL.Path)
				require.Empty(testState, proxyURL.RawQuery)
				require.Empty(testState, proxyURL.Fragment)
				proxySelection = "browser-upstream"
				upstreamConfig.Proxy = config.ProxyConfig{Selected: proxySelection,
					Proxies: []config.OutboundProxy{{Name: proxySelection, URL: endpoint}}}
			}
			client, err := gitHTTPClient(upstreamConfig, proxySelection)
			require.NoError(testState, err)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, artifact, nil)
			require.NoError(testState, err)
			response, err := client.Do(request)
			require.NoError(testState, err)
			defer response.Body.Close()
			require.Equal(testState, http.StatusOK, response.StatusCode)
			body, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
			require.NoError(testState, err)
			require.NotEmpty(testState, body)
			require.LessOrEqual(testState, len(body), 1<<20)
			policy := config.DefaultGitRepoPolicy()
			policy.RegisteredRepos = []string{parts[0] + "/" + parts[1]}
			app, state, _ := newGitRouteTestApp(testState, provider, policy, parsed.Scheme+"://"+parsed.Host, false)
			fixtureConfig := state.Inner.Config.Load()
			fixtureConfig.Proxy = upstreamConfig.Proxy
			fixtureConfig.Maven.Repositories["git-mirror"].Proxy = proxySelection
			path := "/git-mirror/" + parts[0] + "/" + parts[1] + "/releases/" + strings.Join(remainder, "/")
			result := runGitBrowserDownloads(testState, app, []string{path})[0]
			digest := sha256.Sum256(body)
			require.Equal(testState, http.StatusOK, result.Status)
			require.Equal(testState, len(body), result.Bytes)
			require.Equal(testState, hex.EncodeToString(digest[:]), result.Digest)
			require.Equal(testState, []string{parts[0] + "/" + parts[1]},
				state.Inner.Config.Load().Maven.Repositories["git-mirror"].GitRepo.RegisteredRepos)
		})
	}
}
