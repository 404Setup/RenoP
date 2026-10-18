/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package securenet integrates DNSSEC validation and HSTS enforcement for outbound network clients.
package securenet

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"
	"weak"

	"renop/pkg/securenet/dnssec"
	"renop/pkg/securenet/hsts"
	"renop/pkg/securenet/sysdns"
)

var (
	resolverOnce    sync.Once
	defaultResolver *dnssec.Resolver

	hardenedMu         sync.Mutex
	hardenedTransports = make(map[weak.Pointer[http.Transport]]struct{})
)

type pinnedAddrsKey struct{}

type pinnedHostAddrs struct {
	host  string
	addrs []netip.Addr
}

// DefaultResolver returns the process-wide caching DNSSEC-validating resolver.
func DefaultResolver() *dnssec.Resolver {
	resolverOnce.Do(func() {
		defaultResolver = dnssec.NewResolver(sysdns.Servers)
	})
	return defaultResolver
}

// DefaultHSTSPolicy returns the process-wide HSTS policy engine.
func DefaultHSTSPolicy() *hsts.Policy {
	return hsts.DefaultPolicy()
}

// LookupAddrs resolves host with DNSSEC validation when the target zone is signed.
func LookupAddrs(ctx context.Context, host string) ([]netip.Addr, error) {
	addrs, _, err := DefaultResolver().LookupAddrs(ctx, host)
	return addrs, err
}

// LookupIP resolves host into net.IP slices with DNSSEC validation when the target zone is signed.
func LookupIP(ctx context.Context, host string) ([]net.IP, error) {
	addrs, err := LookupAddrs(ctx, host)
	if err != nil {
		return nil, err
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, addr := range addrs {
		ips = append(ips, net.IP(addr.AsSlice()))
	}
	return ips, nil
}

// LookupTXT resolves TXT records for host with DNSSEC validation when the target zone is signed.
func LookupTXT(ctx context.Context, host string) ([]string, error) {
	values, _, err := DefaultResolver().LookupTXT(ctx, host)
	return values, err
}

// ValidateHost authenticates the DNSSEC chain of host without returning its addresses.
// Non-validation errors (such as unreachable DNS in proxy-only environments) are ignored.
func ValidateHost(ctx context.Context, host string) error {
	h := normalizeDialHost(host)
	if h == "" {
		return nil
	}
	return DefaultResolver().Validate(ctx, h)
}

// ValidateURL checks u against both HSTS policy and DNSSEC validation.
func ValidateURL(ctx context.Context, u *url.URL) error {
	if err := DefaultHSTSPolicy().ValidateURL(u); err != nil {
		return err
	}
	if u == nil {
		return nil
	}
	return ValidateHost(ctx, u.Hostname())
}

// ValidateRequest checks req against both HSTS policy and DNSSEC validation.
func ValidateRequest(req *http.Request) error {
	if _, err := DefaultHSTSPolicy().ValidateRequest(req); err != nil {
		return err
	}
	if req == nil || req.URL == nil {
		return nil
	}
	return ValidateHost(req.Context(), req.URL.Hostname())
}

// WithPinnedAddrs returns a child context that pins connections for host to the pre-validated
// addresses in addrs, allowing callers to reuse cached HTTP clients without mutating TLS ServerName.
func WithPinnedAddrs(ctx context.Context, host string, addrs ...netip.Addr) context.Context {
	norm := normalizeDialHost(host)
	if norm == "" || len(addrs) == 0 {
		return ctx
	}
	cleaned := make([]netip.Addr, 0, len(addrs))
	for _, a := range addrs {
		if a.IsValid() {
			cleaned = append(cleaned, a.Unmap())
		}
	}
	if len(cleaned) == 0 {
		return ctx
	}
	return context.WithValue(ctx, pinnedAddrsKey{}, pinnedHostAddrs{
		host:  norm,
		addrs: cleaned,
	})
}

// WithPinnedIPs returns a child context that pins connections for host to the pre-validated net.IP list.
func WithPinnedIPs(ctx context.Context, host string, ips ...net.IP) context.Context {
	addrs := make([]netip.Addr, 0, len(ips))
	for _, ip := range ips {
		if addr, ok := netip.AddrFromSlice(ip); ok {
			addrs = append(addrs, addr.Unmap())
		}
	}
	return WithPinnedAddrs(ctx, host, addrs...)
}

func pinnedForHost(ctx context.Context, host string) ([]netip.Addr, bool) {
	if ctx == nil {
		return nil, false
	}
	p, ok := ctx.Value(pinnedAddrsKey{}).(pinnedHostAddrs)
	if !ok || len(p.addrs) == 0 {
		return nil, false
	}
	if p.host != normalizeDialHost(host) {
		return nil, false
	}
	return p.addrs, true
}

// DialContext returns a DialContext function that enforces HSTS and performs DNSSEC-validated
// resolution (or uses context-pinned addresses) before establishing a socket connection.
func DialContext(timeout, keepAlive time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if keepAlive == 0 {
		keepAlive = 30 * time.Second
	}
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: keepAlive,
	}
	base := func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		addrs, ok := pinnedForHost(ctx, host)
		if !ok {
			addrs, err = LookupAddrs(ctx, host)
			if err != nil {
				return nil, err
			}
		}
		if len(addrs) == 0 {
			return nil, &net.DNSError{Err: "no addresses found", Name: host, IsNotFound: true}
		}
		var lastErr error
		for _, ip := range addrs {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			target := net.JoinHostPort(ip.String(), port)
			conn, dialErr := dialer.DialContext(ctx, network, target)
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		if lastErr == nil {
			lastErr = errors.New("connection failed")
		}
		return nil, lastErr
	}
	return hsts.WrapDialContext(base, DefaultHSTSPolicy())
}

