/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package artifactpolicy

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MoeForge/moego/base64"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zip"
	"github.com/stretchr/testify/require"
	"github.com/ulikunitz/xz"

	"renop/pkg/testutil"
)

func TestMavenZIPChecksEveryEntryAndBound(t *testing.T) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range []string{"first", "unused"} {
		entry, err := archive.Create(name)
		require.NoError(t, err)
		_, err = entry.Write([]byte("data"))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	body := buffer.Bytes()
	require.NoError(t, inspectMavenZIP(bytes.NewReader(body), int64(len(body)), 8, 2))
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(body), int64(len(body)), 7, 2), ErrDisallowed)
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(body), int64(len(body)), 8, 1), ErrDisallowed)
	broken := bytes.Clone(body)
	central := bytes.LastIndex(broken, []byte{'P', 'K', 1, 2})
	require.GreaterOrEqual(t, central, 0)
	broken[central+16] ^= 1
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(broken), int64(len(broken)), 8, 2), ErrDisallowed)
	trailing := append(bytes.Clone(body), []byte("hidden")...)
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(trailing), int64(len(trailing)), 8, 2), ErrDisallowed)
	truncated := body[:len(body)-1]
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(truncated), int64(len(truncated)), 8, 2), ErrDisallowed)

	buffer.Reset()
	archive = zip.NewWriter(&buffer)
	_, err := archive.Create("directory/")
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	body = buffer.Bytes()
	require.NoError(t, inspectMavenZIP(bytes.NewReader(body), int64(len(body)), 8, 1))
	broken = bytes.Clone(body)
	central = bytes.LastIndex(broken, []byte{'P', 'K', 1, 2})
	binary.LittleEndian.PutUint32(broken[central+24:central+28], 1)
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(broken), int64(len(broken)), 8, 1), ErrDisallowed)
}

func TestMavenZIPPreservesCompressedEmptyDirectories(t *testing.T) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	_, err := archive.Create("directory_")
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	body := bytes.ReplaceAll(buffer.Bytes(), []byte("directory_"), []byte("directory/"))
	parsed, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	require.NoError(t, err)
	require.Len(t, parsed.File, 1)
	require.Positive(t, parsed.File[0].CompressedSize64)
	require.NoError(t, inspectMavenZIP(bytes.NewReader(body), int64(len(body)), 8, 1))
	broken := bytes.Clone(body)
	central := bytes.LastIndex(broken, []byte{'P', 'K', 1, 2})
	broken[central+16] ^= 1
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(broken), int64(len(broken)), 8, 1), ErrDisallowed)
}

type mavenZIPAllocationProbe struct {
	*bytes.Reader
	centralOffset int64
	loadedIndex   bool
}

func (reader *mavenZIPAllocationProbe) ReadAt(buffer []byte, offset int64) (int, error) {
	if offset == reader.centralOffset && len(buffer) > 46 {
		reader.loadedIndex = true
	}
	return reader.Reader.ReadAt(buffer, offset)
}

func TestMavenZIPBoundsIndexBeforeAllocation(t *testing.T) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range []string{"first", "second", "third"} {
		_, err := archive.Create(name)
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	body := buffer.Bytes()
	end := len(body) - 22
	for _, declared := range []uint16{3, 0} {
		t.Run(string(rune('0'+declared)), func(t *testing.T) {
			contents := bytes.Clone(body)
			binary.LittleEndian.PutUint16(contents[end+8:end+10], declared)
			binary.LittleEndian.PutUint16(contents[end+10:end+12], declared)
			reader := &mavenZIPAllocationProbe{
				Reader:        bytes.NewReader(contents),
				centralOffset: int64(binary.LittleEndian.Uint32(contents[end+16 : end+20])),
			}
			require.ErrorIs(t, inspectMavenZIP(reader, int64(len(contents)), 8, 2), ErrDisallowed)
			require.False(t, reader.loadedIndex)
		})
	}
}

