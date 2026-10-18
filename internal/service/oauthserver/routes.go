/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package oauthserver

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"mime"
	"net/url"
	"renop/internal/pbconv"
	"slices"
	"strconv"
	"strings"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/pkg/hex"
	"renop/pkg/id"
	"renop/pkg/ratelimit"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/MoeForge/moego/base64"

	"github.com/gofiber/fiber/v3"
)

func secret() string {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(value)
}

func digest(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

func databaseFor(state *core.AppState) (*database.DB, error) {
	store, ok := state.GetDB().(*database.DB)
	if !ok || store == nil {
		return nil, fiber.ErrServiceUnavailable
	}
	return store, nil
}

func enabled(state *core.AppState) (config.OAuthServerConfig, error) {
	configuration := state.Inner.Config.Load().Server.OAuthServer
	if state.IsDemo() || !configuration.Enabled || configuration.Issuer == "" || configuration.Generation == "" || configuration.SubjectKey == "" {
		return configuration, fiber.ErrNotFound
	}
	return configuration, nil
}

func private(c fiber.Ctx) {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("Pragma", "no-cache")
	c.Set("Referrer-Policy", "no-referrer")
}

func resultError(err error) error {
	switch {
	case errors.Is(err, core.ErrOAuthNotFound):
		return fiber.ErrNotFound
	case errors.Is(err, core.ErrOAuthConflict):
		return fiber.ErrConflict
	case errors.Is(err, core.ErrOAuthLimit):
		return fiber.ErrTooManyRequests
	case errors.Is(err, core.ErrOAuthGrant):
		return fiber.ErrForbidden
	default:
		return fiber.ErrServiceUnavailable
	}
}

func oauthError(c fiber.Ctx, status int, code string) error {
	private(c)
	return c.Status(status).JSON(fiber.Map{"error": code})
}

func SetupPublicRoutes(router fiber.Router, state *core.AppState) {
	gate := ratelimit.New(2, 40, 4096)
	router.Use("/oauth", func(c fiber.Ctx) error {
		private(c)
		if state.IsDemo() {
			return oauthError(c, 403, "access_denied")
		}
		configuration := state.Inner.Config.Load()
		if delay := gate.Allow(ratelimit.NetworkKey(httpx.ExtractIP(c, &configuration.Server))); delay > 0 {
			c.Set(fiber.HeaderRetryAfter, strconv.FormatInt(max(1, (delay.Milliseconds()+999)/1000), 10))
			return oauthError(c, 429, "temporarily_unavailable")
		}
		return c.Next()
	})
	router.Get("/.well-known/oauth-authorization-server", func(c fiber.Ctx) error {
		private(c)
		configuration, err := enabled(state)
		if err != nil {
			return err
		}
		private(c)
		return c.JSON(fiber.Map{"issuer": configuration.Issuer, "authorization_endpoint": configuration.Issuer + "/oauth/authorize", "token_endpoint": configuration.Issuer + "/oauth/token", "revocation_endpoint": configuration.Issuer + "/oauth/revoke", "userinfo_endpoint": configuration.Issuer + "/oauth/userinfo", "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code"}, "code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"none", "client_secret_basic", "client_secret_post"}, "scopes_supported": []string{"profile", "email"}})
	})
	router.Get("/oauth/authorize", func(c fiber.Ctx) error {
		if _, err := enabled(state); err != nil {
			return err
		}
		if _, _, err := authorizationRequest(c, state); err != nil {
			return oauthError(c, 400, "invalid_request")
		}
		private(c)
		return c.Redirect().Status(302).To("/oauth/consent?" + string(c.Request().URI().QueryString()))
	})
	router.Post("/oauth/token", func(c fiber.Ctx) error { return exchange(c, state) })
	router.Post("/oauth/revoke", func(c fiber.Ctx) error { return revoke(c, state) })
	router.Get("/oauth/userinfo", func(c fiber.Ctx) error { return userinfo(c, state) })
}

func parseValues(source string) (url.Values, error) {
	if len(source) > 8192 {
		return nil, fiber.ErrBadRequest
	}
	values, err := url.ParseQuery(source)
	if err != nil {
		return nil, fiber.ErrBadRequest
	}
	for _, items := range values {
		if len(items) != 1 {
			return nil, fiber.ErrBadRequest
		}
	}
	return values, nil
}

func authorizationRequest(c fiber.Ctx, state *core.AppState) (*core.OAuthApplication, core.OAuthAuthorization, error) {
	values, err := parseValues(string(c.Request().URI().QueryString()))
	var authorization core.OAuthAuthorization
	if err != nil {
		return nil, authorization, err
	}
	challenge := values.Get("code_challenge")
	challengeBytes, err := base64.RawURLEncoding.DecodeString(challenge)
	if values.Get("response_type") != "code" || values.Get("code_challenge_method") != "S256" || err != nil || len(challengeBytes) != 32 || len(challenge) != 43 || values.Get("state") == "" || len(values.Get("state")) > 1024 || id.Validate(values.Get("client_id")) != nil {
		return nil, authorization, fiber.ErrBadRequest
	}
	store, err := databaseFor(state)
	if err != nil {
		return nil, authorization, err
	}
	application, err := store.GetOAuthApplication(values.Get("client_id"))
	if err != nil {
		return nil, authorization, err
	}
	redirect := values.Get("redirect_uri")
	if !slices.Contains(application.Approved.RedirectURIs, redirect) {
		return nil, authorization, fiber.ErrBadRequest
	}
	scopes := strings.Fields(values.Get("scope"))
	if len(scopes) == 0 || len(scopes) > 2 {
		return nil, authorization, fiber.ErrBadRequest
	}
	for index, scope := range scopes {
		if !slices.Contains(application.Approved.Scopes, scope) || slices.Contains(scopes[:index], scope) {
			return nil, authorization, fiber.ErrBadRequest
		}
	}
	authorization = core.OAuthAuthorization{ClientID: application.ID, Revision: application.Revision, RedirectURI: redirect, Challenge: challenge, State: values.Get("state"), Scopes: scopes}
	return application, authorization, nil
}

func clientCredentials(c fiber.Ctx, values url.Values) (string, string, error) {
	clientID, credential := values.Get("client_id"), values.Get("client_secret")
	if authorization := c.Get(fiber.HeaderAuthorization); authorization != "" {
		if clientID != "" || credential != "" {
			return "", "", fiber.ErrBadRequest
		}
		scheme, encoded, found := strings.Cut(authorization, " ")
		if !found || !strings.EqualFold(scheme, "Basic") {
			return "", "", fiber.ErrBadRequest
		}
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return "", "", fiber.ErrBadRequest
		}
		clientID, credential, found = strings.Cut(string(decoded), ":")
		if !found {
			return "", "", fiber.ErrBadRequest
		}
		clientID, err = url.QueryUnescape(clientID)
		if err != nil {
			return "", "", fiber.ErrBadRequest
		}
		credential, err = url.QueryUnescape(credential)
		if err != nil {
			return "", "", fiber.ErrBadRequest
		}
	}
	if id.Validate(clientID) != nil || len(credential) > 256 {
		return "", "", fiber.ErrBadRequest
	}
	return clientID, digest(credential), nil
}

func form(c fiber.Ctx) (url.Values, error) {
	contentType, _, err := mime.ParseMediaType(c.Get(fiber.HeaderContentType))
	if err != nil || contentType != "application/x-www-form-urlencoded" {
		return nil, fiber.ErrUnsupportedMediaType
	}
	body, err := httpx.ReadRequestBodyLimited(c, 8192)
	if err != nil {
		return nil, err
	}
	return parseValues(string(body))
}

func exchange(c fiber.Ctx, state *core.AppState) error {
	configuration, err := enabled(state)
	if err != nil {
		return err
	}
	values, err := form(c)
	if err != nil {
		return oauthError(c, 400, "invalid_request")
	}
	if values.Get("grant_type") != "authorization_code" {
		return oauthError(c, 400, "unsupported_grant_type")
	}
	clientID, secretHash, err := clientCredentials(c, values)
	if err != nil {
		c.Set(fiber.HeaderWWWAuthenticate, `Basic realm="oauth"`)
		return oauthError(c, 401, "invalid_client")
	}
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	if err = store.AuthenticateOAuthClient(clientID, secretHash); err != nil {
		if !errors.Is(err, core.ErrOAuthGrant) {
			return oauthError(c, 503, "temporarily_unavailable")
		}
		c.Set(fiber.HeaderWWWAuthenticate, `Basic realm="oauth"`)
		return oauthError(c, 401, "invalid_client")
	}
	verifier := values.Get("code_verifier")
	if len(verifier) < 43 || len(verifier) > 128 || strings.IndexFunc(verifier, func(character rune) bool {
		return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~", character)
	}) >= 0 || len(values.Get("code")) != 43 {
		return oauthError(c, 400, "invalid_grant")
	}
	challenge := sha256.Sum256([]byte(verifier))
	accessToken := secret()
	authorization, err := store.ExchangeOAuthCode(digest(values.Get("code")), clientID, secretHash, values.Get("redirect_uri"), base64.RawURLEncoding.EncodeToString(challenge[:]), digest(accessToken), configuration.Generation, time.Now().UnixMilli())
	if err != nil {
		if errors.Is(err, core.ErrOAuthLimit) {
			return oauthError(c, 429, "temporarily_unavailable")
		}
		if !errors.Is(err, core.ErrOAuthGrant) && !errors.Is(err, core.ErrOAuthNotFound) {
			return oauthError(c, 503, "temporarily_unavailable")
		}
		return oauthError(c, 400, "invalid_grant")
	}
	private(c)
	return c.JSON(fiber.Map{"access_token": accessToken, "token_type": "Bearer", "expires_in": 900, "scope": strings.Join(authorization.Scopes, " ")})
}

func revoke(c fiber.Ctx, state *core.AppState) error {
	values, err := form(c)
	if err != nil {
		return oauthError(c, 400, "invalid_request")
	}
	clientID, secretHash, err := clientCredentials(c, values)
	if err != nil {
		return oauthError(c, 401, "invalid_client")
	}
	if len(values.Get("token")) > 256 {
		return oauthError(c, 400, "invalid_request")
	}
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	if err = store.RevokeOAuthToken(digest(values.Get("token")), clientID, secretHash); err != nil {
		if !errors.Is(err, core.ErrOAuthGrant) {
			return oauthError(c, 503, "temporarily_unavailable")
		}
		return oauthError(c, 401, "invalid_client")
	}
	private(c)
	return c.SendStatus(200)
}

func userinfo(c fiber.Ctx, state *core.AppState) error {
	configuration, err := enabled(state)
	if err != nil {
		return err
	}
	scheme, token, found := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || len(token) != 43 {
		c.Set(fiber.HeaderWWWAuthenticate, `Bearer error="invalid_token"`)
		return oauthError(c, 401, "invalid_token")
	}
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	authorization, identity, err := store.ResolveOAuthServerIdentity(digest(token), configuration.Generation, time.Now().UnixMilli())
	if err != nil {
		if !errors.Is(err, core.ErrOAuthGrant) && !errors.Is(err, core.ErrOAuthNotFound) {
			return oauthError(c, 503, "temporarily_unavailable")
		}
		c.Set(fiber.HeaderWWWAuthenticate, `Bearer error="invalid_token"`)
		return oauthError(c, 401, "invalid_token")
	}
	mac := hmac.New(sha256.New, []byte(configuration.SubjectKey))
	_, _ = mac.Write([]byte(authorization.ClientID + "\x00" + identity.UserID))
	response := fiber.Map{"sub": base64.RawURLEncoding.EncodeToString(mac.Sum(nil))}
	if slices.Contains(authorization.Scopes, "profile") {
		response["preferred_username"], response["name"] = identity.Username, identity.Nickname
	}
	if slices.Contains(authorization.Scopes, "email") && identity.Email != "" {
		response["email"], response["email_verified"] = identity.Email, true
	}
	private(c)
	return c.JSON(response)
}

func SetupControlRoutes(router fiber.Router, state *core.AppState) {
	group := router.Group("/oauth", func(c fiber.Ctx) error {
		private(c)
		if _, err := auth.RequireBrowserSession(c); err != nil {
			return err
		}
		if state.IsDemo() {
			return fiber.ErrForbidden
		}
		return c.Next()
	})
	group.Get("/applications", func(c fiber.Ctx) error { return applications(c, state) })
	group.Get("/status", func(c fiber.Ctx) error {
		configuration := state.Inner.Config.Load().Server.OAuthServer
		return protohttp.Write(c, &pb.OAuthServerSettings{Enabled: configuration.Enabled, Issuer: configuration.Issuer})
	})
	group.Post("/applications", func(c fiber.Ctx) error { return createApplication(c, state) })
	group.Put("/applications/:id", func(c fiber.Ctx) error { return changeApplication(c, state, "submit") })
	group.Post("/applications/:id/actions", func(c fiber.Ctx) error { return changeApplication(c, state, "") })
	group.Get("/authorization", func(c fiber.Ctx) error { return preview(c, state) })
	group.Post("/consent", func(c fiber.Ctx) error { return consent(c, state) })
	group.Get("/grants", func(c fiber.Ctx) error { return grants(c, state) })
	group.Delete("/grants/:id", func(c fiber.Ctx) error { return grants(c, state) })
}

func applications(c fiber.Ctx, state *core.AppState) error {
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	manager := c.Query("review") == "1"
	if manager && !auth.GetUser(c).IsManager() {
		return fiber.ErrForbidden
	}
	items, err := store.ListOAuthApplications(auth.GetUser(c).Username, auth.CurrentSessionToken(c), manager, time.Now().UnixMilli())
	if err != nil {
		return resultError(err)
	}
	response := &pb.OAuthApplicationList{}
	for _, application := range items {
		response.Applications = append(response.Applications, pbconv.OAuthApplicationMessage(application))
	}
	return protohttp.Write(c, response)
}

func logMutation(c fiber.Ctx, state *core.AppState, detail string) {
	username, operator, method, session, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{Username: username, Operator: operator, Action: audit.ActionSettingsUpdate, Details: detail, AuthMethod: method, SessionID: session, IP: ip})
}

