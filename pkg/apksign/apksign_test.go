/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package apksign

import (
	"bytes"
	"crypto/x509"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSignVerifyAllAlgorithmsAndMultiChunkPayload(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	// Payload > 1 MiB to exercise multi-chunk Android APK v2 Merkle digesting.
	payload := bytes.Repeat([]byte("RenoP-APK-v2-binary-payload!"), 50000)

	for _, alg := range []string{"ecdsa", "p384", "ed25519", "rsa"} {
		t.Run(alg, func(t *testing.T) {
			dir := t.TempDir()
			priv, cert, keyPEM, certPEM, err := GenerateSelfSignedCert(alg, "RenoP Test "+alg, now.Add(-time.Minute), 24*time.Hour)
			require.NoError(t, err)

			parsedPriv, err := ParsePrivateKeyPEM(keyPEM)
			require.NoError(t, err)
			parsedCerts, err := ParseCertificatesPEM(certPEM)
			require.NoError(t, err)
			require.Len(t, parsedCerts, 1)
			require.Equal(t, cert.Raw, parsedCerts[0].Raw)

			inputPath := filepath.Join(dir, "renop")
			signedPath := filepath.Join(dir, "renop-signed")
			require.NoError(t, os.WriteFile(inputPath, payload, 0o755))

			_, err = VerifyFile(inputPath, now)
			require.ErrorIs(t, err, ErrNotSigned)

			require.NoError(t, SignFile(inputPath, signedPath, parsedPriv, parsedCerts, false))

			info, err := VerifyFile(signedPath, now)
			require.NoError(t, err)
			require.Equal(t, int64(len(payload)), info.PayloadSize)
			require.Equal(t, cert.Raw, info.PrimaryCertificate().Raw)
			require.NotEmpty(t, info.CertificateFingerprint())

			// Double-signing without force must fail; with force it must cleanly replace the block.
			require.Error(t, SignFile(signedPath, signedPath, priv, []*x509.Certificate{cert}, false))
			require.NoError(t, SignFile(signedPath, signedPath, priv, []*x509.Certificate{cert}, true))

			resignedInfo, err := VerifyFile(signedPath, now)
			require.NoError(t, err)
			require.Equal(t, int64(len(payload)), resignedInfo.PayloadSize)

			// Strip restores exact unsigned payload.
			strippedPath := filepath.Join(dir, "renop-stripped")
			require.NoError(t, StripSignature(signedPath, strippedPath))
			stripped, err := os.ReadFile(strippedPath)
			require.NoError(t, err)
			require.Equal(t, payload, stripped)
		})
	}
}

func TestVerifyRejectsEmptyPayloadSignedTamperedCorruptedAndExpired(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir := t.TempDir()

	priv, cert, _, _, err := GenerateSelfSignedCert("ed25519", "RenoP Test", now.Add(-time.Hour), 2*time.Hour)
	require.NoError(t, err)

	// Empty payload edge case (0 chunks).
	emptyPath := filepath.Join(dir, "empty")
	require.NoError(t, os.WriteFile(emptyPath, nil, 0o755))
	require.NoError(t, SignFile(emptyPath, emptyPath, priv, []*x509.Certificate{cert}, false))
	info, err := VerifyFile(emptyPath, now)
	require.NoError(t, err)
	require.Equal(t, int64(0), info.PayloadSize)

	// Normal signed binary.
	inputPath := filepath.Join(dir, "renop")
	signedPath := filepath.Join(dir, "renop-signed")
	require.NoError(t, os.WriteFile(inputPath, []byte("executable body"), 0o755))
	require.NoError(t, SignFile(inputPath, signedPath, priv, []*x509.Certificate{cert}, false))
	signedBytes, err := os.ReadFile(signedPath)
	require.NoError(t, err)

	// Expired and not-yet-valid checks.
	_, err = VerifyFile(signedPath, now.Add(2*time.Hour))
	require.ErrorIs(t, err, ErrSignatureExpired)
	_, err = VerifyFile(signedPath, now.Add(-2*time.Hour))
	require.ErrorIs(t, err, ErrSignatureExpired)

	// Tampered payload byte must fail verification.
	tamperedPayload := append([]byte(nil), signedBytes...)
	tamperedPayload[0] ^= 0xff
	tamperedPath := filepath.Join(dir, "tampered-payload")
	require.NoError(t, os.WriteFile(tamperedPath, tamperedPayload, 0o755))
	_, err = VerifyFile(tamperedPath, now)
	require.ErrorIs(t, err, ErrInvalidSignature)

	// Tampered signing block size header mismatch must fail verification.
	tamperedHeader := append([]byte(nil), signedBytes...)
	origInfo, err := ExtractFromFile(signedPath)
	require.NoError(t, err)
	binary.LittleEndian.PutUint64(tamperedHeader[origInfo.PayloadSize:origInfo.PayloadSize+8], origInfo.BlockSize+1)
	badHeaderPath := filepath.Join(dir, "bad-header")
	require.NoError(t, os.WriteFile(badHeaderPath, tamperedHeader, 0o755))
	_, err = VerifyFile(badHeaderPath, now)
	require.ErrorIs(t, err, ErrInvalidSignature)

	// Tampered magic trailer is treated as not signed.
	badMagic := append([]byte(nil), signedBytes...)
	badMagic[len(badMagic)-1] ^= 1
	badMagicPath := filepath.Join(dir, "bad-magic")
	require.NoError(t, os.WriteFile(badMagicPath, badMagic, 0o755))
	_, err = VerifyFile(badMagicPath, now)
	require.ErrorIs(t, err, ErrNotSigned)

	// Tampered byte inside the v2 block must fail verification.
	badBlock := append([]byte(nil), signedBytes...)
	badBlock[int(origInfo.PayloadSize)+32] ^= 0x01
	badBlockPath := filepath.Join(dir, "bad-block")
	require.NoError(t, os.WriteFile(badBlockPath, badBlock, 0o755))
	_, err = VerifyFile(badBlockPath, now)
	require.ErrorIs(t, err, ErrInvalidSignature)
}

func TestVerifyUpdateFileChecksSignerConsistencyAndValidity(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir := t.TempDir()

	privA, certA, _, _, err := GenerateSelfSignedCert("ecdsa", "Signer A", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)
	privB, certB, _, _, err := GenerateSelfSignedCert("ecdsa", "Signer B", now.Add(-time.Hour), 24*time.Hour)
	require.NoError(t, err)

	currentPath := filepath.Join(dir, "current")
	candidateSamePath := filepath.Join(dir, "candidate-same")
	candidateOtherPath := filepath.Join(dir, "candidate-other")
	candidateUnsignedPath := filepath.Join(dir, "candidate-unsigned")
	candidateTamperedPath := filepath.Join(dir, "candidate-tampered")

	require.NoError(t, os.WriteFile(currentPath, []byte("renop v1"), 0o755))
	require.NoError(t, os.WriteFile(candidateSamePath, []byte("renop v2"), 0o755))
	require.NoError(t, os.WriteFile(candidateOtherPath, []byte("renop v2 evil"), 0o755))
	require.NoError(t, os.WriteFile(candidateUnsignedPath, []byte("renop v2 unsigned"), 0o755))

	require.NoError(t, SignFile(currentPath, currentPath, privA, []*x509.Certificate{certA}, false))
	require.NoError(t, SignFile(candidateSamePath, candidateSamePath, privA, []*x509.Certificate{certA}, false))
	require.NoError(t, SignFile(candidateOtherPath, candidateOtherPath, privB, []*x509.Certificate{certB}, false))

	// Same signer, valid signature -> accepted.
	info, err := VerifyUpdateFile(currentPath, candidateSamePath, now)
	require.NoError(t, err)
	require.Equal(t, certA.Raw, info.PrimaryCertificate().Raw)

	// Different signer -> ErrSignatureMismatch.
	_, err = VerifyUpdateFile(currentPath, candidateOtherPath, now)
	require.ErrorIs(t, err, ErrSignatureMismatch)

	// Unsigned candidate -> ErrNotSigned.
	_, err = VerifyUpdateFile(currentPath, candidateUnsignedPath, now)
	require.ErrorIs(t, err, ErrNotSigned)

	// Same signer, expired certificate -> ErrSignatureExpired.
	_, err = VerifyUpdateFile(currentPath, candidateSamePath, now.Add(48*time.Hour))
	require.ErrorIs(t, err, ErrSignatureExpired)

	// Same signer, tampered candidate payload -> ErrInvalidSignature.
	data, err := os.ReadFile(candidateSamePath)
	require.NoError(t, err)
	data[0] ^= 0xff
	require.NoError(t, os.WriteFile(candidateTamperedPath, data, 0o755))
	_, err = VerifyUpdateFile(currentPath, candidateTamperedPath, now)
	require.ErrorIs(t, err, ErrInvalidSignature)

	// Unsigned current binary -> ErrNotSigned.
	_, err = VerifyUpdateFile(candidateUnsignedPath, candidateSamePath, now)
	require.ErrorIs(t, err, ErrNotSigned)
}
