/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gen2brain/gav1d/avif"
	"github.com/gen2brain/jxl"
	"github.com/gofiber/fiber/v3"
	"golang.org/x/image/webp"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/publicationquota"
	"renop/internal/utils"
)

const (
	minAvatarDimension = 256
	maxAvatarDimension = 1000
)

var (
	errAvatarType        = errors.New("avatar format is not supported")
	errAvatarTooLarge    = errors.New("avatar exceeds the size limit")
	errAvatarDimensions  = errors.New("avatar dimensions are invalid")
	errAvatarUnsafe      = errors.New("avatar container is invalid")
	errAvatarTransparent = errors.New("avatar contains transparent pixels")
)

type avatarWriter struct {
	buffer bytes.Buffer
	limit  int64
}

func (writer *avatarWriter) Write(value []byte) (int, error) {
	if int64(writer.buffer.Len())+int64(len(value)) > writer.limit {
		return 0, errAvatarTooLarge
	}
	return writer.buffer.Write(value)
}

func validatePNGContainer(value []byte) error {
	_, err := validatePNGChunks(value)
	return err
}

func avatarFormat(value []byte) (string, error) {
	return detectAvatarFormat(value)
}

func avatarDeclaredFormat(contentType string) string {
	contentType, _, _ = mime.ParseMediaType(contentType)
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/png":
		return "png"
	case "image/apng":
		return "apng"
	case "image/jpeg", "image/jpg":
		return "jpeg"
	case "image/webp":
		return "webp"
	case "image/gif":
		return "gif"
	case "image/avif":
		return "avif"
	case "image/jxl":
		return "jxl"
	default:
		return ""
	}
}

func decodeAvatarConfig(format string, source io.Reader) (image.Config, error) {
	switch format {
	case "png", "apng":
		return png.DecodeConfig(source)
	case "jpeg":
		return jpeg.DecodeConfig(source)
	case "webp":
		return webp.DecodeConfig(source)
	case "gif":
		return gif.DecodeConfig(source)
	case "avif":
		return avif.DecodeConfig(source)
	case "jxl":
		return jxl.DecodeConfig(source)
	default:
		return image.Config{}, errAvatarType
	}
}

func decodeAvatar(format string, source io.Reader) (image.Image, error) {
	switch format {
	case "png", "apng":
		return png.Decode(source)
	case "jpeg":
		return jpeg.Decode(source)
	case "webp":
		return webp.Decode(source)
	case "gif":
		return gif.Decode(source)
	case "avif":
		return avif.Decode(source)
	case "jxl":
		return jxl.Decode(source)
	default:
		return nil, errAvatarType
	}
}

func validAvatarDimensions(width, height int) bool {
	return width >= minAvatarDimensionBoundary && height >= minAvatarDimensionBoundary
}

func normalizeAvatar(value []byte, declaredType string, maxSize int64) (*core.UserAvatar, error) {
	if maxSize < int64(config.MinAvatarMaxSizeBytes) || maxSize > int64(config.MaxAvatarMaxSizeBytes) {
		maxSize = int64(config.DefaultAvatarMaxSizeBytes)
	}
	if len(value) == 0 || int64(len(value)) > maxSize {
		return nil, errAvatarTooLarge
	}
	targetLimit := int64(config.DefaultAvatarCompressionTierB)
	if int64(len(value)) > int64(config.DefaultAvatarCompressionTierA) {
		targetLimit = int64(config.DefaultAvatarCompressionTierA)
	}
	return processAvatarFull(value, declaredType, config.DefaultAvatarTargetFormat, targetLimit)
}

func avatarTargetFormat(state *core.AppState) string {
	if state == nil || state.Inner == nil || state.Inner.Config.Load() == nil {
		return config.DefaultAvatarTargetFormat
	}
	fmt := state.Inner.Config.Load().Server.AvatarTargetFormat
	if fmt == "" {
		return config.DefaultAvatarTargetFormat
	}
	return fmt
}

func avatarCompressionTiers(state *core.AppState) (uint32, uint32) {
	if state == nil || state.Inner == nil || state.Inner.Config.Load() == nil {
		return config.DefaultAvatarCompressionTierA, config.DefaultAvatarCompressionTierB
	}
	cfg := state.Inner.Config.Load().Server
	tierA := cfg.AvatarCompressionTierA
	if tierA == 0 {
		tierA = config.DefaultAvatarCompressionTierA
	}
	tierB := cfg.AvatarCompressionTierB
	if tierB == 0 {
		tierB = tierA / 2
	}
	return tierA, tierB
}

func avatarSizeLimit(state *core.AppState) int64 {
	if state == nil || state.Inner == nil || state.Inner.Config.Load() == nil {
		return int64(config.DefaultAvatarMaxSizeBytes)
	}
	value := state.Inner.Config.Load().Server.AvatarMaxSizeBytes
	if value < config.MinAvatarMaxSizeBytes || value > config.MaxAvatarMaxSizeBytes || value == 1048576 {
		value = config.DefaultAvatarMaxSizeBytes
	}
	return int64(value)
}

