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
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/publicationquota"
	"renop/internal/service/statistics"
	"renop/internal/storage/repositorygate"
)

func readManifestRequest(c fiber.Ctx) ([]byte, error) {
	if contentLength := c.Request().Header.ContentLength(); contentLength > MaxManifestSize {
		return nil, ErrManifestTooLarge
	}
	if stream := c.Request().BodyStream(); stream != nil {
		return readManifestBody(stream, int64(c.Request().Header.ContentLength()))
	}
	body := c.Body()
	if len(body) > MaxManifestSize {
		return nil, ErrManifestTooLarge
	}
	return body, nil
}

func readManifestBody(reader io.Reader, contentLength int64) ([]byte, error) {
	if contentLength > MaxManifestSize {
		return nil, ErrManifestTooLarge
	}
	body, err := io.ReadAll(io.LimitReader(reader, MaxManifestSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > MaxManifestSize {
		return nil, ErrManifestTooLarge
	}
	return body, nil
}

func referencedBlobDigests(manifest *ParsedManifest) []string {
	if manifest == nil || manifest.IsIndex {
		return nil
	}
	digests := make([]string, 0, len(manifest.Layers)+1)
	if manifest.ConfigDigest != "" {
		digests = append(digests, manifest.ConfigDigest)
	}
	for _, layer := range manifest.Layers {
		if layer.Digest != "" {
			digests = append(digests, layer.Digest)
		}
	}
	return digests
}

func manifestPublicationQuotaDelta(manifest *ParsedManifest) (core.PublicationQuotaDelta, bool) {
	if manifest == nil || manifest.Size <= 0 {
		return core.PublicationQuotaDelta{}, false
	}
	delta := core.PublicationQuotaDelta{Files: 1, Bytes: manifest.Size, Publications: 1}
	if manifest.IsIndex {
		return delta, true
	}
	descriptors := manifest.Layers
	if manifest.ConfigDigest != "" {
		if manifest.ConfigSize < 0 || manifest.ConfigSize > math.MaxInt64-delta.Bytes {
			return core.PublicationQuotaDelta{}, false
		}
		delta.Files++
		delta.Bytes += manifest.ConfigSize
	}
	for _, descriptor := range descriptors {
		if descriptor.Size < 0 || descriptor.Size > math.MaxInt64-delta.Bytes {
			return core.PublicationQuotaDelta{}, false
		}
		delta.Files++
		delta.Bytes += descriptor.Size
	}
	return delta, true
}

// HandleGetManifest handles GET /v2/<name>/manifests/<reference> and HEAD /v2/<name>/manifests/<reference>
func (h *Handler) HandleGetManifest(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	reference := getParam(c, "reference")
	if name == "" || reference == "" {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, "invalid parameters", nil)
	}

	repoName, imageName := ParseRepositoryAndImage(name)
	release := repositorygate.AcquireMutation(repoName)
	defer release()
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
	imageExists, _, pushEnabled, _, _, err := db.GetDockerImageAccess(repoName, imageName, "")
	if err != nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}

	digest := reference
	var mediaType string

	if !strings.HasPrefix(reference, "sha256:") {
		tag, tagErr := db.GetDockerTag(repoName, imageName, reference)
		if tagErr != nil {
			return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
		}
		if tag != nil {
			digest = tag.Digest
			mediaType = tag.MediaType
		} else {
			if imageExists && pushEnabled {
				return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", map[string]string{"reference": reference})
			}
			if err := db.EnsureResourceMutable(dockerLockTarget(repoName, imageName, ""), false); err != nil {
				return respondLockError(c, err)
			}
			upstreamData, uMediaType, uDigest, uErr := FetchUpstreamManifest(c.Context(), state, repo, imageName, reference)
			if errors.Is(uErr, ErrManifestTooLarge) || errors.Is(uErr, ErrManifestDigestMismatch) {
				return RespondError(c, fiber.StatusBadGateway, ErrCodeManifestInvalid,
					"upstream manifest failed validation", nil)
			}
			if uErr == nil && len(upstreamData) > 0 {
				if err := db.EnsureDockerManifestMutable(repoName, imageName, uDigest, reference); err != nil {
					return respondLockError(c, err)
				}
				parsed, parseErr := ParseManifest(upstreamData, uMediaType)
				if parseErr != nil {
					return RespondError(c, fiber.StatusBadGateway, ErrCodeManifestInvalid, "upstream manifest is invalid", nil)
				}
				if err := db.CacheDockerManifest(&core.DockerManifest{
					Repository: repoName, ImageName: imageName, Digest: uDigest, MediaType: uMediaType,
					Size: parsed.Size, ConfigDigest: parsed.ConfigDigest,
					BlobDigests: referencedBlobDigests(parsed), RawJSON: upstreamData,
				}, reference); err != nil {
					if errors.Is(err, core.ErrDockerImageExists) {
						return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest unknown", nil)
					}
					return RespondError(c, fiber.StatusBadGateway, ErrCodeUnsupported, "failed to cache upstream manifest metadata", nil)
				}
				mirrorPersist, _ := repo.GetCacheConfig()
				if mirrorPersist {
					if persistErr := h.Store.PutManifest(state, repoName, imageName, uDigest, upstreamData); persistErr != nil {
						log.Printf("failed to persist mirrored Docker manifest %s/%s@%s: %v", repoName, imageName, reference, persistErr)
					}
				}
				c.Set(fiber.HeaderContentType, uMediaType)
				c.Set(DockerDigestHeader, uDigest)
				c.Set(fiber.HeaderETag, fmt.Sprintf(`"%s"`, uDigest))
				c.Set(fiber.HeaderContentLength, strconv.Itoa(len(upstreamData)))
				if c.Method() == fiber.MethodHead {
					return c.Status(fiber.StatusOK).Send(nil)
				}
				statistics.RecordDockerPull(c, state, repo, imageName, reference, parsed.Size)
				return c.Status(fiber.StatusOK).Send(upstreamData)
			}
			return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", map[string]string{"reference": reference})
		}
	}
	locks, lockErr := ManifestLocks(state, auth.GetUser(c), repoName, imageName, digest)
	if lockErr != nil {
		if errors.Is(lockErr, core.ErrDockerManifestNotFound) {
			return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", nil)
		}
		return respondLockError(c, lockErr)
	}
	if len(locks) > 0 {
		c.Set(fiber.HeaderCacheControl, "no-store")
	}

	manifest, err := db.GetDockerManifest(repoName, imageName, digest)
	if err != nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}
	var rawJSON []byte
	if manifest != nil {
		if mediaType == "" {
			mediaType = manifest.MediaType
		}
		rawJSON = manifest.RawJSON
		if len(rawJSON) == 0 {
			var openErr error
			rawJSON, _, openErr = h.Store.OpenManifest(repoName, imageName, digest)
			if openErr != nil {
				return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to read manifest", nil)
			}
		}
	} else {
		if imageExists && pushEnabled {
			return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", map[string]string{"reference": reference})
		}
		var openErr error
		rawJSON, ok, openErr = h.Store.OpenManifest(repoName, imageName, digest)
		if openErr != nil {
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to read manifest", nil)
		}
		if !ok {
			if len(locks) > 0 {
				return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", nil)
			}
			upstreamData, uMediaType, uDigest, uErr := FetchUpstreamManifest(c.Context(), state, repo, imageName, digest)
			if errors.Is(uErr, ErrManifestTooLarge) || errors.Is(uErr, ErrManifestDigestMismatch) {
				return RespondError(c, fiber.StatusBadGateway, ErrCodeManifestInvalid,
					"upstream manifest failed validation", nil)
			}
			if uErr == nil && len(upstreamData) > 0 {
				rawJSON = upstreamData
				mediaType = uMediaType
				digest = uDigest
			} else {
				return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", map[string]string{"reference": reference})
			}
		}
	}

	if mediaType == "" {
		mediaType = MediaTypeDockerManifest2
	}

	c.Set(fiber.HeaderContentType, mediaType)
	c.Set(DockerDigestHeader, digest)
	c.Set(fiber.HeaderETag, fmt.Sprintf(`"%s"`, digest))
	c.Set(fiber.HeaderContentLength, strconv.Itoa(len(rawJSON)))

	if c.Method() == fiber.MethodHead {
		// SendStatus would replace the representation length with the size of "OK".
		return c.Status(fiber.StatusOK).Send(nil)
	}

	pullSize := int64(len(rawJSON))
	if manifest != nil && manifest.Size > 0 {
		pullSize = manifest.Size
	}
	statistics.RecordDockerPull(c, state, repo, imageName, reference, pullSize)
	return c.Status(fiber.StatusOK).Send(rawJSON)
}

