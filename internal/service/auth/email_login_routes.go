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

	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/internal/service/legal"
	"renop/internal/service/mailqueue"
	"renop/pkg/locale"

	"github.com/404Setup/RenoP/pkg/pb"
)

func setupEmailLoginRoutes(auth fiber.Router, state *core.AppState) {
	auth.Get("/email-login/status", func(c fiber.Ctx) error {
		setPrivateResponseHeaders(c)
		cfg := state.Inner.Config.Load()
		return protohttp.Write(c, &pb.EmailLoginStatusResponse{Enabled: cfg.Mail.Enabled})
	})
	auth.Post("/email-login/request", func(c fiber.Ctx) error { return requestEmailLogin(c, state) })
	auth.Post("/email-login/confirm", func(c fiber.Ctx) error { return confirmEmailLogin(c, state) })
}

func emailLoginHash(key, email, code string) string {
	return emailVerificationHash(key, "email_login", email, code)
}

func requestEmailLogin(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	cfg := state.Inner.Config.Load()
	if !cfg.Mail.Enabled {
		return c.Status(fiber.StatusNotFound).SendString("Email login is disabled")
	}
	var req pb.EmailLoginRequest
	if err := protohttp.Read(c, &req); err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) {
			return err
		}
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request")
	}
	email, valid := core.NormalizeEmail(req.Email)
	if !valid || email == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid email address")
	}
	if err := mailqueue.ValidateManualMailRequest(c, state, email); err != nil {
		if errors.Is(err, mailqueue.ErrMailFloodDetected) {
			return nil
		}
		if errors.Is(err, mail.ErrRateLimited) {
			return c.Status(fiber.StatusTooManyRequests).SendString("Rate limit exceeded")
		}
		if errors.Is(err, mailqueue.ErrRecipientBlocked) || errors.Is(err, mailqueue.ErrMailAddressMalformed) {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid email address")
		}
		return err
	}
	language, err := state.GetDB().GetEmailLocale(email)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Service unavailable")
	}
	if language == "" {
		language = locale.FromHeader(c.Get(fiber.HeaderAcceptLanguage))
	}
	code, err := newEmailVerificationCode()
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Service unavailable")
	}
	ip := httpx.ExtractIP(c, &cfg.Server)
	job, _, err := mailqueue.Prepare(cfg.Mail, mailqueue.Request{
		To: email, Actor: "guest", Scene: "email_login", IP: ip, Manual: true,
		ExpiresAt: time.Now().Add(10 * time.Minute).UnixMilli(),
		Data:      mail.TemplateData{Locale: language, Code: code, URL: strings.TrimRight(cfg.Mail.PublicURL, "/") + "/login"},
	})
	if err == nil {
		_, err = state.GetDB().QueueEmailLogin(job, emailLoginHash(cfg.Mail.EncryptionKey, email, code), cfg.Mail.EncryptionKey, ip, cfg.Mail.ManualRate)
	}
	if err != nil {
		if errors.Is(err, mail.ErrRateLimited) {
			return c.Status(fiber.StatusTooManyRequests).SendString("Rate limit exceeded")
		}
		if errors.Is(err, core.ErrEmailCodeInvalid) {
			// To avoid account enumeration, return success even if account doesn't exist
			return protohttp.Write(c, pb.StatusOkSuccess())
		}
		return c.Status(fiber.StatusServiceUnavailable).SendString("Service unavailable")
	}
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func confirmEmailLogin(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	if err := legal.RequireConsent(c, state); err != nil {
		return err
	}
	cfg := state.Inner.Config.Load()
	if !cfg.Mail.Enabled {
		return c.Status(fiber.StatusNotFound).SendString("Email login is disabled")
	}
	var req pb.EmailLoginConfirmRequest
	if err := protohttp.Read(c, &req); err != nil {
		if errors.Is(err, fiber.ErrRequestEntityTooLarge) {
			return err
		}
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request")
	}
	email, valid := core.NormalizeEmail(req.Email)
	code := strings.TrimSpace(req.Code)
	if !valid || email == "" || len(code) != 8 {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid email or code")
	}

	hash := emailLoginHash(cfg.Mail.EncryptionKey, email, code)
	_, username, err := state.GetDB().ConfirmEmailLogin(email, hash, time.Now().UnixMilli())
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid verification code")
	}

	accessToken := state.GetTokenByName(username)
	if accessToken == nil {
		return c.Status(fiber.StatusNotFound).SendString("User not found")
	}
	if err := accountAccessError(accessToken); err != nil {
		return c.Status(fiber.StatusForbidden).SendString("Account suspended")
	}

	synthUser := buildSynthUser(accessToken)
	if err := issueBrowserSession(c, state, synthUser, "email_code"); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to issue session")
	}

	sessionToken, _ := c.Locals("current_session_id").(string)
	sessionDetails := CreateSessionDetailsForState(state, synthUser, sessionToken, CurrentSessionToken(c))
	return protohttp.Write(c, pbconv.FromSessionDetails(sessionDetails))
}
