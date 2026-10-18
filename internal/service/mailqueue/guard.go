/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package mailqueue

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/time/rate"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/internal/service/captcha"
	"renop/pkg/ratelimit"

	"github.com/404Setup/RenoP/pkg/pb"
)

const (
	// MaxManualMailRequestBodySize limits manual mail payloads to prevent buffer bloat.
	MaxManualMailRequestBodySize = 4096
	// MaxEmailLength bounds email address length per RFC 5321.
	MaxEmailLength = 254
)

// manualMailFloodGate bounds manual mail triggers per network key.
var manualMailFloodGate = ratelimit.New(rate.Every(time.Second), 10, 10_000)

var (
	ErrMailAddressMalformed = errors.New("mail address malformed")
	ErrMailFloodDetected    = errors.New("suspected mail flood ddos")
)

// ValidateManualMailRequest verifies mail enablement, rate limits, anti-DDoS checks, captcha, and email validity.
// Malicious floods (suspected DDoS) immediately drop the underlying connection via c.Drop().
func ValidateManualMailRequest(c fiber.Ctx, state *core.AppState, email string) error {
	cfg := state.Inner.Config.Load()
	if !cfg.Mail.Enabled {
		return ErrDisabled
	}

	ip := httpx.ExtractIP(c, &cfg.Server)
	netKey := ratelimit.NetworkKey(ip)

	// Check manual mail flood gate.
	delay := manualMailFloodGate.Allow(netKey)
	if delay > 0 {
		// If severe flood (> 10s wait indicates aggressive flood / DDoS attempt)
		if delay > 10*time.Second {
			_ = c.Drop()
			return ErrMailFloodDetected
		}
		return mail.ErrRateLimited
	}

	// Captcha verification
	if cfg.Captcha.EffectiveScope(config.CaptchaManualMail) != "" {
		if err := captcha.Require(c, state, config.CaptchaManualMail); err != nil {
			return err
		}
	}

	// Validate target email if provided
	if email != "" {
		if len(email) > MaxEmailLength {
			return ErrMailAddressMalformed
		}
		if strings.ContainsAny(email, "\r\n\x00\t") {
			return ErrMailAddressMalformed
		}
		addr, err := mail.Address(email)
		if err != nil {
			return ErrMailAddressMalformed
		}
		if !cfg.Mail.Allows(addr) {
			return ErrRecipientBlocked
		}
	}

	return nil
}

// WriteReceipt writes a durable mail receipt strictly using binary protobuf without JSON fallback.
func WriteReceipt(c fiber.Ctx, receipt Receipt) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.WriteStatus(c, fiber.StatusAccepted, &pb.MailReceipt{
		Id:     receipt.ID,
		Status: receipt.Status,
		Ticket: receipt.Ticket,
	})
}
