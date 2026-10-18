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
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"
)

type pipeListener struct {
	ch   chan net.Conn
	done chan struct{}
}

func newPipeTLSServer(t *testing.T, handler http.Handler) (*tls.Config, func(context.Context, string, string) (net.Conn, error)) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"example.com", "*.example.com"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)

	srvTLS := &tls.Config{
		MinVersion: tls.VersionTLS12,
		Certificates: []tls.Certificate{{
			Certificate: [][]byte{der},
			PrivateKey:  priv,
			Leaf:        cert,
		}},
	}
	ln := &pipeListener{
		ch:   make(chan net.Conn, 16),
		done: make(chan struct{}),
	}
	srv := &http.Server{Handler: handler}
	go func() {
		_ = srv.Serve(tls.NewListener(ln, srvTLS))
	}()
	t.Cleanup(func() {
		close(ln.done)
		_ = srv.Close()
	})

	clientTLS := &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    pool,
		ServerName: "example.com",
	}
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		c1, c2 := net.Pipe()
		select {
		case ln.ch <- c2:
			return c1, nil
		case <-ln.done:
			_ = c1.Close()
			_ = c2.Close()
			return nil, net.ErrClosed
		case <-ctx.Done():
			_ = c1.Close()
			_ = c2.Close()
			return nil, ctx.Err()
		}
	}
	return clientTLS, dial
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	return nil
}

func (l *pipeListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 443}
}

func TestSourceManifestAndSelfAttestation(t *testing.T) {
	digest, err := computeCanonicalManifestAndVerifyAST(expectedSourceFiles())
	if err != nil {
		t.Fatalf("computeCanonicalManifestAndVerifyAST failed: %v", err)
	}
	if digest != sourceManifestDigest {
		t.Fatalf("sourceManifestDigest mismatch: got %s, want %s", sourceManifestDigest, digest)
	}
	p := NewPolicy()
	if err := p.ensureVerified(); err != nil {
		t.Fatalf("ensureVerified failed: %v", err)
	}
}

func TestPreloadedDomainsRequireHTTPS(t *testing.T) {
	p := NewPolicy()
	for _, host := range []string{
		"github.com",
		"api.github.com",
		"sub.github.com",
		"crates.io",
		"index.crates.io",
		"registry.npmjs.org",
		"codeberg.org",
		"anything.app",
		"portal.bank",
	} {
		reqHTTPS, err := p.RequiresHTTPS(host)
		if err != nil {
			t.Fatalf("RequiresHTTPS(%q) error: %v", host, err)
		}
		if !reqHTTPS {
			t.Fatalf("RequiresHTTPS(%q) = false, want true", host)
		}
		u, _ := url.Parse("http://" + host + "/v1/resource")
		if err := p.ValidateURL(u); !IsViolation(err) {
			t.Fatalf("ValidateURL(http://%s) = %v, want HSTS violation", host, err)
		}
		uHTTPS, _ := url.Parse("https://" + host + "/v1/resource")
		if err := p.ValidateURL(uHTTPS); err != nil {
			t.Fatalf("ValidateURL(https://%s) = %v, want nil", host, err)
		}
	}

	// Reserved RFC 2606 / RFC 6761 test domains must not be preloaded by default.
	for _, testHost := range []string{
		"example.com",
		"www.example.com",
		"upstream.example",
		"registry.test",
		"localhost",
		"127.0.0.1",
		"[::1]",
	} {
		reqHTTPS, err := p.RequiresHTTPS(testHost)
		if err != nil {
			t.Fatalf("RequiresHTTPS(%q) error: %v", testHost, err)
		}
		if reqHTTPS {
			t.Fatalf("RequiresHTTPS(%q) = true, want false", testHost)
		}
	}
}

func TestDynamicLearningAndMaxAgeZero(t *testing.T) {
	p := NewPolicy()
	const host = "dynamic-secure.org"
	const subHost = "api.dynamic-secure.org"

	hdr := make(http.Header)
	hdr.Set("Strict-Transport-Security", `max-age="31536000"; includeSubDomains; preload`)

	// Plaintext header must be ignored per RFC 6797 §8.1.1.
	if err := p.ObserveHeader(host, false, hdr); err != nil {
		t.Fatal(err)
	}
	if req, err := p.RequiresHTTPS(host); err != nil || req {
		t.Fatalf("plaintext STS header must be ignored, got req=%v err=%v", req, err)
	}

	// TLS header must activate HSTS for both host and subdomains.
	if err := p.ObserveHeader(host, true, hdr); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{host, subHost} {
		if req, err := p.RequiresHTTPS(target); err != nil || !req {
			t.Fatalf("RequiresHTTPS(%q) = %v, %v; want true, nil", target, req, err)
		}
	}

	// max-age=0 over TLS revokes dynamic entry.
	revokeHdr := make(http.Header)
	revokeHdr.Set("Strict-Transport-Security", "max-age=0")
	if err := p.ObserveHeader(host, true, revokeHdr); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{host, subHost} {
		if req, err := p.RequiresHTTPS(target); err != nil || req {
			t.Fatalf("after max-age=0, RequiresHTTPS(%q) = %v, %v; want false, nil", target, req, err)
		}
	}

	// max-age=0 cannot revoke a compiled-in preloaded domain.
	if err := p.ObserveHeader("github.com", true, revokeHdr); err != nil {
		t.Fatal(err)
	}
	if req, err := p.RequiresHTTPS("github.com"); err != nil || !req {
		t.Fatalf("compiled-in preload must not be removable via max-age=0: req=%v err=%v", req, err)
	}
}

