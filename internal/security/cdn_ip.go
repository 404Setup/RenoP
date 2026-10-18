/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package security

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goccy/go-json"
)

// defaultCDNPrefixes holds built-in CIDR blocks for major CDNs (Cloudflare, AWS CloudFront, Fastly).
var defaultCDNPrefixStrings = []string{
	// Cloudflare IPv4
	"173.245.48.0/20",
	"103.21.244.0/22",
	"103.22.200.0/22",
	"103.31.4.0/22",
	"141.101.64.0/18",
	"108.162.192.0/18",
	"190.93.240.0/20",
	"188.114.96.0/20",
	"197.234.240.0/22",
	"198.41.128.0/17",
	"162.158.0.0/15",
	"104.16.0.0/13",
	"104.24.0.0/14",
	"172.64.0.0/13",
	"131.0.72.0/22",
	// Cloudflare IPv6
	"2400:cb00::/32",
	"2606:4700::/32",
	"2803:f800::/32",
	"2405:b500::/32",
	"2405:8100::/32",
	"2a06:98c0::/29",
	"2c0f:f248::/32",

	// AWS CloudFront IPv4 & IPv6
	"13.32.0.0/15",
	"13.35.0.0/16",
	"13.224.0.0/14",
	"13.249.0.0/16",
	"18.64.0.0/14",
	"18.68.0.0/14",
	"52.84.0.0/15",
	"54.192.0.0/16",
	"54.230.0.0/16",
	"54.239.128.0/18",
	"54.239.192.0/19",
	"54.240.128.0/18",
	"99.84.0.0/16",
	"99.86.0.0/16",
	"143.204.0.0/16",
	"204.246.164.0/22",
	"204.246.168.0/22",
	"205.251.192.0/19",
	"205.251.249.0/24",
	"2600:9000::/28",

	// Fastly IPv4 & IPv6
	"23.235.32.0/20",
	"43.249.72.0/22",
	"103.244.50.0/24",
	"103.245.222.0/23",
	"103.245.224.0/24",
	"104.156.80.0/20",
	"140.248.64.0/18",
	"140.248.128.0/17",
	"146.75.0.0/16",
	"151.101.0.0/16",
	"157.52.64.0/18",
	"167.82.0.0/17",
	"167.82.128.0/20",
	"167.82.160.0/20",
	"167.82.224.0/20",
	"172.111.64.0/18",
	"185.31.16.0/22",
	"199.27.72.0/21",
	"199.232.0.0/16",
	"2a04:4e40::/32",
	"2a04:4e42::/32",
}

// CDNManager coordinates static and dynamically updated CDN IP ranges and local IP detection.
type CDNManager struct {
	mu            sync.RWMutex
	prefixes      []netip.Prefix
	lastFetchedAt time.Time
	httpClient    *http.Client
	running       atomic.Bool
	stopCh        chan struct{}
}

var globalCDNManager = newCDNManager()

func newCDNManager() *CDNManager {
	prefixes := make([]netip.Prefix, 0, len(defaultCDNPrefixStrings)+64)
	for _, s := range defaultCDNPrefixStrings {
		if p, err := netip.ParsePrefix(s); err == nil {
			prefixes = append(prefixes, p)
		}
	}
	m := &CDNManager{
		prefixes: prefixes,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		stopCh: make(chan struct{}),
	}
	return m
}

// StartCDNUpdater initializes background refresh of CDN IP ranges.
func StartCDNUpdater() {
	if globalCDNManager.running.CompareAndSwap(false, true) {
		go globalCDNManager.runUpdater()
	}
}

// StopCDNUpdater stops background refresh.
func StopCDNUpdater() {
	if globalCDNManager.running.CompareAndSwap(true, false) {
		close(globalCDNManager.stopCh)
	}
}

func (m *CDNManager) runUpdater() {
	// First initial refresh in background
	select {
	case <-time.After(2 * time.Second):
		m.refresh()
	case <-m.stopCh:
		return
	}

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.refresh()
		case <-m.stopCh:
			return
		}
	}
}

