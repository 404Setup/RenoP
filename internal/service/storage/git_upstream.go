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
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goccy/go-json"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/proxy/outbound"
	"renop/internal/utils"
	"renop/pkg/securenet"
)

type gitClientCacheKey struct {
	proxyURL string
	username string
	password string
}

var (
	gitClientCacheMu sync.RWMutex
	gitClientCache   = make(map[gitClientCacheKey]*http.Client)
)

func gitHTTPClient(cfg *config.Config, proxySelection string) (*http.Client, error) {
	var proxyConfig *config.OutboundProxy
	if cfg != nil {
		var err error
		proxyConfig, err = outboundproxy.ResolveMirrorSelection(proxySelection, cfg.Proxy)
		if err != nil {
			return nil, err
		}
	}
	var key gitClientCacheKey
	if proxyConfig != nil {
		key = gitClientCacheKey{
			proxyURL: proxyConfig.URL,
			username: proxyConfig.Username,
			password: proxyConfig.Password,
		}
	}
	gitClientCacheMu.RLock()
	if cached := gitClientCache[key]; cached != nil {
		gitClientCacheMu.RUnlock()
		return cached, nil
	}
	gitClientCacheMu.RUnlock()

	transport := &http.Transport{
		Proxy:                 securenet.WrapProxyFunc(http.ProxyFromEnvironment),
		DialContext:           securenet.DialContext(10*time.Second, 30*time.Second),
		TLSClientConfig:       utils.SecureTLSConfig(),
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	if proxyConfig != nil {
		if err := outboundproxy.ConfigureTransport(transport, proxyConfig); err != nil {
			return nil, err
		}
	}
	securenet.HardenTransport(transport)
	client := &http.Client{
		Transport: transport,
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
	gitClientCacheMu.Lock()
	if existing := gitClientCache[key]; existing != nil {
		gitClientCacheMu.Unlock()
		return existing, nil
	}
	gitClientCache[key] = client
	gitClientCacheMu.Unlock()
	return client, nil
}

func legacyGitHTTPClient(cfg *config.Config, proxySelection string) (*http.Client, error) {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSClientConfig:       utils.SecureTLSConfig(),
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	if cfg != nil {
		proxyConfig, err := outboundproxy.ResolveMirrorSelection(proxySelection, cfg.Proxy)
		if err != nil {
			return nil, err
		}
		if proxyConfig != nil {
			if err := outboundproxy.ConfigureTransport(transport, proxyConfig); err != nil {
				return nil, err
			}
		}
	}
	return &http.Client{
		Transport: transport,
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
	}, nil
}

func pruneGitWorkflowRuns(state *core.AppState, storagePath, repoName, owner, upstreamRepo, keepActionID string) {
	actionsDir := filepath.Join(storagePath, repoName, owner, upstreamRepo, "actions")
	entries, err := os.ReadDir(actionsDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != keepActionID {
			dirToRemove := filepath.Join(actionsDir, entry.Name())
			_ = filepath.Walk(dirToRemove, func(path string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					state.Inner.FileIndex.RemoveFile(filepath.ToSlash(path))
				}
				return nil
			})
			_ = os.RemoveAll(dirToRemove)
		}
	}
}

func pruneGitReleases(state *core.AppState, storagePath, repoName, owner, upstreamRepo, keepTag string) {
	releasesDir := filepath.Join(storagePath, repoName, owner, upstreamRepo, "releases")
	entries, err := os.ReadDir(releasesDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		entryName := entry.Name()
		tag := strings.TrimSuffix(strings.TrimSuffix(entryName, ".zip"), ".tar.gz")
		if tag != keepTag && entryName != keepTag {
			targetToRemove := filepath.Join(releasesDir, entryName)
			if entry.IsDir() {
				_ = filepath.Walk(targetToRemove, func(path string, info os.FileInfo, err error) error {
					if err == nil && !info.IsDir() {
						state.Inner.FileIndex.RemoveFile(filepath.ToSlash(path))
					}
					return nil
				})
				_ = os.RemoveAll(targetToRemove)
			} else {
				state.Inner.FileIndex.RemoveFile(filepath.ToSlash(targetToRemove))
				_ = os.Remove(targetToRemove)
			}
		}
	}
}

// CheckGitRepoUpstream checks if a GitHub or GitLab repository exists upstream,
// and returns the canonical "owner/repo" slug (detecting renames and transfers).
func CheckGitRepoUpstream(ctx context.Context, cfg *config.Config, repo *config.Repository, owner, upstreamRepo string) (canonicalSlug string, exists bool, err error) {
	return checkGitRepoUpstream(ctx, cfg, repo, owner, upstreamRepo, true)
}

var gitUpstreamCheckerOverride atomic.Pointer[func(ctx context.Context, cfg *config.Config, repo *config.Repository, owner, upstreamRepo string) (canonicalSlug string, exists bool, err error)]

// SetGitUpstreamChecker overrides empty-mirror upstream checks (used by tests) and returns the previous override.
func SetGitUpstreamChecker(fn func(ctx context.Context, cfg *config.Config, repo *config.Repository, owner, upstreamRepo string) (canonicalSlug string, exists bool, err error)) func(ctx context.Context, cfg *config.Config, repo *config.Repository, owner, upstreamRepo string) (canonicalSlug string, exists bool, err error) {
	prev := gitUpstreamCheckerOverride.Load()
	if fn == nil {
		gitUpstreamCheckerOverride.Store(nil)
	} else {
		gitUpstreamCheckerOverride.Store(&fn)
	}
	if prev == nil {
		return nil
	}
	return *prev
}

func checkGitRepoUpstream(ctx context.Context, cfg *config.Config, repo *config.Repository, owner, upstreamRepo string, allowWebFallback bool) (canonicalSlug string, exists bool, err error) {
	if repo == nil || owner == "" || upstreamRepo == "" {
		return "", false, errors.New("invalid repository parameters")
	}
	client, err := gitHTTPClient(cfg, repo.EffectiveProxy())
	if err != nil {
		return "", false, err
	}

	baseMirrorURL := ""
	if len(repo.Mirrors) > 0 && repo.Mirrors[0].URL != "" {
		baseMirrorURL = strings.TrimRight(repo.Mirrors[0].URL, "/")
	}

	if baseMirrorURL == "" {
		if override := gitUpstreamCheckerOverride.Load(); override != nil && *override != nil {
			return (*override)(ctx, cfg, repo, owner, upstreamRepo)
		}
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if repo.NormalizedFormat() == config.RepositoryFormatGithub {
		apiBase := "https://api.github.com"
		if baseMirrorURL != "" {
			apiBase = baseMirrorURL
		}
		apiURL := fmt.Sprintf("%s/repos/%s/%s", apiBase, owner, upstreamRepo)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		if err != nil {
			return "", false, err
		}
		req.Header.Set("User-Agent", "RenoP-GitRepo-Mirror/1")
		req.Header.Set("Accept", "application/vnd.github+json")
		if token := repo.EffectiveGitHubToken(); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var payload gitHubRepoResponse
				if err := json.NewDecoder(resp.Body).Decode(&payload); err == nil && payload.FullName != "" {
					return payload.FullName, true, nil
				}
				return owner + "/" + upstreamRepo, true, nil
			}
			if resp.StatusCode == http.StatusNotFound {
				return "", false, nil
			}
		}

		if !allowWebFallback {
			if err != nil {
				return "", false, err
			}
			return "", false, fmt.Errorf("upstream returned status %d", resp.StatusCode)
		}

		// Fallback to direct web URL check if API returned rate limit / forbidden or error
		webURL := fmt.Sprintf("https://github.com/%s/%s", owner, upstreamRepo)
		webReq, err := http.NewRequestWithContext(ctx, http.MethodGet, webURL, nil)
		if err != nil {
			return "", false, err
		}
		webReq.Header.Set("User-Agent", "RenoP-GitRepo-Mirror/1")
		webResp, err := client.Do(webReq)
		if err != nil {
			return "", false, err
		}
		defer webResp.Body.Close()
		if webResp.StatusCode == http.StatusNotFound {
			return "", false, nil
		}
		if webResp.StatusCode == http.StatusOK {
			cleanPath := strings.Trim(webResp.Request.URL.Path, "/")
			parts := strings.Split(cleanPath, "/")
			if len(parts) >= 2 {
				return parts[0] + "/" + parts[1], true, nil
			}
			return owner + "/" + upstreamRepo, true, nil
		}
		return "", false, fmt.Errorf("upstream returned status %d", webResp.StatusCode)
	}

	if repo.NormalizedFormat() == config.RepositoryFormatGitLab {
		apiBase := "https://gitlab.com"
		if baseMirrorURL != "" {
			apiBase = baseMirrorURL
		}
		projectEscaped := url.PathEscape(owner + "/" + upstreamRepo)
		apiURL := fmt.Sprintf("%s/api/v4/projects/%s", apiBase, projectEscaped)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		if err != nil {
			return "", false, err
		}
		req.Header.Set("User-Agent", "RenoP-GitRepo-Mirror/1")
		if token := repo.EffectiveGitLabToken(); token != "" {
			req.Header.Set("PRIVATE-TOKEN", token)
		}

		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var payload gitLabProjectResponse
				if err := json.NewDecoder(resp.Body).Decode(&payload); err == nil && payload.PathWithNamespace != "" {
					return payload.PathWithNamespace, true, nil
				}
				return owner + "/" + upstreamRepo, true, nil
			}
			if resp.StatusCode == http.StatusNotFound {
				return "", false, nil
			}
		}

		if !allowWebFallback {
			if err != nil {
				return "", false, err
			}
			return "", false, fmt.Errorf("upstream returned status %d", resp.StatusCode)
		}

		// Fallback to direct web URL check
		webURL := fmt.Sprintf("https://gitlab.com/%s/%s", owner, upstreamRepo)
		webReq, err := http.NewRequestWithContext(ctx, http.MethodGet, webURL, nil)
		if err != nil {
			return "", false, err
		}
		webReq.Header.Set("User-Agent", "RenoP-GitRepo-Mirror/1")
		webResp, err := client.Do(webReq)
		if err != nil {
			return "", false, err
		}
		defer webResp.Body.Close()
		if webResp.StatusCode == http.StatusNotFound {
			return "", false, nil
		}
		if webResp.StatusCode == http.StatusOK {
			cleanPath := strings.Trim(webResp.Request.URL.Path, "/")
			parts := strings.Split(cleanPath, "/")
			if len(parts) >= 2 {
				return parts[0] + "/" + parts[1], true, nil
			}
			return owner + "/" + upstreamRepo, true, nil
		}
		return "", false, fmt.Errorf("upstream returned status %d", webResp.StatusCode)
	}

	return "", false, fmt.Errorf("unsupported git provider %s", repo.NormalizedFormat())
}

// UpdateGitRepoRedirect updates the registered repository slug in configuration and persists it.
func UpdateGitRepoRedirect(state *core.AppState, repo *config.Repository, oldSlug, newSlug string) bool {
	if state == nil || repo == nil || oldSlug == "" || newSlug == "" || strings.EqualFold(oldSlug, newSlug) {
		return false
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return false
	}
	targetRepo := cfg.Maven.Repositories[repo.Name]
	if targetRepo == nil || targetRepo.GitRepo == nil {
		return false
	}
	if !targetRepo.GitRepo.RenameRepo(oldSlug, newSlug) {
		return false
	}
	if state.GetDB() != nil {
		_ = state.GetDB().SaveRepositorySettings(cfg.Maven)
	}
	state.Inner.Config.Store(cfg)
	return true
}
