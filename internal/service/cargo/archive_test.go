/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package cargo

import (
	"archive/tar"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/klauspost/compress/gzip"
)

func makeCrateArchive(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var output bytes.Buffer
	gzipWriter := gzip.NewWriter(&output)
	tarWriter := tar.NewWriter(gzipWriter)
	for name, content := range entries {
		data := []byte(content)
		if err := tarWriter.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func TestValidateArchive(t *testing.T) {
	valid := makeCrateArchive(t, map[string]string{
		"demo-1.0.0/Cargo.toml": "[package]\nname = \"demo\"\nversion = \"1.0.0\"\nreadme = \"README.md\"\n",
		"demo-1.0.0/README.md":  "# Demo\n\nPublished **crate** documentation.\n",
		"demo-1.0.0/src/lib.rs": "pub fn demo() {}\n",
	})
	manifest, err := validateArchive(bytes.NewReader(valid), "demo", "1.0.0")
	if err != nil || manifest == nil || manifest.Name != "demo" {
		t.Fatalf("valid crate rejected: %v", err)
	}
	if manifest.readmeContent != "# Demo\n\nPublished **crate** documentation." {
		t.Fatalf("crate README was not extracted: %q", manifest.readmeContent)
	}
	declared, err := readDeclaredCargoReadme(bytes.NewReader(valid), "demo", "1.0.0", "README.md")
	if err != nil || declared != manifest.readmeContent {
		t.Fatalf("declared crate README lookup = %q, %v", declared, err)
	}

	unsafe := makeCrateArchive(t, map[string]string{
		"../Cargo.toml": "[package]\n",
	})
	if _, err := validateArchive(bytes.NewReader(unsafe), "demo", "1.0.0"); err == nil {
		t.Fatal("expected unsafe path rejection")
	}

	missingManifest := makeCrateArchive(t, map[string]string{
		"demo-1.0.0/src/lib.rs": "pub fn demo() {}\n",
	})
	if _, err := validateArchive(bytes.NewReader(missingManifest), "demo", "1.0.0"); err == nil {
		t.Fatal("expected missing Cargo.toml rejection")
	}

	mismatchedManifest := makeCrateArchive(t, map[string]string{
		"demo-1.0.0/Cargo.toml": "[package]\nname = \"other\"\nversion = \"1.0.0\"\n",
	})
	if _, err := validateArchive(bytes.NewReader(mismatchedManifest), "demo", "1.0.0"); err == nil {
		t.Fatal("expected mismatched Cargo.toml rejection")
	}
}

func TestValidateArchiveRequiresCompleteGzip(t *testing.T) {
	valid := makeCrateArchive(t, map[string]string{
		"demo-1.0.0/Cargo.toml": "[package]\nname = \"demo\"\nversion = \"1.0.0\"\n",
	})
	corrupt := bytes.Clone(valid)
	corrupt[len(corrupt)-8] ^= 1
	decompressed, err := gzip.NewReader(bytes.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	var padded bytes.Buffer
	compressor := gzip.NewWriter(&padded)
	if _, err := io.Copy(compressor, decompressed); err != nil {
		t.Fatal(err)
	}
	if err := decompressed.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := compressor.Write(make([]byte, 64<<10)); err != nil {
		t.Fatal(err)
	}
	if err := compressor.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := validateArchive(bytes.NewReader(padded.Bytes()), "demo", "1.0.0"); err != nil {
		t.Fatalf("valid zero padding rejected: %v", err)
	}
	corruptPadding := bytes.Clone(padded.Bytes())
	corruptPadding[len(corruptPadding)-8] ^= 1
	for _, testCase := range []struct {
		name    string
		archive []byte
	}{
		{name: "checksum", archive: corrupt},
		{name: "checksum after padding", archive: corruptPadding},
		{name: "truncated trailer", archive: valid[:len(valid)-4]},
		{name: "concatenated archive", archive: append(bytes.Clone(valid), valid...)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := validateArchive(bytes.NewReader(testCase.archive), "demo", "1.0.0"); err == nil {
				t.Fatal("accepted an incomplete or concatenated gzip archive")
			}
		})
	}
}

type validatePackageTestCase struct {
	name    string
	version string
	valid   bool
}

func TestValidatePackage(t *testing.T) {
	for _, test := range []validatePackageTestCase{
		{name: "serde", version: "1.0.203", valid: true},
		{name: "my_crate", version: "2.0.0-beta.1+meta", valid: true},
		{name: "-bad", version: "1.0.0"},
		{name: "crate/path", version: "1.0.0"},
		{name: "demo", version: "../1.0.0"},
		{name: "crate-é", version: "1.0.0"},
	} {
		err := validatePackage(test.name, test.version)
		if (err == nil) != test.valid {
			t.Errorf("validatePackage(%q, %q) error = %v, valid = %v", test.name, test.version, err, test.valid)
		}
	}
}

func TestCargoReadmeExtractionIsUTF8SafeAndBounded(t *testing.T) {
	readme, err := readCargoReadmeFile(strings.NewReader(strings.Repeat("界", maxCargoReadmeSize)), int64(maxCargoReadmeSize*3))
	if err != nil {
		t.Fatal(err)
	}
	if len(readme) > maxCargoReadmeSize || !strings.HasSuffix(readme, "…") {
		t.Fatalf("bounded Cargo README length = %d, suffix = %q", len(readme), readme[len(readme)-3:])
	}
}
