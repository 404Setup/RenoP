/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package network

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestClientsReuseBoundedTransport(t *testing.T) {
	first := NewClient(time.Second)
	second := NewClient(time.Minute)
	if first == second || first.Timeout == second.Timeout || first.Transport != second.Transport {
		t.Fatal("clients must own their deadlines and reuse pooled connections")
	}
	transport, ok := first.Transport.(*http.Transport)
	if !ok || transport.MaxIdleConns <= 0 || transport.MaxIdleConnsPerHost <= 0 || transport.IdleConnTimeout <= 0 {
		t.Fatal("shared transport must bound idle connection resources")
	}
	if transport == NewTransport() {
		t.Fatal("explicit transport construction must retain caller-owned isolation")
	}
}

func TestProxyEnvironmentPrecedenceAndNoProxy(t *testing.T) {
	for _, test := range []struct {
		name, destination, httpProxy, httpsProxy, allProxy, bypass, expected string
	}{
		{"https precedence", "https://example.com", "", "http://proxy:8080", "socks5://fallback:1080", "", "http://proxy:8080"},
		{"all proxy", "https://example.com", "", "", "socks5://fallback:1080", "", "socks5://fallback:1080"},
		{"http precedence", "http://example.com", "http://proxy:8080", "", "http://fallback:1080", "", "http://proxy:8080"},
		{"CIDR bypass", "https://10.1.2.3", "", "", "http://fallback:1080", "10.0.0.0/8", ""},
		{"port bypass", "https://example.com:443", "", "", "http://fallback:1080", "example.com:443", ""},
		{"port mismatch", "https://example.com:8443", "", "", "http://fallback:1080", "example.com:443", "http://fallback:1080"},
		{"loopback", "https://127.0.0.1", "", "http://proxy:8080", "", "", ""},
		{"IPv6 loopback", "https://[::1]", "", "http://proxy:8080", "", "", ""},
		{"localhost suffix", "https://service.localhost", "", "http://proxy:8080", "", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy", "REQUEST_METHOD"} {
				t.Setenv(name, "")
			}
			t.Setenv("HTTP_PROXY", test.httpProxy)
			t.Setenv("HTTPS_PROXY", test.httpsProxy)
			t.Setenv("ALL_PROXY", test.allProxy)
			t.Setenv("NO_PROXY", test.bypass)
			request, err := http.NewRequest(http.MethodGet, test.destination, nil)
			if err != nil {
				t.Fatal(err)
			}
			proxy, err := resolveSystemProxy(request)
			if err != nil {
				t.Fatal(err)
			}
			actual := ""
			if proxy != nil {
				actual = proxy.String()
			}
			if actual != test.expected {
				t.Fatalf("got proxy %q, want %q", actual, test.expected)
			}
		})
	}
}

func TestSystemProxyParsingAndBypass(t *testing.T) {
	requestURL, err := url.Parse("https://raw.githubusercontent.com/disposable/disposable-email-domains/master/domains.txt")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseSystemProxyForURL(systemProxyConfig{
		Enabled: true,
		Server:  "http=127.0.0.1:7890;https=127.0.0.1:7891;socks=127.0.0.1:7892",
	}, requestURL)
	if err != nil || parsed == nil || parsed.String() != "http://127.0.0.1:7891" {
		t.Fatalf("unexpected https proxy: %v, err=%v", parsed, err)
	}
	bypassed, err := parseSystemProxyForURL(systemProxyConfig{
		Enabled: true, Server: "127.0.0.1:7890", Override: "*.githubusercontent.com;<local>",
	}, requestURL)
	if err != nil || bypassed != nil {
		t.Fatalf("expected wildcard proxy bypass, got %v, err=%v", bypassed, err)
	}
	if !isBypassedByOverride("intranet-box", "<local>") || !IsLoopbackHost("127.0.0.1") {
		t.Fatal("expected local and loopback hosts to bypass proxies")
	}
}

func TestSystemProxyAcceptsExplicitPerProtocolURLs(t *testing.T) {
	destination, err := url.Parse("https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := parseSystemProxyForURL(systemProxyConfig{
		Enabled: true, Server: "http=http://proxy:8080;https=socks5://proxy:1080",
	}, destination)
	if err != nil || proxy == nil || proxy.String() != "socks5://proxy:1080" {
		t.Fatalf("per-protocol proxy was not parsed: %v, %v", proxy, err)
	}
	if _, err := parseSingleProxySpec("unsupported://proxy:8080", "http"); err == nil {
		t.Fatal("unsupported proxy must fail rather than silently connect directly")
	}
	if _, err := parseSingleProxySpec("http://:8080", "http"); err == nil {
		t.Fatal("proxy without a hostname must fail")
	}
	if isBypassedByOverride("2001:db8::1", "<local>") {
		t.Fatal("public IPv6 address must not match local hostname bypass")
	}
}
