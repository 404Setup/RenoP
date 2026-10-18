/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package middleware provides shared Fiber request middleware.
package middleware

import (
	"errors"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/llxisdsh/pb"
	"golang.org/x/time/rate"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/service/auth"
	"renop/internal/service/captcha"
	"renop/pkg/ratelimit"
)

const (
	MaxAuthenticationFailures = 10
	MaxRequestsPerMinute      = 300
	MaxRequestsBurst          = 180
	maxIPLimiterEntries       = 10_000
)

type limiterEntry struct {
	limiter  *rate.Limiter
	lastSeen atomic.Int64
	denied   atomic.Int64
}

type IPLimiter struct {
	limiters pb.MapOf[string, *limiterEntry]
	overflow *rate.Limiter
	r        rate.Limit
	b        int
	count    atomic.Int64
}

func NewIPLimiter(r rate.Limit, b int) *IPLimiter {
	return &IPLimiter{
		overflow: rate.NewLimiter(r, b),
		r:        r,
		b:        b,
	}
}

func (i *IPLimiter) cleanup() int64 {
	if i == nil {
		return 0
	}
	nowUnix := time.Now().UnixNano()
	timeoutNano := (5 * time.Minute).Nanoseconds()

	var removed int64
	i.limiters.Range(func(key string, value *limiterEntry) bool {
		if nowUnix-value.lastSeen.Load() > timeoutNano {
			if _, deleted := i.limiters.LoadAndDelete(key); deleted {
				removed++
			}
		}
		return true
	})
	if removed > 0 {
		i.count.Add(-removed)
	}
	return removed
}

func (i *IPLimiter) getEntry(ip string) *limiterEntry {
	if value, exists := i.limiters.Load(ip); exists {
		return value
	}
	return nil
}

func (i *IPLimiter) GetLimiter(ip string) *rate.Limiter {
	nowUnix := time.Now().UnixNano()

	if value, exists := i.limiters.Load(ip); exists {
		value.lastSeen.Store(nowUnix)
		return value.limiter
	}

	newEntry := &limiterEntry{
		limiter: rate.NewLimiter(i.r, i.b),
	}
	newEntry.lastSeen.Store(nowUnix)

	value, loaded := i.limiters.LoadOrStore(ip, newEntry)

	if !loaded {
		if i.count.Add(1) > maxIPLimiterEntries {
			if _, deleted := i.limiters.LoadAndDelete(ip); deleted {
				i.count.Add(-1)
			}
			return i.overflow
		}
	} else {
		value.lastSeen.Store(nowUnix)
	}

	return value.limiter
}

var GlobalIPLimiter = NewIPLimiter(rate.Every(time.Minute/time.Duration(MaxRequestsPerMinute)), MaxRequestsBurst)

// PruneIPLimiters removes inactive global request limiters.
func PruneIPLimiters() int64 {
	return GlobalIPLimiter.cleanup()
}

func verifyTokenSecret(state *core.AppState, username, secret string) bool {
	token := state.GetTokenByName(strings.ToLower(username))
	if token == nil {
		return false
	}
	credential, err := auth.VerifyAccountCredential(state, token, secret)
	return err == nil && credential != nil
}

func isVerifiedAuthenticatedRequest(c fiber.Ctx, state *core.AppState) bool {
	authHeader := c.Get(fiber.HeaderAuthorization, "")
	if strings.HasPrefix(authHeader, "Session ") {
		return false
	}

	if authHeader == "" {
		if cookie := c.Cookies("renop_session"); cookie != "" {
			if state.GetSession(cookie) != nil {
				authHeader = "Session " + cookie
			}
		}
		if authHeader == "" {
			return false
		}
	}

	if authHeader == "" {
		return false
	}

	switch {
	case strings.HasPrefix(authHeader, "Session "):
		sessionID := strings.TrimPrefix(authHeader, "Session ")
		val := state.GetSession(sessionID)
		if val == nil {
			return false
		}
		if time.Now().UnixMilli()-val.LastActive.Load() > core.SessionIdleTimeoutMillis {
			return false
		}
		return true

	case strings.HasPrefix(authHeader, "Bearer "):
		bearer := strings.TrimPrefix(authHeader, "Bearer ")
		if before, after, ok := strings.Cut(bearer, ":"); ok {
			if before == "" {
				return false
			}
			return verifyTokenSecret(state, before, after)
		}
		if bearer == "" {
			return false
		}
		credential, err := auth.VerifyBearerCredential(state, bearer)
		return err == nil && credential != nil

	case strings.HasPrefix(authHeader, "Basic "):
		decoded, err := httpx.DecodeB64(strings.TrimPrefix(authHeader, "Basic "))
		if err != nil {
			return false
		}
		decodedStr := string(decoded)
		idx := strings.IndexByte(decodedStr, ':')
		if idx <= 0 {
			return false
		}
		return verifyTokenSecret(state, decodedStr[:idx], decodedStr[idx+1:])
	}

	return false
}

