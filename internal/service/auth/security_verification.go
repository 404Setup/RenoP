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
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/pkg/hex"

	"github.com/404Setup/RenoP/pkg/pb"
)

const securityPasskeyPurpose = "security-passkey"
const securityMutationPurpose = "security-mutation"
const securityVerificationHeader = "X-Renop-Security-Verification"

type verifiedSecurityMutation struct {
	state                       *core.AppState
	username, session, snapshot string
}

func securityMutationTarget(method, route string) (required, onlyWithMFA bool) {
	method = strings.ToUpper(method)
	if method == fiber.MethodGet || method == fiber.MethodHead || method == fiber.MethodOptions {
		return false, false
	}
	route = strings.ToLower(strings.TrimRight(route, "/"))
	route = strings.TrimPrefix(route, "/api")
	if strings.HasPrefix(route, "/oauth/applications") || route == "/settings/oauth-server" {
		return true, true
	}
	route, authRoute := strings.CutPrefix(route, "/auth/")
	if !authRoute {
		return false, false
	}
	if route == "profile/api-tokens" || strings.HasPrefix(route, "profile/api-tokens/") || route == "profile/token" {
		return true, true
	}
	switch route {
	case "profile/mfa", "profile/password-login", "profile/recovery-codes", "profile/email/alias", "profile/email", "profile/email/confirm", "profile/mfa/totp/begin", "profile/mfa/totp/confirm":
		return true, false
	case "profile/github", "profile/gitlab":
		return method == fiber.MethodDelete, false
	}
	if method == fiber.MethodDelete && (strings.HasPrefix(route, "profile/oauth/") || strings.HasPrefix(route, "profile/fido/") ||
		strings.HasPrefix(route, "profile/gpg/") ||
		strings.HasPrefix(route, "users/") && strings.Contains(route, "/fido/")) {
		return true, false
	}
	return false, false
}

func securityVerificationError(c fiber.Ctx, status int, code string) error {
	setPrivateResponseHeaders(c)
	c.Set("X-Renop-Error-Code", code)
	return protohttp.WriteStatus(c, status, &pb.ErrorMessage{Error: "Security verification is required"})
}

func securityMutationMiddleware(state *core.AppState) fiber.Handler {
	return func(c fiber.Ctx) error {
		required, onlyWithMFA := securityMutationTarget(c.Method(), c.Path())
		if !required {
			return c.Next()
		}
		user, session, mfa, err := passwordChangeAccount(c, state)
		if err != nil {
			return securityMFAError(c, err)
		}
		if !mfa.Enabled() {
			if !onlyWithMFA {
				if _, _, err := recentMFASettingsSession(c, state); err != nil {
					return securityMFAError(c, err)
				}
			}
			return c.Next()
		}
		identifier := c.Get(securityVerificationHeader)
		if identifier == "" {
			return securityVerificationError(c, fiber.StatusPreconditionRequired, "SECURITY_VERIFICATION_REQUIRED")
		}
		body, err := httpx.ReadRequestBodyLimited(c, protohttp.MaxRequestBodySize)
		if err != nil {
			return err
		}
		proof, ok := state.Inner.ExternalAuthStates.Consume(identifier, securityMutationPurpose, time.Now().UnixMilli())
		digest := sha256.Sum256(body)
		if !ok || proof.UserID != mfa.UserID || proof.SessionHash != passwordSessionHash(session) ||
			proof.Snapshot != mfa.Snapshot || proof.Intent != c.Method()+" "+c.Path() ||
			proof.Verifier != hex.EncodeToString(digest[:]) {
			return securityVerificationError(c, fiber.StatusPreconditionRequired, "SECURITY_VERIFICATION_REQUIRED")
		}
		c.Locals("verified_security_mutation", verifiedSecurityMutation{state: state,
			username: user.Username, session: session, snapshot: mfa.Snapshot})
		return c.Next()
	}
}

func setupSecurityVerificationRoutes(router fiber.Router, state *core.AppState) {
	router.Post("/profile/security/passkey/begin", func(c fiber.Ctx) error {
		var request pb.StatusOk
		if err := protohttp.Read(c, &request); err != nil {
			return err
		}
		return beginAccountPasskey(c, state, securityPasskeyPurpose)
	})
	router.Post("/profile/security/verify", func(c fiber.Ctx) error { return verifySecurityMutation(c, state) })
}

func verifySecurityMutation(c fiber.Ctx, state *core.AppState) error {
	var request pb.SecurityVerificationRequest
	if err := protohttp.ReadLimit(c, &request, 2<<20); err != nil {
		return err
	}
	required, _ := securityMutationTarget(request.Method, request.Path)
	if !required || len(request.Path) > 2048 || len(request.RequestBody) > 1<<20 {
		return securityVerificationError(c, fiber.StatusBadRequest, "MFA_INVALID")
	}
	user, session, mfa, err := passwordChangeAccount(c, state)
	if err != nil {
		return securityMFAError(c, err)
	}
	if !mfa.Enabled() || request.Factor != "totp" && request.Factor != "passkey" {
		return securityMFAError(c, core.ErrMFAInvalid)
	}
	change, err := accountVerificationProof(c, state, user.Username, session, mfa, &request, securityPasskeyPurpose)
	if err != nil {
		return securityMFAError(c, err)
	}
	change.Now = time.Now().UnixMilli()
	if err := state.GetDB().VerifyAccountSecurity(change); err != nil {
		return securityMFAError(c, err)
	}
	digest := sha256.Sum256(request.RequestBody)
	identifier := rand.Text()
	if !state.Inner.ExternalAuthStates.Put(identifier, core.TransientAuthState{Provider: securityMutationPurpose,
		UserID: mfa.UserID, SessionHash: passwordSessionHash(session), Snapshot: mfa.Snapshot,
		Intent: request.Method + " " + request.Path, Verifier: hex.EncodeToString(digest[:]),
		ExpiresAt: change.Now + time.Minute.Milliseconds()}, change.Now) {
		return securityMFAError(c, errors.New("security verification capacity exhausted"))
	}
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &pb.SecurityVerificationResponse{VerificationId: identifier})
}
