/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package rpm

import (
	"bytes"
	"compress/bzip2"
	"encoding/binary"
	"io"
	"strconv"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz/lzma"

	"renop/internal/storage/artifactpolicy"
)

const maxPayloadBytes = 8 << 30
const maxPayloadEntries = 100000
const maxPayloadDictionary = 64 << 20

func inspectPayload(reader io.ReaderAt, size int64, metadata *header) error {
	formats, err := metadata.strings(1124)
	if err != nil || len(formats) > 1 || len(formats) == 1 && formats[0] != "cpio" {
		return ErrInvalidPackage
	}
	compressors, err := metadata.strings(1125)
	if err != nil || len(compressors) > 1 {
		return ErrInvalidPackage
	}
	raw := io.NewSectionReader(reader, metadata.end, size-metadata.end)
	var prefix [13]byte
	count, err := raw.ReadAt(prefix[:], 0)
	if err != nil && err != io.EOF {
		return err
	}
	compressor := "none"
	if len(compressors) == 1 {
		compressor = compressors[0]
	} else if count >= 6 {
		switch {
		case bytes.Equal(prefix[:2], []byte{0x1f, 0x8b}):
			compressor = "gzip"
		case bytes.Equal(prefix[:3], []byte("BZh")):
			compressor = "bzip2"
		case bytes.Equal(prefix[:6], []byte{0xfd, '7', 'z', 'X', 'Z', 0}):
			compressor = "xz"
		case bytes.Equal(prefix[:4], []byte{0x28, 0xb5, 0x2f, 0xfd}):
			compressor = "zstd"
		}
	}
	var decoded io.Reader = raw
	switch compressor {
	case "none":
	case "gzip":
		decoder, err := gzip.NewReader(raw)
		if err != nil {
			return ErrInvalidPackage
		}
		defer decoder.Close()
		decoded = decoder
	case "bzip2":
		decoded = bzip2.NewReader(raw)
	case "xz":
		decoded, err = artifactpolicy.OpenXZ(raw, raw.Size(), maxPayloadBytes)
		if err != nil {
			return ErrInvalidPackage
		}
	case "lzma":
		if count != len(prefix) || binary.LittleEndian.Uint32(prefix[1:5]) > maxPayloadDictionary {
			return ErrInvalidPackage
		}
		decoded, err = (lzma.ReaderConfig{DictCap: maxPayloadDictionary}).NewReader(raw)
		if err != nil {
			return ErrInvalidPackage
		}
	case "zstd":
		decoder, err := zstd.NewReader(raw, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxPayloadDictionary))
		if err != nil {
			return ErrInvalidPackage
		}
		defer decoder.Close()
		decoded = decoder
	default:
		return ErrInvalidPackage
	}
	if err := inspectCPIO(decoded, metadata, maxPayloadBytes, maxPayloadEntries); err != nil {
		return ErrInvalidPackage
	}
	return nil
}

