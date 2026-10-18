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
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/gpg"
	"renop/internal/service/status"
	"renop/internal/storage/repositorygate"
	"renop/internal/utils"
)

func HandleDelete(c fiber.Ctx, state *core.AppState, repo *config.Repository, path string, localFilePath string) error {
	defer invalidateRepositoryCapacity(state, localFilePath)
	defer status.MarkStorageUpdated()
	if path == "" || path == "/" {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	if repo == nil {
		return c.Status(fiber.StatusNotFound).SendString("Repository not found")
	}
	releaseMutation := repositorygate.AcquireMutation(repo.Name)
	defer releaseMutation()
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Repository configuration is unavailable")
	}
	currentRepo := cfg.Maven.Repositories[repo.Name]
	if currentRepo == nil {
		return c.Status(fiber.StatusNotFound).SendString("Repository not found")
	}
	if currentRepo.NormalizedFormat() != repo.NormalizedFormat() {
		return c.Status(fiber.StatusConflict).SendString(ErrRepositoryFormatChanged.Error())
	}
	proto, _ := LookupProtocolByRepo(currentRepo)
	if proto.AcquireDeleteLock != nil {
		releaseResource, err := proto.AcquireDeleteLock(state, currentRepo, path)
		if err != nil {
			if proto.FormatDeleteError != nil {
				return proto.FormatDeleteError(c, err)
			}
			return c.Status(fiber.StatusServiceUnavailable).SendString(err.Error())
		}
		if releaseResource != nil {
			defer releaseResource()
		}
	}
	if proto.AuthorizeDelete != nil {
		if err := proto.AuthorizeDelete(state, auth.GetUser(c), currentRepo, path); err != nil {
			if proto.FormatDeleteError != nil {
				return proto.FormatDeleteError(c, err)
			}
			return c.Status(fiber.StatusForbidden).SendString(err.Error())
		}
	}
	if proto.MutationGuard != nil {
		if err := proto.MutationGuard(state, currentRepo, path); err != nil {
			if proto.FormatMutationError != nil {
				return proto.FormatMutationError(c, err)
			}
			return c.Status(fiber.StatusConflict).SendString(err.Error())
		}
	}
	gpgReleaseStorageMutation.Lock()
	defer gpgReleaseStorageMutation.Unlock()

	isDir := false
	exists := false
	if IsS3Enabled(localFilePath) {
		isDir, _, exists, _ = state.Inner.FileIndex.GetPathState(localFilePath)
	} else {
		info, err := os.Stat(localFilePath)
		if err == nil {
			exists = true
			isDir = info.IsDir()
		}
	}

	if !exists {
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}
	isMaven := currentRepo.Engine().GPG
	if isMaven {
		if err := discardPendingGPGUploads(state, localFilePath, "Artifact or directory was deleted before publication"); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}
	}

	if isDir {
		if IsS3Enabled(localFilePath) {
			s3Prefix := utils.GetS3Key(localFilePath)
			if !strings.HasSuffix(s3Prefix, "/") {
				s3Prefix += "/"
			}
			if err := DeletePrefixFromS3(s3Prefix); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}
		} else {
			if err := os.RemoveAll(localFilePath); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}
		}
		state.Inner.FileIndex.RemoveDir(localFilePath)
		if isMaven {
			if err := deleteGPGRecordsByLocalPrefix(state, c.Params("repo_name"), localFilePath); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}
		}
	} else {
		if artifactPath, isSignature := gpg.ArtifactForDetachedSignature(filepath.ToSlash(localFilePath)); isMaven && isSignature {
			cfg := state.Inner.Config.Load()
			var repo *config.Repository
			if cfg != nil {
				repo = cfg.Maven.Repositories[c.Params("repo_name")]
			}
			if repo != nil && repo.RequireGPGSignature && PathExistsForUpload(state, filepath.FromSlash(artifactPath)) {
				return c.Status(fiber.StatusConflict).SendString("Cannot delete a required GPG signature while its artifact exists")
			}
		}
		if isMaven && gpg.IsProtectedArtifact(filepath.ToSlash(localFilePath)) {
			if err := RemoveArtifactGPGSignature(state, localFilePath); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}
		}

		if err := deleteIndexedFile(state, localFilePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}

		if proto.OnFileDeleted != nil {
			if err := proto.OnFileDeleted(c, state, currentRepo, localFilePath, path); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}
		}
	}

	if proto.OnTreeDeleted != nil {
		if err := proto.OnTreeDeleted(state, currentRepo, localFilePath, path); err != nil {
			if proto.FormatDeleteError != nil {
				return proto.FormatDeleteError(c, err)
			}
			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}
	}
	username, op, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	repoName := c.Params("repo_name")
	details := "Deleted artifact/directory: " + path
	if repoName != "" {
		details = "Repository: " + repoName + ", Path: " + path
	}
	audit.Log(state, &core.AuditLogEntry{
		Username:   username,
		Operator:   op,
		Action:     audit.ActionDelete,
		Details:    details,
		AuthMethod: authMethod,
		SessionID:  sessionID,
		IP:         ip,
	})

	return c.Status(fiber.StatusNoContent).SendString("")
}

