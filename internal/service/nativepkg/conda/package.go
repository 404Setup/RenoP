/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package conda implements Conda channel metadata without extracting package files.
package conda

import (
	"archive/tar"
	"compress/bzip2"
	"crypto/md5"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"path"
	"renop/internal/storage/artifactpolicy"
	"renop/pkg/hex"
	"strings"

	"github.com/klauspost/compress/zip"

	"github.com/goccy/go-json"
	"github.com/klauspost/compress/zstd"
)

const (
	MaxPackageBytes         = int64(8 << 30)
	maxMetadataBytes        = 1 << 20
	maxMetadataArchiveBytes = 64 << 20
)

var ErrInvalidPackage = errors.New("invalid Conda package metadata")

type Package struct {
	Filename string
	Record   map[string]json.RawMessage
}

// ReadPackage supports .tar.bz2 and .conda containers without extracting their contents.
func ReadPackage(reader io.ReaderAt, size int64, filename string) (*Package, error) {
	if size <= 0 || size > MaxPackageBytes || path.Base(filename) != filename {
		return nil, ErrInvalidPackage
	}
	var data []byte
	var err error
	switch {
	case strings.HasSuffix(filename, ".tar.bz2"):
		data, err = readIndex(bzip2.NewReader(io.NewSectionReader(reader, 0, size)), MaxPackageBytes, 100000)
	case strings.HasSuffix(filename, ".conda"):
		data, err = readCondaIndex(reader, size)
	default:
		return nil, ErrInvalidPackage
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPackage, err)
	}
	var record map[string]json.RawMessage
	if err := json.UnmarshalOf(data, &record); err != nil || len(record) == 0 {
		return nil, ErrInvalidPackage
	}
	for _, field := range []string{"name", "version", "build"} {
		var value string
		if json.UnmarshalOf(record[field], &value) != nil || value == "" || len(value) > 1024 || strings.ContainsAny(value, "\x00\r\n/\\") {
			return nil, ErrInvalidPackage
		}
	}
	var buildNumber int64
	if json.UnmarshalOf(record["build_number"], &buildNumber) != nil || buildNumber < 0 {
		return nil, ErrInvalidPackage
	}
	for _, field := range []string{"depends", "constrains"} {
		if raw, ok := record[field]; ok {
			var values []string
			if json.UnmarshalOf(raw, &values) != nil || len(values) > 4096 {
				return nil, ErrInvalidPackage
			}
		}
	}
	md5Hash, shaHash := md5.New(), sha256.New()
	n, err := io.Copy(io.MultiWriter(md5Hash, shaHash), io.NewSectionReader(reader, 0, size))
	if err != nil || n != size {
		return nil, ErrInvalidPackage
	}
	setRecordField(record, "size", size)
	setRecordField(record, "md5", hex.EncodeToString(md5Hash.Sum(nil)))
	setRecordField(record, "sha256", hex.EncodeToString(shaHash.Sum(nil)))
	return &Package{Filename: filename, Record: record}, nil
}

func setRecordField(record map[string]json.RawMessage, field string, value any) {
	record[field], _ = json.MarshalOf(value)
}

func readCondaIndex(reader io.ReaderAt, size int64) ([]byte, error) {
	archive, err := zip.NewReader(reader, size)
	if err != nil || len(archive.File) > 16 {
		return nil, ErrInvalidPackage
	}
	var index []byte
	infoFound, payloadFound, metadataFound := false, false, false
	seen := make(map[string]bool, len(archive.File))
	remaining := uint64(MaxPackageBytes)
	for _, file := range archive.File {
		if file.Name == "" || file.Name == "." || file.Name == ".." || path.Base(file.Name) != file.Name || strings.ContainsAny(file.Name, ":\\\x00\r\n") || seen[file.Name] || file.UncompressedSize64 > remaining {
			return nil, ErrInvalidPackage
		}
		remaining -= file.UncompressedSize64
		seen[file.Name] = true
		compressed, err := file.Open()
		if err != nil {
			return nil, err
		}
		inspectErr := func() error {
			switch {
			case file.Name == "metadata.json":
				if metadataFound || file.UncompressedSize64 > maxMetadataBytes {
					return ErrInvalidPackage
				}
				metadata, err := io.ReadAll(io.LimitReader(compressed, maxMetadataBytes+1))
				var format struct {
					Version int `json:"conda_pkg_format_version"`
				}
				if err != nil || len(metadata) > maxMetadataBytes || json.UnmarshalOf(metadata, &format) != nil || format.Version != 2 {
					return ErrInvalidPackage
				}
				metadataFound = true
			case strings.HasPrefix(file.Name, "info-") && strings.HasSuffix(file.Name, ".tar.zst"):
				if infoFound || file.UncompressedSize64 > maxMetadataArchiveBytes {
					return ErrInvalidPackage
				}
				infoFound = true
				index, err = readZstdTar(compressed, maxMetadataArchiveBytes, true)
				if err != nil {
					return err
				}
			case strings.HasPrefix(file.Name, "pkg-") && strings.HasSuffix(file.Name, ".tar.zst"):
				if payloadFound {
					return ErrInvalidPackage
				}
				payloadFound = true
				if _, err := readZstdTar(compressed, MaxPackageBytes, false); err != nil {
					return err
				}
			default:
				if _, err := io.Copy(io.Discard, io.LimitReader(compressed, MaxPackageBytes+1)); err != nil {
					return err
				}
			}
			_, err := io.Copy(io.Discard, compressed)
			return err
		}()
		if err := errors.Join(inspectErr, compressed.Close()); err != nil {
			return nil, err
		}
	}
	if !infoFound || !payloadFound || !metadataFound {
		return nil, ErrInvalidPackage
	}
	return index, nil
}

func readZstdTar(reader io.Reader, byteLimit int64, metadata bool) ([]byte, error) {
	decoder, err := zstd.NewReader(reader, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxMetadataArchiveBytes))
	if err != nil {
		return nil, err
	}
	defer decoder.Close()
	if metadata {
		return readIndex(decoder, byteLimit, 4096)
	}
	return nil, artifactpolicy.InspectTarArchive(decoder, byteLimit, 100000, nil)
}

func readIndex(reader io.Reader, byteLimit int64, entryLimit int) ([]byte, error) {
	var index []byte
	err := artifactpolicy.InspectTarArchive(reader, byteLimit, entryLimit, func(header *tar.Header, archive *tar.Reader) error {
		if strings.TrimPrefix(header.Name, "./") == "info/index.json" {
			if index != nil || !header.FileInfo().Mode().IsRegular() || header.Size <= 0 || header.Size > maxMetadataBytes {
				return ErrInvalidPackage
			}
			var err error
			index, err = io.ReadAll(archive)
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if index == nil {
		return nil, ErrInvalidPackage
	}
	return index, nil
}
