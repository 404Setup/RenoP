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
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	shardCount       = 16
	maxShardEntries  = 512
	sealDomainPrefix = "renop.securenet.hsts.entry.v1"
	witnessPrefix    = "renop.securenet.hsts.witness.v1"
)

type sealedEntry struct {
	expiresNano       int64
	includeSubdomains bool
	tag               [32]byte
}

type policyShard struct {
	mu          sync.RWMutex
	entries     map[string]sealedEntry
	stateTag    [32]byte
	emptyTag    [32]byte
	maskedCount atomic.Uint64
	countMask   uint64
}

// Policy enforces RFC 6797 HTTP Strict Transport Security with preloaded domains,
// authenticated in-memory dynamic state, and compile-time / runtime anti-tamper attestation.
type Policy struct {
	secret       [32]byte
	witnessSeq   atomic.Uint64
	tampered     atomic.Bool
	selfCheck    sync.Once
	selfCheckErr error
	shards       [shardCount]policyShard
}

// Witness is an unforgeable cryptographic token proving that a request passed HSTS validation.
type Witness struct {
	host   string
	scheme string
	nonce  uint64
	tag    [32]byte
}

var (
	defaultPolicyOnce sync.Once
	defaultPolicyInst *Policy
)

// DefaultPolicy returns the process-wide HSTS policy engine.
func DefaultPolicy() *Policy {
	defaultPolicyOnce.Do(func() {
		defaultPolicyInst = NewPolicy()
	})
	return defaultPolicyInst
}

// NewPolicy creates an isolated HSTS policy engine with fresh per-instance cryptographic keys.
func NewPolicy() *Policy {
	p := newRawPolicy()
	p.ensureVerified()
	return p
}

func newRawPolicy() *Policy {
	p := &Policy{}
	if _, err := rand.Read(p.secret[:]); err != nil {
		panic("hsts: cryptographic randomness is unavailable: " + err.Error())
	}
	for i := range p.shards {
		shard := &p.shards[i]
		shard.entries = make(map[string]sealedEntry)
		var seed [40]byte
		copy(seed[:32], p.secret[:])
		binary.LittleEndian.PutUint64(seed[32:], uint64(i)+1)
		digest := sha256.Sum256(seed[:])
		shard.emptyTag = digest
		shard.stateTag = digest
		mask := binary.LittleEndian.Uint64(digest[:8])
		if mask == 0 {
			mask = 0x9e3779b97f4a7c15
		}
		shard.countMask = mask
		shard.maskedCount.Store(mask)
	}
	return p
}

func (p *Policy) ensureVerified() error {
	if p == nil {
		return tampered("", "HSTS policy is nil")
	}
	p.selfCheck.Do(func() {
		p.selfCheckErr = verifyPackageIntegrity(p)
		if p.selfCheckErr != nil {
			p.tampered.Store(true)
		}
	})
	if p.selfCheckErr != nil {
		return p.selfCheckErr
	}
	if p.tampered.Load() {
		return tampered("", "HSTS policy state was tampered with")
	}
	return nil
}

// RequiresHTTPS reports whether host is required by HSTS (via preload or dynamic learning)
// to use only secure HTTPS transport.
func (p *Policy) RequiresHTTPS(host string) (bool, error) {
	return p.requiresHTTPSAt(host, time.Now().UnixNano())
}

func (p *Policy) requiresHTTPSAt(rawHost string, nowNano int64) (bool, error) {
	if err := p.ensureVerified(); err != nil {
		return false, err
	}
	host := normalizeHost(rawHost)
	if host == "" || isHostIP(host) {
		return false, nil
	}
	preloaded := isPreloadedHost(host)
	dynamic, err := p.lookupDynamic(host, nowNano)
	if err != nil {
		return false, err
	}
	return preloaded || dynamic, nil
}

