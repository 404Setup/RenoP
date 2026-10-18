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
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/auth"
	"renop/internal/service/gpg"
	"renop/internal/storage/index"
	"renop/internal/utils"

	"github.com/404Setup/RenoP/pkg/pb"
)

func toPbFileDetails(d *FileDetails) *pb.FileDetails {
	if d == nil {
		return nil
	}
	msg := &pb.FileDetails{
		Type:   string(d.Type),
		Name:   d.Name,
		Signed: d.Signed,
		Format: d.Format,
	}
	if d.ContentLength != nil {
		msg.ContentLength = d.ContentLength
	}
	if d.ContentType != nil {
		msg.ContentType = d.ContentType
	}
	if d.LastModifiedTime != nil {
		msg.LastModifiedTime = d.LastModifiedTime
	}
	if len(d.Files) > 0 {
		msg.Files = make([]*pb.FileDetails, 0, len(d.Files))
		for i := range d.Files {
			msg.Files = append(msg.Files, toPbFileDetails(&d.Files[i]))
		}
	}
	return msg
}

type gpgSignatureCandidate struct {
	detail *FileDetails
	key    string
}

func annotateGPGSignatures(state *core.AppState, repository, parentPath string, details *FileDetails) error {
	if details == nil || state == nil {
		return nil
	}
	db := state.GetDB()
	if db == nil {
		return nil
	}

	candidates := make([]gpgSignatureCandidate, 0, len(details.Files)+1)
	add := func(detail *FileDetails, artifactPath string) {
		if detail == nil || detail.Type != FileDetailsTypeFile || !gpg.IsProtectedArtifact(artifactPath) {
			return
		}
		candidates = append(candidates, gpgSignatureCandidate{detail: detail, key: gpg.ArtifactKey(repository, artifactPath)})
	}

	if details.Type == FileDetailsTypeFile {
		add(details, parentPath)
	} else {
		for i := range details.Files {
			add(&details.Files[i], path.Join(parentPath, details.Files[i].Name))
		}
	}
	if len(candidates) == 0 {
		return nil
	}

	keys := make([]string, 0, len(candidates))
	for _, item := range candidates {
		keys = append(keys, item.key)
	}
	signatures, err := db.GetGPGSignatures(keys)
	if err != nil {
		return err
	}
	signed := make(map[string]struct{}, len(signatures))
	for _, signature := range signatures {
		if signature != nil {
			signed[signature.ArtifactKey] = struct{}{}
		}
	}
	for _, item := range candidates {
		_, item.detail.Signed = signed[item.key]
	}
	return nil
}

func CreateFileDetails(state *core.AppState, localFilePath string, withChildren bool) *FileDetails {
	idx := state.Inner.FileIndex
	localFilePath = filepath.ToSlash(localFilePath)
	if idx.IsBlocked(localFilePath) {
		return nil
	}
	name := path.Base(localFilePath)

	if info, ok := idx.LookupFileInfo(localFilePath); ok {
		modTime := time.Unix(0, info.ModTime).UTC().Format(time.RFC3339Nano)
		size := info.Size
		return &FileDetails{
			Type:             FileDetailsTypeFile,
			Name:             name,
			ContentLength:    &size,
			LastModifiedTime: &modTime,
		}
	}

	if childrenNames, hasDir := idx.LookupDirChildren(localFilePath); hasDir {
		details := &FileDetails{
			Type: FileDetailsTypeDirectory,
			Name: name,
		}

		if withChildren {
			files := make([]FileDetails, 0, len(childrenNames))
			for _, childName := range childrenNames {
				childPath := path.Join(localFilePath, childName)
				childDetails := CreateFileDetails(state, childPath, false)
				if childDetails != nil {
					files = append(files, *childDetails)
				}
			}
			details.Files = files
		}
		return details
	}

	info, err := os.Stat(localFilePath)
	if err != nil {
		return nil
	}

	if info.IsDir() {
		idx.InsertDir(localFilePath)
		details := &FileDetails{
			Type: FileDetailsTypeDirectory,
			Name: name,
		}
		if withChildren {
			entries, err := os.ReadDir(localFilePath)
			if err == nil {
				var files []FileDetails
				for _, entry := range entries {
					entryPath := path.Join(localFilePath, entry.Name())
					childDetails := CreateFileDetails(state, entryPath, false)
					if childDetails != nil {
						files = append(files, *childDetails)
					}
				}
				details.Files = files
			}
		}
		return details
	}

	size := info.Size()
	modTimeNano := info.ModTime().UnixNano()
	idx.InsertFile(localFilePath, index.FileInfo{
		Size:    size,
		ModTime: modTimeNano,
	})
	modTime := time.Unix(0, modTimeNano).UTC().Format(time.RFC3339Nano)
	details := &FileDetails{
		Type:             FileDetailsTypeFile,
		Name:             name,
		ContentLength:    &size,
		LastModifiedTime: &modTime,
	}
	return details
}

