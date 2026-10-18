/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package reposilite

import (
	"archive/tar"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zip"
	"golang.org/x/crypto/bcrypt"

	"renop/internal/config"
	"renop/internal/configstore"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/service/maven"
	"renop/internal/storage/index"
	"renop/internal/utils"
)

// DiscoveredSource holds the resolved file paths of Reposilite data.
type DiscoveredSource struct {
	BaseDir         string
	ConfigFile      string
	DBFile          string
	RepositoriesDir string
	TokensFile      string
	CleanupTempDir  string
}

// Close removes any temporary directories created during archive extraction.
func (ds *DiscoveredSource) Close() {
	if ds != nil && ds.CleanupTempDir != "" {
		_ = os.RemoveAll(ds.CleanupTempDir)
		ds.CleanupTempDir = ""
	}
}

// DiscoverInspects the input path and locates Reposilite resources.
func Discover(sourcePath string) (*DiscoveredSource, error) {
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return nil, errors.New("source path is required")
	}

	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("stat source path %s: %w", sourcePath, err)
	}

	ds := &DiscoveredSource{}

	baseDir := sourcePath
	if !info.IsDir() {
		// Archive detection (.zip, .tar.gz, .tgz, .tar)
		lower := strings.ToLower(sourcePath)
		if strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz") || strings.HasSuffix(lower, ".tar") {
			tempDir, err := os.MkdirTemp("", "reposilite-import-*")
			if err != nil {
				return nil, fmt.Errorf("create temporary extraction directory: %w", err)
			}
			ds.CleanupTempDir = tempDir

			if strings.HasSuffix(lower, ".zip") {
				if err := extractZip(sourcePath, tempDir); err != nil {
					ds.Close()
					return nil, fmt.Errorf("extract zip archive: %w", err)
				}
			} else {
				if err := extractTar(sourcePath, tempDir); err != nil {
					ds.Close()
					return nil, fmt.Errorf("extract tar archive: %w", err)
				}
			}
			baseDir = tempDir
		}
	}

	ds.BaseDir = baseDir

	// Look for configuration.cdn
	for _, candidate := range []string{
		filepath.Join(baseDir, "configuration.cdn"),
		filepath.Join(baseDir, "config.cdn"),
		filepath.Join(baseDir, "reposilite.cdn"),
	} {
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			ds.ConfigFile = candidate
			break
		}
	}

	// Look for reposilite.db
	for _, candidate := range []string{
		filepath.Join(baseDir, "reposilite.db"),
		filepath.Join(baseDir, "data", "reposilite.db"),
		filepath.Join(baseDir, "database", "reposilite.db"),
	} {
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			ds.DBFile = candidate
			break
		}
	}

	// Look for tokens file
	for _, candidate := range []string{
		filepath.Join(baseDir, "tokens.json"),
		filepath.Join(baseDir, "tokens.dat"),
		filepath.Join(baseDir, "tokens.yml"),
		filepath.Join(baseDir, "tokens.yaml"),
	} {
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			ds.TokensFile = candidate
			break
		}
	}

	// Look for repositories directory
	for _, candidate := range []string{
		filepath.Join(baseDir, "repositories"),
		baseDir,
	} {
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			// Check if contains typical repo dirs (releases, snapshots, etc.)
			if candidate == baseDir {
				entries, _ := os.ReadDir(baseDir)
				for _, e := range entries {
					if e.IsDir() && (e.Name() == "releases" || e.Name() == "snapshots" || e.Name() == "private") {
						ds.RepositoriesDir = baseDir
						break
					}
				}
			} else {
				ds.RepositoriesDir = candidate
				break
			}
		}
	}

	return ds, nil
}

