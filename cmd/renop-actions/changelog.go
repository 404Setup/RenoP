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
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ReadVersionChangelogs loads the default English changelog and any i18n variants.
// The changelog directory is strictly read-only.
// Release path: changelog/<version>.md (default English), changelog/<lang>/<version>.md (i18n).
// Nightly path: changelog/nightly.md (default English), changelog/<lang>/nightly.md (i18n).
func ReadVersionChangelogs(changelogDir, ver string, isNightly bool) (string, map[string]string) {
	changelogs := make(map[string]string)
	targetBase := ver
	if isNightly || strings.EqualFold(ver, "nightly") {
		targetBase = "nightly"
	}

	// 1. Default English: changelog/<targetBase>.md
	defaultPath := filepath.Join(changelogDir, targetBase+".md")
	var defaultContent string
	if data, err := os.ReadFile(defaultPath); err == nil {
		defaultContent = strings.TrimSpace(string(data))
		changelogs["en"] = defaultContent
	} else {
		if isNightly {
			defaultContent = "Nightly build"
		} else {
			defaultContent = fmt.Sprintf("Release %s", ver)
		}
		changelogs["en"] = defaultContent
	}

	// 2. Scan i18n subdirectories: changelog/<lang>/<targetBase>.md
	entries, err := os.ReadDir(changelogDir)
	if err == nil {
		for _, e := range entries {
			if e.IsDir() {
				lang := e.Name()
				langPath := filepath.Join(changelogDir, lang, targetBase+".md")
				if data, err := os.ReadFile(langPath); err == nil {
					content := strings.TrimSpace(string(data))
					if content != "" {
						changelogs[lang] = content
					}
				}
			}
		}
	}

	return defaultContent, changelogs
}

func runChangelog(args []string) error {
	fs := flag.NewFlagSet("changelog", flag.ContinueOnError)
	commit := fs.String("commit", "HEAD", "Commit reference")
	Commit := fs.String("Commit", "", "Alias for commit")
	version := fs.String("version", "", "Target release version (or nightly)")
	Version := fs.String("Version", "", "Alias for version")
	outFile := fs.String("out", "", "Optional path to write the notes")
	OutFile := fs.String("OutFile", "", "Alias for out")
	outFileAlias := fs.String("outfile", "", "Alias for out")
	OutFileAlias := fs.String("Outfile", "", "Alias for out")
	footer := fs.String("footer", "", "Optional footer text")
	Footer := fs.String("Footer", "", "Alias for footer")
	lang := fs.String("lang", "", "Language code to output (defaults to en)")
	changelogDir := fs.String("changelog-dir", "changelog", "Path to changelog directory (read-only)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	cmt := *commit
	if *Commit != "" {
		cmt = *Commit
	}
	ver := *version
	if *Version != "" {
		ver = *Version
	}
	out := *outFile
	if *OutFile != "" {
		out = *OutFile
	} else if *outFileAlias != "" {
		out = *outFileAlias
	} else if *OutFileAlias != "" {
		out = *OutFileAlias
	}
	ftr := *footer
	if *Footer != "" {
		ftr = *Footer
	}

	isNightly := false
	if ver != "" {
		if strings.EqualFold(ver, "nightly") {
			isNightly = true
		}
	} else {
		// Inspect commit message to detect [release] or nightly
		msgBytes, _ := exec.Command("git", "log", "-1", "--format=%B", cmt).Output()
		msg := strings.TrimSpace(string(msgBytes))
		firstLine, _, _ := strings.Cut(msg, "\n")
		firstLine = strings.TrimSpace(firstLine)

		if strings.HasPrefix(strings.ToLower(firstLine), "[release]") {
			ver = strings.TrimSpace(firstLine[len("[release]"):])
			isNightly = false
		} else {
			ver = "nightly"
			isNightly = true
		}
	}

	defaultContent, localized := ReadVersionChangelogs(*changelogDir, ver, isNightly)

	body := defaultContent
	if *lang != "" {
		if content, ok := localized[*lang]; ok && content != "" {
			body = content
		}
	}

	if strings.TrimSpace(ftr) != "" {
		footerText := strings.TrimSpace(ftr)
		if strings.TrimSpace(body) == "" {
			body = footerText
		} else {
			body = body + "\n\n" + footerText
		}
	}

	if out != "" {
		absOut, err := filepath.Abs(out)
		if err == nil {
			out = absOut
		}
		parent := filepath.Dir(out)
		if parent != "" {
			os.MkdirAll(parent, 0755)
		}
		if err := os.WriteFile(out, []byte(body), 0644); err != nil {
			return fmt.Errorf("failed to write changelog: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Wrote changelog to %s\n", out)
	} else if body != "" {
		fmt.Println(body)
	}

	return nil
}
