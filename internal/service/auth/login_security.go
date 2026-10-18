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
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"net/url"
	"renop/internal/pbconv"
	"renop/pkg/hex"
	"strings"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/gofiber/fiber/v3"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/mail"
	"renop/internal/security"
	"renop/internal/service/mailqueue"
	"renop/pkg/ratelimit"

	"github.com/404Setup/RenoP/pkg/pb"

	"golang.org/x/time/rate"
)

var errLoginApprovalRequired = errors.New("login approval required")

type loginSecurityDB interface {
	GetLoginSecurity(string) (*security.LoginProfile, error)
	UpdateLoginSecurity(string, func(*security.LoginProfile) error) error
	SetAPITokenIPPolicy(string, string, string, *security.IPPolicy) error
}

type locationService interface {
	QueryIP(context.Context, string) (*pb.IPQueryResponse, error)
}

func extractClientInfo(c fiber.Ctx) security.ClientInfo {
	if c == nil {
		return security.ClientInfo{}
	}
	return security.ParseClientInfo(
		c.Get(fiber.HeaderUserAgent, "Unknown"),
		c.Get("Sec-CH-UA"),
		c.Get("Sec-CH-UA-Mobile"),
		c.Get("Sec-CH-UA-Platform"),
		c.Get("Sec-CH-UA-Platform-Version"),
		c.Get("Sec-CH-UA-Arch"),
		c.Get("Sec-CH-UA-Bitness"),
		c.Get("Sec-CH-UA-Model"),
	)
}

func requestEnvironment(c fiber.Ctx, state *core.AppState) string {
	language, languages := c.Get(fiber.HeaderAcceptLanguage), c.Get(fiber.HeaderAcceptLanguage)
	if values, err := url.ParseQuery(c.Cookies("renop_environment")); err == nil {
		if value := values.Get("language"); value != "" {
			language = value
		}
		if value := values.Get("languages"); value != "" {
			languages = value
		}
	}
	clientInfo := extractClientInfo(c)
	return security.FingerprintWithHints(
		c.Get("X-Renop-Display-Language", language),
		c.Get("X-Renop-Languages", languages),
		c.Get(fiber.HeaderUserAgent, "Unknown"),
		extractClientIP(state, c),
		clientInfo,
	)
}

func lookupLocation(c fiber.Ctx, state *core.AppState) (security.Location, error) {
	ip := extractClientIP(state, c)
	location := security.Location{IP: ip}
	if state != nil && state.Inner != nil {
		service, ok := state.Inner.IPQueryService.(locationService)
		if !ok {
			return location, nil
		}
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()
		response, err := service.QueryIP(ctx, ip)
		if err != nil {
			return location, err
		}
		location = pbconv.LocationFromMessage(response)
		location.IP = ip
	}
	return location, nil
}

func loginApprovalLink(publicURL, username, challenge string) (string, error) {
	base, err := url.Parse(strings.TrimSpace(publicURL))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return "", errors.New("invalid public URL for login approval")
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/account/login-approval"
	base.RawPath = ""
	base.RawQuery = ""
	base.Fragment = url.Values{"account": {username}, "challenge": {challenge}}.Encode()
	return base.String(), nil
}

func removeLoginChallenge(db loginSecurityDB, username, challenge string) {
	_ = db.UpdateLoginSecurity(username, func(profile *security.LoginProfile) error {
		for index, pending := range profile.Challenges {
			if pending.Hash == loginChallengeHash(challenge) {
				profile.Challenges = append(profile.Challenges[:index], profile.Challenges[index+1:]...)
				break
			}
		}
		return nil
	})
}

