/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package utils

import (
	"crypto/tls"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"renop/pkg/securenet"
)

// SecureCipherSuites restricts TLS 1.2 to authenticated AEAD ciphers with forward secrecy (PFS),
// mitigating BEAST, POODLE, Sweet32, Lucky13, and chosen-ciphertext MITM attacks.
var SecureCipherSuites = []uint16{
	tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
	tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
}

// SecureTLSConfig returns a hardened TLS client configuration providing anti-MITM protection,
// protocol downgrade prevention, and renegotiation defense.
func SecureTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		CipherSuites:       SecureCipherSuites,
		Renegotiation:      tls.RenegotiateNever,
		InsecureSkipVerify: false,
	}
}

// SecureTLSConfigWithServerName returns a hardened TLS configuration with explicit SNI hostname.
func SecureTLSConfigWithServerName(serverName string) *tls.Config {
	cfg := SecureTLSConfig()
	cfg.ServerName = serverName
	return cfg
}

// AntiMITMCheckRedirect protects HTTP clients against SSL-stripping (downgrading HTTPS to HTTP),
// HSTS violations, unbounded redirect loops, and credential leakage across origins.
func AntiMITMCheckRedirect(req *http.Request, via []*http.Request) error {
	if _, err := securenet.DefaultHSTSPolicy().ValidateRequest(req); err != nil {
		return err
	}
	for _, prev := range via {
		if _, err := securenet.DefaultHSTSPolicy().ValidateRequest(prev); err != nil {
			return err
		}
	}
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if len(via) == 0 {
		return nil
	}

	previous := via[len(via)-1]

	// SSL-Stripping Defense: Never allow downgrading from HTTPS to plaintext HTTP.
	if strings.EqualFold(previous.URL.Scheme, "https") && !strings.EqualFold(req.URL.Scheme, "https") {
		return errors.New("redirect must not downgrade HTTPS to insecure HTTP")
	}

	// Cross-Origin Protection: Strip credentials and sensitive headers when switching origin.
	if !SameOrigin(previous.URL, req.URL) {
		req.Header.Del("Authorization")
		req.Header.Del("Proxy-Authorization")
		req.Header.Del("Cookie")
		for k := range req.Header {
			if strings.HasPrefix(strings.ToLower(k), "x-renop-") {
				req.Header.Del(k)
			}
		}
	}

	return nil
}

// SameOrigin reports whether two URLs have matching scheme, host, and port.
func SameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil || !strings.EqualFold(a.Scheme, b.Scheme) ||
		!strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	return EffectivePort(a) == EffectivePort(b)
}

// EffectivePort returns the explicit or default port for a URL.
func EffectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return "443"
	case "http":
		return "80"
	default:
		return ""
	}
}

var DefaultTransport = securenet.HardenTransport(&http.Transport{
	Proxy:                  securenet.WrapProxyFunc(http.ProxyFromEnvironment),
	DialContext:            securenet.DialContext(10*time.Second, 30*time.Second),
	TLSClientConfig:        SecureTLSConfig(),
	DisableCompression:     true,
	DisableKeepAlives:      false,
	MaxIdleConns:           16,
	MaxIdleConnsPerHost:    4,
	MaxConnsPerHost:        64,
	IdleConnTimeout:        30 * time.Second,
	TLSHandshakeTimeout:    10 * time.Second,
	ResponseHeaderTimeout:  15 * time.Second,
	ExpectContinueTimeout:  1 * time.Second,
	MaxResponseHeaderBytes: 256 << 10,
})

// CloneDefaultTransport returns a fresh *http.Transport cloned from DefaultTransport
// with DNSSEC and HSTS enforcement attached.
func CloneDefaultTransport() *http.Transport {
	return securenet.CloneTransport(DefaultTransport)
}

var outboundClientCache sync.Map

// OutboundClient returns a cached *http.Client backed by DefaultTransport with the specified timeout,
// DNSSEC resolution, HSTS validation, and anti-MITM redirect protection enabled.
func OutboundClient(timeout time.Duration) *http.Client {
	if cached, ok := outboundClientCache.Load(timeout); ok {
		return cached.(*http.Client)
	}
	client := &http.Client{
		Transport:     DefaultTransport,
		Timeout:       timeout,
		CheckRedirect: AntiMITMCheckRedirect,
	}
	actual, _ := outboundClientCache.LoadOrStore(timeout, client)
	return actual.(*http.Client)
}
