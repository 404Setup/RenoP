/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package main

import (
	"crypto/x509"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"renop/pkg/apksign"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

func TestSignReleaseEmbedsValidAPKSignature(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	_, cert, keyPEM, certPEM, err := apksign.GenerateSelfSignedCert("ecdsa", "RenoP Actions Test", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)
	t.Setenv("RENOP_SIGNING_KEY", string(keyPEM))
	t.Setenv("RENOP_SIGNING_CERT", string(certPEM))

	dir := t.TempDir()
	binPath := filepath.Join(dir, "renop")
	require.NoError(t, os.WriteFile(binPath, []byte("compiled binary"), 0o755))

	require.NoError(t, runSignRelease([]string{"-executable", binPath}))

	info, err := apksign.VerifyFile(binPath, now)
	require.NoError(t, err)
	require.Equal(t, cert.Raw, info.PrimaryCertificate().Raw)

	// Re-signing without -force fails.
	require.Error(t, runSignRelease([]string{"-executable", binPath}))
	// Re-signing with -force succeeds.
	require.NoError(t, runSignRelease([]string{"-executable", binPath, "-force"}))
}

func TestSignedReleaseAssemblyAndValidation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	priv, cert, _, certPEM, err := apksign.GenerateSelfSignedCert("ed25519", "RenoP Release Test", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)
	t.Setenv("RENOP_SIGNING_CERT", string(certPEM))

	dir := t.TempDir()
	rawBin := filepath.Join(dir, "raw-renop")
	require.NoError(t, os.WriteFile(rawBin, []byte("renop release executable payload"), 0o755))
	require.NoError(t, apksign.SignFile(rawBin, rawBin, priv, []*x509.Certificate{cert}, false))

	packages := filepath.Join(dir, "packages")
	require.NoError(t, os.Mkdir(packages, 0o700))

	var firstPackage string
	for _, target := range defaultTargets {
		filename := "renop-test-" + target.GOOS + "-" + target.GOARCH + ".br"
		path := filepath.Join(packages, filename)
		compSize, uncompSize, shaHex, err := compressExecutableBrotliWithHash(rawBin, path, 1)
		require.NoError(t, err)
		executable := "renop"
		if target.GOOS == "windows" {
			executable = "renop.exe"
		}
		descriptor, err := json.MarshalOf(TargetDescriptor{
			OS: target.GOOS, Arch: target.GOARCH, File: filename, SHA256: shaHex,
			Size: compSize, UncompressedSize: uncompSize, Format: "brotli", Executable: executable,
		})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(packages, target.GOOS+"-"+target.GOARCH+".json"), descriptor, 0o600))
		if firstPackage == "" {
			firstPackage = filename
		}
	}

	dist := filepath.Join(dir, "dist")
	require.NoError(t, runAssemble([]string{"-package-dir", packages, "-dist-dir", dist, "-version", "test", "-commit", strings.Repeat("a", 40), "-require-signatures"}))
	require.NoError(t, runValidatePayload([]string{"-dist-dir", dist, "-require-signatures"}))

	// Corrupting the compressed package fails validation.
	require.NoError(t, os.WriteFile(filepath.Join(dist, firstPackage), []byte("tampered"), 0o600))
	require.Error(t, runValidatePayload([]string{"-dist-dir", dist, "-require-signatures"}))
}