func avatarAPIError(c fiber.Ctx, status int, code string) error {
	c.Set("X-Renop-Error-Code", code)
	return c.Status(status).SendString(code)
}

func avatarValidationError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, errAvatarTooLarge):
		return avatarAPIError(c, fiber.StatusRequestEntityTooLarge, "avatar_too_large")
	case errors.Is(err, errAvatarType):
		return avatarAPIError(c, fiber.StatusBadRequest, "avatar_invalid_type")
	case errors.Is(err, errAvatarDimensions):
		return avatarAPIError(c, fiber.StatusBadRequest, "avatar_dimensions")
	case errors.Is(err, errAvatarTransparent):
		return avatarAPIError(c, fiber.StatusBadRequest, "avatar_transparent")
	default:
		return avatarAPIError(c, fiber.StatusBadRequest, "avatar_unsafe")
	}
}

func avatarProfileResponse(c fiber.Ctx, state *core.AppState, username string) error {
	profile, err := state.GetDB().GetUserProfile(username)
	if err != nil {
		return avatarAPIError(c, fiber.StatusInternalServerError, "avatar_profile_failed")
	}
	response, err := profileResponseWithPrivateDetails(state, profile, true, true, time.Now().UnixMilli())
	if err != nil {
		return avatarAPIError(c, fiber.StatusInternalServerError, "avatar_profile_failed")
	}
	response.AdministratorView = GetUser(c).IsManager()
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, toPBUserProfileDto(response))
}

func persistProfileAvatar(state *core.AppState, username string, avatar *core.UserAvatar) (int, string) {
	quota, err := publicationquota.Reserve(state, username, "", core.PublicationQuotaDelta{
		Files: 1, Bytes: avatar.Size, Publications: 0,
	})
	if err != nil {
		code := publicationquota.ErrorCode(err)
		return fiber.StatusTooManyRequests, code
	}
	defer quota.Release()
	if err := quota.Commit(); err != nil {
		return fiber.StatusServiceUnavailable, "publication_quota_unavailable"
	}
	avatar.UpdatedAt = time.Now().UnixMilli()
	if err := state.GetDB().PutUserAvatar(username, avatar); err != nil {
		return fiber.StatusInternalServerError, "avatar_storage_failed"
	}
	return 0, ""
}

func storeAvatar(c fiber.Ctx, state *core.AppState, username, source string, avatar *core.UserAvatar) error {
	if status, code := persistProfileAvatar(state, username, avatar); status != 0 {
		return avatarAPIError(c, status, code)
	}
	_, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: audit.ActionProfileUpdate,
		Details: "Updated profile avatar from " + source, AuthMethod: authMethod, SessionID: sessionID,
		IP: ip, CreatedAt: avatar.UpdatedAt,
	})
	return avatarProfileResponse(c, state, username)
}

func putOwnAvatar(c fiber.Ctx, state *core.AppState) error {
	user := GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		if httpx.HasUploadBody(c) {
			httpx.RejectUploadEarly(c)
		}
		return avatarAPIError(c, fiber.StatusUnauthorized, "authentication_required")
	}
	limit := avatarSizeLimit(state)
	body, err := httpx.ReadRequestBodyLimited(c, limit)
	if err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) {
			return avatarValidationError(c, errAvatarTooLarge)
		}
		return avatarValidationError(c, errAvatarUnsafe)
	}
	if len(body) == 0 || int64(len(body)) > limit {
		return avatarValidationError(c, errAvatarTooLarge)
	}

	targetFmt := avatarTargetFormat(state)
	tierA, tierB := avatarCompressionTiers(state)
	uploadSize := int64(len(body))

	if uploadSize > int64(tierA) {
		initialAvatar, err := processAvatarFull(body, c.Get(fiber.HeaderContentType), targetFmt, limit)
		if err != nil {
			return avatarValidationError(c, err)
		}
		if err := storeAvatar(c, state, user.Username, "upload", initialAvatar); err != nil {
			return err
		}
		// Background async job to compress down to within tierA (< 2.38M)
		username := user.Username
		declType := c.Get(fiber.HeaderContentType)
		go func() {
			compressed, err := processAvatarFull(body, declType, targetFmt, int64(tierA))
			if err == nil && compressed != nil {
				_ = state.GetDB().PutUserAvatar(username, compressed)
			}
		}()
		return nil
	}

	// <= tierA: synchronous compression down to within tierB (half of tierA, < 1.18M)
	avatar, err := processAvatarFull(body, c.Get(fiber.HeaderContentType), targetFmt, int64(tierB))
	if err != nil {
		return avatarValidationError(c, err)
	}
	return storeAvatar(c, state, user.Username, "upload", avatar)
}

