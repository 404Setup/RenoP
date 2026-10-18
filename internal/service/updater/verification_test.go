/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package updater

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"renop/pkg/apksign"
	"renop/pkg/hex"

	"github.com/stretchr/testify/require"
)

func TestVerifyCandidateBinaryRejectsInvalidAndAcceptsMatchingSigner(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir := t.TempDir()

	privA, certA, _, _, err := apksign.GenerateSelfSignedCert("ecdsa", "RenoP Signer A", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)
	privB, certB, _, _, err := apksign.GenerateSelfSignedCert("ed25519", "RenoP Signer B", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)

	current := filepath.Join(dir, "current")
	require.NoError(t, os.WriteFile(current, []byte("current executable"), 0o755))
	require.NoError(t, apksign.SignFile(current, current, privA, []*x509.Certificate{certA}, false))

	// Matching signer succeeds.
	matching := filepath.Join(dir, "matching")
	require.NoError(t, os.WriteFile(matching, []byte("updated executable"), 0o755))
	require.NoError(t, apksign.SignFile(matching, matching, privA, []*x509.Certificate{certA}, false))
	accepted, err := verifyCandidateBinaryWithCurrent(current, matching, now)
	require.NoError(t, err)
	require.Equal(t, matching, accepted)

	// Unsigned candidate is rejected and removed.
	unsigned := filepath.Join(dir, "unsigned")
	require.NoError(t, os.WriteFile(unsigned, []byte("unsigned executable"), 0o755))
	_, err = verifyCandidateBinaryWithCurrent(current, unsigned, now)
	require.ErrorIs(t, err, apksign.ErrNotSigned)
	require.NoFileExists(t, unsigned)

	// Different signer is rejected and removed.
	mismatched := filepath.Join(dir, "mismatched")
	require.NoError(t, os.WriteFile(mismatched, []byte("evil executable"), 0o755))
	require.NoError(t, apksign.SignFile(mismatched, mismatched, privB, []*x509.Certificate{certB}, false))
	_, err = verifyCandidateBinaryWithCurrent(current, mismatched, now)
	require.ErrorIs(t, err, apksign.ErrSignatureMismatch)
	require.NoFileExists(t, mismatched)

	// Expired signature is rejected and removed.
	expired := filepath.Join(dir, "expired")
	require.NoError(t, os.WriteFile(expired, []byte("expired executable"), 0o755))
	require.NoError(t, apksign.SignFile(expired, expired, privA, []*x509.Certificate{certA}, false))
	_, err = verifyCandidateBinaryWithCurrent(current, expired, now.Add(48*time.Hour))
	require.ErrorIs(t, err, apksign.ErrSignatureExpired)
	require.NoFileExists(t, expired)

	// Tampered binary is rejected and removed.
	tampered := filepath.Join(dir, "tampered")
	data, err := os.ReadFile(matching)
	require.NoError(t, err)
	data[0] ^= 0xff
	require.NoError(t, os.WriteFile(tampered, data, 0o755))
	_, err = verifyCandidateBinaryWithCurrent(current, tampered, now)
	require.ErrorIs(t, err, apksign.ErrInvalidSignature)
	require.NoFileExists(t, tampered)
}

