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
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/audit"
	"renop/internal/service/traffic"
	"renop/internal/storage/repositorygate"
	"renop/pkg/id"
)

type blobRangeReader struct {
	io.Reader
	io.Closer
}

// HandleGetBlob handles GET /v2/<name>/blobs/<digest> and HEAD /v2/<name>/blobs/<digest>
func (h *Handler) HandleGetBlob(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	digest := getParam(c, "digest")

	repoName, imageName := ParseRepositoryAndImage(name)
	release := repositorygate.AcquireMutation(repoName)
	defer release()
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, false); err != nil {
		return nil
	}
	db := state.GetDB()
	if db == nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}
	locks, err := db.GetResourceLocks(dockerLockTarget(repoName, imageName, digest), false)
	if err != nil {
		return respondLockError(c, err)
	}
	if core.ReadLocked(locks) {
		return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUnknown, "blob not found", nil)
	}
	imageExists, _, _, _, _, err := db.GetDockerImageAccess(repoName, imageName, "")
	if err != nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}
	allowLocalBlob := false
	if imageExists {
		allowLocalBlob, err = db.DockerImageReferencesBlob(repoName, imageName, digest)
		if err != nil {
			return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
		}
		if !allowLocalBlob {
			return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUnknown, "blob is not referenced by image", nil)
		}
	}

	if allowLocalBlob {
		localPath, isLocalDisk := h.Store.BlobFilePath(repoName, digest)
		if isLocalDisk {
			c.Set(fiber.HeaderContentType, MediaTypeOctetStream)
			c.Set(DockerDigestHeader, digest)
			c.Set(fiber.HeaderETag, fmt.Sprintf(`"%s"`, digest))
			if c.Method() == fiber.MethodHead {
				exists, size, _ := h.Store.BlobExists(repoName, digest)
				if exists {
					c.Set(fiber.HeaderContentLength, strconv.FormatInt(size, 10))
					return c.Status(fiber.StatusOK).Send(nil)
				}
			}
			file, err := os.Open(localPath)
			if err != nil {
				return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUnknown, "blob not found", nil)
			}
			metadata, err := file.Stat()
			if err != nil {
				_ = file.Close()
				return fiber.ErrInternalServerError
			}
			size := metadata.Size()
			requestedSize := size
			var start, end uint64
			ranged := c.Get(fiber.HeaderRange) != ""
			if ranged {
				var valid bool
				start, end, valid = httpx.ParseRange(c.Get(fiber.HeaderRange), uint64(size))
				if !valid {
					_ = file.Close()
					c.Set(fiber.HeaderContentRange, "bytes */"+strconv.FormatInt(size, 10))
					return c.SendStatus(fiber.StatusRequestedRangeNotSatisfiable)
				}
				requestedSize = int64(end - start + 1)
			}
			session, err := traffic.GetManager(state).CheckAndDeduct(c, requestedSize, size, digest, false)
			if err != nil {
				_ = file.Close()
				return err
			}
			c.Set(fiber.HeaderAcceptRanges, "bytes")
			c.Set(fiber.HeaderContentLength, strconv.FormatInt(requestedSize, 10))
			if ranged {
				c.Set(fiber.HeaderContentRange, fmt.Sprintf("bytes %d-%d/%d", start, end, size))
				c.Status(fiber.StatusPartialContent)
				reader := &blobRangeReader{Reader: io.NewSectionReader(file, int64(start), requestedSize), Closer: file}
				return c.SendStream(session.WrapReadCloser(reader), int(requestedSize))
			}
			return c.SendStream(session.WrapReadCloser(file), int(size))
		}

		reader, size, exists, openErr := h.Store.OpenBlob(repoName, digest)
		if openErr == nil && exists && reader != nil {
			defer reader.Close()
			c.Set(fiber.HeaderContentType, MediaTypeOctetStream)
			c.Set(DockerDigestHeader, digest)
			c.Set(fiber.HeaderETag, fmt.Sprintf(`"%s"`, digest))
			c.Set(fiber.HeaderContentLength, strconv.FormatInt(size, 10))
			if c.Method() == fiber.MethodHead {
				return c.Status(fiber.StatusOK).Send(nil)
			}
			tm := traffic.GetManager(state)
			if tm != nil {
				session, err := tm.CheckAndDeduct(c, size, size, digest, false)
				if err != nil {
					return err
				}
				return c.SendStream(session.WrapReadCloser(reader), int(size))
			}
			return c.SendStream(reader, int(size))
		}
	}

	if len(locks) > 0 {
		return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUnknown, "blob not found", nil)
	}
	upstreamRc, uSize, uErr := FetchUpstreamBlob(c.Context(), state, repo, imageName, digest)
	if uErr == nil && upstreamRc != nil {
		defer upstreamRc.Close()
		c.Set(fiber.HeaderContentType, MediaTypeOctetStream)
		c.Set(DockerDigestHeader, digest)
		c.Set(fiber.HeaderETag, fmt.Sprintf(`"%s"`, digest))
		c.Set(fiber.HeaderContentLength, strconv.FormatInt(uSize, 10))

		if c.Method() == fiber.MethodHead {
			return c.Status(fiber.StatusOK).Send(nil)
		}

		session, err := traffic.GetManager(state).CheckAndDeduct(c, uSize, uSize, digest, false)
		if err != nil {
			return err
		}
		upstreamRc = session.WrapReadCloser(upstreamRc)
		defer upstreamRc.Close()

		mirrorPersist, _ := repo.GetCacheConfig()
		if mirrorPersist {
			mutableErr := db.EnsureDockerBlobMutable(repoName, digest)
			if mutableErr != nil && !errors.Is(mutableErr, core.ErrResourceLocked) {
				return respondLockError(c, mutableErr)
			}
			mirrorPersist = mutableErr == nil
		}
		if mirrorPersist {
			uploadUUID := id.New()
			staged, sErr := h.Store.StageBlob(repoName, uploadUUID)
			if sErr == nil && staged != nil {
				defer staged.Discard()
				tee := io.TeeReader(upstreamRc, staged)
				err := c.SendStream(io.NopCloser(tee), int(uSize))
				_ = staged.Close()
				if err == nil {
					committedSize, cErr := h.Store.CommitBlob(state, repoName, uploadUUID, digest)
					if cErr == nil {
						_ = db.RecordDockerBlob(repoName, digest, committedSize)
					}
				} else {
					_ = staged.Discard()
				}
				return err
			}
		}

		return c.SendStream(upstreamRc, int(uSize))
	}

	return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUnknown, "blob not found", map[string]string{"digest": digest})
}

// HandleDeleteBlob handles DELETE /v2/<name>/blobs/<digest>
func (h *Handler) HandleDeleteBlob(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	digest := getParam(c, "digest")

	repoName, _ := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, true); err != nil {
		return nil
	}

	db := state.GetDB()
	if db == nil {
		return respondLockError(c, core.ErrDatabaseUnavailable)
	}
	if err := db.DeleteDockerBlob(repoName, digest); err != nil {
		return respondLockError(c, err)
	}
	if err := h.Store.DeleteBlob(state, repoName, digest); err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to delete blob", nil)
	}

	logDockerAudit(c, state, audit.ActionDockerBlobDelete, fmt.Sprintf("Repository: %s, digest: %s", repoName, digest))

	return c.SendStatus(fiber.StatusAccepted)
}
