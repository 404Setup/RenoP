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
	"crypto/sha1"
	"crypto/sha512"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"renop/pkg/hex"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"golang.org/x/mod/semver"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/auth"
	"renop/internal/service/proxy"
	"renop/internal/service/traffic"
	"renop/internal/storage/artifactpolicy"
	"renop/internal/utils"
)

const (
	pnprContentTypeTar   = "application/x-tar"
	pnprEncodingZstd     = "zstd"
	pnprMinPNPMVersion   = "v12.15.0"
	pnprZstdWindowBytes  = 4 << 20 // <= 8 MiB required by pnpm v12.15+ safety limit
	pnprWorkerBatchLimit = 32
)

var (
	pnprGenerationMu     sync.Mutex
	pnprInFlightVersions = make(map[string]struct{})
	pnprRepoTriggerMu    sync.Mutex
	pnprActiveRepoScans  = make(map[string]struct{})
)

var knownJSManagers = [...]string{
	"npm",
	"cnpm",
	"npminstall",
	"yarn",
	"berry",
	"bun",
	"bunjs",
	"deno",
	"vlt",
	"ni",
	"corepack",
}

// acceptsZstdEncoding parses Accept-Encoding and reports whether zstd is allowed with q > 0.
func acceptsZstdEncoding(header string) bool {
	if strings.TrimSpace(header) == "" {
		return false
	}
	for part := range strings.SplitSeq(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, params, hasParams := strings.Cut(part, ";")
		name = strings.ToLower(strings.TrimSpace(name))
		if name != pnprEncodingZstd {
			continue
		}
		if !hasParams {
			return true
		}
		q := 1.0
		for param := range strings.SplitSeq(params, ";") {
			k, v, ok := strings.Cut(strings.TrimSpace(param), "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(k), "q") {
				continue
			}
			parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
			if err != nil {
				q = 0
				break
			}
			q = parsed
		}
		return q > 0
	}
	return false
}

func parsePNPMUAVersion(userAgent string) (string, bool) {
	for token := range strings.FieldsSeq(userAgent) {
		lower := strings.ToLower(token)
		if !strings.HasPrefix(lower, "pnpm/") {
			continue
		}
		rawVer := strings.TrimSpace(token[len("pnpm/"):])
		rawVer = strings.TrimRight(rawVer, ",;)")
		if rawVer == "" {
			return "", true
		}
		return rawVer, true
	}
	return "", false
}

func isKnownNonPNPMJSManager(userAgent string) bool {
	for token := range strings.FieldsSeq(strings.ToLower(userAgent)) {
		name, _, hasSlash := strings.Cut(token, "/")
		if !hasSlash {
			continue
		}
		name = strings.Trim(name, "()")
		for _, known := range knownJSManagers {
			if name == known {
				return true
			}
		}
	}
	return false
}

// isSupportedPNPRClient evaluates client User-Agent and Accept-Encoding to decide if pnpr metadata/tar
// responses should be served instead of standard .tgz npm metadata.
// pnpm UA tokens take precedence over embedded "npm/?" tokens; other non-JS UAs are not forced to fall back.
func isSupportedPNPRClient(userAgent, acceptEncoding string) bool {
	if !acceptsZstdEncoding(acceptEncoding) {
		return false
	}
	if pnpmVer, isPNPM := parsePNPMUAVersion(userAgent); isPNPM {
		if pnpmVer == "" {
			return false
		}
		candidate := "v" + strings.TrimPrefix(pnpmVer, "v")
		if !semver.IsValid(candidate) {
			return false
		}
		return semver.Compare(candidate, pnprMinPNPMVersion) >= 0
	}
	if isKnownNonPNPMJSManager(userAgent) {
		return false
	}
	return true
}

func shouldServePNPR(repo *config.Repository, version *core.NPMVersion, pnprClient bool) bool {
	if !pnprClient || repo == nil || !repo.PNPREnabled || version == nil || version.Unpublished {
		return false
	}
	// Never rewrite packument integrity/tarball to pnpr when a package has signatures bound to .tgz.
	if version.Signed && !version.UpstreamIsPNPR {
		return false
	}
	if version.PNPRReady && version.PNPRPath != "" && version.TarIntegrity != "" {
		return true
	}
	return version.UpstreamIsPNPR && version.TarIntegrity != ""
}

