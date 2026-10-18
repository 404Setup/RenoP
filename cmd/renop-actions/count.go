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
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/404Setup/container"
)

var defaultExcludedDirs = container.NewOrderedSet[string]()

func init() {
	defaultExcludedDirs.AddAll("tmp", "node_modules", "dist", "data", "storage", ".git",
		".idea", ".gocache", ".gomodcache", "target", "bin", "vendor", "renop-proto", "renop-i18n")
}

type LangCounter struct {
	Name  string
	Ext   string
	Lines int64
	Files int64
}

func runCount(args []string) error {
	fsFlags := flag.NewFlagSet("count", flag.ContinueOnError)
	dirFlag := fsFlags.String("dir", ".", "Root directory to scan for code lines")
	if err := fsFlags.Parse(args); err != nil {
		return err
	}

	counters := []*LangCounter{
		{Name: "Go", Ext: ".go"},
		{Name: "JavaScript", Ext: ".js"},
		{Name: "TypeScript", Ext: ".ts"},
		{Name: "CSS", Ext: ".css"},
		{Name: "Markdown", Ext: ".md"},
	}

	byExt := make(map[string]*LangCounter, len(counters))
	for _, c := range counters {
		byExt[strings.ToLower(c.Ext)] = c
	}

	err := filepath.WalkDir(*dirFlag, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable files/dirs
		}
		if d.IsDir() {
			if defaultExcludedDirs.Contains(strings.ToLower(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		c, ok := byExt[ext]
		if !ok {
			return nil
		}

		lines, err := countFileLines(path)
		if err != nil {
			return nil // skip unreadable file
		}

		c.Lines += lines
		c.Files++
		return nil
	})

	if err != nil {
		return err
	}

	var totalLines, totalFiles int64
	for _, c := range counters {
		totalLines += c.Lines
		totalFiles += c.Files
	}

	fmt.Printf("Total: %d (%d files)\n", totalLines, totalFiles)
	for _, c := range counters {
		fmt.Printf("%s: %d (%d files)\n", c.Name, c.Lines, c.Files)
	}
	return nil
}

func countFileLines(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if len(data) == 0 {
		return 0, nil
	}

	var count int64
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			count++
		} else if data[i] == '\r' {
			count++
			if i+1 < len(data) && data[i+1] == '\n' {
				i++
			}
		}
	}

	last := data[len(data)-1]
	if last != '\n' && last != '\r' {
		count++
	}
	return count, nil
}
