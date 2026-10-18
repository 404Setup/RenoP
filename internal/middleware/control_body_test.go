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
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"renop/internal/httpx/protohttp"
)

type countedControlBody struct {
	reader io.Reader
	read   int
	closed bool
}

func (body *countedControlBody) Read(destination []byte) (int, error) {
	count, err := body.reader.Read(destination)
	body.read += count
	return count, err
}

func (body *countedControlBody) Close() error {
	body.closed = true
	return nil
}

func TestControlBodyBoundsKnownAndUnknownStreams(t *testing.T) {
	for _, contentLength := range []int{-1, protohttp.MaxRequestBodySize + 1} {
		t.Run("length="+strconv.Itoa(contentLength), func(t *testing.T) {
			body := &countedControlBody{reader: bytes.NewReader(bytes.Repeat([]byte("x"), protohttp.MaxRequestBodySize+1))}
			app := fiber.New()
			app.Use(func(context fiber.Ctx) error {
				context.Request().SetBodyStream(body, contentLength)
				return context.Next()
			})
			app.Use(ControlBodyMiddleware())
			called := false
			app.Put("/api/auth/profile", func(context fiber.Ctx) error {
				called = true
				return context.SendStatus(http.StatusNoContent)
			})
			response, err := app.Test(httptest.NewRequest(http.MethodPut, "/api/auth/profile", nil))
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			require.Equal(t, http.StatusRequestEntityTooLarge, response.StatusCode)
			require.False(t, called)
			require.True(t, body.closed)
			if contentLength > 0 {
				require.Zero(t, body.read)
			} else {
				require.Equal(t, protohttp.MaxRequestBodySize+1, body.read)
			}
		})
	}
}

func TestControlBodyPreservesPayloadAndRouteOwnedUploadStreams(t *testing.T) {
	for _, test := range []struct {
		method string
		path   string
		stream bool
	}{
		{http.MethodPut, "/api/auth/profile", false},
		{http.MethodPut, "/api/settings/legal", false},
		{http.MethodPut, "/API/SETTINGS/LEGAL/", false},
		{http.MethodPut, "/api/settings/domain/server", false},
		{http.MethodPost, "/api/auth/profile/security/verify", false},
		{http.MethodPut, "/api/auth/profile/avatar", true},
		{http.MethodPost, "/api/updater/upload", true},
		{http.MethodPost, "/api/settings/ip-database/mmdb", true},
		{http.MethodPut, "/api/upload/chunked/identifier/0", true},
		{http.MethodPost, "/api/upload/chunked/identifier/complete", false},
		{http.MethodPut, "/repository/artifact", true},
	} {
		t.Run(test.method+test.path, func(t *testing.T) {
			payload := []byte("retained-request-payload")
			if test.path == "/api/settings/legal" || test.path == "/API/SETTINGS/LEGAL/" || test.path == "/api/settings/domain/server" || test.path == "/api/auth/profile/security/verify" {
				payload = bytes.Repeat([]byte("x"), protohttp.MaxRequestBodySize+1)
			}
			app := fiber.New()
			app.Use(func(context fiber.Ctx) error {
				context.Request().SetBodyStream(bytes.NewReader(payload), -1)
				return context.Next()
			})
			app.Use(ControlBodyMiddleware())
			app.All(test.path, func(context fiber.Ctx) error {
				require.Equal(t, test.stream, context.Request().BodyStream() != nil)
				require.Equal(t, payload, context.Body())
				return context.SendStatus(http.StatusNoContent)
			})
			response, err := app.Test(httptest.NewRequest(test.method, test.path, nil))
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			require.Equal(t, http.StatusNoContent, response.StatusCode)
		})
	}
}
