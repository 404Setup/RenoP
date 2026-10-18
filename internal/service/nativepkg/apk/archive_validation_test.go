/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package apk

import (
	"archive/tar"
	"bytes"
	"testing"

	"github.com/klauspost/compress/gzip"
	"github.com/stretchr/testify/require"
)

func apkTarFragment(t *testing.T, name, contents string) []byte {
	t.Helper()
	var raw bytes.Buffer
	archive := tar.NewWriter(&raw)
	require.NoError(t, archive.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(contents))}))
	_, err := archive.Write([]byte(contents))
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	var encoded bytes.Buffer
	compressed := gzip.NewWriter(&encoded)
	_, err = compressed.Write(raw.Bytes()[:raw.Len()-1024])
	require.NoError(t, err)
	require.NoError(t, compressed.Close())
	return encoded.Bytes()
}

func TestAPKRejectsUnreadPayloadIntegrityFailures(t *testing.T) {
	for _, scenario := range []string{"checksum", "truncated gzip", "trailing gzip", "garbage", "duplicate metadata", "missing terminator"} {
		t.Run(scenario, func(t *testing.T) {
			control := testSegment(t, ".PKGINFO", "pkgname = example\npkgver = 1.0-r0\narch = x86_64\n")
			payload := testSegment(t, "usr/bin/example", "payload")
			switch scenario {
			case "checksum":
				payload[len(payload)-8] ^= 1
			case "truncated gzip":
				payload = payload[:len(payload)-4]
			case "trailing gzip":
				payload = append(payload, testSegment(t, "hidden", "archive")...)
			case "garbage":
				payload = append(payload, []byte("garbage")...)
			case "duplicate metadata":
				payload = testSegment(t, ".PKGINFO", "pkgname = different\npkgver = 1.0-r0\narch = x86_64\n")
			case "missing terminator":
				payload = apkTarFragment(t, "usr/bin/example", "payload")
			}
			body := append(control, payload...)
			_, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example-1.0-r0.apk")
			require.Error(t, err)
		})
	}
}

func TestAPKRetainsSignatureAndControlTarFragments(t *testing.T) {
	signature := apkTarFragment(t, ".SIGN.RSA.example.rsa.pub", "signature")
	control := apkTarFragment(t, ".PKGINFO", "pkgname = example\npkgver = 1.0-r0\narch = x86_64\n")
	payload := testSegment(t, "usr/bin/example", "payload")
	body := append(append(signature, control...), payload...)
	parsed, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example-1.0-r0.apk")
	require.NoError(t, err)
	require.Equal(t, "example", parsed.Fields["P"])
}
