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
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"renop/pkg/automation/inputs"
	"renop/pkg/hex"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-json"
	"github.com/klauspost/compress/zip"
)

type DomainSource = inputs.DomainSource

type licenseComponent struct {
	Name       string   `json:"name"`
	Version    string   `json:"version"`
	Ecosystem  string   `json:"ecosystem"`
	License    string   `json:"license"`
	Files      []string `json:"files"`
	Directory  string   `json:"-"`
	Repository string   `json:"-"`
}

type licenseInventory struct {
	Generator  string             `json:"generator"`
	Files      []string           `json:"files"`
	Checksums  map[string]string  `json:"checksums"`
	Components []licenseComponent `json:"components"`
}

type licenseModule struct {
	Path    string
	Version string
	Dir     string
	Main    bool
	Replace *licenseModule
}

type licenseNode struct {
	Name                 string                 `json:"name"`
	Path                 string                 `json:"path"`
	Version              string                 `json:"version"`
	Dependencies         map[string]licenseNode `json:"dependencies"`
	DevDependencies      map[string]licenseNode `json:"devDependencies"`
	OptionalDependencies map[string]licenseNode `json:"optionalDependencies"`
}

func Run(arguments []string) error {
	flags := flag.NewFlagSet("licenses", flag.ContinueOnError)
	root := flags.String("root", ".", "Repository with installed Go and pnpm dependencies")
	output := flags.String("output", "licenses", "New license directory")
	archive := flags.String("archive", "license.zip", "ZIP containing the license directory")
	cacheDir := flags.String("cache-dir", "", "Optional license cache directory")
	noCache := flags.Bool("no-cache", false, "Bypass license bundle and dataset caches")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return executeLicenses(ctx, *root, *output, *archive, *cacheDir, *noCache)
}

func licenseCommand(ctx context.Context, root, name string, arguments ...string) ([]byte, error) {
	return licenseTargetCommand(ctx, root, nil, name, arguments...)
}

func licenseTargetCommand(ctx context.Context, root string, target *inputs.Target, name string, arguments ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, name, arguments...)
	if runtime.GOOS == "windows" && name == "pnpm" {
		command = exec.CommandContext(ctx, "cmd.exe", append([]string{"/d", "/c", "pnpm"}, arguments...)...)
	}
	command.Dir = root
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=NUL", "GIT_CONFIG_SYSTEM=NUL", "XDG_CONFIG_HOME=NUL")
	if target != nil {
		command.Env = append(command.Env, "GOOS="+target.GOOS, "GOARCH="+target.GOARCH, "CGO_ENABLED=0")
	}
	output, err := command.Output()
	if err != nil {
		if failure, ok := errors.AsType[*exec.ExitError](err); ok {
			details := string(failure.Stderr)
			if len(details) > 2048 {
				details = details[:2048]
			}
			return nil, fmt.Errorf("license inventory command %s failed: %w: %s", name, err, strings.TrimSpace(details))
		}
		return nil, fmt.Errorf("license inventory command %s failed: %w", name, err)
	}
	return output, nil
}