// WrapProxyDialContext wraps a proxy dialer (such as a SOCKS5 dialer) so that both HSTS
// and DNSSEC validation are enforced for the target host before dialing through the proxy.
func WrapProxyDialContext(
	base func(ctx context.Context, network, addr string) (net.Conn, error),
) func(ctx context.Context, network, addr string) (net.Conn, error) {
	if base == nil {
		return nil
	}
	wrapped := func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			host = addr
		}
		if err := ValidateHost(ctx, host); err != nil {
			return nil, err
		}
		return base(ctx, network, addr)
	}
	return hsts.WrapDialContext(wrapped, DefaultHSTSPolicy())
}

// WrapProxyFunc wraps an HTTP transport Proxy selector to enforce HSTS and DNSSEC validation
// when a proxy URL is selected. If base is nil, WrapProxyFunc returns nil.
func WrapProxyFunc(
	base func(*http.Request) (*url.URL, error),
) func(*http.Request) (*url.URL, error) {
	if base == nil {
		return nil
	}
	policy := DefaultHSTSPolicy()
	return func(req *http.Request) (*url.URL, error) {
		if _, err := policy.ValidateRequest(req); err != nil {
			return nil, err
		}
		proxyURL, err := base(req)
		if err != nil || proxyURL == nil {
			return proxyURL, err
		}
		if req != nil && req.URL != nil {
			if err := ValidateHost(req.Context(), req.URL.Hostname()); err != nil {
				return nil, err
			}
		}
		if err := ValidateHost(req.Context(), proxyURL.Hostname()); err != nil {
			return nil, err
		}
		return proxyURL, nil
	}
}

// WrapCheckRedirect wraps an http.Client CheckRedirect callback with HSTS validation across all hops.
func WrapCheckRedirect(
	base func(req *http.Request, via []*http.Request) error,
) func(req *http.Request, via []*http.Request) error {
	return hsts.WrapCheckRedirect(base, DefaultHSTSPolicy())
}

// HardenTransport configures t with DNSSEC-validated dialing and HSTS protocol enforcement.
// Calling HardenTransport multiple times on the same *http.Transport is idempotent.
func HardenTransport(t *http.Transport) *http.Transport {
	if t == nil {
		return nil
	}
	key := weak.Make(t)
	hardenedMu.Lock()
	for k := range hardenedTransports {
		if k.Value() == nil {
			delete(hardenedTransports, k)
		}
	}
	_, alreadyHardened := hardenedTransports[key]
	if !alreadyHardened {
		hardenedTransports[key] = struct{}{}
	}
	hardenedMu.Unlock()

	if !alreadyHardened {
		if t.DialContext == nil {
			t.DialContext = DialContext(30*time.Second, 30*time.Second)
		} else {
			t.DialContext = hsts.WrapDialContext(t.DialContext, DefaultHSTSPolicy())
		}
		if t.Proxy != nil {
			t.Proxy = WrapProxyFunc(t.Proxy)
		}
	}
	return hsts.AttachTransport(t, DefaultHSTSPolicy())
}

// CloneTransport clones t and applies HardenTransport to the cloned transport.
func CloneTransport(t *http.Transport) *http.Transport {
	if t == nil {
		return HardenTransport(&http.Transport{})
	}
	return HardenTransport(t.Clone())
}

func normalizeDialHost(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.IndexByte(s, ':') >= 0 {
		if h, _, err := net.SplitHostPort(s); err == nil {
			s = h
		} else if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
			s = s[1 : len(s)-1]
		}
	}
	s = strings.TrimSuffix(s, ".")
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			return strings.ToLower(s)
		}
	}
	return s
}