func loginChallengeHash(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func prepareLoginSecurity(c fiber.Ctx, state *core.AppState, username string) (security.Location, error) {
	if state.IsDemo() {
		return security.Location{IP: extractClientIP(state, c)}, nil
	}
	location, err := lookupLocation(c, state)
	if err != nil {
		return location, fiber.ErrServiceUnavailable
	}
	db, ok := state.GetDB().(loginSecurityDB)
	if !ok {
		return location, core.ErrDatabaseUnavailable
	}
	fingerprint := requestEnvironment(c, state)
	now := time.Now().UnixMilli()
	var risky, created bool
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return location, err
	}
	challenge := base64.RawURLEncoding.EncodeToString(secret[:])
	err = db.UpdateLoginSecurity(username, func(profile *security.LoginProfile) error {
		risky = profile.Risky(location, fingerprint, now)
		if !risky {
			return nil
		}
		profile.ProxyObserved = profile.ProxyObserved || location.Proxy
		for _, pending := range profile.Challenges {
			if pending.Fingerprint == fingerprint {
				return nil
			}
		}
		if len(profile.Challenges) >= 8 {
			return nil
		}
		profile.Challenges = append(profile.Challenges, security.LoginChallenge{Hash: loginChallengeHash(challenge), Fingerprint: fingerprint, Location: location, ExpiresAt: now + 30*60*1000})
		created = true
		return nil
	})
	if err != nil {
		return location, err
	}
	if !risky {
		return location, nil
	}
	if created {
		var publicURL string
		if state != nil && state.Inner != nil && state.Inner.Config != nil {
			if cfg := state.Inner.Config.Load(); cfg != nil {
				publicURL = cfg.Mail.PublicURL
			}
		}
		link, err := loginApprovalLink(publicURL, username, challenge)
		if err != nil {
			removeLoginChallenge(db, username, challenge)
			c.Set("X-Renop-Error-Code", "LOGIN_APPROVAL_DELIVERY_FAILED")
			return location, fiber.ErrServiceUnavailable
		}
		_, err = mailqueue.Enqueue(state, mailqueue.Request{Username: username, Actor: username, Scene: "unusual_login", ExpiresAt: now + 30*60*1000,
			Data: mail.TemplateData{URL: link, Detail: fmt.Sprintf("Sign-in blocked from %s (%s / %s). Open the link to allow this exact environment for 30 days or deny it. This does not disable MFA.", location.IP, location.Country, location.City)}})
		if err != nil {
			log.Printf("Failed to queue login approval for %s: %v", username, err)
			removeLoginChallenge(db, username, challenge)
			c.Set("X-Renop-Error-Code", "LOGIN_APPROVAL_DELIVERY_FAILED")
			return location, fiber.ErrServiceUnavailable
		}
	}
	c.Set("X-Renop-Error-Code", "LOGIN_APPROVAL_REQUIRED")
	return location, errLoginApprovalRequired
}

func validateSessionEnvironment(c fiber.Ctx, state *core.AppState, sessionID string) error {
	session := state.GetSession(sessionID)
	if session == nil {
		return fiber.ErrUnauthorized
	}
	clientInfo := extractClientInfo(c)
	if clientInfo.IsHeadless {
		_, _ = state.RevokeSession(sessionID)
		setSessionCookie(c, "", -1)
		c.Set("X-Renop-Error-Code", "HEADLESS_BROWSER_RESTRICTED")
		return fiber.NewError(fiber.StatusForbidden, "Headless browser or script client is not permitted to use browser session cookies")
	}
	if clientInfo.UASpoofed {
		c.Set("X-Renop-Error-Code", "UA_SPOOF_DETECTED")
		return fiber.NewError(fiber.StatusForbidden, "Inconsistent browser identity headers detected")
	}

	environment := session.Environment
	if bound := session.BoundEnvironment.Load(); bound != nil {
		environment = *bound
	}
	currentIP := extractClientIP(state, c)
	currentUA := c.Get(fiber.HeaderUserAgent, "Unknown")
	fingerprint := requestEnvironment(c, state)

	if environment == "" && (session.IP == "" || session.IP == currentIP) &&
		(session.UserAgent == "" || session.UserAgent == currentUA) {
		if db, ok := state.GetDB().(interface {
			BindSessionEnvironment(string, string) (string, error)
		}); ok && !state.IsDemo() {
			var err error
			environment, err = db.BindSessionEnvironment(sessionID, fingerprint)
			if err != nil {
				return fiber.ErrServiceUnavailable
			}
		} else {
			environment = fingerprint
		}
		session.BoundEnvironment.CompareAndSwap(nil, &environment)
		if bound := session.BoundEnvironment.Load(); bound != nil {
			environment = *bound
		}
	}
	if environment != "" && environment == fingerprint {
		return nil
	}

	sameClient := session.UserAgent == "" || session.UserAgent == currentUA
	if session.OS != "" && clientInfo.OSName != "" {
		sessionOS := strings.ToLower(session.OS)
		clientOS := strings.ToLower(clientInfo.OSName)
		if strings.Contains(sessionOS, "windows") && !strings.Contains(clientOS, "windows") {
			sameClient = false
		} else if strings.Contains(sessionOS, "mac") && !strings.Contains(clientOS, "mac") {
			sameClient = false
		} else if strings.Contains(sessionOS, "linux") && !strings.Contains(clientOS, "linux") && !strings.Contains(clientOS, "android") {
			sameClient = false
		} else if strings.Contains(sessionOS, "android") && !strings.Contains(clientOS, "android") {
			sameClient = false
		} else if strings.Contains(sessionOS, "ios") && !strings.Contains(clientOS, "ios") {
			sameClient = false
		}
	}

	if sameClient {
		if db, ok := state.GetDB().(interface {
			UpdateSessionEnvironment(string, string) error
		}); ok && !state.IsDemo() {
			_ = db.UpdateSessionEnvironment(sessionID, fingerprint)
		}
		session.RenewalMu.Lock()
		session.BoundEnvironment.Store(&fingerprint)
		session.Environment = fingerprint
		if currentIP != "" {
			session.IP = currentIP
		}
		session.RenewalMu.Unlock()
		if session.OSVersion == "" && clientInfo.OSVersion != "" {
			session.OSVersion = clientInfo.OSVersion
		}
		if session.Architecture == "" && clientInfo.Architecture != "" {
			session.Architecture = clientInfo.Architecture
		}
		if session.DeviceModel == "" && clientInfo.Model != "" {
			session.DeviceModel = clientInfo.Model
		}
		return nil
	}

	if _, err := state.RevokeSession(sessionID); err != nil {
		return fiber.ErrServiceUnavailable
	}
	setSessionCookie(c, "", -1)
	_, err := mailqueue.Enqueue(state, mailqueue.Request{ID: "session-environment-" + session.PublicID, Username: session.Username, Actor: session.Username, Scene: "security_changed",
		Data: mail.TemplateData{Detail: "A session was revoked because its client or device changed. Sign in again and review your account security."}})
	if err != nil && !errors.Is(err, mailqueue.ErrDisabled) {
		log.Printf("Failed to queue session security alert for %s: %v", session.Username, err)
	}
	c.Set("X-Renop-Error-Code", "SESSION_ENVIRONMENT_CHANGED")
	return fiber.ErrUnauthorized
}

