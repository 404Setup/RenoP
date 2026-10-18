/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package settings

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"renop/internal/pbconv"
	"strings"
	"time"
	"unicode"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/cargo/docs"
	frontendservice "renop/internal/service/frontend"
	"renop/internal/service/gpg"
	"renop/internal/service/maven/javadocs"
	"renop/internal/service/proxy/outbound"
	"renop/internal/service/storage"
	"renop/internal/utils"
	"renop/pkg/securenet"
	"renop/pkg/sysmem"

	"github.com/404Setup/RenoP/pkg/pb"
)

func GetDomains(c fiber.Ctx) error {
	if !isManager(c) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	return protohttp.Write(c, &pb.SettingsDomainsResponse{
		Domains: []string{"server", "frontend", "captcha", "proxy", "storage", "oauth_providers", "super_teams", "publication_quota", "maven_domains", "cache", "mail", "registration", "updater", "traffic_limit", "ip_database"},
	})
}

func GetDomainSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	cfg := state.Inner.Config.Load()
	switch c.Params("name") {
	case "frontend":
		message := pbconv.FromFrontendConfig(cfg.Frontend)
		message.Legal = legalSettingsMessage(cfg.Legal)
		return protohttp.Write(c, message)
	case "server":
		return protohttp.Write(c, pbconv.FromServerConfig(cfg.Server, cfg.Database, cfg.AuditLog))
	case "proxy":
		return protohttp.Write(c, pbconv.FromProxyConfig(cfg.Proxy))
	case "traffic_limit":
		return getTrafficLimitSettings(c, state)
	case "storage":
		return protohttp.Write(c, pbconv.FromStorageConfig(cfg))
	case "updater":
		return protohttp.Write(c, pbconv.FromUpdaterConfig(cfg.Updater))
	case "super_teams":
		return protohttp.Write(c, pbconv.FromSuperTeamConfig(cfg.SuperTeams))
	case "publication_quota":
		return protohttp.Write(c, pbconv.FromPublicationQuotaConfig(cfg.PublicationQuota))
	case "captcha":
		return getCaptchaSettings(c, state)
	case "cache":
		return getCacheSettings(c, state)
	case "maven_domains":
		return protohttp.Write(c, pbconv.FromMavenDomainConfig(cfg.MavenDomains))
	case "index":
		return protohttp.Write(c, &pb.IndexDomainSettings{})
	default:
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}
}

