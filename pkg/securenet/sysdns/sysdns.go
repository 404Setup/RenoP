/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package sysdns discovers the recursive resolvers configured for the operating system. The
// result only selects where DNS messages are sent: answers are validated by the dnssec package
// and are never trusted because of the server that returned them.
package sysdns

import (
	"net"
	"net/netip"
)

// Fallback resolvers are consulted after the system resolvers so that validation still works when
// the local resolver strips DNSSEC records. They are public recursive resolvers.
func fallback() []string {
	return []string{"1.1.1.1:53", "9.9.9.9:53", "8.8.8.8:53", "[2606:4700:4700::1111]:53", "[2620:fe::fe]:53"}
}

// Servers returns the system resolvers followed by the public fallbacks as "host:port" strings.
func Servers() []string {
	system := discover()
	seen := make(map[string]struct{}, len(system)+5)
	out := make([]string, 0, len(system)+5)
	for _, group := range [][]string{system, fallback()} {
		for _, server := range group {
			if _, dup := seen[server]; dup {
				continue
			}
			seen[server] = struct{}{}
			out = append(out, server)
		}
	}
	return out
}

// hostPort normalizes an address and rejects unusable entries.
func hostPort(ip netip.Addr) string {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsUnspecified() || ip.IsMulticast() {
		return ""
	}
	// Link-local IPv6 servers require a zone that is not portable across interfaces.
	if ip.Is6() && ip.IsLinkLocalUnicast() && ip.Zone() == "" {
		return ""
	}
	return net.JoinHostPort(ip.String(), "53")
}
