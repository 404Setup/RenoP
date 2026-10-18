/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package builder

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/goccy/go-json"
	"github.com/molecule-man/go-brrr"

	"renop/pkg/automation/inputs"
	"renop/pkg/automation/licenses"
	"renop/pkg/fsutil"
	"renop/pkg/hex"
)

var (
	hexHashPattern     = regexp.MustCompile(`^(?i:[0-9a-f]{40}|[0-9a-f]{64})$`)
	safeVersionPattern = regexp.MustCompile(`[^A-Za-z0-9._-]`)
	amd64ArchPattern   = regexp.MustCompile(`^(amd64)(v[1-4])?$`)
)

type Target = inputs.Target

type Options struct {
	Mode                   string
	Suffix                 string
	Version                string
	Development            string
	Commit                 string
	PreviousCommit         string
	Target                 string
	RepositoryRoot         string
	InvocationDirectory    string
	BuildConcurrency       int
	CompressionConcurrency int
	NoBundle               bool
	Demo                   bool
	PrepareOnly            bool
	SkipPreparation        bool
}

type jobSpec struct {
	Index            int
	Target           Target
	ActualGOARCH     string
	GOAMD64          string
	BinaryName       string
	BinaryPath       string
	ArchivePath      string
	Tags             string
	Ldflags          string
	DestinationLabel string
}

type targetResult struct {
	Index            int    `json:"index"`
	OS               string `json:"os"`
	Arch             string `json:"arch"`
	File             string `json:"file"`
	SHA256           string `json:"sha256"`
	Size             int64  `json:"size"`
	UncompressedSize int64  `json:"uncompressed_size"`
	Format           string `json:"format"`
	Executable       string `json:"executable"`
}

type buildManifest struct {
	Version        string         `json:"version"`
	Commit         string         `json:"commit"`
	PreviousCommit string         `json:"previous_commit"`
	Development    bool           `json:"development"`
	Targets        []targetResult `json:"targets"`
}

