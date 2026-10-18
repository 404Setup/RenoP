/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

//go:build windows

package network

import (
	"os/exec"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func readOSSystemProxy() systemProxyConfig {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err == nil {
		defer key.Close()
		enabled, _, errEnable := key.GetIntegerValue("ProxyEnable")
		server, _, errServer := key.GetStringValue("ProxyServer")
		override, _, _ := key.GetStringValue("ProxyOverride")
		if errEnable == nil && enabled != 0 && errServer == nil && strings.TrimSpace(server) != "" {
			return systemProxyConfig{
				Enabled:  true,
				Server:   strings.TrimSpace(server),
				Override: strings.TrimSpace(override),
			}
		}
	}

	// Fallback to git global proxy if configured.
	for _, gitKey := range []string{"https.proxy", "http.proxy"} {
		if out, err := exec.Command("git", "config", "--global", "--get", gitKey).Output(); err == nil {
			if val := strings.TrimSpace(string(out)); val != "" {
				return systemProxyConfig{Enabled: true, Server: val}
			}
		}
	}
	return systemProxyConfig{}
}
