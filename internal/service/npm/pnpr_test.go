/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package npm

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"renop/pkg/hex"
	"strings"
	"testing"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/service/gpg"
)

func npmTestRawTar(t *testing.T, packageName, version string) ([]byte, string, string) {
	t.Helper()
	manifest, err := json.MarshalOf(map[string]any{
		"name": packageName, "version": version, "description": "pnpr test package",
	})
	require.NoError(t, err)
	var buffer bytes.Buffer
	tw := tar.NewWriter(&buffer)
	require.NoError(t, tw.WriteHeader(&tar.Header{
		Name: "package/package.json", Mode: 0o644, Size: int64(len(manifest)), Typeflag: tar.TypeReg,
	}))
	_, err = tw.Write(manifest)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	raw := buffer.Bytes()
	sum1 := sha1.Sum(raw)
	sum512 := sha512.Sum512(raw)
	return raw, hex.EncodeToString(sum1[:]), "sha512-" + base64.StdEncoding.EncodeToString(sum512[:])
}

func compressZstdForTest(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc, err := zstd.NewWriter(&buf, zstd.WithWindowSize(4<<20))
	require.NoError(t, err)
	_, err = enc.Write(raw)
	require.NoError(t, err)
	require.NoError(t, enc.Close())
	return buf.Bytes()
}

func registerTestGPGSigner(t *testing.T, db *database.DB, username string) *openpgp.Entity {
	t.Helper()
	entity, err := openpgp.NewEntity("NPM Test Signer", "", username+"@example.test", &packet.Config{
		Algorithm:   packet.PubKeyAlgoEdDSA,
		DefaultHash: crypto.SHA256,
	})
	require.NoError(t, err)
	var pubBuf bytes.Buffer
	require.NoError(t, entity.Serialize(&pubBuf))
	fingerprint := strings.ToUpper(hex.EncodeToString(entity.PrimaryKey.Fingerprint))
	keyID := strings.ToUpper(fmt.Sprintf("%016X", entity.PrimaryKey.KeyId))
	require.NoError(t, db.RegisterUserGPGKey(username, keyID, &core.GPGPublicKey{
		Fingerprint:     fingerprint,
		KeyID:           keyID,
		PrimaryIdentity: username + "@example.test",
		PublicKey:       pubBuf.Bytes(),
		KeyCreatedAt:    time.Now().UnixMilli(),
		FetchedAt:       time.Now().UnixMilli(),
	}, nil))
	return entity
}

func TestIsSupportedPNPRClientDetection(t *testing.T) {
	// Real pnpm User-Agent embeds "npm/?" and "node/v..."; pnpm version check must precede JS manager fallback.
	assert.True(t, isSupportedPNPRClient("pnpm/12.15.0 npm/? node/v22.0.0 linux x64", "gzip, deflate, br, zstd"))
	assert.True(t, isSupportedPNPRClient("pnpm/13.0.1-beta.2 npm/? node/v22.0.0", "zstd;q=0.9, gzip"))
	assert.False(t, isSupportedPNPRClient("pnpm/12.14.9 npm/? node/v22.0.0", "gzip, zstd"))
	assert.False(t, isSupportedPNPRClient("pnpm/12.15.0", "gzip, deflate"))
	assert.False(t, isSupportedPNPRClient("pnpm/12.15.0", "zstd;q=0, gzip"))

	// Other JS package managers force fallback to standard npm tarball even with zstd.
	for _, ua := range []string{
		"npm/10.9.0 node/v22.0.0 linux x64",
		"cnpm/9.4.0 npminstall/7.0.0",
		"yarn/1.22.22 npm/? node/v20.0.0",
		"berry/4.1.0",
		"Bun/1.2.0",
		"Deno/2.1.0",
		"vlt/1.0.0",
	} {
		assert.Falsef(t, isSupportedPNPRClient(ua, "gzip, zstd"), "expected fallback for UA %q", ua)
	}

	// Non-JS User-Agent does not force fallback to npm when zstd is accepted and server has generated pnpr.
	assert.True(t, isSupportedPNPRClient("curl/8.7.1", "gzip, zstd"))
	assert.True(t, isSupportedPNPRClient("CustomAgent/1.0", "zstd"))
	assert.False(t, isSupportedPNPRClient("curl/8.7.1", "gzip, br"))
}

