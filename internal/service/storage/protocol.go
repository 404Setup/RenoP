/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package storage

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/statistics"
)

// NativePackageParser validates and extracts archive metadata for managed native protocols.
type NativePackageParser struct {
	Accepts func(relativePath string) bool
	Parse   func(reader io.ReaderAt, size int64, relativePath string) ([]byte, error)
}

// Protocol defines the modular backend plugin contract for a repository storage format.
// Specialized protocols can compose or override hooks from shared base protocols such as
// filesBaseProtocol, managedNativeBaseProtocol, and gitMirrorBaseProtocol.
type Protocol struct {
	ID      string
	Aliases []string
	Engine  config.RepositoryEngine

	// Request pipeline hooks for repository HTTP routes (/<repo>/*).
	Prepare        func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, reqPath string) (string, bool, error)
	Read           func(state *core.AppState, user *config.User, repo *config.Repository, reqPath string, isRoot bool) (bool, error)
	DeniedRead     func(c fiber.Ctx, user *config.User, repo *config.Repository, reqPath string) (bool, error)
	AuthorizeWrite func(c fiber.Ctx, state *core.AppState, user *config.User, repo *config.Repository, reqPath string) (bool, error)
	Handle         func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, reqPath string, isConcreteArtifact bool) (bool, error)

	// Read lock, upload validation, and mutation hooks.
	CheckReadLocks              func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, reqPath string) (release func(), handled bool, err error)
	CheckReviewFileLock         func(state *core.AppState, repo *config.Repository, file *core.ReviewFile) error
	MaxArtifactBytes            int64
	GeneratesCompanionChecksums bool
	ValidateUploadPath          func(localFilePath string) error
	ValidateUploadFile          func(localFilePath, tempPath string) error
	MutationGuard               func(state *core.AppState, repo *config.Repository, reqPath string) error
	FormatMutationError         func(c fiber.Ctx, err error) error
	UploadChallenge             func(c fiber.Ctx, state *core.AppState, repo *config.Repository, reqPath string) error
	AuthorizeDirectUpload       func(state *core.AppState, user *config.User, repo *config.Repository, reqPath string) error
	IsMutableMetadataPath       func(path string) bool
	NativeParser                *NativePackageParser
	ProcessUpload               func(ctx context.Context, state *core.AppState, repo *config.Repository, upload *PreparedUpload) (GPGUploadResult, error)
	FormatUploadError           func(c fiber.Ctx, err error) (bool, error)

	// Publication review and quota hooks.
	ResolvePublicationQuota  func(state *core.AppState, username string, repo *config.Repository, relativePath string) (teamPrefix string, publications int64, err error)
	IsPublicationReviewFile  func(relativePath string) bool
	ProcessPublicationReview func(state *core.AppState, repo *config.Repository, username string, files []*core.ReviewFile) (*core.PublicationReviewResult, error)

	// Delete, mirror, and artifact lifecycle hooks.
	AcquireDeleteLock         func(state *core.AppState, repo *config.Repository, reqPath string) (release func(), err error)
	AuthorizeDelete           func(state *core.AppState, user *config.User, repo *config.Repository, reqPath string) error
	FormatDeleteError         func(c fiber.Ctx, err error) error
	OnFileDeleted             func(c fiber.Ctx, state *core.AppState, repo *config.Repository, localFilePath, reqPath string) error
	OnTreeDeleted             func(state *core.AppState, repo *config.Repository, localFilePath, reqPath string) error
	AuthorizeMirrorWrite      func(state *core.AppState, repo *config.Repository, reqPath string) error
	OnArtifactStored          func(localPath string)
	OnArtifactStoredWithState func(state *core.AppState, repo *config.Repository, localPath string)
	OnUploadCommit            func(state *core.AppState, repo *config.Repository, localFilePath string, existed bool) error
	OnUploadCommitted         func(state *core.AppState, repo *config.Repository, localFilePath string)
	RecordMirroredArtifact    func(state *core.AppState, repo *config.Repository, reqPath string, size, modTime int64) error

	// Settings, API/public routes, and cleanup hooks.
	OnSettingsSaved   func(state *core.AppState, repo *config.Repository)
	MountAPIRoutes    func(api fiber.Router, state *core.AppState)
	MountPublicRoutes func(app fiber.Router, state *core.AppState, cfg *config.Config)
	CleanupMetadata   func(state *core.AppState, repoName string) error
}

var (
	protocolRegistryMu sync.RWMutex
	protocolRegistry   = map[string]Protocol{}
	protocolOrder      []string
)

func init() {
	registerBuiltinProtocols()
}

func normalizeProtocolID(id string) string {
	normalized := strings.ToLower(strings.TrimSpace(id))
	if normalized == "" {
		return config.RepositoryFormatMaven
	}
	return normalized
}

func cloneProtocol(p Protocol) Protocol {
	if len(p.Aliases) > 0 {
		p.Aliases = append([]string(nil), p.Aliases...)
	}
	if len(p.Engine.Aliases) > 0 {
		p.Engine.Aliases = append([]string(nil), p.Engine.Aliases...)
	}
	return p
}

