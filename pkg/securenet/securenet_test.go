/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package securenet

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
	"net/netip"
	"testing"
	"time"

	"renop/pkg/securenet/hsts"
)

type memListener struct {
	ch   chan net.Conn
	done chan struct{}
}

func (l *memListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *memListener) Close() error { return nil }

func (l *memListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 443}
}

func TestHardenTransportAndPinnedAddrs(t *testing.T) {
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

	ln := &memListener{
		ch:   make(chan net.Conn, 16),
		done: make(chan struct{}),
	}
	srvTLS := &tls.Config{
		MinVersion: tls.VersionTLS12,
		Certificates: []tls.Certificate{{
			Certificate: [][]byte{der},
			PrivateKey:  priv,
			Leaf:        cert,
		}},
	}
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Strict-Transport-Security", "max-age=3600; includeSubDomains")
			_, _ = io.WriteString(w, "ok:"+r.Host)
		}),
	}
	go func() {
		_ = srv.Serve(tls.NewListener(ln, srvTLS))
	}()
	t.Cleanup(func() {
		close(ln.done)
		_ = srv.Close()
	})

	base := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    pool,
		},
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			c1, c2 := net.Pipe()
			ln.ch <- c2
			return c1, nil
		},
	}
	transport := HardenTransport(base)
	client := &http.Client{
		Transport:     transport,
		CheckRedirect: WrapCheckRedirect(nil),
	}

	if _, ok := client.Transport.(*http.Transport); !ok {
		t.Fatalf("Transport type = %T, want *http.Transport", client.Transport)
	}

	// Preloaded HSTS domain must be blocked on http:// before dialing.
	if _, err := client.Get("http://github.com/404Setup/renop"); !hsts.IsViolation(err) {
		t.Fatalf("expected HSTS violation for http://github.com, got %v", err)
	}

	// Verify context-pinned address lookup helper.
	ctx := WithPinnedIPs(context.Background(), "example.com", net.ParseIP("93.184.216.34"))
	pinned, ok := pinnedForHost(ctx, "Example.COM.")
	if !ok || len(pinned) != 1 || pinned[0] != netip.MustParseAddr("93.184.216.34") {
		t.Fatalf("pinnedForHost = %v, %v", pinned, ok)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com/check", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("HTTPS request failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "ok:example.com" {
		t.Fatalf("unexpected body %q", string(body))
	}

	// Subsequent HTTP request to example.com must now be rejected by learned HSTS policy.
	if _, err := client.Get("http://example.com/check"); !hsts.IsViolation(err) {
		t.Fatalf("expected HSTS violation after learning STS header, got %v", err)
	}
}
