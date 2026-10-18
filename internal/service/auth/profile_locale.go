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

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/pkg/locale"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/gofiber/fiber/v3"
)

func accountLocale(c fiber.Ctx, state *core.AppState) error {
	setPrivateResponseHeaders(c)
	user, err := requireAccountSession(c)
	if err != nil {
		return accountSessionError(c, err)
	}
	session := c.Locals("current_session_id").(string)
	if c.Cookies(sessionCookieName) != session {
		return accountSessionError(c, fiber.ErrForbidden)
	}
	if c.Method() == fiber.MethodGet {
		profile, err := state.GetDB().GetUserProfile(user.Username)
		if err != nil {
			return c.SendStatus(fiber.StatusServiceUnavailable)
		}
		return protohttp.Write(c, &pb.UserProfileLocaleResponse{
			UserId:   profile.UserID,
			Username: profile.Username,
			Locale:   locale.Match(profile.Locale),
		})
	}
	var request pb.UpdateUserProfileLocaleRequest
	if err := protohttp.Read(c, &request); err != nil {
		return err
	}
	err = state.GetDB().SetUserLocale(user.Username, session, request.Locale, request.UserId)
	if errors.Is(err, core.ErrUserProfileNotFound) {
		return c.SendStatus(fiber.StatusForbidden)
	}
	if errors.Is(err, locale.ErrUnsupported) {
		return passwordResetError(c, 400, "ACCOUNT_LOCALE_INVALID")
	}
	if errors.Is(err, core.ErrEmailCodeInvalid) || errors.Is(err, core.ErrAccountDeleted) {
		return c.SendStatus(fiber.StatusUnauthorized)
	}
	if err != nil {
		return c.SendStatus(fiber.StatusServiceUnavailable)
	}
	if s := state.GetSession(session); s != nil {
		newFingerprint := requestEnvironment(c, state)
		s.BoundEnvironment.Store(&newFingerprint)
		s.Environment = newFingerprint
		if db, ok := state.GetDB().(interface {
			UpdateSessionEnvironment(string, string) error
		}); ok && !state.IsDemo() {
			_ = db.UpdateSessionEnvironment(session, newFingerprint)
		}
	}
	return protohttp.Write(c, &pb.UserProfileLocaleResponse{
		UserId:   request.UserId,
		Username: user.Username,
		Locale:   locale.Match(request.Locale),
	})
}
