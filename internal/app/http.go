/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package app

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/maven"
	"renop/internal/service/status"
	"renop/internal/service/token"
	"renop/pkg/containerenv"
	"renop/pkg/daemon"
	"renop/pkg/sysmem"
)

func init() {
	fasthttp.SetBodySizePoolLimit(64*1024, 64*1024)
}

// Run dispatches one-shot CLI subcommands or starts the RenoP HTTP server.
func Run(args []string) {
	if err := verifySelfSignature(); err != nil {
		fmt.Fprintf(os.Stderr, "Executable signature verification failed: %v\n", err)
		os.Exit(1)
	}
	if isVersionCommand(args) {
		handled, err := handleCLICommand(args, os.Stdin, os.Stdout)
		logCommandErrorAndExit(err)
		if handled {
			return
		}
	}

	sysmem.InitMemoryTuning()
	if containerenv.IsContainer() {
		log.Print("Container runtime detected; manage updates and restarts through the container image")
	}

	if handled, err := handleCLICommand(args, os.Stdin, os.Stdout); handled {
		logCommandErrorAndExit(err)
		return
	}

	options, err := ParseOptions(args)
	if err != nil {
		log.Fatal(err)
	}

	if daemon.IsWindowsService() {
		if err := daemon.RunWindowsService(func() { startServer(options) }); err != nil {
			log.Fatalf("Windows service error: %v", err)
		}
		return
	}

	startServer(options)
}

func startServer(options Options) {
	state, bootContext := Initialize(options)
	services, err := StartServices(state, bootContext)
	if err != nil {
		log.Fatalf("Failed to start background services: %v", err)
	}
	cfg := state.Inner.Config.Load()
	status.InitDebugMode(cfg.Server.DebugMode && !state.IsDemo())

	opChan, tokenDone := startTokenRuntime(state, cfg)

	app := newHTTPApp(state, cfg)
	registerRoutes(app, state, cfg, opChan)

	err = serveAndWait(app, cfg, options)

	close(opChan)
	<-tokenDone

	if closeErr := services.Close(); closeErr != nil {
		log.Printf("Failed to stop background services cleanly: %v", closeErr)
	}
	if db, ok := state.GetDB().(io.Closer); ok {
		if closeErr := db.Close(); closeErr != nil {
			log.Printf("Failed to close database cleanly: %v", closeErr)
		}
	}
	if err != nil {
		log.Fatal(err)
	}
}

func startTokenRuntime(state *core.AppState, cfg *config.Config) (chan token.TokenOp, <-chan struct{}) {
	opChan := make(chan token.TokenOp, 100)
	tokenDone := make(chan struct{})
	go func() {
		defer close(tokenDone)
		token.StartTokenConsumer(state, opChan)
	}()
	if err := token.AutoRegisterAdmin(state, opChan); err != nil {
		log.Fatalf("Failed to auto-register administrator: %v", err)
	}
	for repository, repo := range cfg.Maven.Repositories {
		if !state.IsDemo() && repo != nil && repo.NormalizedFormat() == config.RepositoryFormatMaven {
			if err := maven.UpgradeLegacyRepository(state, repository); err != nil {
				log.Printf("Failed to upgrade legacy Maven repository %s: %v", repository, err)
			}
		}
	}
	return opChan, tokenDone
}

func resolveUnixSocket(options Options, cfg *config.Config) string {
	unixSocket := options.UnixSocket
	if unixSocket == "" {
		unixSocket = os.Getenv("RENOP_UNIX_SOCKET")
	}
	if unixSocket == "" && cfg.Server.UnixSocket != "" {
		unixSocket = cfg.Server.UnixSocket
	}
	if unixSocket == "" && strings.HasPrefix(cfg.Server.Host, "unix:") {
		unixSocket = cfg.Server.Host
	}
	return unixSocket
}

func serveAndWait(app *fiber.App, cfg *config.Config, options Options) error {
	shutdownContext, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	shutdownDone := make(chan error, 1)
	app.Hooks().OnPostShutdown(func(err error) error {
		shutdownDone <- err
		return nil
	})
	listenConfig := fiber.ListenConfig{GracefulContext: shutdownContext, ShutdownTimeout: 20 * time.Second}

	var err error
	if unixSocket := resolveUnixSocket(options, cfg); unixSocket != "" {
		socketPath := strings.TrimPrefix(unixSocket, "unix:")
		_ = os.Remove(socketPath)
		defer os.Remove(socketPath)
		ln, listenErr := net.Listen("unix", socketPath)
		if listenErr != nil {
			return listenErr
		}
		_ = os.Chmod(socketPath, 0o770)
		log.Printf("Listening on unix://%s", socketPath)
		err = app.Listener(status.WrapListener(ln), listenConfig)
	} else {
		var listenAddr string
		if cfg.Server.Host == "" || cfg.Server.Host == "0.0.0.0" || cfg.Server.Host == "::" {
			listenAddr = fmt.Sprintf(":%d", cfg.Server.Port)
		} else {
			listenAddr = net.JoinHostPort(cfg.Server.Host, strconv.Itoa(int(cfg.Server.Port)))
		}
		displayAddr := listenAddr
		if strings.HasPrefix(displayAddr, ":") {
			displayAddr = "0.0.0.0" + displayAddr
		}
		ln, listenErr := net.Listen("tcp", listenAddr)
		if listenErr != nil {
			return listenErr
		}
		wrapped := status.WrapListener(ln)
		if cfg.Server.SslEnabled {
			cert, certErr := tls.LoadX509KeyPair(cfg.Server.SslCertPath, cfg.Server.SslKeyPath)
			if certErr != nil {
				_ = wrapped.Close()
				return certErr
			}
			tlsCfg := &tls.Config{
				Certificates: []tls.Certificate{cert},
				MinVersion:   tls.VersionTLS12,
			}
			log.Printf("Listening on https://%s", displayAddr)
			err = app.Listener(tls.NewListener(wrapped, tlsCfg), listenConfig)
		} else {
			log.Printf("Listening on http://%s", displayAddr)
			err = app.Listener(wrapped, listenConfig)
		}
	}

	if shutdownContext.Err() != nil {
		// Serve returns when listeners close, before in-flight handlers finish draining.
		if shutdownErr := <-shutdownDone; shutdownErr != nil {
			log.Fatalf("HTTP shutdown did not finish cleanly: %v", shutdownErr)
		}
	}
	return err
}
