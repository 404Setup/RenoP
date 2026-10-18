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

// Docker manifest publication enforces publication quota reservations via publicationquota.Reserve in handler_manifest.go.

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
)

// Handler handles all /v2 Docker/OCI registry endpoints.
type Handler struct {
	Store Store
}

func getParam(c fiber.Ctx, key string) string {
	if val, ok := c.Locals(key).(string); ok && val != "" {
		return val
	}
	return c.Params(key)
}

func (h *Handler) getRepo(state *core.AppState, repoName string) (*config.Repository, bool) {
	cfg := state.Inner.Config.Load()
	if cfg == nil || cfg.Maven.Repositories == nil {
		return nil, false
	}
	repo, exists := cfg.Maven.Repositories[repoName]
	if !exists || repo.NormalizedFormat() != config.RepositoryFormatDocker {
		return nil, false
	}
	return repo, true
}

func logDockerAudit(c fiber.Ctx, state *core.AppState, action, details string) {
	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   username,
		Operator:   operator,
		AuthMethod: authMethod,
		SessionID:  sessionID,
		IP:         ip,
		Action:     action,
		Details:    details,
		CreatedAt:  time.Now().UnixMilli(),
	})
}

func (h *Handler) authenticateAndAuthorize(c fiber.Ctx, state *core.AppState, repo *config.Repository, repoFullName string, isWrite bool) (*config.User, error) {
	user := auth.GetUser(c)
	actionRequired := "pull"
	requiredCredentialScope := core.APITokenScopeRepositoryRead
	if isWrite {
		actionRequired = "push"
		requiredCredentialScope = core.APITokenScopeRepositoryPublish
		if c.Method() == fiber.MethodDelete && !strings.Contains(c.Path(), "/blobs/uploads/") {
			actionRequired = "delete"
			requiredCredentialScope = core.APITokenScopeRepositoryDelete
		}
	}

	authHeader := c.Get(fiber.HeaderAuthorization)
	if after, ok := strings.CutPrefix(authHeader, "Bearer "); ok {
		tokenStr := after
		signingKey := state.GetDockerSecret()
		claims, err := ValidateDockerToken(signingKey, tokenStr)
		if err != nil || claims == nil || claims.Audience != c.Host() {
			_ = SendAuthChallenge(c, c.Host(), "")
			return nil, errors.New("unauthorized")
		}
		if claims.APITokenID != "" {
			c.Locals("ip_policy_current", true)
			if claims.TokenBinding == "" {
				return nil, RespondError(c, fiber.StatusForbidden, ErrCodeDenied, "API token binding missing", nil)
			}
			if err := auth.CheckAPITokenBinding(c, state, claims.Subject, claims.APITokenID, claims.TokenBinding, requiredCredentialScope, repo.Name); err != nil {
				status := fiber.StatusForbidden
				if errors.Is(err, fiber.ErrServiceUnavailable) {
					status = fiber.StatusServiceUnavailable
				}
				_ = RespondError(c, status, ErrCodeDenied, "API token authorization denied", nil)
				return nil, err
			}
		} else if claims.Subject != "guest" {
			if err := auth.CheckAccountRequest(c, state, claims.Subject); err != nil {
				status := fiber.StatusForbidden
				if errors.Is(err, fiber.ErrServiceUnavailable) {
					status = fiber.StatusServiceUnavailable
				}
				_ = RespondError(c, status, ErrCodeDenied, "account authorization denied", nil)
				return nil, err
			}
		}
		user = &config.User{Username: claims.Subject}
		if tokenObj := state.GetTokenByName(claims.Subject); tokenObj != nil {
			user.Roles = tokenObj.Permissions
		}
		hasAccess := false
		for _, entry := range claims.Access {
			if entry.Name == repoFullName || entry.Name == "*" {
				for _, action := range entry.Actions {
					if action == actionRequired || action == "*" {
						hasAccess = true
						break
					}
				}
			}
		}
		c.Locals("user", user)
		if hasAccess && ((isWrite && CanWriteDocker(state, user, repo, repoFullName)) ||
			(!isWrite && CanReadDocker(state, user, repo, repoFullName))) {
			c.Locals(dockerTokenClaimsLocal, claims)
			return user, nil
		}
		_ = RespondError(c, fiber.StatusForbidden, ErrCodeDenied, "access denied", nil)
		return nil, errors.New("denied")
	}
	if !auth.CurrentCredentialHasScopeTarget(c, requiredCredentialScope, repo.Name) {
		_ = RespondError(c, fiber.StatusForbidden, ErrCodeDenied, "API token scope is insufficient", nil)
		return nil, errors.New("insufficient API token scope")
	}

	if isWrite {
		if !CanWriteDocker(state, user, repo, repoFullName) {
			if user.Username == "guest" {
				requestedActions := "pull,push"
				if actionRequired == "delete" {
					requestedActions = "delete"
				}
				scope := fmt.Sprintf("repository:%s:%s", repoFullName, requestedActions)
				_ = SendAuthChallenge(c, c.Host(), scope)
				return nil, errors.New("unauthorized")
			}
			_ = RespondError(c, fiber.StatusForbidden, ErrCodeDenied, "access denied", nil)
			return nil, errors.New("denied")
		}
	} else {
		if !CanReadDocker(state, user, repo, repoFullName) {
			if user.Username == "guest" {
				scope := fmt.Sprintf("repository:%s:pull", repoFullName)
				_ = SendAuthChallenge(c, c.Host(), scope)
				return nil, errors.New("unauthorized")
			}
			_ = RespondError(c, fiber.StatusForbidden, ErrCodeDenied, "access denied", nil)
			return nil, errors.New("denied")
		}
	}

	c.Locals("user", user)
	return user, nil
}

func respondCapacityError(c fiber.Ctx) error {
	c.Set("X-Renop-Error-Code", "repository_capacity_exceeded")
	return RespondError(c, fiber.StatusInsufficientStorage, ErrCodeDenied, "Repository capacity exceeded", nil)
}
