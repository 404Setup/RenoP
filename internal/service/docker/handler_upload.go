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
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/audit"
	"renop/pkg/id"
)

func appendBlobRequest(c fiber.Ctx, staged StagedBlob) (int64, error) {
	currentSize, err := staged.Size()
	if err != nil {
		return 0, errors.Join(err, staged.Close())
	}
	reader := c.Request().BodyStream()
	if reader == nil {
		reader = bytes.NewReader(c.Body())
	}
	written, err := io.Copy(io.NewOffsetWriter(staged, currentSize), reader)
	return currentSize + written, errors.Join(err, staged.Close())
}

// HandlePostUpload handles POST /v2/<name>/blobs/uploads/
func (h *Handler) HandlePostUpload(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	repoName, imageName := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	user, err := h.authenticateAndAuthorize(c, state, repo, name, true)
	if err != nil {
		return nil
	}

	mountDigest := c.Query("mount")
	fromRepo := c.Query("from")
	if mountDigest != "" && fromRepo != "" {
		fromRepoName, fromImageName := ParseRepositoryAndImage(fromRepo)
		fromRepository, sourceExists := h.getRepo(state, fromRepoName)
		canReadSource := false
		if sourceExists && strings.Contains(strings.Trim(fromRepo, "/"), "/") {
			var sourceErr error
			canReadSource, sourceErr = canReadMountSource(c, state, user, fromRepository, fromRepoName+"/"+fromImageName)
			if sourceErr != nil {
				return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "blob mount is unavailable", nil)
			}
		}
		db := state.GetDB()
		if db == nil {
			return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
		}
		if canReadSource {
			locks, err := db.GetResourceLocks(dockerLockTarget(fromRepoName, fromImageName, mountDigest), false)
			if err != nil {
				return respondLockError(c, err)
			}
			if core.ReadLocked(locks) {
				return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUnknown, "source blob not found", nil)
			}
			size, referenceErr := verifiedBlobReferenceSize(db, h.Store, fromRepoName, fromImageName, mountDigest)
			if referenceErr != nil && !errors.Is(referenceErr, errManifestReferenceUnknown) {
				return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "blob mount is unavailable", nil)
			}
			targetExists := referenceErr == nil
			if targetExists && fromRepoName != repoName {
				stored, targetSize, storeErr := h.Store.BlobExists(repoName, mountDigest)
				if storeErr != nil || stored && targetSize != size {
					return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "blob mount is unavailable", nil)
				}
				targetExists = stored
				if stored {
					recorded, recordedSize, recordErr := db.HasDockerBlob(repoName, mountDigest)
					if recordErr != nil || recorded && recordedSize != size {
						return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "blob mount is unavailable", nil)
					}
				}
			}
			if targetExists {
				if err := db.RecordDockerBlob(repoName, mountDigest, size); err != nil {
					return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to record mounted blob", nil)
				}
				if err := db.RecordDockerImageBlob(repoName, imageName, mountDigest); err != nil {
					return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to link mounted blob", nil)
				}
				logDockerAudit(c, state, audit.ActionDockerBlobMount, fmt.Sprintf("Repository: %s, image: %s, digest: %s, from: %s", repoName, imageName, mountDigest, fromRepoName))
				c.Set(DockerDigestHeader, mountDigest)
				c.Set("Location", fmt.Sprintf("/v2/%s/blobs/%s", name, mountDigest))
				return c.SendStatus(fiber.StatusCreated)
			}
		}
	}

	uploadUUID := id.New()
	staged, err := h.Store.StageBlob(repoName, uploadUUID)
	if err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to start upload", nil)
	}

	singleDigest := c.Query("digest")
	if singleDigest != "" {
		defer staged.Discard()
		if _, err := appendBlobRequest(c, staged); err != nil {
			httpx.RejectUploadEarly(c)
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "write failed", nil)
		}
		calculated, err := staged.Digest()
		if err != nil {
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to compute digest", nil)
		}
		if calculated != singleDigest {
			return RespondError(c, fiber.StatusBadRequest, ErrCodeDigestInvalid, "digest mismatch", nil)
		}
		if err := state.GetDB().EnsureDockerBlobMutable(repoName, singleDigest); err != nil {
			return respondLockError(c, err)
		}
		committedSize, err := h.Store.CommitBlob(state, repoName, uploadUUID, singleDigest)
		if err != nil {
			if errors.Is(err, core.ErrRepositoryCapacity) {
				return respondCapacityError(c)
			}
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "commit failed", nil)
		}
		db := state.GetDB()
		if db == nil {
			return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
		}
		if err := db.RecordDockerBlob(repoName, singleDigest, committedSize); err != nil {
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to record blob", nil)
		}
		if err := db.RecordDockerImageBlob(repoName, imageName, singleDigest); err != nil {
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to link blob", nil)
		}
		logDockerAudit(c, state, audit.ActionDockerBlobUpload, fmt.Sprintf("Repository: %s, image: %s, digest: %s, size: %d", repoName, imageName, singleDigest, committedSize))
		c.Set(DockerDigestHeader, singleDigest)
		c.Set("Location", fmt.Sprintf("/v2/%s/blobs/%s", name, singleDigest))
		return c.SendStatus(fiber.StatusCreated)
	}

	if err := staged.Close(); err != nil {
		_ = staged.Discard()
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to close upload", nil)
	}
	c.Set(DockerUploadUUID, uploadUUID)
	c.Set("Location", fmt.Sprintf("/v2/%s/blobs/uploads/%s", name, uploadUUID))
	c.Set("Range", "0-0")
	return c.SendStatus(fiber.StatusAccepted)
}

