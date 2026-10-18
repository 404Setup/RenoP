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
	"compress/bzip2"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-json"
	"github.com/klauspost/compress/gzip"
	"golang.org/x/net/html/charset"
)

const maxMavenArchiveBytes = 512 << 20
const maxMavenTextBytes = 16 << 20
const maxMavenArchiveEntries = 100000

func inspectMavenContent(name string, file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() > maxMavenArchiveBytes {
		return ErrDisallowed
	}
	name, companion := mavenArtifactName(name)
	if companion {
		return nil
	}
	input := io.NewSectionReader(file, 0, info.Size())
	switch filepath.Ext(name) {
	case ".jar", ".war", ".ear", ".aar", ".zip":
		return inspectMavenZIP(input, input.Size(), maxMavenArchiveBytes, maxMavenArchiveEntries)
	case ".pom", ".xml", ".json", ".module":
		if info.Size() > maxMavenTextBytes {
			return ErrDisallowed
		}
		contents, err := io.ReadAll(input)
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".module") {
			if !json.Valid(contents) {
				return ErrDisallowed
			}
			return nil
		}
		return inspectMavenXML(contents)
	}
	var decoded io.Reader = input
	switch {
	case strings.HasSuffix(name, ".tar"):
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"):
		decoder, err := gzip.NewReader(input)
		if err != nil {
			return ErrDisallowed
		}
		defer decoder.Close()
		decoded = decoder
	case strings.HasSuffix(name, ".tar.bz2"):
		decoded = bzip2.NewReader(input)
	case strings.HasSuffix(name, ".tar.xz"):
		decoded, err = OpenXZ(input, input.Size(), maxMavenArchiveBytes)
		if err != nil {
			return ErrDisallowed
		}
	default:
		return nil
	}
	if err := InspectTarArchive(decoded, maxMavenArchiveBytes, maxMavenArchiveEntries, nil); err != nil {
		return ErrDisallowed
	}
	return nil
}

func inspectMavenXML(contents []byte) error {
	input := &io.LimitedReader{R: bytes.NewReader(bytes.TrimPrefix(contents, []byte{0xef, 0xbb, 0xbf})), N: maxMavenTextBytes + 1}
	decoder := xml.NewDecoder(input)
	var transcoded *io.LimitedReader
	decoder.CharsetReader = func(label string, reader io.Reader) (io.Reader, error) {
		converted, err := charset.NewReaderLabel(label, reader)
		if err != nil {
			return nil, err
		}
		transcoded = &io.LimitedReader{R: converted, N: maxMavenTextBytes + 1}
		return transcoded, nil
	}
	depth, roots := 0, 0
	for range 1000000 {
		token, err := decoder.Token()
		if err == io.EOF {
			if roots != 1 || depth != 0 || input.N <= 0 || transcoded != nil && transcoded.N <= 0 {
				return ErrDisallowed
			}
			return nil
		}
		if err != nil {
			return ErrDisallowed
		}
		switch value := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots != 1 {
					return ErrDisallowed
				}
			}
			depth++
			if depth > 256 {
				return ErrDisallowed
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(value)) != 0 {
				return ErrDisallowed
			}
		}
	}
	return ErrDisallowed
}