// HandlePutManifest handles PUT /v2/<name>/manifests/<reference>
func (h *Handler) HandlePutManifest(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	reference := getParam(c, "reference")
	if name == "" || reference == "" {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, "invalid parameters", nil)
	}

	repoName, imageName := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", map[string]string{"name": name})
	}
	user, err := h.authenticateAndAuthorize(c, state, repo, name, true)
	if err != nil {
		return nil
	}

	body, bodyErr := readManifestRequest(c)
	if errors.Is(bodyErr, ErrManifestTooLarge) {
		return RespondError(c, fiber.StatusRequestEntityTooLarge, ErrCodeManifestInvalid,
			"manifest exceeds the size limit", nil)
	}
	if bodyErr != nil {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, "failed to read manifest", nil)
	}
	if len(body) == 0 {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, "empty manifest", nil)
	}

	contentType := c.Get(fiber.HeaderContentType)
	parsed, err := ParseManifest(body, contentType)
	if err != nil {
		if errors.Is(err, ErrManifestTooLarge) {
			return RespondError(c, fiber.StatusRequestEntityTooLarge, ErrCodeManifestInvalid,
				"manifest exceeds the size limit", nil)
		}
		return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, err.Error(), nil)
	}

	if strings.HasPrefix(reference, "sha256:") && reference != parsed.Digest {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeDigestInvalid,
			"provided digest does not match manifest content", nil)
	}
	tag, _, validReference := normalizeManifestReference(reference, parsed.Digest)
	if !validReference {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeTagInvalid, "invalid manifest reference", nil)
	}
	db := state.GetDB()
	if db == nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}
	if err := db.EnsureDockerManifestMutable(repoName, imageName, parsed.Digest, tag); err != nil {
		return respondLockError(c, err)
	}
	quotaImage, err := db.GetDockerImage(repoName, imageName)
	if err != nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}
	if quotaImage == nil {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "image must be created before push", nil)
	}
	if err := validateManifestReferences(state, h.Store, repoName, imageName, parsed); err != nil {
		if errors.Is(err, errManifestReferenceUnknown) {
			return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestBlobUnknown, "manifest references unavailable content", nil)
		}
		if errors.Is(err, errManifestReferenceInvalid) {
			return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, "manifest reference metadata does not match stored content", nil)
		}
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "manifest content is unavailable", nil)
	}
	quotaDelta, validQuotaDelta := manifestPublicationQuotaDelta(parsed)
	if !validQuotaDelta {
		return RespondError(c, fiber.StatusBadRequest, ErrCodeManifestInvalid, "invalid manifest descriptor sizes", nil)
	}
	quota, quotaErr := publicationquota.Reserve(state, user.Username, quotaImage.SuperTeamPrefix, quotaDelta)
	if quotaErr != nil {
		c.Set("X-Renop-Error-Code", publicationquota.ErrorCode(quotaErr))
		return RespondError(c, fiber.StatusTooManyRequests, ErrCodeDenied, "Docker publication quota exceeded", nil)
	}
	defer quota.Release()
	if quotaErr := quota.Commit(); quotaErr != nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "Docker publication quota is unavailable", nil)
	}

	reviewPolicy := repo.PublicationReviewPolicy()
	reviewRequired := reviewPolicy == config.PublicationReviewEveryVersion
	createdAt := time.Now().UnixMilli()
	if reviewRequired {
		review, reviewErr := QueuePublicationReview(
			state, repo, imageName, reference, parsed, user.Username, true, createdAt)
		if reviewErr != nil || review == nil || !review.Pending {
			status := fiber.StatusInternalServerError
			if errors.Is(reviewErr, core.ErrReviewFileLimit) {
				status = fiber.StatusTooManyRequests
			}
			return RespondError(c, status, ErrCodeUnsupported,
				"failed to create Docker publication review", nil)
		}
		c.Set("X-RenoP-Review-ID", review.TaskID)
		c.Set(DockerDigestHeader, parsed.Digest)
		c.Set("Location", fmt.Sprintf("/v2/%s/manifests/%s", name, parsed.Digest))
		logDockerAudit(c, state, audit.ActionUploadQueuedReview,
			fmt.Sprintf("Repository: %s, image: %s, reference: %s, digest: %s",
				repoName, imageName, reference, parsed.Digest))
		return c.SendStatus(fiber.StatusAccepted)
	}

	_, existed, err := h.Store.OpenManifest(repoName, imageName, parsed.Digest)
	if err != nil {
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to inspect installed manifest", nil)
	}
	if err := h.Store.PutManifest(state, repoName, imageName, parsed.Digest, body); err != nil {
		if errors.Is(err, core.ErrRepositoryCapacity) {
			return respondCapacityError(c)
		}
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to save manifest", nil)
	}

	manifestRecord := &core.DockerManifest{
		Repository:   repoName,
		ImageName:    imageName,
		Digest:       parsed.Digest,
		MediaType:    parsed.MediaType,
		Size:         parsed.Size,
		ConfigDigest: parsed.ConfigDigest,
		BlobDigests:  referencedBlobDigests(parsed),
		RawJSON:      body,
		CreatedAt:    createdAt,
	}

	if err := db.PutDockerManifest(manifestRecord, tag, user.Username); err != nil {
		if !existed {
			if cleanupErr := h.Store.DeleteManifest(state, repoName, imageName, parsed.Digest); cleanupErr != nil {
				return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to roll back manifest", nil)
			}
		}
		if errors.Is(err, core.ErrResourceLocked) {
			return respondLockError(c, err)
		}
		if errors.Is(err, core.ErrDockerImageNotFound) {
			return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "image must be created before push", nil)
		}
		return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, "failed to record manifest", nil)
	}

	logDockerAudit(c, state, audit.ActionDockerManifestPut, fmt.Sprintf("Repository: %s, image: %s, tag: %s, digest: %s", repoName, imageName, tag, parsed.Digest))

	c.Set(DockerDigestHeader, parsed.Digest)
	c.Set("Location", fmt.Sprintf("/v2/%s/manifests/%s", name, parsed.Digest))
	return c.SendStatus(fiber.StatusCreated)
}

