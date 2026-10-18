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
	"testing"
)

func TestCDNIPDetection(t *testing.T) {
	// Cloudflare IPs
	cfIPs := []string{
		"173.245.48.5",
		"103.21.244.1",
		"104.16.12.34",
		"172.64.10.20",
		"162.158.1.1",
		"2606:4700:4700::1111",
	}
	for _, ip := range cfIPs {
		if !IsCDNIP(ip) {
			t.Errorf("Expected %s to be recognized as CDN IP", ip)
		}
		if protected, reason := IsProtectedIP(ip); !protected {
			t.Errorf("Expected %s to be protected, got reason: %s", ip, reason)
		}
	}

	// CloudFront IPs
	cfFrontIPs := []string{
		"13.32.1.2",
		"54.230.1.1",
		"99.84.1.1",
		"205.251.192.5",
	}
	for _, ip := range cfFrontIPs {
		if !IsCDNIP(ip) {
			t.Errorf("Expected CloudFront %s to be recognized as CDN IP", ip)
		}
	}

	// Fastly IPs
	fastlyIPs := []string{
		"151.101.1.1",
		"199.232.1.1",
	}
	for _, ip := range fastlyIPs {
		if !IsCDNIP(ip) {
			t.Errorf("Expected Fastly %s to be recognized as CDN IP", ip)
		}
	}

	// Local & Private IPs
	localIPs := []string{
		"127.0.0.1",
		"::1",
		"192.168.1.100",
		"10.0.0.1",
		"172.16.0.5",
	}
	for _, ip := range localIPs {
		if !IsLocalOrLoopbackIP(ip) {
			t.Errorf("Expected %s to be recognized as local/loopback/private IP", ip)
		}
		if protected, _ := IsProtectedIP(ip); !protected {
			t.Errorf("Expected %s to be protected from ban", ip)
		}
	}

	// Public non-CDN client IP
	clientIP := "8.8.8.8"
	if IsCDNIP(clientIP) {
		t.Errorf("Expected 8.8.8.8 to NOT be a CDN IP")
	}
	if protected, _ := IsProtectedIP(clientIP); protected {
		t.Errorf("Expected 8.8.8.8 to NOT be protected")
	}
}
