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
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var ErrDisallowed = errors.New("file type is not allowed by the repository protocol")

func ValidateMavenName(name string) error {
	name, _ = mavenArtifactName(name)
	for _, suffix := range []string{
		".jar", ".war", ".ear", ".aar", ".pom", ".xml", ".module", ".zip",
		".tar", ".tar.gz", ".tar.xz", ".tar.bz2", ".tgz", ".json", ".properties", ".txt",
	} {
		if len(name) > len(suffix) && strings.HasSuffix(name, suffix) {
			return nil
		}
	}
	return ErrDisallowed
}

func mavenArtifactName(name string) (string, bool) {
	name = strings.ToLower(filepath.Base(filepath.ToSlash(name)))
	companion := false
	switch filepath.Ext(name) {
	case ".md5", ".sha1", ".sha256", ".sha512":
		name = strings.TrimSuffix(name, filepath.Ext(name))
		companion = true
	}
	if before, ok := strings.CutSuffix(name, ".asc"); ok {
		name = before
		companion = true
	}
	return name, companion
}

func ValidateMavenUpload(name, stagedPath string) error {
	if err := ValidateMavenName(name); err != nil {
		return err
	}
	file, err := os.Open(stagedPath)
	if err != nil {
		return err
	}
	defer file.Close()
	var prefix [4]byte
	read, err := io.ReadFull(file, prefix[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	if read >= 2 && bytes.Equal(prefix[:2], []byte("MZ")) {
		return ErrDisallowed
	}
	if read == len(prefix) {
		switch prefix {
		case [4]byte{0x7f, 'E', 'L', 'F'}, [4]byte{0xfe, 0xed, 0xfa, 0xce},
			[4]byte{0xfe, 0xed, 0xfa, 0xcf}, [4]byte{0xce, 0xfa, 0xed, 0xfe},
			[4]byte{0xcf, 0xfa, 0xed, 0xfe}, [4]byte{0xca, 0xfe, 0xba, 0xbe},
			[4]byte{0xbe, 0xba, 0xfe, 0xca}:
			return ErrDisallowed
		}
	}
	return inspectMavenContent(name, file)
}
