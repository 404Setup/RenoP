/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package auth

import (
	"errors"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"strings"
	"time"
	"unicode"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/service/audit"
	"renop/pkg/id"
)

const maxAPITokenLifetime = 5 * 365 * 24 * time.Hour

func setupAPITokenRoutes(auth fiber.Router, state *core.AppState) {
	for _, method := range []string{fiber.MethodGet, fiber.MethodPut} {
		auth.Add([]string{method}, "/profile/api-tokens/:token_id/ip-policy", func(c fiber.Ctx) error {
			setPrivateResponseHeaders(c)
			user, err := requireAccountSession(c)
			if err != nil {
				return accountSessionError(c, err)
			}
			tokenID := c.Params("token_id")
			if id.Validate(tokenID) != nil {
				return fiber.ErrNotFound
			}
			db := state.GetDB()
			if db == nil {
				return fiber.ErrServiceUnavailable
			}
			if c.Method() == fiber.MethodPut {
				var request pb.APITokenIPPolicy
				if err := protohttp.ReadLimit(c, &request, 32768); err != nil {
					return fiber.ErrBadRequest
				}
				policy := pbconv.IPPolicyFromMessage(&request)
				if err := policy.Validate(); err != nil {
					return fiber.ErrBadRequest
				}
				securityDB, ok := db.(loginSecurityDB)
				if !ok {
					return fiber.ErrServiceUnavailable
				}
				sessionID, _ := c.Locals("current_session_id").(string)
				if err := securityDB.SetAPITokenIPPolicy(user.Username, tokenID, sessionID, policy); errors.Is(err, core.ErrAPITokenNotFound) {
					return fiber.ErrNotFound
				} else if err != nil {
					return fiber.ErrServiceUnavailable
				}
				state.InvalidateAPITokenAuthCache(tokenID)
				return protohttp.Write(c, pbconv.IPPolicyMessage(policy))
			}
			token, err := db.GetAPITokenByID(user.Username, tokenID)
			if errors.Is(err, core.ErrAPITokenNotFound) {
				return fiber.ErrNotFound
			}
			if err != nil {
				return fiber.ErrServiceUnavailable
			}
			return protohttp.Write(c, pbconv.IPPolicyMessage(token.IPPolicy))
		})
	}
	auth.Get("/profile/api-tokens", func(c fiber.Ctx) error { return listProfileAPITokens(c, state) })
	auth.Get("/profile/api-tokens/scopes", func(c fiber.Ctx) error { return listProfileAPITokenScopes(c, state) })
	auth.Post("/profile/api-tokens", func(c fiber.Ctx) error { return createProfileAPIToken(c, state) })
	auth.Put("/profile/api-tokens/:token_id", func(c fiber.Ctx) error { return updateProfileAPIToken(c, state) })
	auth.Post("/profile/api-tokens/:token_id/rotate", func(c fiber.Ctx) error { return rotateProfileAPIToken(c, state) })
	auth.Put("/profile/api-tokens/:token_id/state", func(c fiber.Ctx) error {
		return updateProfileAPITokenState(c, state)
	})
	auth.Delete("/profile/api-tokens/:token_id", func(c fiber.Ctx) error { return deleteProfileAPIToken(c, state) })
}