func UpdateDomainSettings(c fiber.Ctx, state *core.AppState) error {
	if !isManager(c) {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}

	name := strings.Clone(c.Params("name"))
	var frontendMsg *pb.FrontendConfig
	var legalUpdate *config.LegalConfig
	var serverMsg *pb.ServerConfig
	var proxyMsg *pb.ProxyConfig
	var storageMsg *pb.StorageConfig
	var updaterMsg *pb.UpdaterConfig
	var superTeamsMsg *pb.SuperTeamConfig
	var publicationQuotaMsg *pb.PublicationQuotaConfig
	var mavenDomainsMsg *pb.MavenDomainConfig
	readConfig := func(msg proto.Message) error {
		limit := int64(protohttp.MaxRequestBodySize)
		if name == "frontend" {
			limit += 3 * config.MaxLegalDocumentBytes
		}
		if err := protohttp.ReadLimit(c, msg, limit); err != nil {
			if errors.Is(err, fiber.ErrRequestEntityTooLarge) {
				return err
			}
			return fiber.NewError(fiber.StatusBadRequest, "Bad Request")
		}
		return nil
	}

	switch name {
	case "frontend":
		msg := &pb.FrontendConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		legal := msg.Legal
		msg.Legal = nil
		metadataSize := proto.Size(msg)
		msg.Legal = legal
		if metadataSize > protohttp.MaxRequestBodySize {
			return fiber.ErrRequestEntityTooLarge
		}
		if msg.BackgroundUrl != "" {
			if err := validateBackgroundURL(msg.BackgroundUrl); err != nil {
				if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
					return c.Status(fiberErr.Code).SendString(fiberErr.Message)
				}
				return c.Status(fiber.StatusBadRequest).SendString(err.Error())
			}
		}
		fontPreset, valid := config.NormalizeFrontendFontPreset(msg.FontPreset)
		if !valid {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid frontend font preset")
		}
		msg.FontPreset = fontPreset
		msg.FontUrl = strings.TrimSpace(msg.FontUrl)
		if msg.FontUrl != "" {
			if err := validateFontURL(msg.FontUrl); err != nil {
				return c.Status(fiber.StatusBadRequest).SendString(err.Error())
			}
		}
		if msg.FontPreset == config.FrontendFontCustom && msg.FontUrl == "" {
			return c.Status(fiber.StatusBadRequest).SendString("Custom font URL is required")
		}
		if msg.Legal != nil {
			value, err := parseLegalSettings(msg.Legal)
			if err != nil {
				return cacheSettingsError(c, 400, "legal_settings_invalid")
			}
			legalUpdate = &value
		}
		frontendMsg = msg

	case "server":
		msg := &pb.ServerConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		if msg.Port == 0 || msg.Port > 65535 {
			return c.Status(fiber.StatusBadRequest).SendString("Port must be between 1 and 65535")
		}
		if msg.MaxActiveRequests == 0 {
			return c.Status(fiber.StatusBadRequest).SendString("Max active requests must be positive")
		}
		if msg.AvatarMaxSizeBytes != 0 && (msg.AvatarMaxSizeBytes < config.MinAvatarMaxSizeBytes ||
			msg.AvatarMaxSizeBytes > config.MaxAvatarMaxSizeBytes) {
			return c.Status(fiber.StatusBadRequest).SendString("Avatar size limit must be between 64 KiB and 16 MiB")
		}
		if msg.Database != nil {
			driver := strings.ToLower(strings.TrimSpace(msg.Database.Driver))
			if driver != "sqlite3" && driver != "sqlite" && driver != "mysql" && driver != "postgres" && driver != "postgresql" && driver != "pgx" && driver != "pg" && driver != "clickhouse" && driver != "ch" {
				return c.Status(fiber.StatusBadRequest).SendString("Invalid database driver")
			}
			if strings.TrimSpace(msg.Database.Dsn) == "" {
				return c.Status(fiber.StatusBadRequest).SendString("Database DSN must not be empty")
			}
		}
		if msg.Gpg != nil {
			keyServers, err := gpg.ValidateKeyServers(msg.Gpg.KeyServers)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).SendString(err.Error())
			}
			msg.Gpg.KeyServers = keyServers
		}
		serverMsg = msg

	case "proxy":
		msg := &pb.ProxyConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		candidate := config.ProxyConfig{}
		pbconv.ApplyProxyConfig(&candidate, msg)
		normalized, err := outboundproxy.NormalizeConfig(candidate)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		proxyMsg = pbconv.FromProxyConfig(normalized)

	case "storage":
		msg := &pb.StorageConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		if strings.TrimSpace(msg.StoragePath) == "" {
			return c.Status(fiber.StatusBadRequest).SendString("Storage path must not be empty")
		}
		if msg.MaxJavadocSizeMb <= 0 {
			return c.Status(fiber.StatusBadRequest).SendString("Max Javadocs size limit must be positive")
		}
		storageMsg = msg

	case "updater":
		msg := &pb.UpdaterConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		if msg.Channel != "release" && msg.Channel != "nightly" {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid channel")
		}
		if msg.Mode != "manual" && msg.Mode != "auto_check" && msg.Mode != "auto_install" && msg.Mode != "safe_install" {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid mode")
		}
		updaterMsg = msg

	case "super_teams":
		msg := &pb.SuperTeamConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		if msg.CreateLimit < 1 || msg.JoinLimit < 1 ||
			msg.CreateLimit > maxConfiguredSuperTeamLimit || msg.JoinLimit > maxConfiguredSuperTeamLimit {
			return c.Status(fiber.StatusBadRequest).SendString("Global team limits must be between 1 and 1000")
		}
		superTeamsMsg = msg

	case "publication_quota":
		msg := &pb.PublicationQuotaConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		candidate := pbconv.ToPublicationQuotaConfig(msg)
		if !validGlobalPublicationQuota(candidate) {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid publication quota settings")
		}
		publicationQuotaMsg = msg

	case "maven_domains":
		msg := &pb.MavenDomainConfig{}
		if err := readConfig(msg); err != nil {
			return err
		}
		candidate := pbconv.ToMavenDomainConfig(msg)
		if err := candidate.Validate(); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid Maven domain release period")
		}
		mavenDomainsMsg = msg

	case "traffic_limit":
		return putTrafficLimitSettings(c, state)

	case "index":
		return c.Status(fiber.StatusNotFound).SendString("Not found")

	default:
		return c.Status(fiber.StatusNotFound).SendString("Not found")
	}

	var storagePathChanged bool
	var newStoragePath string

	state.Inner.ConfigWriteLock.Lock()
	err := state.Inner.FileIndex.UpdateMetadataCallback(func() error {
		oldConfig := state.Inner.Config.Load()
		newConfig := oldConfig.DeepCopy()

		switch name {
		case "frontend":
			pbconv.ApplyFrontendConfig(&newConfig.Frontend, frontendMsg)
			if legalUpdate != nil {
				newConfig.Legal = legalUpdate.DeepCopy()
			}
			newConfig.Frontend = newConfig.Frontend.DeepCopy()
			frontendservice.RefreshIndexHTMLCache(&newConfig.Frontend)
		case "server":
			if serverMsg.AvatarMaxSizeBytes == 0 {
				serverMsg.AvatarMaxSizeBytes = oldConfig.Server.AvatarMaxSizeBytes
			}
			if serverMsg.AvatarTargetFormat == "" {
				serverMsg.AvatarTargetFormat = oldConfig.Server.AvatarTargetFormat
			}
			if serverMsg.AvatarCompressionTierA == 0 {
				serverMsg.AvatarCompressionTierA = oldConfig.Server.AvatarCompressionTierA
			}
			if serverMsg.AvatarCompressionTierB == 0 {
				serverMsg.AvatarCompressionTierB = oldConfig.Server.AvatarCompressionTierB
			}
			pbconv.ApplyServerConfig(&newConfig.Server, &newConfig.Database, &newConfig.AuditLog, serverMsg)
			newConfig.Server = newConfig.Server.DeepCopy()
			newConfig.GPG = newConfig.Server.GPG.DeepCopy()
		case "proxy":
			pbconv.ApplyProxyConfig(&newConfig.Proxy, proxyMsg)
			newConfig.Proxy = newConfig.Proxy.DeepCopy()
		case "storage":
			oldPath := oldConfig.StoragePath
			pbconv.ApplyStorageConfig(newConfig, storageMsg)
			if oldConfig.Runtime.Demo {
				newConfig.Runtime.DemoConfiguredStoragePath = newConfig.StoragePath
				newConfig.StoragePath = oldConfig.StoragePath
			}
			newConfig.StoragePath = strings.Clone(newConfig.StoragePath)
			newConfig.JavadocExtractPath = strings.Clone(newConfig.JavadocExtractPath)
			if !sameStoragePath(oldPath, newConfig.StoragePath) {
				unlock, lockErr := storage.AcquireGPGStoragePathChange(state)
				if lockErr != nil {
					if errors.Is(lockErr, storage.ErrGPGStoragePathChange) {
						return fiber.NewError(fiber.StatusConflict, lockErr.Error())
					}
					return lockErr
				}
				defer unlock()
				storagePathChanged = true
				newStoragePath = newConfig.StoragePath
			}
		case "updater":
			pbconv.ApplyUpdaterConfig(&newConfig.Updater, updaterMsg)
			newConfig.Updater = newConfig.Updater.DeepCopy()
		case "super_teams":
			newConfig.SuperTeams = pbconv.ToSuperTeamConfig(superTeamsMsg)
		case "publication_quota":
			newConfig.PublicationQuota = pbconv.ToPublicationQuotaConfig(publicationQuotaMsg)
		case "maven_domains":
			newConfig.MavenDomains = pbconv.ToMavenDomainConfig(mavenDomainsMsg)
		}

		if err := persistConfigSnapshot(newConfig); err != nil {
			return err
		}

		state.Inner.Config.Store(newConfig)
		if storagePathChanged {
			state.Inner.RepositoryCapacity.Invalidate("")
		}
		if !state.IsDemo() {
			storage.InitS3(newConfig)
			javadocs.InitJavadocs(newConfig)
			cargodocs.InitCargodocs(newConfig)
		}
		return nil
	})
	state.Inner.ConfigWriteLock.Unlock()

	if err != nil {
		if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
			return c.Status(fiberErr.Code).SendString(fiberErr.Message)
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
	}

	if storagePathChanged {
		onStoragePathChanged(state, newStoragePath)
	}

	user, op, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username:   user,
		Operator:   op,
		Action:     audit.ActionSettingsUpdate,
		Details:    "Updated domain settings (" + name + ")",
		AuthMethod: authMethod,
		SessionID:  sessionID,
		IP:         ip,
	})

	return c.Status(fiber.StatusOK).SendString("")
}

