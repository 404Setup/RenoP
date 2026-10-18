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
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"renop/internal/httpx/protohttp"

	"github.com/404Setup/RenoP/pkg/pb"
)

func TestWriteReceiptStrictlyUsesProtobufWithoutJSONFallback(t *testing.T) {
	app := fiber.New()
	app.Post("/test/receipt", func(c fiber.Ctx) error {
		return WriteReceipt(c, Receipt{
			ID:     "msg-12345",
			Status: "queued",
			Ticket: "ticket-abcdef",
		})
	})

	testCases := []struct {
		name   string
		accept string
	}{
		{name: "no accept header", accept: ""},
		{name: "protobuf accept header", accept: protohttp.ContentType},
		{name: "explicit json accept header must still return protobuf", accept: fiber.MIMEApplicationJSON},
		{name: "wildcard accept header", accept: "*/*"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/test/receipt", nil)
			if tc.accept != "" {
				req.Header.Set(fiber.HeaderAccept, tc.accept)
			}
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, fiber.StatusAccepted, resp.StatusCode)
			require.Equal(t, protohttp.ContentType, resp.Header.Get(fiber.HeaderContentType))

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			var receipt pb.MailReceipt
			require.NoError(t, proto.Unmarshal(body, &receipt))
			require.Equal(t, "msg-12345", receipt.GetId())
			require.Equal(t, "queued", receipt.GetStatus())
			require.Equal(t, "ticket-abcdef", receipt.GetTicket())
		})
	}
}