func createApplication(c fiber.Ctx, state *core.AppState) error {
	if _, err := enabled(state); err != nil {
		return err
	}
	var request pb.OAuthApplicationRequest
	if err := protohttp.ReadLimit(c, &request, 16384); err != nil {
		return err
	}
	metadata := pbconv.OAuthClientFromMessage(request.Metadata)
	if err := metadata.Validate(); err != nil {
		return c.Status(400).SendString(err.Error())
	}
	credential, secretHash := "", ""
	if !metadata.PublicClient {
		credential = secret()
		secretHash = digest(credential)
	}
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	application, err := store.CreateOAuthApplication(auth.GetUser(c).Username, auth.CurrentSessionToken(c), secretHash, metadata, time.Now().UnixMilli())
	if err != nil {
		return resultError(err)
	}
	logMutation(c, state, "Registered OAuth application "+application.ID)
	return protohttp.WriteStatus(c, 201, &pb.OAuthApplicationResult{Application: pbconv.OAuthApplicationMessage(application), ClientSecret: credential})
}

func changeApplication(c fiber.Ctx, state *core.AppState, action string) error {
	clientID := c.Params("id")
	if id.Validate(clientID) != nil {
		return fiber.ErrNotFound
	}
	var metadata *config.OAuthClientMetadata
	var revision int64
	if action == "submit" {
		var request pb.OAuthApplicationRequest
		if err := protohttp.ReadLimit(c, &request, 16384); err != nil {
			return err
		}
		value := pbconv.OAuthClientFromMessage(request.Metadata)
		if err := value.Validate(); err != nil {
			return c.Status(400).SendString(err.Error())
		}
		metadata, revision = &value, request.Revision
	} else {
		var request pb.OAuthApplicationAction
		if err := protohttp.ReadLimit(c, &request, 1024); err != nil {
			return err
		}
		action, revision = request.Action, request.Revision
		if !slices.Contains([]string{"approve", "reject", "enable", "disable", "delete", "rotate"}, action) {
			return fiber.ErrBadRequest
		}
	}
	manager := auth.GetUser(c).IsManager()
	if (action == "approve" || action == "reject") && !manager {
		return fiber.ErrForbidden
	}
	credential, secretHash := "", ""
	if action == "rotate" {
		credential = secret()
		secretHash = digest(credential)
	}
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	application, err := store.ChangeOAuthApplication(auth.GetUser(c).Username, auth.CurrentSessionToken(c), clientID, revision, action, secretHash, metadata, manager, time.Now().UnixMilli())
	if err != nil {
		return resultError(err)
	}
	logMutation(c, state, "Changed OAuth application "+clientID+": "+action)
	return protohttp.Write(c, &pb.OAuthApplicationResult{Application: pbconv.OAuthApplicationMessage(application), ClientSecret: credential})
}