func TestTamperDetectionFailsClosed(t *testing.T) {
	const host = "vault-protected.org"
	hdr := make(http.Header)
	hdr.Set("Strict-Transport-Security", "max-age=3600; includeSubDomains")

	t.Run("entry tag bit flip", func(t *testing.T) {
		p := NewPolicy()
		if err := p.ObserveHeader(host, true, hdr); err != nil {
			t.Fatal(err)
		}
		shard := &p.shards[shardIndex(host)]
		entry := shard.entries[host]
		entry.tag[7] ^= 0x80
		shard.entries[host] = entry

		if _, err := p.RequiresHTTPS(host); !IsTampered(err) {
			t.Fatalf("expected IsTampered error, got %v", err)
		}
		// Policy must remain latched in fail-closed state for all hosts.
		if _, err := p.RequiresHTTPS("example.com"); !IsTampered(err) {
			t.Fatalf("expected fail-closed tampered state on subsequent calls, got %v", err)
		}
	})

	t.Run("unauthenticated map deletion", func(t *testing.T) {
		p := NewPolicy()
		if err := p.ObserveHeader(host, true, hdr); err != nil {
			t.Fatal(err)
		}
		shard := &p.shards[shardIndex(host)]
		delete(shard.entries, host)

		if _, err := p.RequiresHTTPS(host); !IsTampered(err) {
			t.Fatalf("expected IsTampered error after map deletion, got %v", err)
		}
	})

	t.Run("shard stateTag mismatch on write", func(t *testing.T) {
		p := NewPolicy()
		if err := p.ObserveHeader(host, true, hdr); err != nil {
			t.Fatal(err)
		}
		shard := &p.shards[shardIndex(host)]
		shard.stateTag[0] ^= 0x01

		if err := p.ObserveHeader(host, true, hdr); !IsTampered(err) {
			t.Fatalf("expected IsTampered error on corrupted stateTag, got %v", err)
		}
	})
}

func TestAttachTransportPreservesTypeAndEnforcesHSTS(t *testing.T) {
	clientTLS, dialPipe := newPipeTLSServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Strict-Transport-Security", "max-age=86400; includeSubDomains")
		_, _ = io.WriteString(w, "secure-ok")
	}))

	p := NewPolicy()
	baseTransport := &http.Transport{
		TLSClientConfig: clientTLS,
		DialContext:     WrapDialContext(dialPipe, p),
	}

	hardened := AttachTransport(baseTransport, p)
	client := &http.Client{
		Transport:     hardened,
		CheckRedirect: WrapCheckRedirect(nil, p),
	}

	// Callers inspecting client.Transport.(*http.Transport) must continue to succeed.
	if _, ok := client.Transport.(*http.Transport); !ok {
		t.Fatalf("client.Transport type = %T, want *http.Transport", client.Transport)
	}

	// Calling AttachTransport again on the same transport must be idempotent.
	AttachTransport(baseTransport, p)

	// 1. Preloaded domain over plaintext http:// must be blocked before dialing.
	if _, err := client.Get("http://github.com/404Setup/renop"); !IsViolation(err) {
		t.Fatalf("expected HSTS violation for http://github.com, got %v", err)
	}

	// 2. HTTPS request to dynamic domain learns Strict-Transport-Security.
	resp, err := client.Get("https://example.com/bootstrap")
	if err != nil {
		t.Fatalf("HTTPS request failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "secure-ok" {
		t.Fatalf("unexpected body %q", string(body))
	}

	// 3. Subsequent plaintext HTTP requests to example.com and sub.example.com must now be blocked.
	for _, insecureURL := range []string{
		"http://example.com/plain",
		"http://sub.example.com/plain",
	} {
		if _, err := client.Get(insecureURL); !IsViolation(err) {
			t.Fatalf("expected HSTS violation for %s after learning STS header, got %v", insecureURL, err)
		}
	}
}

func BenchmarkRequiresHTTPSFastPath(b *testing.B) {
	p := NewPolicy()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := p.RequiresHTTPS("registry.npmjs.org")
		if err != nil {
			b.Fatal(err)
		}
		_, err = p.RequiresHTTPS("mirror.example.com")
		if err != nil {
			b.Fatal(err)
		}
	}
}