func deleteFileHelper(path string) error {
	if IsS3Enabled(path) {
		s3Key := utils.GetS3Key(path)
		return DeleteFromS3(s3Key)
	}
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func deleteIndexedFile(state *core.AppState, path string) error {
	defer invalidateRepositoryCapacity(state, path)
	if err := deleteFileHelper(path); err != nil {
		return err
	}
	if state.Inner.FileIndex != nil {
		state.Inner.FileIndex.RemoveFile(path)
	}
	state.InvalidateFileCache(path)
	return deleteGPGRecordForLocalPath(state, path)
}

// RemoveRepositoryStorage deletes a repository's on-disk (and optional S3) data
// and purges the corresponding file-index / watcher entries.
// s3Cfg may be nil; when non-nil it is used even if the repo is already gone from config.
func RemoveRepositoryStorage(state *core.AppState, storagePath, repoName string, s3Cfg *config.S3Config) {
	if state == nil || state.IsDemo() || storagePath == "" || repoName == "" {
		return
	}
	if !utils.IsValidRepositoryName(repoName) {
		return
	}
	gpgReleaseStorageMutation.Lock()
	defer gpgReleaseStorageMutation.Unlock()

	repoDir := filepath.Join(storagePath, repoName)
	cleanStorage := filepath.Clean(storagePath)
	cleanRepo := filepath.Clean(repoDir)
	if cleanRepo == cleanStorage || !utils.IsSubPath(storagePath, repoDir) {
		return
	}
	_ = discardPendingGPGUploads(state, cleanRepo, "Repository was deleted before publication")

	if s3Cfg != nil && s3Cfg.Enabled {
		s3Prefix := utils.GetS3Key(repoDir)
		if !strings.HasSuffix(s3Prefix, "/") {
			s3Prefix += "/"
		}
		_ = DeletePrefixFromS3Config(s3Cfg, s3Prefix)
	}

	_ = os.RemoveAll(repoDir)

	pathNorm := filepath.ToSlash(cleanRepo)
	if state.Inner.FileIndex != nil {
		state.Inner.FileIndex.RemoveDir(pathNorm)
	}
	if db := state.GetDB(); db != nil {
		_ = db.DeleteStorageFilePrefix(pathNorm)
		_ = db.DeleteGPGSignaturesByRepository(repoName)
	}

	state.Inner.IndexWatcherMutex.Lock()
	if state.Inner.IndexWatcher != nil {
		_ = state.Inner.IndexWatcher.Remove(pathNorm)
	}
	state.Inner.IndexWatcherMutex.Unlock()

	status.MarkStorageUpdated()
}
