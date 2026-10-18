/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

func TestCloudflarePrefetchMiddleware(t *testing.T) {
	app := fiber.New()
	app.Use(CloudflarePrefetchMiddleware())
	app.Get("/resource", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	app.Post("/resource", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// GET with prefetch header is admitted and sets Vary header
	req := httptest.NewRequest(http.MethodGet, "/resource", nil)
	req.Header.Set("Sec-Purpose", "prefetch")
	res, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, res.Header.Get("Vary"), "Sec-Purpose")
	_ = res.Body.Close()

	// GET with cf-prefetch is admitted
	req = httptest.NewRequest(http.MethodGet, "/resource", nil)
	req.Header.Set("cf-prefetch", "1")
	res, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	_ = res.Body.Close()

	// POST with prefetch header is rejected (idempotency guard)
	req = httptest.NewRequest(http.MethodPost, "/resource", nil)
	req.Header.Set("Purpose", "prefetch")
	res, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
	_ = res.Body.Close()
}
