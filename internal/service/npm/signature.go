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
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/clearsign"
	"github.com/goccy/go-json"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/gpg"
	"renop/internal/service/proxy"
	"renop/internal/utils"
)

const (
	maxMirrorRegistryKeysSize = 512 << 10
	mirrorKeysCacheTTL        = 5 * time.Minute
)

var (
	errNPMSignatureRequired = errors.New("npm package signature is required by repository policy")
	errNPMSignatureInvalid  = errors.New("npm package signature is invalid")
)

type mirrorRegistryKey struct {
	KeyID string `json:"keyid"`
	Key   string `json:"key"`
	PEM   string `json:"pemKey"`
}

type mirrorKeysResponse struct {
	Keys []mirrorRegistryKey `json:"keys"`
}

type cachedMirrorKeys struct {
	keys      map[string]string
	fetchedAt time.Time
}

var (
	mirrorKeysMu    sync.Mutex
	mirrorKeysCache = make(map[string]cachedMirrorKeys)
)

func hasUpstreamSignatureMetadata(manifest map[string]any) bool {
	if manifest == nil {
		return false
	}
	dist, _ := manifest["dist"].(map[string]any)
	if dist == nil {
		return false
	}
	if sig, ok := dist["npm-signature"].(string); ok && strings.TrimSpace(sig) != "" {
		return true
	}
	if sigs, ok := dist["signatures"].([]any); ok && len(sigs) > 0 {
		return true
	}
	if att, ok := dist["attestations"].(map[string]any); ok && len(att) > 0 {
		return true
	}
	return false
}

func extractSignatureAttachment(document *publishDocument, tgzName string) ([]byte, string, bool, error) {
	if document == nil || tgzName == "" {
		return nil, "", false, nil
	}
	expectedLower := strings.ToLower(tgzName + ".asc")
	for name, attachment := range document.Attachments {
		if strings.ToLower(name) != expectedLower {
			continue
		}
		if len(attachment.Data) == 0 || attachment.Length < 0 || attachment.Length > gpg.MaxDetachedSignatureSize {
			return nil, "", false, errNPMSignatureInvalid
		}
		decoded, err := base64.StdEncoding.DecodeString(attachment.Data)
		if err != nil || len(decoded) == 0 || len(decoded) > gpg.MaxDetachedSignatureSize {
			return nil, "", false, errNPMSignatureInvalid
		}
		if attachment.Length > 0 && int64(len(decoded)) != attachment.Length {
			return nil, "", false, errNPMSignatureInvalid
		}
		return decoded, name, true, nil
	}
	return nil, "", false, nil
}

func verifyArmoredOrClearsignedPGP(ctx context.Context, state *core.AppState, username, expectedPayload string,
	raw []byte, repository, artifactPath string) (*core.GPGSignature, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || len(trimmed) > gpg.MaxDetachedSignatureSize {
		return nil, errNPMSignatureInvalid
	}
	armoredSig := trimmed
	if bytes.HasPrefix(trimmed, []byte("-----BEGIN PGP SIGNED MESSAGE-----")) {
		block, rest := clearsign.Decode(trimmed)
		if block == nil || len(bytes.TrimSpace(rest)) != 0 || block.ArmoredSignature == nil {
			return nil, errNPMSignatureInvalid
		}
		if strings.TrimSpace(string(block.Plaintext)) != expectedPayload {
			return nil, errNPMSignatureInvalid
		}
		sigBody, err := io.ReadAll(io.LimitReader(block.ArmoredSignature.Body, gpg.MaxDetachedSignatureSize+1))
		if err != nil || len(sigBody) == 0 || len(sigBody) > gpg.MaxDetachedSignatureSize {
			return nil, errNPMSignatureInvalid
		}
		var buf bytes.Buffer
		w, err := armor.Encode(&buf, block.ArmoredSignature.Type, block.ArmoredSignature.Header)
		if err != nil {
			return nil, errNPMSignatureInvalid
		}
		if _, err := w.Write(sigBody); err != nil {
			_ = w.Close()
			return nil, errNPMSignatureInvalid
		}
		if err := w.Close(); err != nil {
			return nil, errNPMSignatureInvalid
		}
		armoredSig = buf.Bytes()
	}
	sig, err := gpg.VerifyDetached(ctx, state, username, strings.NewReader(expectedPayload), armoredSig, repository, artifactPath)
	if err != nil {
		return nil, err
	}
	return sig, nil
}

// verifyNPMPublishSignature validates optional or mandatory GPG signatures on an npm publish upload.
// Force-signature repositories require a verified OpenPGP signature bound to the uploader's registered GPG key.
func verifyNPMPublishSignature(ctx context.Context, state *core.AppState, repo *config.Repository, username,
	packageName, version, tarballPath, tgzAttachmentName string, manifest map[string]any,
	staged StagedFile, integrity string, document *publishDocument) (
	verifiedGPG *core.GPGSignature, ascBytes []byte, signed bool, err error,
) {
	hasUpstreamMeta := hasUpstreamSignatureMetadata(manifest)
	dist, _ := manifest["dist"].(map[string]any)
	npmSigRaw, _ := dist["npm-signature"].(string)
	npmSigRaw = strings.TrimSpace(npmSigRaw)

	extractedASC, _, hasASC, ascErr := extractSignatureAttachment(document, tgzAttachmentName)
	if ascErr != nil {
		return nil, nil, false, ascErr
	}

	if hasASC {
		reader, openErr := staged.Open()
		if openErr != nil {
			return nil, nil, false, errors.New("failed to open tarball for signature verification")
		}
		defer reader.Close()
		sig, verifyErr := gpg.VerifyDetached(ctx, state, username, reader, extractedASC, repo.Name, tarballPath)
		if verifyErr != nil {
			return nil, nil, false, verifyErr
		}
		verifiedGPG = sig
		ascBytes = extractedASC
		signed = true
	}

	if npmSigRaw != "" && (strings.Contains(npmSigRaw, "-----BEGIN PGP SIGNATURE-----") || strings.Contains(npmSigRaw, "-----BEGIN PGP SIGNED MESSAGE-----")) {
		payload := packageName + "@" + version + ":" + integrity
		sig, verifyErr := verifyArmoredOrClearsignedPGP(ctx, state, username, payload, []byte(npmSigRaw), repo.Name, tarballPath)
		if verifyErr != nil {
			return nil, nil, false, verifyErr
		}
		if verifiedGPG == nil {
			verifiedGPG = sig
		}
		signed = true
	} else if hasUpstreamMeta {
		signed = true
	}

	if repo != nil && repo.RequireSignature && verifiedGPG == nil {
		return nil, nil, false, errNPMSignatureRequired
	}
	return verifiedGPG, ascBytes, signed, nil
}