func (p *Policy) lookupDynamic(host string, nowNano int64) (bool, error) {
	ancestral := false
	for cur := host; cur != ""; {
		shard := &p.shards[shardIndex(cur)]
		count := shard.maskedCount.Load() ^ shard.countMask
		if count != 0 {
			matched, err := p.checkShardHost(shard, cur, count, ancestral, nowNano)
			if err != nil {
				return false, err
			}
			if matched {
				return true, nil
			}
		}
		dot := strings.IndexByte(cur, '.')
		if dot < 0 || dot+1 >= len(cur) {
			break
		}
		cur = cur[dot+1:]
		ancestral = true
	}
	return false, nil
}

func (p *Policy) checkShardHost(shard *policyShard, host string, expectedCount uint64, ancestral bool, nowNano int64) (bool, error) {
	shard.mu.RLock()
	actualCount := uint64(len(shard.entries))
	if actualCount != (shard.maskedCount.Load() ^ shard.countMask) {
		shard.mu.RUnlock()
		p.tampered.Store(true)
		return false, tampered(host, "HSTS shard entry count was modified")
	}
	entry, ok := shard.entries[host]
	shard.mu.RUnlock()
	if !ok {
		return false, nil
	}
	expectedTag := p.computeEntryTag(host, entry.expiresNano, entry.includeSubdomains)
	if subtle.ConstantTimeCompare(entry.tag[:], expectedTag[:]) != 1 {
		p.tampered.Store(true)
		return false, tampered(host, "HSTS entry authentication tag mismatch")
	}
	if nowNano >= entry.expiresNano {
		return false, nil
	}
	if ancestral && !entry.includeSubdomains {
		return false, nil
	}
	return true, nil
}

// ValidateURL verifies that u does not use an insecure scheme when targeting an HSTS host.
func (p *Policy) ValidateURL(u *url.URL) error {
	if err := p.ensureVerified(); err != nil {
		return err
	}
	if u == nil {
		return violation("", "request URL is nil")
	}
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	host := normalizeHost(u.Host)
	if host == "" {
		return nil
	}
	requires, err := p.RequiresHTTPS(host)
	if err != nil {
		return err
	}
	if !requires {
		return nil
	}
	switch scheme {
	case "https", "wss":
		return nil
	case "http", "ws", "":
		return violation(host, "HSTS requires HTTPS for this host")
	default:
		return violation(host, "unsupported scheme for HSTS host")
	}
}

// ValidateRequest validates both req.URL and req.Host against HSTS policy and issues a signed Witness.
func (p *Policy) ValidateRequest(req *http.Request) (Witness, error) {
	if err := p.ensureVerified(); err != nil {
		return Witness{}, err
	}
	if req == nil || req.URL == nil {
		return Witness{}, violation("", "HTTP request or URL is nil")
	}
	if err := p.ValidateURL(req.URL); err != nil {
		return Witness{}, err
	}
	urlHost := normalizeHost(req.URL.Host)
	headerHost := normalizeHost(req.Host)
	scheme := strings.ToLower(strings.TrimSpace(req.URL.Scheme))
	if headerHost != "" && headerHost != urlHost {
		headerRequires, err := p.RequiresHTTPS(headerHost)
		if err != nil {
			return Witness{}, err
		}
		urlRequires, err := p.RequiresHTTPS(urlHost)
		if err != nil {
			return Witness{}, err
		}
		if headerRequires || urlRequires {
			return Witness{}, violation(headerHost, "HTTP Host header does not match URL host for HSTS domain")
		}
	}
	if headerHost != "" {
		headerRequires, err := p.RequiresHTTPS(headerHost)
		if err != nil {
			return Witness{}, err
		}
		if headerRequires && scheme != "https" && scheme != "wss" {
			return Witness{}, violation(headerHost, "HSTS requires HTTPS for Host header domain")
		}
	}
	nonce := p.witnessSeq.Add(1)
	return Witness{
		host:   urlHost,
		scheme: scheme,
		nonce:  nonce,
		tag:    p.computeWitnessTag(urlHost, scheme, nonce),
	}, nil
}