func validateTarStream(rawTar io.Reader, packageName, version string) error {
	unpackedReader := &io.LimitedReader{R: rawTar, N: maxUnpackedTarballSize + 1}
	tarReader := tar.NewReader(unpackedReader)
	fileCount := 0
	var unpackedSize int64
	manifestFound := false
	for {
		header, nextErr := tarReader.Next()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			return errors.New("npm tarball is invalid")
		}
		fileCount++
		if fileCount > maxTarballFiles || header.Size < 0 || header.Size > maxUnpackedTarballSize-unpackedSize {
			return errors.New("npm tarball exceeds unpacked limits")
		}
		unpackedSize += header.Size
		cleanName := path.Clean(strings.ReplaceAll(header.Name, `\`, "/"))
		if cleanName == "." || strings.HasPrefix(cleanName, "/") || cleanName == ".." ||
			strings.HasPrefix(cleanName, "../") || cleanName != "package" && !strings.HasPrefix(cleanName, "package/") {
			return errors.New("npm tarball contains an unsafe path")
		}
		if cleanName != "package/package.json" || header.Typeflag != tar.TypeReg && header.Typeflag != tarTypeRegularAlt {
			continue
		}
		if header.Size > maxPackageManifestSize {
			return errors.New("npm package.json exceeds the size limit")
		}
		contents, readErr := io.ReadAll(io.LimitReader(tarReader, maxPackageManifestSize+1))
		if readErr != nil || int64(len(contents)) != header.Size {
			return errors.New("npm package.json is invalid")
		}
		var manifest npmTarballManifest
		if err := json.UnmarshalOf(contents, &manifest); err != nil {
			return errors.New("npm package.json is invalid")
		}
		normalizedName, valid := NormalizePackageName(manifest.Name)
		if !valid || normalizedName != packageName || manifest.Version != version {
			return errors.New("npm tarball package.json does not match the published package")
		}
		manifestFound = true
	}
	if err := artifactpolicy.FinishTarArchive(unpackedReader); err != nil {
		return errors.New("npm tarball is invalid or exceeds unpacked limits")
	}
	if !manifestFound {
		return errors.New("npm tarball does not contain package/package.json")
	}
	return nil
}

type pnprConversionResult struct {
	tarShasum    string
	tarIntegrity string
	tarSize      int64
	zstBytes     []byte
}

func convertRawTarToPNPR(rawTarBytes []byte, packageName, version string) (*pnprConversionResult, error) {
	if int64(len(rawTarBytes)) == 0 || int64(len(rawTarBytes)) > maxUnpackedTarballSize {
		return nil, errors.New("npm uncompressed tar exceeds unpacked limits")
	}
	if err := validateTarStream(bytes.NewReader(rawTarBytes), packageName, version); err != nil {
		return nil, err
	}
	sha1Sum := sha1.Sum(rawTarBytes)
	sha512Sum := sha512.Sum512(rawTarBytes)

	var compressed bytes.Buffer
	encoder, err := zstd.NewWriter(&compressed,
		zstd.WithEncoderLevel(zstd.SpeedDefault),
		zstd.WithWindowSize(pnprZstdWindowBytes),
	)
	if err != nil {
		return nil, err
	}
	if _, err := encoder.Write(rawTarBytes); err != nil {
		_ = encoder.Close()
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return &pnprConversionResult{
		tarShasum:    hex.EncodeToString(sha1Sum[:]),
		tarIntegrity: "sha512-" + base64.StdEncoding.EncodeToString(sha512Sum[:]),
		tarSize:      int64(len(rawTarBytes)),
		zstBytes:     compressed.Bytes(),
	}, nil
}

func convertTGZToPNPR(tgzReader io.Reader, packageName, version string) (*pnprConversionResult, error) {
	gz, err := gzip.NewReader(tgzReader)
	if err != nil {
		return nil, errors.New("npm tarball is not valid gzip data")
	}
	defer func() { _ = gz.Close() }()
	limited := io.LimitReader(gz, maxUnpackedTarballSize+1)
	rawTarBytes, err := io.ReadAll(limited)
	if err != nil {
		return nil, errors.New("failed to decompress npm tarball")
	}
	if int64(len(rawTarBytes)) > maxUnpackedTarballSize {
		return nil, errors.New("npm uncompressed tar exceeds size limit")
	}
	return convertRawTarToPNPR(rawTarBytes, packageName, version)
}

func synthesizeTGZFromTar(rawTarBytes []byte) (tgzShasum, tgzIntegrity string, tgzBytes []byte, err error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err = gw.Write(rawTarBytes); err != nil {
		_ = gw.Close()
		return "", "", nil, err
	}
	if err = gw.Close(); err != nil {
		return "", "", nil, err
	}
	out := buf.Bytes()
	s1 := sha1.Sum(out)
	s512 := sha512.Sum512(out)
	return hex.EncodeToString(s1[:]), "sha512-" + base64.StdEncoding.EncodeToString(s512[:]), out, nil
}

func writeStagedBytes(state *core.AppState, store Store, targetPath string, data []byte) error {
	if state.IsDemo() {
		return core.ErrDemoReadOnly
	}
	staged, err := store.Stage(targetPath)
	if err != nil {
		return err
	}
	defer staged.Discard()
	if _, err := staged.Write(data); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	return staged.Commit(state)
}

func generatePNPRFromLocalTGZ(state *core.AppState, store Store, repo *config.Repository, v *core.NPMVersion) error {
	if state == nil || state.Inner == nil || state.IsDemo() || state.GetDB() == nil || store == nil ||
		repo == nil || !repo.PNPREnabled || v == nil || v.Unpublished || v.Signed {
		return nil
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return errors.New("configuration unavailable")
	}
	lockKey := repo.Name + "\x00" + v.Package + "\x00" + v.Version
	pnprGenerationMu.Lock()
	if _, busy := pnprInFlightVersions[lockKey]; busy {
		pnprGenerationMu.Unlock()
		return nil
	}
	pnprInFlightVersions[lockKey] = struct{}{}
	pnprGenerationMu.Unlock()
	defer func() {
		pnprGenerationMu.Lock()
		delete(pnprInFlightVersions, lockKey)
		pnprGenerationMu.Unlock()
	}()

	if err := state.GetDB().EnsureResourceMutable(npmLockTarget(repo.Name, v.Package, v.Version), true); err != nil {
		return nil
	}

	tgzRel := v.TarballPath
	if tgzRel == "" {
		tgzRel = canonicalTarballPath(v.Package, v.Version)
	}
	tgzFull := filepath.Join(cfg.StoragePath, repo.Name, filepath.FromSlash(tgzRel))
	if !utils.IsSubPath(cfg.StoragePath, tgzFull) {
		return nil
	}
	reader, found, err := store.Open(tgzFull)
	if err != nil || !found || reader == nil {
		return err
	}
	defer func() { _ = reader.Close() }()

	converted, err := convertTGZToPNPR(reader, v.Package, v.Version)
	if err != nil {
		return err
	}

	zstRel := pnprStoragePath(v.Package, v.Version)
	zstFull := filepath.Join(cfg.StoragePath, repo.Name, filepath.FromSlash(zstRel))
	if !utils.IsSubPath(cfg.StoragePath, zstFull) {
		return errors.New("invalid pnpr storage path")
	}
	if err := writeStagedBytes(state, store, zstFull, converted.zstBytes); err != nil {
		return err
	}
	if err := state.GetDB().UpdateNPMPNPRMetadata(
		repo.Name, v.Package, v.Version, zstRel,
		converted.tarShasum, converted.tarIntegrity, converted.tarSize, int64(len(converted.zstBytes)), true,
	); err != nil {
		_ = store.Delete(state, zstFull)
		return err
	}
	v.PNPRPath = zstRel
	v.TarShasum = converted.tarShasum
	v.TarIntegrity = converted.tarIntegrity
	v.TarSize = converted.tarSize
	v.ZstSize = int64(len(converted.zstBytes))
	v.PNPRReady = true
	return nil
}

// GenerateMissingPNPR silently generates pnpr .tar.zst archives for unsigned npm versions
// in repositories with pnpr_enabled set to true.
func GenerateMissingPNPR(ctx context.Context, state *core.AppState, store Store) {
	if ctx.Err() != nil || state == nil || state.Inner == nil || state.IsDemo() || state.GetDB() == nil || store == nil {
		return
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return
	}
	for repoName, repo := range cfg.Maven.Repositories {
		if ctx.Err() != nil {
			return
		}
		if repo == nil || repo.NormalizedFormat() != config.RepositoryFormatNPM || !repo.PNPREnabled {
			continue
		}
		pending, err := state.GetDB().ListPendingNPMPNPRVersions(repoName, pnprWorkerBatchLimit)
		if err != nil || len(pending) == 0 {
			continue
		}
		for _, v := range pending {
			if ctx.Err() != nil {
				return
			}
			if err := generatePNPRFromLocalTGZ(state, store, repo, v); err != nil {
				log.Printf("Failed to generate pnpr package for %s/%s@%s: %v", repoName, v.Package, v.Version, err)
			}
		}
	}
}

// SchedulePNPRGeneration triggers asynchronous silent pnpr conversion for an npm repository.
func SchedulePNPRGeneration(state *core.AppState, store Store, repository string) {
	if state == nil || state.Inner == nil || state.IsDemo() || state.GetDB() == nil || store == nil {
		return
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return
	}
	repo := cfg.Maven.Repositories[repository]
	if repo == nil || repo.NormalizedFormat() != config.RepositoryFormatNPM || !repo.PNPREnabled {
		return
	}
	pnprRepoTriggerMu.Lock()
	if _, running := pnprActiveRepoScans[repository]; running {
		pnprRepoTriggerMu.Unlock()
		return
	}
	pnprActiveRepoScans[repository] = struct{}{}
	pnprRepoTriggerMu.Unlock()

	go func() {
		defer func() {
			pnprRepoTriggerMu.Lock()
			delete(pnprActiveRepoScans, repository)
			pnprRepoTriggerMu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		for {
			if ctx.Err() != nil || state.GetDB() == nil {
				return
			}
			pending, err := state.GetDB().ListPendingNPMPNPRVersions(repository, pnprWorkerBatchLimit)
			if err != nil || len(pending) == 0 {
				return
			}
			progressed := 0
			for _, v := range pending {
				if ctx.Err() != nil {
					return
				}
				if err := generatePNPRFromLocalTGZ(state, store, repo, v); err == nil && v.PNPRReady {
					progressed++
				}
			}
			if progressed == 0 {
				return
			}
		}
	}()
}

func isZstdMagic(data []byte) bool {
	return len(data) >= 4 && data[0] == 0x28 && data[1] == 0xb5 && data[2] == 0x2f && data[3] == 0xfd
}

func isGzipMagic(data []byte) bool {
	return len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b
}

func verifyDigestMatches(data []byte, expectedIntegrity, expectedShasum string) bool {
	if expectedIntegrity != "" {
		alg, encoded, ok := strings.Cut(strings.TrimSpace(expectedIntegrity), "-")
		if ok {
			switch strings.ToLower(alg) {
			case "sha512":
				sum := sha512.Sum512(data)
				return base64.StdEncoding.EncodeToString(sum[:]) == encoded
			case "sha1":
				sum := sha1.Sum(data)
				return base64.StdEncoding.EncodeToString(sum[:]) == encoded
			}
		}
	}
	if expectedShasum != "" {
		sum := sha1.Sum(data)
		return strings.EqualFold(hex.EncodeToString(sum[:]), strings.TrimSpace(expectedShasum))
	}
	return true
}

func upstreamCandidateURLs(mirrorBase string, mirror config.Mirror, packageName, versionName string,
	v *core.NPMVersion, preferPNPR bool) []string {
	candidates := make([]string, 0, 4)
	seen := make(map[string]struct{})
	add := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if _, ok := seen[raw]; !ok {
			seen[raw] = struct{}{}
			candidates = append(candidates, raw)
		}
	}

	baseURL, baseErr := url.Parse(mirrorBase)
	if v != nil && v.UpstreamTarball != "" && baseErr == nil {
		if u, err := url.Parse(v.UpstreamTarball); err == nil &&
			strings.EqualFold(u.Scheme, baseURL.Scheme) && strings.EqualFold(u.Host, baseURL.Host) {
			add(u.String())
		}
	}

	tarEndpoint := mirrorBase + "/" + canonicalPNPRTarballPath(packageName, versionName)
	pnprCanonicalEndpoint := mirrorBase + "/" + packageName + "@" + versionName
	tgzEndpoint := mirrorBase + "/" + canonicalTarballPath(packageName, versionName)

	if preferPNPR {
		add(tarEndpoint)
		add(pnprCanonicalEndpoint)
		add(tgzEndpoint)
	} else {
		add(tgzEndpoint)
		add(tarEndpoint)
		add(pnprCanonicalEndpoint)
	}
	return candidates
}

type fetchedUpstreamNPM struct {
	rawTarBytes []byte
	rawTGZBytes []byte
	isPNPR      bool
}

func fetchUpstreamArtifact(ctx context.Context, state *core.AppState, repo *config.Repository,
	packageName, versionName string, v *core.NPMVersion, preferPNPR bool) (*fetchedUpstreamNPM, error) {
	if state == nil || state.Inner == nil || repo == nil || len(repo.Mirrors) == 0 {
		return nil, core.ErrNPMPackageNotFound
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return nil, core.ErrNPMPackageNotFound
	}
	var lastErr error
	for _, mirror := range repo.Mirrors {
		mirrorBase := strings.TrimRight(strings.TrimSpace(mirror.URL), "/")
		if mirrorBase == "" {
			continue
		}
		if allowed, _ := mirror.IsArtifactAllowedFor(config.RepositoryFormatNPM, canonicalTarballPath(packageName, versionName)); !allowed {
			continue
		}
		client, err := proxy.ClientForMirror(&mirror, cfg.Proxy)
		if err != nil || client == nil {
			lastErr = errors.Join(lastErr, err)
			continue
		}
		timeout := time.Duration(max(mirror.TimeoutSecs, 1)) * time.Second
		for _, targetURL := range upstreamCandidateURLs(mirrorBase, mirror, packageName, versionName, v, preferPNPR) {
			reqCtx, cancel := context.WithTimeout(ctx, timeout)
			req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
			if err != nil {
				cancel()
				lastErr = errors.Join(lastErr, err)
				continue
			}
			req.Header.Set(fiber.HeaderAcceptEncoding, "zstd, gzip")
			if mirror.Authorization != nil {
				if err := mirror.Authorization.Apply(req); err != nil {
					cancel()
					lastErr = errors.Join(lastErr, err)
					continue
				}
			}
			select {
			case state.Inner.ProxyClientSemaphore <- struct{}{}:
			case <-reqCtx.Done():
				cancel()
				lastErr = errors.Join(lastErr, reqCtx.Err())
				continue
			}
			resp, err := client.Do(req)
			if err != nil {
				<-state.Inner.ProxyClientSemaphore
				cancel()
				lastErr = errors.Join(lastErr, err)
				continue
			}
			if resp.StatusCode == http.StatusNotFound {
				utils.DiscardHTTPBody(resp.Body, resp.ContentLength)
				<-state.Inner.ProxyClientSemaphore
				cancel()
				continue
			}
			if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices ||
				resp.ContentLength > maxTarballSize {
				utils.DiscardHTTPBody(resp.Body, resp.ContentLength)
				<-state.Inner.ProxyClientSemaphore
				cancel()
				lastErr = errors.Join(lastErr, fmt.Errorf("upstream mirror returned status %d", resp.StatusCode))
				continue
			}
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxTarballSize+1))
			_ = resp.Body.Close()
			<-state.Inner.ProxyClientSemaphore
			cancel()
			if readErr != nil || int64(len(body)) > maxTarballSize {
				lastErr = errors.Join(lastErr, readErr)
				continue
			}

			contentEncoding := strings.ToLower(strings.TrimSpace(resp.Header.Get(fiber.HeaderContentEncoding)))
			contentType := strings.ToLower(strings.TrimSpace(resp.Header.Get(fiber.HeaderContentType)))

			switch {
			case contentEncoding == pnprEncodingZstd || isZstdMagic(body):
				zr, zErr := zstd.NewReader(bytes.NewReader(body))
				if zErr != nil {
					lastErr = errors.Join(lastErr, zErr)
					continue
				}
				rawTar, dErr := io.ReadAll(io.LimitReader(zr, maxUnpackedTarballSize+1))
				zr.Close()
				if dErr != nil || int64(len(rawTar)) > maxUnpackedTarballSize {
					lastErr = errors.Join(lastErr, errors.New("upstream zstd tar exceeds limits"))
					continue
				}
				return &fetchedUpstreamNPM{rawTarBytes: rawTar, isPNPR: true}, nil
			case strings.Contains(contentType, pnprContentTypeTar) || (strings.HasSuffix(targetURL, ".tar") && !isGzipMagic(body)):
				rawTar := body
				if contentEncoding == "gzip" && isGzipMagic(body) {
					gz, gErr := gzip.NewReader(bytes.NewReader(body))
					if gErr != nil {
						lastErr = errors.Join(lastErr, gErr)
						continue
					}
					rawTar, gErr = io.ReadAll(io.LimitReader(gz, maxUnpackedTarballSize+1))
					_ = gz.Close()
					if gErr != nil || int64(len(rawTar)) > maxUnpackedTarballSize {
						lastErr = errors.Join(lastErr, errors.New("upstream gzip tar exceeds limits"))
						continue
					}
				}
				return &fetchedUpstreamNPM{rawTarBytes: rawTar, isPNPR: true}, nil
			case isGzipMagic(body):
				return &fetchedUpstreamNPM{rawTGZBytes: body, isPNPR: false}, nil
			default:
				// Treat valid raw tar payloads as pnpr when no gzip header is present.
				if validateTarStream(bytes.NewReader(body), packageName, versionName) == nil {
					return &fetchedUpstreamNPM{rawTarBytes: body, isPNPR: true}, nil
				}
				lastErr = errors.Join(lastErr, errors.New("upstream npm tarball format is unsupported"))
			}
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, core.ErrNPMPackageNotFound
}

func persistFetchedUpstreamNPM(state *core.AppState, store Store, repo *config.Repository,
	packageName, versionName string, v *core.NPMVersion, fetched *fetchedUpstreamNPM) error {
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return errors.New("configuration unavailable")
	}
	if err := state.GetDB().EnsureResourceMutable(npmLockTarget(repo.Name, packageName, versionName), true); err != nil {
		return err
	}

	tgzRel := canonicalTarballPath(packageName, versionName)
	zstRel := pnprStoragePath(packageName, versionName)
	tgzFull := filepath.Join(cfg.StoragePath, repo.Name, filepath.FromSlash(tgzRel))
	zstFull := filepath.Join(cfg.StoragePath, repo.Name, filepath.FromSlash(zstRel))

	if !utils.IsSubPath(cfg.StoragePath, tgzFull) || !utils.IsSubPath(cfg.StoragePath, zstFull) {
		return errors.New("invalid npm storage path")
	}

	if fetched.isPNPR {
		expectedInt := v.TarIntegrity
		if expectedInt == "" {
			expectedInt = v.Integrity
		}
		if !verifyDigestMatches(fetched.rawTarBytes, expectedInt, v.Shasum) {
			return errors.New("upstream pnpr tar failed integrity verification")
		}
		converted, err := convertRawTarToPNPR(fetched.rawTarBytes, packageName, versionName)
		if err != nil {
			return err
		}
		if err := writeStagedBytes(state, store, zstFull, converted.zstBytes); err != nil {
			return err
		}
		v.PNPRPath = zstRel
		v.TarShasum = converted.tarShasum
		v.TarIntegrity = converted.tarIntegrity
		v.TarSize = converted.tarSize
		v.ZstSize = int64(len(converted.zstBytes))
		v.PNPRReady = true
		v.UpstreamIsPNPR = true

		// Silently generate standard .tgz ONLY when not breaking an upstream signed archive.
		var tgzShasum, tgzIntegrity string
		var tgzSize int64
		if !v.Signed {
			var tgzBytes []byte
			tgzShasum, tgzIntegrity, tgzBytes, err = synthesizeTGZFromTar(fetched.rawTarBytes)
			if err != nil {
				return err
			}
			if err := writeStagedBytes(state, store, tgzFull, tgzBytes); err != nil {
				return err
			}
			tgzSize = int64(len(tgzBytes))
			v.Shasum = tgzShasum
			v.Integrity = tgzIntegrity
			v.Size = tgzSize
		}
		return state.GetDB().UpdateNPMMirrorArtifact(
			repo.Name, packageName, versionName,
			tgzShasum, tgzIntegrity, tgzSize,
			zstRel, converted.tarShasum, converted.tarIntegrity, converted.tarSize, int64(len(converted.zstBytes)),
			true, true,
		)
	}

	// Upstream returned standard .tgz.
	if !verifyDigestMatches(fetched.rawTGZBytes, v.Integrity, v.Shasum) {
		return errors.New("upstream npm tarball failed integrity verification")
	}
	if err := validateTarStream(mustGzipReader(fetched.rawTGZBytes), packageName, versionName); err != nil {
		return err
	}
	if err := writeStagedBytes(state, store, tgzFull, fetched.rawTGZBytes); err != nil {
		return err
	}
	s1 := sha1.Sum(fetched.rawTGZBytes)
	s512 := sha512.Sum512(fetched.rawTGZBytes)
	tgzShasum := hex.EncodeToString(s1[:])
	tgzIntegrity := "sha512-" + base64.StdEncoding.EncodeToString(s512[:])
	tgzSize := int64(len(fetched.rawTGZBytes))
	v.Shasum = tgzShasum
	v.Integrity = tgzIntegrity
	v.Size = tgzSize

	var zstPath, tarShasum, tarIntegrity string
	var tarSize, zstSize int64
	var pnprReady bool
	if repo.PNPREnabled && !v.Signed {
		if converted, err := convertTGZToPNPR(bytes.NewReader(fetched.rawTGZBytes), packageName, versionName); err == nil {
			if storeErr := writeStagedBytes(state, store, zstFull, converted.zstBytes); storeErr == nil {
				zstPath = zstRel
				tarShasum = converted.tarShasum
				tarIntegrity = converted.tarIntegrity
				tarSize = converted.tarSize
				zstSize = int64(len(converted.zstBytes))
				pnprReady = true
				v.PNPRPath = zstRel
				v.TarShasum = tarShasum
				v.TarIntegrity = tarIntegrity
				v.TarSize = tarSize
				v.ZstSize = zstSize
				v.PNPRReady = true
			}
		}
	}
	return state.GetDB().UpdateNPMMirrorArtifact(
		repo.Name, packageName, versionName,
		tgzShasum, tgzIntegrity, tgzSize,
		zstPath, tarShasum, tarIntegrity, tarSize, zstSize,
		pnprReady, false,
	)
}

func mustGzipReader(data []byte) io.Reader {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return bytes.NewReader(nil)
	}
	return gz
}

func findVersionRecord(state *core.AppState, repo *config.Repository, packageName, versionName, username string) (*core.NPMPackageDetails, *core.NPMVersion, error) {
	if state == nil || state.GetDB() == nil {
		return nil, nil, core.ErrDatabaseUnavailable
	}
	details, err := state.GetDB().GetNPMPackageDetails(repo.Name, packageName, username)
	if (errors.Is(err, core.ErrNPMPackageNotFound) || details == nil) && len(repo.Mirrors) > 0 {
		_ = refreshMirroredPackument(context.Background(), state, repo, packageName)
		details, err = state.GetDB().GetNPMPackageDetails(repo.Name, packageName, username)
	}
	if err != nil || details == nil || details.Package == nil {
		return nil, nil, core.ErrNPMPackageNotFound
	}
	for _, version := range details.Versions {
		if version != nil && !version.Unpublished && version.Version == versionName {
			return details, version, nil
		}
	}
	return details, nil, core.ErrNPMVersionNotFound
}

func serveBytesWithTraffic(c fiber.Ctx, state *core.AppState, pathStr string, payload []byte, isS3Redirect bool) error {
	tm := traffic.GetManager(state)
	fileSize := int64(len(payload))
	session, err := tm.CheckAndDeduct(c, fileSize, fileSize, pathStr, isS3Redirect)
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentLength, strconv.FormatInt(fileSize, 10))
	if c.Method() == fiber.MethodHead {
		session.CompleteBuffered()
		return c.Status(fiber.StatusOK).SendString("")
	}
	session.CompleteBuffered()
	return c.Status(fiber.StatusOK).Send(payload)
}

func servePNPRTarball(c fiber.Ctx, state *core.AppState, repo *config.Repository, store Store,
	storagePath, requestPath, packageName, versionName string) error {
	if repo == nil || !repo.PNPREnabled || store == nil {
		return npmError(c, fiber.StatusNotFound, "not_found", "pnpr tarball endpoint is disabled or unavailable")
	}
	user := auth.GetUser(c)
	username := ""
	if user != nil {
		username = user.Username
	}
	details, v, err := findVersionRecord(state, repo, packageName, versionName, username)
	if err != nil || v == nil {
		return npmError(c, fiber.StatusNotFound, "not_found", "npm package version was not found")
	}
	if v.Signed && !v.UpstreamIsPNPR {
		return npmError(c, fiber.StatusNotFound, "not_found", "pnpr conversion is disabled for signed packages")
	}
	zstRel := v.PNPRPath
	if zstRel == "" {
		zstRel = pnprStoragePath(packageName, versionName)
	}
	zstFull := filepath.Join(storagePath, repo.Name, filepath.FromSlash(zstRel))
	if !utils.IsSubPath(storagePath, zstFull) {
		return npmError(c, fiber.StatusBadRequest, "invalid_path", "invalid pnpr tarball path")
	}
	exists, existsErr := store.Exists(zstFull)
	if existsErr != nil {
		return npmError(c, fiber.StatusServiceUnavailable, "storage_unavailable", "failed to inspect pnpr storage")
	}
	if !exists || !v.PNPRReady {
		if err := generatePNPRFromLocalTGZ(state, store, repo, v); err != nil {
			return npmError(c, fiber.StatusInternalServerError, "pnpr_failed", "failed to generate pnpr package")
		}
		exists, _ = store.Exists(zstFull)
	}
	if (!exists || !v.PNPRReady) && len(repo.Mirrors) > 0 && !state.IsDemo() {
		fetched, fetchErr := fetchUpstreamArtifact(c.Context(), state, repo, packageName, versionName, v, true)
		if fetchErr != nil {
			return npmError(c, fiber.StatusNotFound, "not_found", "upstream pnpr tarball was not found")
		}
		if persistErr := persistFetchedUpstreamNPM(state, store, repo, packageName, versionName, v, fetched); persistErr != nil {
			return npmError(c, fiber.StatusBadGateway, "upstream_invalid", persistErr.Error())
		}
		zstRel = v.PNPRPath
		zstFull = filepath.Join(storagePath, repo.Name, filepath.FromSlash(zstRel))
		exists, _ = store.Exists(zstFull)
	}
	if !exists || !v.PNPRReady {
		return npmError(c, fiber.StatusNotFound, "not_found", "pnpr tarball was not found")
	}

	reader, found, err := store.Open(zstFull)
	if err != nil || !found || reader == nil {
		return npmError(c, fiber.StatusNotFound, "not_found", "pnpr tarball was not found")
	}
	zstData, readErr := io.ReadAll(io.LimitReader(reader, maxTarballSize+1))
	_ = reader.Close()
	if readErr != nil || int64(len(zstData)) > maxTarballSize {
		return npmError(c, fiber.StatusInternalServerError, "storage_failure", "failed to read pnpr tarball")
	}

	c.Set(fiber.HeaderVary, fiber.HeaderAcceptEncoding)
	c.Set(fiber.HeaderContentType, pnprContentTypeTar)
	c.Set(fiber.HeaderContentDisposition, "attachment")
	c.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("X-Frame-Options", "SAMEORIGIN")
	if details.Package.Private || c.Locals(core.LockedArtifactPathLocal) != nil {
		c.Set(fiber.HeaderCacheControl, "private, no-store")
	} else {
		c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
	}
	etag := `"` + strings.TrimPrefix(v.TarIntegrity, "sha512-") + `"`
	if etag != `""` {
		c.Set(fiber.HeaderETag, etag)
		if strings.TrimSpace(c.Get(fiber.HeaderIfNoneMatch)) == etag {
			return c.SendStatus(fiber.StatusNotModified)
		}
	}

	if acceptsZstdEncoding(c.Get(fiber.HeaderAcceptEncoding)) {
		c.Set(fiber.HeaderContentEncoding, pnprEncodingZstd)
		return serveBytesWithTraffic(c, state, zstFull, zstData, false)
	}

	zr, err := zstd.NewReader(bytes.NewReader(zstData))
	if err != nil {
		return npmError(c, fiber.StatusInternalServerError, "pnpr_decode", "failed to decode pnpr archive")
	}
	rawTar, err := io.ReadAll(io.LimitReader(zr, maxUnpackedTarballSize+1))
	zr.Close()
	if err != nil || int64(len(rawTar)) > maxUnpackedTarballSize {
		return npmError(c, fiber.StatusInternalServerError, "pnpr_decode", "failed to decode pnpr archive")
	}
	return serveBytesWithTraffic(c, state, filepath.Join(storagePath, repo.Name, filepath.FromSlash(requestPath)), rawTar, false)
}

func serveOrProxyNPMTarball(c fiber.Ctx, state *core.AppState, repo *config.Repository, store Store,
	storagePath, requestPath, packageName, versionName string) (bool, error) {
	if repo == nil || !repo.PNPREnabled || len(repo.Mirrors) == 0 || store == nil {
		return false, nil
	}
	tgzFull := filepath.Join(storagePath, repo.Name, filepath.FromSlash(canonicalTarballPath(packageName, versionName)))
	if exists, _ := store.Exists(tgzFull); exists {
		return false, nil
	}
	if state.IsDemo() {
		return false, nil
	}
	user := auth.GetUser(c)
	username := ""
	if user != nil {
		username = user.Username
	}
	details, v, err := findVersionRecord(state, repo, packageName, versionName, username)
	if err != nil || v == nil {
		return false, nil
	}
	fetched, fetchErr := fetchUpstreamArtifact(c.Context(), state, repo, packageName, versionName, v, v.UpstreamIsPNPR)
	if fetchErr != nil {
		return false, nil
	}
	if persistErr := persistFetchedUpstreamNPM(state, store, repo, packageName, versionName, v, fetched); persistErr != nil {
		if v.Signed && fetched.isPNPR {
			return true, npmError(c, fiber.StatusConflict, "signed_pnpr_only",
				"upstream pnpr package is signed and cannot be converted to an unsigned .tgz tarball")
		}
		return true, npmError(c, fiber.StatusBadGateway, "upstream_invalid", persistErr.Error())
	}
	if exists, _ := store.Exists(tgzFull); !exists {
		return false, nil
	}
	reader, found, err := store.Open(tgzFull)
	if err != nil || !found || reader == nil {
		return false, nil
	}
	tgzData, readErr := io.ReadAll(io.LimitReader(reader, maxTarballSize+1))
	_ = reader.Close()
	if readErr != nil || int64(len(tgzData)) > maxTarballSize {
		return false, nil
	}
	c.Set(fiber.HeaderContentType, "application/gzip")
	c.Set(fiber.HeaderContentDisposition, "attachment")
	c.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("X-Frame-Options", "SAMEORIGIN")
	if details.Package.Private || c.Locals(core.LockedArtifactPathLocal) != nil {
		c.Set(fiber.HeaderCacheControl, "private, no-store")
	} else {
		c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
	}
	return true, serveBytesWithTraffic(c, state, tgzFull, tgzData, false)
}