func preview(c fiber.Ctx, state *core.AppState) error {
	configuration, err := enabled(state)
	if err != nil {
		return err
	}
	application, authorization, err := authorizationRequest(c, state)
	if err != nil {
		return fiber.ErrBadRequest
	}
	authorization.Generation = configuration.Generation
	intent := secret()
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	if err = store.CreateOAuthConsent(auth.GetUser(c).Username, auth.CurrentSessionToken(c), digest(intent), authorization, time.Now().UnixMilli()); err != nil {
		return resultError(err)
	}
	return protohttp.Write(c, &pb.OAuthAuthorizationDetails{Application: pbconv.OAuthClientMessage(application.Approved), ClientId: application.ID, Revision: application.Revision, Scopes: authorization.Scopes, Intent: intent, RedirectUri: authorization.RedirectURI})
}

func consent(c fiber.Ctx, state *core.AppState) error {
	configuration, err := enabled(state)
	if err != nil {
		return err
	}
	var request pb.OAuthConsentRequest
	if err = protohttp.ReadLimit(c, &request, 1024); err != nil {
		return err
	}
	if len(request.Intent) != 43 {
		return fiber.ErrBadRequest
	}
	code := secret()
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	authorization, err := store.AuthorizeOAuthConsent(auth.GetUser(c).Username, auth.CurrentSessionToken(c), digest(request.Intent), digest(code), configuration.Generation, request.Approved, time.Now().UnixMilli())
	if err != nil {
		return resultError(err)
	}
	redirect, _ := url.Parse(authorization.RedirectURI)
	values := redirect.Query()
	values.Set("state", authorization.State)
	values.Set("iss", configuration.Issuer)
	if request.Approved {
		values.Set("code", code)
	} else {
		values.Set("error", "access_denied")
	}
	redirect.RawQuery = values.Encode()
	logMutation(c, state, "Answered OAuth consent for "+authorization.ClientID)
	return protohttp.Write(c, &pb.OAuthRedirect{Location: redirect.String()})
}