func TestMavenZIPDirectoryOffsetsAndZIP64(t *testing.T) {
	body := testutil.ZIP(t, "artifact.txt", []byte("data"))
	end := len(body) - 22
	for _, prefix := range []string{"", "#!/bin/sh\n"} {
		t.Run("prefix="+prefix, func(t *testing.T) {
			contents := append([]byte(prefix), body...)
			require.NoError(t, inspectMavenZIP(bytes.NewReader(contents), int64(len(contents)), 4, 1))
			if prefix != "" {
				binary.LittleEndian.PutUint32(contents[len(prefix)+end+16:len(prefix)+end+20],
					binary.LittleEndian.Uint32(body[end+16:end+20])+uint32(len(prefix)))
				central := bytes.Index(contents, []byte{'P', 'K', 1, 2})
				binary.LittleEndian.PutUint32(contents[central+42:central+46], uint32(len(prefix)))
				require.NoError(t, inspectMavenZIP(bytes.NewReader(contents), int64(len(contents)), 4, 1))
			}
		})
	}
	var record [56]byte
	binary.LittleEndian.PutUint32(record[:4], 0x06064b50)
	binary.LittleEndian.PutUint64(record[4:12], 44)
	binary.LittleEndian.PutUint64(record[24:32], 1)
	binary.LittleEndian.PutUint64(record[32:40], 1)
	binary.LittleEndian.PutUint64(record[40:48], uint64(binary.LittleEndian.Uint32(body[end+12:end+16])))
	binary.LittleEndian.PutUint64(record[48:56], uint64(binary.LittleEndian.Uint32(body[end+16:end+20])))
	var locator [20]byte
	binary.LittleEndian.PutUint32(locator[:4], 0x07064b50)
	binary.LittleEndian.PutUint64(locator[8:16], uint64(end))
	binary.LittleEndian.PutUint32(locator[16:20], 1)
	contents := append(bytes.Clone(body[:end]), record[:]...)
	contents = append(contents, locator[:]...)
	contents = append(contents, body[end:]...)
	classic := contents[len(contents)-22:]
	binary.LittleEndian.PutUint16(classic[8:10], 0xffff)
	binary.LittleEndian.PutUint16(classic[10:12], 0xffff)
	binary.LittleEndian.PutUint32(classic[12:16], 0xffffffff)
	binary.LittleEndian.PutUint32(classic[16:20], 0xffffffff)
	require.NoError(t, inspectMavenZIP(bytes.NewReader(contents), int64(len(contents)), 4, 1))
	broken := bytes.Clone(contents)
	binary.LittleEndian.PutUint64(broken[end+24:end+32], maxMavenArchiveEntries+1)
	binary.LittleEndian.PutUint64(broken[end+32:end+40], maxMavenArchiveEntries+1)
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(broken), int64(len(broken)), 4, 1), ErrDisallowed)
	broken = bytes.Clone(contents)
	binary.LittleEndian.PutUint64(broken[end+40:end+48], maxMavenZIPDirectoryBytes+1)
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(broken), int64(len(broken)), 4, 1), ErrDisallowed)
	broken = bytes.Clone(contents)
	binary.LittleEndian.PutUint64(broken[end+48:end+56], ^uint64(0))
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(broken), int64(len(broken)), 4, 1), ErrDisallowed)
}

func TestMavenZIPRejectsUnadvertisedIndexEntries(t *testing.T) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range []string{"first", "second"} {
		_, err := archive.Create(name)
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	body := buffer.Bytes()
	end := len(body) - 22
	first := bytes.Index(body, []byte{'P', 'K', 1, 2})
	second := bytes.LastIndex(body, []byte{'P', 'K', 1, 2})
	binary.LittleEndian.PutUint16(body[end+8:end+10], 1)
	binary.LittleEndian.PutUint16(body[end+10:end+12], 1)
	binary.LittleEndian.PutUint32(body[end+12:end+16], uint32(second-first))
	require.ErrorIs(t, inspectMavenZIP(bytes.NewReader(body), int64(len(body)), 4, 2), ErrDisallowed)
}

func TestMavenZIPBoundsBothOffsetCandidates(t *testing.T) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range []string{"first", "second", "third"} {
		_, err := archive.Create(name)
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	body := buffer.Bytes()
	end := len(body) - 22
	directorySize := int(binary.LittleEndian.Uint32(body[end+12 : end+16]))
	prefix := make([]byte, directorySize)
	binary.LittleEndian.PutUint32(prefix[:4], 0x02014b50)
	binary.LittleEndian.PutUint32(prefix[24:28], 0xffffffff)
	binary.LittleEndian.PutUint16(prefix[32:34], uint16(directorySize-46))
	contents := append(prefix, body...)
	end += len(prefix)
	binary.LittleEndian.PutUint16(contents[end+8:end+10], 1)
	binary.LittleEndian.PutUint16(contents[end+10:end+12], 1)
	binary.LittleEndian.PutUint32(contents[end+16:end+20], 0)
	reader := &mavenZIPAllocationProbe{
		Reader: bytes.NewReader(contents), centralOffset: int64(end - directorySize),
	}
	require.ErrorIs(t, inspectMavenZIP(reader, int64(len(contents)), 4, 2), ErrDisallowed)
	require.False(t, reader.loadedIndex)
}