// Import executes the complete import from Reposilite into RenoP.
func Import(ctx context.Context, state *core.AppState, opts ImportOptions) (*ImportResult, error) {
	ds, err := Discover(opts.SourcePath)
	if err != nil {
		return nil, err
	}
	defer ds.Close()

	result := &ImportResult{
		SourcePath:    opts.SourcePath,
		DryRun:        opts.DryRun,
		Repositories:  make([]string, 0),
		UsersImported: make([]ImportedUserSummary, 0),
		Errors:        make([]error, 0),
	}

	var cfg *config.Config
	var db core.StateDB
	var settingsDBPath string

	if state != nil && state.Inner != nil && state.Inner.Config != nil {
		cfg = state.Inner.Config.Load()
		db = state.GetDB()
		settingsDBPath = cfg.Runtime.SettingsDatabase
	}

	if cfg == nil {
		// Standalone mode: load configuration from settings database
		settingsDBPath = opts.SettingsDBPath
		if settingsDBPath == "" {
			settingsDBPath = configstore.Path()
		}
		loadedCfg, loadErr := configstore.Load(settingsDBPath, configstore.LegacyPath())
		if loadErr != nil {
			return nil, fmt.Errorf("load RenoP settings from %s: %w", settingsDBPath, loadErr)
		}
		cfg = loadedCfg

		if !opts.DryRun {
			dbInstance, dbErr := database.InitDB(cfg.Database)
			if dbErr != nil {
				return nil, fmt.Errorf("initialize RenoP database: %w", dbErr)
			}
			defer dbInstance.Close()
			db = dbInstance

			// Create temporary app state
			state = core.NewAppState()
			state.Inner.Config.Store(cfg)
			state.Inner.DB = db
			state.Inner.FileIndex = index.NewFileIndex()
		}
	}

	storagePath := opts.StoragePath
	if storagePath == "" {
		storagePath = cfg.StoragePath
	}
	if storagePath == "" {
		storagePath = "storage"
	}

	reposiliteCfg := &ReposiliteConfig{
		Repositories: make([]ReposiliteRepository, 0),
	}

	// 1. Parse CDN Configuration if available
	if ds.ConfigFile != "" {
		f, err := os.Open(ds.ConfigFile)
		if err == nil {
			parsedCDN, cdnErr := ParseCDN(f)
			_ = f.Close()
			if cdnErr == nil {
				reposiliteCfg.PopulateFromCDN(parsedCDN)
			}
		}
	}

	var reposiliteDB *sql.DB
	if ds.DBFile != "" {
		rdb, err := OpenReposiliteDB(ds.DBFile)
		if err == nil {
			defer rdb.Close()
			reposiliteDB = rdb
			_ = ReadSettingsFromDB(reposiliteDB, reposiliteCfg)
		}
	}

	// 2. Discover Repositories
	repoMap := make(map[string]ReposiliteRepository)
	for _, r := range reposiliteCfg.Repositories {
		if r.ID != "" {
			repoMap[r.ID] = r
		}
	}

	if ds.RepositoriesDir != "" {
		entries, _ := os.ReadDir(ds.RepositoriesDir)
		for _, e := range entries {
			if e.IsDir() {
				name := e.Name()
				if _, exists := repoMap[name]; !exists {
					visibility := "PUBLIC"
					if strings.HasPrefix(name, ".") {
						visibility = "PRIVATE"
						name = strings.TrimPrefix(name, ".")
					}
					repoMap[name] = ReposiliteRepository{
						ID:         name,
						Visibility: visibility,
					}
				}
			}
		}
	}

	// 3. Migrate Repositories Configuration and Artifacts
	if cfg.Maven.Repositories == nil {
		cfg.Maven.Repositories = make(map[string]*config.Repository)
	}

	for repoName, repoInfo := range repoMap {
		result.Repositories = append(result.Repositories, repoName)

		// Setup RenoP repository configuration
		existingRepo, exists := cfg.Maven.Repositories[repoName]
		if !exists || opts.Overwrite {
			mirrors := make([]config.Mirror, 0, len(repoInfo.Proxied))
			for i, p := range repoInfo.Proxied {
				mName := fmt.Sprintf("%s-mirror-%d", repoName, i+1)
				timeout := uint64(p.ReadTimeout)
				if timeout == 0 {
					timeout = uint64(p.ConnectTimeout)
				}
				if timeout == 0 {
					timeout = 15
				}
				mirrors = append(mirrors, config.Mirror{
					Name:           mName,
					URL:            p.Reference,
					Persist:        p.Store,
					AllowArtifacts: append([]string(nil), p.AllowedGroups...),
					DenyArtifacts:  append([]string(nil), p.BlockedGroups...),
					TimeoutSecs:    timeout,
					ProxyMode:      p.HTTPProxy,
					Authorization:  p.Authorization,
				})
			}

			visibility := repoInfo.Visibility
			if visibility == "" {
				visibility = config.DefaultVisibility()
			}

			repo := &config.Repository{
				Name:              repoName,
				Format:            config.RepositoryFormatMaven,
				Visibility:        visibility,
				AllowRedeployment: repoInfo.Redeployment,
				Mirrors:           mirrors,
			}
			cfg.Maven.Repositories[repoName] = repo
		} else if existingRepo != nil {
			if repoInfo.Redeployment {
				existingRepo.AllowRedeployment = true
			}
		}

		// Migrate Artifact Files
		if !opts.SkipArtifacts && ds.RepositoriesDir != "" {
			srcRepoDir := filepath.Join(ds.RepositoriesDir, repoName)
			if fi, err := os.Stat(srcRepoDir); err == nil && fi.IsDir() {
				destRepoDir := filepath.Join(storagePath, repoName)

				if !opts.DryRun {
					if err := os.MkdirAll(destRepoDir, 0755); err != nil {
						result.Errors = append(result.Errors, fmt.Errorf("create repo dir %s: %w", destRepoDir, err))
						continue
					}
				}

				mode := opts.MigrationMode
				if mode == "" {
					mode = ModeCopy
				}

				copied, bytesTotal, err := migrateArtifactFiles(srcRepoDir, destRepoDir, mode, opts.DryRun)
				if err != nil {
					result.Errors = append(result.Errors, fmt.Errorf("migrate artifacts for %s: %w", repoName, err))
				}
				result.ArtifactsCopied += copied
				result.ArtifactsBytes += bytesTotal

				// Catalog Indexing
				if !opts.DryRun && state != nil {
					if catalogErr := maven.RebuildRepositoryCatalog(state, repoName); catalogErr != nil {
						result.Errors = append(result.Errors, fmt.Errorf("rebuild catalog for %s: %w", repoName, catalogErr))
					} else {
						result.CatalogDomains++
					}
				}
			}
		}
	}

	if !opts.DryRun {
		if db != nil {
			if err := db.SaveRepositorySettings(cfg.Maven); err != nil {
				result.Errors = append(result.Errors, fmt.Errorf("save repository settings: %w", err))
			}
		}
		if state != nil && state.Inner != nil && state.Inner.Config != nil {
			state.Inner.Config.Store(cfg)
		}
	}

	// 4. Migrate Users and Access Tokens
	if !opts.SkipUsers {
		var tokens []ReposiliteToken

		if reposiliteDB != nil {
			dbTokens, err := ReadTokensFromDB(reposiliteDB)
			if err == nil {
				tokens = append(tokens, dbTokens...)
			}
		}

		if len(tokens) == 0 && ds.TokensFile != "" {
			f, err := os.Open(ds.TokensFile)
			if err == nil {
				fileTokens, err := ParseTokensFile(f)
				_ = f.Close()
				if err == nil {
					tokens = append(tokens, fileTokens...)
				}
			}
		}

		seenTokens := make(map[string]bool)
		for _, t := range tokens {
			name := strings.ToLower(strings.TrimSpace(t.Name))
			if name == "" || seenTokens[name] {
				continue
			}
			seenTokens[name] = true

			renopToken := ConvertToRenoPToken(&t)
			if renopToken == nil {
				continue
			}

			// Ensure password / secret is a valid bcrypt hash
			sec := strings.TrimSpace(renopToken.EncryptedSecret)
			if sec != "" && !strings.HasPrefix(sec, "$2a$") && !strings.HasPrefix(sec, "$2b$") && !strings.HasPrefix(sec, "$2y$") {
				// Raw secret/password provided; hash it with bcrypt so authentication succeeds
				hashBytes, err := bcrypt.GenerateFromPassword([]byte(sec), bcrypt.DefaultCost)
				if err == nil {
					renopToken.EncryptedSecret = string(hashBytes)
				}
			}

			isMgr := false
			for _, p := range renopToken.Permissions {
				if p == "manager" || p == "admin" || p == "access-token:manager" {
					isMgr = true
					break
				}
			}

			summary := ImportedUserSummary{
				Name:        name,
				IsManager:   isMgr,
				Permissions: append([]string(nil), renopToken.Permissions...),
				RoutesCount: len(t.Routes),
			}
			result.UsersImported = append(result.UsersImported, summary)

			if !opts.DryRun && db != nil {
				if err := db.SaveToken(renopToken); err != nil {
					result.Errors = append(result.Errors, fmt.Errorf("save token for %s: %w", name, err))
				}
			}
		}
	}

	// 5. Migrate Server and Frontend Configuration
	if !opts.SkipConfig {
		result.ConfigImported = true
		result.Port = reposiliteCfg.Port
		result.Host = reposiliteCfg.Hostname
		result.FrontendTitle = reposiliteCfg.Title

		if reposiliteCfg.Port > 0 {
			cfg.Server.Port = reposiliteCfg.Port
		}
		if reposiliteCfg.Hostname != "" && reposiliteCfg.Hostname != "0.0.0.0" {
			cfg.Server.Host = reposiliteCfg.Hostname
		}
		if reposiliteCfg.SSLEnabled {
			cfg.Server.SslEnabled = true
			if reposiliteCfg.SSLPort > 0 {
				cfg.Server.Port = reposiliteCfg.SSLPort
			}
			if reposiliteCfg.KeyPath != "" {
				cfg.Server.SslCertPath = reposiliteCfg.KeyPath
			}
		}

		if reposiliteCfg.Title != "" {
			cfg.Frontend.Title = reposiliteCfg.Title
		}
		if reposiliteCfg.Description != "" {
			cfg.Frontend.Description = reposiliteCfg.Description
		}
		if reposiliteCfg.OrganizationWebsite != "" {
			cfg.Frontend.OrganizationWebsite = reposiliteCfg.OrganizationWebsite
		}
		if reposiliteCfg.OrganizationLogo != "" {
			cfg.Frontend.OrganizationLogo = reposiliteCfg.OrganizationLogo
		}
		if reposiliteCfg.ICPLicense != "" {
			cfg.Frontend.IcpLicense = reposiliteCfg.ICPLicense
		}
		if reposiliteCfg.PublicSecurityFiling != "" {
			cfg.Frontend.PublicSecurityFiling = reposiliteCfg.PublicSecurityFiling
		}

		if !opts.DryRun && settingsDBPath != "" {
			if err := configstore.Save(settingsDBPath, cfg); err != nil {
				result.Errors = append(result.Errors, fmt.Errorf("save RenoP settings to %s: %w", settingsDBPath, err))
			}
		}
	}

	return result, nil
}