func TestOnlineAndOfflineUpdateUseEmbeddedExecutableSignatureOnly(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	priv, cert, _, _, err := apksign.GenerateSelfSignedCert("ecdsa", "RenoP Release", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)
	otherPriv, otherCert, _, _, err := apksign.GenerateSelfSignedCert("ed25519", "RenoP Other", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)

	testExe, err := os.Executable()
	require.NoError(t, err)
	rawExe, err := os.ReadFile(testExe)
	require.NoError(t, err)

	dir := t.TempDir()
	currentSigned := filepath.Join(dir, targetExecutableName())
	require.NoError(t, os.WriteFile(currentSigned, rawExe, 0o755))
	require.NoError(t, apksign.SignFile(currentSigned, currentSigned, priv, []*x509.Certificate{cert}, false))

	candidateSame := filepath.Join(dir, "candidate-same")
	require.NoError(t, os.WriteFile(candidateSame, rawExe, 0o755))
	require.NoError(t, apksign.SignFile(candidateSame, candidateSame, priv, []*x509.Certificate{cert}, false))
	candidateSameBytes, err := os.ReadFile(candidateSame)
	require.NoError(t, err)

	candidateOther := filepath.Join(dir, "candidate-other")
	require.NoError(t, os.WriteFile(candidateOther, rawExe, 0o755))
	require.NoError(t, apksign.SignFile(candidateOther, candidateOther, otherPriv, []*x509.Certificate{otherCert}, false))
	candidateOtherBytes, err := os.ReadFile(candidateOther)
	require.NoError(t, err)

	prevResolve := resolveCurrentExecutable
	resolveCurrentExecutable = func() (string, error) { return currentSigned, nil }
	t.Cleanup(func() { resolveCurrentExecutable = prevResolve })

	validZip := zipBytes(t, map[string][]byte{targetExecutableName(): candidateSameBytes})
	validDigest := sha256.Sum256(validZip)
	otherZip := zipBytes(t, map[string][]byte{targetExecutableName(): candidateOtherBytes})
	otherDigest := sha256.Sum256(otherZip)
	unsignedZip := zipBytes(t, map[string][]byte{targetExecutableName(): rawExe})
	unsignedDigest := sha256.Sum256(unsignedZip)

	requestedPaths := make([]string, 0)
	currentBytes := validZip
	packageURL := OfficialUpdateBase + "/stable/v1/renop.zip"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPaths = append(requestedPaths, r.URL.Path)
		if r.URL.Path == "/update/renop/stable/v1/renop.zip" {
			_, _ = w.Write(currentBytes)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := downloadHTTPClient()
	prevTransport := client.Transport
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.ServerName = server.Certificate().DNSNames[0]
	transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}
	client.Transport = transport
	t.Cleanup(func() {
		client.Transport = prevTransport
		transport.CloseIdleConnections()
	})

	// Online update succeeds without fetching key-status.pb or .sig sidecars.
	extracted, err := DownloadAndExtract(context.Background(), packageURL, hex.EncodeToString(validDigest[:]))
	require.NoError(t, err)
	require.NoError(t, os.Remove(extracted))
	require.Equal(t, []string{"/update/renop/stable/v1/renop.zip"}, requestedPaths)

	// Online update rejects different signer.
	currentBytes = otherZip
	_, err = DownloadAndExtract(context.Background(), packageURL, hex.EncodeToString(otherDigest[:]))
	require.ErrorIs(t, err, apksign.ErrSignatureMismatch)

	// Online update rejects unsigned executable.
	currentBytes = unsignedZip
	_, err = DownloadAndExtract(context.Background(), packageURL, hex.EncodeToString(unsignedDigest[:]))
	require.ErrorIs(t, err, apksign.ErrNotSigned)

	// Offline update package verification uses the same embedded signature rules.
	validZipPath := writeZip(t, map[string][]byte{targetExecutableName(): candidateSameBytes})
	offlineExtracted, err := ExtractExecutableFromPackagePath(validZipPath, "renop.zip")
	require.NoError(t, err)
	require.NoError(t, os.Remove(offlineExtracted))

	otherZipPath := writeZip(t, map[string][]byte{targetExecutableName(): candidateOtherBytes})
	_, err = ExtractExecutableFromPackagePath(otherZipPath, "renop.zip")
	require.ErrorIs(t, err, apksign.ErrSignatureMismatch)

	unsignedZipPath := writeZip(t, map[string][]byte{targetExecutableName(): rawExe})
	_, err = ExtractExecutableFromPackagePath(unsignedZipPath, "renop.zip")
	require.ErrorIs(t, err, apksign.ErrNotSigned)
}
