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
	"bufio"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"renop/pkg/fsutil"
	"renop/pkg/hex"
	"slices"
	"strings"

	"github.com/goccy/go-json"
	"github.com/molecule-man/go-brrr"
)

type targetJobSpec struct {
	Index             *int    `json:"index"`
	RepositoryRoot    string  `json:"repository_root"`
	GOOS              string  `json:"goos"`
	GOARCH            string  `json:"goarch"`
	ActualGOARCH      string  `json:"actual_goarch"`
	GOAMD64           string  `json:"goamd64"`
	GOExperiment      *string `json:"goexperiment"`
	BinaryPath        string  `json:"binary_path"`
	BinaryName        string  `json:"binary_name"`
	ArchivePath       string  `json:"archive_path"`
	BrotliTool        string  `json:"brotli_tool"`
	Bundled           bool    `json:"bundled"`
	Ldflags           string  `json:"ldflags"`
	CompileResultPath string  `json:"compile_result_path"`
	ResultPath        string  `json:"result_path"`
}

type targetCompileResult struct {
	Index  int    `json:"index"`
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	Binary string `json:"binary"`
}

type targetCompressResult struct {
	Index            int    `json:"index"`
	OS               string `json:"os"`
	Arch             string `json:"arch"`
	Binary           string `json:"binary"`
	File             string `json:"file"`
	SHA256           string `json:"sha256"`
	Size             int64  `json:"size"`
	UncompressedSize int64  `json:"uncompressed_size"`
	Format           string `json:"format"`
	Executable       string `json:"executable"`
}

func runBuildTarget(args []string) error {
	fs := flag.NewFlagSet("build-target", flag.ContinueOnError)
	specPath := fs.String("spec-path", "", "Path to the JSON job specification")
	SpecPath := fs.String("SpecPath", "", "Alias for spec-path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	path := strings.TrimSpace(*specPath)
	if path == "" {
		path = strings.TrimSpace(*SpecPath)
	}
	if path == "" {
		return errors.New("SpecPath is required")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		raw = raw[3:]
	}
	var spec targetJobSpec
	if err := json.UnmarshalOf(raw, &spec); err != nil {
		return fmt.Errorf("parse build job specification: %w", err)
	}
	if spec.Index == nil ||
		strings.TrimSpace(spec.RepositoryRoot) == "" ||
		strings.TrimSpace(spec.GOOS) == "" ||
		strings.TrimSpace(spec.GOARCH) == "" ||
		strings.TrimSpace(spec.ActualGOARCH) == "" ||
		strings.TrimSpace(spec.BinaryPath) == "" ||
		strings.TrimSpace(spec.BinaryName) == "" ||
		strings.TrimSpace(spec.Ldflags) == "" ||
		strings.TrimSpace(spec.CompileResultPath) == "" {
		return errors.New("build job specification is missing required fields")
	}

	baseExperiments := ""
	if spec.GOExperiment != nil {
		baseExperiments = *spec.GOExperiment
	} else {
		command := exec.Command("go", "env", "GOEXPERIMENT")
		command.Dir = spec.RepositoryRoot
		output, err := command.Output()
		if err != nil {
			return fmt.Errorf("failed to read Go experiments: %w", err)
		}
		baseExperiments = strings.TrimSpace(string(output))
	}
	experiments := targetGOExperiment(spec.ActualGOARCH, baseExperiments)

	binaryDir := filepath.Dir(spec.BinaryPath)
	if err := os.MkdirAll(binaryDir, 0o755); err != nil {
		return err
	}

	fmt.Printf("Compiling %s/%s (GOEXPERIMENT=%s)\n", spec.GOOS, spec.GOARCH, experiments)
	cmd := exec.Command("go", "build", "-ldflags", spec.Ldflags, "-o", spec.BinaryPath, ".")
	cmd.Dir = spec.RepositoryRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	env := make([]string, 0, len(os.Environ())+5)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "CGO_ENABLED=") ||
			strings.HasPrefix(entry, "GOOS=") ||
			strings.HasPrefix(entry, "GOARCH=") ||
			strings.HasPrefix(entry, "GOAMD64=") ||
			strings.HasPrefix(entry, "GOEXPERIMENT=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env,
		"CGO_ENABLED=0",
		"GOOS="+spec.GOOS,
		"GOARCH="+spec.ActualGOARCH,
		"GOEXPERIMENT="+experiments,
	)
	if strings.TrimSpace(spec.GOAMD64) != "" {
		env = append(env, "GOAMD64="+strings.TrimSpace(spec.GOAMD64))
	}
	cmd.Env = env

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build failed for %s/%s: %w", spec.GOOS, spec.GOARCH, err)
	}
	info, err := os.Stat(spec.BinaryPath)
	if err != nil || info.IsDir() {
		return fmt.Errorf("go build did not produce %s", spec.BinaryPath)
	}

	res := targetCompileResult{
		Index:  *spec.Index,
		OS:     spec.GOOS,
		Arch:   spec.GOARCH,
		Binary: spec.BinaryPath,
	}
	return writeJSONAtomically(spec.CompileResultPath, res)
}

