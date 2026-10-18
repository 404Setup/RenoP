/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package conda

import (
	"archive/tar"
	"bytes"
	"io"
	"testing"

	"github.com/klauspost/compress/zip"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"
)

func TestCondaRejectsUnreadArchiveIntegrityFailures(t *testing.T) {
	for _, scenario := range []string{"checksum", "zip checksum", "trailing tar", "duplicate metadata", "truncated tar"} {
		t.Run(scenario, func(t *testing.T) {
			var raw bytes.Buffer
			archive := tar.NewWriter(&raw)
			metadata := []byte(`{"name":"example","version":"1.0","build":"0","build_number":0}`)
			entries := 1
			if scenario == "duplicate metadata" {
				entries++
			}
			for range entries {
				require.NoError(t, archive.WriteHeader(&tar.Header{Name: "info/index.json", Mode: 0644, Size: int64(len(metadata))}))
				_, err := archive.Write(metadata)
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
			encoder, err := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1), zstd.WithEncoderCRC(true))
			require.NoError(t, err)
			compressed := encoder.EncodeAll(contents, nil)
			encoder.Close()
			if scenario == "checksum" {
				compressed[len(compressed)-1] ^= 1
			}
			var body bytes.Buffer
			container := zip.NewWriter(&body)
			member, err := container.CreateHeader(&zip.FileHeader{Name: "info-example.tar.zst", Method: zip.Store})
			require.NoError(t, err)
			_, err = member.Write(compressed)
			require.NoError(t, err)
			member, err = container.Create("metadata.json")
			require.NoError(t, err)
			_, err = member.Write([]byte(`{"conda_pkg_format_version":2}`))
			require.NoError(t, err)
			member, err = container.CreateHeader(&zip.FileHeader{Name: "pkg-example.tar.zst", Method: zip.Store})
			require.NoError(t, err)
			payloadEncoder, err := zstd.NewWriter(member, zstd.WithEncoderConcurrency(1))
			require.NoError(t, err)
			payloadArchive := tar.NewWriter(payloadEncoder)
			require.NoError(t, payloadArchive.Close())
			require.NoError(t, payloadEncoder.Close())
			require.NoError(t, container.Close())
			if scenario == "zip checksum" {
				central := bytes.Index(body.Bytes(), []byte{'P', 'K', 1, 2})
				require.NotEqual(t, -1, central)
				body.Bytes()[central+16] ^= 1
			}
			_, err = ReadPackage(bytes.NewReader(body.Bytes()), int64(body.Len()), "example-1.0-0.conda")
			require.Error(t, err)
		})
	}
}

func TestCondaPayloadAndContainerStructure(t *testing.T) {
	valid := testPackage(t, `{"name":"example","version":"1.0","build":"0","build_number":0}`)
	for _, scenario := range []string{"valid", "payload checksum", "missing payload", "missing metadata", "wrong format", "duplicate payload", "invalid member path", "extra member"} {
		t.Run(scenario, func(t *testing.T) {
			original, err := zip.NewReader(bytes.NewReader(valid), int64(len(valid)))
			require.NoError(t, err)
			var buffer bytes.Buffer
			container := zip.NewWriter(&buffer)
			for _, file := range original.File {
				if scenario == "missing payload" && file.Name == "pkg-example-1.0-0.tar.zst" || scenario == "missing metadata" && file.Name == "metadata.json" {
					continue
				}
				reader, err := file.Open()
				require.NoError(t, err)
				contents, err := io.ReadAll(reader)
				require.NoError(t, err)
				require.NoError(t, reader.Close())
				if scenario == "payload checksum" && file.Name == "pkg-example-1.0-0.tar.zst" {
					contents[len(contents)-1] ^= 1
				}
				if scenario == "wrong format" && file.Name == "metadata.json" {
					contents = []byte(`{"conda_pkg_format_version":1}`)
				}
				member, err := container.CreateHeader(&zip.FileHeader{Name: file.Name, Method: zip.Store})
				require.NoError(t, err)
				_, err = member.Write(contents)
				require.NoError(t, err)
				if scenario == "duplicate payload" && file.Name == "pkg-example-1.0-0.tar.zst" {
					member, err = container.CreateHeader(&zip.FileHeader{Name: "pkg-another.tar.zst", Method: zip.Store})
					require.NoError(t, err)
					_, err = member.Write(contents)
					require.NoError(t, err)
				}
			}
			if scenario == "invalid member path" || scenario == "extra member" {
				name := "readme.txt"
				if scenario == "invalid member path" {
					name = "../escape"
				}
				member, err := container.Create(name)
				require.NoError(t, err)
				_, err = member.Write([]byte("data"))
				require.NoError(t, err)
			}
			require.NoError(t, container.Close())
			_, err = ReadPackage(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()), "example-1.0-0.conda")
			if scenario == "valid" || scenario == "extra member" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