// VerifyWitness verifies in constant time that w is a valid HSTS witness for req.
func (p *Policy) VerifyWitness(w Witness, req *http.Request) error {
	if err := p.ensureVerified(); err != nil {
		return err
	}
	if req == nil || req.URL == nil {
		return violation("", "HTTP request or URL is nil")
	}
	urlHost := normalizeHost(req.URL.Host)
	scheme := strings.ToLower(strings.TrimSpace(req.URL.Scheme))
	if w.nonce == 0 || w.host != urlHost || w.scheme != scheme {
		return tampered(urlHost, "HSTS witness does not match request")
	}
	expected := p.computeWitnessTag(w.host, w.scheme, w.nonce)
	if subtle.ConstantTimeCompare(w.tag[:], expected[:]) != 1 {
		p.tampered.Store(true)
		return tampered(urlHost, "HSTS witness authentication tag is invalid")
	}
	return nil
}

// ObserveResponse inspects an HTTP response and records any valid Strict-Transport-Security policy
// when the response arrived over a completed TLS connection.
func (p *Policy) ObserveResponse(resp *http.Response) error {
	if err := p.ensureVerified(); err != nil {
		return err
	}
	if resp == nil || resp.Request == nil || resp.Request.URL == nil {
		return nil
	}
	host := normalizeHost(resp.Request.URL.Host)
	scheme := strings.ToLower(strings.TrimSpace(resp.Request.URL.Scheme))
	isTLS := resp.TLS != nil && resp.TLS.HandshakeComplete
	if scheme == "https" && !isTLS {
		requires, err := p.RequiresHTTPS(host)
		if err != nil {
			return err
		}
		if requires {
			return violation(host, "HTTPS response for HSTS host lacks a completed TLS handshake")
		}
	}
	return p.ObserveHeader(host, isTLS, resp.Header)
}

// ObserveHeader updates dynamic HSTS policy for host when isTLS is true and header contains
// a syntactically valid Strict-Transport-Security field.
func (p *Policy) ObserveHeader(rawHost string, isTLS bool, header http.Header) error {
	if err := p.ensureVerified(); err != nil {
		return err
	}
	if !isTLS || len(header) == 0 {
		// RFC 6797 §8.1.1: STS headers over non-secure transport MUST be ignored.
		return nil
	}
	host := normalizeHost(rawHost)
	if host == "" || isHostIP(host) {
		// RFC 6797 §8.1.1 / Appendix A: IP literals cannot be HSTS hosts.
		return nil
	}
	values := header.Values("Strict-Transport-Security")
	if len(values) == 0 {
		return nil
	}
	maxAge, includeSubDomains, ok := parseHeader(values)
	if !ok {
		return nil
	}
	nowNano := time.Now().UnixNano()
	return p.applyDirective(host, maxAge, includeSubDomains, nowNano)
}

func (p *Policy) applyDirective(host string, maxAge time.Duration, includeSubDomains bool, nowNano int64) error {
	shard := &p.shards[shardIndex(host)]
	shard.mu.Lock()
	defer shard.mu.Unlock()

	if err := p.verifyShardLocked(shard, host); err != nil {
		return err
	}

	if maxAge <= 0 {
		if old, exists := shard.entries[host]; exists {
			xorBytes32(&shard.stateTag, &old.tag)
			delete(shard.entries, host)
			shard.maskedCount.Store(uint64(len(shard.entries)) ^ shard.countMask)
		}
		return nil
	}

	if _, exists := shard.entries[host]; !exists && len(shard.entries) >= maxShardEntries {
		p.evictOneLocked(shard, nowNano)
	}

	expiresNano := nowNano + maxAge.Nanoseconds()
	tag := p.computeEntryTag(host, expiresNano, includeSubDomains)
	if old, exists := shard.entries[host]; exists {
		xorBytes32(&shard.stateTag, &old.tag)
	}
	shard.entries[host] = sealedEntry{
		expiresNano:       expiresNano,
		includeSubdomains: includeSubDomains,
		tag:               tag,
	}
	xorBytes32(&shard.stateTag, &tag)
	shard.maskedCount.Store(uint64(len(shard.entries)) ^ shard.countMask)
	return nil
}

