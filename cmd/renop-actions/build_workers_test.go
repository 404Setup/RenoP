/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/goccy/go-json"
	"github.com/molecule-man/go-brrr"
)

func TestTargetGOExperiment(t *testing.T) {
	for _, test := range []struct {
		arch, original, expected string
	}{
		{"amd64", "", "simd"},
		{"wasm", "", "simd"},
		{"arm64", "", "nosimd"},
		{"loong64", "other", "other,nosimd"},
		{"amd64", "other,nosimd", "other,nosimd"},
		{"arm64", "simd", "simd"},
		{"amd64", "none", "none"},
		{"amd64", " other, ", "other,simd"},
	} {
		if actual := targetGOExperiment(test.arch, test.original); actual != test.expected {
			t.Errorf("%s/%s: got %s, want %s", test.arch, test.original, actual, test.expected)
		}
	}
}

func TestBuildTargetUsesSpecification(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.invalid/buildfixture\n\ngo 1.28\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOS", "invalid-parent-os")
	t.Setenv("GOARCH", "invalid-parent-arch")
	t.Setenv("GOENV", "off")
	t.Setenv("GOWORK", "off")
	index := 2
	experiments := "none"
	spec := targetJobSpec{
		Index: &index, RepositoryRoot: root, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
		ActualGOARCH: runtime.GOARCH, GOExperiment: &experiments,
		BinaryName: "fixture", BinaryPath: filepath.Join(root, "output", "fixture"),
		Ldflags: "-s -w", CompileResultPath: filepath.Join(root, "results", "compile.json"),
	}
	if runtime.GOARCH == "amd64" {
		spec.GOAMD64 = "v1"
	}
	specPath := filepath.Join(root, "job.json")
	if err := writeJSONAtomically(specPath, spec); err != nil {
		t.Fatal(err)
	}
	if err := runBuildTarget([]string{"-spec-path", specPath}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(spec.CompileResultPath)
	if err != nil {
		t.Fatal(err)
	}
	var result targetCompileResult
	if err := json.UnmarshalOf(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Index != index || result.OS != runtime.GOOS || result.Arch != runtime.GOARCH || result.Binary != spec.BinaryPath {
		t.Fatalf("invalid compile result: %+v", result)
	}
	if os.Getenv("GOOS") != "invalid-parent-os" || os.Getenv("GOARCH") != "invalid-parent-arch" {
		t.Fatal("worker changed parent environment")
	}
}

func TestPackageMatrixTargetProducesValidatedPayload(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "renop")
	expected := bytes.Repeat([]byte("RenoP executable fixture\n"), 128)
	if err := os.WriteFile(binary, expected, 0755); err != nil {
		t.Fatal(err)
	}
	packages := filepath.Join(root, "packages")
	commit := strings.Repeat("a", 40)
	if err := runPackageMatrixTarget([]string{"-target", "linux/amd64", "-version", commit, "-binary-dir", root, "-dist-dir", packages}); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(packages, "renop-aaaaaaa-linux-amd64.br")
	data, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(brrr.NewReader(bytes.NewReader(data)))
	if err != nil || !bytes.Equal(decoded, expected) {
		t.Fatalf("Brotli round trip changed the executable: %v", err)
	}
	targetsPath := filepath.Join(root, "targets.psd1")
	if err := os.WriteFile(targetsPath, []byte("@{ Targets = @( @{ GOOS = 'linux'; GOARCH = 'amd64' } ) }"), 0644); err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(root, "dist")
	if err := runAssemble([]string{"-PackageDir", packages, "-DistDir", dist, "-Version", commit, "-Commit", commit, "-targets-file", targetsPath}); err != nil {
		t.Fatal(err)
	}
	if err := runValidatePayload([]string{"-DistDir", dist}); err != nil {
		t.Fatal(err)
	}
}

func TestCompressionPreservesExistingOutputOnFailure(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "input")
	output := filepath.Join(root, "output")
	if err := os.WriteFile(input, []byte("executable"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(output, 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(output, "keep")
	if err := os.WriteFile(marker, []byte("preserve"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := compressExecutableBrotliWithHash(input, output, 1); err == nil {
		t.Fatal("expected replacement of a directory to fail")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("existing output was changed", err)
	}
	if _, _, _, err := compressExecutableBrotliWithHash(input, input, 1); err == nil {
		t.Fatal("expected same-file compression to fail")
	}
	if leftovers, err := filepath.Glob(filepath.Join(root, ".renop-brotli-*")); err != nil || len(leftovers) != 0 {
		t.Fatalf("temporary outputs remain: %v, %v", leftovers, err)
	}
}