func ResolveAndCheckPath(state *core.AppState, user *config.User, repoName string, path *string) (string, error) {
	cfg := state.Inner.Config.Load()
	repo, ok := cfg.Maven.Repositories[repoName]
	if !ok {
		return "", fiber.ErrNotFound
	}

	pathStr := ""
	if path != nil {
		pathStr = *path
	}

	sanitizedPath, ok := utils.SanitizePath(pathStr)
	if !ok {
		return "", fiber.ErrBadRequest
	}

	canRead, err := canReadDirectRepository(state, user, repo, sanitizedPath)
	if err != nil {
		return "", err
	}
	if !canRead {
		return "", fiber.ErrForbidden
	}

	localFilePath := filepath.Join(cfg.StoragePath, repoName, sanitizedPath)
	if !state.Inner.FileIndex.HasFile(localFilePath) && !state.Inner.FileIndex.HasDir(localFilePath) {
		return "", fiber.ErrNotFound
	}

	return localFilePath, nil
}

func canReadDirectRepository(state *core.AppState, user *config.User, repo *config.Repository, path string) (bool, error) {
	if repo == nil {
		return false, nil
	}
	if strings.EqualFold(repo.Visibility, "HIDDEN") {
		return true, nil
	}
	return canReadConfiguredRepository(state, user, repo, path, false)
}

func canReadConfiguredRepository(state *core.AppState, user *config.User, repo *config.Repository, path string, isRoot bool) (bool, error) {
	if repo == nil {
		return false, nil
	}
	protoAPI, hasProto := lookupProtocolAPI(repo)
	isPublic := strings.EqualFold(repo.Visibility, "PUBLIC")
	if isPublic && (!hasProto || !protoAPI.AlwaysInvokeCanRead) {
		return true, nil
	}
	if hasProto && protoAPI.CanRead != nil {
		return protoAPI.CanRead(state, user, repo, path, isRoot, false)
	}
	if user != nil && user.CheckReadPermission(repo.Name, path, repo.Visibility, isRoot) {
		return true, nil
	}
	return false, nil
}

func GetDetailsAllRepos(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)

	cfg := state.Inner.Config.Load()

	var repos []FileDetails
	for repoName, repo := range cfg.Maven.Repositories {
		if repo == nil {
			continue
		}
		canRead, err := canReadConfiguredRepository(state, user, repo, "", true)
		if err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("Repository metadata is unavailable")
		}
		if canRead {
			repos = append(repos, FileDetails{
				Type:   FileDetailsTypeDirectory,
				Name:   repoName,
				Format: repo.ConfiguredFormat(),
			})
		}
	}

	return protohttp.Write(c, toPbFileDetails(&FileDetails{
		Type:  FileDetailsTypeDirectory,
		Name:  "repositories",
		Files: repos,
	}))
}

func handleResolvePathError(c fiber.Ctx, err error) error {
	if errors.Is(err, core.ErrDatabaseUnavailable) {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Cargo registry metadata is unavailable")
	}
	if errors.Is(err, fiber.ErrForbidden) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	if errors.Is(err, fiber.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}
	return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
}

func customRepositoryRootDetails(c fiber.Ctx, state *core.AppState, user *config.User, repo *config.Repository) (bool, error) {
	if repo == nil {
		return false, nil
	}
	protoAPI, ok := lookupProtocolAPI(repo)
	if !ok || protoAPI.CustomDetailsRoot == nil {
		return false, nil
	}
	details, handled, err := protoAPI.CustomDetailsRoot(state, user, repo)
	if !handled {
		return false, err
	}
	if err != nil {
		if errors.Is(err, fiber.ErrForbidden) {
			return true, c.Status(fiber.StatusForbidden).SendString("Forbidden")
		}
		return true, err
	}
	return true, protohttp.Write(c, toPbFileDetails(details))
}

func GetDetailsRoot(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	user := auth.GetUser(c)

	cfg := state.Inner.Config.Load()
	if handled, err := customRepositoryRootDetails(c, state, user, cfg.Maven.Repositories[repoName]); handled {
		return err
	}

	localFilePath, err := ResolveAndCheckPath(state, user, repoName, nil)
	if err != nil {
		return handleResolvePathError(c, err)
	}

	details := CreateFileDetails(state, localFilePath, true)
	if details == nil {
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}
	if err := annotateGPGSignatures(state, repoName, "", details); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load signature status")
	}
	if err := filterLockedPackageDetails(state, user, repoName, "", details); err != nil {
		return err
	}

	return protohttp.Write(c, toPbFileDetails(details))
}