func storeProtocolLocked(p Protocol) {
	id := normalizeProtocolID(p.ID)
	p.ID = id
	if p.Engine.ID == "" {
		if engine, ok := config.LookupRepositoryEngine(id); ok {
			p.Engine = engine
		} else {
			p.Engine.ID = id
		}
	}
	if p.Engine.Protocol == "" {
		p.Engine.Protocol = id
	}

	aliases := make([]string, 0, len(p.Aliases)+len(p.Engine.Aliases))
	for _, alias := range append(append([]string(nil), p.Aliases...), p.Engine.Aliases...) {
		trimmed := strings.ToLower(strings.TrimSpace(alias))
		if trimmed != "" && trimmed != id && !slices.Contains(aliases, trimmed) {
			aliases = append(aliases, trimmed)
		}
	}
	p.Aliases = aliases
	p.Engine.Aliases = append([]string(nil), aliases...)
	config.RegisterRepositoryEngine(p.Engine)

	if _, exists := protocolRegistry[id]; !exists {
		protocolOrder = append(protocolOrder, id)
	}
	protocolRegistry[id] = p
	for _, alias := range aliases {
		aliasProto := p
		aliasProto.ID = alias
		aliasProto.Aliases = nil
		aliasProto.Engine.ID = alias
		aliasProto.Engine.Aliases = nil
		protocolRegistry[alias] = aliasProto
	}
}

// RegisterProtocol registers or replaces a storage protocol plugin and its aliases.
func RegisterProtocol(p Protocol) {
	if strings.TrimSpace(p.ID) == "" {
		return
	}
	protocolRegistryMu.Lock()
	defer protocolRegistryMu.Unlock()
	storeProtocolLocked(cloneProtocol(p))
}

// UpdateProtocol atomically modifies an existing registered protocol plugin in place.
func UpdateProtocol(id string, update func(*Protocol)) bool {
	if update == nil {
		return false
	}
	protocolRegistryMu.Lock()
	defer protocolRegistryMu.Unlock()
	key := normalizeProtocolID(id)
	current, ok := protocolRegistry[key]
	if !ok {
		return false
	}
	canonicalKey := key
	if current.Engine.Protocol != "" {
		if _, hasCanonical := protocolRegistry[current.Engine.Protocol]; hasCanonical {
			canonicalKey = current.Engine.Protocol
			current = protocolRegistry[canonicalKey]
		}
	}
	updated := cloneProtocol(current)
	update(&updated)
	updated.ID = canonicalKey
	storeProtocolLocked(updated)
	return true
}

// LookupProtocol returns the registered protocol plugin for format or any registered alias.
func LookupProtocol(format string) (Protocol, bool) {
	protocolRegistryMu.RLock()
	p, ok := protocolRegistry[normalizeProtocolID(format)]
	protocolRegistryMu.RUnlock()
	if !ok {
		return Protocol{}, false
	}
	return cloneProtocol(p), true
}

// LookupProtocolByRepo resolves the protocol plugin for a configured repository.
func LookupProtocolByRepo(repo *config.Repository) (Protocol, bool) {
	if repo == nil {
		return Protocol{}, false
	}
	if p, ok := LookupProtocol(repo.ConfiguredFormat()); ok {
		return p, true
	}
	return LookupProtocol(repo.NormalizedFormat())
}

// ListProtocols returns all canonical registered protocol plugins in registration order.
func ListProtocols() []Protocol {
	protocolRegistryMu.RLock()
	defer protocolRegistryMu.RUnlock()
	list := make([]Protocol, 0, len(protocolOrder))
	for _, id := range protocolOrder {
		if p, ok := protocolRegistry[id]; ok {
			list = append(list, cloneProtocol(p))
		}
	}
	return list
}

// SetupProtocolAPIRoutes mounts API-layer routes contributed by registered storage protocols.
func SetupProtocolAPIRoutes(api fiber.Router, state *core.AppState) {
	for _, p := range ListProtocols() {
		if p.MountAPIRoutes != nil {
			p.MountAPIRoutes(api, state)
		}
	}
}

// SetupProtocolPublicRoutes mounts root/protocol-specific routes contributed by registered storage protocols.
func SetupProtocolPublicRoutes(app fiber.Router, state *core.AppState, cfg *config.Config) {
	for _, p := range ListProtocols() {
		if p.MountPublicRoutes != nil {
			p.MountPublicRoutes(app, state, cfg)
		}
	}
}

// NotifyProtocolSettingsSaved invokes protocol-specific post-save hooks (such as index regeneration).
func NotifyProtocolSettingsSaved(state *core.AppState, repo *config.Repository) {
	if repo == nil {
		return
	}
	if p, ok := LookupProtocolByRepo(repo); ok && p.OnSettingsSaved != nil {
		p.OnSettingsSaved(state, repo)
	}
}

// CleanupProtocolMetadata removes protocol-specific database metadata when a repository is deleted.
func CleanupProtocolMetadata(state *core.AppState, format, repoName string) error {
	if state == nil || state.IsDemo() || strings.TrimSpace(repoName) == "" {
		return nil
	}
	var errs []error
	if p, ok := LookupProtocol(format); ok && p.CleanupMetadata != nil {
		errs = append(errs, p.CleanupMetadata(state, repoName))
	}
	if db := state.GetDB(); db != nil {
		if native, ok := db.(core.NativePackageDB); ok {
			errs = append(errs, native.DeleteNativeRepository(repoName))
		}
		if counter := statistics.GetCounter(state); counter != nil {
			errs = append(errs, counter.ResetRepository(repoName))
		}
	}
	return errors.Join(errs...)
}

// CleanupAllProtocolMetadata cleans up metadata across all registered protocols for an unknown/orphaned repository.
func CleanupAllProtocolMetadata(state *core.AppState, repoName string) error {
	if state == nil || state.IsDemo() || strings.TrimSpace(repoName) == "" {
		return nil
	}
	var errs []error
	for _, p := range ListProtocols() {
		if p.CleanupMetadata != nil {
			errs = append(errs, p.CleanupMetadata(state, repoName))
		}
	}
	if db := state.GetDB(); db != nil {
		if native, ok := db.(core.NativePackageDB); ok {
			errs = append(errs, native.DeleteNativeRepository(repoName))
		}
		if counter := statistics.GetCounter(state); counter != nil {
			errs = append(errs, counter.ResetRepository(repoName))
		}
	}
	return errors.Join(errs...)
}
