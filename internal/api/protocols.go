/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package api

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/cargo"
	"renop/internal/service/docker"
	"renop/internal/service/maven"
	"renop/internal/service/npm"
	"renop/internal/storage/repositorygate"

	"github.com/404Setup/RenoP/pkg/pb"
)

type apiRepoStats struct {
	totalFiles    int64
	artifactCount int64
	metadataCount int64
	totalSize     int64
	artifactSize  int64
	metadataSize  int64
}

// ProtocolAPIHandler defines the API-layer adapter plugin for a storage repository format.
type ProtocolAPIHandler struct {
	ID                   string
	Aliases              []string
	MountRoutes          func(router fiber.Router, state *core.AppState)
	AlwaysInvokeCanRead  bool
	CanRead              func(state *core.AppState, user *config.User, repo *config.Repository, path string, isRoot bool, direct bool) (bool, error)
	VisibleMetadataPaths func(state *core.AppState, user *config.User, repository string, paths []string) ([]bool, error)
	MetadataPathFilter   func(state *core.AppState, user *config.User, repository string) (func(string) bool, error)
	CustomDetailsRoot    func(state *core.AppState, user *config.User, repo *config.Repository) (*FileDetails, bool, error)
	CustomRepoStats      func(state *core.AppState, user *config.User, repo *config.Repository) (apiRepoStats, bool, error)
	Search               func(state *core.AppState, cfg *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error)
	CheckLatestFileLock  func(state *core.AppState, cfg *config.Config, repo *config.Repository, localFilePath string) error
}

var (
	protocolAPIMu       sync.RWMutex
	protocolAPIRegistry = map[string]ProtocolAPIHandler{}
	protocolAPIOrder    []string
)

func init() {
	registerBuiltinProtocolAPIs()
}

func registerBuiltinProtocolAPIs() {
	registerProtocolAPI(ProtocolAPIHandler{
		ID:      config.RepositoryFormatMaven,
		Aliases: []string{config.RepositoryFormatMavenClassic},
		CanRead: func(state *core.AppState, user *config.User, repo *config.Repository, path string, isRoot bool, _ bool) (bool, error) {
			return maven.CanReadRepository(state, user, repo, path, isRoot)
		},
		VisibleMetadataPaths: maven.VisibleMetadataPaths,
		MetadataPathFilter:   maven.MetadataPathFilter,
		Search: func(state *core.AppState, cfg *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
			if repo.UsesModernMavenLayout() {
				return searchModernMavenRepository(state, repo, user, query, limit)
			}
			return searchFileTreeRepository(state, cfg.StoragePath, repo, user, query, limit)
		},
		CheckLatestFileLock: func(state *core.AppState, cfg *config.Config, repo *config.Repository, localFilePath string) error {
			release := repositorygate.AcquireMutation(repo.Name)
			defer release()
			relative, err := filepath.Rel(filepath.Join(cfg.StoragePath, repo.Name), localFilePath)
			if err != nil {
				return fiber.ErrBadRequest
			}
			locks, err := state.GetDB().GetMavenPathLocks(repo.Name, filepath.ToSlash(relative), false)
			if err != nil {
				return fiber.ErrServiceUnavailable
			}
			if core.ReadLocked(locks) {
				return fiber.ErrNotFound
			}
			return nil
		},
	})
	registerProtocolAPI(ProtocolAPIHandler{
		ID: config.RepositoryFormatFiles,
		Search: func(state *core.AppState, cfg *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
			return searchFileTreeRepository(state, cfg.StoragePath, repo, user, query, limit)
		},
	})
	registerProtocolAPI(ProtocolAPIHandler{
		ID: config.RepositoryFormatCargo,
		CanRead: func(state *core.AppState, user *config.User, repo *config.Repository, path string, isRoot bool, _ bool) (bool, error) {
			return cargo.CanReadRepository(state, user, repo, path, isRoot)
		},
		VisibleMetadataPaths: cargo.VisibleMetadataPaths,
		Search: func(state *core.AppState, _ *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
			return searchCargoRepository(state, user, repo, query, limit)
		},
	})
	registerProtocolAPI(ProtocolAPIHandler{
		ID: config.RepositoryFormatNPM,
		CanRead: func(state *core.AppState, user *config.User, repo *config.Repository, path string, isRoot bool, _ bool) (bool, error) {
			return npm.CanReadRepository(state, user, repo, path, isRoot)
		},
		VisibleMetadataPaths: npm.VisibleMetadataPaths,
		Search: func(state *core.AppState, _ *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
			return searchNPMRepository(state, repo, user, query, limit)
		},
	})
	registerProtocolAPI(ProtocolAPIHandler{
		ID:                  config.RepositoryFormatDocker,
		MountRoutes:         docker.SetupAPIRoutes,
		AlwaysInvokeCanRead: true,
		CanRead: func(state *core.AppState, user *config.User, repo *config.Repository, _ string, _ bool, _ bool) (bool, error) {
			return docker.CanReadDocker(state, user, repo, repo.Name), nil
		},
		CustomDetailsRoot: func(state *core.AppState, user *config.User, repo *config.Repository) (*FileDetails, bool, error) {
			if !docker.CanReadDocker(state, user, repo, repo.Name) {
				return nil, true, fiber.ErrForbidden
			}
			return &FileDetails{
				Type:   FileDetailsTypeDirectory,
				Name:   repo.Name,
				Format: config.RepositoryFormatDocker,
			}, true, nil
		},
		CustomRepoStats: func(state *core.AppState, user *config.User, repo *config.Repository) (apiRepoStats, bool, error) {
			var stats apiRepoStats
			db := state.GetDB()
			if db == nil {
				return stats, true, nil
			}
			if user.CheckModeratePermission(repo.Name) {
				totalImages, totalTags, blobSize, err := db.GetDockerRepositoryStats(repo.Name)
				if err == nil {
					stats.totalFiles = totalImages + totalTags
					stats.artifactCount = totalImages
					stats.metadataCount = totalTags
					stats.totalSize = blobSize
					stats.artifactSize = blobSize
				}
				return stats, true, nil
			}
			if images, err := db.ListDockerImages(repo.Name, "", 100); err == nil {
				filtered, err := docker.FilterReadableDockerImages(state, user, repo, images)
				if err != nil {
					return stats, true, fiber.NewError(fiber.StatusServiceUnavailable, "Repository metadata is unavailable")
				}
				for _, image := range filtered {
					if image == nil {
						continue
					}
					stats.artifactCount++
					stats.metadataCount += int64(image.TagCount)
				}
				stats.totalFiles = stats.artifactCount + stats.metadataCount
			}
			return stats, true, nil
		},
		Search: func(state *core.AppState, _ *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
			return searchDockerRepository(state, repo, user, query, limit)
		},
	})

	nativeSearch := func(state *core.AppState, _ *config.Config, repo *config.Repository, user *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
		return searchNativeRepository(state, repo, user, query, limit)
	}
	registerProtocolAPI(ProtocolAPIHandler{
		ID:          config.RepositoryFormatConan,
		MountRoutes: setupNativeRoutes,
		Search:      nativeSearch,
	})
	for _, native := range []struct {
		id      string
		aliases []string
	}{
		{id: config.RepositoryFormatConda, aliases: []string{config.RepositoryFormatCondaNative}},
		{id: config.RepositoryFormatAPK},
		{id: config.RepositoryFormatAPT},
		{id: config.RepositoryFormatRPM, aliases: []string{config.RepositoryFormatYUM}},
	} {
		registerProtocolAPI(ProtocolAPIHandler{
			ID:      native.id,
			Aliases: native.aliases,
			Search:  nativeSearch,
		})
	}

	gitSearch := func(_ *core.AppState, _ *config.Config, repo *config.Repository, _ *config.User, query string, limit int) (*pb.RepositorySearchResponse, error) {
		return searchGitRepository(repo, query, limit)
	}
	registerProtocolAPI(ProtocolAPIHandler{
		ID:          config.RepositoryFormatGithub,
		MountRoutes: setupGitRepoRoutes,
		Search:      gitSearch,
	})
	registerProtocolAPI(ProtocolAPIHandler{
		ID:     config.RepositoryFormatGitLab,
		Search: gitSearch,
	})
}

