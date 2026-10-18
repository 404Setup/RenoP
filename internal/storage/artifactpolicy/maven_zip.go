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
	"bytes"
	"encoding/binary"
	"io"
	"strings"

	"github.com/klauspost/compress/zip"
)

const maxMavenZIPDirectoryBytes = 64 << 20

func inspectMavenZIP(reader io.ReaderAt, size, byteLimit int64, entryLimit int) error {
	if size < 22 || size > maxMavenArchiveBytes || byteLimit <= 0 || byteLimit > maxMavenArchiveBytes ||
		entryLimit <= 0 || entryLimit > maxMavenArchiveEntries {
		return ErrDisallowed
	}
	if err := inspectMavenZIPDirectory(reader, size, entryLimit); err != nil {
		return err
	}
	archive, err := zip.NewReader(reader, size)
	if err != nil || len(archive.File) > entryLimit {
		return ErrDisallowed
	}
	remaining := uint64(byteLimit)
	for _, entry := range archive.File {
		if entry.UncompressedSize64 > remaining {
			return ErrDisallowed
		}
		member := *entry
		if entry.FileInfo().IsDir() {
			if entry.UncompressedSize64 != 0 {
				return ErrDisallowed
			}
			if entry.CompressedSize64 == 0 {
				if entry.CRC32 != 0 {
					return ErrDisallowed
				}
				continue
			}
			member.Name = strings.TrimRight(member.Name, "/")
		}
		contents, err := member.Open()
		if err != nil {
			return ErrDisallowed
		}
		limited := &io.LimitedReader{R: contents, N: int64(remaining) + 1}
		count, readErr := io.Copy(io.Discard, limited)
		closeErr := contents.Close()
		if readErr != nil || closeErr != nil || limited.N <= 0 || uint64(count) != entry.UncompressedSize64 {
			return ErrDisallowed
		}
		remaining -= uint64(count)
	}
	return nil
}

