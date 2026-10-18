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
	"errors"
	"io"
	"math"
)

var ErrArchiveTooLarge = errors.New("archive exceeds the unpacked size limit")
var ErrArchiveTrailingData = errors.New("archive contains non-padding trailing data")
var ErrArchiveTooManyEntries = errors.New("archive exceeds the entry limit")

type tarPaddingWriter struct{}

func (tarPaddingWriter) Write(contents []byte) (int, error) {
	for _, value := range contents {
		if value != 0 {
			return 0, ErrArchiveTrailingData
		}
	}
	return len(contents), nil
}

func FinishTarArchive(reader *io.LimitedReader) error {
	if reader.N <= 0 {
		return ErrArchiveTooLarge
	}
	_, err := io.Copy(tarPaddingWriter{}, reader)
	if reader.N <= 0 {
		return ErrArchiveTooLarge
	}
	return err
}

func InspectTarArchive(reader io.Reader, byteLimit int64, entryLimit int, inspect func(*tar.Header, *tar.Reader) error) error {
	return inspectTar(reader, byteLimit, entryLimit, inspect, true)
}

func InspectTarFragment(reader io.Reader, byteLimit int64, entryLimit int, inspect func(*tar.Header, *tar.Reader) error) error {
	return inspectTar(reader, byteLimit, entryLimit, inspect, false)
}

func inspectTar(reader io.Reader, byteLimit int64, entryLimit int, inspect func(*tar.Header, *tar.Reader) error, requireTerminator bool) error {
	if reader == nil || byteLimit <= 0 || byteLimit == math.MaxInt64 || entryLimit <= 0 {
		return ErrArchiveTooLarge
	}
	limited := &io.LimitedReader{R: reader, N: byteLimit + 1}
	archive := tar.NewReader(limited)
	logicalRemaining := byteLimit
	for entries := 0; ; entries++ {
		beforeNext := limited.N
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			if requireTerminator && beforeNext-limited.N < 1024 {
				return io.ErrUnexpectedEOF
			}
			return FinishTarArchive(limited)
		}
		if err != nil {
			if limited.N <= 0 {
				return ErrArchiveTooLarge
			}
			return err
		}
		if entries >= entryLimit {
			return ErrArchiveTooManyEntries
		}
		if header.Size < 0 || header.Size > logicalRemaining {
			return ErrArchiveTooLarge
		}
		logicalRemaining -= header.Size
		if inspect != nil {
			if err := inspect(header, archive); err != nil {
				return err
			}
		}
		if _, err := io.Copy(io.Discard, archive); err != nil {
			if limited.N <= 0 {
				return ErrArchiveTooLarge
			}
			return err
		}
	}
}
