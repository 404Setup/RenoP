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

package sysdns

import (
	"bufio"
	"net/netip"
	"os"
	"strings"
)

const resolvConf = "/etc/resolv.conf"

func discover() []string {
	file, err := os.Open(resolvConf)
	if err != nil {
		return nil
	}
	defer file.Close()
	return parseResolvConf(bufio.NewScanner(file))
}

func parseResolvConf(scanner *bufio.Scanner) []string {
	var servers []string
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || fields[0] != "nameserver" {
			continue
		}
		ip, err := netip.ParseAddr(fields[1])
		if err != nil {
			continue
		}
		if server := hostPort(ip); server != "" {
			servers = append(servers, server)
		}
		if len(servers) == 4 {
			break
		}
	}
	return servers
}
