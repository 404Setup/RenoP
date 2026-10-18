/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package storage provides repository file, S3, checksum, and publication services.
package storage

import (
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/auth"
	"renop/internal/service/statistics"
	"renop/internal/utils"
)

// HTMLFallbackFunc serves the SPA shell for browser GETs that miss an artifact.
type HTMLFallbackFunc func(c fiber.Ctx, state *core.AppState) error

var htmlFallbackHandler atomic.Pointer[HTMLFallbackFunc]

// SetHTMLFallback configures the SPA shell fallback handler and returns the previous one.
func SetHTMLFallback(fn HTMLFallbackFunc) HTMLFallbackFunc {
	prev := htmlFallbackHandler.Load()
	if fn == nil {
		htmlFallbackHandler.Store(nil)
	} else {
		htmlFallbackHandler.Store(&fn)
	}
	if prev == nil {
		return nil
	}
	return *prev
}

func currentHTMLFallback() HTMLFallbackFunc {
	if fn := htmlFallbackHandler.Load(); fn != nil {
		return *fn
	}
	return nil
}

func mavenMutationError(c fiber.Ctx, err error) error {
	if httpx.HasUploadBody(c) {
		httpx.RejectUploadEarly(c)
	}
	if errors.Is(err, core.ErrResourceLocked) {
		c.Set("X-Renop-Error-Code", "resource_locked")
		return c.Status(fiber.StatusLocked).SendString("Maven resource is locked")
	}
	if errors.Is(err, core.ErrPackageDeprecated) {
		c.Set("X-Renop-Error-Code", "package_deprecated")
		return c.Status(fiber.StatusConflict).SendString("Maven artifact is permanently deprecated and read-only")
	}
	if errors.Is(err, core.ErrMavenDomainClosed) {
		c.Set("X-Renop-Error-Code", "maven_domain_closed")
		return c.Status(fiber.StatusConflict).SendString("Maven publishing domain is closed")
	}
	if errors.Is(err, core.ErrMavenDomainUnverified) {
		return c.Status(fiber.StatusConflict).SendString("Maven domain must be verified before publication")
	}
	if errors.Is(err, core.ErrDatabaseUnavailable) {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Maven domain authorization is unavailable")
	}
	return c.Status(fiber.StatusForbidden).SendString("Maven domain permission denied")
}

func SetupRoutes(app fiber.Router, state *core.AppState) {
	BindS3Index(state.Inner.FileIndex)
	WireHooks(state.Inner.FileIndex)
	handler := func(c fiber.Ctx) error {
		return HandleRepository(c, state)
	}
	app.All("/:repo_name/*", handler)
	app.All("/:repo_name", handler)
}