func isValidPublicIP(ip net.IP) bool {
	return utils.IsPublicIP(ip)
}

var errInvalidBackgroundWebP = errors.New("background is not a WebP image")

func validateExternalLinkURL(rawURL string) error {
	if strings.IndexFunc(rawURL, unicode.IsSpace) >= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL")
	}
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil || parsedURL.Host == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL")
	}
	if !strings.EqualFold(parsedURL.Scheme, "http") && !strings.EqualFold(parsedURL.Scheme, "https") {
		return fiber.NewError(fiber.StatusBadRequest, "URL must be http or https")
	}
	if parsedURL.User != nil {
		return fiber.NewError(fiber.StatusBadRequest, "URL must not contain credentials")
	}
	return nil
}

func validateFontURL(rawURL string) error {
	if len(rawURL) > 2048 || strings.IndexFunc(rawURL, unicode.IsSpace) >= 0 {
		return errors.New("font URL is invalid")
	}
	if strings.HasPrefix(rawURL, "/") && !strings.HasPrefix(rawURL, "//") {
		parsedURL, err := url.ParseRequestURI(rawURL)
		if err != nil || parsedURL.Host != "" || parsedURL.User != nil {
			return errors.New("font URL is invalid")
		}
		return nil
	}
	if err := validateExternalLinkURL(rawURL); err != nil {
		return errors.New("font URL must be a same-origin path or an http/https URL without credentials")
	}
	return nil
}

