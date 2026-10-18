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
	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/docker"
)

func dockerProtocol() Protocol {
	return Protocol{
		ID:   config.RepositoryFormatDocker,
		Read: readRepositoryFiles,
		Handle: func(c fiber.Ctx, state *core.AppState, _ *config.Repository, _, _ string, concrete bool) (bool, error) {
			if !concrete {
				if handled, err := TryHTMLFallback(state, c); handled {
					return true, err
				}
			}
			if isRepositoryRead(c) {
				return true, c.Status(fiber.StatusOK).SendString("Docker repository must be accessed via Docker client or /v2/ API")
			}
			return true, c.Status(fiber.StatusMethodNotAllowed).SendString("Docker repositories must be modified through the Docker registry API")
		},
		MountPublicRoutes: func(app fiber.Router, state *core.AppState, cfg *config.Config) {
			storagePath := ""
			if cfg != nil {
				storagePath = cfg.StoragePath
			}
			docker.SetupDockerRoutes(app, state, NewDockerStore(storagePath))
		},
		CleanupMetadata: func(state *core.AppState, repoName string) error {
			if db := state.GetDB(); db != nil {
				return db.DeleteDockerRepository(repoName)
			}
			return nil
		},
	}
}
