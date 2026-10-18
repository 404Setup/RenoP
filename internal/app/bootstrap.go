/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package app

import (
	"context"
	"log"
	"os"
	"time"

	"renop/internal/config"
	"renop/internal/configstore"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/service/cargo/docs"
	"renop/internal/service/docker"
	"renop/internal/service/frontend"
	"renop/internal/service/maven/javadocs"
	"renop/internal/service/status"
	"renop/internal/service/storage"
	"renop/pkg/cache"
)

// Initialize builds application state, opens configured storage/cache backends, and restores queued work.
func Initialize(options ...Options) (*core.AppState, BootstrapContext) {
	var serverOpts Options
	if len(options) > 0 {
		serverOpts = options[0]
		if state, ctx, handled := initializeDemo(serverOpts); handled {
			return state, ctx
		}
	}

	configPath := configstore.LegacyPath()
	cfg, err := LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Configuration initialization failed: %v", err)
	}

	repositoriesPath := os.Getenv("RENOP_REPOSITORIES")
	if repositoriesPath == "" {
		repositoriesPath = "repositories.yaml"
	}

	dbInstance, dbErr := database.InitDB(cfg.Database)
	if dbErr != nil {
		log.Fatalf("Database initialization failed: %v", dbErr)
	}
	if dbInstance == nil {
		log.Fatal("Database initialization returned nil — check your database configuration.")
	}

	remoteCache, err := cache.Open(cfg.Cache)
	if err != nil {
		log.Fatal("Failed to initialize cache: ", err)
	}
	dbInstance.UseRemoteCache(remoteCache)

	if serverOpts.UpdateUUID {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		if remoteCache != nil {
			log.Print("Flushing external cache prior to UUID migration...")
			if err := remoteCache.Flush(ctx); err != nil {
				log.Printf("Warning: failed to flush external cache before UUID migration: %v", err)
			}
		}
		updated, err := dbInstance.MigrateLegacyUUIDs(ctx)
		cancel()
		if err != nil {
			log.Fatalf("UUID migration failed: %v", err)
		}
		log.Printf("UUID migration completed: %d record(s) migrated to compact IDs", updated)
	}

	cfg.Maven, err = loadRepositorySettings(dbInstance, repositoriesPath)
	if err != nil {
		_ = dbInstance.Close()
		log.Fatalf("Repository configuration initialization failed: %v", err)
	}

	indexPath := os.Getenv("RENOP_INDEX")
	if indexPath == "" {
		indexPath = "index.json"
	}
	fileIndex := LoadFileIndex(indexPath)
	if err := fileIndex.AttachPersistentStore(dbInstance); err != nil {
		_ = dbInstance.Close()
		log.Fatalf("File index database hydration failed: %v", err)
	}

	state := core.NewAppState()
	state.Inner.Config.Store(cfg)
	state.Inner.DB = dbInstance
	storage.InitS3(cfg)
	javadocs.InitJavadocs(cfg)
	cargodocs.InitCargodocs(cfg)

	state.Inner.ProxyClientSemaphore = make(chan struct{}, proxyConcurrencyLimit(cfg))

	count, err := dbInstance.CountTokens()
	if err == nil && count > 0 {
		state.Inner.TokensCount.Store(count)
	}

	loadActiveSessions(dbInstance, state)

	state.Inner.FileIndex = fileIndex
	storage.BindS3Index(fileIndex)
	storage.WireHooks(fileIndex)
	status.WireHooks(fileIndex)
	if err := storage.RestoreGPGReleaseState(state); err != nil {
		log.Fatalf("Failed to restore GPG publication queue: %v", err)
	}
	if err := storage.RestorePublicationReviewState(state); err != nil {
		log.Fatalf("Failed to restore publication review state: %v", err)
	}

	if cfg.Server.FileCacheSizeMb > 0 {
		state.Inner.FileCache = core.NewFileByteCache(int(cfg.Server.FileCacheSizeMb) << 20)
	} else {
		state.Inner.FileCache = core.NewFileByteCache(0)
	}
	state.UseRemoteCache(remoteCache)
	config.UseRemoteCache(remoteCache)
	docker.UseRemoteCache(remoteCache)
	frontend.UseRemoteCache(remoteCache)
	frontend.RefreshIndexHTMLCache(&cfg.Frontend)
	state.Inner.HTMLCache = frontend.GetIndexHTMLCache()

	bootstrapCtx := BootstrapContext{
		ConfigPath: configstore.PathForLegacy(configPath),
		IndexPath:  indexPath,
	}

	return state, bootstrapCtx
}

func proxyConcurrencyLimit(cfg *config.Config) int {
	concurrencyLimit := int(cfg.Server.MaxActiveRequests)
	if concurrencyLimit <= 0 {
		concurrencyLimit = 512
	}
	// DON'T EDIT
	if concurrencyLimit > 1024000 {
		concurrencyLimit = 1024000
	}
	hasMirrors := false
	for _, repo := range cfg.Maven.Repositories {
		if len(repo.Mirrors) > 0 {
			hasMirrors = true
			break
		}
	}
	if !hasMirrors && len(cfg.Proxy.Proxies) == 0 && cfg.Proxy.Selected == "" {
		concurrencyLimit = 16
	}
	return concurrencyLimit
}

func loadActiveSessions(dbInstance *database.DB, state *core.AppState) {
	activeSessions, err := dbInstance.GetActiveSessions(time.Now().UnixMilli() - core.SessionIdleTimeoutMillis)
	if err != nil {
		return
	}
	for _, sessionDto := range activeSessions {
		lm := sessionDto.LoginMethod
		if lm == "" {
			lm = "password"
		}
		session := &core.Session{
			Environment: sessionDto.Environment,
			PublicID:    sessionDto.PublicID,
			Username:    sessionDto.Username,
			IP:          sessionDto.IP,
			UserAgent:   sessionDto.UserAgent,
			CreatedAt:   sessionDto.CreatedAt,
			LoginMethod: lm,
		}
		session.LastActive.Store(sessionDto.LastActive)
		state.Inner.Sessions.Store(sessionDto.SessionToken, session)
	}
}
