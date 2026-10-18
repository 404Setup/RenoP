/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package licenses

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-json"
	"github.com/klauspost/compress/zip"
)

func TestLicenseInventoryPreservesTextsAndFailsClosed(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "module")
	if err := os.Mkdir(module, 0755); err != nil {
		t.Fatal(err)
	}
	text := []byte("Copyright Example Authors\nPermission is hereby granted, free of charge, to any person obtaining a copy\n")
	if err := os.WriteFile(filepath.Join(module, "LICENSE"), text, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "NOTICE"), []byte("Original upstream NOTICE"), 0644); err != nil {
		t.Fatal(err)
	}
	component := licenseComponent{Name: "example/module", Version: "v1.2.3", Ecosystem: "Go", Directory: module}
	output := filepath.Join(root, "license")
	archive := filepath.Join(root, "license.zip")
	t.Setenv("SOURCE_DATE_EPOCH", "0")
	if err := writeLicenseInventory(context.Background(), []licenseComponent{component}, nil, output, archive); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(output, "inventory.spdx.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.UnmarshalOf(data, &document); err != nil {
		t.Fatal(err)
	}
	if document["spdxVersion"] != "SPDX-2.3" || len(document["packages"].([]any)) != 1 || len(document["files"].([]any)) != 2 {
		t.Fatalf("invalid SPDX inventory: %s", data)
	}
	pkg := document["packages"].([]any)[0].(map[string]any)
	if pkg["licenseDeclared"] != "MIT" || pkg["licenseConcluded"] != "MIT" {
		t.Fatalf("expected MIT license, got declared=%v concluded=%v", pkg["licenseDeclared"], pkg["licenseConcluded"])
	}
	indexBytes, err := os.ReadFile(filepath.Join(output, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var inv licenseInventory
	if err := json.UnmarshalOf(indexBytes, &inv); err != nil {
		t.Fatal(err)
	}
	if len(inv.Components) != 1 || inv.Components[0].License != "MIT" {
		t.Fatalf("expected component license MIT, got %v", inv.Components)
	}
	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if len(reader.File) != 4 {
		t.Fatalf("expected original license, NOTICE and two indexes, got %d", len(reader.File))
	}
	if err := writeLicenseInventory(context.Background(), []licenseComponent{component}, nil, output, archive); err == nil {
		t.Fatal("must not overwrite existing output")
	}
	missing := filepath.Join(root, "missing")
	if err := os.Mkdir(missing, 0755); err != nil {
		t.Fatal(err)
	}
	component.Directory = missing
	if err := writeLicenseInventory(context.Background(), []licenseComponent{component}, nil, filepath.Join(root, "failed"), ""); err == nil {
		t.Fatal("missing license must fail")
	}
	if _, err := os.Stat(filepath.Join(root, "failed")); !os.IsNotExist(err) {
		t.Fatal("failed generation published an incomplete inventory")
	}
}

func TestLicenseGraphKeepsEdgesFromRepeatedPackageOccurrences(t *testing.T) {
	directory := t.TempDir()
	shared := filepath.Join(directory, "shared")
	child := filepath.Join(directory, "child")
	for _, name := range []string{"shared", "child"} {
		path := filepath.Join(directory, name)
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "package.json"), []byte(`{"name":"`+name+`","version":"1.0.0","license":"MIT"}`), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "LICENSE"), []byte("license text"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	components, err := collectNodeLicenseComponents([]licenseNode{{Path: shared}, {Path: shared, Dependencies: map[string]licenseNode{"child": {Path: child}}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(components) != 2 {
		t.Fatalf("component count=%d, want shared and child exactly once", len(components))
	}
}

func TestLicenseFileNamesAndNestedNotices(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"UNLICENSE", "LICENSE-MIT", "THIRD-PARTY-LICENSE", "NOTICE"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("upstream"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := licenseFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 4 {
		t.Fatalf("missing upstream license files: %v", files)
	}
}

func TestLicenseReplacementAndBundleCache(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "module")
	if err := os.Mkdir(module, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "LICENSE"), []byte("MIT License text"), 0644); err != nil {
		t.Fatal(err)
	}
	component := licenseComponent{Name: "example/pkg", Version: "v1.0.0", Ecosystem: "Go", Directory: module}
	t.Setenv("SOURCE_DATE_EPOCH", "0")

	staging1 := filepath.Join(root, "staging1")
	archive1 := filepath.Join(root, "staging1.zip")
	if err := writeLicenseInventory(context.Background(), []licenseComponent{component}, nil, staging1, archive1); err != nil {
		t.Fatal(err)
	}

	cacheZip := filepath.Join(root, "cache", "bundle.zip")
	cacheIndexHash := filepath.Join(root, "cache", "bundle.index.sha256")
	if err := saveLicenseBundleToCache(staging1, archive1, cacheZip, cacheIndexHash); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(root, "licenses")
	destZip := filepath.Join(root, "license.zip")
	if err := replaceLicenseInventory(staging1, archive1, dest, destZip); err != nil {
		t.Fatal(err)
	}
	if err := validateExistingLicenseOutput(dest, destZip); err != nil {
		t.Fatalf("expected valid license output: %v", err)
	}

	staging2 := filepath.Join(root, "staging2")
	archive2 := filepath.Join(root, "staging2.zip")
	if err := restoreLicenseBundleFromCache(cacheZip, staging2, archive2); err != nil {
		t.Fatal(err)
	}
	if err := replaceLicenseInventory(staging2, archive2, dest, destZip); err != nil {
		t.Fatal(err)
	}

	// Tampering with an existing file must fail closed on replacement.
	staging3 := filepath.Join(root, "staging3")
	archive3 := filepath.Join(root, "staging3.zip")
	if err := restoreLicenseBundleFromCache(cacheZip, staging3, archive3); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "unexpected.txt"), []byte("tampered"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := replaceLicenseInventory(staging3, archive3, dest, destZip); err == nil {
		t.Fatal("expected replacement to refuse tampered license directory")
	}
}
