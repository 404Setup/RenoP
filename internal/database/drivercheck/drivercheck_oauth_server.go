/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package drivercheck

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"renop/internal/database"
	"time"

	"renop/internal/config"
	"renop/internal/core"
	"renop/pkg/hex"
	"renop/pkg/id"
)

func OAuthCheckHash(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

func CheckOAuthServer(db *database.DB, suffix string, now int64) error {
	owner, manager := "oauth-owner-"+suffix, "oauth-reviewer-"+suffix
	for _, account := range []struct {
		name        string
		permissions []string
	}{{owner, []string{"base"}}, {manager, []string{"manager"}}} {
		if err := db.SaveToken(&core.AccessToken{Name: account.name, Permissions: account.permissions, CreatedAt: time.UnixMilli(now).UTC().Format(time.RFC3339)}); err != nil {
			return err
		}
		if _, err := db.GetAccountSecurity(account.name); err != nil {
			return err
		}
		session := &core.Session{PublicID: id.New(), Username: account.name, CreatedAt: now}
		session.LastActive.Store(now)
		if err := db.SaveSession(session, account.name+"-session"); err != nil {
			return err
		}
	}
	metadata := config.OAuthClientMetadata{Name: "Driver OAuth client", WebsiteURL: "https://client.example", PrivacyURL: "https://client.example/privacy", RedirectURIs: []string{"https://client.example/callback"}, Scopes: []string{"profile"}, PublicClient: true}
	application, err := db.CreateOAuthApplication(owner, owner+"-session", "", metadata, now)
	if err != nil {
		return fmt.Errorf("create OAuth application: %w", err)
	}
	if _, err = db.GetOAuthApplication(application.ID); !errors.Is(err, core.ErrOAuthNotFound) {
		return fmt.Errorf("unapproved OAuth client: %w", err)
	}
	if _, err = db.ChangeOAuthApplication(owner, owner+"-session", application.ID, 1, "approve", "", nil, true, now); !errors.Is(err, core.ErrOAuthGrant) {
		return fmt.Errorf("live reviewer permission: %w", err)
	}
	application, err = db.ChangeOAuthApplication(manager, manager+"-session", application.ID, 1, "approve", "", nil, true, now)
	if err != nil {
		return fmt.Errorf("approve OAuth application: %w", err)
	}
	if _, err = db.ChangeOAuthApplication(manager, manager+"-session", application.ID, 1, "disable", "", nil, true, now); !errors.Is(err, core.ErrOAuthConflict) {
		return fmt.Errorf("OAuth review revision: %w", err)
	}
	authorization := core.OAuthAuthorization{ClientID: application.ID, Revision: application.Revision, Generation: "driver-generation", RedirectURI: metadata.RedirectURIs[0], Challenge: "driver-challenge", Scopes: metadata.Scopes, State: "driver-state"}
	if err = db.CreateOAuthConsent(owner, owner+"-session", OAuthCheckHash("intent"+suffix), authorization, now); err != nil {
		return err
	}
	if _, err = db.AuthorizeOAuthConsent(manager, manager+"-session", OAuthCheckHash("intent"+suffix), OAuthCheckHash("code"+suffix), "driver-generation", true, now); !errors.Is(err, core.ErrOAuthGrant) {
		return fmt.Errorf("browser-bound OAuth consent: %w", err)
	}
	if _, err = db.AuthorizeOAuthConsent(owner, owner+"-session", OAuthCheckHash("intent"+suffix), OAuthCheckHash("code"+suffix), "driver-generation", true, now); err != nil {
		return err
	}
	if _, err = db.AuthorizeOAuthConsent(owner, owner+"-session", OAuthCheckHash("intent"+suffix), OAuthCheckHash("other-code"+suffix), "driver-generation", true, now); !errors.Is(err, core.ErrOAuthNotFound) {
		return fmt.Errorf("OAuth consent replay: %w", err)
	}
	if _, err = db.ExchangeOAuthCode(OAuthCheckHash("code"+suffix), application.ID, OAuthCheckHash(""), metadata.RedirectURIs[0], "wrong-challenge", OAuthCheckHash("token"+suffix), "driver-generation", now); !errors.Is(err, core.ErrOAuthGrant) {
		return fmt.Errorf("OAuth PKCE mismatch: %w", err)
	}
	grant, err := db.ExchangeOAuthCode(OAuthCheckHash("code"+suffix), application.ID, OAuthCheckHash(""), metadata.RedirectURIs[0], "driver-challenge", OAuthCheckHash("token"+suffix), "driver-generation", now)
	if err != nil {
		return err
	}
	if _, identity, err := db.ResolveOAuthServerIdentity(OAuthCheckHash("token"+suffix), "driver-generation", now); err != nil || identity.Username != owner {
		return errorsOrMissing(err, "OAuth scoped identity")
	}
	if _, _, err = db.ResolveOAuthServerIdentity(OAuthCheckHash("token"+suffix), "new-generation", now); !errors.Is(err, core.ErrOAuthGrant) {
		return fmt.Errorf("OAuth settings generation: %w", err)
	}
	if _, err = db.ExchangeOAuthCode(OAuthCheckHash("code"+suffix), application.ID, OAuthCheckHash(""), metadata.RedirectURIs[0], "driver-challenge", OAuthCheckHash("second-token"+suffix), "driver-generation", now); !errors.Is(err, core.ErrOAuthGrant) {
		return fmt.Errorf("OAuth code replay: %w", err)
	}
	if _, _, err = db.ResolveOAuthServerIdentity(OAuthCheckHash("token"+suffix), "driver-generation", now); !errors.Is(err, core.ErrOAuthGrant) {
		return fmt.Errorf("OAuth replay revocation: %w", err)
	}
	if err = db.RevokeOAuthToken(OAuthCheckHash("missing-token"+suffix), application.ID, OAuthCheckHash("")); err != nil {
		return err
	}
	if grant.GrantID == "" {
		return errors.New("missing OAuth grant ID")
	}
	_, err = db.ChangeOAuthApplication(manager, manager+"-session", application.ID, application.Revision, "delete", "", nil, true, now)
	return err
}
