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

	"github.com/klauspost/compress/zip"
)

func TestLicenseFingerprintTracksSourcesAndWorkspaceManifests(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOWORK", "off")
	previous, err := computeLicenseInputFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, filename := range []string{"go.mod", "main.go", "internal/example/example.go", "cmd/renop-actions/licenses.go", "packages/renop-ui/package.json"} {
		path := filepath.Join(root, filepath.FromSlash(filename))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		content := []byte("changed input")
		if filename == "go.mod" {
			content = []byte("module example.invalid/licensefixture\n\ngo 1.28\n")
		}
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatal(err)
		}
		current, err := computeLicenseInputFingerprint(root)
		if err != nil {
			t.Fatal(err)
		}
		if current == previous {
			t.Fatalf("%s did not invalidate the inventory cache", filename)
		}
		previous = current
	}
	ignored := filepath.Join(root, "internal", "example", "node_modules", "package.json")
	if err := os.MkdirAll(filepath.Dir(ignored), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignored, []byte("ignored installed file"), 0644); err != nil {
		t.Fatal(err)
	}
	if current, err := computeLicenseInputFingerprint(root); err != nil || current != previous {
		t.Fatalf("installed dependency output changed the fingerprint: %v", err)
	}
	t.Setenv("GOEXPERIMENT", "none")
	if current, err := computeLicenseInputFingerprint(root); err != nil || current == previous {
		t.Fatalf("Go experiment did not invalidate the fingerprint: %v", err)
	}
}

func TestLicenseFingerprintRejectsMutableGoDependencies(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOWORK", "off")
	manifest := "module example.invalid/licensefixture\n\ngo 1.28\nreplace example.invalid/dependency => ../dependency\n"
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := computeLicenseInputFingerprint(root); err == nil {
		t.Fatal("local replacements must not reuse inventory bundles")
	}
}

func TestLicenseFingerprintTracksPersistedGoSettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOWORK", "off")
	settings := filepath.Join(root, "go.env")
	t.Setenv("GOENV", settings)
	if err := os.WriteFile(settings, []byte("GOEXPERIMENT=none\n"), 0644); err != nil {
		t.Fatal(err)
	}
	previous, err := computeLicenseInputFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte("GOEXPERIMENT=simd\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if current, err := computeLicenseInputFingerprint(root); err != nil || current == previous {
		t.Fatalf("persisted Go settings did not invalidate the fingerprint: %v", err)
	}
}

func TestExecuteLicensesDiscardsPartialCacheRestore(t *testing.T) {
	root, components := licenseCacheFixture(t)
	output, archive := filepath.Join(root, "original"), filepath.Join(root, "original.zip")
	if err := writeLicenseInventory(context.Background(), components, nil, output, archive); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := computeLicenseInputFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(root, "cache")
	bundle := filepath.Join(cache, "bundles", fingerprint+".zip")
	if err := saveLicenseBundleToCache(output, archive, bundle, filepath.Join(cache, "bundles", fingerprint+".index.sha256")); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(bundle)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for _, name := range []string{"licenses/partial.txt", "licenses/../outside.txt"} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte("untrusted cached text")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	previousCache := getDatasetCacheDir()
	t.Cleanup(func() { setDatasetCacheDir(previousCache) })
	t.Setenv("PATH", root)
	if err := executeLicenses(context.Background(), root, filepath.Join(root, "new"), filepath.Join(root, "new.zip"), cache, false); err == nil {
		t.Fatal("corrupt cache must not publish an inventory")
	}
	workspaces, err := filepath.Glob(filepath.Join(root, ".renop-license-*"))
	if err != nil || len(workspaces) != 1 {
		t.Fatalf("failed build did not retain one recovery workspace: %v, %v", workspaces, err)
	}
	if _, err := os.Stat(filepath.Join(workspaces[0], "licenses")); !os.IsNotExist(err) {
		t.Fatal("partial cached output was not discarded", err)
	}
	if err := validateExistingLicenseOutput(output, archive); err != nil {
		t.Fatal("cache failure changed unrelated generated output", err)
	}
}

func licenseCacheFixture(t *testing.T) (string, []licenseComponent) {
	t.Helper()
	root := t.TempDir()
	module := filepath.Join(root, "module")
	if err := os.Mkdir(module, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "LICENSE"), []byte("MIT License text"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOURCE_DATE_EPOCH", "0")
	t.Setenv("GOWORK", "off")
	return root, []licenseComponent{{Name: "example/pkg", Version: "v1.0.0", Ecosystem: "Go", Directory: module}}
}

func TestExecuteLicensesReusesVerifiedCacheAndHonorsNoCache(t *testing.T) {
	root, components := licenseCacheFixture(t)
	output, archive := filepath.Join(root, "licenses"), filepath.Join(root, "license.zip")
	if err := writeLicenseInventory(context.Background(), components, nil, output, archive); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := computeLicenseInputFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(root, "cache")
	if err := saveLicenseBundleToCache(output, archive, filepath.Join(cache, "bundles", fingerprint+".zip"), filepath.Join(cache, "bundles", fingerprint+".index.sha256")); err != nil {
		t.Fatal(err)
	}
	previousCache := getDatasetCacheDir()
	t.Cleanup(func() { setDatasetCacheDir(previousCache) })
	t.Setenv("PATH", root)
	if err := executeLicenses(context.Background(), root, output, archive, cache, false); err != nil {
		t.Fatal("verified existing output should not require generation", err)
	}
	restored, restoredArchive := filepath.Join(root, "restored"), filepath.Join(root, "restored.zip")
	if err := executeLicenses(context.Background(), root, restored, restoredArchive, cache, false); err != nil {
		t.Fatal("verified cached bundle should restore without generation", err)
	}
	if err := validateExistingLicenseOutput(restored, restoredArchive); err != nil {
		t.Fatal(err)
	}
	if err := executeLicenses(context.Background(), root, output, archive, cache, true); err == nil {
		t.Fatal("no-cache must require regeneration")
	}
	if getDatasetCacheDir() != "" {
		t.Fatal("no-cache still enabled the dataset cache")
	}
	if err := validateExistingLicenseOutput(output, archive); err != nil {
		t.Fatal("failed regeneration changed previous output", err)
	}
}

func TestLicenseReplacementRollsBackMissingStagedArchive(t *testing.T) {
	for _, existing := range []bool{false, true} {
		root, components := licenseCacheFixture(t)
		output, archive := filepath.Join(root, "licenses"), filepath.Join(root, "license.zip")
		if existing {
			if err := writeLicenseInventory(context.Background(), components, nil, output, archive); err != nil {
				t.Fatal(err)
			}
		}
		workspace := filepath.Join(root, "workspace")
		staging := filepath.Join(workspace, "licenses")
		if err := writeLicenseInventory(context.Background(), components, nil, staging, ""); err != nil {
			t.Fatal(err)
		}
		if err := replaceLicenseInventoryInWorkspace(workspace, staging, filepath.Join(workspace, "missing.zip"), output, archive); err == nil {
			t.Fatal("expected publication to fail with missing staged archive")
		}
		if existing {
			if err := validateExistingLicenseOutput(output, archive); err != nil {
				t.Fatal("rollback did not restore previous inventory", err)
			}
		} else if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatal("failed publication left incomplete output", err)
		}
		if _, err := os.Stat(filepath.Join(workspace, "failed-licenses", "index.json")); err != nil {
			t.Fatal("failed inventory was not preserved for recovery", err)
		}
	}
}
