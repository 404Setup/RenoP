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
	"encoding/xml"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/gpg"
	"renop/internal/service/maven/javadocs"
	"renop/internal/storage/artifactpolicy"
	"renop/internal/storage/repositorygate"
	"renop/internal/utils"
)

func mavenProtocol() Protocol {
	return Protocol{
		ID:                          config.RepositoryFormatMaven,
		Aliases:                     []string{config.RepositoryFormatMavenClassic},
		GeneratesCompanionChecksums: true,
		ValidateUploadPath: func(localFilePath string) error {
			return artifactpolicy.ValidateMavenName(localFilePath)
		},
		ValidateUploadFile: func(localFilePath, tempPath string) error {
			return artifactpolicy.ValidateMavenUpload(localFilePath, tempPath)
		},
		IsMutableMetadataPath: isMutableMavenMetadataPath,
		Read: func(state *core.AppState, user *config.User, repo *config.Repository, path string, root bool) (bool, error) {
			if authorizer := GetMavenHooks().ReadAuthorizer; authorizer != nil {
				return authorizer(state, user, repo, path, root)
			}
			return readRepositoryFiles(state, user, repo, path, root)
		},
		AuthorizeWrite: func(c fiber.Ctx, state *core.AppState, user *config.User, repo *config.Repository, path string) (bool, error) {
			authorizer := GetMavenHooks().MutationAuthorizer
			if authorizer == nil {
				return true, c.Status(fiber.StatusServiceUnavailable).SendString("Maven domain authorization is unavailable")
			}
			level := core.MavenPermissionPublish
			if c.Method() == fiber.MethodDelete {
				level = core.MavenPermissionVersion
			}
			if err := authorizer(state, user, repo, path, level); err != nil {
				return true, mavenMutationError(c, err)
			}
			return false, nil
		},
		AuthorizeDirectUpload: func(state *core.AppState, user *config.User, repo *config.Repository, path string) error {
			if err := artifactpolicy.ValidateMavenName(path); err != nil {
				return err
			}
			authorizer := GetMavenHooks().MutationAuthorizer
			if authorizer == nil {
				return core.ErrDatabaseUnavailable
			}
			return authorizer(state, user, repo, path, core.MavenPermissionPublish)
		},
		CheckReadLocks: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, path string) (func(), bool, error) {
			readLocks := GetMavenHooks().ReadLocks
			if readLocks == nil {
				return nil, false, nil
			}
			release := repositorygate.AcquireMutation(repo.Name)
			if handled, err := readLocks(c, state, repo, storagePath, path); handled {
				return release, true, err
			}
			return release, false, nil
		},
		CheckReviewFileLock: func(state *core.AppState, _ *config.Repository, file *core.ReviewFile) error {
			if state == nil || file == nil {
				return core.ErrDatabaseUnavailable
			}
			release := repositorygate.AcquireMutation(file.Repository)
			defer release()
			if state.GetDB() == nil {
				return core.ErrDatabaseUnavailable
			}
			locks, err := state.GetDB().GetMavenPathLocks(file.Repository, file.Path, false)
			if err != nil {
				return err
			}
			if core.ReadLocked(locks) {
				return core.ErrReviewFileNotFound
			}
			return nil
		},
		MutationGuard: func(state *core.AppState, repo *config.Repository, path string) error {
			if guard := GetMavenHooks().MutationGuard; guard != nil {
				return guard(state, repo, path)
			}
			return nil
		},
		FormatMutationError: mavenMutationError,
		UploadChallenge: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, path string) error {
			return RequireMavenUploadCaptcha(c, state, repo, path)
		},
		ResolvePublicationQuota: func(state *core.AppState, username string, repo *config.Repository, relative string) (string, int64, error) {
			var publications int64
			if strings.HasSuffix(strings.ToLower(filepath.Base(relative)), ".pom") {
				publications = 1
			}
			ownerResolver := GetMavenHooks().PublicationQuotaOwner
			if ownerResolver == nil {
				return "", publications, nil
			}
			teamPrefix, err := ownerResolver(state, username, repo, relative)
			return teamPrefix, publications, err
		},
		OnFileDeleted: cleanupMavenJarOnDelete,
		AuthorizeMirrorWrite: func(state *core.AppState, repo *config.Repository, path string) error {
			if guard := GetMavenHooks().MutationGuard; guard != nil {
				return guard(state, repo, path)
			}
			return nil
		},
		OnArtifactStored: func(localPath string) {
			if strings.HasSuffix(localPath, "-javadoc.jar") {
				javadocs.CleanupJavadoc(localPath)
			}
		},
		OnUploadCommit: func(state *core.AppState, _ *config.Repository, localFilePath string, existed bool) error {
			if isSnapshotArtifactPath(localFilePath) && !isArtifactCompanionPath(localFilePath) {
				if existed {
					if err := removeArtifactCompanions(state, localFilePath); err != nil {
						return err
					}
				}
				if err := cleanupSupersededUniqueSnapshots(state, localFilePath); err != nil {
					return err
				}
			}
			return nil
		},
		OnUploadCommitted: func(_ *core.AppState, _ *config.Repository, localFilePath string) {
			if strings.HasSuffix(localFilePath, "-javadoc.jar") {
				javadocs.CleanupJavadoc(localFilePath)
				if !IsS3Enabled(localFilePath) {
					go func() {
						_, _ = javadocs.EnsureJavadocExtractedBlocking(localFilePath)
					}()
				}
			}
		},
		OnArtifactStoredWithState: func(state *core.AppState, repo *config.Repository, localPath string) {
			if state == nil || repo == nil {
				return
			}
			if gpg.IsProtectedArtifact(filepath.ToSlash(localPath)) {
				gpgReleaseStorageMutation.Lock()
				err := RemoveArtifactGPGSignature(state, localPath)
				gpgReleaseStorageMutation.Unlock()
				if err != nil {
					log.Printf("failed to invalidate stale GPG signature for mirrored artifact %s: %v", localPath, err)
				}
			}
			if isMavenMetadataPath(localPath) {
				state.InvalidateFileCache(localPath)
				if err := cleanupSnapshotArtifactsFromMetadata(state, localPath); err != nil {
					log.Printf("failed to reconcile Maven SNAPSHOT metadata %s: %v", localPath, err)
				}
				return
			}
			if isSnapshotArtifactPath(localPath) && !isArtifactCompanionPath(localPath) {
				if err := cleanupSupersededUniqueSnapshots(state, localPath); err != nil {
					log.Printf("failed to clean superseded Maven SNAPSHOT artifact %s: %v", localPath, err)
				}
			}
		},
		RecordMirroredArtifact: func(state *core.AppState, repo *config.Repository, path string, size, modTime int64) error {
			if recorder := GetMavenHooks().MirrorRecorder; recorder != nil {
				return recorder(state, repo.Name, path, size, modTime)
			}
			return nil
		},
		CleanupMetadata: func(state *core.AppState, repoName string) error {
			if db := state.GetDB(); db != nil {
				return db.DeleteMavenRepository(repoName)
			}
			return nil
		},
	}
}