func migrateArtifactFiles(srcDir, destDir string, mode MigrationMode, dryRun bool) (copied int64, bytesTotal int64, err error) {
	err = filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		// Skip temporary or lock files
		baseName := d.Name()
		if strings.HasPrefix(baseName, ".") || strings.HasSuffix(baseName, ".tmp") {
			return nil
		}

		rel, relErr := filepath.Rel(srcDir, path)
		if relErr != nil {
			return relErr
		}

		destPath := filepath.Join(destDir, rel)
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}

		copied++
		bytesTotal += info.Size()

		if dryRun {
			return nil
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return err
		}

		switch mode {
		case ModeLink:
			_ = os.Remove(destPath)
			if err := os.Link(path, destPath); err == nil {
				return nil
			}
			// Fall back to copy
			fallthrough
		case ModeCopy:
			if err := copyFile(path, destPath); err != nil {
				return err
			}
		case ModeMove:
			if err := os.Rename(path, destPath); err != nil {
				// Cross-device rename fallback
				if err := copyFile(path, destPath); err != nil {
					return err
				}
				_ = os.Remove(path)
			}
		}

		return nil
	})

	return copied, bytesTotal, err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		targetPath := filepath.Join(destDir, f.Name)
		if !utils.IsSubPath(destDir, targetPath) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(targetPath, 0755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, err = io.Copy(outFile, rc)
		_ = rc.Close()
		_ = outFile.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractTar(tarPath, destDir string) error {
	f, err := os.Open(tarPath)
	if err != nil {
		return err
	}
	defer f.Close()

	var tr *tar.Reader
	if strings.HasSuffix(strings.ToLower(tarPath), ".gz") || strings.HasSuffix(strings.ToLower(tarPath), ".tgz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gz.Close()
		tr = tar.NewReader(gz)
	} else {
		tr = tar.NewReader(f)
	}

	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}

		targetPath := filepath.Join(destDir, header.Name)
		if !utils.IsSubPath(destDir, targetPath) {
			continue
		}

		switch header.Typeflag {
		case tar.TypeDir:
			_ = os.MkdirAll(targetPath, 0755)
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return err
			}
			outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, header.FileInfo().Mode())
			if err != nil {
				return err
			}
			if _, err := io.Copy(outFile, tr); err != nil {
				_ = outFile.Close()
				return err
			}
			_ = outFile.Close()
		}
	}

	return nil
}