func inspectCPIO(reader io.Reader, metadata *header, byteLimit int64, entryLimit int) error {
	if byteLimit <= 0 || byteLimit > maxPayloadBytes || entryLimit <= 0 {
		return ErrInvalidPackage
	}
	limited := &io.LimitedReader{R: reader, N: byteLimit + 1}
	var strippedSizes []uint64
	seen := make(map[uint64]bool)
	for entries := 0; ; entries++ {
		if err := skipCPIOPadding(limited, byteLimit); err != nil {
			return err
		}
		var magic [6]byte
		if _, err := io.ReadFull(limited, magic[:]); err != nil {
			return err
		}
		var length, checksum uint64
		crc := false
		trailer := false
		switch string(magic[:]) {
		case "070701", "070702":
			var physical [104]byte
			if _, err := io.ReadFull(limited, physical[:]); err != nil {
				return err
			}
			var fields [13]uint64
			for index := range fields {
				value, err := cpioNumber(physical[index*8 : (index+1)*8])
				if err != nil {
					return err
				}
				fields[index] = value
			}
			length, checksum = fields[6], fields[12]
			nameSize := fields[11]
			if nameSize < 2 || nameSize > 4096 {
				return ErrInvalidPackage
			}
			name := make([]byte, nameSize)
			if _, err := io.ReadFull(limited, name); err != nil {
				return err
			}
			if name[len(name)-1] != 0 || bytes.IndexByte(name[:len(name)-1], 0) >= 0 {
				return ErrInvalidPackage
			}
			trailer = string(name[:len(name)-1]) == "TRAILER!!!"
			crc = string(magic[:]) == "070702"
			if !crc && checksum != 0 || trailer && (length != 0 || checksum != 0) {
				return ErrInvalidPackage
			}
		case "07070X":
			var physical [8]byte
			if _, err := io.ReadFull(limited, physical[:]); err != nil {
				return err
			}
			index, err := cpioNumber(physical[:])
			if err != nil {
				return err
			}
			trailer = index == 0xffffffff
			if !trailer {
				if strippedSizes == nil {
					strippedSizes, err = strippedPayloadSizes(metadata)
					if err != nil {
						return err
					}
				}
				if index >= uint64(len(strippedSizes)) || seen[index] {
					return ErrInvalidPackage
				}
				seen[index] = true
				length = strippedSizes[index]
			}
		default:
			return ErrInvalidPackage
		}
		if err := skipCPIOPadding(limited, byteLimit); err != nil {
			return err
		}
		if trailer {
			if _, err := io.Copy(cpioZeroPadding{}, limited); err != nil {
				return err
			}
			if limited.N <= 0 {
				return ErrInvalidPackage
			}
			return nil
		}
		if entries >= entryLimit || limited.N <= 0 || length >= uint64(limited.N) {
			return ErrInvalidPackage
		}
		var sum cpioChecksum
		var output = io.Discard
		if crc {
			output = &sum
		}
		if _, err := io.CopyN(output, limited, int64(length)); err != nil {
			return err
		}
		if crc && uint64(sum) != checksum {
			return ErrInvalidPackage
		}
	}
}

func strippedPayloadSizes(metadata *header) ([]uint64, error) {
	if metadata == nil {
		return nil, ErrInvalidPackage
	}
	sizes, err := metadata.numbers(5008)
	if err != nil {
		return nil, err
	}
	if len(sizes) == 0 {
		sizes, err = metadata.numbers(1028)
		if err != nil {
			return nil, err
		}
	}
	modes, err := metadata.numbers(1030)
	if err != nil || len(sizes) == 0 || len(modes) != len(sizes) {
		return nil, ErrInvalidPackage
	}
	flags, err := metadata.numbers(1037)
	if err != nil || len(flags) != 0 && len(flags) != len(sizes) {
		return nil, ErrInvalidPackage
	}
	inodes, err := metadata.numbers(1096)
	if err != nil || len(inodes) != 0 && len(inodes) != len(sizes) {
		return nil, ErrInvalidPackage
	}
	devices, err := metadata.numbers(1095)
	if err != nil || len(devices) != 0 && len(devices) != len(sizes) {
		return nil, ErrInvalidPackage
	}
	lastLink := make(map[[2]uint64]int)
	for index := range sizes {
		mode := modes[index] & 0170000
		if mode != 0100000 && mode != 0120000 || len(flags) > 0 && flags[index]&(1<<6) != 0 {
			sizes[index] = 0
			continue
		}
		if mode == 0100000 && len(inodes) > 0 && len(devices) > 0 && inodes[index] > 0 {
			key := [2]uint64{devices[index], inodes[index]}
			if previous, ok := lastLink[key]; ok {
				sizes[previous] = 0
			}
			lastLink[key] = index
		}
	}
	return sizes, nil
}

func cpioNumber(field []byte) (uint64, error) {
	for _, value := range field {
		if !(value >= '0' && value <= '9' || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F') {
			return 0, ErrInvalidPackage
		}
	}
	return strconv.ParseUint(string(field), 16, 32)
}

func skipCPIOPadding(reader *io.LimitedReader, byteLimit int64) error {
	padding := (-(byteLimit + 1 - reader.N)) & 3
	_, err := io.CopyN(io.Discard, reader, padding)
	return err
}

type cpioChecksum uint32

func (sum *cpioChecksum) Write(contents []byte) (int, error) {
	for _, value := range contents {
		*sum += cpioChecksum(value)
	}
	return len(contents), nil
}

type cpioZeroPadding struct{}

func (cpioZeroPadding) Write(contents []byte) (int, error) {
	for _, value := range contents {
		if value != 0 {
			return 0, ErrInvalidPackage
		}
	}
	return len(contents), nil
}