func TestPNPRBackgroundGenerationPackumentAndDownload(t *testing.T) {
	app, state, store := setupNPMTestApp(t)
	cfg := state.Inner.Config.Load()
	cfg.Maven.Repositories["npm"].PNPREnabled = true

	// Publish standard .tgz package.
	tarball := npmTestTarball(t, "demo", "1.0.0")
	doc := map[string]any{
		"_id": "demo", "name": "demo", "dist-tags": map[string]string{"latest": "1.0.0"},
		"versions": map[string]any{"1.0.0": map[string]any{"name": "demo", "version": "1.0.0"}},
		"_attachments": map[string]any{"demo-1.0.0.tgz": map[string]any{
			"content_type": "application/octet-stream", "length": len(tarball),
			"data": base64.StdEncoding.EncodeToString(tarball),
		}},
	}
	body, err := json.MarshalOf(doc)
	require.NoError(t, err)
	putReq := httptest.NewRequest(http.MethodPut, "http://registry.example/npm/demo", bytes.NewReader(body))
	putReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	putResp, err := app.Test(putReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, putResp.StatusCode)
	require.NoError(t, putResp.Body.Close())

	// Wait for background generation to finish (or trigger synchronously via GenerateMissingPNPR).
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		details, detailsErr := state.GetDB().GetNPMPackageDetails("npm", "demo", "alice")
		require.NoError(t, detailsErr)
		if len(details.Versions) == 1 && details.Versions[0].PNPRReady {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	GenerateMissingPNPR(context.Background(), state, store)

	details, err := state.GetDB().GetNPMPackageDetails("npm", "demo", "alice")
	require.NoError(t, err)
	require.Len(t, details.Versions, 1)
	ver := details.Versions[0]
	require.True(t, ver.PNPRReady)
	require.NotEmpty(t, ver.TarIntegrity)
	require.NotEqual(t, ver.Integrity, ver.TarIntegrity)

	// pnpm >= 12.15.0 with Accept-Encoding: zstd gets rewritten .tar URL & uncompressed .tar integrity.
	pnpmReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/demo", nil)
	pnpmReq.Header.Set(fiber.HeaderUserAgent, "pnpm/12.15.0 npm/? node/v22.0.0 linux x64")
	pnpmReq.Header.Set(fiber.HeaderAcceptEncoding, "gzip, zstd")
	pnpmResp, err := app.Test(pnpmReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, pnpmResp.StatusCode)
	vary := pnpmResp.Header.Get(fiber.HeaderVary)
	assert.Contains(t, vary, fiber.HeaderUserAgent)
	assert.Contains(t, vary, fiber.HeaderAcceptEncoding)
	pnpmETag := pnpmResp.Header.Get(fiber.HeaderETag)

	var pnpmDoc struct {
		Versions map[string]struct {
			Dist map[string]any `json:"dist"`
		} `json:"versions"`
	}
	require.NoError(t, json.NewDecoder(pnpmResp.Body).Decode(&pnpmDoc))
	require.NoError(t, pnpmResp.Body.Close())
	assert.Equal(t, "http://registry.example/npm/demo/-/demo-1.0.0.tar", pnpmDoc.Versions["1.0.0"].Dist["tarball"])
	assert.Equal(t, ver.TarIntegrity, pnpmDoc.Versions["1.0.0"].Dist["integrity"])

	// npm client falls back to .tgz and gets a different ETag.
	npmReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/demo", nil)
	npmReq.Header.Set(fiber.HeaderUserAgent, "npm/10.9.0 node/v22.0.0")
	npmReq.Header.Set(fiber.HeaderAcceptEncoding, "gzip, zstd")
	npmResp, err := app.Test(npmReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, npmResp.StatusCode)
	npmETag := npmResp.Header.Get(fiber.HeaderETag)
	assert.NotEqual(t, pnpmETag, npmETag)

	var npmDoc struct {
		Versions map[string]struct {
			Dist map[string]any `json:"dist"`
		} `json:"versions"`
	}
	require.NoError(t, json.NewDecoder(npmResp.Body).Decode(&npmDoc))
	require.NoError(t, npmResp.Body.Close())
	assert.Equal(t, "http://registry.example/npm/demo/-/demo-1.0.0.tgz", npmDoc.Versions["1.0.0"].Dist["tarball"])
	assert.Equal(t, ver.Integrity, npmDoc.Versions["1.0.0"].Dist["integrity"])

	// Fetching .tar with Accept-Encoding: zstd serves Content-Type: application/x-tar & Content-Encoding: zstd.
	tarReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/demo/-/demo-1.0.0.tar", nil)
	tarReq.Header.Set(fiber.HeaderAcceptEncoding, "zstd")
	tarResp, err := app.Test(tarReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, tarResp.StatusCode)
	assert.Equal(t, pnprContentTypeTar, tarResp.Header.Get(fiber.HeaderContentType))
	assert.Equal(t, "zstd", tarResp.Header.Get(fiber.HeaderContentEncoding))
	compressedBody, err := io.ReadAll(tarResp.Body)
	require.NoError(t, tarResp.Body.Close())
	require.NoError(t, err)

	dec, err := zstd.NewReader(bytes.NewReader(compressedBody))
	require.NoError(t, err)
	rawTar, err := io.ReadAll(dec)
	dec.Close()
	require.NoError(t, err)
	sum512 := sha512.Sum512(rawTar)
	assert.Equal(t, ver.TarIntegrity, "sha512-"+base64.StdEncoding.EncodeToString(sum512[:]))

	// Fetching .tar without Accept-Encoding: zstd transparently decompresses to raw tar.
	plainTarReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/demo/-/demo-1.0.0.tar", nil)
	plainTarResp, err := app.Test(plainTarReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, plainTarResp.StatusCode)
	assert.Equal(t, pnprContentTypeTar, plainTarResp.Header.Get(fiber.HeaderContentType))
	assert.Empty(t, plainTarResp.Header.Get(fiber.HeaderContentEncoding))
	plainTarBody, err := io.ReadAll(plainTarResp.Body)
	require.NoError(t, plainTarResp.Body.Close())
	require.NoError(t, err)
	assert.Equal(t, rawTar, plainTarBody)

	// Direct access to internal .tar.zst storage path is blocked.
	rawZstReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/demo/-/demo-1.0.0.tar.zst", nil)
	rawZstResp, err := app.Test(rawZstReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rawZstResp.StatusCode)
	require.NoError(t, rawZstResp.Body.Close())

	// Locking blocks both .tgz and .tar downloads simultaneously.
	require.NoError(t, state.GetDB().SetResourceLock(&core.ResourceLock{
		Format: config.RepositoryFormatNPM, Repository: "npm", Name: "demo", Version: "1.0.0",
		Source: core.ResourceLockSystem, Mode: core.ResourceLockRead, Reason: "hold", LockedAt: time.Now().UnixMilli(),
	}, "", ""))
	for _, dlPath := range []string{"/npm/demo/-/demo-1.0.0.tgz", "/npm/demo/-/demo-1.0.0.tar"} {
		lockedReq := httptest.NewRequest(http.MethodGet, "http://registry.example"+dlPath, nil)
		lockedReq.Header.Set(fiber.HeaderAcceptEncoding, "zstd")
		lockedResp, reqErr := app.Test(lockedReq)
		require.NoError(t, reqErr)
		assert.Equal(t, http.StatusNotFound, lockedResp.StatusCode)
		require.NoError(t, lockedResp.Body.Close())
	}
	require.NoError(t, state.GetDB().DeleteResourceLock(npmLockTarget("npm", "demo", "1.0.0"), core.ResourceLockSystem, "", ""))

	// Unpublishing / deleting removes both .tgz and .tar.zst artifacts simultaneously.
	tgzStorage := filepath.Join(cfg.StoragePath, "npm", filepath.FromSlash(canonicalTarballPath("demo", "1.0.0")))
	zstStorage := filepath.Join(cfg.StoragePath, "npm", filepath.FromSlash(pnprStoragePath("demo", "1.0.0")))
	existsTgz, err := store.Exists(tgzStorage)
	require.NoError(t, err)
	existsZst, err := store.Exists(zstStorage)
	require.NoError(t, err)
	assert.True(t, existsTgz)
	assert.True(t, existsZst)

	delResp, err := app.Test(httptest.NewRequest(http.MethodDelete,
		"/api/npm/repositories/npm/versions?package=demo&version=1.0.0", nil))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, delResp.StatusCode)
	require.NoError(t, delResp.Body.Close())

	existsTgz, err = store.Exists(tgzStorage)
	require.NoError(t, err)
	existsZst, err = store.Exists(zstStorage)
	require.NoError(t, err)
	assert.False(t, existsTgz)
	assert.False(t, existsZst)
}