func fetchMirrorRegistryKeys(ctx context.Context, state *core.AppState, mirror config.Mirror) map[string]string {
	base := strings.TrimRight(strings.TrimSpace(mirror.URL), "/")
	if base == "" || state == nil || state.Inner == nil {
		return nil
	}
	mirrorKeysMu.Lock()
	if cached, ok := mirrorKeysCache[base]; ok && time.Since(cached.fetchedAt) < mirrorKeysCacheTTL {
		mirrorKeysMu.Unlock()
		return cached.keys
	}
	mirrorKeysMu.Unlock()

	cfg := state.Inner.Config.Load()
	var proxyCfg config.ProxyConfig
	if cfg != nil {
		proxyCfg = cfg.Proxy
	}
	client, err := proxy.ClientForMirror(&mirror, proxyCfg)
	if err != nil || client == nil {
		return nil
	}
	timeout := time.Duration(max(mirror.TimeoutSecs, 1)) * time.Second
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, base+"/-/npm/v1/keys", nil)
	if err != nil {
		return nil
	}
	if mirror.Authorization != nil {
		if err := mirror.Authorization.Apply(req); err != nil {
			return nil
		}
	}
	select {
	case state.Inner.ProxyClientSemaphore <- struct{}{}:
	case <-reqCtx.Done():
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		<-state.Inner.ProxyClientSemaphore
		return nil
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices || resp.ContentLength > maxMirrorRegistryKeysSize {
		utils.DiscardHTTPBody(resp.Body, resp.ContentLength)
		<-state.Inner.ProxyClientSemaphore
		return nil
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxMirrorRegistryKeysSize+1))
	_ = resp.Body.Close()
	<-state.Inner.ProxyClientSemaphore
	if readErr != nil || len(body) > maxMirrorRegistryKeysSize {
		return nil
	}
	var decoded mirrorKeysResponse
	if err := json.UnmarshalOf(body, &decoded); err != nil || len(decoded.Keys) == 0 {
		return nil
	}
	keys := make(map[string]string, len(decoded.Keys))
	for _, entry := range decoded.Keys {
		rawKey := strings.TrimSpace(entry.Key)
		if rawKey == "" {
			rawKey = strings.TrimSpace(entry.PEM)
		}
		if entry.KeyID != "" && rawKey != "" {
			keys[entry.KeyID] = rawKey
		}
	}
	if len(keys) == 0 {
		return nil
	}
	mirrorKeysMu.Lock()
	mirrorKeysCache[base] = cachedMirrorKeys{keys: keys, fetchedAt: time.Now()}
	mirrorKeysMu.Unlock()
	return keys
}

func verifyECDSASignature(pubKeySpec, message, sigBase64 string) bool {
	var derBytes []byte
	trimmed := strings.TrimSpace(pubKeySpec)
	if strings.Contains(trimmed, "-----BEGIN") {
		trimmed = strings.NewReplacer(
			"-----BEGIN PUBLIC KEY-----", "",
			"-----END PUBLIC KEY-----", "",
			"\r", "", "\n", "", " ", "",
		).Replace(trimmed)
	}
	var err error
	derBytes, err = base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return false
	}
	parsedKey, err := x509.ParsePKIXPublicKey(derBytes)
	if err != nil {
		return false
	}
	ecKey, ok := parsedKey.(*ecdsa.PublicKey)
	if !ok {
		return false
	}
	sigBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sigBase64))
	if err != nil {
		return false
	}
	digest := sha256.Sum256([]byte(message))
	return ecdsa.VerifyASN1(ecKey, digest[:], sigBytes)
}

func verifyMirroredVersionSignature(packageName, version string, manifest map[string]any,
	mirrorKeys map[string]string, requireSignature bool) (signed bool, acceptable bool) {
	signed = hasUpstreamSignatureMetadata(manifest)
	if !requireSignature {
		return signed, true
	}
	if !signed {
		return false, false
	}
	dist, _ := manifest["dist"].(map[string]any)
	integrity, _ := dist["integrity"].(string)
	integrity = strings.TrimSpace(integrity)
	sigs, _ := dist["signatures"].([]any)
	if len(sigs) > 0 && len(mirrorKeys) > 0 && integrity != "" {
		message := packageName + "@" + version + ":" + integrity
		for _, item := range sigs {
			entry, _ := item.(map[string]any)
			if entry == nil {
				continue
			}
			keyID, _ := entry["keyid"].(string)
			sigVal, _ := entry["sig"].(string)
			if keySpec, ok := mirrorKeys[keyID]; ok && verifyECDSASignature(keySpec, message, sigVal) {
				return true, true
			}
		}
		return true, false
	}
	// Accept signed metadata if upstream lacks /-/npm/v1/keys or uses attestations/npm-signature.
	return true, true
}
