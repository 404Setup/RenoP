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
	"renop/internal/pbconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/token"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"
)

func UpdatePassword(c fiber.Ctx, state *core.AppState, opChan chan<- token.TokenOp) error {
	user, session, mfa, err := passwordChangeAccount(c, state)
	if err != nil {
		return mfaError(c, err)
	}
	var req pb.UpdatePasswordRequest
	readErr := protohttp.ReadLimit(c, &req, 16<<10)
	if readErr != nil {
		if errors.Is(readErr, fiber.ErrRequestEntityTooLarge) {
			return readErr
		}
		return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
	}
	if len(req.NewPassword) < 6 || len(req.NewPassword) > 72 {
		return c.Status(fiber.StatusBadRequest).SendString("Password must be between 6 and 72 bytes")
	}

	change, err := accountVerificationProof(c, state, user.Username, session, mfa, &req, passwordPasskeyPurpose)
	if err != nil {
		return mfaError(c, err)
	}
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
	}
	change.PasswordHash = string(hashBytes)
	change.Now = time.Now().UnixMilli()

	state.Inner.TokenWriteLock.Lock()
	err = state.GetDB().ChangeAccountPassword(change)
	if err == nil {
		purgeRecoveredSessions(state, user.Username, session)
	}
	state.Inner.TokenWriteLock.Unlock()

	if err != nil {
		return mfaError(c, err)
	}
	state.InvalidateAccountAuthCache(true, user.Username)

	_, op, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   user.Username,
		Operator:   op,
		Action:     audit.ActionPasswordUpdate,
		Details:    "Account password updated",
		AuthMethod: authMethod,
		SessionID:  sessionID,
		IP:         ip,
	})

	setPrivateResponseHeaders(c)
	return protohttp.Write(c, pb.StatusOkSuccess())
}

type TokenResponse struct {
	Token string `json:"token"`
}

func GenerateUploadToken(c fiber.Ctx, state *core.AppState, opChan chan<- token.TokenOp) error {
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	account := state.GetTokenByName(user.Username)
	if account == nil {
		return c.Status(fiber.StatusNotFound).SendString("Account not found")
	}
	name := "Publishing token " + time.Now().UTC().Format("20060102-150405") + "-" + id.New()[:8]
	_, newToken, err := createAPITokenForAccount(state, account, name, []string{
		APITokenScopeRepositoryRead, APITokenScopeRepositoryPublish,
	}, nil, nil, time.Now().UnixMilli())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update token")
	}

	_, op, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   user.Username,
		Operator:   op,
		Action:     audit.ActionTokenGenerate,
		Details:    "New upload token generated",
		AuthMethod: authMethod,
		SessionID:  sessionID,
		IP:         ip,
	})

	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &pb.GenerateTokenResponse{Token: newToken})
}

func ListSessions(c fiber.Ctx, state *core.AppState) error {
	userInt := c.Locals("user")
	if userInt == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	user := userInt.(*config.User)

	sessions := state.ListUserSessions(user.Username, CurrentSessionToken(c))
	return protohttp.Write(c, pbconv.FromSessionList(sessions))
}

func DeleteSession(c fiber.Ctx, state *core.AppState) error {
	userInt := c.Locals("user")
	if userInt == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	user := userInt.(*config.User)
	sessionID := c.Params("session_id")

	revoked, wasCurrent, err := state.RevokeUserSessionByPublicID(user.Username, sessionID, CurrentSessionToken(c))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to revoke session")
	}
	if wasCurrent && revoked {
		setSessionCookie(c, "", -1)
	}

	_, op, authMethod, sID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   user.Username,
		Operator:   op,
		Action:     audit.ActionSessionRevoke,
		Details:    "Revoked browser session (" + sessionID + ")",
		AuthMethod: authMethod,
		SessionID:  sID,
		IP:         ip,
	})

	return protohttp.Write(c, pb.StatusOkSuccess())
}

// RevokeOtherSessions drops every browser session for the current user except this request's session.
func RevokeOtherSessions(c fiber.Ctx, state *core.AppState) error {
	userInt := c.Locals("user")
	if userInt == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	user := userInt.(*config.User)

	if _, err := state.RevokeOtherUserSessions(user.Username, CurrentSessionToken(c)); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to revoke sessions")
	}

	_, op, authMethod, sID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   user.Username,
		Operator:   op,
		Action:     audit.ActionSessionRevoke,
		Details:    "Revoked all other browser sessions",
		AuthMethod: authMethod,
		SessionID:  sID,
		IP:         ip,
	})

	return protohttp.Write(c, pb.StatusOkSuccess())
}

func ListAccountIPBans(c fiber.Ctx, state *core.AppState) error {
	userInt := c.Locals("user")
	if userInt == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	user := userInt.(*config.User)
	username := user.Username
	if target := strings.TrimSpace(c.Query("username")); target != "" && user.IsManager() {
		username = target
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Database unavailable")
	}
	ips, err := db.ListAccountBannedIPs(username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to list banned IPs")
	}
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, &pb.AccountIPBansResponse{Ips: ips})
}

func BanAccountIP(c fiber.Ctx, state *core.AppState) error {
	userInt := c.Locals("user")
	if userInt == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	user := userInt.(*config.User)
	var req pb.BanAccountIPRequest
	if err := protohttp.ReadLimit(c, &req, 1024); err != nil || strings.TrimSpace(req.Ip) == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid IP address")
	}
	username := user.Username
	if target := strings.TrimSpace(req.Username); target != "" && user.IsManager() {
		username = target
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Database unavailable")
	}
	if err := db.BanAccountIP(username, strings.TrimSpace(req.Ip)); err != nil {
		if errors.Is(err, core.ErrAccountBanIPProtected) {
			return c.Status(fiber.StatusBadRequest).SendString("Cannot ban protected local or CDN IP address")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to ban IP")
	}
	_, op, authMethod, sID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   username,
		Operator:   op,
		Action:     audit.ActionUserBan,
		Details:    "Blocked IP " + req.Ip + " for account",
		AuthMethod: authMethod,
		SessionID:  sID,
		IP:         ip,
	})
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func UnbanAccountIP(c fiber.Ctx, state *core.AppState) error {
	userInt := c.Locals("user")
	if userInt == nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	user := userInt.(*config.User)
	targetIP := strings.TrimSpace(c.Params("ip"))
	if targetIP == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid IP address")
	}
	username := user.Username
	if target := strings.TrimSpace(c.Query("username")); target != "" && user.IsManager() {
		username = target
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Database unavailable")
	}
	if err := db.UnbanAccountIP(username, targetIP); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to unban IP")
	}
	_, op, authMethod, sID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   username,
		Operator:   op,
		Action:     audit.ActionUserUnban,
		Details:    "Unblocked IP " + targetIP + " for account",
		AuthMethod: authMethod,
		SessionID:  sID,
		IP:         ip,
	})
	setPrivateResponseHeaders(c)
	return protohttp.Write(c, pb.StatusOkSuccess())
}
