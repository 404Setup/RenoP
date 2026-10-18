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

package sysdns

import (
	"errors"
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

func discover() []string {
	size := uint32(15 * 1024)
	var buffer []byte
	for range 3 {
		buffer = make([]byte, size)
		head := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buffer[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC,
			windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_FRIENDLY_NAME,
			0, head, &size)
		if err == nil {
			return collect(head)
		}
		if !errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) {
			return nil
		}
	}
	return nil
}

func collect(head *windows.IpAdapterAddresses) []string {
	var servers []string
	for adapter := head; adapter != nil; adapter = adapter.Next {
		if adapter.OperStatus != windows.IfOperStatusUp {
			continue
		}
		for dnsServer := adapter.FirstDnsServerAddress; dnsServer != nil; dnsServer = dnsServer.Next {
			sockaddr := dnsServer.Address.Sockaddr
			if sockaddr == nil {
				continue
			}
			var ip netip.Addr
			switch sockaddr.Addr.Family {
			case windows.AF_INET:
				raw := (*windows.RawSockaddrInet4)(unsafe.Pointer(sockaddr))
				ip = netip.AddrFrom4(raw.Addr)
			case windows.AF_INET6:
				raw := (*windows.RawSockaddrInet6)(unsafe.Pointer(sockaddr))
				ip = netip.AddrFrom16(raw.Addr)
			default:
				continue
			}
			// Windows lists the site-local fec0:0:0:ffff::1-3 placeholders for unconfigured IPv6.
			if ip.Is6() && ip.As16()[0] == 0xfe && ip.As16()[1]&0xc0 == 0xc0 {
				continue
			}
			if server := hostPort(ip); server != "" {
				servers = append(servers, server)
			}
		}
	}
	return servers
}
