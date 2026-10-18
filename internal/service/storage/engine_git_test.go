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
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/storage/index"
	"renop/internal/utils"
	"renop/pkg/securenet"
)

func TestGitArtifactStreamFraming(t *testing.T) {
	for _, provider := range []string{config.RepositoryFormatGithub, config.RepositoryFormatGitLab} {
		for _, action := range []string{"releases/v1/file.zip", "actions/123/file.zip"} {
			for _, chunked := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/chunked=%t", provider, action, chunked), func(t *testing.T) {
					upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
						if chunked {
							writer.WriteHeader(http.StatusOK)
							writer.(http.Flusher).Flush()
						}
						_, _ = io.WriteString(writer, "archive bytes")
					}))
					defer upstream.Close()
					policy := config.DefaultGitRepoPolicy()
					policy.RegisteredRepos = []string{"owner/repo"}
					app, _, _ := newGitRouteTestApp(t, provider, policy, upstream.URL, false)
					response, err := app.Test(httptest.NewRequest(http.MethodGet, "/git-mirror/owner/repo/"+action, nil))
					require.NoError(t, err)
					defer response.Body.Close()
					require.Equal(t, http.StatusOK, response.StatusCode)
					body, err := io.ReadAll(response.Body)
					require.NoError(t, err)
					require.Equal(t, "archive bytes", string(body))
				})
			}
		}
	}
}

func TestGitDownloadClientAndTruncatedStream(t *testing.T) {
	client, err := gitHTTPClient(config.DefaultConfig(), "direct")
	require.NoError(t, err)
	require.Equal(t, 30*time.Minute, client.Timeout, "large artifact transfers need a bounded timeout longer than the former 60 seconds")
	var failure error
	var completed int64
	reader := &countingReadCloser{reader: io.NopCloser(strings.NewReader("short")), expected: 20,
		onError: func(err error) { failure = err }, onDone: func(total int64) { completed = total }}
	_, err = io.ReadAll(reader)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.True(t, errors.Is(failure, io.ErrUnexpectedEOF))
	require.EqualValues(t, 5, completed)
	require.NoError(t, reader.Close())
}

func TestGitArtifactStreamingOverHTTP(t *testing.T) {
	for _, provider := range []string{config.RepositoryFormatGithub, config.RepositoryFormatGitLab} {
		t.Run(provider, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if strings.HasSuffix(request.URL.Path, "/empty.zip") || strings.Contains(request.URL.Path, "/456/") {
					writer.Header().Set("Content-Length", "0")
					return
				}
				writer.WriteHeader(http.StatusOK)
				writer.(http.Flusher).Flush()
				_, _ = io.WriteString(writer, "archive bytes")
			}))
			t.Cleanup(upstream.Close)
			policy := config.DefaultGitRepoPolicy()
			policy.RegisteredRepos = []string{"owner/repo"}
			app, _, _ := newGitRouteTestApp(t, provider, policy, upstream.URL, false)
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			finished := make(chan error, 1)
			go func() { finished <- app.Listener(listener) }()
			t.Cleanup(func() {
				require.NoError(t, app.ShutdownWithTimeout(5*time.Second))
				require.NoError(t, <-finished)
			})
			transport := &http.Transport{}
			t.Cleanup(transport.CloseIdleConnections)
			client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
			for _, action := range []string{"releases/v1", "actions/123"} {
				for _, artifact := range []string{"file.zip", "empty.zip", "file.zip"} {
					artifactAction := action
					if action == "actions/123" && artifact == "empty.zip" {
						artifactAction = "actions/456"
					}
					address := "http://" + listener.Addr().String() + "/git-mirror/owner/repo/" + artifactAction + "/" + artifact
					response, err := client.Get(address)
					require.NoError(t, err)
					body, readErr := io.ReadAll(response.Body)
					require.NoError(t, response.Body.Close())
					require.NoError(t, readErr)
					require.Equal(t, http.StatusOK, response.StatusCode)
					if artifact == "empty.zip" {
						require.Empty(t, body)
					} else {
						require.Equal(t, "archive bytes", string(body))
					}
				}
			}
		})
	}
}