func isFrontendShellOrAssetPath(reqPath string) bool {
	cleaned := path.Clean(reqPath)
	if cleaned == "/" ||
		cleaned == "/index.html" ||
		strings.HasPrefix(cleaned, "/assets/") ||
		strings.HasPrefix(cleaned, "/js/") ||
		strings.HasPrefix(cleaned, "/css/") ||
		strings.HasPrefix(cleaned, "/svg/") {
		return true
	}
	if after, ok := strings.CutPrefix(cleaned, "/user/"); ok {
		remainder := after
		separator := strings.IndexByte(remainder, '/')
		if separator < 0 {
			return remainder != ""
		}
		if separator == 0 {
			return false
		}
		rest := remainder[separator+1:]
		if section, ok := strings.CutPrefix(rest, "settings/"); ok {
			return section != "" && !strings.Contains(section, "/")
		}
		if strings.Contains(rest, "/") {
			return false
		}
		return rest == "edit" || rest == "settings" || rest == "packages" || rest == "teams" ||
			rest == "maven" || rest == "cargo" || rest == "docker" || rest == "npm"
	}
	if cleaned == "/statistics" ||
		cleaned == "/dashboard" || cleaned == "/dashboard/network" || cleaned == "/dashboard/statistics" ||
		cleaned == "/dashboard/traffic-cards" || cleaned == "/dashboard/traffic-cards/create" ||
		cleaned == "/dashboard/traffic-cards/status" || cleaned == "/dashboard/traffic-logs" ||
		cleaned == "/storage" || cleaned == "/database" || cleaned == "/users" ||
		cleaned == "/repositories" || cleaned == "/settings" {
		return true
	}
	if cardID, ok := strings.CutPrefix(cleaned, "/dashboard/traffic-cards/status/"); ok {
		return cardID != "" && !strings.Contains(cardID, "/")
	}
	if domain, ok := strings.CutPrefix(cleaned, "/settings/"); ok {
		return domain != "" && !strings.Contains(domain, "/")
	}
	if cleaned == "/account/login" || cleaned == "/account/recovery" || cleaned == "/account/forgot-password" ||
		cleaned == "/account/register" || cleaned == "/account/registration" || cleaned == "/account/applications" ||
		cleaned == "/account/tickets" || cleaned == "/account/reviews" || cleaned == "/account/teams" ||
		cleaned == "/account/maven-domains" {
		return true
	}
	for _, prefix := range [...]string{"/account/teams/", "/account/maven-domains/"} {
		if after, ok := strings.CutPrefix(cleaned, prefix); ok {
			remainder := after
			return remainder != "" && !strings.Contains(remainder, "/")
		}
	}
	return false
}

func AnomalyMiddleware(state *core.AppState) fiber.Handler {
	// Dependency resolution needs a larger burst than interactive APIs, but login is no exemption.
	return anomalyMiddleware(state, ratelimit.New(rate.Limit(20), 240, maxIPLimiterEntries))
}

