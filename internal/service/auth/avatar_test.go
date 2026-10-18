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
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/deepteams/webp"
	"github.com/gen2brain/gav1d/avif"
	"github.com/gen2brain/jxl"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xogas/apng"
	"google.golang.org/protobuf/proto"

	"github.com/404Setup/RenoP/pkg/pb"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/service/publicationquota"
	"renop/pkg/testutil"
)

func avatarPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	value := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			value.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 180, A: 255})
		}
	}
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, value))
	return encoded.Bytes()
}

func TestNormalizeAvatarRejectsContainersAndDimensions(t *testing.T) {
	valid := avatarPNG(t, minAvatarDimension, minAvatarDimension)
	avatar, err := normalizeAvatar(valid, "image/png", int64(config.DefaultAvatarMaxSizeBytes))
	require.NoError(t, err)
	require.Equal(t, "image/webp", avatar.ContentType)
	require.NotContains(t, string(avatar.Data), "PK\x03\x04")
	decodedWebp, err := webp.Decode(bytes.NewReader(avatar.Data))
	require.NoError(t, err)
	require.Equal(t, minAvatarDimension, decodedWebp.Bounds().Dx())
	require.Equal(t, minAvatarDimension, decodedWebp.Bounds().Dy())

	// Reject trailing garbage
	_, err = normalizeAvatar(append(append([]byte(nil), valid...), []byte("PK\x03\x04archive")...),
		"image/png", int64(config.DefaultAvatarMaxSizeBytes))
	require.ErrorIs(t, err, errAvatarUnsafe)

	// Reject mismatched declared format
	_, err = normalizeAvatar(valid, "image/jpeg", int64(config.DefaultAvatarMaxSizeBytes))
	require.ErrorIs(t, err, errAvatarType)

	// Non-square avatars are now supported
	nonSquare, err := normalizeAvatar(avatarPNG(t, 256, 300), "image/png", int64(config.DefaultAvatarMaxSizeBytes))
	require.NoError(t, err)
	require.Equal(t, "image/webp", nonSquare.ContentType)

	// Oversized avatars (> 1024x1024) are downscaled
	oversized, err := normalizeAvatar(avatarPNG(t, 1200, 800), "image/png", int64(config.DefaultAvatarMaxSizeBytes))
	require.NoError(t, err)
	decOversized, err := webp.Decode(bytes.NewReader(oversized.Data))
	require.NoError(t, err)
	require.LessOrEqual(t, decOversized.Bounds().Dx(), 1024)
	require.LessOrEqual(t, decOversized.Bounds().Dy(), 1024)

	// Reject invalid/corrupted gif
	_, err = normalizeAvatar([]byte("GIF89a"), "image/gif", int64(config.DefaultAvatarMaxSizeBytes))
	require.ErrorIs(t, err, errAvatarUnsafe)

	// Valid JPEG converts to WebP
	jpegImage := image.NewRGBA(image.Rect(0, 0, minAvatarDimension, minAvatarDimension))
	var jpegBytes bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpegBytes, jpegImage, &jpeg.Options{Quality: 85}))
	jpegAvatar, err := normalizeAvatar(jpegBytes.Bytes(), "image/jpeg", int64(config.DefaultAvatarMaxSizeBytes))
	require.NoError(t, err)
	require.Equal(t, "image/webp", jpegAvatar.ContentType)

	// Valid WebP is preserved
	webpBytes, err := os.ReadFile(filepath.Join("testdata", "avatar.webp"))
	require.NoError(t, err)
	webpAvatar, err := normalizeAvatar(webpBytes, "image/webp", int64(config.DefaultAvatarMaxSizeBytes))
	require.NoError(t, err)
	require.Equal(t, "image/webp", webpAvatar.ContentType)

	// Valid animated GIF converts to WebP
	var gifBytes bytes.Buffer
	g := &gif.GIF{
		Image: []*image.Paletted{
			image.NewPaletted(image.Rect(0, 0, 256, 256), color.Palette{color.White, color.Black}),
			image.NewPaletted(image.Rect(0, 0, 256, 256), color.Palette{color.White, color.Black}),
		},
		Delay:     []int{10, 10},
		LoopCount: 0,
	}
	require.NoError(t, gif.EncodeAll(&gifBytes, g))
	gifAvatar, err := normalizeAvatar(gifBytes.Bytes(), "image/gif", int64(config.DefaultAvatarMaxSizeBytes))
	require.NoError(t, err)
	require.Equal(t, "image/webp", gifAvatar.ContentType)

	// Reject dimension < 256
	smallPng := avatarPNG(t, 200, 200)
	_, err = normalizeAvatar(smallPng, "image/png", int64(config.DefaultAvatarMaxSizeBytes))
	require.ErrorIs(t, err, errAvatarDimensions)

	// Reject transparent avatar
	transparentImg := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := range 256 {
		for x := range 256 {
			transparentImg.SetNRGBA(x, y, color.NRGBA{R: 100, G: 100, B: 100, A: 200})
		}
	}
	var transBuf bytes.Buffer
	require.NoError(t, png.Encode(&transBuf, transparentImg))
	_, err = normalizeAvatar(transBuf.Bytes(), "image/png", int64(config.DefaultAvatarMaxSizeBytes))
	require.ErrorIs(t, err, errAvatarTransparent)
}