func newGitRouteTestApp(t *testing.T, format string, policy *config.GitRepoPolicy, upstreamURL string, persist bool) (*fiber.App, *core.AppState, string) {
	t.Helper()
	config.ClearRepoCacheConfigs()
	t.Cleanup(config.ClearRepoCacheConfigs)
	storageDir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.StoragePath = storageDir

	repo := &config.Repository{
		Name:       "git-mirror",
		Format:     format,
		Visibility: "PUBLIC",
		Mirrors: []config.Mirror{
			{URL: upstreamURL, Persist: persist},
		},
		GitRepo: policy,
	}
	cfg.Maven.Repositories["git-mirror"] = repo

	db, err := database.InitDB(config.DatabaseConfig{Driver: "sqlite", Dsn: filepath.Join(storageDir, "git.db")})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	state := core.NewAppState()
	state.Inner.DB = db
	state.Inner.Config.Store(cfg)
	state.Inner.FileIndex = index.NewFileIndex()
	state.Inner.FileCache = core.NewFileByteCache(1 << 20)

	app := fiber.New(fiber.Config{UnescapePath: false})
	app.All("/:repo_name/*", func(c fiber.Ctx) error { return HandleRepository(c, state) })

	return app, state, storageDir
}

func TestGitArtifactRedirectSlug(testState *testing.T) {
	for _, testCase := range []struct {
		name     string
		provider string
		target   string
		expected string
	}{
		{"github-release", config.RepositoryFormatGithub, "https://github.com/new-owner/new-repo/releases/download/v1/file.zip", "new-owner/new-repo"},
		{"github-archive", config.RepositoryFormatGithub, "https://github.com/new-owner/new-repo/archive/refs/tags/v1.zip", "new-owner/new-repo"},
		{"gitlab-release", config.RepositoryFormatGitLab, "https://gitlab.com/new-owner/new-repo/-/releases/v1/downloads/file.zip", "new-owner/new-repo"},
		{"gitlab-job", config.RepositoryFormatGitLab, "https://gitlab.com/new-owner/new-repo/-/jobs/123/artifacts/download", "new-owner/new-repo"},
		{"gitlab-archive", config.RepositoryFormatGitLab, "https://gitlab.com/new-owner/new-repo/-/archive/v1/file.zip", "new-owner/new-repo"},
		{"gitlab-api-artifact", config.RepositoryFormatGitLab, "https://gitlab.com/api/v4/projects/123/packages/generic/fixture/v1/file.zip", ""},
		{"gitlab-login", config.RepositoryFormatGitLab, "https://gitlab.com/users/sign_in", ""},
		{"github-cdn", config.RepositoryFormatGithub, "https://release-assets.githubusercontent.com/new-owner/new-repo/releases/v1/file.zip", ""},
		{"github-api", config.RepositoryFormatGithub, "https://api.github.com/repos/new-owner/new-repo/actions/artifacts/123/zip", ""},
		{"missing-repository", config.RepositoryFormatGithub, "https://github.com/new-owner//releases/download/v1/file.zip", ""},
		{"unsupported-provider", config.RepositoryFormatMaven, "https://github.com/new-owner/new-repo/releases/download/v1/file.zip", ""},
	} {
		testState.Run(testCase.name, func(testState *testing.T) {
			target, err := url.Parse(testCase.target)
			require.NoError(testState, err)
			require.Equal(testState, testCase.expected, gitArtifactRedirectSlug(testCase.provider, target))
		})
	}
	require.Empty(testState, gitArtifactRedirectSlug(config.RepositoryFormatGitLab, nil))
}

