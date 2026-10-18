/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

//go:build !windows

package network

import (
	"os/exec"
	"runtime"
	"strings"
)

func readOSSystemProxy() systemProxyConfig {
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("scutil", "--proxy").Output(); err == nil {
			if cfg := parseDarwinScutilProxy(string(out)); cfg.Enabled {
				return cfg
			}
		}
	}
	for _, gitKey := range []string{"https.proxy", "http.proxy"} {
		if out, err := exec.Command("git", "config", "--global", "--get", gitKey).Output(); err == nil {
			if val := strings.TrimSpace(string(out)); val != "" {
				return systemProxyConfig{Enabled: true, Server: val}
			}
		}
	}
	return systemProxyConfig{}
}

func parseDarwinScutilProxy(output string) systemProxyConfig {
	fields := make(map[string]string)
	for line := range strings.SplitSeq(output, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	var parts []string
	if fields["HTTPEnable"] == "1" && fields["HTTPProxy"] != "" && fields["HTTPPort"] != "" {
		parts = append(parts, "http="+fields["HTTPProxy"]+":"+fields["HTTPPort"])
	}
	if fields["HTTPSEnable"] == "1" && fields["HTTPSProxy"] != "" && fields["HTTPSPort"] != "" {
		parts = append(parts, "https="+fields["HTTPSProxy"]+":"+fields["HTTPSPort"])
	}
	if fields["SOCKSEnable"] == "1" && fields["SOCKSProxy"] != "" && fields["SOCKSPort"] != "" {
		parts = append(parts, "socks="+fields["SOCKSProxy"]+":"+fields["SOCKSPort"])
	}
	if len(parts) == 0 {
		return systemProxyConfig{}
	}
	return systemProxyConfig{
		Enabled: true,
		Server:  strings.Join(parts, ";"),
	}
}