func TestAvatarUploadQuotaServingAndManualGitHubSync(t *testing.T) {
	db, err := database.InitDB(config.DatabaseConfig{
		Driver: "sqlite", Dsn: filepath.Join(testutil.TempDir(t), "avatar-routes.db"),
		MaxOpenConns: 1, MaxIdleConns: 1,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	require.NoError(t, db.SaveToken(&core.AccessToken{
		Name: "alice", CreatedAt: time.Now().UTC().Format(time.RFC3339), Permissions: []string{"base"},
	}))
	profile, err := db.GetUserProfile("alice")
	require.NoError(t, err)
	require.NoError(t, db.StoreGitHubIdentity(profile.UserID, 42, "alice-gh", []core.GitHubPrincipal{{
		Type: core.GitHubPrincipalUser, GitHubID: 42, Login: "alice-gh", AuthorizedAt: time.Now().UnixMilli(),
	}}, time.Now().UnixMilli()))

	var githubRequests atomic.Int32
	githubAvatar := avatarPNG(t, 256, 256)
	githubServer := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		githubRequests.Add(1)
		assert.Equal(t, "/42", request.URL.Path)
		response.Header().Set("Content-Type", "image/png")
		_, _ = response.Write(githubAvatar)
	}))
	t.Cleanup(githubServer.Close)

	state := core.NewAppState()
	state.Inner.DB = db
	state.Inner.Config.Store(config.DefaultConfig())
	app := fiber.New(fiber.Config{StreamRequestBody: true})
	app.Use(func(c fiber.Ctx) error {
		c.Locals("user", &config.User{Username: "alice", Roles: []string{"base"}})
		return c.Next()
	})
	app.Get("/users/:username/avatar", func(c fiber.Ctx) error { return getPublicAvatar(c, state) })
	auth := app.Group("/auth")
	setupAvatarRoutes(auth, state)
	setupGitHubRoutesWithProvider(auth, state, nil, githubOAuthProvider{
		AuthorizeURL: githubServer.URL, TokenURL: githubServer.URL, APIURL: githubServer.URL,
		AvatarURL: githubServer.URL,
	})

	upload := avatarPNG(t, 300, 300)
	request := httptest.NewRequest(http.MethodPut, "/auth/profile/avatar", bytes.NewReader(upload))
	request.Header.Set("Content-Type", "image/png")
	response, err := app.Test(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	var uploadedProfile pb.UserProfileDto
	require.NoError(t, proto.Unmarshal(body, &uploadedProfile))
	assert.Contains(t, uploadedProfile.AvatarUrl, "/api/users/alice/avatar?v=")
	assert.EqualValues(t, config.DefaultAvatarMaxSizeBytes, uploadedProfile.AvatarMaxSizeBytes)
	require.NoError(t, response.Body.Close())
	status, err := publicationquota.Status(state, core.PublicationQuotaSubject{
		OwnerType: core.PublicationQuotaOwnerUser, OwnerKey: "alice",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 1, status.FilesUsed)
	assert.Zero(t, status.PublicationsUsed)

	avatar, err := db.GetUserAvatar("alice")
	require.NoError(t, err)
	assert.EqualValues(t, avatar.Size, status.BytesUsed)
	getRequest := httptest.NewRequest(http.MethodGet, "/users/alice/avatar?v="+avatar.SHA256, nil)
	getResponse, err := app.Test(getRequest)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, getResponse.StatusCode)
	assert.Equal(t, "image/webp", getResponse.Header.Get("Content-Type"))
	assert.Equal(t, "nosniff", getResponse.Header.Get("X-Content-Type-Options"))
	assert.Equal(t, "no-store", getResponse.Header.Get("Cache-Control"), "profile privacy changes must take effect even when the avatar hash is unchanged")
	require.NoError(t, getResponse.Body.Close())

	unsafeRequest := httptest.NewRequest(http.MethodPut, "/auth/profile/avatar",
		bytes.NewReader(append(upload, []byte("PK\x03\x04archive")...)))
	unsafeRequest.Header.Set("Content-Type", "image/png")
	unsafeResponse, err := app.Test(unsafeRequest)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, unsafeResponse.StatusCode)
	assert.Equal(t, "avatar_unsafe", unsafeResponse.Header.Get("X-Renop-Error-Code"))
	require.NoError(t, unsafeResponse.Body.Close())

	syncResponse, err := app.Test(httptest.NewRequest(http.MethodPost, "/auth/profile/avatar/github", nil), fiber.TestConfig{Timeout: 10 * time.Second})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, syncResponse.StatusCode)
	require.NoError(t, syncResponse.Body.Close())
	assert.EqualValues(t, 1, githubRequests.Load())
	status, err = publicationquota.Status(state, core.PublicationQuotaSubject{
		OwnerType: core.PublicationQuotaOwnerUser, OwnerKey: "alice",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 2, status.FilesUsed)
	assert.Zero(t, status.PublicationsUsed)

	deleteResponse, err := app.Test(httptest.NewRequest(http.MethodDelete, "/auth/profile/avatar", nil))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, deleteResponse.StatusCode)
	require.NoError(t, deleteResponse.Body.Close())
	_, err = db.GetUserAvatar("alice")
	require.ErrorIs(t, err, core.ErrUserAvatarNotFound)

	request = httptest.NewRequest(http.MethodPut, "/auth/profile/avatar", strings.NewReader("not an image"))
	request.Header.Set("Content-Type", "image/png")
	response, err = app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, response.StatusCode)
	require.NoError(t, response.Body.Close())
}

