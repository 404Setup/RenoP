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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRenopSignCLIEndToEnd(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "signing.key.pem")
	certPath := filepath.Join(dir, "signing.cert.pem")
	otherKeyPath := filepath.Join(dir, "other.key.pem")
	otherCertPath := filepath.Join(dir, "other.cert.pem")
	extractedCertPath := filepath.Join(dir, "extracted.cert.pem")

	require.NoError(t, run([]string{"keygen", "-key", keyPath, "-cert", certPath, "-alg", "ecdsa", "-days", "30"}))
	require.Error(t, run([]string{"keygen", "-key", keyPath, "-cert", certPath}))
	require.NoError(t, run([]string{"keygen", "-key", otherKeyPath, "-cert", otherCertPath, "-alg", "ed25519", "-days", "30"}))

	binA := filepath.Join(dir, "renop-v1")
	binB := filepath.Join(dir, "renop-v2")
	binOther := filepath.Join(dir, "renop-other")
	require.NoError(t, os.WriteFile(binA, []byte("binary version 1"), 0o755))
	require.NoError(t, os.WriteFile(binB, []byte("binary version 2"), 0o755))
	require.NoError(t, os.WriteFile(binOther, []byte("binary other"), 0o755))

	require.NoError(t, run([]string{"sign", "-in", binA, "-key", keyPath, "-cert", certPath}))
	require.NoError(t, run([]string{"sign", "-in", binB, "-key", keyPath, "-cert", certPath}))
	require.NoError(t, run([]string{"sign", "-in", binOther, "-key", otherKeyPath, "-cert", otherCertPath}))

	require.NoError(t, run([]string{"verify", "-in", binA, "-cert", certPath, "-json"}))
	require.Error(t, run([]string{"verify", "-in", binA, "-cert", otherCertPath}))

	require.NoError(t, run([]string{"info", "-in", binA, "-out-cert", extractedCertPath}))
	origCert, err := os.ReadFile(certPath)
	require.NoError(t, err)
	gotCert, err := os.ReadFile(extractedCertPath)
	require.NoError(t, err)
	require.Equal(t, origCert, gotCert)

	require.NoError(t, run([]string{"compare", "-current", binA, "-candidate", binB}))
	require.Error(t, run([]string{"compare", "-current", binA, "-candidate", binOther}))

	require.NoError(t, run([]string{"strip", "-in", binB}))
	require.Error(t, run([]string{"verify", "-in", binB}))
}