func TestPNPRMirrorUpstreamPNPRSynthesizesStandardNPMTarball(t *testing.T) {
	config.ClearRepoCacheConfigs()
	t.Cleanup(config.ClearRepoCacheConfigs)

	rawTar, tarShasum, tarIntegrity := npmTestRawTar(t, "pnpr-pkg", "2.0.0")
	zstBytes := compressZstdForTest(t, rawTar)

	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/pnpr-pkg":
			writer.Header().Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			_, _ = writer.Write([]byte(fmt.Sprintf(`{
				"name":"pnpr-pkg",
				"dist-tags":{"latest":"2.0.0"},
				"versions":{"2.0.0":{"name":"pnpr-pkg","version":"2.0.0","dist":{
					"tarball":"http://%s/pnpr-pkg/-/pnpr-pkg-2.0.0.tar",
					"shasum":%q,
					"integrity":%q,
					"size":%d
				}}}
			}`, request.Host, tarShasum, tarIntegrity, len(rawTar))))
		case "/pnpr-pkg/-/pnpr-pkg-2.0.0.tar":
			writer.Header().Set(fiber.HeaderContentType, pnprContentTypeTar)
			writer.Header().Set(fiber.HeaderContentEncoding, "zstd")
			_, _ = writer.Write(zstBytes)
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(upstream.Close)

	app, state, store := setupNPMTestApp(t)
	cfg := state.Inner.Config.Load()
	cfg.Maven.Repositories["npm"].PNPREnabled = true
	cfg.Maven.Repositories["npm"].Mirrors = []config.Mirror{{
		Name: "upstream-pnpr", URL: upstream.URL, Persist: true, TimeoutSecs: 5,
	}}

	// pnpm client gets .tar URL from packument and fetches zstd tar.
	pnpmReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/pnpr-pkg", nil)
	pnpmReq.Header.Set(fiber.HeaderUserAgent, "pnpm/12.15.0 npm/? node/v22.0.0")
	pnpmReq.Header.Set(fiber.HeaderAcceptEncoding, "gzip, zstd")
	pnpmResp, err := app.Test(pnpmReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, pnpmResp.StatusCode)
	var pnpmMeta struct {
		Versions map[string]struct {
			Dist map[string]any `json:"dist"`
		} `json:"versions"`
	}
	require.NoError(t, json.NewDecoder(pnpmResp.Body).Decode(&pnpmMeta))
	require.NoError(t, pnpmResp.Body.Close())
	assert.Equal(t, "http://registry.example/npm/pnpr-pkg/-/pnpr-pkg-2.0.0.tar", pnpmMeta.Versions["2.0.0"].Dist["tarball"])
	assert.Equal(t, tarIntegrity, pnpmMeta.Versions["2.0.0"].Dist["integrity"])

	// Standard npm client requests .tgz when upstream has ONLY .tar -> proxy fetches pnpr & synthesizes .tgz silently.
	tgzReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/pnpr-pkg/-/pnpr-pkg-2.0.0.tgz", nil)
	tgzResp, err := app.Test(tgzReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, tgzResp.StatusCode)
	tgzBytes, err := io.ReadAll(tgzResp.Body)
	require.NoError(t, tgzResp.Body.Close())
	require.NoError(t, err)

	gzReader, err := gzip.NewReader(bytes.NewReader(tgzBytes))
	require.NoError(t, err)
	unpackedTar, err := io.ReadAll(gzReader)
	require.NoError(t, gzReader.Close())
	require.NoError(t, err)
	assert.Equal(t, rawTar, unpackedTar)

	// Cached pnpr .tar.zst should also exist now.
	zstPath := filepath.Join(cfg.StoragePath, "npm", filepath.FromSlash(pnprStoragePath("pnpr-pkg", "2.0.0")))
	exists, err := store.Exists(zstPath)
	require.NoError(t, err)
	assert.True(t, exists)

	// Standard npm client packument now has synthesized .tgz integrity & .tgz URL.
	npmReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/pnpr-pkg", nil)
	npmReq.Header.Set(fiber.HeaderUserAgent, "npm/10.9.0")
	npmResp, err := app.Test(npmReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, npmResp.StatusCode)
	var npmMeta struct {
		Versions map[string]struct {
			Dist map[string]any `json:"dist"`
		} `json:"versions"`
	}
	require.NoError(t, json.NewDecoder(npmResp.Body).Decode(&npmMeta))
	require.NoError(t, npmResp.Body.Close())
	tgzSum512 := sha512.Sum512(tgzBytes)
	expectedTgzIntegrity := "sha512-" + base64.StdEncoding.EncodeToString(tgzSum512[:])
	assert.Equal(t, "http://registry.example/npm/pnpr-pkg/-/pnpr-pkg-2.0.0.tgz", npmMeta.Versions["2.0.0"].Dist["tarball"])
	assert.Equal(t, expectedTgzIntegrity, npmMeta.Versions["2.0.0"].Dist["integrity"])
}

