/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package nativepkg

import (
	"archive/tar"
	"bytes"
	"testing"

	"github.com/klauspost/compress/gzip"
)

func TestConanTarRequiresCompleteArchive(t *testing.T) {
	var output bytes.Buffer
	compressor := gzip.NewWriter(&output)
	archive := tar.NewWriter(compressor)
	content := []byte("recipe")
	if err := archive.WriteHeader(&tar.Header{Name: "conanfile.py", Mode: 0644, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressor.Close(); err != nil {
		t.Fatal(err)
	}
	valid := output.Bytes()
	if err := validateConanFile("conan_export.tgz", bytes.NewReader(valid), int64(len(valid))); err != nil {
		t.Fatalf("valid archive rejected: %v", err)
	}
	concatenated := append(bytes.Clone(valid), valid...)
	if err := validateConanFile("conan_export.tgz", bytes.NewReader(concatenated), int64(len(concatenated))); err == nil {
		t.Fatal("accepted a second archive hidden after the first tar terminator")
	}
}
