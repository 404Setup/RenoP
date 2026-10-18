/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package config

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

// RepositoryEngine describes configuration capabilities independently of HTTP
// handlers. Returning values keeps the built-in catalog immutable to callers.
type RepositoryEngine struct {
	ID                       string
	Protocol                 string
	Aliases                  []string
	PublicationReview        bool
	Redeployment             bool
	AlwaysAllowRedeployment  bool
	DisableDownloadStats     bool
	GPG                      bool
	PNPR                     bool
	Signature                bool
	ArtifactTemplate         bool
	ClearMirrorArtifactURL   bool
	PreservesMavenRestore    bool
	DisableMirrors           bool
	GitMirror                bool
	DirectUpload             bool
	NativeFileLayout         bool
	ManagedNative            bool
	ValidateArtifactTemplate func(template string) error
}

// AllowsMirrors reports whether repositories using this engine support upstream mirrors.
func (e RepositoryEngine) AllowsMirrors() bool {
	return !e.DisableMirrors
}

// DefaultDownloadStatistics reports whether download statistics default to enabled.
func (e RepositoryEngine) DefaultDownloadStatistics() bool {
	return !e.DisableDownloadStats
}

var (
	repositoryEngineMu      sync.RWMutex
	repositoryEngineCatalog = map[string]RepositoryEngine{}
	repositoryEngineOrder   []string
)

func init() {
	registerBuiltinRepositoryEngines()
}

func registerBuiltinRepositoryEngines() {
	RegisterRepositoryEngine(RepositoryEngine{
		ID:                     RepositoryFormatMaven,
		Protocol:               RepositoryFormatMaven,
		Aliases:                []string{RepositoryFormatMavenClassic},
		PublicationReview:      true,
		Redeployment:           true,
		GPG:                    true,
		ClearMirrorArtifactURL: true,
		DirectUpload:           true,
	})
	RegisterRepositoryEngine(RepositoryEngine{
		ID:                      RepositoryFormatFiles,
		Protocol:                RepositoryFormatFiles,
		Redeployment:            true,
		AlwaysAllowRedeployment: true,
		DisableDownloadStats:    true,
		PreservesMavenRestore:   true,
		DirectUpload:            true,
		NativeFileLayout:        true,
	})
	RegisterRepositoryEngine(RepositoryEngine{
		ID:                RepositoryFormatCargo,
		Protocol:          RepositoryFormatCargo,
		PublicationReview: true,
		ArtifactTemplate:  true,
		ValidateArtifactTemplate: func(template string) error {
			if !strings.Contains(template, "{crate}") || !strings.Contains(template, "{version}") {
				return errors.New("cargo artifact URL must contain {crate} and {version}")
			}
			return nil
		},
	})
	RegisterRepositoryEngine(RepositoryEngine{
		ID:                RepositoryFormatDocker,
		Protocol:          RepositoryFormatDocker,
		PublicationReview: true,
		Redeployment:      true,
	})
	RegisterRepositoryEngine(RepositoryEngine{
		ID:                RepositoryFormatNPM,
		Protocol:          RepositoryFormatNPM,
		PublicationReview: true,
		PNPR:              true,
		Signature:         true,
	})
	RegisterRepositoryEngine(nativeFileEngine(RepositoryFormatConan, RepositoryFormatConan))
	RegisterRepositoryEngine(nativeFileEngine(RepositoryFormatConda, RepositoryFormatConda, RepositoryFormatCondaNative))
	RegisterRepositoryEngine(nativeFileEngine(RepositoryFormatAPK, RepositoryFormatAPK))
	RegisterRepositoryEngine(nativeFileEngine(RepositoryFormatAPT, RepositoryFormatAPT))
	RegisterRepositoryEngine(nativeFileEngine(RepositoryFormatRPM, RepositoryFormatRPM, RepositoryFormatYUM))
	RegisterRepositoryEngine(RepositoryEngine{
		ID:             RepositoryFormatGithub,
		Protocol:       RepositoryFormatGithub,
		DisableMirrors: true,
		GitMirror:      true,
		DirectUpload:   false,
	})
	RegisterRepositoryEngine(RepositoryEngine{
		ID:             RepositoryFormatGitLab,
		Protocol:       RepositoryFormatGitLab,
		DisableMirrors: true,
		GitMirror:      true,
		DirectUpload:   false,
	})
}

func nativeFileEngine(id, protocol string, aliases ...string) RepositoryEngine {
	return RepositoryEngine{
		ID:                id,
		Protocol:          protocol,
		Aliases:           aliases,
		PublicationReview: true,
		Redeployment:      true,
		DirectUpload:      true,
		NativeFileLayout:  true,
		ManagedNative:     true,
	}
}

// RegisterRepositoryEngine registers or updates a repository engine descriptor and its aliases.
func RegisterRepositoryEngine(engine RepositoryEngine) {
	id := strings.ToLower(strings.TrimSpace(engine.ID))
	if id == "" {
		return
	}
	engine.ID = id
	if strings.TrimSpace(engine.Protocol) == "" {
		engine.Protocol = id
	} else {
		engine.Protocol = strings.ToLower(strings.TrimSpace(engine.Protocol))
	}
	normalizedAliases := make([]string, 0, len(engine.Aliases))
	for _, alias := range engine.Aliases {
		trimmed := strings.ToLower(strings.TrimSpace(alias))
		if trimmed != "" && trimmed != id && !slices.Contains(normalizedAliases, trimmed) {
			normalizedAliases = append(normalizedAliases, trimmed)
		}
	}
	engine.Aliases = normalizedAliases

	repositoryEngineMu.Lock()
	defer repositoryEngineMu.Unlock()
	if _, exists := repositoryEngineCatalog[id]; !exists {
		repositoryEngineOrder = append(repositoryEngineOrder, id)
	}
	repositoryEngineCatalog[id] = engine
	for _, alias := range normalizedAliases {
		aliasEngine := engine
		aliasEngine.ID = alias
		aliasEngine.Aliases = nil
		repositoryEngineCatalog[alias] = aliasEngine
	}
}

// LookupRepositoryEngine returns the registered engine capabilities for format.
func LookupRepositoryEngine(format string) (RepositoryEngine, bool) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = RepositoryFormatMaven
	}
	repositoryEngineMu.RLock()
	engine, ok := repositoryEngineCatalog[format]
	repositoryEngineMu.RUnlock()
	if ok && len(engine.Aliases) > 0 {
		engine.Aliases = append([]string(nil), engine.Aliases...)
	}
	return engine, ok
}

// ListRepositoryEngines returns the canonical registered engine descriptors in registration order.
func ListRepositoryEngines() []RepositoryEngine {
	repositoryEngineMu.RLock()
	defer repositoryEngineMu.RUnlock()
	engines := make([]RepositoryEngine, 0, len(repositoryEngineOrder))
	for _, id := range repositoryEngineOrder {
		if engine, ok := repositoryEngineCatalog[id]; ok {
			if len(engine.Aliases) > 0 {
				engine.Aliases = append([]string(nil), engine.Aliases...)
			}
			engines = append(engines, engine)
		}
	}
	return engines
}

func (r *Repository) Engine() RepositoryEngine {
	engine, _ := LookupRepositoryEngine(r.ConfiguredFormat())
	return engine
}
