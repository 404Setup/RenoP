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
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/gpg"
	"renop/internal/service/npm"
	"renop/internal/utils"
)

func npmProtocol() Protocol {
	handler := npm.Handler{Store: packageStore{}}
	return Protocol{
		ID:   config.RepositoryFormatNPM,
		Read: npm.CanReadRepository,
		Prepare: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, path string) (string, bool, error) {
			if handled, err := handler.Handle(c, state, repo, storagePath, path); handled {
				return path, true, err
			}
			if !isRepositoryRead(c) {
				return path, true, c.Status(fiber.StatusMethodNotAllowed).SendString("npm repositories must be modified through npm registry endpoints")
			}
			normalized, valid := npm.NormalizeRegistryPath(path)
			if !valid {
				return path, true, c.Status(fiber.StatusBadRequest).SendString("Bad Request")
			}
			return normalized, false, nil
		},
		CheckReadLocks: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, _ string, path string) (func(), bool, error) {
			handled, err := npm.HandleReadLocks(c, state, repo, path)
			return nil, handled, err
		},
		OnFileDeleted: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, localFilePath, reqPath string) error {
			if pkgName, pkgVer, _, ok := npm.ClassifyTarballPathWithStorage(reqPath); ok {
				repoName := c.Params("repo_name")
				if repoName == "" && repo != nil {
					repoName = repo.Name
				}
				deleteNPMCompanionFiles(state, repoName, localFilePath, pkgName, pkgVer)
			}
			return nil
		},
		AuthorizeMirrorWrite: func(state *core.AppState, repo *config.Repository, path string) error {
			return npm.EnsureMirrorPathMutable(state, repo, path)
		},
		RecordMirroredArtifact: func(state *core.AppState, repo *config.Repository, path string, size, _ int64) error {
			err := npm.RecordMirroredPath(state, repo, path, size)
			if err == nil && repo != nil && repo.PNPREnabled {
				npm.SchedulePNPRGeneration(state, NewPackageStore(), repo.Name)
			}
			return err
		},
		OnSettingsSaved: func(state *core.AppState, repo *config.Repository) {
			if repo != nil && repo.PNPREnabled && state != nil && !state.IsDemo() {
				npm.SchedulePNPRGeneration(state, NewPackageStore(), repo.Name)
			}
		},
		MountAPIRoutes: func(api fiber.Router, state *core.AppState) {
			npm.SetupRoutes(api, state, NewPackageStore())
		},
		CleanupMetadata: func(state *core.AppState, repoName string) error {
			if db := state.GetDB(); db != nil {
				return db.DeleteNPMRepository(repoName)
			}
			return nil
		},
	}
}

func deleteNPMCompanionFiles(state *core.AppState, repoName, localFilePath, packageName, version string) {
	if state == nil || state.Inner == nil || repoName == "" {
		return
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return
	}
	repoRoot := filepath.Join(cfg.StoragePath, repoName)
	deletedNorm := filepath.ToSlash(localFilePath)
	db := state.GetDB()
	for _, relPath := range npm.CompanionPathsForVersion(packageName, version) {
		companion := filepath.Join(repoRoot, filepath.FromSlash(relPath))
		if !utils.IsSubPath(repoRoot, companion) || filepath.ToSlash(companion) == deletedNorm {
			continue
		}
		if state.Inner.FileIndex != nil && state.Inner.FileIndex.HasFile(companion) {
			_ = deleteIndexedFile(state, companion)
		} else if !IsS3Enabled(companion) {
			if _, err := os.Stat(companion); err == nil {
				_ = os.Remove(companion)
				if state.Inner.FileIndex != nil {
					state.Inner.FileIndex.RemoveFile(companion)
				}
				state.InvalidateFileCache(companion)
			}
		}
		if db != nil && strings.HasSuffix(relPath, ".tgz") {
			_ = db.DeleteGPGSignature(gpg.ArtifactKey(repoName, relPath))
		}
	}
}