func setupLoginSecurityRoutes(router fiber.Router, state *core.AppState) {
	gate := ratelimit.New(rate.Limit(1), 10, 4096)
	router.Post("/login-approval", func(c fiber.Ctx) error {
		setPrivateResponseHeaders(c)
		if gate.Allow(ratelimit.NetworkKey(extractClientIP(state, c))) > 0 {
			c.Set(fiber.HeaderRetryAfter, "1")
			return fiber.ErrTooManyRequests
		}
		var request pb.LoginApprovalRequest
		if err := protohttp.ReadLimit(c, &request, 4096); err != nil {
			return fiber.ErrBadRequest
		}
		if request.Account == "" || len(request.Account) > 64 || len(request.Challenge) != 43 || strings.TrimSpace(request.Account) != request.Account {
			return fiber.ErrBadRequest
		}
		db, ok := state.GetDB().(loginSecurityDB)
		if !ok {
			return fiber.ErrServiceUnavailable
		}
		now := time.Now().UnixMilli()
		err := db.UpdateLoginSecurity(request.Account, func(profile *security.LoginProfile) error {
			profile.Prune(now)
			for index, pending := range profile.Challenges {
				if pending.Hash != loginChallengeHash(request.Challenge) || pending.Denied {
					continue
				}
				if request.Allow {
					if len(profile.Approvals) >= 32 {
						profile.Approvals = profile.Approvals[1:]
					}
					profile.Approvals = append(profile.Approvals, security.DeviceApproval{Fingerprint: pending.Fingerprint, ExpiresAt: now + 30*security.DayMillis})
					profile.Challenges = append(profile.Challenges[:index], profile.Challenges[index+1:]...)
				} else {
					profile.Challenges[index].Denied = true
					profile.Challenges[index].Hash = ""
					profile.Challenges[index].ExpiresAt = now + security.DayMillis
				}
				return nil
			}
			return core.ErrEmailCodeInvalid
		})
		if err != nil {
			return fiber.ErrBadRequest
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
	router.Get("/profile/login-security", func(c fiber.Ctx) error {
		setPrivateResponseHeaders(c)
		user, err := requireAccountSession(c)
		if err != nil {
			return accountSessionError(c, err)
		}
		username := user.Username
		if target := c.Query("account"); target != "" && target != username {
			if !user.IsManager() {
				return fiber.ErrForbidden
			}
			username = target
		}
		db, ok := state.GetDB().(loginSecurityDB)
		if !ok {
			return fiber.ErrServiceUnavailable
		}
		profile, err := db.GetLoginSecurity(username)
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		now := time.Now().UnixMilli()
		profile.Prune(now)
		response := &pb.LoginSecurityStatus{ApprovedDevices: int32(len(profile.Approvals)), PendingChallenges: int32(len(profile.Challenges))}
		if user.IsManager() {
			response.ProxyObserved = profile.ProxyObserved
			for _, candidate := range profile.InferredRealLocations(now) {
				response.InferredRealLocations = append(response.InferredRealLocations, pbconv.LocationMessage(candidate))
			}
		}
		for _, address := range profile.Addresses {
			location := address.Location
			if !user.IsManager() {
				location.Latitude, location.Longitude, location.Coordinates = 0, 0, false
			}
			response.Addresses = append(response.Addresses, &pb.LoginSecurityAddress{Location: pbconv.LocationMessage(location), SuccessfulDays: int32(address.Count), LastSeen: address.LastSeen, Common: address.Count >= 3})
		}
		return protohttp.Write(c, response)
	})
}

func CheckCredentialIP(c fiber.Ctx, state *core.AppState, credential *VerifiedCredential) error {
	if credential == nil || credential.Account == nil {
		return fiber.ErrUnauthorized
	}
	return checkIPPolicy(c, state, credential.Account.Name, credential.TokenID, credential.IPPolicy)
}

func CheckAPITokenID(c fiber.Ctx, state *core.AppState, username, tokenID, scope, target string) error {
	return CheckAPITokenBinding(c, state, username, tokenID, "", scope, target)
}

func CheckAPITokenBinding(c fiber.Ctx, state *core.AppState, username, tokenID, binding, scope, target string) error {
	if err := CheckAccountRequest(c, state, username); err != nil {
		return err
	}
	token, err := state.GetDB().GetAPITokenByID(username, tokenID)
	if errors.Is(err, core.ErrAPITokenNotFound) {
		return fiber.ErrForbidden
	}
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	if binding != "" && binding != token.CredentialBinding {
		return fiber.ErrForbidden
	}
	if token.Disabled || token.ExpiresAt != nil && *token.ExpiresAt <= time.Now().UnixMilli() ||
		scope != "" && !apiTokenAuthorizationAllows(token.Scopes, token.Targets, scope, target) {
		return fiber.ErrForbidden
	}
	return checkIPPolicy(c, state, username, tokenID, token.IPPolicy)
}

func CheckAccountRequest(c fiber.Ctx, state *core.AppState, username string) error {
	if state == nil || state.GetDB() == nil {
		return fiber.ErrServiceUnavailable
	}
	account := state.GetTokenByName(username)
	if account == nil || accountAccessError(account) != nil {
		return fiber.ErrForbidden
	}
	banned, err := state.GetDB().IsAccountIPBanned(username, extractClientIP(state, c))
	if err != nil {
		return fiber.ErrServiceUnavailable
	}
	if banned {
		return fiber.ErrForbidden
	}
	return nil
}

func checkIPPolicy(c fiber.Ctx, state *core.AppState, username, tokenID string, policy *security.IPPolicy) error {
	if policy == nil || !policy.Enabled {
		return nil
	}
	if checked, _ := c.Locals("ip_policy_checked").(string); checked == tokenID && tokenID != "" {
		if scope, _ := c.Locals("ip_policy_current").(bool); !scope {
			return nil
		}
	}
	location := security.Location{IP: extractClientIP(state, c)}
	if policy.Allows(location, nil) {
		c.Locals("ip_policy_checked", tokenID)
		return nil
	}
	var common []security.Location
	if policy.NeedsLocation() {
		var err error
		location, err = lookupLocation(c, state)
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
	}
	if policy.CommonNearby {
		if policy.Allows(location, nil) {
			c.Locals("ip_policy_checked", tokenID)
			return nil
		}
		db, ok := state.GetDB().(loginSecurityDB)
		if !ok {
			return fiber.ErrServiceUnavailable
		}
		profile, err := db.GetLoginSecurity(username)
		if err != nil {
			return fiber.ErrServiceUnavailable
		}
		common = profile.Common(time.Now().UnixMilli())
	}
	if !policy.Allows(location, common) {
		c.Set("X-Renop-Error-Code", "API_TOKEN_IP_DENIED")
		return fiber.ErrForbidden
	}
	c.Locals("ip_policy_checked", tokenID)
	return nil
}
