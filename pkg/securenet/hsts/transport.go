/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package hsts

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"weak"
)

type (
	roundTripPassKey  struct{}
	witnessContextKey struct{}
)

type roundTripPassToken struct {
	transport *http.Transport
	witness   Witness
	used      atomic.Bool
}

type protocolGuard struct {
	transport *http.Transport
	policy    atomic.Pointer[Policy]
}

var (
	attachedMu         sync.Mutex
	attachedTransports = make(map[weak.Pointer[http.Transport]]*protocolGuard)
)

// AttachTransport binds HSTS enforcement to t for both "http" and "https" schemes while
// keeping t as an *http.Transport for callers that inspect transport configuration.
func AttachTransport(t *http.Transport, p *Policy) *http.Transport {
	if t == nil {
		return nil
	}
	if p == nil {
		p = DefaultPolicy()
	}
	_ = p.ensureVerified()

	key := weak.Make(t)
	attachedMu.Lock()
	for k := range attachedTransports {
		if k.Value() == nil {
			delete(attachedTransports, k)
		}
	}
	if existing, ok := attachedTransports[key]; ok {
		existing.policy.Store(p)
		attachedMu.Unlock()
		return t
	}
	guard := &protocolGuard{transport: t}
	guard.policy.Store(p)
	attachedTransports[key] = guard
	attachedMu.Unlock()

	t.RegisterProtocol("http", guard)
	t.RegisterProtocol("https", guard)
	return t
}

func (g *protocolGuard) activePolicy() *Policy {
	if g == nil {
		return DefaultPolicy()
	}
	if p := g.policy.Load(); p != nil {
		return p
	}
	return DefaultPolicy()
}

func (g *protocolGuard) RoundTrip(req *http.Request) (*http.Response, error) {
	p := g.activePolicy()
	if err := p.ensureVerified(); err != nil {
		return nil, err
	}
	if req == nil || req.URL == nil {
		return nil, violation("", "HTTP request or URL is nil")
	}

	if tok, ok := req.Context().Value(roundTripPassKey{}).(*roundTripPassToken); ok && tok != nil {
		if tok.transport == g.transport && tok.used.CompareAndSwap(false, true) {
			if err := p.VerifyWitness(tok.witness, req); err != nil {
				return nil, err
			}
			return nil, http.ErrSkipAltProtocol
		}
	}

	witness, err := p.ValidateRequest(req)
	if err != nil {
		return nil, err
	}

	tok := &roundTripPassToken{
		transport: g.transport,
		witness:   witness,
	}
	ctx := context.WithValue(req.Context(), roundTripPassKey{}, tok)
	ctx = context.WithValue(ctx, witnessContextKey{}, witness)
	innerReq := req.WithContext(ctx)

	resp, err := g.transport.RoundTrip(innerReq)
	if err != nil {
		return nil, err
	}
	if err := p.ObserveResponse(resp); err != nil {
		if resp.Body != nil {
			_ = resp.Body.Close()
		}
		return nil, err
	}
	return resp, nil
}

// WrapDialContext wraps a DialContext function so that connections to HSTS hosts over
// plaintext HTTP schemes or port 80 are rejected even if a caller bypasses RoundTrip.
func WrapDialContext(
	base func(ctx context.Context, network, addr string) (net.Conn, error),
	p *Policy,
) func(ctx context.Context, network, addr string) (net.Conn, error) {
	if base == nil {
		return nil
	}
	if p == nil {
		p = DefaultPolicy()
	}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if err := p.ensureVerified(); err != nil {
			return nil, err
		}
		host, port, splitErr := net.SplitHostPort(addr)
		if splitErr != nil {
			host = addr
		}
		normHost := normalizeHost(host)
		if normHost != "" {
			requires, err := p.RequiresHTTPS(normHost)
			if err != nil {
				return nil, err
			}
			if requires {
				if port == "80" {
					return nil, violation(normHost, "HSTS forbids dialing plaintext port 80 for this host")
				}
				if w, ok := ctx.Value(witnessContextKey{}).(Witness); ok {
					if w.scheme == "http" || w.scheme == "ws" {
						return nil, violation(normHost, "HSTS forbids dialing plaintext scheme for this host")
					}
				}
			}
		}
		return base(ctx, network, addr)
	}
}

// WrapProxy wraps a transport Proxy function to enforce HSTS validation before proxy selection.
// If base is nil, WrapProxy returns nil so direct and SOCKS5 transports retain a nil Proxy field.
func WrapProxy(
	base func(*http.Request) (*url.URL, error),
	p *Policy,
) func(*http.Request) (*url.URL, error) {
	if base == nil {
		return nil
	}
	if p == nil {
		p = DefaultPolicy()
	}
	return func(req *http.Request) (*url.URL, error) {
		if _, err := p.ValidateRequest(req); err != nil {
			return nil, err
		}
		return base(req)
	}
}

// WrapCheckRedirect wraps an http.Client CheckRedirect callback to enforce HSTS across all redirect hops.
func WrapCheckRedirect(
	base func(req *http.Request, via []*http.Request) error,
	p *Policy,
) func(req *http.Request, via []*http.Request) error {
	if p == nil {
		p = DefaultPolicy()
	}
	return func(req *http.Request, via []*http.Request) error {
		if _, err := p.ValidateRequest(req); err != nil {
			return err
		}
		for _, prev := range via {
			if _, err := p.ValidateRequest(prev); err != nil {
				return err
			}
			if prev != nil && prev.URL != nil && req != nil && req.URL != nil {
				if strings.EqualFold(prev.URL.Scheme, "https") && strings.EqualFold(req.URL.Scheme, "http") {
					prevHost := normalizeHost(prev.URL.Host)
					nextHost := normalizeHost(req.URL.Host)
					if prevHost != "" && prevHost == nextHost {
						if reqHTTPS, err := p.RequiresHTTPS(nextHost); err != nil {
							return err
						} else if reqHTTPS {
							return violation(nextHost, "HSTS forbids HTTPS to HTTP redirect downgrade")
						}
					}
				}
			}
		}
		if base != nil {
			return base(req, via)
		}
		return nil
	}
}