func TestNPMForceSignatureAndSignedPackagePNPRProtection(t *testing.T) {
	app, state, store := setupNPMTestApp(t)
	cfg := state.Inner.Config.Load()
	cfg.Maven.Repositories["npm"].PNPREnabled = true
	cfg.Maven.Repositories["npm"].RequireSignature = true

	signer := registerTestGPGSigner(t, state.GetDB().(*database.DB), "alice")

	// 1. Unsigned upload must be rejected in RequireSignature mode.
	unsignedTgz := npmTestTarball(t, "demo", "1.0.0")
	unsignedDoc, err := json.MarshalOf(map[string]any{
		"_id": "demo", "name": "demo", "dist-tags": map[string]string{"latest": "1.0.0"},
		"versions": map[string]any{"1.0.0": map[string]any{"name": "demo", "version": "1.0.0"}},
		"_attachments": map[string]any{"demo-1.0.0.tgz": map[string]any{
			"content_type": "application/octet-stream", "length": len(unsignedTgz),
			"data": base64.StdEncoding.EncodeToString(unsignedTgz),
		}},
	})
	require.NoError(t, err)
	rejectReq := httptest.NewRequest(http.MethodPut, "http://registry.example/npm/demo", bytes.NewReader(unsignedDoc))
	rejectReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	rejectResp, err := app.Test(rejectReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, rejectResp.StatusCode)
	require.NoError(t, rejectResp.Body.Close())

	// 2. Signed upload via detached .tgz.asc succeeds, preserves signature, and skips silent pnpr conversion.
	var armoredSig bytes.Buffer
	require.NoError(t, openpgp.ArmoredDetachSign(&armoredSig, signer, bytes.NewReader(unsignedTgz),
		&packet.Config{DefaultHash: crypto.SHA256}))
	signedDoc, err := json.MarshalOf(map[string]any{
		"_id": "demo", "name": "demo", "dist-tags": map[string]string{"latest": "1.0.0"},
		"versions": map[string]any{"1.0.0": map[string]any{"name": "demo", "version": "1.0.0"}},
		"_attachments": map[string]any{
			"demo-1.0.0.tgz": map[string]any{
				"content_type": "application/octet-stream", "length": len(unsignedTgz),
				"data": base64.StdEncoding.EncodeToString(unsignedTgz),
			},
			"demo-1.0.0.tgz.asc": map[string]any{
				"content_type": "application/pgp-signature", "length": armoredSig.Len(),
				"data": base64.StdEncoding.EncodeToString(armoredSig.Bytes()),
			},
		},
	})
	require.NoError(t, err)
	acceptReq := httptest.NewRequest(http.MethodPut, "http://registry.example/npm/demo", bytes.NewReader(signedDoc))
	acceptReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	acceptResp, err := app.Test(acceptReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, acceptResp.StatusCode)
	require.NoError(t, acceptResp.Body.Close())

	GenerateMissingPNPR(context.Background(), state, store)
	details, err := state.GetDB().GetNPMPackageDetails("npm", "demo", "alice")
	require.NoError(t, err)
	require.Len(t, details.Versions, 1)
	assert.True(t, details.Versions[0].Signed)
	assert.False(t, details.Versions[0].PNPRReady)

	// .asc companion file & GPGSignature DB record must exist.
	tgzStorage := filepath.Join(cfg.StoragePath, "npm", filepath.FromSlash(canonicalTarballPath("demo", "1.0.0")))
	hasASC, err := store.Exists(tgzStorage + ".asc")
	require.NoError(t, err)
	assert.True(t, hasASC)
	gpgSig, err := state.GetDB().GetGPGSignature(gpg.ArtifactKey("npm", canonicalTarballPath("demo", "1.0.0")))
	require.NoError(t, err)
	require.NotNil(t, gpgSig)

	// Even pnpm >= 12.15.0 + zstd MUST receive the original .tgz for signed versions (never mutating signed hashes).
	pnpmReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/demo", nil)
	pnpmReq.Header.Set(fiber.HeaderUserAgent, "pnpm/12.15.0 npm/? node/v22.0.0")
	pnpmReq.Header.Set(fiber.HeaderAcceptEncoding, "gzip, zstd")
	pnpmResp, err := app.Test(pnpmReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, pnpmResp.StatusCode)
	var meta struct {
		Versions map[string]struct {
			Dist map[string]any `json:"dist"`
		} `json:"versions"`
	}
	require.NoError(t, json.NewDecoder(pnpmResp.Body).Decode(&meta))
	require.NoError(t, pnpmResp.Body.Close())
	assert.Equal(t, "http://registry.example/npm/demo/-/demo-1.0.0.tgz", meta.Versions["1.0.0"].Dist["tarball"])
	assert.Equal(t, details.Versions[0].Integrity, meta.Versions["1.0.0"].Dist["integrity"])

	// 3. Publish via dist.npm-signature also succeeds.
	tgz101 := npmTestTarball(t, "demo", "1.0.1")
	sum512 := sha512.Sum512(tgz101)
	tgzIntegrity := "sha512-" + base64.StdEncoding.EncodeToString(sum512[:])
	payload := "demo@1.0.1:" + tgzIntegrity
	var npmSigBuf bytes.Buffer
	require.NoError(t, openpgp.ArmoredDetachSign(&npmSigBuf, signer, strings.NewReader(payload),
		&packet.Config{DefaultHash: crypto.SHA256}))
	npmSigDoc, err := json.MarshalOf(map[string]any{
		"_id": "demo", "name": "demo", "dist-tags": map[string]string{"latest": "1.0.1"},
		"versions": map[string]any{"1.0.1": map[string]any{
			"name": "demo", "version": "1.0.1",
			"dist": map[string]any{"npm-signature": npmSigBuf.String()},
		}},
		"_attachments": map[string]any{"demo-1.0.1.tgz": map[string]any{
			"content_type": "application/octet-stream", "length": len(tgz101),
			"data": base64.StdEncoding.EncodeToString(tgz101),
		}},
	})
	require.NoError(t, err)
	npmSigReq := httptest.NewRequest(http.MethodPut, "http://registry.example/npm/demo", bytes.NewReader(npmSigDoc))
	npmSigReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	npmSigResp, err := app.Test(npmSigReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, npmSigResp.StatusCode)
	require.NoError(t, npmSigResp.Body.Close())

	// 4. Mirror ECDSA dist.signatures verification & filtering under RequireSignature mode.
	config.ClearRepoCacheConfigs()
	t.Cleanup(config.ClearRepoCacheConfigs)
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	pubDER, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	require.NoError(t, err)
	const signedIntegrity = "sha512-signedmirror=="
	signedDigest := sha256.Sum256([]byte("mirrored-sec@1.0.0:" + signedIntegrity))
	sigASN1, err := ecdsa.SignASN1(rand.Reader, privKey, signedDigest[:])
	require.NoError(t, err)

	mirrorServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		switch request.URL.Path {
		case "/-/npm/v1/keys":
			_, _ = writer.Write([]byte(fmt.Sprintf(`{"keys":[{"keyid":"test-ecdsa-key","key":%q}]}`,
				base64.StdEncoding.EncodeToString(pubDER))))
		case "/mirrored-sec":
			_, _ = writer.Write([]byte(fmt.Sprintf(`{
				"name":"mirrored-sec",
				"dist-tags":{"latest":"1.0.0"},
				"versions":{
					"1.0.0":{"name":"mirrored-sec","version":"1.0.0","dist":{
						"tarball":"http://%s/mirrored-sec/-/mirrored-sec-1.0.0.tgz",
						"integrity":%q,
						"signatures":[{"keyid":"test-ecdsa-key","sig":%q}]
					}},
					"2.0.0":{"name":"mirrored-sec","version":"2.0.0","dist":{
						"tarball":"http://%s/mirrored-sec/-/mirrored-sec-2.0.0.tgz",
						"integrity":"sha512-unsigned=="
					}}
				}
			}`, request.Host, signedIntegrity, base64.StdEncoding.EncodeToString(sigASN1), request.Host)))
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(mirrorServer.Close)
	cfg.Maven.Repositories["npm"].Mirrors = []config.Mirror{{
		Name: "sec-upstream", URL: mirrorServer.URL, Persist: true, TimeoutSecs: 5,
	}}

	mirrorReq := httptest.NewRequest(http.MethodGet, "http://registry.example/npm/mirrored-sec", nil)
	mirrorResp, err := app.Test(mirrorReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, mirrorResp.StatusCode)
	var mirroredMeta struct {
		Versions map[string]any `json:"versions"`
	}
	require.NoError(t, json.NewDecoder(mirrorResp.Body).Decode(&mirroredMeta))
	require.NoError(t, mirrorResp.Body.Close())
	assert.Contains(t, mirroredMeta.Versions, "1.0.0")
	assert.NotContains(t, mirroredMeta.Versions, "2.0.0")
}
