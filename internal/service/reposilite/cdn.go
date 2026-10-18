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
	"bufio"
	"io"
	"strconv"
	"strings"
)

// ParsedCDN represents the structured result of parsing a configuration.cdn file.
type ParsedCDN struct {
	Properties   map[string]string
	Repositories []ReposiliteRepository
}

// ParseCDN reads a Reposilite CDN configuration file.
func ParseCDN(r io.Reader) (*ParsedCDN, error) {
	result := &ParsedCDN{
		Properties:   make(map[string]string),
		Repositories: make([]ReposiliteRepository, 0),
	}

	scanner := bufio.NewScanner(r)
	var blockName string
	var inBlock bool
	var blockDepth int

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		// Handle block start / end
		if strings.Contains(line, "{") {
			before, _, _ := strings.Cut(line, "{")
			blockName = strings.ToLower(strings.TrimSpace(before))
			inBlock = true
			blockDepth++
			continue
		}

		if strings.Contains(line, "}") {
			blockDepth--
			if blockDepth <= 0 {
				inBlock = false
				blockName = ""
				blockDepth = 0
			}
			continue
		}

		if inBlock {
			if blockName == "repositories" {
				// Reposilite 2 repositories block:
				// releases
				// snapshots
				// .private
				repoEntry := strings.Trim(line, `"',`)
				if repoEntry != "" && !strings.Contains(repoEntry, ":") {
					visibility := "PUBLIC"
					repoID := repoEntry
					if strings.HasPrefix(repoID, ".") {
						visibility = "PRIVATE"
						repoID = strings.TrimPrefix(repoID, ".")
					}
					result.Repositories = append(result.Repositories, ReposiliteRepository{
						ID:         repoID,
						Visibility: visibility,
					})
				}
			}
			continue
		}

		// Key-value parsing: key: value
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)

		// Trim quotes
		if (strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`)) ||
			(strings.HasPrefix(val, `'`) && strings.HasSuffix(val, `'`)) {
			val = val[1 : len(val)-1]
		}

		result.Properties[key] = val
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// PopulateFromCDN populates ReposiliteConfig fields using parsed CDN properties.
func (cfg *ReposiliteConfig) PopulateFromCDN(parsed *ParsedCDN) {
	if parsed == nil {
		return
	}

	for k, v := range parsed.Properties {
		switch k {
		case "hostname", "host":
			cfg.Hostname = v
		case "port":
			if p, err := strconv.ParseUint(v, 10, 16); err == nil {
				cfg.Port = uint16(p)
			}
		case "sslenabled", "ssl_enabled":
			cfg.SSLEnabled = strings.EqualFold(v, "true")
		case "sslport", "ssl_port":
			if p, err := strconv.ParseUint(v, 10, 16); err == nil {
				cfg.SSLPort = uint16(p)
			}
		case "keypath", "key_path":
			cfg.KeyPath = v
		case "keypassword", "key_password":
			cfg.KeyPassword = v
		case "basepath", "base_path":
			cfg.BasePath = v
		case "debugenabled", "debug_enabled", "debug":
			cfg.DebugEnabled = strings.EqualFold(v, "true")
		}
	}

	if len(parsed.Repositories) > 0 && len(cfg.Repositories) == 0 {
		cfg.Repositories = append(cfg.Repositories, parsed.Repositories...)
	}
}