func updateProfileAPIToken(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	tokenID := strings.TrimSpace(c.Params("token_id"))
	if id.Validate(tokenID) != nil {
		return c.SendStatus(fiber.StatusNotFound)
	}
	var request pb.APITokenRequest
	if err := protohttp.Read(c, &request); err != nil {
		return err
	}
	account := state.GetTokenByName(user.Username)
	if account == nil {
		return c.Status(fiber.StatusNotFound).SendString("Account not found")
	}
	name := strings.TrimSpace(request.Name)
	if !validAPITokenName(name) {
		return c.Status(fiber.StatusBadRequest).SendString("API token name is invalid")
	}
	normalizedScopes, err := normalizeAPITokenScopes(account, request.Scopes)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("API token scopes are invalid")
	}
	normalizedTargets, err := normalizeAPITokenTargets(account, normalizedScopes, pbconv.APITokenTargetsFromMessage(request.Targets))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("API token targets are invalid")
	}
	updated, err := state.GetDB().UpdateAPIToken(user.Username, tokenID, name, normalizedScopes, normalizedTargets)
	switch {
	case errors.Is(err, core.ErrAPITokenNotFound):
		return c.SendStatus(fiber.StatusNotFound)
	case errors.Is(err, core.ErrAPITokenNameExists):
		c.Set("X-Renop-Error-Code", "API_TOKEN_NAME_CONFLICT")
		return c.Status(fiber.StatusConflict).SendString("API token name already exists")
	case err != nil:
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update API token")
	}
	state.InvalidateAPITokenAuthCache(tokenID)
	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: audit.ActionTokenUpdate,
		Details: "Updated API token " + updated.Name, AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &pb.APITokenResult{Token: pbconv.APITokenMessage(updated)})
}

func rotateProfileAPIToken(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	tokenID := strings.TrimSpace(c.Params("token_id"))
	if id.Validate(tokenID) != nil {
		return c.SendStatus(fiber.StatusNotFound)
	}
	newSecret, err := generateAPITokenSecret()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to generate token secret")
	}
	token, err := state.GetDB().RotateAPIToken(user.Username, tokenID, apiTokenSecretHash(newSecret))
	switch {
	case errors.Is(err, core.ErrAPITokenNotFound):
		return c.SendStatus(fiber.StatusNotFound)
	case err != nil:
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to rotate API token")
	}
	state.InvalidateAPITokenAuthCache(tokenID)
	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: audit.ActionTokenRotate,
		Details: "Rotated API token " + token.Name, AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &pb.APITokenResult{Token: pbconv.APITokenMessage(token), Secret: newSecret})
}

func updateProfileAPITokenState(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	var request pb.APITokenState
	if err := protohttp.ReadLimit(c, &request, 1024); err != nil {
		return err
	}
	if request.Disabled == nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid API token state")
	}
	tokenID := strings.TrimSpace(c.Params("token_id"))
	if err := state.GetDB().SetAPITokenDisabled(user.Username, tokenID, *request.Disabled); errors.Is(err, core.ErrAPITokenNotFound) {
		return c.SendStatus(fiber.StatusNotFound)
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update API token state")
	}
	state.InvalidateAPITokenAuthCache(tokenID)
	if !*request.Disabled {
		state.InvalidateAccountAuthCache(true, user.Username)
	}
	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	action := audit.ActionTokenDisable
	details := "Disabled API token " + tokenID
	if !*request.Disabled {
		action = audit.ActionTokenEnable
		details = "Enabled API token " + tokenID
	}
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: action, Details: details,
		AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &request)
}

func validAPITokenName(value string) bool {
	if value == "" || len(value) > core.MaxAPITokenNameLength ||
		strings.HasPrefix(strings.ToLower(value), strings.ToLower(core.LegacyAPITokenNamePrefix)) {
		return false
	}
	for _, character := range value {
		if unicode.IsControl(character) {
			return false
		}
	}
	return true
}

func normalizeAPITokenExpiry(expiresAt *int64, now int64) (*int64, error) {
	if expiresAt == nil || *expiresAt == 0 {
		return nil, nil
	}
	minimum := now + int64((5*time.Minute)/time.Millisecond)
	maximum := now + int64(maxAPITokenLifetime/time.Millisecond)
	if *expiresAt < minimum || *expiresAt > maximum {
		return nil, errAPITokenExpiryInvalid
	}
	value := *expiresAt
	return &value, nil
}

