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
	"fmt"
	"io"
	"testing"

	"github.com/MoeForge/moego/base64"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
	"github.com/ulikunitz/xz/lzma"
)

func testCPIO(t *testing.T, crc bool) []byte {
	t.Helper()
	var buffer bytes.Buffer
	write := func(name, contents string) {
		magic := "070701"
		var sum uint32
		if crc {
			magic = "070702"
			for _, value := range []byte(contents) {
				sum += uint32(value)
			}
		}
		buffer.WriteString(magic)
		for _, value := range []uint32{1, 0100644, 0, 0, 1, 0, uint32(len(contents)), 0, 0, 0, 0, uint32(len(name) + 1), sum} {
			fmt.Fprintf(&buffer, "%08x", value)
		}
		buffer.WriteString(name)
		buffer.WriteByte(0)
		for buffer.Len()%4 != 0 {
			buffer.WriteByte(0)
		}
		buffer.WriteString(contents)
		for buffer.Len()%4 != 0 {
			buffer.WriteByte(0)
		}
	}
	write("./usr/share/example", "payload")
	write("TRAILER!!!", "")
	return buffer.Bytes()
}

func replaceRPMPayload(t *testing.T, body, payload []byte) []byte {
	t.Helper()

	metadata, err := readHeader(bytes.NewReader(body), int64(len(body)), 112)
	if err != nil {
		t.Fatal(err)
	}
	return append(bytes.Clone(body[:metadata.end]), payload...)
}

func TestRPMRejectsUnstructuredPayload(t *testing.T) {
	body := replaceRPMPayload(t, testRPM(t), []byte("not a cpio archive"))
	if _, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example.rpm"); err == nil {
		t.Fatal("accepted an RPM with an unstructured payload")
	}
}

func TestRPMValidatesCompletePayloadStreams(t *testing.T) {
	for _, compression := range []string{"none", "gzip", "bzip2", "xz", "zstd", "lzma"} {
		t.Run(compression, func(t *testing.T) {
			var encoded bytes.Buffer
			var writer io.WriteCloser
			var err error
			switch compression {
			case "gzip":
				writer = gzip.NewWriter(&encoded)
			case "xz":
				writer, err = xz.NewWriter(&encoded)
			case "zstd":
				writer, err = zstd.NewWriter(&encoded, zstd.WithEncoderConcurrency(1))
			case "lzma":
				writer, err = lzma.NewWriter(&encoded)
			}
			if err != nil {
				t.Fatal(err)
			}
			payload := testCPIO(t, true)
			if compression == "bzip2" {
				fixture, err := base64.StdEncoding.DecodeString("QlpoOTFBWSZTWd0daS8AACV/gGwICAAwAfzAIiQUADZG2mAgAHQappk2kAaGg9QZGBkRANA0A0ACNBBDBwVCWjJdI+qmgk2C541YwYLEFCIHCsPGmwWM0MxGqQKw0+DPrne4Pj789sPO4flIidFaikjJMxdyRThQkN0daS8=")
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(fixture)))
				if err != nil || !bytes.Equal(decoded, payload) {
					t.Fatalf("invalid bzip2 fixture: %v", err)
				}
				encoded.Write(fixture)
			} else if writer == nil {
				encoded.Write(payload)
			} else {
				if _, err := writer.Write(payload); err != nil {
					t.Fatal(err)
				}
				if err := writer.Close(); err != nil {
					t.Fatal(err)
				}
			}
			body := replaceRPMPayload(t, testRPMFields(t, map[uint32]string{1125: compression}), encoded.Bytes())
			if _, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example.rpm"); err != nil {
				t.Fatal(err)
			}
			if compression != "none" {
				length := len(body) - 1
				if compression == "lzma" {
					length -= 16
				}
				body = body[:length]
				if _, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example.rpm"); err == nil {
					t.Fatal("accepted a truncated compression stream")
				}
			}
		})
	}
}

func TestRPMRejectsCPIOIntegrityFailures(t *testing.T) {
	for _, scenario := range []string{"truncated trailer", "hidden content", "checksum", "invalid number", "invalid filename", "missing trailer"} {
		t.Run(scenario, func(t *testing.T) {
			payload := testCPIO(t, true)
			switch scenario {
			case "truncated trailer":
				payload = payload[:len(payload)-1]
			case "hidden content":
				payload = append(payload, []byte("hidden")...)
			case "checksum":
				payload[102] = '1'
			case "invalid number":
				payload[6] = 'g'
			case "invalid filename":
				payload[110] = 0
			case "missing trailer":
				payload = payload[:bytes.LastIndex(payload, []byte("070702"))]
			}
			body := replaceRPMPayload(t, testRPM(t), payload)
			if _, err := ReadPackage(bytes.NewReader(body), int64(len(body)), "example.rpm"); err == nil {
				t.Fatal("accepted malformed CPIO")
			}
		})
	}
}

func TestCPIOWorkBudgetsAndStrippedHardLinks(t *testing.T) {
	payload := testCPIO(t, false)
	if err := inspectCPIO(bytes.NewReader(payload), nil, int64(len(payload)), 1); err != nil {
		t.Fatal(err)
	}
	if err := inspectCPIO(bytes.NewReader(payload), nil, int64(len(payload)-1), 1); err == nil {
		t.Fatal("accepted a payload larger than its work budget")
	}
	metadata := &header{entries: make(map[uint32]headerEntry)}
	for _, field := range []struct {
		tag    uint32
		values []uint32
	}{{1028, []uint32{7, 7}}, {1030, []uint32{0100644, 0100644}}, {1095, []uint32{1, 1}}, {1096, []uint32{3, 3}}} {
		metadata.entries[field.tag] = headerEntry{kind: 4, offset: uint32(len(metadata.data)), count: uint32(len(field.values))}
		for _, value := range field.values {
			metadata.data = binary.BigEndian.AppendUint32(metadata.data, value)
		}
	}
	var stripped bytes.Buffer
	write := func(index uint32, contents string) {
		fmt.Fprintf(&stripped, "07070X%08x", index)
		for stripped.Len()%4 != 0 {
			stripped.WriteByte(0)
		}
		stripped.WriteString(contents)
		for stripped.Len()%4 != 0 {
			stripped.WriteByte(0)
		}
	}
	write(0, "")
	write(1, "payload")
	write(0xffffffff, "")
	if err := inspectCPIO(bytes.NewReader(stripped.Bytes()), metadata, 1024, 2); err != nil {
		t.Fatal(err)
	}
	if err := inspectCPIO(bytes.NewReader(stripped.Bytes()), metadata, 1024, 1); err == nil {
		t.Fatal("accepted more CPIO entries than allowed")
	}
	duplicate := bytes.Clone(stripped.Bytes())
	copy(duplicate[22:30], []byte("00000000"))
	if err := inspectCPIO(bytes.NewReader(duplicate), metadata, 1024, 2); err == nil {
		t.Fatal("accepted a repeated stripped file index")
	}
}