func inspectMavenZIPDirectory(reader io.ReaderAt, size int64, entryLimit int) error {
	tailSize := min(size, 22+65535)
	tail := make([]byte, tailSize)
	if _, err := reader.ReadAt(tail, size-tailSize); err != nil {
		return err
	}
	endIndex := -1
	for offset := len(tail) - 22; offset >= 0; offset-- {
		if bytes.Equal(tail[offset:offset+4], []byte{'P', 'K', 5, 6}) &&
			offset+22+int(binary.LittleEndian.Uint16(tail[offset+20:offset+22])) == len(tail) {
			endIndex = offset
			break
		}
	}
	if endIndex < 0 {
		return ErrDisallowed
	}
	end := tail[endIndex : endIndex+22]
	if binary.LittleEndian.Uint16(end[4:6]) != 0 || binary.LittleEndian.Uint16(end[6:8]) != 0 ||
		binary.LittleEndian.Uint16(end[8:10]) != binary.LittleEndian.Uint16(end[10:12]) {
		return ErrDisallowed
	}
	endOffset := size - tailSize + int64(endIndex)
	records := uint64(binary.LittleEndian.Uint16(end[10:12]))
	directorySize := uint64(binary.LittleEndian.Uint32(end[12:16]))
	directoryOffset := uint64(binary.LittleEndian.Uint32(end[16:20]))
	zip64 := false
	var locator [20]byte
	if endOffset >= int64(len(locator)) {
		if _, err := reader.ReadAt(locator[:], endOffset-int64(len(locator))); err != nil {
			return ErrDisallowed
		}
		if (records == 0xffff || directorySize == 0xffffffff || directoryOffset == 0xffffffff) &&
			binary.LittleEndian.Uint32(locator[:4]) == 0x07064b50 {
			if binary.LittleEndian.Uint32(locator[4:8]) != 0 || binary.LittleEndian.Uint32(locator[16:20]) != 1 {
				return ErrDisallowed
			}
			recordOffset := binary.LittleEndian.Uint64(locator[8:16])
			if endOffset < 76 || recordOffset > uint64(endOffset-76) {
				return ErrDisallowed
			}
			var record [56]byte
			if _, err := reader.ReadAt(record[:], int64(recordOffset)); err != nil {
				return ErrDisallowed
			}
			if binary.LittleEndian.Uint32(record[:4]) != 0x06064b50 ||
				binary.LittleEndian.Uint64(record[4:12]) != uint64(endOffset-20)-recordOffset-12 ||
				binary.LittleEndian.Uint32(record[16:20]) != 0 || binary.LittleEndian.Uint32(record[20:24]) != 0 ||
				binary.LittleEndian.Uint64(record[24:32]) != binary.LittleEndian.Uint64(record[32:40]) {
				return ErrDisallowed
			}
			records = binary.LittleEndian.Uint64(record[32:40])
			directorySize = binary.LittleEndian.Uint64(record[40:48])
			directoryOffset = binary.LittleEndian.Uint64(record[48:56])
			endOffset = int64(recordOffset)
			zip64 = true
		}
	}
	if records > uint64(entryLimit) || directorySize > maxMavenZIPDirectoryBytes ||
		directorySize > uint64(endOffset) || directoryOffset > uint64(endOffset)-directorySize {
		return ErrDisallowed
	}
	relativeStart := endOffset - int64(directorySize)
	start := relativeStart
	var header [46]byte
	if directorySize >= uint64(len(header)) && uint64(start) > directoryOffset {
		if _, err := reader.ReadAt(header[:], int64(directoryOffset)); err != nil {
			return ErrDisallowed
		}
		if binary.LittleEndian.Uint32(header[:4]) == 0x02014b50 {
			start = int64(directoryOffset)
		}
	}
	if start != relativeStart {
		if err := boundMavenZIPDirectoryScan(reader, relativeStart, endOffset, entryLimit); err != nil {
			return err
		}
	}
	stop := start + int64(directorySize)
	count := 0
	for offset := start; offset < stop; {
		remaining := stop - offset
		if remaining < 6 {
			return ErrDisallowed
		}
		if _, err := reader.ReadAt(header[:min(int64(len(header)), remaining)], offset); err != nil {
			return ErrDisallowed
		}
		if binary.LittleEndian.Uint32(header[:4]) == 0x05054b50 &&
			int64(binary.LittleEndian.Uint16(header[4:6]))+6 == remaining {
			break
		}
		if remaining < int64(len(header)) || binary.LittleEndian.Uint32(header[:4]) != 0x02014b50 || count >= entryLimit {
			return ErrDisallowed
		}
		length := int64(len(header)) + int64(binary.LittleEndian.Uint16(header[28:30])) +
			int64(binary.LittleEndian.Uint16(header[30:32])) + int64(binary.LittleEndian.Uint16(header[32:34]))
		if length > remaining {
			return ErrDisallowed
		}
		count++
		offset += length
	}
	if zip64 && uint64(count) != records || !zip64 && uint16(count) != uint16(records) {
		return ErrDisallowed
	}
	if _, err := reader.ReadAt(header[:4], stop); err != nil || binary.LittleEndian.Uint32(header[:4]) == 0x02014b50 {
		return ErrDisallowed
	}
	return nil
}

func boundMavenZIPDirectoryScan(reader io.ReaderAt, start, stop int64, entryLimit int) error {
	var header [46]byte
	count := 0
	for offset := start; offset < stop; {
		remaining := stop - offset
		if remaining < 4 {
			return nil
		}
		if _, err := reader.ReadAt(header[:min(int64(len(header)), remaining)], offset); err != nil {
			return ErrDisallowed
		}
		if binary.LittleEndian.Uint32(header[:4]) != 0x02014b50 {
			return nil
		}
		if remaining < int64(len(header)) || count >= entryLimit {
			return ErrDisallowed
		}
		length := int64(len(header)) + int64(binary.LittleEndian.Uint16(header[28:30])) +
			int64(binary.LittleEndian.Uint16(header[30:32])) + int64(binary.LittleEndian.Uint16(header[32:34]))
		if length > remaining {
			return ErrDisallowed
		}
		count++
		offset += length
	}
	var signature [4]byte
	if _, err := reader.ReadAt(signature[:], stop); err != nil || binary.LittleEndian.Uint32(signature[:]) == 0x02014b50 {
		return ErrDisallowed
	}
	return nil
}