func HandleRepository(c fiber.Ctx, state *core.AppState) error {
	repoName := c.Params("repo_name")
	if !utils.IsValidRepositoryName(repoName) {
		return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
	}
	path := c.Params("*")
	if path == "" {
		path = "/"
	}

	cfg := state.Inner.Config.Load()
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists {
		if httpx.HasUploadBody(c) {
			httpx.RejectUploadEarly(c)
		}
		if c.Method() == fiber.MethodGet {
			accept := c.Get(fiber.HeaderAccept)
			if strings.Contains(accept, "text/html") {
				return serveHTMLFallback(c, state)
			}
		}
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}

	user := auth.GetUser(c)
	proto, supported := LookupProtocolByRepo(repo)
	if !supported {
		return c.Status(fiber.StatusNotFound).SendString("Unsupported repository engine")
	}
	isRead := isRepositoryRead(c)
	if proto.Prepare != nil {
		var handled bool
		var err error
		path, handled, err = proto.Prepare(c, state, repo, cfg.StoragePath, path)
		if handled || err != nil {
			return err
		}
	}

	sanitized, ok := utils.SanitizePath(path)
	if !ok {
		if handled, err := TryHTMLFallback(state, c); handled {
			return err
		}
		return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
	}

	localFilePath := filepath.Join(cfg.StoragePath, repoName, sanitized)
	if !utils.IsSubPath(cfg.StoragePath, localFilePath) {
		return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
	}
	pathStr := localFilePath
	isDirOnDisk, _, isIndexed, isNotFound := state.Inner.FileIndex.GetPathState(pathStr)
	isConcreteArtifact := isIndexed && !isDirOnDisk

	if isRead {
		isRoot := strings.HasSuffix(path, "/") || path == "" || isDirOnDisk
		canRead := false
		var err error
		if proto.Read != nil {
			canRead, err = proto.Read(state, user, repo, sanitized, isRoot)
		} else {
			canRead, err = readRepositoryFiles(state, user, repo, sanitized, isRoot)
		}
		if err == nil && !canRead && strings.EqualFold(repo.Visibility, "HIDDEN") {
			canRead = true
		}
		if err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("Repository metadata is unavailable")
		}
		if !canRead {
			if handled, fallbackErr := TryHTMLFallback(state, c); handled {
				return fallbackErr
			}
			if proto.DeniedRead != nil {
				if handled, err := proto.DeniedRead(c, user, repo, sanitized); handled {
					return err
				}
			}
			return c.Status(fiber.StatusNotFound).SendString("Not found")
		}
		if isDirOnDisk {
			if handled, fallbackErr := TryHTMLFallback(state, c); handled {
				return fallbackErr
			}
		}
	} else if proto.AuthorizeWrite != nil {
		if handled, err := proto.AuthorizeWrite(c, state, user, repo, sanitized); handled {
			return err
		}
	}

	path = sanitized
	if proto.Handle != nil {
		if handled, err := proto.Handle(c, state, repo, cfg.StoragePath, path, isConcreteArtifact); handled {
			if err == nil && c.Method() == fiber.MethodGet &&
				c.Response().StatusCode() >= 200 && c.Response().StatusCode() < 300 {
				statistics.RecordRepositoryDownload(c, state, repo, path)
			}
			return err
		}
	}

	if !isIndexed && isNotFound && c.Method() != fiber.MethodPut && c.Method() != fiber.MethodPost {
		if handled, err := TryHTMLFallback(state, c); handled {
			return err
		}
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}

	if !isIndexed && len(repo.Mirrors) == 0 && c.Method() != fiber.MethodPut && c.Method() != fiber.MethodPost {
		if handled, err := TryHTMLFallback(state, c); handled {
			return err
		}
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}

	switch c.Method() {
	case fiber.MethodGet:
		err := HandleGet(c, state, repo, cfg.StoragePath)
		if err == nil {
			statistics.RecordRepositoryDownload(c, state, repo, path)
		}
		return err
	case fiber.MethodHead:
		return HandleHead(c, state, repo, cfg.StoragePath)
	case fiber.MethodPut, fiber.MethodPost:
		if proto.UploadChallenge != nil {
			if err := proto.UploadChallenge(c, state, repo, sanitized); err != nil {
				if httpx.HasUploadBody(c) {
					httpx.RejectUploadEarly(c)
				}
				return err
			}
		}
		return HandlePut(c, state, repo, localFilePath)
	case fiber.MethodDelete:
		return HandleDelete(c, state, repo, path, localFilePath)
	default:
		return c.Status(fiber.StatusMethodNotAllowed).SendString("Method not allowed")
	}
}

func TryHTMLFallback(state *core.AppState, c fiber.Ctx) (bool, error) {
	fallback := currentHTMLFallback()
	if fallback == nil {
		return false, nil
	}
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
		return false, nil
	}
	if !strings.Contains(c.Get(fiber.HeaderAccept), "text/html") {
		return false, nil
	}
	return true, fallback(c, state)
}

func serveHTMLFallback(c fiber.Ctx, state *core.AppState) error {
	if fallback := currentHTMLFallback(); fallback != nil {
		return fallback(c, state)
	}
	return c.Status(fiber.StatusNotFound).SendString("Not found")
}