func TestGitRepoEngine_ArtifactRedirectIdentity(testState *testing.T) {
	for _, provider := range []string{config.RepositoryFormatGithub, config.RepositoryFormatGitLab} {
		for _, testCase := range []struct {
			name           string
			resource       bool
			canonical      string
			metadataStatus int
			expected       string
		}{
			{"api-artifact", true, "owner/repo", http.StatusOK, "owner/repo"},
			{"other-project-asset", false, "owner/repo", http.StatusOK, "owner/repo"},
			{"confirmed-move", false, "new-owner/new-repo", http.StatusOK, "new-owner/new-repo"},
			{"missing-metadata", false, "", http.StatusNotFound, "owner/repo"},
			{"unavailable-metadata", false, "", http.StatusServiceUnavailable, "owner/repo"},
		} {
			testState.Run(provider+"/"+testCase.name, func(testState *testing.T) {
				metadataPath := "/repos/owner/repo"
				redirectURL := "https://github.com/new-owner/new-repo/releases/download/v1/file.zip"
				if provider == config.RepositoryFormatGitLab {
					metadataPath = "/api/v4/projects/owner/repo"
					redirectURL = "https://gitlab.com/new-owner/new-repo/-/releases/v1/downloads/file.zip"
				}
				if testCase.resource {
					redirectURL = "https://github.com/api/v4/packages/fixture/v1/file.zip"
					if provider == config.RepositoryFormatGitLab {
						redirectURL = "https://gitlab.com/api/v4/projects/123/packages/generic/fixture/v1/file.zip"
					}
				}
				var metadataCalls atomic.Int32
				upstream := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
					if request.URL.Path == metadataPath {
						metadataCalls.Add(1)
						if testCase.metadataStatus != http.StatusOK {
							writer.WriteHeader(testCase.metadataStatus)
							return
						}
						field := "full_name"
						if provider == config.RepositoryFormatGitLab {
							field = "path_with_namespace"
						}
						_, _ = fmt.Fprintf(writer, "{\"%s\":\"%s\"}", field, testCase.canonical)
						return
					}
					if request.Host != "github.com" && request.Host != "gitlab.com" {
						http.Redirect(writer, request, redirectURL, http.StatusFound)
						return
					}
					_, _ = io.WriteString(writer, "archive bytes")
				}))
				testState.Cleanup(upstream.Close)
				baseTransport := upstream.Client().Transport.(*http.Transport).Clone()
				baseTransport.TLSClientConfig.ServerName = "example.com"
				baseTransport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, network, upstream.Listener.Addr().String())
				}
				securenet.HardenTransport(baseTransport)
				cacheKey := gitClientCacheKey{proxyURL: upstream.URL}
				gitClientCacheMu.Lock()
				gitClientCache[cacheKey] = &http.Client{
					Transport: baseTransport,
					Timeout:   30 * time.Minute,
					CheckRedirect: func(req *http.Request, via []*http.Request) error {
						if err := utils.AntiMITMCheckRedirect(req, via); err != nil {
							return err
						}
						if len(via) > 0 && req.URL.Host != via[0].URL.Host {
							req.Header.Del("Authorization")
							req.Header.Del("PRIVATE-TOKEN")
						}
						return nil
					},
				}
				gitClientCacheMu.Unlock()
				testState.Cleanup(func() {
					gitClientCacheMu.Lock()
					delete(gitClientCache, cacheKey)
					gitClientCacheMu.Unlock()
				})
				policy := config.DefaultGitRepoPolicy()
				policy.RegisteredRepos = []string{"owner/repo"}
				app, state, _ := newGitRouteTestApp(testState, provider, policy, upstream.URL, false)
				cfg := state.Inner.Config.Load()
				cfg.Proxy = config.ProxyConfig{Selected: "redirect-probe", Proxies: []config.OutboundProxy{{Name: "redirect-probe", URL: upstream.URL}}}
				response, err := app.Test(httptest.NewRequest(http.MethodGet, "/git-mirror/owner/repo/releases/v1/file.zip", nil))
				require.NoError(testState, err)
				defer response.Body.Close()
				body, err := io.ReadAll(response.Body)
				require.NoError(testState, err)
				require.Equal(testState, http.StatusOK, response.StatusCode)
				require.Equal(testState, "archive bytes", string(body))
				require.Equal(testState, []string{testCase.expected}, state.Inner.Config.Load().Maven.Repositories["git-mirror"].GitRepo.RegisteredRepos)
				if testCase.resource {
					require.Zero(testState, metadataCalls.Load())
				} else {
					require.EqualValues(testState, 1, metadataCalls.Load())
				}
			})
		}
	}
}

func TestGitRepoEngine_PathRouting(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("mock content"))
	}))
	defer upstream.Close()

	policy := config.DefaultGitRepoPolicy()
	policy.RegisteredRepos = []string{"404Setup/RenoP"}
	app, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, policy, upstream.URL, false)

	// Too short path
	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/404Setup", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	// Unsupported action type
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/404Setup/RenoP/issues/1", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusNotFound, resp.StatusCode)

	// Valid releases path
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/404Setup/RenoP/releases/v1.0.0.zip", nil)
	resp, err = app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	require.Equal(t, "mock content", string(body))
}