func collectLicenseComponents(ctx context.Context, root string) ([]licenseComponent, error) {
	targets, err := inputs.LoadTargets(filepath.Join(root, "scripts", "build-targets.psd1"))
	if err != nil {
		return nil, err
	}
	targets = append(targets, inputs.Target{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH})
	seenTargets := make(map[string]bool)
	var uniqueTargets []inputs.Target
	for _, target := range targets {
		if strings.HasPrefix(target.GOARCH, "amd64") {
			target.GOARCH = "amd64"
		}
		identity := target.GOOS + "/" + target.GOARCH
		if seenTargets[identity] {
			continue
		}
		seenTargets[identity] = true
		uniqueTargets = append(uniqueTargets, target)
	}

	var pnpmData []byte
	var pnpmErr error
	var pnpmWG sync.WaitGroup
	pnpmWG.Go(func() {
		pnpmData, pnpmErr = licenseCommand(ctx, root, "pnpm", "list", "-r", "--depth", "Infinity", "--json")
	})

	selected := make(map[string]bool)
	var selectedMu sync.Mutex
	targetCh := make(chan inputs.Target, len(uniqueTargets))
	for _, target := range uniqueTargets {
		targetCh <- target
	}
	close(targetCh)

	workers := min(len(uniqueTargets), 4)
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for target := range targetCh {
				identity := target.GOOS + "/" + target.GOARCH
				used, listErr := licenseTargetCommand(ctx, root, &target, "go", "list", "-buildvcs=false", "-deps", "-test", "-f", "{{if .Module}}{{.Module.Path}}{{end}}", ".", "./cmd/...", "./internal/...", "./pkg/...")
				if listErr != nil {
					errCh <- fmt.Errorf("license dependency graph for %s: %w", identity, listErr)
					return
				}
				selectedMu.Lock()
				for module := range strings.FieldsSeq(string(used)) {
					selected[module] = true
				}
				selectedMu.Unlock()
			}
		})
	}
	wg.Wait()
	close(errCh)
	if listErr := <-errCh; listErr != nil {
		pnpmWG.Wait()
		return nil, listErr
	}

	data, err := licenseCommand(ctx, root, "go", "list", "-m", "-json", "all")
	if err != nil {
		pnpmWG.Wait()
		return nil, err
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	var components []licenseComponent
	for {
		var module licenseModule
		if err := decoder.Decode(&module); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			pnpmWG.Wait()
			return nil, err
		}
		if module.Main || !selected[module.Path] {
			continue
		}
		if module.Replace != nil {
			if strings.HasPrefix(module.Replace.Path, ".") || strings.HasPrefix(module.Path, "github.com/404Setup/RenoP") {
				continue
			}
			module = *module.Replace
		}
		if module.Dir == "" {
			pnpmWG.Wait()
			return nil, fmt.Errorf("module %s is not downloaded; run go mod download", module.Path)
		}
		components = append(components, licenseComponent{Name: module.Path, Version: module.Version, Ecosystem: "Go", Directory: module.Dir})
	}
	data, err = licenseCommand(ctx, root, "go", "env", "GOROOT", "GOVERSION")
	if err != nil {
		pnpmWG.Wait()
		return nil, err
	}
	toolchain := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(toolchain) != 2 {
		pnpmWG.Wait()
		return nil, errors.New("unexpected Go toolchain inventory")
	}
	components = append(components, licenseComponent{Name: "Go runtime and standard library", Version: strings.TrimSpace(toolchain[1]), Ecosystem: "Go", Directory: strings.TrimSpace(toolchain[0])})
	pnpmWG.Wait()
	if pnpmErr != nil {
		return nil, pnpmErr
	}
	var workspaces []licenseNode
	if err := json.UnmarshalOf(pnpmData, &workspaces); err != nil {
		return nil, err
	}
	nodeComponents, err := collectNodeLicenseComponents(workspaces)
	if err != nil {
		return nil, err
	}
	components = append(components, nodeComponents...)
	sort.Slice(components, func(left, right int) bool {
		return components[left].Ecosystem+components[left].Name+components[left].Version < components[right].Ecosystem+components[right].Name+components[right].Version
	})
	return components, nil
}