func registerProtocolAPI(handler ProtocolAPIHandler) {
	id := strings.ToLower(strings.TrimSpace(handler.ID))
	if id == "" {
		return
	}
	handler.ID = id
	protocolAPIMu.Lock()
	defer protocolAPIMu.Unlock()
	if _, exists := protocolAPIRegistry[id]; !exists {
		protocolAPIOrder = append(protocolAPIOrder, id)
	}
	protocolAPIRegistry[id] = handler
	for _, alias := range handler.Aliases {
		trimmed := strings.ToLower(strings.TrimSpace(alias))
		if trimmed != "" && trimmed != id && !slices.Contains(handler.Aliases[:0], trimmed) {
			aliasHandler := handler
			aliasHandler.ID = trimmed
			aliasHandler.Aliases = nil
			protocolAPIRegistry[trimmed] = aliasHandler
		}
	}
}

func lookupProtocolAPI(repo *config.Repository) (ProtocolAPIHandler, bool) {
	if repo == nil {
		return ProtocolAPIHandler{}, false
	}
	protocolAPIMu.RLock()
	defer protocolAPIMu.RUnlock()
	if h, ok := protocolAPIRegistry[repo.ConfiguredFormat()]; ok {
		return h, true
	}
	if h, ok := protocolAPIRegistry[repo.NormalizedFormat()]; ok {
		return h, true
	}
	h, ok := protocolAPIRegistry[repo.Engine().Protocol]
	return h, ok
}

func mountProtocolAPIRoutes(router fiber.Router, state *core.AppState) {
	protocolAPIMu.RLock()
	handlers := make([]ProtocolAPIHandler, 0, len(protocolAPIOrder))
	for _, id := range protocolAPIOrder {
		if h, ok := protocolAPIRegistry[id]; ok {
			handlers = append(handlers, h)
		}
	}
	protocolAPIMu.RUnlock()
	for _, h := range handlers {
		if h.MountRoutes != nil {
			h.MountRoutes(router, state)
		}
	}
}