func TestGitRepoEngine_StrictVsLaxMode(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data"))
	}))
	defer upstream.Close()

	// Strict mode: unregistered repo must be rejected with 403
	strictPolicy := config.DefaultGitRepoPolicy()
	strictPolicy.Mode = config.GitRepoModeStrict
	strictPolicy.RegisteredRepos = []string{"allowed/repo"}
	strictApp, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, strictPolicy, upstream.URL, false)

	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/unregistered/repo/releases/v1.0.0.zip", nil)
	resp, err := strictApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusForbidden, resp.StatusCode)

	// Allowed repo in strict mode
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/allowed/repo/releases/v1.0.0.zip", nil)
	resp, err = strictApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	// Lax mode: any repo allowed, auto-registered
	laxPolicy := config.DefaultGitRepoPolicy()
	laxPolicy.Mode = config.GitRepoModeLax
	laxPolicy.RegisteredRepos = []string{}
	laxApp, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, laxPolicy, upstream.URL, false)

	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/any/repo/releases/v1.0.0.zip", nil)
	resp, err = laxApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.True(t, laxPolicy.IsRepoRegistered("any/repo"))
}

func TestGitRepoEngine_ResourceLocking(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data"))
	}))
	defer upstream.Close()

	policy := config.DefaultGitRepoPolicy()
	policy.RegisteredRepos = []string{"owner/locked-repo"}
	app, state, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, policy, upstream.URL, false)

	// Set repository lock
	err := state.GetDB().SetResourceLock(&core.ResourceLock{
		Format: "github", Repository: "git-mirror", Name: "owner/locked-repo",
		Source:   core.ResourceLockSystem,
		Mode:     core.ResourceLockRead,
		Reason:   "prohibited",
		LockedAt: time.Now().UnixMilli(),
	}, "", "")
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/locked-repo/releases/v1.0.0.zip", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusLocked, resp.StatusCode)
}

func TestGitRepoEngine_DailyTrafficLimit(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("12345"))
	}))
	defer upstream.Close()

	policy := config.DefaultGitRepoPolicy()
	policy.MaxDailyTrafficBytes = 10
	policy.RegisteredRepos = []string{"owner/repo"}
	app, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, policy, upstream.URL, false)

	// Exceed daily traffic manually
	recordGitDailyTraffic("git-mirror", "owner/repo", 10)

	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/v1.0.0.zip", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
}

func TestGitRepoEngine_MaxVersionSize(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "200")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(make([]byte, 200))
	}))
	defer upstream.Close()

	policy := config.DefaultGitRepoPolicy()
	policy.MaxVersionSizeBytes = 100 // 100 bytes limit
	policy.RegisteredRepos = []string{"owner/repo"}
	app, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, policy, upstream.URL, false)

	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/v1.0.0.zip", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusRequestEntityTooLarge, resp.StatusCode)
}

func TestGitRepoEngine_CachingAndRetentionPruning(t *testing.T) {
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("artifact data"))
	}))
	defer upstream.Close()

	policy := config.DefaultGitRepoPolicy()
	policy.RegisteredRepos = []string{"owner/repo"}
	app, _, storageDir := newGitRouteTestApp(t, config.RepositoryFormatGithub, policy, upstream.URL, true)

	// First request: downloads and caches
	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/actions/101/artifact.zip", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, 1, upstreamCalls)

	// Verify file exists on disk
	expectedPath := filepath.Join(storageDir, "git-mirror", "owner", "repo", "actions", "101", "artifact.zip")
	_, err = os.Stat(expectedPath)
	require.NoError(t, err)

	// Second request for the same file: served from cache
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/actions/101/artifact.zip", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, 1, upstreamCalls) // Upstream was not called again!

	// New action run: should prune older run 101 because RetainLatestWorkflowRuns is true
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/actions/102/artifact.zip", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, 2, upstreamCalls)

	// Verify run 101 was pruned from disk
	_, err = os.Stat(expectedPath)
	require.True(t, os.IsNotExist(err), "older workflow run 101 must be pruned")

	// Verify run 102 exists
	newExpectedPath := filepath.Join(storageDir, "git-mirror", "owner", "repo", "actions", "102", "artifact.zip")
	_, err = os.Stat(newExpectedPath)
	require.NoError(t, err)
}

