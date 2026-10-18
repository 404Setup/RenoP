/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

//go:build demo

package app

import (
	"context"
	"errors"
	"flag"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/demo"
	"renop/internal/service/frontend"
)

func registerDemoFlags(flags *flag.FlagSet, options *Options) {
	flags.BoolVar(&options.Demo, "demo", false, "serve read-only preset data")
	flags.BoolVar(&options.DemoTemporary, "demo-temp", false, "allow demo settings and repository definitions to be saved")
}

func validateDemoOptions(options Options) error {
	if options.DemoTemporary && !options.Demo {
		return errors.New("--demo-temp requires --demo")
	}
	return nil
}

func demoHelpLines() []string {
	return []string{
		"  renop --demo          Start with read-only demonstration data",
		"  renop --demo --demo-temp  Allow demonstration settings and repository definitions to be configured",
	}
}

func initializeDemo(options Options) (*core.AppState, BootstrapContext, bool) {
	if !options.Demo {
		return nil, BootstrapContext{}, false
	}
	state, err := demo.Open(demo.Options{
		Enabled:    true,
		Temporary:  options.DemoTemporary,
		UpdateUUID: options.UpdateUUID,
		UnixSocket: options.UnixSocket,
	})
	if err != nil {
		log.Fatalf("Demo initialization failed: %v", err)
	}
	if options.UpdateUUID {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		updated, err := state.GetDB().MigrateLegacyUUIDs(ctx)
		cancel()
		if err != nil {
			log.Fatalf("Demo UUID migration failed: %v", err)
		}
		log.Printf("Demo UUID migration completed: %d record(s) migrated to compact IDs", updated)
	}
	cfg := state.Inner.Config.Load()
	frontend.RefreshIndexHTMLCache(&cfg.Frontend)
	return state, BootstrapContext{ConfigPath: cfg.Runtime.SettingsDatabase}, true
}

func mountDemoHandler(app *fiber.App, state *core.AppState) {
	if state.IsDemo() {
		app.Use(demo.Middleware(state))
	}
	app.Get("/api/demo", func(c fiber.Ctx) error { return demo.Info(c, state) })
}
