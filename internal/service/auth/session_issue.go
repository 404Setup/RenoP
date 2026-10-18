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
	"renop/internal/security"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/audit"
	"renop/internal/service/legal"
	"renop/internal/utils"
	"renop/pkg/id"
)

func issueBrowserSession(c fiber.Ctx, state *core.AppState, user *config.User, method string) error {
	if user == nil {
		return core.ErrUserProfileNotFound
	}
	if err := legal.RequireConsent(c, state); err != nil {
		return err
	}
	accessToken := state.GetTokenByName(user.Username)
	if accessToken == nil {
		return core.ErrUserProfileNotFound
	}
	if err := accountAccessError(accessToken); err != nil {
		return err
	}
	cfg := state.Inner.Config.Load()
	ip := httpx.ExtractIP(c, &cfg.Server)
	if db := state.GetDB(); db != nil {
		banned, err := db.IsAccountIPBanned(user.Username, ip)
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		if banned {
			c.Set("X-Renop-Error-Code", "ACCOUNT_IP_BANNED")
			return fiber.NewError(fiber.StatusForbidden, "IP is restricted from logging into this account")
		}
	}
	snapshot, err := prepareBrowserLogin(c, state, user.Username, method, user.AuthenticationSnapshot)
	if err != nil {
		return err
	}
	location, err := prepareLoginSecurity(c, state, user.Username)
	if err != nil {
		return err
	}
	sessionToken := id.New()
	publicID := id.New()
	now := time.Now().UnixMilli()
	credentialID, _ := c.Locals("verified_fido_credential").([]byte)
	clientInfo := extractClientInfo(c)
	session := &core.Session{
		Environment:            requestEnvironment(c, state),
		AuthenticationSnapshot: snapshot,
		FidoCredentialID:       credentialID,
		PublicID:               publicID,
		Username:               user.Username,
		IP:                     utils.Intern(ip),
		UserAgent:              utils.Intern(c.Get(fiber.HeaderUserAgent, "Unknown")),
		CreatedAt:              now,
		LoginMethod:            method,
		OS:                     clientInfo.OSName,
		OSVersion:              clientInfo.OSVersion,
		Browser:                clientInfo.Browser,
		BrowserVersion:         clientInfo.BrowserVersion,
		DeviceModel:            clientInfo.Model,
		Architecture:           clientInfo.Architecture,
	}
	session.LastActive.Store(now)
	if proof, _ := c.Locals("oauth_session_proof").(*oauthSessionProof); proof != nil {
		grant, err := sealSessionOAuthGrant(state, proof, publicID)
		if err != nil {
			return err
		}
		session.OAuthGrant = grant
	}
	if err := state.SaveSession(session, sessionToken); err != nil {
		return err
	}
	if db, ok := state.GetDB().(loginSecurityDB); ok && !state.IsDemo() {
		if err := db.UpdateLoginSecurity(user.Username, func(profile *security.LoginProfile) error { profile.Learn(location, now); return nil }); err != nil {
			_, _ = state.RevokeSession(sessionToken)
			return err
		}
	}
	setSessionCookie(c, sessionToken, int(core.SessionIdleTimeoutMillis/1000))
	c.Locals("current_session_id", sessionToken)
	authMethod := "Password"
	primary, factor, _ := strings.Cut(method, "+")
	switch primary {
	case "fido":
		authMethod = "FIDO"
	case "github":
		authMethod = "GitHub"
	case "email_code":
		authMethod = "EmailCode"
	}
	if after, ok := strings.CutPrefix(primary, "oauth:"); ok {
		authMethod = "OAuth " + after
	}
	if factor == "totp" {
		authMethod += " + TOTP"
	}
	if factor == "passkey" {
		authMethod += " + Passkey"
	}
	device := httpx.FormatUserAgentDevice(c.Get(fiber.HeaderUserAgent, "Unknown"))
	details := "User logged in successfully; accepted policy " + legal.AcceptedRevision(c)
	if device != "" && device != "Unknown Device" {
		details += "; device: " + device
	}
	audit.Log(state, &core.AuditLogEntry{
		Username: user.Username, Operator: user.Username, Action: audit.ActionLogin,
		Details: details, AuthMethod: authMethod, SessionID: publicID, IP: ip,
	})
	return nil
}