// HandleDeleteManifest handles DELETE /v2/<name>/manifests/<reference>
func (h *Handler) HandleDeleteManifest(c fiber.Ctx, state *core.AppState) error {
	c.Set(DockerHeaderVersion, DockerVersionValue)
	name := getParam(c, "name")
	reference := getParam(c, "reference")

	repoName, imageName := ParseRepositoryAndImage(name)
	repo, ok := h.getRepo(state, repoName)
	if !ok {
		return RespondError(c, fiber.StatusNotFound, ErrCodeNameUnknown, "repository not found", nil)
	}

	if _, err := h.authenticateAndAuthorize(c, state, repo, name, true); err != nil {
		return nil
	}

	db := state.GetDB()
	if db == nil {
		return RespondError(c, fiber.StatusServiceUnavailable, ErrCodeUnsupported, "database unavailable", nil)
	}

	if !strings.HasPrefix(reference, "sha256:") {
		if err := db.DeleteDockerTag(repoName, imageName, reference); err != nil {
			if errors.Is(err, core.ErrResourceLocked) {
				return respondLockError(c, err)
			}
			if errors.Is(err, core.ErrDockerTagNotFound) {
				return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "tag not found", nil)
			}
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, err.Error(), nil)
		}
	} else {
		if err := db.DeleteDockerManifest(repoName, imageName, reference); err != nil {
			if errors.Is(err, core.ErrResourceLocked) {
				return respondLockError(c, err)
			}
			if errors.Is(err, core.ErrDockerManifestNotFound) {
				return RespondError(c, fiber.StatusNotFound, ErrCodeManifestUnknown, "manifest not found", nil)
			}
			return RespondError(c, fiber.StatusInternalServerError, ErrCodeUnsupported, err.Error(), nil)
		}
		_ = h.Store.DeleteManifest(state, repoName, imageName, reference)
	}

	logDockerAudit(c, state, audit.ActionDockerManifestDelete, fmt.Sprintf("Repository: %s, image: %s, reference: %s", repoName, imageName, reference))

	return c.SendStatus(fiber.StatusAccepted)
}
