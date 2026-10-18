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
	"sync/atomic"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/auth"
)

// MavenHooks connects Maven domain authorization and publication logic without a package cycle.
type MavenHooks struct {
	MutationAuthorizer         func(state *core.AppState, user *config.User, repo *config.Repository, path string, requiredLevel int) error
	MutationGuard              func(state *core.AppState, repo *config.Repository, path string) error
	PublicationQuotaOwner      func(state *core.AppState, username string, repo *config.Repository, path string) (string, error)
	ReadAuthorizer             func(state *core.AppState, user *config.User, repo *config.Repository, path string, isRoot bool) (bool, error)
	ReadLocks                  func(c fiber.Ctx, state *core.AppState, repo *config.Repository, storagePath, path string) (bool, error)
	PublicationReviewCandidate func(path string) bool
	PublicationProcessor       func(state *core.AppState, repo *config.Repository, username string, files []*core.ReviewFile) (*core.PublicationReviewResult, error)
	MirrorRecorder             func(state *core.AppState, repository, path string, size, modTime int64) error
	UploadChallenge            func(fiber.Ctx, *core.AppState, *config.Repository, string) error
}

var registeredMavenHooks atomic.Pointer[MavenHooks]

// ConfigureMavenHooks installs the active Maven hook callbacks.
func ConfigureMavenHooks(h MavenHooks) {
	registeredMavenHooks.Store(&h)
	UpdateProtocol(config.RepositoryFormatMaven, func(p *Protocol) {
		p.IsPublicationReviewFile = h.PublicationReviewCandidate
		p.ProcessPublicationReview = h.PublicationProcessor
		p.RecordMirroredArtifact = nil
		if h.MirrorRecorder != nil {
			p.RecordMirroredArtifact = func(state *core.AppState, repo *config.Repository, path string, size, modTime int64) error {
				return h.MirrorRecorder(state, repo.Name, path, size, modTime)
			}
		}
	})
}

// GetMavenHooks returns the currently registered Maven hook callbacks.
func GetMavenHooks() MavenHooks {
	if h := registeredMavenHooks.Load(); h != nil {
		return *h
	}
	return MavenHooks{}
}

// RequireMavenUploadCaptcha checks new browser uploads before staging or upload-session allocation.
func RequireMavenUploadCaptcha(c fiber.Ctx, state *core.AppState, repo *config.Repository, path string) error {
	if repo == nil || repo.NormalizedFormat() != config.RepositoryFormatMaven ||
		state.Inner.Config.Load().Captcha.EffectiveScope(config.CaptchaPackageCreate) == "" {
		return nil
	}
	kind := auth.CurrentCredentialKind(c)
	if kind == "password" || kind == "api_token" {
		return nil
	}
	hooks := GetMavenHooks()
	if hooks.UploadChallenge == nil {
		return fiber.ErrServiceUnavailable
	}
	return hooks.UploadChallenge(c, state, repo, path)
}
