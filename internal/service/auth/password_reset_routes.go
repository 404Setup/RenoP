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
	"mime"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/internal/pbconv"
	"renop/internal/service/audit"
	"renop/internal/service/mailqueue"
	"renop/pkg/locale"

	"github.com/404Setup/RenoP/pkg/pb"
)

func readPasswordResetRequest[T any](c fiber.Ctx, request *T) error {
	contentType, _, err := mime.ParseMediaType(c.Get(fiber.HeaderContentType))
	if err != nil || contentType != fiber.MIMEApplicationJSON {
		return fiber.ErrUnsupportedMediaType
	}
	return httpx.ReadJSONLimited(c, request, 4096)
}

func setupPasswordResetRoutes(auth fiber.Router, state *core.AppState) {
	auth.Get("/password-reset/status", func(c fiber.Ctx) error {
		setPrivateResponseHeaders(c)
		return protohttp.Write(c, &pb.PasswordResetStatusResponse{Enabled: state.Inner.Config.Load().Mail.Enabled})
	})
	auth.Post("/password-reset/request", func(c fiber.Ctx) error { return requestEmailPasswordReset(c, state) })
	auth.Post("/password-reset/confirm", func(c fiber.Ctx) error { return confirmEmailPasswordReset(c, state) })
}

func passwordResetError(c fiber.Ctx, status int, code string) error {
	c.Set("X-Renop-Error-Code", code)
	return protohttp.WriteStatus(c, status, &pb.ErrorMessage{Error: code})
}

func emailPasswordResetHash(key, email, code string) string {
	return emailVerificationHash(key, "password_reset", email, code)
}

func requestEmailPasswordReset(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	cfg := state.Inner.Config.Load()
	if !cfg.Mail.Enabled {
		return passwordResetError(c, 404, "mail_disabled")
	}
	var request pb.PasswordResetRequest
	if err := protohttp.ReadLimit(c, &request, 4096); err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) || errors.Is(err, fiber.ErrUnsupportedMediaType) {
			return err
		}
		return passwordResetError(c, 400, "mail_request_invalid")
	}
	email, valid := core.NormalizeEmail(request.Email)
	if !valid || email == "" {
		return passwordResetError(c, 400, "ACCOUNT_EMAIL_INVALID")
	}
	if err := mailqueue.ValidateManualMailRequest(c, state, email); err != nil {
		if errors.Is(err, mailqueue.ErrMailFloodDetected) {
			return nil
		}
		if errors.Is(err, mail.ErrRateLimited) {
			return passwordResetError(c, 429, "mail_manual_rate_limited")
		}
		if errors.Is(err, mailqueue.ErrRecipientBlocked) || errors.Is(err, mailqueue.ErrMailAddressMalformed) {
			return passwordResetError(c, 400, "ACCOUNT_EMAIL_INVALID")
		}
		if errors.Is(err, mailqueue.ErrDisabled) {
			return passwordResetError(c, 404, "mail_disabled")
		}
		return err
	}
	language, err := state.GetDB().GetEmailLocale(email)
	if err != nil {
		return passwordResetError(c, 503, "mail_unavailable")
	}
	if language == "" {
		language = locale.FromHeader(c.Get(fiber.HeaderAcceptLanguage))
	}
	code, err := newEmailVerificationCode()
	if err != nil {
		return passwordResetError(c, 503, "mail_unavailable")
	}
	ip := httpx.ExtractIP(c, &cfg.Server)
	job, receipt, err := mailqueue.Prepare(cfg.Mail, mailqueue.Request{
		To: email, Actor: "guest", Scene: "password_reset", IP: ip, Manual: true,
		ExpiresAt: time.Now().Add(10 * time.Minute).UnixMilli(),
		Data:      mail.TemplateData{Locale: language, Code: code, URL: strings.TrimRight(cfg.Mail.PublicURL, "/") + "/account/forgot-password"},
	})
	if err == nil {
		_, err = state.GetDB().QueueEmailPasswordReset(job, emailPasswordResetHash(cfg.Mail.EncryptionKey, email, code), cfg.Mail.EncryptionKey, ip, cfg.Mail.ManualRate)
	}
	if err != nil {
		status, reason := 503, "mail_unavailable"
		switch {
		case errors.Is(err, mail.ErrRateLimited):
			status, reason = 429, "mail_manual_rate_limited"
		case errors.Is(err, mail.ErrQueueFull):
			reason = "mail_queue_full"
		case errors.Is(err, mailqueue.ErrNoAccount):
			reason = "mail_no_account"
		case errors.Is(err, mailqueue.ErrRecipientBlocked):
			status, reason = 400, "mail_recipient_blocked"
		case errors.Is(err, core.ErrEmailCodeInvalid):
			status, reason = 400, "ACCOUNT_EMAIL_INVALID"
		}
		return passwordResetError(c, status, reason)
	}
	mailqueue.Wake(state)
	return protohttp.WriteStatus(c, 202, pbconv.FromMailReceipt(receipt.ID, receipt.Status, receipt.Ticket))
}

func confirmEmailPasswordReset(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	cfg := state.Inner.Config.Load()
	if !cfg.Mail.Enabled {
		return passwordResetError(c, 404, "mail_disabled")
	}
	var request pb.PasswordResetConfirmRequest
	if err := protohttp.ReadLimit(c, &request, 4096); err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) || errors.Is(err, fiber.ErrUnsupportedMediaType) {
			return err
		}
		return passwordResetError(c, 400, "mail_request_invalid")
	}
	email, valid := core.NormalizeEmail(request.Email)
	code := strings.TrimSpace(request.Code)
	if !valid || email == "" || len(code) != 8 || strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) >= 0 ||
		len(request.NewPassword) < 6 || len(request.NewPassword) > 72 {
		return passwordResetError(c, 400, "ACCOUNT_EMAIL_CODE_INVALID")
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return passwordResetError(c, 503, "mail_unavailable")
	}
	state.Inner.TokenWriteLock.Lock()
	username, err := state.GetDB().ResetPasswordWithEmailCode(email, emailPasswordResetHash(cfg.Mail.EncryptionKey, email, code), string(passwordHash), time.Now().UnixMilli())
	if err == nil {
		purgeRecoveredSessions(state, username)
	}
	state.Inner.TokenWriteLock.Unlock()
	if errors.Is(err, core.ErrEmailCodeInvalid) || errors.Is(err, core.ErrAccountDeleted) {
		return passwordResetError(c, 401, "ACCOUNT_EMAIL_CODE_INVALID")
	}
	if err != nil {
		return passwordResetError(c, 503, "mail_unavailable")
	}
	audit.Log(state, &core.AuditLogEntry{
		Username: username, Operator: username, Action: audit.ActionPasswordUpdate,
		Details: "Password reset with email verification", AuthMethod: "EmailCode", IP: httpx.ExtractIP(c, &cfg.Server),
	})
	setSessionCookie(c, "", -1)
	return protohttp.Write(c, &pb.PasswordResetConfirmResponse{Status: "success", Username: username})
}