func (m *CDNManager) refresh() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	var newPrefixes []netip.Prefix
	addPrefix := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || strings.HasPrefix(s, "#") {
			return
		}
		if pfx, err := netip.ParsePrefix(s); err == nil {
			newPrefixes = append(newPrefixes, pfx)
		}
	}

	// 1. Cloudflare IPv4
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.cloudflare.com/ips-v4", nil); err == nil {
		if resp, err := m.httpClient.Do(req); err == nil && resp.StatusCode == http.StatusOK {
			scanner := bufio.NewScanner(resp.Body)
			for scanner.Scan() {
				addPrefix(scanner.Text())
			}
			_ = scanner.Err()
			resp.Body.Close()
		}
	}

	// 2. Cloudflare IPv6
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.cloudflare.com/ips-v6", nil); err == nil {
		if resp, err := m.httpClient.Do(req); err == nil && resp.StatusCode == http.StatusOK {
			scanner := bufio.NewScanner(resp.Body)
			for scanner.Scan() {
				addPrefix(scanner.Text())
			}
			_ = scanner.Err()
			resp.Body.Close()
		}
	}

	// 3. AWS CloudFront
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://d7uri8nf7uskq.cloudfront.net/tools/list-cloudfront-ips", nil); err == nil {
		if resp, err := m.httpClient.Do(req); err == nil && resp.StatusCode == http.StatusOK {
			var cfData struct {
				CloudfrontGlobalIpList       []string `json:"CLOUDFRONT_GLOBAL_IP_LIST"`
				CloudfrontRegionalEdgeIpList []string `json:"CLOUDFRONT_REGIONAL_EDGE_IP_LIST"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&cfData); err == nil {
				for _, ip := range cfData.CloudfrontGlobalIpList {
					addPrefix(ip)
				}
				for _, ip := range cfData.CloudfrontRegionalEdgeIpList {
					addPrefix(ip)
				}
			}
			resp.Body.Close()
		}
	}

	// 4. Fastly
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.fastly.com/public-ip-list", nil); err == nil {
		if resp, err := m.httpClient.Do(req); err == nil && resp.StatusCode == http.StatusOK {
			var fastlyData struct {
				Addresses     []string `json:"addresses"`
				IPv6Addresses []string `json:"ipv6_addresses"`
			}
			if body, err := io.ReadAll(resp.Body); err == nil {
				if err := json.UnmarshalOf(body, &fastlyData); err == nil {
					for _, ip := range fastlyData.Addresses {
						addPrefix(ip)
					}
					for _, ip := range fastlyData.IPv6Addresses {
						addPrefix(ip)
					}
				}
			}
			resp.Body.Close()
		}
	}

	if len(newPrefixes) >= 20 {
		m.mu.Lock()
		// Always retain default prefixes as safety fallback
		merged := make([]netip.Prefix, 0, len(m.prefixes)+len(newPrefixes))
		seen := make(map[netip.Prefix]bool, len(m.prefixes)+len(newPrefixes))
		for _, p := range m.prefixes {
			if !seen[p] {
				seen[p] = true
				merged = append(merged, p)
			}
		}
		for _, p := range newPrefixes {
			if !seen[p] {
				seen[p] = true
				merged = append(merged, p)
			}
		}
		m.prefixes = merged
		m.lastFetchedAt = time.Now()
		m.mu.Unlock()
	}
}

// IsCDNIP returns true if the specified IP address string is a known CDN edge address.
func IsCDNIP(ipStr string) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if err != nil {
		return false
	}
	return IsCDNIPAddr(addr.Unmap())
}

// IsCDNIPAddr returns true if the netip.Addr matches any registered CDN network range.
func IsCDNIPAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	globalCDNManager.mu.RLock()
	defer globalCDNManager.mu.RUnlock()
	for _, pfx := range globalCDNManager.prefixes {
		if pfx.Contains(addr) {
			return true
		}
	}
	return false
}

// IsLocalOrLoopbackIP checks if the IP is loopback, local interface, private network, or link-local.
func IsLocalOrLoopbackIP(ipStr string) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if err != nil {
		return false
	}
	return IsLocalOrLoopbackAddr(addr)
}

// IsLocalOrLoopbackAddr returns true if the address represents localhost, private intranet, or local interfaces.
func IsLocalOrLoopbackAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsInterfaceLocalMulticast() || addr.IsUnspecified() {
		return true
	}

	// Match host interfaces
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if addrs, err := iface.Addrs(); err == nil {
				for _, a := range addrs {
					var ifaceIP net.IP
					switch v := a.(type) {
					case *net.IPNet:
						ifaceIP = v.IP
					case *net.IPAddr:
						ifaceIP = v.IP
					}
					if ifaceIP != nil {
						if ifaceAddr, err := netip.ParseAddr(ifaceIP.String()); err == nil && ifaceAddr.Unmap() == addr {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

// IsProtectedIP checks if the given IP address is forbidden from being banned or restricted.
// Returns (isProtected, reason).
func IsProtectedIP(ipStr string) (bool, string) {
	addr, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if err != nil {
		return true, "invalid IP address"
	}
	addr = addr.Unmap()
	if addr.IsLoopback() {
		return true, "loopback IP address"
	}
	if addr.IsPrivate() {
		return true, "private network IP address"
	}
	if IsLocalOrLoopbackAddr(addr) {
		return true, "local host IP address"
	}
	if IsCDNIPAddr(addr) {
		return true, "CDN edge IP address"
	}
	return false, ""
}