func (p *Policy) verifyShardLocked(shard *policyShard, host string) error {
	expectedCount := shard.maskedCount.Load() ^ shard.countMask
	if uint64(len(shard.entries)) != expectedCount {
		p.tampered.Store(true)
		return tampered(host, "HSTS shard entry count was modified")
	}
	acc := shard.emptyTag
	for name, entry := range shard.entries {
		expectedEntryTag := p.computeEntryTag(name, entry.expiresNano, entry.includeSubdomains)
		if subtle.ConstantTimeCompare(entry.tag[:], expectedEntryTag[:]) != 1 {
			p.tampered.Store(true)
			return tampered(name, "HSTS entry authentication tag mismatch")
		}
		xorBytes32(&acc, &entry.tag)
	}
	if subtle.ConstantTimeCompare(acc[:], shard.stateTag[:]) != 1 {
		p.tampered.Store(true)
		return tampered(host, "HSTS shard aggregate authentication tag mismatch")
	}
	return nil
}

func (p *Policy) evictOneLocked(shard *policyShard, nowNano int64) {
	var (
		victimName string
		victimExp  int64
		found      bool
	)
	for name, entry := range shard.entries {
		if nowNano >= entry.expiresNano {
			victimName = name
			found = true
			break
		}
		if !found || entry.expiresNano < victimExp {
			victimName = name
			victimExp = entry.expiresNano
			found = true
		}
	}
	if found {
		old := shard.entries[victimName]
		xorBytes32(&shard.stateTag, &old.tag)
		delete(shard.entries, victimName)
	}
}

func (p *Policy) computeEntryTag(host string, expiresNano int64, includeSubdomains bool) [32]byte {
	var buf [256]byte
	n := copy(buf[:], sealDomainPrefix)
	n += copy(buf[n:], p.secret[:])
	binary.LittleEndian.PutUint64(buf[n:n+8], uint64(expiresNano))
	n += 8
	if includeSubdomains {
		buf[n] = 0x5a
	} else {
		buf[n] = 0xa5
	}
	n++
	if n+len(host) <= len(buf) {
		n += copy(buf[n:], host)
		return sha256.Sum256(buf[:n])
	}
	h := sha256.New()
	_, _ = h.Write(buf[:n])
	_, _ = h.Write([]byte(host))
	var out [32]byte
	_ = h.Sum(out[:0])
	return out
}

func (p *Policy) computeWitnessTag(host, scheme string, nonce uint64) [32]byte {
	var buf [256]byte
	n := copy(buf[:], witnessPrefix)
	n += copy(buf[n:], p.secret[:])
	binary.LittleEndian.PutUint64(buf[n:n+8], nonce)
	n += 8
	if n+len(scheme)+1+len(host) <= len(buf) {
		n += copy(buf[n:], scheme)
		buf[n] = '|'
		n++
		n += copy(buf[n:], host)
		return sha256.Sum256(buf[:n])
	}
	h := sha256.New()
	_, _ = h.Write(buf[:n])
	_, _ = h.Write([]byte(scheme))
	_, _ = h.Write([]byte{'|'})
	_, _ = h.Write([]byte(host))
	var out [32]byte
	_ = h.Sum(out[:0])
	return out
}

func xorBytes32(dst, src *[32]byte) {
	for i := range dst {
		dst[i] ^= src[i]
	}
}

func shardIndex(host string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(host); i++ {
		h ^= uint32(host[i])
		h *= 16777619
	}
	return h & (shardCount - 1)
}

func normalizeHost(raw string) string {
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
	if s == "" {
		return ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			return strings.ToLower(s)
		}
	}
	return s
}

func isHostIP(host string) bool {
	if host == "" {
		return false
	}
	if strings.IndexByte(host, ':') >= 0 {
		_, err := netip.ParseAddr(host)
		return err == nil
	}
	last := host[len(host)-1]
	if last < '0' || last > '9' {
		return false
	}
	_, err := netip.ParseAddr(host)
	return err == nil
}
