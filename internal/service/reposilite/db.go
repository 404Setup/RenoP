/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package reposilite

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/goccy/go-json"
	_ "modernc.org/sqlite"

	"renop/internal/config"
)

// OpenReposiliteDB opens an existing reposilite.db SQLite database in read-only mode.
func OpenReposiliteDB(dbPath string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?mode=ro", dbPath)
	return sql.Open("sqlite", dsn)
}

// ReadTokensFromDB queries access tokens, permissions, and routes from reposilite.db.
func ReadTokensFromDB(db *sql.DB) ([]ReposiliteToken, error) {
	if db == nil {
		return nil, errors.New("database connection is nil")
	}

	// Check if access_token table exists
	var tableExists int
	err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='access_token'`).Scan(&tableExists)
	if err != nil || tableExists == 0 {
		return nil, nil
	}

	rows, err := db.Query(`SELECT id, name, secret, createdAt, description, expiresAt FROM access_token`)
	if err != nil {
		return nil, fmt.Errorf("query access_token: %w", err)
	}
	defer rows.Close()

	tokensByID := make(map[int64]*ReposiliteToken)
	var tokens []ReposiliteToken

	for rows.Next() {
		var id int64
		var name, secret, createdAt, description string
		var expiresAt sql.NullString

		if err := rows.Scan(&id, &name, &secret, &createdAt, &description, &expiresAt); err != nil {
			return nil, fmt.Errorf("scan access_token: %w", err)
		}

		var exp *time.Time
		if expiresAt.Valid && expiresAt.String != "" {
			if t, err := parseTimestamp(expiresAt.String); err == nil {
				exp = &t
			}
		}

		tok := ReposiliteToken{
			ID:          id,
			Name:        name,
			Secret:      secret,
			CreatedAt:   createdAt,
			Description: description,
			ExpiresAt:   exp,
			Permissions: make([]string, 0),
			Routes:      make([]ReposiliteRoute, 0),
		}
		tokens = append(tokens, tok)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate access_token: %w", err)
	}

	for i := range tokens {
		tokensByID[tokens[i].ID] = &tokens[i]
	}

	// Query permission_access_token if table exists
	var permTableExists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='permission_access_token'`).Scan(&permTableExists); err == nil && permTableExists > 0 {
		permRows, err := db.Query(`SELECT access_token_id, permission FROM permission_access_token`)
		if err == nil {
			defer permRows.Close()
			for permRows.Next() {
				var tokenID int64
				var perm string
				if err := permRows.Scan(&tokenID, &perm); err == nil {
					if tok, ok := tokensByID[tokenID]; ok {
						tok.Permissions = append(tok.Permissions, perm)
					}
				}
			}
			if err := permRows.Err(); err != nil {
				return nil, fmt.Errorf("iterate permission_access_token: %w", err)
			}
		}
	}

	// Query permission_route if table exists
	var routeTableExists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='permission_route'`).Scan(&routeTableExists); err == nil && routeTableExists > 0 {
		routeRows, err := db.Query(`SELECT access_token_id, route, permission FROM permission_route`)
		if err == nil {
			defer routeRows.Close()
			for routeRows.Next() {
				var tokenID int64
				var route, perm string
				if err := routeRows.Scan(&tokenID, &route, &perm); err == nil {
					if tok, ok := tokensByID[tokenID]; ok {
						tok.Routes = append(tok.Routes, ReposiliteRoute{
							Path:       route,
							Permission: perm,
						})
					}
				}
			}
			if err := routeRows.Err(); err != nil {
				return nil, fmt.Errorf("iterate permission_route: %w", err)
			}
		}
	}

	return tokens, nil
}

// ReadSettingsFromDB queries shared settings (maven, frontend) from reposilite.db's settings table.
func ReadSettingsFromDB(db *sql.DB, target *ReposiliteConfig) error {
	if db == nil || target == nil {
		return nil
	}

	var tableExists int
	err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='settings'`).Scan(&tableExists)
	if err != nil || tableExists == 0 {
		return nil
	}

	rows, err := db.Query(`SELECT name, content FROM settings`)
	if err != nil {
		return fmt.Errorf("query settings: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var name, content string
		if err := rows.Scan(&name, &content); err != nil {
			continue
		}

		switch strings.ToLower(strings.TrimSpace(name)) {
		case "maven":
			var mavenSettings struct {
				Repositories []struct {
					ID                string `json:"id"`
					Visibility        string `json:"visibility"`
					Redeployment      bool   `json:"redeployment"`
					PreserveSnapshots bool   `json:"preserveSnapshots"`
					StoragePolicy     string `json:"storagePolicy"`
					Proxied           []struct {
						Reference      string   `json:"reference"`
						Store          bool     `json:"store"`
						AllowedGroups  []string `json:"allowedGroups"`
						BlockedGroups  []string `json:"blockedGroups"`
						ConnectTimeout int32    `json:"connectTimeout"`
						ReadTimeout    int32    `json:"readTimeout"`
						HTTPProxy      string   `json:"httpProxy"`
						Authorization  *struct {
							Method   string `json:"method"`
							Login    string `json:"login"`
							Password string `json:"password"`
						} `json:"authorization"`
					} `json:"proxied"`
				} `json:"repositories"`
			}
			if err := json.UnmarshalOf([]byte(content), &mavenSettings); err == nil {
				for _, r := range mavenSettings.Repositories {
					repo := ReposiliteRepository{
						ID:                r.ID,
						Visibility:        r.Visibility,
						Redeployment:      r.Redeployment,
						PreserveSnapshots: r.PreserveSnapshots,
						StoragePolicy:     r.StoragePolicy,
					}
					for _, m := range r.Proxied {
						mirror := ReposiliteMirror{
							Reference:      m.Reference,
							Store:          m.Store,
							AllowedGroups:  m.AllowedGroups,
							BlockedGroups:  m.BlockedGroups,
							ConnectTimeout: m.ConnectTimeout,
							ReadTimeout:    m.ReadTimeout,
							HTTPProxy:      m.HTTPProxy,
						}
						if m.Authorization != nil {
							mirror.Authorization = &config.MirrorCredentials{
								Method:   m.Authorization.Method,
								Login:    m.Authorization.Login,
								Password: m.Authorization.Password,
							}
						}
						repo.Proxied = append(repo.Proxied, mirror)
					}
					target.Repositories = append(target.Repositories, repo)
				}
			}

		case "frontend":
			var frontendSettings struct {
				Title                string `json:"title"`
				Description          string `json:"description"`
				OrganizationWebsite  string `json:"organizationWebsite"`
				OrganizationLogo     string `json:"organizationLogo"`
				ICPLicense           string `json:"icpLicense"`
				PublicSecurityFiling string `json:"publicSecurityFiling"`
			}
			if err := json.UnmarshalOf([]byte(content), &frontendSettings); err == nil {
				target.Title = frontendSettings.Title
				target.Description = frontendSettings.Description
				target.OrganizationWebsite = frontendSettings.OrganizationWebsite
				target.OrganizationLogo = frontendSettings.OrganizationLogo
				target.ICPLicense = frontendSettings.ICPLicense
				target.PublicSecurityFiling = frontendSettings.PublicSecurityFiling
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate settings: %w", err)
	}

	return nil
}

func parseTimestamp(val string) (time.Time, error) {
	val = strings.TrimSpace(val)
	// Try RFC3339
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return t, nil
	}
	// Try standard ISO formats
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, val); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("unrecognized timestamp format")
}
