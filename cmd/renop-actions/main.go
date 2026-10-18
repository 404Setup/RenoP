/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Command renop-actions provides unified workflow automation steps for RenoP CI/CD.
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"regexp"
	"renop/pkg/automation/containerpublish"
	"renop/pkg/automation/inputs"
	"renop/pkg/automation/licenses"
	"renop/pkg/automation/releasepublish"
	"strings"

	"renop/pkg/hex"
)

type Target = inputs.Target

type TargetDescriptor struct {
	OS               string `json:"os"`
	Arch             string `json:"arch"`
	File             string `json:"file"`
	SHA256           string `json:"sha256"`
	Size             int64  `json:"size"`
	UncompressedSize int64  `json:"uncompressed_size"`
	Format           string `json:"format"`
	Executable       string `json:"executable"`
}

type Manifest struct {
	Version        string             `json:"version"`
	Commit         string             `json:"commit"`
	PreviousCommit string             `json:"previous_commit"`
	Development    bool               `json:"development"`
	Targets        []TargetDescriptor `json:"targets"`
}

var defaultTargets = inputs.DefaultTargets()

var sha256Pattern = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
var hexHashPattern = regexp.MustCompile(`^(?i:[0-9a-f]{40}|[0-9a-f]{64})$`)
var safeVersionPattern = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func main() {
	if err := runAction(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runAction(arguments []string) error {
	step, remainingArgs := parseStep(arguments)
	if step == "" {
		return fmt.Errorf("Usage: renop-actions -step <build|assemble|validate-payload|sign-release|publish-update|licenses|build-target|compress-target|package-matrix-target|test-databases-wslc|prepare-container|changelog|release-index|build-info-pb|disposable-domains|count> [options]")
	}

	var err error
	switch step {
	case "build", "cross-build":
		err = runBuild(remainingArgs)
	case "sign-release":
		err = runSignRelease(remainingArgs)
	case "publish-update":
		err = releasepublish.Run(remainingArgs)
	case "licenses":
		err = licenses.Run(remainingArgs)
	case "prepare-container", "prepare-container-publish":
		err = containerpublish.Run(remainingArgs)
	case "build-target":
		err = runBuildTarget(remainingArgs)
	case "compress-target":
		err = runCompressTarget(remainingArgs)
	case "package-matrix-target":
		err = runPackageMatrixTarget(remainingArgs)
	case "test-databases-wslc":
		err = runTestDatabasesWSLC(remainingArgs)
	case "assemble":
		err = runAssemble(remainingArgs)
	case "validate-payload", "validate", "test-release-payload", "test-payload":
		err = runValidatePayload(remainingArgs)
	case "changelog":
		err = runChangelog(remainingArgs)
	case "release-index", "inventory":
		err = runReleaseIndex(remainingArgs)
	case "build-info-pb", "info-pb", "update-info":
		err = runBuildInfoPb(remainingArgs)
	case "disposable-domains", "update-disposable-domains":
		err = runUpdateDisposableDomains(remainingArgs)
	case "count-loc", "count":
		err = runCount(remainingArgs)
	default:
		err = fmt.Errorf("unknown step: %s", step)
	}

	return err
}

func parseStep(args []string) (string, []string) {
	if len(args) == 0 {
		return "", nil
	}
	// Check positional step
	if !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	// Check -step or --step
	for i := range args {
		if (args[i] == "-step" || args[i] == "--step") && i+1 < len(args) {
			step := args[i+1]
			remaining := append(append([]string{}, args[:i]...), args[i+2:]...)
			return step, remaining
		}
		if strings.HasPrefix(args[i], "-step=") || strings.HasPrefix(args[i], "--step=") {
			parts := strings.SplitN(args[i], "=", 2)
			step := parts[1]
			remaining := append(append([]string{}, args[:i]...), args[i+1:]...)
			return step, remaining
		}
	}
	// Backward-compatibility: if -url is passed, treat as release-index
	for _, a := range args {
		if a == "-url" || strings.HasPrefix(a, "-url=") {
			return "release-index", args
		}
	}
	return "", args
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
