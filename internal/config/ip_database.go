/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package config

import "strings"

type IPDatabaseConfig struct {
	Mode            string `json:"mode" yaml:"mode"`                           // "disabled", "mmdb", "api"
	Vendor          string `json:"vendor" yaml:"vendor"`                       // "ip-api", "ipinfo", "custom"
	APIEndpoint     string `json:"api_endpoint" yaml:"api_endpoint"`           // API endpoint template or URL
	APIKey          string `json:"api_key" yaml:"api_key"`                     // Optional API key/token
	CacheTTLSeconds int64  `json:"cache_ttl_seconds" yaml:"cache_ttl_seconds"` // Cache lifetime in seconds (default: 86400)
	MMDBPath        string `json:"mmdb_path" yaml:"mmdb_path"`                 // Stored path of uploaded mmdb file
	MMDBFilename    string `json:"mmdb_filename" yaml:"mmdb_filename"`         // Original uploaded filename
	MMDBFileSize    int64  `json:"mmdb_file_size" yaml:"mmdb_file_size"`
	MMDBUploadedAt  int64  `json:"mmdb_uploaded_at" yaml:"mmdb_uploaded_at"`
}

func DefaultIPDatabaseConfig() IPDatabaseConfig {
	return IPDatabaseConfig{
		Mode:            "disabled",
		Vendor:          "ip-api",
		APIEndpoint:     "http://ip-api.com/json/%s",
		CacheTTLSeconds: 86400,
	}
}

func (c *IPDatabaseConfig) setDefaults() {
	if c.Mode == "" {
		c.Mode = "disabled"
	}
	if c.Vendor == "" {
		c.Vendor = "ip-api"
	}
	if c.APIEndpoint == "" {
		if c.Vendor == "ip-api" {
			c.APIEndpoint = "http://ip-api.com/json/%s"
		} else if c.Vendor == "ipinfo" {
			c.APIEndpoint = "https://ipinfo.io/%s/json"
		}
	}
	if c.CacheTTLSeconds <= 0 {
		c.CacheTTLSeconds = 86400
	}
}

func (c IPDatabaseConfig) DeepCopy() IPDatabaseConfig {
	return IPDatabaseConfig{
		Mode:            strings.Clone(c.Mode),
		Vendor:          strings.Clone(c.Vendor),
		APIEndpoint:     strings.Clone(c.APIEndpoint),
		APIKey:          strings.Clone(c.APIKey),
		CacheTTLSeconds: c.CacheTTLSeconds,
		MMDBPath:        strings.Clone(c.MMDBPath),
		MMDBFilename:    strings.Clone(c.MMDBFilename),
		MMDBFileSize:    c.MMDBFileSize,
		MMDBUploadedAt:  c.MMDBUploadedAt,
	}
}
