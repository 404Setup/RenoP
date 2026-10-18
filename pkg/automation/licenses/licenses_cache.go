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
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"renop/pkg/automation/inputs"
	"renop/pkg/automation/network"
	"renop/pkg/fsutil"
	"renop/pkg/hex"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-json"
	"github.com/klauspost/compress/zip"
	"golang.org/x/mod/modfile"
)

var (
	datasetCacheMu        sync.RWMutex
	activeDatasetCacheDir string
)

func setDatasetCacheDir(dir string) {
	datasetCacheMu.Lock()
	activeDatasetCacheDir = dir
	datasetCacheMu.Unlock()
}

func getDatasetCacheDir() string {
	datasetCacheMu.RLock()
	defer datasetCacheMu.RUnlock()
	return activeDatasetCacheDir
}

func resolveLicenseCacheDir(root, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	if env := strings.TrimSpace(os.Getenv("RENOP_LICENSE_CACHE_DIR")); env != "" {
		return env
	}
	return filepath.Join(root, ".gocache", "license-cache")
}

func fetchDatasetLicense(ctx context.Context, source DomainSource) ([]byte, string, string, error) {
	filename := "LICENSE"
	expected := "1e63718e48c04e3788330b7bc6ab0d0a22985522ebe9201636deb26c3a07ab68"
	if source.Repository == "disposable-email-domains/disposable-email-domains" {
		filename = "LICENSE.txt"
		expected = "71e4e05374bd16288e638ede168482f8642204fdb90aede848c9fcdf44730026"
	}
	url := "https://raw.githubusercontent.com/" + source.Repository + "/" + source.Commit + "/" + filename
	cacheBase := getDatasetCacheDir()
	var cacheFile string
	if cacheBase != "" {
		cacheFile = filepath.Join(cacheBase, "datasets", expected+".txt")
		if cached, err := os.ReadFile(cacheFile); err == nil {
			sum := sha256.Sum256(cached)
			if hex.EncodeToString(sum[:]) == expected {
				return cached, url, expected, nil
			}
		}
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", "", err
	}
	response, err := network.NewClient(30 * time.Second).Do(request)
	if err != nil {
		return nil, "", "", fmt.Errorf("read pinned dataset license %s: %w", source.Repository, err)
	}
	content, readErr := io.ReadAll(io.LimitReader(response.Body, (2<<20)+1))
	closeErr := response.Body.Close()
	if response.StatusCode != http.StatusOK || len(content) == 0 || len(content) > 2<<20 {
		return nil, "", "", fmt.Errorf("dataset license %s returned HTTP %d or invalid length", source.Repository, response.StatusCode)
	}
	if err := errors.Join(readErr, closeErr); err != nil {
		return nil, "", "", err
	}
	checksum := sha256.Sum256(content)
	actualHex := hex.EncodeToString(checksum[:])
	if actualHex != expected {
		return nil, "", "", fmt.Errorf("dataset license checksum mismatch for %s", source.Repository)
	}
	if cacheFile != "" {
		if err := os.MkdirAll(filepath.Dir(cacheFile), 0755); err == nil {
			_ = os.WriteFile(cacheFile, content, 0644)
		}
	}
	return content, url, actualHex, nil
}