func GetDetails(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	user := auth.GetUser(c)

	cfg := state.Inner.Config.Load()
	if handled, err := customRepositoryRootDetails(c, state, user, cfg.Maven.Repositories[repoName]); handled {
		return err
	}

	pathParam := c.Params("*")
	localFilePath, err := ResolveAndCheckPath(state, user, repoName, &pathParam)
	if err != nil {
		return handleResolvePathError(c, err)
	}

	details := CreateFileDetails(state, localFilePath, true)
	if details == nil {
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}
	if err := annotateGPGSignatures(state, repoName, pathParam, details); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load signature status")
	}
	if err := filterLockedPackageDetails(state, user, repoName, pathParam, details); err != nil {
		return err
	}

	return protohttp.Write(c, toPbFileDetails(details))
}

func isChecksumOrMetadata(filename string) bool {
	ext := filepath.Ext(filename)
	if ext == ".md5" || ext == ".sha1" || ext == ".sha256" || ext == ".sha512" || ext == ".asc" {
		return true
	}
	if filename == "maven-metadata.xml" || strings.HasPrefix(filename, "maven-metadata.xml.") {
		return true
	}
	return false
}

func filterLockedPackageDetails(state *core.AppState, user *config.User, repository, parent string, details *FileDetails) error {
	repo := state.Inner.Config.Load().Maven.Repositories[repository]
	if repo == nil {
		return nil
	}
	protoAPI, ok := lookupProtocolAPI(repo)
	if !ok || protoAPI.VisibleMetadataPaths == nil {
		return nil
	}
	paths := make([]string, 1, len(details.Files)+1)
	paths[0] = parent
	for _, file := range details.Files {
		paths = append(paths, path.Join(parent, file.Name))
	}
	visible, err := protoAPI.VisibleMetadataPaths(state, user, repository, paths)
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	if !visible[0] {
		return fiber.ErrNotFound
	}
	files := details.Files[:0]
	for i, file := range details.Files {
		if visible[i+1] {
			files = append(files, file)
		}
	}
	details.Files = files
	return nil
}

func GetRepoDetails(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	user := auth.GetUser(c)

	cfg := state.Inner.Config.Load()
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists {
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}

	canRead, err := canReadDirectRepository(state, user, repo, "")
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Repository metadata is unavailable")
	}
	if !canRead {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	var totalSize int64
	var artifactSize int64
	var metadataSize int64
	var totalFiles int64
	var artifactCount int64
	var metadataCount int64

	repoDir := filepath.Join(cfg.StoragePath, repoName)
	protoAPI, hasProto := lookupProtocolAPI(repo)
	var visible func(string) bool
	if hasProto && protoAPI.MetadataPathFilter != nil {
		visible, err = protoAPI.MetadataPathFilter(state, user, repoName)
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
	}

	if hasProto && protoAPI.CustomRepoStats != nil {
		stats, handled, statsErr := protoAPI.CustomRepoStats(state, user, repo)
		if statsErr != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("Repository metadata is unavailable")
		}
		if handled {
			totalSize = stats.totalSize
			artifactSize = stats.artifactSize
			metadataSize = stats.metadataSize
			totalFiles = stats.totalFiles
			artifactCount = stats.artifactCount
			metadataCount = stats.metadataCount
		}
	} else {
		state.Inner.FileIndex.Walk(repoDir, func(filePath string, fileInfo index.FileInfo, isDir bool) bool {
			if isDir {
				return true
			}
			if visible != nil {
				relative, err := filepath.Rel(repoDir, filePath)
				if err != nil || !visible(filepath.ToSlash(relative)) {
					return true
				}
			}

			totalFiles++
			totalSize += fileInfo.Size

			filename := filepath.Base(filePath)
			if isChecksumOrMetadata(filename) {
				metadataCount++
				metadataSize += fileInfo.Size
			} else {
				artifactCount++
				artifactSize += fileInfo.Size
			}
			return true
		})
	}

	mirrors := make([]*pb.RepoMirrorInfo, 0, len(repo.Mirrors))
	for _, m := range repo.Mirrors {
		mirrors = append(mirrors, &pb.RepoMirrorInfo{
			Name:          m.Name,
			Url:           m.URL,
			Persist:       m.Persist,
			EnabledDate:   m.EnabledDate,
			CacheTtl:      m.CacheTTLSecs,
			NegativeCache: m.NegativeCache,
		})
	}

	return protohttp.Write(c, &pb.RepoDetailsResponse{
		Name:                repoName,
		Visibility:          repo.Visibility,
		TotalSize:           totalSize,
		ArtifactSize:        artifactSize,
		MetadataSize:        metadataSize,
		TotalFiles:          totalFiles,
		ArtifactCount:       artifactCount,
		MetadataCount:       metadataCount,
		Mirrors:             mirrors,
		RequireGpgSignature: repo.RequireGPGSignature,
		Format:              repo.ConfiguredFormat(),
		PnprEnabled:         repo.PNPREnabled,
		RequireSignature:    repo.RequireSignature,
	})
}
