/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package utils provides shared low-level helpers used across RenoP.
package utils

import (
	"bytes"
	"encoding/xml"
	"path/filepath"
	"strings"

	"renop/pkg/fsutil"
)

// RemoveAll removes path and any children it contains with retry logic on Windows.
func RemoveAll(path string) error {
	return fsutil.RemoveAll(path)
}

// SafeRename uses native replacement semantics with retry logic on Windows and fallback
// copy-then-delete across filesystems or transient concurrent locks.
func SafeRename(oldpath, newpath string) error {
	return fsutil.SafeRename(oldpath, newpath)
}

func EscapeXML(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func GetS3Key(path string) string {
	s3Key := filepath.ToSlash(path)
	s3Key = strings.TrimPrefix(s3Key, "./")
	s3Key = strings.TrimPrefix(s3Key, "/")
	return s3Key
}

func SanitizePath(path string) (string, bool) {
	return fsutil.SanitizePath(path)
}

func IsValidRepositoryName(name string) bool {
	if name == "" || strings.ContainsRune(name, '/') {
		return false
	}
	sanitized, ok := SanitizePath(name)
	return ok && sanitized == name
}

// IsValidRepositorySlug validates names for newly created repositories. The
// stricter slug keeps top-level repository URLs stable across package formats.
func IsValidRepositorySlug(name string) bool {
	if len(name) == 0 || len(name) > 64 || IsReservedRepositoryName(name) {
		return false
	}
	previousHyphen := false
	for i := 0; i < len(name); i++ {
		char := name[i]
		if char >= 'a' && char <= 'z' {
			previousHyphen = false
			continue
		}
		if char != '-' || i == 0 || i == len(name)-1 || previousHyphen {
			return false
		}
		previousHyphen = true
	}
	return true
}

// IsReservedRepositoryName reports top-level names owned by RenoP routes or
// embedded assets rather than repository storage.
func IsReservedRepositoryName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "api", "assets", "css", "js", "svg", "javadoc", "javadocs", "cargodoc", "cargodocs", "cratedoc", "cratedocs",
		"privacy-policy", "terms-of-service", "legal-notice":
		return true
	default:
		return false
	}
}

func IsImageFile(path string) bool {
	_, after, ok := strings.CutLast(path, ".")
	if !ok {
		return false
	}
	ext := after
	l := len(ext)
	if l != 3 && l != 4 {
		return false
	}

	if l == 3 {
		c0 := ext[0] | 0x20
		c1 := ext[1] | 0x20
		c2 := ext[2] | 0x20

		if c0 == 'p' && c1 == 'n' && c2 == 'g' {
			return true
		}
		if c0 == 'j' && c1 == 'p' && c2 == 'g' {
			return true
		}
		if c0 == 'g' && c1 == 'i' && c2 == 'f' {
			return true
		}
		if c0 == 'b' && c1 == 'm' && c2 == 'p' {
			return true
		}
		if c0 == 's' && c1 == 'v' && c2 == 'g' {
			return true
		}
		if c0 == 'i' && c1 == 'c' && c2 == 'o' {
			return true
		}
		return false
	}

	c0 := ext[0] | 0x20
	c1 := ext[1] | 0x20
	c2 := ext[2] | 0x20
	c3 := ext[3] | 0x20

	if c0 == 'j' && c1 == 'p' && c2 == 'e' && c3 == 'g' {
		return true
	}
	if c0 == 'w' && c1 == 'e' && c2 == 'b' && c3 == 'p' {
		return true
	}

	return false
}

func IsPreviewableTextFile(path string) bool {
	idx := strings.LastIndexByte(path, '.')
	if idx == -1 {
		return false
	}
	ext := strings.ToLower(path[idx:])
	switch ext {
	case ".pom", ".module", ".xml", ".json", ".txt", ".md", ".yml", ".yaml":
		return true
	default:
		return false
	}
}

func IsSubPath(basePath, targetPath string) bool {
	return fsutil.IsSubPath(basePath, targetPath)
}