func TestGitRepoEngine_GitLabArtifacts(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "gitlab response for %s", r.URL.Path)
	}))
	defer upstream.Close()

	policy := config.DefaultGitRepoPolicy()
	policy.RegisteredRepos = []string{"gitlab-org/gitlab"}
	app, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGitLab, policy, upstream.URL, false)

	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/gitlab-org/gitlab/actions/555/build.zip", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	require.Contains(t, string(body), "gitlab response")
}

func TestGitRepoEngine_ReleaseAssetVsArchive(t *testing.T) {
	var requestedPath string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	// GitHub testing
	ghPolicy := config.DefaultGitRepoPolicy()
	ghPolicy.RegisteredRepos = []string{"owner/repo"}
	ghApp, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGithub, ghPolicy, upstream.URL, false)

	// 1. GitHub release asset (.zip)
	req := httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/download/v1.0.0/app.zip", nil)
	resp, err := ghApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "/owner/repo/releases/download/v1.0.0/app.zip", requestedPath)

	// 2. GitHub release asset (.tar.gz)
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/download/v1.0.0/app.tar.gz", nil)
	resp, err = ghApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "/owner/repo/releases/download/v1.0.0/app.tar.gz", requestedPath)

	// 3. GitHub release asset without download segment
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/v1.0.0/app.zip", nil)
	resp, err = ghApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "/owner/repo/releases/download/v1.0.0/app.zip", requestedPath)

	// 4. GitHub source code archive (.zip)
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/v1.0.0.zip", nil)
	resp, err = ghApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "/owner/repo/archive/refs/tags/v1.0.0.zip", requestedPath)

	// GitLab testing
	glPolicy := config.DefaultGitRepoPolicy()
	glPolicy.RegisteredRepos = []string{"owner/repo"}
	glApp, _, _ := newGitRouteTestApp(t, config.RepositoryFormatGitLab, glPolicy, upstream.URL, false)

	// 5. GitLab release asset (.tar.gz)
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/download/v1.0.0/app.tar.gz", nil)
	resp, err = glApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "/owner/repo/-/releases/v1.0.0/downloads/app.tar.gz", requestedPath)

	// 6. GitLab source code archive (.tar.gz)
	req = httptest.NewRequest(http.MethodGet, "http://repo.example/git-mirror/owner/repo/releases/v1.0.0.tar.gz", nil)
	resp, err = glApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "/owner/repo/-/archive/v1.0.0/repo-v1.0.0.tar.gz", requestedPath)
}

func TestCheckGitRepoUpstream(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/old-org/old-repo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"full_name": "new-org/new-repo"}`))
	})
	mux.HandleFunc("/repos/missing/repo", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/api/v4/projects/gitlab-old%2Frepo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"path_with_namespace": "gitlab-new/repo"}`))
	})
	mux.HandleFunc("/api/v4/projects/missing%2Frepo", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	cfg := config.DefaultConfig()
	ghRepo := &config.Repository{
		Format:  config.RepositoryFormatGithub,
		Mirrors: []config.Mirror{{URL: server.URL}},
	}

	canonical, exists, err := CheckGitRepoUpstream(t.Context(), cfg, ghRepo, "old-org", "old-repo")
	require.NoError(t, err)
	require.True(t, exists)
	require.Equal(t, "new-org/new-repo", canonical)

	canonical, exists, err = CheckGitRepoUpstream(t.Context(), cfg, ghRepo, "missing", "repo")
	require.NoError(t, err)
	require.False(t, exists)
	require.Empty(t, canonical)

	glRepo := &config.Repository{
		Format:  config.RepositoryFormatGitLab,
		Mirrors: []config.Mirror{{URL: server.URL}},
	}

	canonical, exists, err = CheckGitRepoUpstream(t.Context(), cfg, glRepo, "gitlab-old", "repo")
	require.NoError(t, err)
	require.True(t, exists)
	require.Equal(t, "gitlab-new/repo", canonical)

	canonical, exists, err = CheckGitRepoUpstream(t.Context(), cfg, glRepo, "missing", "repo")
	require.NoError(t, err)
	require.False(t, exists)
	require.Empty(t, canonical)
}
