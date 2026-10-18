/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package reposilite provides automated full data import from Reposilite instances,
// including repositories, storage artifacts, user accounts with password hashes and permissions,
// and server configurations.
package reposilite

import (
	"time"

	"renop/internal/config"
)

// MigrationMode defines the file transfer strategy for repository artifacts.
type MigrationMode string

const (
	// ModeCopy copies artifact files into RenoP storage (default, safest).
	ModeCopy MigrationMode = "copy"
	// ModeLink creates hard links where supported, falling back to copy.
	ModeLink MigrationMode = "link"
	// ModeMove moves artifact files into RenoP storage.
	ModeMove MigrationMode = "move"
)

// ReposiliteToken represents an access token extracted from Reposilite (v2 or v3).
type ReposiliteToken struct {
	ID          int64
	Name        string
	Secret      string // BCrypt hash from Reposilite or plain secret
	CreatedAt   string
	Description string
	ExpiresAt   *time.Time
	Permissions []string
	Routes      []ReposiliteRoute
}

// ReposiliteRoute represents path permissions bound to a Reposilite token.
type ReposiliteRoute struct {
	Path       string
	Permission string // "route:read" / "r", "route:write" / "w", "rw"
}

// ReposiliteRepository represents repository settings discovered in Reposilite.
type ReposiliteRepository struct {
	ID                string
	Visibility        string // "PUBLIC", "PRIVATE", "HIDDEN"
	Redeployment      bool
	PreserveSnapshots bool
	StoragePolicy     string
	Proxied           []ReposiliteMirror
}

// ReposiliteMirror represents proxied mirror settings for a repository.
type ReposiliteMirror struct {
	Reference      string
	Store          bool
	AllowedGroups  []string
	BlockedGroups  []string
	ConnectTimeout int32
	ReadTimeout    int32
	HTTPProxy      string
	Authorization  *config.MirrorCredentials
}

// ReposiliteConfig represents server and frontend configurations discovered in Reposilite.
type ReposiliteConfig struct {
	Hostname             string
	KeyPath              string
	KeyPassword          string
	BasePath             string
	Title                string
	Description          string
	OrganizationWebsite  string
	OrganizationLogo     string
	ICPLicense           string
	PublicSecurityFiling string
	Repositories         []ReposiliteRepository
	Port                 uint16
	SSLPort              uint16
	SSLEnabled           bool
	DebugEnabled         bool
}

// ImportOptions configures the Reposilite full data import process.
type ImportOptions struct {
	// SourcePath is the path to the Reposilite working directory or data directory.
	SourcePath string

	// SettingsDBPath is the explicit path to renop-settings.db (optional).
	SettingsDBPath string

	// StoragePath is the explicit destination path for RenoP package storage (optional).
	StoragePath string

	// MigrationMode selects copy, link, or move for artifacts (default: ModeCopy).
	MigrationMode MigrationMode

	// SkipArtifacts skips copying repository files from disk.
	SkipArtifacts bool

	// SkipUsers skips importing user accounts and access tokens.
	SkipUsers bool

	// SkipConfig skips importing server and frontend configurations.
	SkipConfig bool

	// DryRun inspects the source and computes the migration plan without modifying data.
	DryRun bool

	// Overwrite existing repositories or users if already present.
	Overwrite bool

	// Verbose outputs detailed per-file and per-user logs.
	Verbose bool
}

// ImportResult summarizes the outcomes of the data migration.
type ImportResult struct {
	SourcePath          string
	DryRun              bool
	ConfigImported      bool
	Port                uint16
	Host                string
	FrontendTitle       string
	Repositories        []string
	ArtifactsCopied     int64
	ArtifactsBytes      int64
	CatalogDomains      int
	CatalogPublications int
	UsersImported       []ImportedUserSummary
	Errors              []error
}

// ImportedUserSummary provides a high-level summary of an imported account.
type ImportedUserSummary struct {
	Name        string
	IsManager   bool
	Permissions []string
	RoutesCount int
}