// HandlePatchUpload handles PATCH /v2/<name>/blobs/uploads/<uuid>
func (h *Handler) HandlePatchUpload(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	uploadUUID := getParam(c, "uuid")

	repoName, _ := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, true); err != nil {
		return nil
	}

	staged, err := h.Store.GetStagedBlob(repoName, uploadUUID)
	if err != nil {
		return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUploadUnknown, "upload session not found", nil)
	}
	currentSize, err := appendBlobRequest(c, staged)
	if err != nil {
		_ = staged.Discard()
		httpx.RejectUploadEarly(c)
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to append chunk", nil)
	}

	c.Set(DockerUploadUUID, uploadUUID)
	c.Set("Location", fmt.Sprintf("/v2/%s/blobs/uploads/%s", name, uploadUUID))
	c.Set("Range", fmt.Sprintf("0-%d", currentSize))
	return c.SendStatus(fiber.StatusAccepted)
}

// HandlePutUpload handles PUT /v2/<name>/blobs/uploads/<uuid>?digest=sha256:...
func (h *Handler) HandlePutUpload(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	uploadUUID := getParam(c, "uuid")
	digest := c.Query("digest")

	if digest == "" {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeDigestInvalid, "missing digest query parameter", nil)
	}

	repoName, imageName := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, true); err != nil {
		return nil
	}

	staged, err := h.Store.GetStagedBlob(repoName, uploadUUID)
	if err != nil {
		return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUploadUnknown, "upload session not found", nil)
	}

	if _, err := appendBlobRequest(c, staged); err != nil {
		_ = staged.Discard()
		httpx.RejectUploadEarly(c)
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to write final chunk", nil)
	}

	calculatedDigest, err := staged.Digest()
	if err != nil {
		_ = staged.Discard()
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to compute digest", nil)
	}

	if calculatedDigest != digest {
		_ = staged.Discard()
		return RespondError(c, fiber.StatusBadRequest, ErrCodeDigestInvalid, "computed digest does not match expected", nil)
	}

	if err := state.GetDB().EnsureDockerBlobMutable(repoName, digest); err != nil {
		return respondLockError(c, err)
	}
	committedSize, err := h.Store.CommitBlob(state, repoName, uploadUUID, digest)
	if err != nil {
		if errors.Is(err, core.ErrRepositoryCapacity) {
			return respondCapacityError(c)
		}
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to commit blob", nil)
	}

	db := state.GetDB()
	if db == nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}
	if err := db.RecordDockerBlob(repoName, digest, committedSize); err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to record blob", nil)
	}
	if err := db.RecordDockerImageBlob(repoName, imageName, digest); err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to link blob", nil)
	}

	logDockerAudit(c, state, audit.ActionDockerBlobUpload, fmt.Sprintf("Repository: %s, image: %s, digest: %s, size: %d", repoName, imageName, digest, committedSize))

	c.Set(DockerDigestHeader, digest)
	c.Set("Location", fmt.Sprintf("/v2/%s/blobs/%s", name, digest))
	return c.SendStatus(fiber.StatusCreated)
}

// HandleGetUploadStatus handles GET /v2/<name>/blobs/uploads/<uuid>
func (h *Handler) HandleGetUploadStatus(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	uploadUUID := getParam(c, "uuid")

	repoName, _ := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, true); err != nil {
		return nil
	}

	staged, err := h.Store.GetStagedBlob(repoName, uploadUUID)
	if err != nil {
		return RespondError(c, fiber.StatusNotFound, ErrCodeBlobUploadUnknown, "upload session not found", nil)
	}
	size, err := staged.Size()
	if err = errors.Join(err, staged.Close()); err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to inspect upload", nil)
	}
	c.Set(DockerUploadUUID, uploadUUID)
	c.Set("Range", fmt.Sprintf("0-%d", size))
	return c.SendStatus(fiber.StatusNoContent)
}

// HandleDeleteUpload handles DELETE /v2/<name>/blobs/uploads/<uuid>
func (h *Handler) HandleDeleteUpload(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	uploadUUID := getParam(c, "uuid")

	repoName, _ := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, true); err != nil {
		return nil
	}

	staged, err := h.Store.GetStagedBlob(repoName, uploadUUID)
	if err != nil && !errors.Is(err, core.ErrDockerBlobUploadNotFound) {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to inspect upload", nil)
	}
	if err == nil && staged != nil {
		if err := staged.Discard(); err != nil {
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeBlobUploadInvalid, "failed to discard upload", nil)
		}
	}

	return c.SendStatus(fiber.StatusNoContent)
}