func opaqueImage(width, height int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 120
		img.Pix[i+1] = 150
		img.Pix[i+2] = 200
		img.Pix[i+3] = 255
	}
	return img
}

func TestAvatarFormatConversionAndCompressionTiers(t *testing.T) {
	// 1. APNG -> WebP
	ap := &apng.APNG{
		Width: 256, Height: 256,
		LoopCount: 0,
		Frames: []apng.Frame{
			{Image: opaqueImage(256, 256), DelayNum: 10, DelayDen: 100},
			{Image: opaqueImage(256, 256), DelayNum: 10, DelayDen: 100},
		},
	}
	var apngBuf bytes.Buffer
	require.NoError(t, apng.Encode(ap, &apngBuf))
	apngAvatar, err := processAvatarFull(apngBuf.Bytes(), "image/apng", "webp", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/webp", apngAvatar.ContentType)

	// 2. AVIF -> WebP
	var avifBuf bytes.Buffer
	img := opaqueImage(256, 256)
	require.NoError(t, avif.Encode(&avifBuf, img, avif.EncodeOptions{Quality: 50}))
	avifAvatar, err := processAvatarFull(avifBuf.Bytes(), "image/avif", "webp", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/webp", avifAvatar.ContentType)

	// 3. JXL -> WebP
	var jxlBuf bytes.Buffer
	require.NoError(t, jxl.Encode(&jxlBuf, img, jxl.EncodeOptions{Quality: 50}))
	jxlAvatar, err := processAvatarFull(jxlBuf.Bytes(), "image/jxl", "webp", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/webp", jxlAvatar.ContentType)

	// 4. Target format switched to AVIF, JXL, APNG
	toAvif, err := processAvatarFull(avifBuf.Bytes(), "image/avif", "avif", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/avif", toAvif.ContentType)

	toJxl, err := processAvatarFull(avifBuf.Bytes(), "image/avif", "jxl", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/jxl", toJxl.ContentType)

	toApng, err := processAvatarFull(avifBuf.Bytes(), "image/avif", "apng", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/png", toApng.ContentType)

	// 5. WebP bypass when within limits
	var webpBuf bytes.Buffer
	require.NoError(t, webp.Encode(&webpBuf, img, &webp.Options{Quality: 80}))
	origWebpBytes := webpBuf.Bytes()
	bypassed, err := processAvatarFull(origWebpBytes, "image/webp", "webp", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/webp", bypassed.ContentType)
	require.Equal(t, origWebpBytes, bypassed.Data)

	// 6. WebP re-compressed when exceeding dimensions (> 1024)
	bigImg := opaqueImage(1200, 1200)
	var bigWebpBuf bytes.Buffer
	require.NoError(t, webp.Encode(&bigWebpBuf, bigImg, &webp.Options{Quality: 80}))
	recompressed, err := processAvatarFull(bigWebpBuf.Bytes(), "image/webp", "webp", 1247805)
	require.NoError(t, err)
	require.Equal(t, "image/webp", recompressed.ContentType)
	decBig, err := webp.Decode(bytes.NewReader(recompressed.Data))
	require.NoError(t, err)
	require.LessOrEqual(t, decBig.Bounds().Dx(), 1024)
	require.LessOrEqual(t, decBig.Bounds().Dy(), 1024)
}
