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
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/cargo"
	cargodocs "renop/internal/service/cargo/docs"
	"renop/internal/service/proxy"
)

var cargoHandler = cargo.Handler{Store: packageStore{}, UpstreamIndexExists: proxy.UpstreamArtifactExists}

func cargoProtocol() Protocol {
	return Protocol{
		ID:   config.RepositoryFormatCargo,
		Read: cargo.CanReadRepository,
		DeniedRead: func(c fiber.Ctx, user *config.User, repo *config.Repository, path string) (bool, error) {
			if path == "config.json" && strings.EqualFold(repo.Visibility, "PRIVATE") && (user == nil || user.Username == "guest") {
				return true, cargo.SendAuthChallenge(c)
			}
			return false, nil
		},
		Handle: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, path string, _ bool) (bool, error) {
			if handled, err := cargoHandler.Handle(c, state, repo, storagePath, path); handled {
				return true, err
			}
			if !isRepositoryRead(c) {
				return true, c.Status(fiber.StatusMethodNotAllowed).SendString("Cargo repositories must be modified through the Cargo registry API")
			}
			return false, nil
		},
		CheckReadLocks: func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, path string) (func(), bool, error) {
			handled, err := cargoHandler.HandleReadLocks(c, state, repo, storagePath, path)
			return nil, handled, err
		},
		RecordMirroredArtifact: func(state *core.AppState, repo *config.Repository, path string, size, modTime int64) error {
			return cargo.RecordMirroredPath(state, repo, path, size, modTime)
		},
		MountPublicRoutes: func(app fiber.Router, state *core.AppState, _ *config.Config) {
			cargodocs.SetupCargodocRoutes(app, state)
		},
		CleanupMetadata: func(state *core.AppState, repoName string) error {
			if db := state.GetDB(); db != nil {
				return db.DeleteCargoRepository(repoName, time.Now().UnixMilli())
			}
			return nil
		},
	}
}
