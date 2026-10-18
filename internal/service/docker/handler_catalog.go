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
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/auth"
)

// HandleBase handles GET /v2/ and HEAD /v2/ version check endpoint.
func (h *Handler) HandleBase(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	user := auth.GetUser(c)
	// Docker login retries this probe with the registry JWT, which the general
	// account middleware deliberately leaves to the registry to validate.
	if user == nil || user.Username == "guest" {
		if token, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer "); ok {
			claims, err := ValidateDockerToken(state.GetDockerSecret(), token)
			if err == nil && claims.Issuer == "renop" && claims.Audience == c.Host() && claims.Subject != "guest" {
				if claims.APITokenID != "" {
					if claims.TokenBinding == "" {
						return fiber.ErrForbidden
					}
					if err := auth.CheckAPITokenBinding(c, state, claims.Subject, claims.APITokenID, claims.TokenBinding, "", ""); err != nil {
						return err
					}
				} else if err := auth.CheckAccountRequest(c, state, claims.Subject); err != nil {
					return err
				}
				account := state.GetTokenByName(claims.Subject)
				now := time.Now().UnixMilli()
				if account != nil && account.DeletedAt == 0 && !account.Ban.IsActive(now) &&
					(account.ExpiresAt == nil || now < *account.ExpiresAt) {
					user = &config.User{Username: account.Name}
					c.Locals("user", user)
				}
			}
		}
	}
	if user == nil || user.Username == "guest" {
		_ = SendAuthChallenge(c, c.Host(), "")
		return nil
	}
	c.Set(fiber.HeaderContentType, "application/json; charset=utf-8")
	return c.Status(fiber.StatusOK).SendString("{}")
}

// HandleCatalog handles GET /v2/_catalog
func (h *Handler) HandleCatalog(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	user := auth.GetUser(c)
	cfg := state.Inner.Config.Load()
	db := state.GetDB()
	if db == nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}

	n, _ := strconv.Atoi(c.Query("n", "50"))
	last := c.Query("last")

	var allRepos []string
	for repoName, repo := range cfg.Maven.Repositories {
		if repo.NormalizedFormat() != config.RepositoryFormatDocker {
			continue
		}
		if !CanReadDocker(state, user, repo, repoName) {
			continue
		}
		images, err := db.ListDockerImages(repoName, last, n)
		if err != nil {
			continue
		}
		images, err = FilterReadableDockerImages(state, user, repo, images)
		if err != nil {
			return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
		}
		for _, img := range images {
			allRepos = append(allRepos, fmt.Sprintf("%s/%s", repoName, img.ImageName))
		}
	}

	if n > 0 && len(allRepos) >= n {
		lastItem := allRepos[len(allRepos)-1]
		c.Set("Link", fmt.Sprintf(`</v2/_catalog?last=%s&n=%d>; rel="next"`, url.QueryEscape(lastItem), n))
	}

	c.Set(fiber.HeaderContentType, "application/json; charset=utf-8")
	return c.Status(fiber.StatusOK).JSON(CatalogList{Repositories: allRepos})
}

// HandleTagsList handles GET /v2/<name>/tags/list
func (h *Handler) HandleTagsList(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	repoName, imageName := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", map[string]string{"name": name})
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, false); err != nil {
		return nil
	}

	db := state.GetDB()
	if db == nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}

	n, _ := strconv.Atoi(c.Query("n", "50"))
	last := c.Query("last")

	user := auth.GetUser(c)
	tagObjects, err := db.ListDockerTagsForViewer(repoName, imageName, last, n, user.Username, user.CheckModeratePermission(repoName))
	if err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to list tags", nil)
	}

	tagNames := make([]string, 0, len(tagObjects))
	for _, t := range tagObjects {
		tagNames = append(tagNames, t.Tag)
	}

	if n > 0 && len(tagNames) >= n {
		lastTag := tagNames[len(tagNames)-1]
		c.Set("Link", fmt.Sprintf(`</v2/%s/tags/list?last=%s&n=%d>; rel="next"`, name, url.QueryEscape(lastTag), n))
	}

	c.Set(fiber.HeaderContentType, "application/json; charset=utf-8")
	return c.Status(fiber.StatusOK).JSON(TagList{
		Name: name,
		Tags: tagNames,
	})
}