func createAPITokenForAccount(state *core.AppState, account *core.AccessToken, name string,
	scopes []string, targets map[string][]string, expiresAt *int64, now int64) (*core.APIToken, string, error) {
	if state == nil || state.GetDB() == nil || account == nil {
		return nil, "", core.ErrDatabaseUnavailable
	}
	name = strings.TrimSpace(name)
	if !validAPITokenName(name) {
		return nil, "", errAPITokenNameInvalid
	}
	normalizedScopes, err := normalizeAPITokenScopes(account, scopes)
	if err != nil {
		return nil, "", err
	}
	normalizedTargets, err := normalizeAPITokenTargets(account, normalizedScopes, targets)
	if err != nil {
		return nil, "", err
	}
	expiresAt, err = normalizeAPITokenExpiry(expiresAt, now)
	if err != nil {
		return nil, "", err
	}
	secret, err := generateAPITokenSecret()
	if err != nil {
		return nil, "", err
	}
	token := &core.APIToken{
		ID: id.New(), Name: name, Scopes: normalizedScopes, Targets: normalizedTargets,
		CreatedAt: now, ExpiresAt: expiresAt,
	}
	if err := state.GetDB().CreateAPIToken(account.Name, token, apiTokenSecretHash(secret)); err != nil {
		return nil, "", err
	}
	return token, secret, nil
}

func listProfileAPITokens(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	tokens, err := state.GetDB().ListAPITokens(user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to list API tokens")
	}
	setPrivateResponseHeaders(c)
	response := &pb.APITokenList{Limit: core.MaxAPITokensPerUser}
	for _, token := range tokens {
		response.Tokens = append(response.Tokens, pbconv.APITokenMessage(token))
	}
	return protohttp.Write(c, response)
}

func listProfileAPITokenScopes(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	account := state.GetTokenByName(user.Username)
	if account == nil {
		return c.Status(fiber.StatusNotFound).SendString("Account not found")
	}
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &pb.APITokenScopes{Scopes: allowedAPITokenScopes(account),
		TargetKinds: allowedAPITokenTargetKinds(account), TargetLimit: core.MaxAPITokenTargets})
}

func createProfileAPIToken(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	var request pb.APITokenRequest
	if err := protohttp.Read(c, &request); err != nil {
		return err
	}
	account := state.GetTokenByName(user.Username)
	if account == nil {
		return c.Status(fiber.StatusNotFound).SendString("Account not found")
	}
	token, secret, err := createAPITokenForAccount(state, account, request.Name,
		request.Scopes, pbconv.APITokenTargetsFromMessage(request.Targets), request.ExpiresAt, time.Now().UnixMilli())
	switch {
	case errors.Is(err, core.ErrAPITokenNameExists):
		c.Set("X-Renop-Error-Code", "API_TOKEN_NAME_CONFLICT")
		return c.Status(fiber.StatusConflict).SendString("API token name already exists")
	case errors.Is(err, core.ErrAPITokenLimit):
		c.Set("X-Renop-Error-Code", "API_TOKEN_LIMIT")
		return c.Status(fiber.StatusConflict).SendString("API token limit reached")
	case errors.Is(err, errAPITokenNameInvalid), errors.Is(err, errAPITokenScopesInvalid),
		errors.Is(err, errAPITokenExpiryInvalid):
		c.Set("X-Renop-Error-Code", "API_TOKEN_INVALID")
		return c.Status(fiber.StatusBadRequest).SendString("API token request is invalid")
	case err != nil:
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to create API token")
	}
	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: audit.ActionTokenGenerate,
		Details: "Created API token " + token.Name, AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	setPrivateResponseHeaders(c)
	return protohttp.WriteStatus(c, fiber.StatusCreated, &pb.APITokenResult{Token: pbconv.APITokenMessage(token), Secret: secret})
}

func deleteProfileAPIToken(c fiber.Ctx, state *core.AppState) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	tokenID := strings.TrimSpace(c.Params("token_id"))
	if err := state.GetDB().DeleteAPIToken(user.Username, tokenID); errors.Is(err, core.ErrAPITokenNotFound) {
		return c.SendStatus(fiber.StatusNotFound)
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to revoke API token")
	}
	state.InvalidateAPITokenAuthCache(tokenID)
	username, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: operator, Action: audit.ActionTokenRevoke,
		Details: "Revoked API token " + tokenID, AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	return c.SendStatus(fiber.StatusNoContent)
}
