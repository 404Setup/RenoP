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

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
)

func registerBuiltinProtocols() {
	for _, p := range []Protocol{
		mavenProtocol(),
		filesProtocol(),
		cargoProtocol(),
		npmProtocol(),
		dockerProtocol(),
		condaProtocol(),
		conanProtocol(),
		apkProtocol(),
		aptProtocol(),
		rpmProtocol(),
		gitMirrorProtocol(config.RepositoryFormatGithub),
		gitMirrorProtocol(config.RepositoryFormatGitLab),
	} {
		RegisterProtocol(p)
	}
}

func filesBaseProtocol(id string) Protocol {
	return Protocol{
		ID:                    id,
		Read:                  readRepositoryFiles,
		AuthorizeWrite:        requireUpdatePermissionWrite,
		AuthorizeDirectUpload: authorizeDirectUpdateUpload,
	}
}

func filesProtocol() Protocol {
	return filesBaseProtocol(config.RepositoryFormatFiles)
}

func isRepositoryRead(c fiber.Ctx) bool {
	return c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead
}

func readRepositoryFiles(_ *core.AppState, user *config.User, repo *config.Repository, path string, root bool) (bool, error) {
	if repo == nil {
		return false, nil
	}
	return strings.EqualFold(repo.Visibility, "PUBLIC") || (user != nil && user.CheckReadPermission(repo.Name, path, repo.Visibility, root)), nil
}

func requireUpdatePermissionWrite(c fiber.Ctx, _ *core.AppState, user *config.User, repo *config.Repository, _ string) (bool, error) {
	if user == nil || !user.CheckUpdatePermission(repo.Name) {
		if httpx.HasUploadBody(c) {
			httpx.RejectUploadEarly(c)
		}
		return true, c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	return false, nil
}

func authorizeDirectUpdateUpload(_ *core.AppState, user *config.User, repo *config.Repository, _ string) error {
	if repo == nil || user == nil || !user.CheckUpdatePermission(repo.Name) {
		return fiber.ErrForbidden
	}
	return nil
}
