/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package ipquery

import (
	"io"
	"strings"

	"github.com/gofiber/fiber/v3"

	"renop/internal/httpx/protohttp"
	"renop/internal/service/auth"
	"renop/pkg/locale"

	"github.com/404Setup/RenoP/pkg/pb"
)

func SetupRoutes(router fiber.Router, svc *Service) {
	if router == nil || svc == nil {
		return
	}

	// Public / authenticated IP query endpoint
	router.Get("/ip-query/:ip", auth.RequireManager, func(c fiber.Ctx) error {
		ip := strings.TrimSpace(c.Params("ip"))
		if ip == "" {
			return fiber.NewError(fiber.StatusBadRequest, "Missing IP parameter")
		}

		resp, err := svc.QueryIPLanguage(c.Context(), ip, locale.FromHeader(c.Get(fiber.HeaderAcceptLanguage)))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		return protohttp.Write(c, resp)
	})

	// Settings endpoints (manager only)
	settings := router.Group("/settings/ip-database")

	settings.Get("", func(c fiber.Ctx) error {
		user := auth.GetUser(c)
		if user == nil || !user.IsManager() {
			return fiber.NewError(fiber.StatusForbidden, "Forbidden")
		}
		return protohttp.Write(c, svc.GetConfigPb())
	})

	settings.Put("", func(c fiber.Ctx) error {
		user := auth.GetUser(c)
		if user == nil || !user.IsManager() {
			return fiber.NewError(fiber.StatusForbidden, "Forbidden")
		}

		var req pb.IPDatabaseConfig
		if err := protohttp.Read(c, &req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		if err := svc.UpdateSettings(&req); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return protohttp.Write(c, svc.GetConfigPb())
	})

	settings.Post("/mmdb", func(c fiber.Ctx) error {
		user := auth.GetUser(c)
		if user == nil || !user.IsManager() {
			return fiber.NewError(fiber.StatusForbidden, "Forbidden")
		}

		fileHeader, err := c.FormFile("file")
		if err != nil {
			fileHeader, err = c.FormFile("mmdb")
			if err != nil {
				return fiber.NewError(fiber.StatusBadRequest, "No file provided in form-data ('file' or 'mmdb')")
			}
		}

		file, err := fileHeader.Open()
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Failed to read uploaded file")
		}
		defer file.Close()

		data, err := io.ReadAll(io.LimitReader(file, (256<<20)+1))
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to read file data")
		}
		if len(data) > 256<<20 {
			return fiber.ErrRequestEntityTooLarge
		}

		if err := svc.UploadMMDB(fileHeader.Filename, data); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		return protohttp.Write(c, svc.GetConfigPb())
	})
}