func ParseArgs(args []string) (*Options, error) {
	opts := &Options{
		Mode:                   "full",
		BuildConcurrency:       4,
		CompressionConcurrency: 8,
	}

	var positional []string
	hasS := false
	hasC := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		lower := strings.ToLower(arg)

		switch {
		case !strings.HasPrefix(arg, "-"):
			positional = append(positional, arg)

		case lower == "-s" || lower == "--s":
			hasS = true
		case lower == "-c" || lower == "--c":
			hasC = true
		case lower == "-nb" || lower == "--nb":
			opts.NoBundle = true
		case lower == "-demo" || lower == "--demo":
			opts.Demo = true
		case lower == "-prepareonly" || lower == "--prepareonly" || lower == "-prepare-only" || lower == "--prepare-only":
			opts.PrepareOnly = true
		case lower == "-skippreparation" || lower == "--skippreparation" || lower == "-skip-preparation" || lower == "--skip-preparation":
			opts.SkipPreparation = true

		case strings.HasPrefix(lower, "-mode=") || strings.HasPrefix(lower, "--mode="):
			opts.Mode = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-mode" || lower == "--mode":
			if i+1 < len(args) {
				opts.Mode = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-suffix=") || strings.HasPrefix(lower, "--suffix="):
			opts.Suffix = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-suffix" || lower == "--suffix":
			if i+1 < len(args) {
				opts.Suffix = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-version=") || strings.HasPrefix(lower, "--version="):
			opts.Version = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-version" || lower == "--version":
			if i+1 < len(args) {
				opts.Version = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-development=") || strings.HasPrefix(lower, "--development="):
			opts.Development = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-development" || lower == "--development":
			if i+1 < len(args) {
				opts.Development = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-commit=") || strings.HasPrefix(lower, "--commit="):
			opts.Commit = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-commit" || lower == "--commit":
			if i+1 < len(args) {
				opts.Commit = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-previouscommit=") || strings.HasPrefix(lower, "--previouscommit=") ||
			strings.HasPrefix(lower, "-previous-commit=") || strings.HasPrefix(lower, "--previous-commit="):
			opts.PreviousCommit = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-previouscommit" || lower == "--previouscommit" || lower == "-previous-commit" || lower == "--previous-commit":
			if i+1 < len(args) {
				opts.PreviousCommit = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-target=") || strings.HasPrefix(lower, "--target="):
			opts.Target = strings.TrimSpace(arg[strings.Index(arg, "=")+1:])
		case lower == "-target" || lower == "--target":
			if i+1 < len(args) {
				opts.Target = strings.TrimSpace(args[i+1])
				i++
			}

		case strings.HasPrefix(lower, "-buildconcurrency=") || strings.HasPrefix(lower, "--buildconcurrency=") ||
			strings.HasPrefix(lower, "-build-concurrency=") || strings.HasPrefix(lower, "--build-concurrency="):
			v, err := strconv.Atoi(arg[strings.Index(arg, "=")+1:])
			if err == nil && v >= 1 && v <= 4 {
				opts.BuildConcurrency = v
			}
		case lower == "-buildconcurrency" || lower == "--buildconcurrency" || lower == "-build-concurrency" || lower == "--build-concurrency":
			if i+1 < len(args) {
				v, err := strconv.Atoi(args[i+1])
				if err == nil && v >= 1 && v <= 4 {
					opts.BuildConcurrency = v
				}
				i++
			}

		case strings.HasPrefix(lower, "-compressionconcurrency=") || strings.HasPrefix(lower, "--compressionconcurrency=") ||
			strings.HasPrefix(lower, "-compression-concurrency=") || strings.HasPrefix(lower, "--compression-concurrency="):
			v, err := strconv.Atoi(arg[strings.Index(arg, "=")+1:])
			if err == nil && v >= 1 && v <= 8 {
				opts.CompressionConcurrency = v
			}
		case lower == "-compressionconcurrency" || lower == "--compressionconcurrency" || lower == "-compression-concurrency" || lower == "--compression-concurrency":
			if i+1 < len(args) {
				v, err := strconv.Atoi(args[i+1])
				if err == nil && v >= 1 && v <= 8 {
					opts.CompressionConcurrency = v
				}
				i++
			}
		}
	}

	var filteredPositional []string
	for _, pos := range positional {
		if strings.EqualFold(pos, "demo") {
			opts.Demo = true
			continue
		}
		filteredPositional = append(filteredPositional, pos)
	}
	if strings.EqualFold(opts.Mode, "demo") {
		opts.Demo = true
		opts.Mode = "full"
	}
	if strings.EqualFold(opts.Suffix, "demo") {
		opts.Demo = true
		opts.Suffix = ""
	}
	if len(filteredPositional) > 0 {
		p0 := strings.ToLower(filteredPositional[0])
		if p0 == "s" || p0 == "c" || p0 == "full" || p0 == "nb" {
			opts.Mode = p0
		}
	}
	if len(filteredPositional) > 1 {
		p1 := strings.ToLower(filteredPositional[1])
		if p1 == "nb" {
			opts.Suffix = "nb"
		}
	}

	if opts.Mode == "nb" {
		opts.NoBundle = true
		opts.Mode = "full"
	}
	if opts.Suffix == "nb" {
		opts.NoBundle = true
	}

	if hasS && hasC {
		return nil, errors.New("Choose only one of -s or -c.")
	}
	if hasS {
		opts.Mode = "s"
	}
	if hasC {
		opts.Mode = "c"
	}

	if opts.PrepareOnly && opts.SkipPreparation {
		return nil, errors.New("-PrepareOnly and -SkipPreparation are mutually exclusive.")
	}
	if opts.Target != "" && opts.Mode != "full" {
		return nil, errors.New("-Target cannot be combined with a platform mode.")
	}

	return opts, nil
}

func Run(args []string) error {
	opts, err := ParseArgs(args)
	if err != nil {
		return err
	}

	invDir, err := os.Getwd()
	if err != nil {
		return err
	}
	opts.InvocationDirectory = invDir

	repoRoot := findRepoRoot(invDir)
	opts.RepositoryRoot = repoRoot

	if err := os.Chdir(repoRoot); err != nil {
		return err
	}
	defer func() {
		_ = os.Chdir(invDir)
	}()

	return runWithParsedOptions(opts)
}

func findRepoRoot(start string) string {
	dir := start
	for range 10 {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return start
}

func gitCmd(repoRoot string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=NUL",
		"GIT_CONFIG_SYSTEM=NUL",
		"XDG_CONFIG_HOME=NUL",
	)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func runWithParsedOptions(opts *Options) error {
	gitVersion := gitCmd(opts.RepositoryRoot, "rev-parse", "--short", "HEAD")
	if gitVersion == "" {
		gitVersion = "unknown"
	}

	version := opts.Version
	devString := opts.Development

	if version == "" {
		version = gitVersion
		if devString == "" {
			devString = "true"
		}
	} else if devString == "" {
		devString = "false"
	}

	isDev := strings.EqualFold(devString, "true") || devString == "1" || strings.EqualFold(devString, "yes")
	devValue := "false"
	if isDev {
		devValue = "true"
	}

	commitFull := strings.TrimSpace(opts.Commit)
	if commitFull == "" {
		commitFull = gitCmd(opts.RepositoryRoot, "rev-parse", "HEAD")
	}

	previousCommitFull := strings.TrimSpace(opts.PreviousCommit)
	if !isDev && previousCommitFull == "" && commitFull != "" {
		previousCommitFull = gitCmd(opts.RepositoryRoot, "log", "-1", "--format=%H", "-i", "--grep=^\\[release\\]", commitFull+"^")
		if previousCommitFull == "" {
			prevTag := gitCmd(opts.RepositoryRoot, "describe", "--tags", "--abbrev=0", commitFull+"^")
			if prevTag != "" {
				previousCommitFull = gitCmd(opts.RepositoryRoot, "rev-parse", prevTag+"^{commit}")
			}
		}
	}

	displayVersion := version
	if hexHashPattern.MatchString(version) && len(version) >= 7 {
		displayVersion = version[:7]
	}
	safeVersion := safeVersionPattern.ReplaceAllString(displayVersion, "_")

	releaseVersion := displayVersion
	if isDev {
		releaseVersion = "v2.1.0"
		relTag := gitCmd(opts.RepositoryRoot, "describe", "--tags", "--match", "v[0-9]*", "--abbrev=0")
		if relTag != "" {
			releaseVersion = relTag
		}
	}

	buildYear := gitCmd(opts.RepositoryRoot, "show", "-s", "--format=%ad", "--date=format:%Y", "HEAD")
	buildSequence := ""
	if buildYear != "" {
		buildSequence = gitCmd(opts.RepositoryRoot, "rev-list", "--count", "--since="+buildYear+"-01-01T00:00:00Z", "HEAD")
	}
	buildVersion := displayVersion
	if len(buildYear) == 4 && buildSequence != "" {
		buildVersion = fmt.Sprintf("%s.%s", buildYear, buildSequence)
	}

	// Resolve targets
	allTargets, err := inputs.LoadTargets(filepath.Join(opts.RepositoryRoot, "scripts", "build-targets.psd1"))
	if err != nil || len(allTargets) == 0 {
		allTargets = inputs.DefaultTargets()
	}

	var targets []Target
	switch opts.Mode {
	case "s":
		targets = []Target{
			{GOOS: "linux", GOARCH: "amd64"},
			{GOOS: "linux", GOARCH: "amd64v4"},
			{GOOS: "linux", GOARCH: "arm64"},
			{GOOS: "windows", GOARCH: "amd64"},
			{GOOS: "windows", GOARCH: "amd64v4"},
			{GOOS: "windows", GOARCH: "arm64"},
		}
	case "c":
		targets = []Target{
			{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH},
		}
	default:
		targets = allTargets
	}

	if opts.Target != "" {
		var matched []Target
		for _, t := range allTargets {
			if fmt.Sprintf("%s/%s", t.GOOS, t.GOARCH) == opts.Target {
				matched = append(matched, t)
			}
		}
		if len(matched) != 1 {
			return fmt.Errorf("Unknown release target: %s", opts.Target)
		}
		targets = matched
	}

	// Validate against dist list
	distListCmd := exec.Command("go", "tool", "dist", "list")
	distListOut, err := distListCmd.Output()
	if err == nil {
		available := make(map[string]bool)
		for line := range strings.SplitSeq(string(distListOut), "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				available[line] = true
			}
		}
		var unsupported []string
		for _, t := range targets {
			baseArch := t.GOARCH
			if m := amd64ArchPattern.FindStringSubmatch(t.GOARCH); len(m) > 1 {
				baseArch = "amd64"
			}
			platform := fmt.Sprintf("%s/%s", t.GOOS, baseArch)
			if !available[platform] {
				unsupported = append(unsupported, fmt.Sprintf("%s/%s", t.GOOS, t.GOARCH))
			}
		}
		if len(unsupported) > 0 {
			return fmt.Errorf("The installed Go toolchain does not support: %s. No substitute binaries will be published.", strings.Join(unsupported, ", "))
		}
	}

	distDir := filepath.Join(opts.RepositoryRoot, "dist")
	if !opts.NoBundle && !opts.PrepareOnly {
		_ = os.RemoveAll(distDir)
		if err := os.MkdirAll(distDir, 0o755); err != nil {
			return err
		}
	}

	// Preparation
	if !opts.SkipPreparation {
		if err := invokeProtobufGenerate(opts.RepositoryRoot); err != nil {
			return err
		}
		if err := buildFrontendAssets(opts.RepositoryRoot); err != nil {
			return err
		}
		licOutput := filepath.Join(opts.InvocationDirectory, "licenses")
		licArchive := filepath.Join(opts.InvocationDirectory, "license.zip")
		if err := licenses.Run([]string{"-root", opts.RepositoryRoot, "-output", licOutput, "-archive", licArchive}); err != nil {
			return fmt.Errorf("Dependency license generation failed: %w", err)
		}
	} else {
		for _, required := range []string{
			"pkg/pb/api.pb.go", "pkg/pb/session.pb.go",
			"internal/mail/data/disposable_domains.txt",
			"internal/service/frontend/renop-html/index.html",
			"internal/service/frontend/renop-html/dist/js/main.js",
		} {
			if _, err := os.Stat(filepath.Join(opts.RepositoryRoot, required)); err != nil {
				return fmt.Errorf("Prepared build input is missing: %s", required)
			}
		}
	}

	if opts.PrepareOnly {
		fmt.Println("Prepared shared build inputs.")
		return nil
	}

	// Temporary build workspace for staging
	buildWorkspace, err := os.MkdirTemp("", fmt.Sprintf("renop-build-%d-*", os.Getpid()))
	if err != nil {
		return err
	}
	defer func() {
		_ = os.RemoveAll(buildWorkspace)
	}()

	// Query GOEXPERIMENT base
	goExpOut, _ := exec.Command("go", "env", "GOEXPERIMENT").Output()
	baseExperiments := strings.TrimSpace(string(goExpOut))

	// Construct job specifications
	jobs := make([]jobSpec, len(targets))
	for i, target := range targets {
		actualArch := target.GOARCH
		goamd64 := ""
		if m := amd64ArchPattern.FindStringSubmatch(target.GOARCH); len(m) > 1 {
			actualArch = "amd64"
			if len(m) > 2 && m[2] != "" {
				goamd64 = m[2]
			} else {
				goamd64 = "v1"
			}
		}

		binaryExt := ""
		if target.GOOS == "windows" {
			binaryExt = ".exe"
		}

		var binaryPath, binaryName, archivePath string
		if opts.NoBundle {
			if len(targets) == 1 {
				binaryName = "renop" + binaryExt
			} else {
				binaryName = fmt.Sprintf("renop-%s-%s%s", target.GOOS, target.GOARCH, binaryExt)
			}
			binaryPath = filepath.Join(opts.InvocationDirectory, binaryName)
		} else {
			name := fmt.Sprintf("renop-%s-%s-%s", safeVersion, target.GOOS, target.GOARCH)
			stageDir := filepath.Join(buildWorkspace, fmt.Sprintf("stage-%d", i))
			_ = os.MkdirAll(stageDir, 0o755)
			binaryName = "renop" + binaryExt
			binaryPath = filepath.Join(stageDir, binaryName)
			archivePath = filepath.Join(distDir, name+".br")
		}

		ldflags := fmt.Sprintf("all=-o3 -fmth -s -w -X=renop/pkg/version.Version=%s -X=renop/pkg/version.SoftwareVersion=%s -X=renop/pkg/version.ReleaseVersion=%s -X=renop/pkg/version.BuildVersion=%s -X=renop/pkg/version.Development=%s -X=renop/pkg/version.Commit=%s -X=renop/pkg/version.PreviousCommit=%s",
			displayVersion, commitFull, releaseVersion, buildVersion, devValue, commitFull, previousCommitFull)

		if target.GOOS == "linux" {
			ldflags += " -X=runtime.godebugDefault=disablethp=1"
		}

		destLabel := binaryPath
		if !opts.NoBundle {
			destLabel = archivePath
		}

		tags := ""
		if opts.Demo {
			tags = "demo"
		}

		jobs[i] = jobSpec{
			Index:            i,
			Target:           target,
			ActualGOARCH:     actualArch,
			GOAMD64:          goamd64,
			BinaryName:       binaryName,
			BinaryPath:       binaryPath,
			ArchivePath:      archivePath,
			Tags:             tags,
			Ldflags:          ldflags,
			DestinationLabel: destLabel,
		}
	}

	// Concurrent Compilation & Compression Pipeline
	results := make([]targetResult, len(jobs))
	compileSem := make(chan struct{}, opts.BuildConcurrency)
	compressSem := make(chan struct{}, opts.CompressionConcurrency)

	var wg sync.WaitGroup
	var pipelineErr error
	var errOnce sync.Once

	setErr := func(err error) {
		errOnce.Do(func() {
			pipelineErr = err
		})
	}

	for _, job := range jobs {
		wg.Add(1)
		go func(j jobSpec) {
			defer wg.Done()

			compileSem <- struct{}{}
			fmt.Printf("Starting compile %s/%s -> %s\n", j.Target.GOOS, j.Target.GOARCH, j.BinaryPath)
			err := compileTarget(opts.RepositoryRoot, j, baseExperiments)
			<-compileSem

			if err != nil {
				setErr(fmt.Errorf("%s/%s compile failed: %w", j.Target.GOOS, j.Target.GOARCH, err))
				return
			}

			if opts.NoBundle {
				fmt.Printf("Completed %s/%s\n", j.Target.GOOS, j.Target.GOARCH)
				results[j.Index] = targetResult{
					Index:      j.Index,
					OS:         j.Target.GOOS,
					Arch:       j.Target.GOARCH,
					Executable: j.BinaryName,
				}
				return
			}

			fmt.Printf("Compiled %s/%s; queued asynchronous compression\n", j.Target.GOOS, j.Target.GOARCH)

			compressSem <- struct{}{}
			fmt.Printf("Starting compression %s/%s -> %s\n", j.Target.GOOS, j.Target.GOARCH, j.DestinationLabel)
			cSize, uSize, shaHex, err := compressBrotliFile(j.BinaryPath, j.ArchivePath, 11)
			<-compressSem

			if err != nil {
				setErr(fmt.Errorf("%s/%s compression failed: %w", j.Target.GOOS, j.Target.GOARCH, err))
				return
			}

			fmt.Printf("Completed %s/%s\n", j.Target.GOOS, j.Target.GOARCH)
			results[j.Index] = targetResult{
				Index:            j.Index,
				OS:               j.Target.GOOS,
				Arch:             j.Target.GOARCH,
				File:             filepath.Base(j.ArchivePath),
				SHA256:           shaHex,
				Size:             cSize,
				UncompressedSize: uSize,
				Format:           "brotli",
				Executable:       j.BinaryName,
			}
		}(job)
	}

	wg.Wait()

	if pipelineErr != nil {
		return pipelineErr
	}

	if !opts.NoBundle {
		manifest := buildManifest{
			Version:        displayVersion,
			Commit:         commitFull,
			PreviousCommit: previousCommitFull,
			Development:    isDev,
			Targets:        results,
		}
		manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return err
		}
		manifestBytes = append(manifestBytes, '\n')
		if err := fsutil.WriteFileAtomically(filepath.Join(distDir, "manifest.json"), manifestBytes); err != nil {
			return err
		}
	}

	finalDir := opts.InvocationDirectory
	pkgDesc := "without packaging"
	if !opts.NoBundle {
		finalDir = distDir
		pkgDesc = "with packages"
	}
	fmt.Printf("Built %d target(s) into %s %s\n", len(targets), finalDir, pkgDesc)
	return nil
}

func compileTarget(repoRoot string, job jobSpec, baseExperiments string) error {
	experiments := targetExperiment(job.ActualGOARCH, baseExperiments)

	buildArgs := []string{"build"}
	if tags := strings.TrimSpace(job.Tags); tags != "" {
		buildArgs = append(buildArgs, "-tags", tags)
	}
	buildArgs = append(buildArgs, "-ldflags", job.Ldflags, "-o", job.BinaryPath, ".")
	cmd := exec.Command("go", buildArgs...)
	cmd.Dir = repoRoot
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
		"GOOS="+job.Target.GOOS,
		"GOARCH="+job.ActualGOARCH,
		"GOEXPERIMENT="+experiments,
	)
	if job.GOAMD64 != "" {
		env = append(env, "GOAMD64="+job.GOAMD64)
	}
	cmd.Env = env

	if err := cmd.Run(); err != nil {
		return err
	}
	info, err := os.Stat(job.BinaryPath)
	if err != nil || info.IsDir() {
		return fmt.Errorf("target binary was not produced at %s", job.BinaryPath)
	}
	return nil
}

func targetExperiment(actualArch, baseExperiments string) string {
	var opts []string
	for opt := range strings.SplitSeq(strings.TrimSpace(baseExperiments), ",") {
		opt = strings.TrimSpace(opt)
		if opt != "" {
			opts = append(opts, opt)
		}
	}
	if !slices.Contains(opts, "simd") && !slices.Contains(opts, "nosimd") && !slices.Contains(opts, "none") {
		if actualArch == "amd64" || actualArch == "wasm" {
			opts = append(opts, "simd")
		} else {
			opts = append(opts, "nosimd")
		}
	}
	return strings.Join(opts, ",")
}

func invokeProtobufGenerate(repoRoot string) error {
	fmt.Println("Generating protobuf (Go)...")
	if _, err := exec.LookPath("protoc"); err != nil {
		return errors.New("protoc not found on PATH. Install Protocol Buffers compiler to build.")
	}
	if _, err := exec.LookPath("protoc-gen-go"); err != nil {
		fmt.Println("Installing protoc-gen-go...")
		installCmd := exec.Command("go", "install", "google.golang.org/protobuf/cmd/protoc-gen-go@latest")
		installCmd.Dir = repoRoot
		if err := installCmd.Run(); err != nil {
			return fmt.Errorf("go install protoc-gen-go failed: %w", err)
		}
	}

	protoFiles := []string{
		filepath.Join(repoRoot, "proto", "api", "v1", "api.proto"),
		filepath.Join(repoRoot, "proto", "storage", "v1", "session.proto"),
	}
	extra, _ := filepath.Glob(filepath.Join(repoRoot, "proto", "api", "v1", "*.proto"))
	for _, f := range extra {
		if !strings.HasSuffix(f, "api.proto") {
			protoFiles = append(protoFiles, f)
		}
	}

	args := []string{"-I", filepath.Join(repoRoot, "proto"), "--go_out=" + repoRoot, "--go_opt=module=github.com/404Setup/RenoP"}
	args = append(args, protoFiles...)
	cmd := exec.Command("protoc", args...)
	cmd.Dir = repoRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("protoc (Go) failed: %w", err)
	}

	for _, gen := range []string{"pkg/pb/api.pb.go", "pkg/pb/session.pb.go"} {
		if _, err := os.Stat(filepath.Join(repoRoot, gen)); err != nil {
			return fmt.Errorf("protoc did not produce %s", gen)
		}
	}
	return nil
}

func buildFrontendAssets(repoRoot string) error {
	frontendDir := filepath.Join(repoRoot, "packages", "renop-html")
	if _, err := os.Stat(filepath.Join(frontendDir, "package.json")); err != nil {
		return fmt.Errorf("Frontend package.json not found at %s", frontendDir)
	}

	fmt.Println("Building frontend assets (protobuf + Rolldown JS + CSS + precompression)...")
	if _, err := os.Stat(filepath.Join(frontendDir, "node_modules")); err != nil {
		pnpmCmd := exec.Command("pnpm", "install")
		if _, err := os.Stat(filepath.Join(repoRoot, "pnpm-lock.yaml")); err == nil {
			pnpmCmd = exec.Command("pnpm", "install", "--frozen-lockfile")
		}
		pnpmCmd.Dir = repoRoot
		pnpmCmd.Stdout = os.Stdout
		pnpmCmd.Stderr = os.Stderr
		if err := pnpmCmd.Run(); err != nil {
			return fmt.Errorf("pnpm install failed: %w", err)
		}
	}

	buildCmd := exec.Command("pnpm", "run", "build")
	buildCmd.Dir = frontendDir
	buildCmd.Stdout = os.Stdout
	buildCmd.Stderr = os.Stderr
	if err := buildCmd.Run(); err != nil {
		return fmt.Errorf("frontend pnpm run build failed: %w", err)
	}
	return nil
}

type countingWriter struct {
	writer io.Writer
	count  int64
}

func (cw *countingWriter) Write(p []byte) (n int, err error) {
	n, err = cw.writer.Write(p)
	cw.count += int64(n)
	return n, err
}

func compressBrotliFile(inputPath, outputPath string, quality int) (int64, int64, string, error) {
	in, err := os.Open(inputPath)
	if err != nil {
		return 0, 0, "", err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return 0, 0, "", err
	}
	uncompressedSize := info.Size()

	outDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 0, 0, "", err
	}
	tmp, err := os.CreateTemp(outDir, ".renop-brotli-*")
	if err != nil {
		return 0, 0, "", err
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()

	hasher := sha256.New()
	counter := &countingWriter{writer: io.MultiWriter(tmp, hasher)}
	buffered := bufio.NewWriterSize(counter, 256<<10)

	sizeHint := uint(0)
	if uint64(uncompressedSize) <= uint64(^uint(0)) {
		sizeHint = uint(uncompressedSize)
	}
	writer, err := brrr.NewWriterOptions(buffered, quality, brrr.WriterOptions{SizeHint: sizeHint})
	if err != nil {
		return 0, 0, "", err
	}

	buf := make([]byte, 256<<10)
	if _, err := io.CopyBuffer(writer, in, buf); err != nil {
		_ = writer.Close()
		return 0, 0, "", err
	}
	if err := writer.Close(); err != nil {
		return 0, 0, "", err
	}
	if err := buffered.Flush(); err != nil {
		return 0, 0, "", err
	}
	if err := tmp.Close(); err != nil {
		return 0, 0, "", err
	}
	if err := os.Rename(tmpPath, outputPath); err != nil {
		return 0, 0, "", err
	}
	return counter.count, uncompressedSize, hex.EncodeToString(hasher.Sum(nil)), nil
}
