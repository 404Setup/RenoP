/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package app

import (
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"
	"time"

	"renop/pkg/apksign"

	"github.com/stretchr/testify/require"
)

func TestVerifyExecutableSignature(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir := t.TempDir()
	bin := filepath.Join(dir, "renop")
	require.NoError(t, os.WriteFile(bin, []byte("renop startup fixture"), 0o755))

	// Unsigned executable must fail startup check.
	err := verifyExecutableSignature(bin, now)
	require.ErrorIs(t, err, apksign.ErrNotSigned)

	// Validly signed executable must pass.
	priv, cert, _, _, err := apksign.GenerateSelfSignedCert("ecdsa", "RenoP Startup Test", now.Add(-time.Hour), 2*time.Hour)
	require.NoError(t, err)
	require.NoError(t, apksign.SignFile(bin, bin, priv, []*x509.Certificate{cert}, false))
	require.NoError(t, verifyExecutableSignature(bin, now))

	// Expired signature must fail startup check.
	err = verifyExecutableSignature(bin, now.Add(3*time.Hour))
	require.ErrorIs(t, err, apksign.ErrSignatureExpired)

	// Tampered binary must fail startup check.
	data, err := os.ReadFile(bin)
	require.NoError(t, err)
	data[0] ^= 0xff
	tampered := filepath.Join(dir, "renop-tampered")
	require.NoError(t, os.WriteFile(tampered, data, 0o755))
	err = verifyExecutableSignature(tampered, now)
	require.ErrorIs(t, err, apksign.ErrInvalidSignature)
}
