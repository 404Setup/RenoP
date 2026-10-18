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
	"bytes"
	"io"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"go.yaml.in/yaml/v4"

	"renop/internal/core"
)

// ParseTokensFile parses access tokens from a JSON or YAML tokens file (e.g., tokens.json or tokens.dat).
func ParseTokensFile(r io.Reader) ([]ReposiliteToken, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, nil
	}

	// Try Reposilite 3 JSON export format (AccessTokenDetails array)
	var v3Export []struct {
		AccessToken struct {
			Identifier struct {
				Type  string `json:"type"`
				Value int64  `json:"value"`
			} `json:"identifier"`
			Name            string `json:"name"`
			EncryptedSecret string `json:"encryptedSecret"`
			Secret          string `json:"secret"`
			CreatedAt       any    `json:"createdAt"`
			Description     string `json:"description"`
			ExpiresAt       any    `json:"expiresAt"`
		} `json:"accessToken"`
		Permissions []struct {
			Identifier string `json:"identifier"`
			Shortcut   string `json:"shortcut"`
		} `json:"permissions"`
		Routes []struct {
			Path       string `json:"path"`
			Permission struct {
				Identifier string `json:"identifier"`
				Shortcut   string `json:"shortcut"`
			} `json:"permission"`
		} `json:"routes"`
	}

	if err := json.UnmarshalOf(data, &v3Export); err == nil && len(v3Export) > 0 && v3Export[0].AccessToken.Name != "" {
		var tokens []ReposiliteToken
		for _, item := range v3Export {
			sec := item.AccessToken.EncryptedSecret
			if sec == "" {
				sec = item.AccessToken.Secret
			}
			createdStr := formatAnyDate(item.AccessToken.CreatedAt)
			exp := parseAnyTimestamp(item.AccessToken.ExpiresAt)

			perms := make([]string, 0, len(item.Permissions))
			for _, p := range item.Permissions {
				if p.Identifier != "" {
					perms = append(perms, p.Identifier)
				} else if p.Shortcut != "" {
					perms = append(perms, p.Shortcut)
				}
			}

			routes := make([]ReposiliteRoute, 0, len(item.Routes))
			for _, rt := range item.Routes {
				permStr := rt.Permission.Identifier
				if permStr == "" {
					permStr = rt.Permission.Shortcut
				}
				routes = append(routes, ReposiliteRoute{
					Path:       rt.Path,
					Permission: permStr,
				})
			}

			tokens = append(tokens, ReposiliteToken{
				ID:          item.AccessToken.Identifier.Value,
				Name:        item.AccessToken.Name,
				Secret:      sec,
				CreatedAt:   createdStr,
				Description: item.AccessToken.Description,
				ExpiresAt:   exp,
				Permissions: perms,
				Routes:      routes,
			})
		}
		return tokens, nil
	}

	// 2. Try generic flat JSON or YAML token list
	var flatTokens []struct {
		ID          int64  `json:"id" yaml:"id"`
		Name        string `json:"name" yaml:"name"`
		Alias       string `json:"alias" yaml:"alias"`
		Secret      string `json:"secret" yaml:"secret"`
		Password    string `json:"password" yaml:"password"`
		CreatedAt   any    `json:"createdAt" yaml:"createdAt"`
		Description string `json:"description" yaml:"description"`
		ExpiresAt   any    `json:"expiresAt" yaml:"expiresAt"`
		Permissions []any  `json:"permissions" yaml:"permissions"`
		Routes      []struct {
			Path       string `json:"path" yaml:"path"`
			Permission any    `json:"permission" yaml:"permission"`
		} `json:"routes" yaml:"routes"`
	}

	// Try JSON first
	errJSON := json.UnmarshalOf(data, &flatTokens)
	if errJSON != nil || len(flatTokens) == 0 {
		// Fallback to YAML
		_ = yaml.Unmarshal(data, &flatTokens)
	}

	if len(flatTokens) > 0 {
		var tokens []ReposiliteToken
		for _, item := range flatTokens {
			name := item.Name
			if name == "" {
				name = item.Alias
			}
			if name == "" {
				continue
			}

			sec := item.Secret
			if sec == "" {
				sec = item.Password
			}

			createdStr := formatAnyDate(item.CreatedAt)
			exp := parseAnyTimestamp(item.ExpiresAt)

			var perms []string
			for _, p := range item.Permissions {
				if s, ok := p.(string); ok && s != "" {
					perms = append(perms, s)
				}
			}

			var routes []ReposiliteRoute
			for _, rt := range item.Routes {
				permStr := ""
				switch v := rt.Permission.(type) {
				case string:
					permStr = v
				case map[string]any:
					if id, ok := v["identifier"].(string); ok {
						permStr = id
					} else if sc, ok := v["shortcut"].(string); ok {
						permStr = sc
					}
				}
				routes = append(routes, ReposiliteRoute{
					Path:       rt.Path,
					Permission: permStr,
				})
			}

			tokens = append(tokens, ReposiliteToken{
				ID:          item.ID,
				Name:        name,
				Secret:      sec,
				CreatedAt:   createdStr,
				Description: item.Description,
				ExpiresAt:   exp,
				Permissions: perms,
				Routes:      routes,
			})
		}
		if len(tokens) > 0 {
			return tokens, nil
		}
	}

	return nil, nil
}