func targetGOExperiment(actualGOARCH, baseExperiments string) string {
	experiments := strings.TrimSpace(baseExperiments)
	var options []string
	for opt := range strings.SplitSeq(experiments, ",") {
		opt = strings.TrimSpace(opt)
		if opt != "" {
			options = append(options, opt)
		}
	}
	if !slices.Contains(options, "simd") && !slices.Contains(options, "nosimd") && !slices.Contains(options, "none") {
		if actualGOARCH == "amd64" || actualGOARCH == "wasm" {
			options = append(options, "simd")
		} else {
			options = append(options, "nosimd")
		}
	}
	return strings.Join(options, ",")
}

func runCompressTarget(args []string) error {
	fs := flag.NewFlagSet("compress-target", flag.ContinueOnError)
	specPath := fs.String("spec-path", "", "Path to the JSON job specification")
	SpecPath := fs.String("SpecPath", "", "Alias for spec-path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	path := strings.TrimSpace(*specPath)
	if path == "" {
		path = strings.TrimSpace(*SpecPath)
	}
	if path == "" {
		return errors.New("SpecPath is required")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		raw = raw[3:]
	}
	var spec targetJobSpec
	if err := json.UnmarshalOf(raw, &spec); err != nil {
		return fmt.Errorf("parse compression job specification: %w", err)
	}
	if spec.Index == nil ||
		strings.TrimSpace(spec.GOOS) == "" ||
		strings.TrimSpace(spec.GOARCH) == "" ||
		strings.TrimSpace(spec.BinaryPath) == "" ||
		strings.TrimSpace(spec.BinaryName) == "" ||
		strings.TrimSpace(spec.ArchivePath) == "" ||
		strings.TrimSpace(spec.ResultPath) == "" {
		return errors.New("compression job specification is missing required fields")
	}

	fmt.Printf("Compressing %s/%s\n", spec.GOOS, spec.GOARCH)
	compSize, uncompSize, shaHex, err := compressExecutableBrotliWithHash(spec.BinaryPath, spec.ArchivePath, 11)
	if err != nil {
		return fmt.Errorf("brotli compression failed for %s/%s: %w", spec.GOOS, spec.GOARCH, err)
	}

	res := targetCompressResult{
		Index:            *spec.Index,
		OS:               spec.GOOS,
		Arch:             spec.GOARCH,
		Binary:           spec.BinaryPath,
		File:             filepath.Base(spec.ArchivePath),
		SHA256:           shaHex,
		Size:             compSize,
		UncompressedSize: uncompSize,
		Format:           "brotli",
		Executable:       spec.BinaryName,
	}
	return writeJSONAtomically(spec.ResultPath, res)
}

func runPackageMatrixTarget(args []string) error {
	fs := flag.NewFlagSet("package-matrix-target", flag.ContinueOnError)
	targetFlag := fs.String("target", "", "Target in GOOS/GOARCH format")
	TargetFlag := fs.String("Target", "", "Alias for target")
	versionFlag := fs.String("version", "", "Release or commit version")
	VersionFlag := fs.String("Version", "", "Alias for version")
	binaryDirFlag := fs.String("binary-dir", "", "Directory containing compiled binary")
	BinaryDirFlag := fs.String("BinaryDir", "", "Alias for binary-dir")
	distDirFlag := fs.String("dist-dir", "", "Output directory for packaged target")
	DistDirFlag := fs.String("DistDir", "", "Alias for dist-dir")
	brotliToolFlag := fs.String("brotli-tool", "", "Optional path to renop-brotli")
	BrotliToolFlag := fs.String("BrotliTool", "", "Alias for brotli-tool")
	if err := fs.Parse(args); err != nil {
		return err
	}

	target := firstNonEmpty(*targetFlag, *TargetFlag)
	version := firstNonEmpty(*versionFlag, *VersionFlag)
	binaryDir := firstNonEmpty(*binaryDirFlag, *BinaryDirFlag)
	distDir := firstNonEmpty(*distDirFlag, *DistDirFlag)
	_ = firstNonEmpty(*brotliToolFlag, *BrotliToolFlag)

	if target == "" || version == "" || binaryDir == "" || distDir == "" {
		return errors.New("Target, Version, BinaryDir, and DistDir are required")
	}

	targets, err := loadTargets("")
	if err != nil {
		return err
	}
	var selected *Target
	for targetIndex := range targets {
		if targets[targetIndex].GOOS+"/"+targets[targetIndex].GOARCH == target {
			selected = &targets[targetIndex]
			break
		}
	}
	if selected == nil {
		return fmt.Errorf("Unknown release target: %s", target)
	}

	binaryName := "renop"
	if selected.GOOS == "windows" {
		binaryName = "renop.exe"
	}
	binaryPath, err := filepath.Abs(filepath.Join(binaryDir, binaryName))
	if err != nil {
		return err
	}
	if info, err := os.Stat(binaryPath); err != nil || info.IsDir() {
		return fmt.Errorf("compiled binary not found at %s", binaryPath)
	}

	displayVersion := version
	if hexHashPattern.MatchString(version) {
		displayVersion = version[:7]
	}
	safeVersion := safeVersionPattern.ReplaceAllString(displayVersion, "_")

	distAbs, err := filepath.Abs(distDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(distAbs, 0o755); err != nil {
		return err
	}
	archivePath := filepath.Join(distAbs, fmt.Sprintf("renop-%s-%s-%s.br", safeVersion, selected.GOOS, selected.GOARCH))
	resultPath := filepath.Join(distAbs, fmt.Sprintf("%s-%s.json", selected.GOOS, selected.GOARCH))

	fmt.Printf("Compressing %s/%s\n", selected.GOOS, selected.GOARCH)
	compSize, uncompSize, shaHex, err := compressExecutableBrotliWithHash(binaryPath, archivePath, 11)
	if err != nil {
		return fmt.Errorf("packaging failed for %s: %w", target, err)
	}

	res := targetCompressResult{
		Index:            0,
		OS:               selected.GOOS,
		Arch:             selected.GOARCH,
		Binary:           binaryPath,
		File:             filepath.Base(archivePath),
		SHA256:           shaHex,
		Size:             compSize,
		UncompressedSize: uncompSize,
		Format:           "brotli",
		Executable:       binaryName,
	}
	return writeJSONAtomically(resultPath, res)
}

type countingWriter struct {
	writer io.Writer
	count  int64
}

func (counter *countingWriter) Write(data []byte) (int, error) {
	written, err := counter.writer.Write(data)
	counter.count += int64(written)
	return written, err
}

func compressExecutableBrotliWithHash(inputPath, outputPath string, quality int) (compressedSize int64, uncompressedSize int64, sha256Hex string, returnErr error) {
	if quality < brrr.BestSpeed || quality > brrr.BestCompression {
		return 0, 0, "", fmt.Errorf("brotli quality must be between %d and %d", brrr.BestSpeed, brrr.BestCompression)
	}
	inputAbs, err := filepath.Abs(inputPath)
	if err != nil {
		return 0, 0, "", err
	}
	outputAbs, err := filepath.Abs(outputPath)
	if err != nil {
		return 0, 0, "", err
	}
	if inputAbs == outputAbs {
		return 0, 0, "", errors.New("input and output paths must differ")
	}
	input, err := os.Open(inputAbs)
	if err != nil {
		return 0, 0, "", err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return 0, 0, "", err
	}
	if !info.Mode().IsRegular() {
		return 0, 0, "", errors.New("input must be a regular file")
	}
	if outputInfo, err := os.Stat(outputAbs); err == nil && os.SameFile(info, outputInfo) {
		return 0, 0, "", errors.New("input and output paths must differ")
	}
	uncompressedSize = info.Size()

	outputDir := filepath.Dir(outputAbs)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return 0, 0, "", err
	}
	temporary, err := os.CreateTemp(outputDir, ".renop-brotli-*")
	if err != nil {
		return 0, 0, "", err
	}
	tempPath := temporary.Name()
	defer func() {
		_ = temporary.Close()
		if returnErr != nil {
			_ = os.Remove(tempPath)
		}
	}()

	const copyBufSize = 256 << 10
	hasher := sha256.New()
	counter := &countingWriter{writer: io.MultiWriter(temporary, hasher)}
	buffered := bufio.NewWriterSize(counter, copyBufSize)

	sizeHint := uint(0)
	if uint64(uncompressedSize) <= uint64(^uint(0)) {
		sizeHint = uint(uncompressedSize)
	}
	writer, err := brrr.NewWriterOptions(buffered, quality, brrr.WriterOptions{SizeHint: sizeHint})
	if err != nil {
		return 0, 0, "", err
	}
	buf := make([]byte, copyBufSize)
	if _, err := io.CopyBuffer(writer, input, buf); err != nil {
		_ = writer.Close()
		return 0, 0, "", err
	}
	if err := writer.Close(); err != nil {
		return 0, 0, "", err
	}
	if err := buffered.Flush(); err != nil {
		return 0, 0, "", err
	}
	if err := temporary.Close(); err != nil {
		return 0, 0, "", err
	}
	if err := os.Rename(tempPath, outputAbs); err != nil {
		return 0, 0, "", err
	}
	return counter.count, uncompressedSize, hex.EncodeToString(hasher.Sum(nil)), nil
}

func writeJSONAtomically(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomically(path, data)
}

func writeFileAtomically(path string, data []byte) error {
	return fsutil.WriteFileAtomically(path, data)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