func TestMavenTarCompressionAndCompleteTrailers(t *testing.T) {
	var raw bytes.Buffer
	archive := tar.NewWriter(&raw)
	require.NoError(t, archive.WriteHeader(&tar.Header{Name: "payload", Size: 4, Mode: 0644}))
	_, err := archive.Write([]byte("data"))
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	for _, suffix := range []string{".tar", ".tar.gz", ".tgz", ".tar.xz", ".tar.bz2"} {
		t.Run(suffix, func(t *testing.T) {
			var encoded bytes.Buffer
			var writer io.WriteCloser
			switch suffix {
			case ".tar.gz", ".tgz":
				writer = gzip.NewWriter(&encoded)
			case ".tar.xz":
				writer, err = xz.NewWriter(&encoded)
				require.NoError(t, err)
			case ".tar.bz2":
				body, err := base64.StdEncoding.DecodeString(testutil.Bzip2TARFixture)
				require.NoError(t, err)
				encoded.Write(body)
			default:
				encoded.Write(raw.Bytes())
			}
			if writer != nil {
				_, err := writer.Write(raw.Bytes())
				require.NoError(t, err)
				require.NoError(t, writer.Close())
			}
			staged := filepath.Join(t.TempDir(), "upload")
			require.NoError(t, os.WriteFile(staged, encoded.Bytes(), 0600))
			require.NoError(t, ValidateMavenUpload("artifact"+suffix, staged))
			broken := bytes.Clone(encoded.Bytes())
			if suffix == ".tar" {
				broken = broken[:len(broken)-512]
			} else {
				broken = broken[:len(broken)-4]
			}
			require.NoError(t, os.WriteFile(staged, broken, 0600))
			require.ErrorIs(t, ValidateMavenUpload("artifact"+suffix, staged), ErrDisallowed)
			if suffix == ".tar.gz" || suffix == ".tgz" {
				broken = bytes.Clone(encoded.Bytes())
				broken[len(broken)-8] ^= 1
				require.NoError(t, os.WriteFile(staged, broken, 0600))
				require.ErrorIs(t, ValidateMavenUpload("artifact"+suffix, staged), ErrDisallowed)
			}
		})
	}
}

func TestMavenMetadataSyntaxAndCompanionBoundaries(t *testing.T) {
	for _, contents := range [][]byte{
		[]byte("<project/>"), []byte("\xef\xbb\xbf<metadata/>"),
		[]byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><project>caf\xe9</project>"),
	} {
		require.NoError(t, inspectMavenXML(contents))
	}
	for _, contents := range []string{
		"<project>", "<project/><metadata/>", "text<project/>", "<project/>text",
		strings.Repeat("<item>", 257) + strings.Repeat("</item>", 257),
		"<!DOCTYPE project [<!ENTITY remote SYSTEM 'https://example.invalid/private'>]><project>&remote;</project>",
	} {
		require.ErrorIs(t, inspectMavenXML([]byte(contents)), ErrDisallowed)
	}
	staged := filepath.Join(t.TempDir(), "upload")
	for _, name := range []string{"artifact.jar.asc", "artifact.jar.sha256", "artifact.pom.asc.sha512"} {
		require.NoError(t, os.WriteFile(staged, []byte("companion bytes handled by its owner"), 0600))
		require.NoError(t, ValidateMavenUpload(name, staged))
	}
	for _, suffix := range []string{".json", ".module"} {
		require.NoError(t, os.WriteFile(staged, []byte(`{"formatVersion":"1.1"}`), 0600))
		require.NoError(t, ValidateMavenUpload("artifact"+suffix, staged))
		require.NoError(t, os.WriteFile(staged, []byte(`{"first":1}{"second":2}`), 0600))
		require.ErrorIs(t, ValidateMavenUpload("artifact"+suffix, staged), ErrDisallowed)
	}
}