func formatAnyDate(v any) string {
	if v == nil {
		return time.Now().UTC().Format(time.RFC3339)
	}
	switch val := v.(type) {
	case string:
		return val
	case []any:
		// e.g. Jackson LocalDate serialized as [2024, 1, 15]
		if len(val) >= 3 {
			y, _ := val[0].(float64)
			m, _ := val[1].(float64)
			d, _ := val[2].(float64)
			return time.Date(int(y), time.Month(int(m)), int(d), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		}
	}
	return time.Now().UTC().Format(time.RFC3339)
}

func parseAnyTimestamp(v any) *time.Time {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case string:
		if t, err := parseTimestamp(val); err == nil {
			return &t
		}
	case float64:
		// Milliseconds or seconds
		sec := int64(val)
		if sec > 1e11 {
			t := time.UnixMilli(sec)
			return &t
		}
		t := time.Unix(sec, 0)
		return &t
	case int64:
		if val > 1e11 {
			t := time.UnixMilli(val)
			return &t
		}
		t := time.Unix(val, 0)
		return &t
	}
	return nil
}

// ConvertToRenoPToken maps a ReposiliteToken into RenoP's core.AccessToken.
func ConvertToRenoPToken(tok *ReposiliteToken) *core.AccessToken {
	if tok == nil {
		return nil
	}

	name := strings.ToLower(strings.TrimSpace(tok.Name))
	isManager := false

	// Check managerial permissions
	for _, p := range tok.Permissions {
		pLower := strings.ToLower(p)
		if pLower == "manager" || pLower == "m" || pLower == "access-token:manager" || pLower == "admin" {
			isManager = true
			break
		}
	}

	var RenoPPerms []string
	addedPerms := make(map[string]bool)

	addPerm := func(p string) {
		if !addedPerms[p] {
			addedPerms[p] = true
			RenoPPerms = append(RenoPPerms, p)
		}
	}

	if isManager {
		addPerm("manager")
		addPerm("admin")
		addPerm("access-token:manager")
	}

	// Process routes
	for _, route := range tok.Routes {
		cleanPath := strings.Trim(route.Path, "/")
		perm := strings.ToLower(strings.TrimSpace(route.Permission))

		// Determine target repo
		targetRepo := "*"
		if cleanPath != "" && cleanPath != "*" {
			// First segment is the repo name
			parts := strings.Split(cleanPath, "/")
			targetRepo = parts[0]
		}

		isRead := strings.Contains(perm, "read") || strings.Contains(perm, "r")
		isWrite := strings.Contains(perm, "write") || strings.Contains(perm, "w")

		if targetRepo == "*" {
			if isRead {
				addPerm("canview:*")
			}
			if isWrite {
				addPerm("canupdate:*")
			}
		} else {
			if isRead {
				addPerm("canview:" + targetRepo)
			}
			if isWrite {
				addPerm("canupdate:" + targetRepo)
			}
		}

		// Also preserve original route permission as metadata
		addPerm("route:" + route.Path + ":" + route.Permission)
	}

	// Preserve any original custom permissions
	for _, p := range tok.Permissions {
		addPerm(p)
	}

	var expiresAtMillis *int64
	if tok.ExpiresAt != nil {
		ms := tok.ExpiresAt.UnixMilli()
		expiresAtMillis = &ms
	}

	created := tok.CreatedAt
	if created == "" {
		created = time.Now().UTC().Format(time.RFC3339)
	}

	return &core.AccessToken{
		Identifier: core.AccessTokenIdentifier{
			Type:  core.Persistent,
			Value: int32(tok.ID),
		},
		Name:            name,
		EncryptedSecret: tok.Secret,
		Tokens:          []string{},
		CreatedAt:       created,
		Description:     tok.Description,
		ExpiresAt:       expiresAtMillis,
		Permissions:     RenoPPerms,
	}
}
