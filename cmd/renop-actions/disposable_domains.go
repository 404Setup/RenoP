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
	"context"
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"renop/pkg/automation/inputs"
	"renop/pkg/automation/network"
	"renop/pkg/hex"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/idna"
)

type DomainSource = inputs.DomainSource

const expectedDisposableOutputHash = "e0e0c6ae2e120e0309da143091a2967f77676added3064e866c97c634fea2ead"

var defaultDisposableSources = inputs.DisposableSources()

var disposableDomainRegex = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func runUpdateDisposableDomains(args []string) error {
	fs := flag.NewFlagSet("disposable-domains", flag.ContinueOnError)
	outputFlag := fs.String("output", "", "Path to disposable_domains.txt output file")
	forceFlag := fs.Bool("force", false, "Force download even if existing snapshot is valid")
	if err := fs.Parse(args); err != nil {
		return err
	}

	outputPath := *outputFlag
	if outputPath == "" {
		outputPath = resolveDefaultDisposableOutputPath()
	}

	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}

	if !*forceFlag {
		if data, err := os.ReadFile(absOutput); err == nil {
			h := sha256.Sum256(data)
			if strings.EqualFold(hex.EncodeToString(h[:]), expectedDisposableOutputHash) {
				return nil
			}
		}
	}

	client := network.NewClient(45 * time.Second)

	domainSet := make(map[string]struct{})
	profile := idna.New(idna.ValidateLabels(true), idna.VerifyDNSLength(true))

	for _, src := range defaultDisposableSources {
		url := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", src.Repository, src.Commit, src.Path)
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("failed to fetch %s: %w", url, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code fetching %s: %d", url, resp.StatusCode)
		}

		body, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
		if err != nil {
			return fmt.Errorf("failed to read response from %s: %w", url, err)
		}

		sum := sha256.Sum256(body)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), src.SHA256) {
			return fmt.Errorf("source checksum mismatch for %s: got %s, want %s", src.Path, hex.EncodeToString(sum[:]), src.SHA256)
		}

		lines := strings.SplitSeq(string(body), "\n")
		for line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			domain := strings.ToLower(line)
			if strings.HasSuffix(domain, ".") {
				domain = domain[:len(domain)-1]
			}
			asciiDomain, err := profile.ToASCII(domain)
			if err != nil {
				return fmt.Errorf("invalid disposable email domain %q: %w", line, err)
			}
			if len(asciiDomain) > 253 || !disposableDomainRegex.MatchString(asciiDomain) {
				return fmt.Errorf("invalid disposable email domain: %s", line)
			}
			domainSet[asciiDomain] = struct{}{}
		}
	}

	sortedDomains := make([]string, 0, len(domainSet))
	for d := range domainSet {
		sortedDomains = append(sortedDomains, d)
	}
	sort.Strings(sortedDomains)

	outContent := strings.Join(sortedDomains, "\n") + "\n"
	finalHash := sha256.Sum256([]byte(outContent))
	finalHex := hex.EncodeToString(finalHash[:])
	if !strings.EqualFold(finalHex, expectedDisposableOutputHash) {
		return fmt.Errorf("generated disposable email snapshot checksum mismatch: got %s, want %s", finalHex, expectedDisposableOutputHash)
	}

	if err := os.MkdirAll(filepath.Dir(absOutput), 0o755); err != nil {
		return err
	}

	tmpPath := absOutput + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(outContent), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, absOutput); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	fmt.Printf("Generated %d disposable email domains from %d pinned sources.\n", len(sortedDomains), len(defaultDisposableSources))
	return nil
}

func resolveDefaultDisposableOutputPath() string {
	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Join("internal", "mail", "data", "disposable_domains.txt")
	}
	dir := cwd
	for {
		candidate := filepath.Join(dir, "internal", "mail", "data", "disposable_domains.txt")
		if _, err := os.Stat(filepath.Dir(candidate)); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return filepath.Join("internal", "mail", "data", "disposable_domains.txt")
}