func anomalyMiddleware(state *core.AppState, downloads *ratelimit.Gate) fiber.Handler {
	return func(c fiber.Ctx) error {
		cfg := state.Inner.Config.Load()

		maxActive := uint64(cfg.Server.MaxActiveRequests)
		if maxActive > 0 {
			active := state.Inner.ActiveRequests.Add(1)
			if active > maxActive {
				state.Inner.ActiveRequests.Add(^uint64(0))
				c.Set(fiber.HeaderConnection, "close")
				return c.SendStatus(fiber.StatusServiceUnavailable)
			}
			defer state.Inner.ActiveRequests.Add(^uint64(0))
		} else {
			state.Inner.ActiveRequests.Add(1)
			defer state.Inner.ActiveRequests.Add(^uint64(0))
		}

		ip := httpx.ExtractIP(c, &cfg.Server)
		isDownload := repositoryRead(c.Method(), c.Path(), cfg)
		if isDownload {
			if delay := downloads.Allow(ratelimit.NetworkKey(ip)); delay > 0 {
				if cfg.Captcha.EffectiveScope(config.CaptchaAntiAbuse) != "" {
					if err := captcha.Require(c, state, config.CaptchaAntiAbuse); err != nil {
						return err
					}
				} else {
					return downloadRateResponse(c, delay)
				}
			}
		}
		if db := state.GetDB(); db != nil {
			banned, err := db.IsIPBanned(ip)
			if err != nil {
				return c.SendStatus(fiber.StatusServiceUnavailable)
			}
			if banned {
				c.Set(fiber.HeaderCacheControl, "no-store")
				c.Set("X-Renop-Error-Code", "IP_BANNED")
				return c.SendStatus(fiber.StatusForbidden)
			}
		}
		if (c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead) && isFrontendShellOrAssetPath(c.Path()) {
			return c.Next()
		}

		if state.Inner.AnomalyFailures != nil && state.Inner.AnomalyFailures.Count(ip) >= MaxAuthenticationFailures {
			if state.Inner.AnomalyFailures.Count(ip) >= 2*MaxAuthenticationFailures {
				_ = c.Drop()
				return nil
			}
			if cfg.Captcha.EffectiveScope(config.CaptchaAntiAbuse) != "" {
				if err := captcha.Require(c, state, config.CaptchaAntiAbuse); err != nil {
					return err
				}
			} else {
				c.Set(fiber.HeaderConnection, "close")
				return c.SendStatus(fiber.StatusForbidden)
			}
		}

		verifiedAuthentication := isVerifiedAuthenticatedRequest(c, state)
		if !verifiedAuthentication && !isDownload {
			key := ratelimit.NetworkKey(ip)
			limiter := GlobalIPLimiter.GetLimiter(key)
			if !limiter.Allow() {
				if entry := GlobalIPLimiter.getEntry(key); entry != nil && entry.denied.Add(1) >= 20 {
					_ = c.Drop()
					return nil
				}
				if cfg.Captcha.EffectiveScope(config.CaptchaAntiAbuse) != "" {
					if err := captcha.Require(c, state, config.CaptchaAntiAbuse); err != nil {
						return err
					}
				} else {
					c.Set(fiber.HeaderConnection, "close")
					return c.SendStatus(fiber.StatusTooManyRequests)
				}
			} else if entry := GlobalIPLimiter.getEntry(key); entry != nil {
				entry.denied.Store(0)
			}
		}

		err := c.Next()
		status := c.Response().StatusCode()
		if err != nil {
			if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
				status = fiberErr.Code
			}
		}

		if !verifiedAuthentication && (status == fiber.StatusUnauthorized || status == fiber.StatusForbidden) {
			authHeader := c.Get(fiber.HeaderAuthorization, "")
			cookie := c.Cookies("renop_session", "")
			isAuthMutation := (c.Method() == fiber.MethodPost || c.Method() == fiber.MethodPut || c.Method() == fiber.MethodPatch) &&
				(strings.HasPrefix(c.Path(), "/api/auth/") || strings.HasPrefix(c.Path(), "/api/token/"))
			hasCredentials := authHeader != "" || cookie != ""
			// Only count as anomaly failure when authentication credentials were provided and failed,
			// or when attempting an active auth mutation (e.g. POST to login/mfa/recovery).
			// Unauthenticated guest requests (such as GET /api/auth/me during page loads/transitions)
			// receiving 401 challenges must never trigger IP anomaly failure counting.
			if (hasCredentials || isAuthMutation) && state.Inner.AnomalyFailures != nil {
				state.Inner.AnomalyFailures.Increment(ip)
			}
		}

		return err
	}
}
