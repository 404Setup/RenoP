/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package docker

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/auth"
)

const dockerTokenClaimsLocal = "docker_token_claims"

func canReadMountSource(context fiber.Ctx, state *core.AppState, user *config.User, repository *config.Repository, sourceName string) (bool, error) {
	if repository == nil || !CanReadDocker(state, user, repository, sourceName) {
		return false, nil
	}
	claims, _ := context.Locals(dockerTokenClaimsLocal).(*TokenClaims)
	if claims == nil {
		return auth.CurrentCredentialHasScopeTarget(context, core.APITokenScopeRepositoryRead, repository.Name), nil
	}
	allowed := false
	for _, entry := range claims.Access {
		if entry.Name != sourceName && entry.Name != "*" {
			continue
		}
		for _, action := range entry.Actions {
			if action == "pull" || action == "*" {
				allowed = true
				break
			}
		}
		if allowed {
			break
		}
	}
	if !allowed {
		return false, nil
	}
	if claims.APITokenID != "" {
		if err := auth.CheckAPITokenBinding(context, state, claims.Subject, claims.APITokenID, claims.TokenBinding, core.APITokenScopeRepositoryRead, repository.Name); err != nil {
			if errors.Is(err, fiber.ErrServiceUnavailable) {
				return false, err
			}
			return false, nil
		}
	}
	return true, nil
}