func collectNodeLicenseComponents(workspaces []licenseNode) ([]licenseComponent, error) {
	var components []licenseComponent
	seen := make(map[string]bool)
	var visit func(licenseNode) error
	visit = func(node licenseNode) error {
		alreadySeen := seen[node.Path]
		seen[node.Path] = true
		metadata, err := os.ReadFile(filepath.Join(node.Path, "package.json"))
		if err != nil {
			return fmt.Errorf("read package license metadata: %w", err)
		}
		var manifest struct {
			Name                 string
			Version              string
			Private              bool
			License              json.RawMessage
			OptionalDependencies map[string]string
			Repository           json.RawMessage
		}
		if err := json.UnmarshalOf(metadata, &manifest); err != nil {
			return err
		}
		if !manifest.Private && !alreadySeen {
			var expression string
			if len(manifest.License) > 0 {
				if manifest.License[0] == '"' {
					_ = json.UnmarshalOf(manifest.License, &expression)
				} else if manifest.License[0] == '{' {
					var obj struct {
						Type string `json:"type"`
						Name string `json:"name"`
					}
					if err := json.UnmarshalOf(manifest.License, &obj); err == nil {
						if obj.Type != "" {
							expression = obj.Type
						} else if obj.Name != "" {
							expression = obj.Name
						}
					}
				}
			}
			var repository struct{ URL string }
			if len(manifest.Repository) > 0 && manifest.Repository[0] == '{' {
				_ = json.UnmarshalOf(manifest.Repository, &repository)
			}
			components = append(components, licenseComponent{Name: manifest.Name, Version: manifest.Version, Ecosystem: "npm", License: expression, Directory: node.Path, Repository: repository.URL})
		}
		for _, dependencies := range []map[string]licenseNode{node.Dependencies, node.DevDependencies, node.OptionalDependencies} {
			for name, dependency := range dependencies {
				if _, err := os.Stat(filepath.Join(dependency.Path, "package.json")); os.IsNotExist(err) && manifest.OptionalDependencies[name] != "" {
					continue
				}
				if err := visit(dependency); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, workspace := range workspaces {
		if err := visit(workspace); err != nil {
			return nil, err
		}
	}
	dirFilesCache := make(map[string][]string)
	cachedLicenseFiles := func(dir string) ([]string, error) {
		if cached, ok := dirFilesCache[dir]; ok {
			return cached, nil
		}
		files, err := licenseFiles(dir)
		if err != nil {
			return nil, err
		}
		dirFilesCache[dir] = files
		return files, nil
	}
	for componentIndex, component := range components {
		files, err := cachedLicenseFiles(component.Directory)
		if err != nil {
			return nil, err
		}
		if len(files) != 0 || component.Ecosystem != "npm" || component.Repository == "" {
			continue
		}
		for _, donor := range components {
			if donor.Repository != component.Repository || donor.Version != component.Version || donor.License != component.License {
				continue
			}
			texts, err := cachedLicenseFiles(donor.Directory)
			if err != nil {
				return nil, err
			}
			if len(texts) != 0 {
				components[componentIndex].Directory = donor.Directory
				break
			}
		}
	}
	sort.Slice(components, func(left, right int) bool {
		return components[left].Ecosystem+components[left].Name+components[left].Version < components[right].Ecosystem+components[right].Name+components[right].Version
	})
	return components, nil
}

func licenseFiles(directory string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != directory && (strings.Count(filepath.ToSlash(relative), "/") >= 2 || entry.Name() == "node_modules" || strings.HasPrefix(entry.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		name := strings.ToUpper(entry.Name())
		if filepath.Ext(name) == ".GO" || filepath.Ext(name) == ".JS" || filepath.Ext(name) == ".TS" {
			return nil
		}
		if name == "UNLICENSE" || strings.HasPrefix(name, "LICENSE") || strings.HasPrefix(name, "LICENCE") || strings.HasPrefix(name, "COPYING") || strings.Contains(name, "THIRD-PARTY-LICENSE") || name == "NOTICE" || name == "NOTICE.TXT" || name == "NOTICE.MD" {
			files = append(files, relative)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func licenseExpression(content []byte) string {
	text := strings.ToLower(string(content))
	switch {
	case strings.Contains(text, "mozilla public license"):
		return "MPL-2.0"
	case (strings.Contains(text, "apache license") && strings.Contains(text, "2.0")) || strings.Contains(text, "http://www.apache.org/licenses/license-2.0") || strings.Contains(text, "https://www.apache.org/licenses/license-2.0"):
		return "Apache-2.0"
	case strings.Contains(text, "permission is hereby granted, free of charge") || strings.Contains(text, "mit license") || strings.Contains(text, "the mit license") || strings.Contains(text, "mit no attribution") || strings.Contains(text, "mit-0"):
		return "MIT"
	case strings.Contains(text, "permission to use, copy, modify, and/or distribute") || strings.Contains(text, "permission to use, copy, modify, and distribute") || (strings.Contains(text, "isc license") && strings.Contains(text, "permission to use")):
		return "ISC"
	case strings.Contains(text, "redistribution and use in source and binary forms") && (strings.Contains(text, "neither the name") || strings.Contains(text, "nor the names of its contributors")):
		return "BSD-3-Clause"
	case strings.Contains(text, "redistribution and use in source and binary forms"):
		return "BSD-2-Clause"
	case strings.Contains(text, "0bsd") || strings.Contains(text, "zero-clause bsd"):
		return "0BSD"
	case strings.Contains(text, "sqlite is public domain") || strings.Contains(text, "dedicated to the public domain") || strings.Contains(text, "may you do good and not evil") || strings.Contains(text, "may you find forgiveness for yourself"):
		return "blessing"
	case strings.Contains(text, "zlib license") || (strings.Contains(text, "permission is granted to anyone to use this software for any purpose") && strings.Contains(text, "altered source versions must be plainly marked")):
		return "Zlib"
	case strings.Contains(text, "unicode license agreement") || strings.Contains(text, "unicode data files and software"):
		return "Unicode-DFS-2016"
	case strings.Contains(text, "cc0 1.0") || strings.Contains(text, "creative commons zero") || strings.Contains(text, "public domain dedication"):
		return "CC0-1.0"
	case strings.Contains(text, "this is free and unencumbered software") || strings.Contains(text, "unlicense"):
		return "Unlicense"
	default:
		return "NOASSERTION"
	}
}

func writeLicenseInventory(ctx context.Context, components []licenseComponent, sources []DomainSource, output, archive string) error {
	if _, err := os.Stat(output); err == nil {
		return fmt.Errorf("license output directory must not already exist: %s", output)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(output)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(parent, ".renop-license-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	inventory := licenseInventory{Generator: "renop-actions/licenses/v1", Checksums: make(map[string]string)}
	var spdxPackages []map[string]any
	var spdxFiles []map[string]any
	var relationships []map[string]string
	for componentIndex, component := range components {
		files, err := licenseFiles(component.Directory)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("no upstream license text found for %s@%s", component.Name, component.Version)
		}
		identity := sha256.Sum256([]byte(component.Ecosystem + ":" + component.Name + "@" + component.Version))
		identifier := "SPDXRef-Package-" + hex.EncodeToString(identity[:8])
		folder := filepath.Join(strings.ToLower(component.Ecosystem), hex.EncodeToString(identity[:8]))
		detectedLicense := ""
		for fileIndex, source := range files {
			content, err := os.ReadFile(filepath.Join(component.Directory, source))
			if err != nil {
				return err
			}
			if len(content) == 0 || len(content) > 2<<20 {
				return fmt.Errorf("invalid upstream license text for %s", component.Name)
			}
			fileExpr := licenseExpression(content)
			baseName := strings.ToUpper(filepath.Base(source))
			if detectedLicense == "" || detectedLicense == "NOASSERTION" || baseName == "LICENSE" || baseName == "LICENSE.TXT" || baseName == "LICENSE.MD" || baseName == "LICENCE" || baseName == "UNLICENSE" {
				if fileExpr != "NOASSERTION" {
					detectedLicense = fileExpr
				}
			}
			relative := filepath.ToSlash(filepath.Join(folder, source))
			if err := os.MkdirAll(filepath.Dir(filepath.Join(staging, relative)), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(staging, relative), content, 0644); err != nil {
				return err
			}
			component.Files = append(component.Files, relative)
			inventory.Files = append(inventory.Files, relative)
			hash := sha256.Sum256(content)
			inventory.Checksums[relative] = hex.EncodeToString(hash[:])
			fileID := fmt.Sprintf("SPDXRef-File-%d-%d", componentIndex, fileIndex)
			fileConcluded := fileExpr
			if fileConcluded == "" {
				fileConcluded = "NOASSERTION"
			}
			spdxFiles = append(spdxFiles, map[string]any{"SPDXID": fileID, "fileName": "./" + relative, "checksums": []map[string]string{{"algorithm": "SHA256", "checksumValue": hex.EncodeToString(hash[:])}}, "licenseConcluded": fileConcluded, "licenseInfoInFile": []string{fileConcluded}, "copyrightText": "NOASSERTION"})
			relationships = append(relationships, map[string]string{"spdxElementId": identifier, "relationshipType": "CONTAINS", "relatedSpdxElement": fileID})
		}
		if component.License == "" || component.License == "NOASSERTION" || strings.HasPrefix(component.License, "SEE ") {
			if detectedLicense != "" && detectedLicense != "NOASSERTION" {
				component.License = detectedLicense
			} else {
				component.License = "NOASSERTION"
			}
		}
		pkgConcluded := component.License
		if pkgConcluded == "" {
			pkgConcluded = "NOASSERTION"
		}
		inventory.Components = append(inventory.Components, component)
		spdxPackages = append(spdxPackages, map[string]any{"SPDXID": identifier, "name": component.Name, "versionInfo": component.Version, "downloadLocation": "NOASSERTION", "filesAnalyzed": false, "licenseConcluded": pkgConcluded, "licenseDeclared": component.License, "copyrightText": "NOASSERTION"})
		relationships = append(relationships, map[string]string{"spdxElementId": "SPDXRef-DOCUMENT", "relationshipType": "DESCRIBES", "relatedSpdxElement": identifier})
	}
	for sourceIndex, source := range sources {
		content, url, checksumHex, err := fetchDatasetLicense(ctx, source)
		if err != nil {
			return err
		}
		hash := sha256.Sum256([]byte(source.Repository))
		relative := "data/" + hex.EncodeToString(hash[:8]) + "/LICENSE"
		if err := os.MkdirAll(filepath.Dir(filepath.Join(staging, relative)), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(staging, relative), content, 0644); err != nil {
			return err
		}
		inventory.Files = append(inventory.Files, relative)
		inventory.Checksums[relative] = checksumHex
		inventory.Components = append(inventory.Components, licenseComponent{Name: source.Repository, Version: source.Commit, Ecosystem: "data", License: licenseExpression(content), Files: []string{relative}})
		packageID := fmt.Sprintf("SPDXRef-Dataset-%d", sourceIndex)
		fileID := fmt.Sprintf("SPDXRef-DatasetFile-%d", sourceIndex)
		spdxPackages = append(spdxPackages, map[string]any{"SPDXID": packageID, "name": source.Repository, "versionInfo": source.Commit, "downloadLocation": url, "filesAnalyzed": false, "licenseConcluded": "NOASSERTION", "licenseDeclared": licenseExpression(content), "copyrightText": "NOASSERTION"})
		spdxFiles = append(spdxFiles, map[string]any{"SPDXID": fileID, "fileName": "./" + relative, "checksums": []map[string]string{{"algorithm": "SHA256", "checksumValue": checksumHex}}, "licenseConcluded": "NOASSERTION", "licenseInfoInFile": []string{"NOASSERTION"}, "copyrightText": "NOASSERTION"})
		relationships = append(relationships, map[string]string{"spdxElementId": "SPDXRef-DOCUMENT", "relationshipType": "DESCRIBES", "relatedSpdxElement": packageID}, map[string]string{"spdxElementId": packageID, "relationshipType": "CONTAINS", "relatedSpdxElement": fileID})
	}
	created := time.Now().UTC()
	if epoch := os.Getenv("SOURCE_DATE_EPOCH"); epoch != "" {
		value, err := strconv.ParseInt(epoch, 10, 64)
		if err != nil {
			return err
		}
		created = time.Unix(value, 0).UTC()
	}
	canonical, err := json.MarshalOf(inventory.Components)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(canonical)
	document := map[string]any{"spdxVersion": "SPDX-2.3", "dataLicense": "CC0-1.0", "SPDXID": "SPDXRef-DOCUMENT", "name": "RenoP dependency licenses", "documentNamespace": "https://renop.mvnc.one/spdx/" + hex.EncodeToString(digest[:]), "creationInfo": map[string]any{"created": created.Format(time.RFC3339), "creators": []string{"Tool: renop-actions licenses"}}, "packages": spdxPackages, "files": spdxFiles, "relationships": relationships}
	for name, value := range map[string]any{"index.json": inventory, "inventory.spdx.json": document} {
		data, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(staging, name), append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	if archive != "" {
		file, err := os.OpenFile(archive, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		writer := zip.NewWriter(file)
		err = filepath.WalkDir(staging, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			relative, err := filepath.Rel(staging, path)
			if err != nil {
				return err
			}
			output, err := writer.Create("licenses/" + filepath.ToSlash(relative))
			if err != nil {
				return err
			}
			input, err := os.Open(path)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(output, input)
			return errors.Join(copyErr, input.Close())
		})
		if err := errors.Join(err, writer.Close(), file.Close()); err != nil {
			_ = os.Remove(archive)
			return err
		}
	}
	if err := os.Rename(staging, output); err != nil {
		if archive != "" {
			_ = os.Remove(archive)
		}
		return err
	}
	fmt.Printf("Generated license directory for %d components and %d upstream texts.\n", len(inventory.Components), len(inventory.Files))
	return nil
}
