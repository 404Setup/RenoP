/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package reposilite

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
)

// RunCLI parses command-line arguments and performs a full Reposilite data import.
func RunCLI(args []string, output io.Writer) error {
	flags := flag.NewFlagSet("import-reposilite", flag.ContinueOnError)
	flags.SetOutput(output)

	pathFlag := flags.String("path", "", "path to Reposilite working directory or archive (.zip/.tar.gz)")
	modeFlag := flags.String("mode", "copy", "file migration strategy: copy, link, or move")
	skipArtifactsFlag := flags.Bool("skip-artifacts", false, "skip migrating storage artifacts")
	skipUsersFlag := flags.Bool("skip-users", false, "skip importing user accounts and access tokens")
	skipConfigFlag := flags.Bool("skip-config", false, "skip importing server and frontend configurations")
	dryRunFlag := flags.Bool("dry-run", false, "inspect source and show migration plan without modifying data")
	settingsDBFlag := flags.String("settings-db", "", "explicit path to renop-settings.db")
	storagePathFlag := flags.String("storage-path", "", "explicit destination storage directory")
	overwriteFlag := flags.Bool("overwrite", false, "overwrite existing repository configurations or users")
	verboseFlag := flags.Bool("verbose", false, "print detailed per-item progress")

	flags.Usage = func() {
		fmt.Fprintln(output, "Usage: renop --import-reposilite <path-to-reposilite> [options]")
		fmt.Fprintln(output, "\nOptions:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	sourcePath := strings.TrimSpace(*pathFlag)
	if sourcePath == "" && flags.NArg() > 0 {
		sourcePath = strings.TrimSpace(flags.Arg(0))
	}
	if sourcePath == "" {
		flags.Usage()
		return errors.New("missing path to Reposilite data directory or archive")
	}

	mode := MigrationMode(strings.ToLower(strings.TrimSpace(*modeFlag)))
	switch mode {
	case ModeCopy, ModeLink, ModeMove:
	case "":
		mode = ModeCopy
	default:
		return fmt.Errorf("invalid migration mode %q (must be copy, link, or move)", *modeFlag)
	}

	opts := ImportOptions{
		SourcePath:     sourcePath,
		SettingsDBPath: strings.TrimSpace(*settingsDBFlag),
		StoragePath:    strings.TrimSpace(*storagePathFlag),
		MigrationMode:  mode,
		SkipArtifacts:  *skipArtifactsFlag,
		SkipUsers:      *skipUsersFlag,
		SkipConfig:     *skipConfigFlag,
		DryRun:         *dryRunFlag,
		Overwrite:      *overwriteFlag,
		Verbose:        *verboseFlag,
	}

	fmt.Fprintf(output, "Starting Reposilite data import from %s...\n", sourcePath)
	if opts.DryRun {
		fmt.Fprintln(output, "[Dry Run Mode: No changes will be written to disk or database]")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	result, err := Import(ctx, nil, opts)
	if err != nil {
		return fmt.Errorf("import failed: %w", err)
	}

	// Print Summary
	fmt.Fprintln(output, "\n================ Reposilite Import Summary ================")
	fmt.Fprintf(output, "Source:           %s\n", result.SourcePath)
	fmt.Fprintf(output, "Dry Run:          %t\n", result.DryRun)
	if result.ConfigImported {
		fmt.Fprintf(output, "Configuration:    Server (Host: %s, Port: %d), Frontend: %q\n",
			result.Host, result.Port, result.FrontendTitle)
	}
	fmt.Fprintf(output, "Repositories (%d): %s\n", len(result.Repositories), strings.Join(result.Repositories, ", "))
	if !opts.SkipArtifacts {
		fmt.Fprintf(output, "Artifacts:        %d files (%.2f MB)\n",
			result.ArtifactsCopied, float64(result.ArtifactsBytes)/(1024*1024))
		if !opts.DryRun {
			fmt.Fprintf(output, "Catalog:          %d repository catalogs indexed\n", result.CatalogDomains)
		}
	}
	fmt.Fprintf(output, "Users/Tokens (%d):\n", len(result.UsersImported))
	for _, u := range result.UsersImported {
		roleLabel := "user"
		if u.IsManager {
			roleLabel = "manager/admin"
		}
		fmt.Fprintf(output, "  - %s (%s, %d permissions, %d routes)\n",
			u.Name, roleLabel, len(u.Permissions), u.RoutesCount)
	}

	if len(result.Errors) > 0 {
		fmt.Fprintf(output, "\nWarnings/Errors encountered (%d):\n", len(result.Errors))
		for _, e := range result.Errors {
			fmt.Fprintf(output, "  ! %v\n", e)
		}
	}

	fmt.Fprintln(output, "===========================================================")
	if result.DryRun {
		fmt.Fprintln(output, "Dry-run verification completed successfully!")
	} else {
		fmt.Fprintln(output, "Reposilite full data import completed successfully!")
	}

	return nil
}