func cleanupMavenJarOnDelete(_ fiber.Ctx, state *core.AppState, _ *config.Repository, localFilePath, _ string) error {
	if !strings.HasSuffix(strings.ToLower(localFilePath), ".jar") {
		return nil
	}
	dir := filepath.Dir(localFilePath)
	ext := filepath.Ext(localFilePath)
	fileStem := strings.TrimSuffix(filepath.Base(localFilePath), ext)
	if strings.HasSuffix(localFilePath, "-javadoc.jar") {
		javadocs.CleanupJavadoc(localFilePath)
	}
	extensions := []string{
		".jar.md5", ".jar.sha1", ".jar.sha256", ".jar.sha512", ".jar.asc",
		".pom", ".pom.md5", ".pom.sha1", ".pom.sha256", ".pom.sha512", ".pom.asc",
		".module", ".module.md5", ".module.sha1", ".module.sha256", ".module.sha512", ".module.asc",
	}
	for _, sidecarExt := range extensions {
		toDelete := filepath.Join(dir, fileStem+sidecarExt)
		if state.Inner.FileIndex.HasFile(toDelete) {
			if err := deleteIndexedFile(state, toDelete); err != nil {
				return err
			}
		}
	}

	version := filepath.Base(dir)
	artifactDir := filepath.Dir(dir)
	metadataPath := filepath.Join(artifactDir, "maven-metadata.xml")
	if !state.Inner.FileIndex.HasFile(metadataPath) {
		return nil
	}
	return state.Inner.FileIndex.UpdateMetadataCallback(func() error {
		var (
			src io.ReadCloser
			err error
		)
		if IsS3Enabled(metadataPath) {
			src, _, err = DownloadFromS3(utils.GetS3Key(metadataPath))
		} else {
			src, err = os.Open(metadataPath)
		}
		if err != nil {
			return err
		}
		var metadata config.Metadata
		decErr := xml.NewDecoder(src).Decode(&metadata)
		_ = src.Close()
		if decErr != nil {
			return decErr
		}
		var newVersions []string
		found := false
		if metadata.Versioning != nil && metadata.Versioning.Versions != nil {
			for _, v := range metadata.Versioning.Versions.Version {
				if v == version {
					found = true
				} else {
					newVersions = append(newVersions, v)
				}
			}
		}
		if !found {
			return nil
		}
		if len(newVersions) == 0 {
			if err := deleteIndexedFile(state, metadataPath); err != nil {
				return err
			}
			for _, checksumExt := range []string{".md5", ".sha1", ".sha256", ".sha512"} {
				if err := deleteIndexedFile(state, metadataPath+checksumExt); err != nil {
					return err
				}
			}
			return nil
		}
		metadata.Versioning.Versions.Version = newVersions
		sortedVersions := make([]string, len(newVersions))
		copy(sortedVersions, newVersions)
		slices.SortFunc(sortedVersions, utils.CompareVersions)
		latest := sortedVersions[len(sortedVersions)-1]
		metadata.Versioning.Latest = &latest
		metadata.Versioning.Release = &latest
		lastUpdated := time.Now().UTC().Format("20060102150405")
		metadata.Versioning.LastUpdated = &lastUpdated

		updatedXML, wErr := xml.Marshal(metadata)
		if wErr != nil {
			return wErr
		}
		return writeMavenMetadata(state, metadataPath, updatedXML)
	})
}
