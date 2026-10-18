/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package fsutil

import (
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// RemoveAll removes path and any children it contains with retry logic on Windows.
func RemoveAll(path string) error {
	var err error
	for range 5 {
		err = os.RemoveAll(path)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if runtime.GOOS != "windows" {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
	return err
}

// SafeRename uses native replacement semantics with retry logic on Windows and fallback
// copy-then-delete across filesystems or transient concurrent locks.
func SafeRename(oldpath, newpath string) error {
	if err := os.MkdirAll(filepath.Dir(newpath), 0755); err != nil {
		return err
	}
	var err error
	for attempt := range 8 {
		err = os.Rename(oldpath, newpath)
		if err == nil {
			return nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return err
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	// Fallback for cross-device links or persistent locking
	if _, statErr := os.Stat(oldpath); statErr == nil {
		if copyErr := copyAndReplace(oldpath, newpath); copyErr == nil {
			_ = os.Remove(oldpath)
			return nil
		}
	}
	return err
}

func copyAndReplace(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	parent := filepath.Dir(dst)
	tmpDst, err := os.CreateTemp(parent, "renop-safe-rename-*")
	if err != nil {
		return err
	}
	tmpName := tmpDst.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if _, err := io.Copy(tmpDst, in); err != nil {
		_ = tmpDst.Close()
		return err
	}
	if err := tmpDst.Sync(); err != nil {
		_ = tmpDst.Close()
		return err
	}
	if err := tmpDst.Close(); err != nil {
		return err
	}

	var renameErr error
	for attempt := range 8 {
		renameErr = os.Rename(tmpName, dst)
		if renameErr == nil {
			return nil
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	return renameErr
}

func isReservedDeviceName(part string) bool {
	before, _, ok := strings.Cut(part, ".")
	base := part
	if ok {
		base = before
	}
	baseLower := strings.ToLower(base)
	switch baseLower {
	case "con", "prn", "aux", "nul",
		"com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9",
		"lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9":
		return true
	}
	return false
}

// SanitizePath normalizes and validates a relative URL/storage path against traversal and reserved names.
func SanitizePath(path string) (string, bool) {
	if path == "" {
		return "", true
	}
	if !utf8.ValidString(path) {
		return "", false
	}

	var builder strings.Builder
	builder.Grow(len(path))

	start := 0
	n := len(path)
	for start < n {
		end := strings.IndexByte(path[start:], '/')
		var part string
		if end == -1 {
			part = path[start:]
			start = n
		} else {
			part = path[start : start+end]
			start = start + end + 1
		}

		if part == "" || part == "." {
			continue
		}

		decoded, err := url.PathUnescape(part)
		if err != nil || !utf8.ValidString(decoded) {
			return "", false
		}
		part = decoded

		if part == "" || part == "." {
			continue
		}
		if part == ".." || strings.ContainsAny(part, `/\`) ||
			strings.HasSuffix(part, " ") || strings.HasSuffix(part, ".") ||
			isReservedDeviceName(part) {
			return "", false
		}
		for _, r := range part {
			if unicode.IsControl(r) || strings.ContainsRune(`\:%*?#"<>|`, r) {
				return "", false
			}
		}
		if builder.Len() > 0 {
			builder.WriteByte('/')
		}
		builder.WriteString(part)
	}

	return builder.String(), true
}

// IsSubPath reports whether targetPath resolves inside basePath.
func IsSubPath(basePath, targetPath string) bool {
	cleanBase := filepath.Clean(basePath)
	cleanTarget := filepath.Clean(targetPath)
	rel, err := filepath.Rel(cleanBase, cleanTarget)
	if err != nil || strings.HasPrefix(rel, "..") || rel == ".." {
		return false
	}
	return true
}