func validateBackgroundWebP(r io.Reader, maxSize int64) error {
	const signatureSize = 12
	if maxSize < signatureSize {
		return utils.ErrResponseTooLarge
	}

	var signature [signatureSize]byte
	if _, err := io.ReadFull(r, signature[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return errInvalidBackgroundWebP
		}
		return err
	}
	if signature[0] != 'R' || signature[1] != 'I' || signature[2] != 'F' || signature[3] != 'F' ||
		signature[8] != 'W' || signature[9] != 'E' || signature[10] != 'B' || signature[11] != 'P' {
		return errInvalidBackgroundWebP
	}

	remaining := maxSize - signatureSize
	written, err := io.Copy(io.Discard, io.LimitReader(r, remaining+1))
	if err != nil {
		return err
	}
	if written > remaining {
		return utils.ErrResponseTooLarge
	}
	return nil
}

var backgroundValidationClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
	Transport: securenet.HardenTransport(&http.Transport{
		TLSClientConfig:        utils.SecureTLSConfig(),
		DisableCompression:     true,
		DialContext:            securenet.DialContext(10*time.Second, 30*time.Second),
		MaxIdleConns:           10,
		MaxIdleConnsPerHost:    2,
		IdleConnTimeout:        30 * time.Second,
		TLSHandshakeTimeout:    10 * time.Second,
		ResponseHeaderTimeout:  15 * time.Second,
		MaxResponseHeaderBytes: 256 << 10,
	}),
}

func validateBackgroundURL(bgURL string) error {
	if !strings.HasPrefix(bgURL, "http://") && !strings.HasPrefix(bgURL, "https://") {
		return fiber.NewError(fiber.StatusBadRequest, "URL must be http or https")
	}

	parsedURL, err := url.Parse(bgURL)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL")
	}
	if parsedURL.User != nil {
		return fiber.NewError(fiber.StatusBadRequest, "URL must not contain credentials")
	}

	host := parsedURL.Hostname()
	if host == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL host")
	}
	ips, err := securenet.LookupIP(context.Background(), host)
	if err != nil || len(ips) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Could not resolve host")
	}

	var validIP net.IP
	for _, ip := range ips {
		if isValidPublicIP(ip) {
			validIP = append(net.IP(nil), ip...)
			break
		}
	}

	if validIP == nil {
		return fiber.NewError(fiber.StatusBadRequest, "URL points to an internal or private IP")
	}

	const maxBackgroundSize = 5 * 1024 * 1024
	req, err := http.NewRequestWithContext(securenet.WithPinnedIPs(context.Background(), host, validIP), http.MethodGet, bgURL, nil)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL")
	}
	// Reuse pooled connections on backgroundValidationClient.
	defer sysmem.ScheduleNetworkWorkingSetTrim()
	resp, err := backgroundValidationClient.Do(req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Failed to access background URL or returned non-success status")
	}
	defer utils.DiscardHTTPBody(resp.Body, resp.ContentLength)

	if resp.StatusCode != http.StatusOK {
		return fiber.NewError(fiber.StatusBadRequest, "Failed to access background URL or returned non-success status")
	}
	if resp.ContentLength > maxBackgroundSize {
		return fiber.NewError(fiber.StatusBadRequest, "Background image exceeds 5 MiB")
	}

	err = validateBackgroundWebP(resp.Body, maxBackgroundSize)
	if err != nil {
		if errors.Is(err, utils.ErrResponseTooLarge) {
			return fiber.NewError(fiber.StatusBadRequest, "Background image exceeds 5 MiB")
		}
		if errors.Is(err, errInvalidBackgroundWebP) {
			return fiber.NewError(fiber.StatusBadRequest, "Background URL must be a valid WebP image")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to read chunk")
	}
	return nil
}
