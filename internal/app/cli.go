/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"

	caddyconfig "renop/internal/caddy"
	"renop/internal/service/reposilite"
	"renop/pkg/containerenv"
	"renop/pkg/daemon"
	"renop/pkg/version"
)

// ParseOptions parses server-mode flags without touching data or starting services.
func ParseOptions(args []string) (Options, error) {
	var options Options
	flags := flag.NewFlagSet("renop", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	registerDemoFlags(flags, &options)
	flags.BoolVar(&options.UpdateUUID, "update-uuid", false, "scan and update legacy UUIDs across all tables to compact IDs")
	flags.StringVar(&options.UnixSocket, "socket", "", "listen on unix domain socket")
	if err := flags.Parse(args); err != nil {
		return options, err
	}
	if flags.NArg() != 0 {
		return options, errors.New("unexpected server argument")
	}
	if err := validateDemoOptions(options); err != nil {
		return options, err
	}
	return options, nil
}

func formatHelp(w io.Writer) {
	fmt.Fprintln(w, "RenoP - High-performance self-hosted package repository server")
	fmt.Fprintln(w, "\nUsage:")
	fmt.Fprintln(w, "  renop                 Start RenoP server")
	fmt.Fprintln(w, "  renop --install       Install and start RenoP as a system service")
	fmt.Fprintln(w, "  renop --uninstall     Stop and remove the RenoP system service")
	fmt.Fprintln(w, "  renop --install-caddy Configure a Caddy reverse proxy for RenoP")
	fmt.Fprintln(w, "  renop --import-reposilite <path> Import full data from Reposilite (repositories, users, configuration)")
	for _, line := range demoHelpLines() {
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w, "  renop --update-uuid   Scan and update existing UUIDs to compact IDs on startup")
	fmt.Fprintln(w, "  renop --help          Show help information")
	fmt.Fprintln(w, "  renop --version       Show software, release, and build versions")
}

// handleCLICommand executes one-shot CLI commands and reports whether the caller should exit.
func handleCLICommand(args []string, stdin io.Reader, stdout io.Writer) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	switch args[0] {
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, version.Summary())
		return true, nil
	case "--install", "-install":
		if containerenv.IsContainer() {
			return true, errors.New("Manage container services through the container runtime")
		}
		if err := daemon.Install(); err != nil {
			return true, fmt.Errorf("Failed to install RenoP service: %w", err)
		}
		return true, nil
	case "--uninstall", "-uninstall", "--remove", "-remove":
		if containerenv.IsContainer() {
			return true, errors.New("Manage container services through the container runtime")
		}
		if err := daemon.Uninstall(); err != nil {
			return true, fmt.Errorf("Failed to uninstall RenoP service: %w", err)
		}
		return true, nil
	case "--install-caddy":
		if containerenv.IsContainer() {
			return true, errors.New("Configure the reverse proxy outside the application container")
		}
		if err := caddyconfig.RunCLI(args[1:], stdin, stdout); err != nil {
			return true, fmt.Errorf("Failed to configure Caddy: %w", err)
		}
		return true, nil
	case "--import-reposilite", "-import-reposilite", "import-reposilite":
		if err := reposilite.RunCLI(args[1:], stdout); err != nil {
			return true, fmt.Errorf("Failed to import from Reposilite: %w", err)
		}
		return true, nil
	case "--help", "-help", "-h", "/?":
		formatHelp(stdout)
		return true, nil
	default:
		return false, nil
	}
}

func isVersionCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "version", "--version", "-version", "--help", "-help", "-h", "/?":
		return true
	default:
		return false
	}
}

func logCommandErrorAndExit(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