func computeLicenseInputFingerprint(root string) (string, error) {
	if workspace := os.Getenv("GOWORK"); workspace != "" && workspace != "off" {
		return "", errors.New("workspace dependencies require a fresh inventory")
	}
	if os.Getenv("GOWORK") != "off" {
		directory, err := filepath.Abs(root)
		if err != nil {
			return "", err
		}
		for {
			if _, err := os.Stat(filepath.Join(directory, "go.work")); err == nil {
				return "", errors.New("workspace dependencies require a fresh inventory")
			}
			parent := filepath.Dir(directory)
			if parent == directory {
				break
			}
			directory = parent
		}
	}
	if manifest, err := os.ReadFile(filepath.Join(root, "go.mod")); err == nil {
		module, err := modfile.Parse("go.mod", manifest, nil)
		if err != nil {
			return "", err
		}
		for _, replacement := range module.Replace {
			if replacement.New.Version == "" {
				return "", errors.New("local replacements require a fresh inventory")
			}
		}
	}
	hasher := sha256.New()
	_, _ = fmt.Fprintf(hasher, "generator:renop-actions/licenses/v1\ngoos:%s\ngoarch:%s\ngoversion:%s\n", runtime.GOOS, runtime.GOARCH, runtime.Version())
	_, _ = fmt.Fprintf(hasher, "goroot:%s\n", runtime.GOROOT())
	_, _ = fmt.Fprintf(hasher, "source_date_epoch:%s\n", os.Getenv("SOURCE_DATE_EPOCH"))
	for _, name := range []string{"GOFLAGS", "GOEXPERIMENT", "GOENV", "GOWORK"} {
		_, _ = fmt.Fprintf(hasher, "env:%s:%s\n", name, os.Getenv(name))
	}
	if strings.Contains(os.Getenv("GOFLAGS"), "-modfile") || strings.Contains(os.Getenv("GOFLAGS"), "-overlay") {
		return "", errors.New("mutable Go build inputs require a fresh inventory")
	}
	goEnv := os.Getenv("GOENV")
	if goEnv == "" {
		if configDirectory, err := os.UserConfigDir(); err == nil {
			goEnv = filepath.Join(configDirectory, "go", "env")
		}
	}
	if goEnv != "" && goEnv != "off" {
		if data, err := os.ReadFile(goEnv); err == nil {
			if strings.Contains(string(data), "-modfile") || strings.Contains(string(data), "-overlay") {
				return "", errors.New("mutable Go build inputs require a fresh inventory")
			}
			for line := range strings.SplitSeq(string(data), "\n") {
				name, value, _ := strings.Cut(strings.TrimSpace(line), "=")
				if name == "GOWORK" && value != "" && value != "off" {
					return "", errors.New("workspace dependencies require a fresh inventory")
				}
			}
			sum := sha256.Sum256(data)
			_, _ = fmt.Fprintf(hasher, "goenv:%x\n", sum)
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	for _, src := range inputs.DisposableSources() {
		_, _ = fmt.Fprintf(hasher, "dataset:%s@%s:%s\n", src.Repository, src.Commit, src.SHA256)
	}
	inputs := []string{
		"go.mod",
		"go.sum",
		"package.json",
		"pnpm-lock.yaml",
		"pnpm-workspace.yaml",
		"packages/renop-html/package.json",
		"packages/renop-i18n/package.json",
		"web/package.json",
		"scripts/build-targets.psd1",
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			inputs = append(inputs, entry.Name())
		}
	}
	for _, directory := range []string{"cmd", "internal", "pkg", "packages"} {
		base := filepath.Join(root, directory)
		err := filepath.WalkDir(base, func(filename string, entry fs.DirEntry, walkErr error) error {
			if os.IsNotExist(walkErr) && filename == base {
				return nil
			}
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				switch entry.Name() {
				case "node_modules", "dist", ".git":
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(entry.Name(), ".go") && entry.Name() != "package.json" {
				return nil
			}
			relative, err := filepath.Rel(root, filename)
			if err != nil {
				return err
			}
			inputs = append(inputs, filepath.ToSlash(relative))
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	for _, rel := range inputs {
		full := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(full)
		if err != nil {
			if os.IsNotExist(err) {
				_, _ = fmt.Fprintf(hasher, "missing:%s\n", rel)
				continue
			}
			return "", err
		}
		sum := sha256.Sum256(data)
		_, _ = fmt.Fprintf(hasher, "file:%s:%s\n", rel, hex.EncodeToString(sum[:]))
	}
	sum := hasher.Sum(nil)
	return hex.EncodeToString(sum[:]), nil
}

func executeLicenses(ctx context.Context, root, output, archive, cacheDir string, noCache bool) error {
	resolvedCache := resolveLicenseCacheDir(root, cacheDir)
	if noCache {
		resolvedCache = ""
	}
	setDatasetCacheDir(resolvedCache)

	parent := filepath.Dir(output)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	var bundleCacheZip string
	var bundleCacheIndexHash string
	if !noCache && resolvedCache != "" {
		if fp, err := computeLicenseInputFingerprint(root); err == nil {
			bundleCacheZip = filepath.Join(resolvedCache, "bundles", fp+".zip")
			bundleCacheIndexHash = filepath.Join(resolvedCache, "bundles", fp+".index.sha256")
		}
	}

	// Fast path: if both cached bundle and existing output match the current input fingerprint and pass full verification, skip regeneration.
	if bundleCacheZip != "" && bundleCacheIndexHash != "" {
		if expectedIndexBytes, err := os.ReadFile(bundleCacheIndexHash); err == nil {
			expectedIndexSum := strings.TrimSpace(string(expectedIndexBytes))
			if expectedIndexSum != "" && isExistingLicenseUpToDate(output, archive, expectedIndexSum) {
				fmt.Println("License inventory up to date (cache hit).")
				return nil
			}
		}
	}

	tempRoot, err := os.MkdirTemp(parent, ".renop-license-*")
	if err != nil {
		return err
	}
	completed := false
	defer func() {
		if completed {
			_ = os.RemoveAll(tempRoot)
		} else {
			fmt.Fprintf(os.Stderr, "Warning: License build failed; working files are preserved at %s\n", tempRoot)
		}
	}()

	stagingOutput := filepath.Join(tempRoot, "licenses")
	stagingArchive := filepath.Join(tempRoot, "license.zip")

	restoredFromCache := false
	if bundleCacheZip != "" {
		expectedIndex, indexErr := os.ReadFile(bundleCacheIndexHash)
		if indexErr == nil {
			if err := restoreLicenseBundleFromCache(bundleCacheZip, stagingOutput, stagingArchive); err == nil {
				restoredFromCache = isExistingLicenseUpToDate(stagingOutput, stagingArchive, strings.TrimSpace(string(expectedIndex)))
			}
		}
		if restoredFromCache {
			fmt.Println("Restored license inventory from cache.")
		} else {
			if err := os.RemoveAll(stagingOutput); err != nil {
				return err
			}
			if err := os.Remove(stagingArchive); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}

	if !restoredFromCache {
		components, err := collectLicenseComponents(ctx, root)
		if err != nil {
			return err
		}
		if err := writeLicenseInventory(ctx, components, inputs.DisposableSources(), stagingOutput, stagingArchive); err != nil {
			return err
		}
		if bundleCacheZip != "" {
			_ = saveLicenseBundleToCache(stagingOutput, stagingArchive, bundleCacheZip, bundleCacheIndexHash)
		}
	}

	if err := replaceLicenseInventoryInWorkspace(tempRoot, stagingOutput, stagingArchive, output, archive); err != nil {
		return err
	}
	completed = true
	return nil
}

func isExistingLicenseUpToDate(output, archive, expectedIndexSum string) bool {
	indexData, err := os.ReadFile(filepath.Join(output, "index.json"))
	if err != nil {
		return false
	}
	sum := sha256.Sum256(indexData)
	if hex.EncodeToString(sum[:]) != expectedIndexSum {
		return false
	}
	if archive != "" {
		if _, err := os.Stat(archive); err != nil {
			return false
		}
	}
	return validateExistingLicenseOutput(output, archive) == nil
}

func saveLicenseBundleToCache(stagingOutput, stagingArchive, bundleCacheZip, bundleCacheIndexHash string) error {
	if err := os.MkdirAll(filepath.Dir(bundleCacheZip), 0755); err != nil {
		return err
	}
	indexData, err := os.ReadFile(filepath.Join(stagingOutput, "index.json"))
	if err != nil {
		return err
	}
	indexSum := sha256.Sum256(indexData)
	temporary, err := os.CreateTemp(filepath.Dir(bundleCacheZip), ".renop-bundle-*")
	if err != nil {
		return err
	}
	tempZip := temporary.Name()
	defer os.Remove(tempZip)
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := copyFileContents(stagingArchive, tempZip); err != nil {
		_ = os.Remove(tempZip)
		return err
	}
	if err := os.Rename(tempZip, bundleCacheZip); err != nil {
		_ = os.Remove(tempZip)
		return err
	}
	return fsutil.WriteFileAtomically(bundleCacheIndexHash, []byte(hex.EncodeToString(indexSum[:])+"\n"))
}

func restoreLicenseBundleFromCache(bundleCacheZip, stagingOutput, stagingArchive string) error {
	reader, err := zip.OpenReader(bundleCacheZip)
	if err != nil {
		return err
	}
	defer reader.Close()

	if err := os.MkdirAll(stagingOutput, 0755); err != nil {
		return err
	}
	cleanOutput := filepath.Clean(stagingOutput)
	prefix := cleanOutput + string(filepath.Separator)

	for _, entry := range reader.File {
		name := filepath.ToSlash(entry.Name)
		if !strings.HasPrefix(name, "licenses/") {
			return fmt.Errorf("unexpected cached zip entry %s", entry.Name)
		}
		rel := strings.TrimPrefix(name, "licenses/")
		if rel == "" || strings.HasSuffix(rel, "/") {
			continue
		}
		targetPath := filepath.Clean(filepath.Join(stagingOutput, filepath.FromSlash(rel)))
		if !strings.HasPrefix(targetPath, prefix) {
			return fmt.Errorf("cached zip entry escapes output: %s", entry.Name)
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}
		rc, err := entry.Open()
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, (4<<20)+1))
		closeErr := rc.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return err
		}
		if len(data) > 4<<20 {
			return fmt.Errorf("cached zip entry %s exceeds size limit", entry.Name)
		}
		if err := os.WriteFile(targetPath, data, 0644); err != nil {
			return err
		}
	}
	return copyFileContents(bundleCacheZip, stagingArchive)
}

func copyFileContents(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	return errors.Join(copyErr, out.Close())
}

func assertSafeReplacementCandidate(path string, allowFile bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if fsutil.IsLinkOrReparse(info) {
		return fmt.Errorf("refusing to replace link or reparse point: %s", path)
	}
	if !info.IsDir() && !allowFile {
		return fmt.Errorf("refusing to replace non-directory license output: %s", path)
	}
	return nil
}

func validateExistingLicenseOutput(destination, archive string) error {
	if err := assertSafeReplacementCandidate(destination, false); err != nil {
		return err
	}
	if archive != "" {
		if err := assertSafeReplacementCandidate(archive, true); err != nil {
			return err
		}
	}
	destInfo, destErr := os.Lstat(destination)
	hasDest := destErr == nil
	if destErr != nil && !os.IsNotExist(destErr) {
		return destErr
	}
	hasArch := false
	if archive != "" {
		if archInfo, archErr := os.Lstat(archive); archErr == nil {
			if archInfo.IsDir() {
				return fmt.Errorf("refusing to replace directory license archive: %s", archive)
			}
			hasArch = true
		} else if !os.IsNotExist(archErr) {
			return archErr
		}
	}
	if !hasDest && !hasArch {
		return nil
	}
	if archive != "" && hasDest != hasArch {
		return fmt.Errorf("refusing to replace incomplete license output: %s", destination)
	}
	if !hasDest {
		return fmt.Errorf("refusing to replace license archive without verified license directory: %s", archive)
	}
	if !destInfo.IsDir() {
		return fmt.Errorf("refusing to replace non-directory license output: %s", destination)
	}

	indexPath := filepath.Join(destination, "index.json")
	spdxPath := filepath.Join(destination, "inventory.spdx.json")
	if _, err := os.Lstat(indexPath); err != nil {
		return fmt.Errorf("refusing to replace unverified license output: %s", destination)
	}
	if _, err := os.Lstat(spdxPath); err != nil {
		return fmt.Errorf("refusing to replace unverified license output: %s", destination)
	}

	rawIndex, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	var index licenseInventory
	if err := json.UnmarshalOf(rawIndex, &index); err != nil {
		return fmt.Errorf("refusing to replace invalid license inventory: %w", err)
	}
	if index.Generator != "renop-actions/licenses/v1" || len(index.Files) == 0 || index.Checksums == nil {
		return fmt.Errorf("refusing to replace unrecognized license output: %s", destination)
	}

	expected := map[string]bool{
		"index.json":          true,
		"inventory.spdx.json": true,
	}
	cleanDest := filepath.Clean(destination)
	destPrefix := cleanDest + string(filepath.Separator)

	for _, file := range index.Files {
		entry := strings.TrimSpace(file)
		if entry == "" || strings.Contains(entry, `\`) || strings.HasPrefix(entry, "/") || strings.Contains(entry, "..") {
			return fmt.Errorf("refusing to replace license output with unsafe file entry: %s", entry)
		}
		sum, ok := index.Checksums[entry]
		if !ok || len(sum) != 64 {
			return fmt.Errorf("refusing to replace license output with missing checksum: %s", entry)
		}
		target := filepath.Clean(filepath.Join(destination, filepath.FromSlash(entry)))
		if !strings.HasPrefix(target, destPrefix) {
			return fmt.Errorf("refusing to replace license output with escaping path: %s", entry)
		}
		info, err := os.Lstat(target)
		if err != nil || info.IsDir() || fsutil.IsLinkOrReparse(info) {
			return fmt.Errorf("refusing to replace license output with missing or linked file: %s", entry)
		}
		content, err := os.ReadFile(target)
		if err != nil {
			return err
		}
		actual := sha256.Sum256(content)
		if !strings.EqualFold(hex.EncodeToString(actual[:]), sum) {
			return fmt.Errorf("refusing to replace modified license file: %s", entry)
		}
		expected[entry] = true
	}

	walkErr := filepath.WalkDir(destination, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == destination {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if fsutil.IsLinkOrReparse(info) {
			return fmt.Errorf("refusing to replace license output containing link or reparse point: %s", path)
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(destination, path)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		if !expected[slashRel] {
			return fmt.Errorf("refusing to replace license output with unexpected file: %s", slashRel)
		}
		return nil
	})
	if walkErr != nil {
		return walkErr
	}

	if hasArch {
		if err := validateExistingLicenseArchive(destination, archive, expected, index.Checksums); err != nil {
			return err
		}
	}
	return nil
}

func validateExistingLicenseArchive(destination, archive string, expected map[string]bool, checksums map[string]string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return fmt.Errorf("refusing to replace invalid license archive %s: %w", archive, err)
	}
	defer zr.Close()

	seen := make(map[string]bool)
	for _, entry := range zr.File {
		entryName := filepath.ToSlash(entry.Name)
		if strings.HasSuffix(entryName, "/") {
			continue
		}
		if !strings.HasPrefix(entryName, "licenses/") {
			return fmt.Errorf("refusing to replace license archive with unexpected entry: %s", entryName)
		}
		rel := strings.TrimPrefix(entryName, "licenses/")
		if !expected[rel] || seen[rel] {
			return fmt.Errorf("refusing to replace license archive with unexpected or duplicate file: %s", entryName)
		}
		rc, err := entry.Open()
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, (4<<20)+1))
		closeErr := rc.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		actualHex := hex.EncodeToString(sum[:])

		var expectedHex string
		if rel == "index.json" || rel == "inventory.spdx.json" {
			diskBytes, err := os.ReadFile(filepath.Join(destination, filepath.FromSlash(rel)))
			if err != nil {
				return err
			}
			diskSum := sha256.Sum256(diskBytes)
			expectedHex = hex.EncodeToString(diskSum[:])
		} else {
			expectedHex = checksums[rel]
		}
		if !strings.EqualFold(actualHex, expectedHex) {
			return fmt.Errorf("refusing to replace modified license archive entry: %s", entryName)
		}
		seen[rel] = true
	}
	if len(seen) != len(expected) {
		return fmt.Errorf("refusing to replace incomplete license archive: %s", archive)
	}
	return nil
}

func replaceLicenseInventory(stagingOutput, stagingArchive, output, archive string) error {
	parent := filepath.Dir(output)
	workspace, err := os.MkdirTemp(parent, ".renop-license-*")
	if err != nil {
		return err
	}
	if err := replaceLicenseInventoryInWorkspace(workspace, stagingOutput, stagingArchive, output, archive); err != nil {
		return err
	}
	return os.RemoveAll(workspace)
}

func replaceLicenseInventoryInWorkspace(workspace, stagingOutput, stagingArchive, output, archive string) error {
	if err := validateExistingLicenseOutput(output, archive); err != nil {
		return err
	}
	backupOutput := filepath.Join(workspace, "previous-licenses")
	backupArchive := filepath.Join(workspace, "previous-license.zip")

	hadOutput := false
	hadArchive := false
	installedOutput := false
	installedArchive := false

	rollback := func() error {
		var failures []error
		if installedOutput {
			failures = append(failures, os.Rename(output, filepath.Join(workspace, "failed-licenses")))
		}
		if installedArchive {
			failures = append(failures, os.Rename(archive, filepath.Join(workspace, "failed-license.zip")))
		}
		if hadOutput {
			failures = append(failures, os.Rename(backupOutput, output))
		}
		if hadArchive {
			failures = append(failures, os.Rename(backupArchive, archive))
		}
		return errors.Join(failures...)
	}

	if _, err := os.Lstat(output); err == nil {
		if err := os.Rename(output, backupOutput); err != nil {
			return err
		}
		hadOutput = true
	}
	if archive != "" {
		if _, err := os.Lstat(archive); err == nil {
			if err := os.Rename(archive, backupArchive); err != nil {
				return errors.Join(err, rollback())
			}
			hadArchive = true
		}
	}

	if err := os.Rename(stagingOutput, output); err != nil {
		return errors.Join(err, rollback())
	}
	installedOutput = true
	if archive != "" {
		if err := os.Rename(stagingArchive, archive); err != nil {
			return errors.Join(err, rollback())
		}
		installedArchive = true
	}

	if hadOutput {
		_ = os.RemoveAll(backupOutput)
	}
	if hadArchive {
		_ = os.RemoveAll(backupArchive)
	}
	return nil
}
