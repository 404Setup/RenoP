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
	"log"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"

	"renop/internal/api"
	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/middleware"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/frontend"
	"renop/internal/service/gpg"
	"renop/internal/service/ipquery"
	"renop/internal/service/maven"
	"renop/internal/service/message"
	"renop/internal/service/oauthserver"
	"renop/internal/service/publicationquota"
	"renop/internal/service/settings"
	"renop/internal/service/statistics"
	"renop/internal/service/status"
	"renop/internal/service/storage"
	"renop/internal/service/superteam"
	"renop/internal/service/ticket"
	"renop/internal/service/token"
	"renop/internal/service/traffic"
	"renop/internal/service/updater"
	"renop/internal/service/upload"
)

func newHTTPApp(state *core.AppState, cfg *config.Config) *fiber.App {
	concurrency := int(cfg.Server.MaxActiveRequests)
	if concurrency <= 0 {
		concurrency = 512
	}
	if concurrency > 262144 {
		concurrency = 262144
	}

	return fiber.New(fiber.Config{
		ServerHeader:                 "RenoP",
		AppName:                      "RenoP",
		BodyLimit:                    2 * 1024 * 1024 * 1024,
		StreamRequestBody:            true,
		JSONEncoder:                  json.Marshal,
		JSONDecoder:                  json.Unmarshal,
		Concurrency:                  concurrency,
		IdleTimeout:                  30 * time.Second,
		ReadTimeout:                  120 * time.Second,
		WriteTimeout:                 30 * time.Minute,
		DisablePreParseMultipartForm: true,
		UnescapePath:                 false,
		ReadBufferSize:               4 * 1024,
		ErrorHandler:                 audit.ErrorHandler(state),
	})
}

func registerRoutes(app *fiber.App, state *core.AppState, cfg *config.Config, opChan chan<- token.TokenOp) {
	mountDemoHandler(app, state)
	app.Use(middleware.CloudflarePrefetchMiddleware())
	app.Use(middleware.APINoCacheMiddleware())
	app.Use(middleware.CorsMiddleware(state))
	app.Use(middleware.AnomalyMiddleware(state))
	app.Use(audit.HTTPDiagnostics(state))

	oauthserver.SetupPublicRoutes(app, state)
	app.Use(auth.AuthMiddleware(state))
	app.Use(status.NetworkRequestMiddleware())
	app.Use(traffic.ObserveRequests(state))
	app.Use(middleware.ControlBodyMiddleware())

	apiGroup := app.Group("/api")
	auth.SetupAuthRoutes(apiGroup, state, opChan)
	oauthserver.SetupControlRoutes(apiGroup, state)
	gpg.SetupProfileRoutes(apiGroup, state)
	audit.SetupAuditRoutes(apiGroup.Group("/auth"), state)
	token.SetupTokenRoutes(apiGroup, state, opChan)
	status.SetupRoutes(apiGroup, state)
	status.SetupDebugRoutes(apiGroup)
	api.SetupAPIRoutes(apiGroup, state)
	message.SetupRoutes(apiGroup, state)
	statistics.SetupRoutes(apiGroup, state)
	superteam.SetupRoutes(apiGroup, state)
	ticket.SetupRoutes(apiGroup, state)
	publicationquota.SetupRoutes(apiGroup, state)
	traffic.SetupRoutes(apiGroup, state)
	maven.RegisterPlugin()
	storage.SetupProtocolAPIRoutes(apiGroup, state)
	upload.SetupChunkedUploadRoutes(apiGroup, state)
	settings.SetupSettingsRoutes(apiGroup.Group("/settings"), state)
	updater.SetupUpdaterRoutes(apiGroup, state)
	if ipQuerySvc, err := ipquery.NewService(state); err == nil {
		state.Inner.IPQueryService = ipQuerySvc
		ipquery.SetupRoutes(apiGroup, ipQuerySvc)
	} else {
		log.Printf("[Warning] Failed to initialize IP query service: %v", err)
	}

	storage.SetHTMLFallback(frontend.ServeIndex)
	frontend.SetupFrontendRoutes(app, state)
	storage.SetupProtocolPublicRoutes(app, state, cfg)
	storage.SetupRoutes(app, state)
}
