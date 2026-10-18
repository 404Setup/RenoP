/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package docker

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/storage/repositorygate"
)

// SetupAPIRoutes registers the Docker repository management API endpoints.
func SetupAPIRoutes(router fiber.Router, state *core.AppState) {
	dockerRoute := func(handler func(fiber.Ctx, *core.AppState) error) fiber.Handler {
		return withDockerAPIErrorCode(func(c fiber.Ctx) error {
			if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
				release := repositorygate.AcquireMutation(c.Params("repo_name"))
				defer release()
			}
			return handler(c, state)
		})
	}

	router.Get("/docker/repositories/:repo_name/images", withDockerAPIErrorCode(func(c fiber.Ctx) error {
		if c.Query("image") != "" {
			return GetDockerImageDetailsAPI(c, state)
		}
		return ListDockerImagesAPI(c, state)
	}))
	router.Post("/docker/repositories/:repo_name/images", dockerRoute(CreateDockerImageAPI))
	for _, method := range []string{fiber.MethodPut, fiber.MethodDelete} {
		router.Add([]string{method}, "/docker/repositories/:repo_name/locks", withDockerAPIErrorCode(func(c fiber.Ctx) error {
			return setDockerResourceLockAPI(c, state)
		}))
	}
	router.Get("/docker/repositories/:repo_name/images/*", dockerRoute(GetDockerImageDetailsAPI))
	router.Put("/docker/repositories/:repo_name/images", dockerRoute(UpdateDockerImageDescriptionAPI))
	router.Put("/docker/repositories/:repo_name/images/deprecate", dockerRoute(DeprecateDockerImageAPI))
	router.Put("/docker/repositories/:repo_name/images/*", dockerRoute(UpdateDockerImageDescriptionAPI))
	router.Get("/docker/repositories/:repo_name/manifests", dockerRoute(GetDockerManifestAPI))
	router.Get("/docker/repositories/:repo_name/manifests/*", dockerRoute(GetDockerManifestAPI))
	router.Delete("/docker/repositories/:repo_name/images", dockerRoute(DeleteDockerImageAPI))
	router.Delete("/docker/repositories/:repo_name/images/*", dockerRoute(DeleteDockerImageAPI))
	router.Delete("/docker/repositories/:repo_name/tags", dockerRoute(DeleteDockerTagAPI))
	router.Delete("/docker/repositories/:repo_name/tags/*", dockerRoute(DeleteDockerTagAPI))
	router.Get("/docker/repositories/:repo_name/owners", dockerRoute(ListDockerOwnersAPI))
	router.Post("/docker/repositories/:repo_name/owners", dockerRoute(InviteDockerOwnersAPI))
	router.Put("/docker/repositories/:repo_name/owners/:username", dockerRoute(SetDockerOwnerLevelAPI))
	router.Delete("/docker/repositories/:repo_name/owners/:username", dockerRoute(RemoveDockerOwnerAPI))
	router.Get("/docker/repositories/:repo_name/users/search", dockerRoute(SearchDockerUsersAPI))
	router.Post("/docker/repositories/:repo_name/invitations/:id/:decision", dockerRoute(RespondDockerInvitationAPI))
}

const (
	dockerAPIErrorCodeHeader  = "X-Renop-Error-Code"
	maxDockerReadmeBytes      = 512 << 10
	maxDockerDescriptionBytes = 60
)

func dockerAPIError(c fiber.Ctx, status int, code, message string) error {
	c.Set(dockerAPIErrorCodeHeader, code)
	return c.Status(status).SendString(message)
}

func ensureDockerImageMutable(state *core.AppState, repository, image string) error {
	if state == nil || state.GetDB() == nil {
		return core.ErrDatabaseUnavailable
	}
	return state.GetDB().EnsurePackageMutable(config.RepositoryFormatDocker, repository, image)
}

func dockerImageMutationError(c fiber.Ctx, err error) error {
	if errors.Is(err, core.ErrResourceLocked) {
		return dockerAPIError(c, fiber.StatusLocked, "resource_locked", "Docker resource is locked")
	}
	if errors.Is(err, core.ErrPackageDeprecated) {
		return dockerAPIError(c, fiber.StatusConflict, "package_deprecated",
			"Docker image is permanently deprecated and pull-only")
	}
	if errors.Is(err, core.ErrDatabaseUnavailable) {
		return dockerAPIError(c, fiber.StatusServiceUnavailable, "service_unavailable", "Docker package state is unavailable")
	}
	return dockerAPIError(c, fiber.StatusInternalServerError, "internal_error", "Failed to inspect Docker image state")
}

func withDockerAPIErrorCode(handler fiber.Handler) fiber.Handler {
	return func(c fiber.Ctx) error {
		err := handler(c)
		if (err != nil || c.Response().StatusCode() >= fiber.StatusBadRequest) &&
			len(c.Response().Header.Peek(dockerAPIErrorCodeHeader)) == 0 {
			c.Set(dockerAPIErrorCodeHeader, "request_failed")
		}
		return err
	}
}