func deleteOwnAvatar(c fiber.Ctx, state *core.AppState) error {
	user := GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return avatarAPIError(c, fiber.StatusUnauthorized, "authentication_required")
	}
	if err := state.GetDB().DeleteUserAvatar(user.Username); err != nil {
		return avatarAPIError(c, fiber.StatusInternalServerError, "avatar_storage_failed")
	}
	_, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: user.Username, Operator: operator, Action: audit.ActionProfileUpdate,
		Details: "Removed profile avatar", AuthMethod: authMethod, SessionID: sessionID,
		IP: ip, CreatedAt: time.Now().UnixMilli(),
	})
	return avatarProfileResponse(c, state, user.Username)
}

func getPublicAvatar(c fiber.Ctx, state *core.AppState) error {
	// Visibility may change while the avatar hash stays the same.
	setPrivateResponseHeaders(c)
	profile, err := state.GetDB().GetUserProfile(c.Params("username"))
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if err != nil {
		return c.SendStatus(fiber.StatusServiceUnavailable)
	}
	if account := state.GetTokenByName(profile.Username); account != nil && account.DeletedAt > 0 {
		return c.SendStatus(fiber.StatusNotFound)
	}
	avatar, err := state.GetDB().GetUserAvatar(c.Params("username"))
	if errors.Is(err, core.ErrUserAvatarNotFound) || errors.Is(err, core.ErrUserProfileNotFound) {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if err != nil {
		return avatarAPIError(c, fiber.StatusInternalServerError, "avatar_storage_failed")
	}
	etag := `"` + avatar.SHA256 + `"`
	c.Set(fiber.HeaderETag, etag)
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderContentType, avatar.ContentType)
	ext := map[string]string{
		"image/webp": ".webp",
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/gif":  ".gif",
		"image/avif": ".avif",
		"image/jxl":  ".jxl",
	}[avatar.ContentType]
	if ext == "" {
		ext = ".webp"
	}
	c.Set(fiber.HeaderContentDisposition, `inline; filename="avatar`+ext+`"`)
	if strings.TrimSpace(c.Get(fiber.HeaderIfNoneMatch)) == etag {
		return c.SendStatus(fiber.StatusNotModified)
	}
	return c.Send(avatar.Data)
}

func fetchGitHubAvatar(ctx context.Context, state *core.AppState, provider githubOAuthProvider,
	githubUserID int64, maxSize int64,
) ([]byte, string, error) {
	if githubUserID <= 0 || strings.TrimSpace(provider.AvatarURL) == "" {
		return nil, "", errors.New("GitHub avatar endpoint is unavailable")
	}
	client, err := oauthHTTPClient(state.Inner.Config.Load())
	if err != nil {
		return nil, "", err
	}
	endpoint := strings.TrimRight(provider.AvatarURL, "/") + "/" + strconv.FormatInt(githubUserID, 10) + "?s=1000&v=4"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("Accept", "image/png,image/jpeg,image/webp")
	request.Header.Set("User-Agent", "RenoP-GitHub-Avatar/1")
	response, err := client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer utils.DiscardHTTPBody(response.Body, response.ContentLength)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, "", fmt.Errorf("GitHub avatar returned HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxSize {
		return nil, "", errAvatarTooLarge
	}
	value, err := utils.ReadAllLimited(response.Body, maxSize)
	if err != nil {
		if errors.Is(err, utils.ErrResponseTooLarge) {
			return nil, "", errAvatarTooLarge
		}
		return nil, "", err
	}
	return value, response.Header.Get(fiber.HeaderContentType), nil
}

func syncGitHubAvatar(c fiber.Ctx, state *core.AppState, provider githubOAuthProvider) error {
	user := GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return avatarAPIError(c, fiber.StatusUnauthorized, "authentication_required")
	}
	identity, err := state.GetDB().GetGitHubIdentity(user.Username)
	if err != nil || identity == nil || identity.GitHubUserID <= 0 {
		return avatarAPIError(c, fiber.StatusConflict, "github_not_linked")
	}
	limit := avatarSizeLimit(state)
	value, contentType, err := fetchGitHubAvatar(c.Context(), state, provider, identity.GitHubUserID, limit)
	if err != nil {
		if errors.Is(err, errAvatarTooLarge) {
			return avatarValidationError(c, err)
		}
		return avatarAPIError(c, fiber.StatusBadGateway, "avatar_download_failed")
	}
	targetFmt := avatarTargetFormat(state)
	tierA, tierB := avatarCompressionTiers(state)
	targetLimit := int64(tierB)
	if int64(len(value)) > int64(tierA) {
		targetLimit = int64(tierA)
	}
	avatar, err := processAvatarFull(value, contentType, targetFmt, targetLimit)
	if err != nil {
		return avatarValidationError(c, err)
	}
	return storeAvatar(c, state, user.Username, "GitHub", avatar)
}

func setupAvatarRoutes(auth fiber.Router, state *core.AppState) {
	auth.Put("/profile/avatar", func(c fiber.Ctx) error { return putOwnAvatar(c, state) })
	auth.Delete("/profile/avatar", func(c fiber.Ctx) error { return deleteOwnAvatar(c, state) })
}
