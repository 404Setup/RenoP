/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package apt

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"testing"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"
	"github.com/ulikunitz/xz"
	"github.com/ulikunitz/xz/lzma"
)

func TestDebRejectsUnreadArchiveIntegrityFailures(t *testing.T) {
	for _, scenario := range []string{"checksum", "trailing tar", "duplicate control", "truncated tar"} {
		t.Run(scenario, func(t *testing.T) {
			var raw bytes.Buffer
			archive := tar.NewWriter(&raw)
			control := []byte("Package: example\nVersion: 1\nArchitecture: amd64\n")
			entries := 1
			if scenario == "duplicate control" {
				entries++
			}
			for range entries {
				require.NoError(t, archive.WriteHeader(&tar.Header{Name: "./control", Mode: 0644, Size: int64(len(control))}))
				_, err := archive.Write(control)
				require.NoError(t, err)
			}
			require.NoError(t, archive.Close())
			contents := raw.Bytes()
			if scenario == "trailing tar" {
				contents = append(contents, raw.Bytes()...)
			}
			if scenario == "truncated tar" {
				contents = contents[:len(contents)-1025]
			}
			var compressed bytes.Buffer
			encoder := gzip.NewWriter(&compressed)
			_, err := encoder.Write(contents)
			require.NoError(t, err)
			require.NoError(t, encoder.Close())
			if scenario == "checksum" {
				compressed.Bytes()[compressed.Len()-8] ^= 1
			}
			_, err = readControl(bytes.NewReader(compressed.Bytes()), int64(compressed.Len()), ".gz")
			require.Error(t, err)
		})
	}
	for _, scenario := range []string{"payload", "incomplete member"} {
		t.Run(scenario, func(t *testing.T) {
			body := testDeb(t, ".gz", "Package: example\nVersion: 1\nArchitecture: amd64\n")
			if scenario == "payload" {
				body[len(body)-1] = 1
			} else {
				body = append(body, []byte("incomplete ar header")...)
			}
			_, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example.deb")
			require.Error(t, err)
		})
	}
}

func TestDebPayloadCompressionAndFutureMembers(t *testing.T) {
	for _, extension := range []string{"", ".gz", ".xz", ".zst", ".lzma"} {
		t.Run(extension, func(t *testing.T) {
			var encoded bytes.Buffer
			var encoder io.WriteCloser
			var err error
			switch extension {
			case "":
				encoder = nopWriteCloser{&encoded}
			case ".gz":
				encoder = gzip.NewWriter(&encoded)
			case ".xz":
				encoder, err = xz.NewWriter(&encoded)
			case ".zst":
				encoder, err = zstd.NewWriter(&encoded, zstd.WithEncoderConcurrency(1))
			case ".lzma":
				encoder, err = lzma.NewWriter(&encoded)
			}
			require.NoError(t, err)
			archive := tar.NewWriter(encoder)
			require.NoError(t, archive.WriteHeader(&tar.Header{Name: "usr/bin/example", Linkname: "example-real", Typeflag: tar.TypeSymlink, Mode: 0755}))
			require.NoError(t, archive.WriteHeader(&tar.Header{Name: "usr/bin/example-real", Mode: 0755, Size: 3}))
			_, err = archive.Write([]byte("exe"))
			require.NoError(t, err)
			require.NoError(t, archive.Close())
			require.NoError(t, encoder.Close())
			body := testDebWithPayload(t, ".gz", "Package: example\nVersion: 1\nArchitecture: amd64\n", extension, encoded.Bytes())
			var future bytes.Buffer
			future.Write(body)
			fmt.Fprintf(&future, "%-16s%-12d%-6d%-6d%-8o%-10d`\n", "future-member", 0, 0, 0, 0644, 4)
			future.WriteString("data")
			_, err = ReadPackage(bytes.NewReader(future.Bytes()), int64(future.Len()), "example.deb")
			require.NoError(t, err)
			if extension == ".gz" || extension == ".zst" || extension == ".xz" {
				corrupt := bytes.Clone(encoded.Bytes())
				corrupt[len(corrupt)-1] ^= 1
				invalid := testDebWithPayload(t, ".gz", "Package: example\nVersion: 1\nArchitecture: amd64\n", extension, corrupt)
				_, err = ReadPackage(bytes.NewReader(invalid), int64(len(invalid)), "example.deb")
				require.Error(t, err)
			}
		})
	}
}