func grants(c fiber.Ctx, state *core.AppState) error {
	store, err := databaseFor(state)
	if err != nil {
		return err
	}
	grantID := c.Params("id")
	if grantID != "" && id.Validate(grantID) != nil {
		return fiber.ErrNotFound
	}
	items, err := store.OAuthGrants(auth.GetUser(c).Username, auth.CurrentSessionToken(c), grantID, time.Now().UnixMilli())
	if err != nil {
		return resultError(err)
	}
	if grantID != "" {
		logMutation(c, state, "Revoked OAuth grant "+grantID)
		return c.SendStatus(204)
	}
	response := &pb.OAuthGrantList{}
	configuration := state.Inner.Config.Load().Server.OAuthServer
	for _, grant := range items {
		if !configuration.Enabled || grant.Generation != configuration.Generation {
			continue
		}
		application, err := store.GetOAuthApplication(grant.ClientID)
		if errors.Is(err, core.ErrOAuthNotFound) {
			continue
		}
		if err != nil {
			return resultError(err)
		}
		if application.Revision != grant.Revision {
			continue
		}
		response.Grants = append(response.Grants, &pb.OAuthGrant{Id: grant.GrantID, ClientId: grant.ClientID, ApplicationName: application.Approved.Name, Scopes: grant.Scopes, CreatedAt: grant.CreatedAt, ExpiresAt: grant.ExpiresAt})
	}
	return protohttp.Write(c, response)
}
