/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package dnssec

import (
	"context"
	"crypto"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
)

type fakeZone struct {
	name   string
	key    *dns.DNSKEY
	signer crypto.Signer
	parent *fakeZone
}

type negative struct {
	rcode uint16
	auth  []dns.RR
}

// fakeNet is an in-memory authoritative universe behaving like a recursive resolver.
type fakeNet struct {
	t       *testing.T
	now     time.Time
	sets    map[setKey][]dns.RR
	sigs    map[setKey][]*dns.RRSIG
	neg     map[setKey]negative
	hook    func(*dns.Msg)
	queries atomic.Int32
	locals  []string
	root    *fakeZone
	zones   map[string]*fakeZone
}

func newFakeNet(t *testing.T) *fakeNet {
	t.Helper()
	f := &fakeNet{
		t:    t,
		now:  time.Now(),
		sets: make(map[setKey][]dns.RR),
		sigs: make(map[setKey][]*dns.RRSIG),
		neg:  make(map[setKey]negative),

		zones: make(map[string]*fakeZone),
	}
	f.root = f.newZone(".", nil)
	return f
}

func hdr(name string, ttl uint32) dns.Header {
	return dns.Header{Name: name, TTL: ttl, Class: dns.ClassINET}
}

func (f *fakeNet) sign(zone *fakeZone, set []dns.RR) {
	f.t.Helper()
	sig := dns.NewRRSIG(zone.name, dns.ED25519, zone.key.KeyTag(),
		uint32(f.now.Add(-time.Hour).Unix()), uint32(f.now.Add(14*24*time.Hour).Unix()))
	if err := sig.Sign(zone.signer, cloneSet(set), &dns.SignOption{}); err != nil {
		f.t.Fatalf("sign: %v", err)
	}
	k := setKey{canon(set[0].Header().Name), dns.RRToType(set[0])}
	f.sigs[k] = append(f.sigs[k], sig)
}

func (f *fakeNet) add(zone *fakeZone, rrs ...dns.RR) {
	f.t.Helper()
	k := setKey{canon(rrs[0].Header().Name), dns.RRToType(rrs[0])}
	f.sets[k] = append(f.sets[k], rrs...)
	if zone != nil {
		f.sign(zone, f.sets[k])
	}
}

// newZone creates a signed zone. A parent adds the DS record; the root has none.
func (f *fakeNet) newZone(name string, parent *fakeZone) *fakeZone {
	f.t.Helper()
	key := &dns.DNSKEY{Hdr: hdr(name, 3600)}
	key.Flags, key.Protocol, key.Algorithm = 257, 3, dns.ED25519
	priv, err := key.Generate(256)
	if err != nil {
		f.t.Fatal(err)
	}
	zone := &fakeZone{name: name, key: key, signer: priv.(crypto.Signer), parent: parent}
	f.zones[name] = zone
	f.add(zone, key)
	if parent != nil {
		ds := key.ToDS(dns.SHA256)
		ds.Hdr = hdr(name, 3600)
		f.add(parent, ds)
	}
	return zone
}

func (f *fakeNet) a(name, addr string) dns.RR {
	rr := &dns.A{Hdr: hdr(name, 300)}
	rr.Addr = netip.MustParseAddr(addr)
	return rr
}

func (f *fakeNet) cname(name, target string) dns.RR {
	rr := &dns.CNAME{Hdr: hdr(name, 300)}
	rr.Target = target
	return rr
}

// delegateInsecure answers DS queries for child with a signed NSEC proving no DS exists.
func (f *fakeNet) delegateInsecure(parent *fakeZone, child string) {
	f.t.Helper()
	nsec := &dns.NSEC{Hdr: hdr(child, 300)}
	nsec.NextDomain = parent.name
	nsec.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG, dns.TypeNSEC}
	f.sign(parent, []dns.RR{nsec})
	f.neg[setKey{child, dns.TypeDS}] = negative{rcode: dns.RcodeSuccess, auth: []dns.RR{nsec, f.sigs[setKey{child, dns.TypeNSEC}][0]}}
}

// denyName answers queries for (name, typ) with NXDOMAIN and a covering signed NSEC.
func (f *fakeNet) denyName(parent *fakeZone, owner, next, name string, typ uint16) {
	f.t.Helper()
	nsec := &dns.NSEC{Hdr: hdr(owner, 300)}
	nsec.NextDomain = next
	nsec.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG, dns.TypeNSEC}
	f.sign(parent, []dns.RR{nsec})
	f.neg[setKey{name, typ}] = negative{rcode: dns.RcodeNameError, auth: []dns.RR{nsec, f.sigs[setKey{owner, dns.TypeNSEC}][0]}}
}

func (f *fakeNet) respond(q *dns.Msg) *dns.Msg {
	f.queries.Add(1)
	question := q.Question[0]
	name, typ := canon(question.Header().Name), dns.RRToType(question)
	m := &dns.Msg{}
	m.ID, m.Response, m.Question = q.ID, true, q.Question
	cur := name
	for range 8 {
		if set, ok := f.sets[setKey{cur, typ}]; ok {
			m.Answer = append(m.Answer, cloneSet(set)...)
			for _, sig := range f.sigs[setKey{cur, typ}] {
				m.Answer = append(m.Answer, sig.Clone())
			}
			break
		}
		cn, ok := f.sets[setKey{cur, dns.TypeCNAME}]
		if !ok {
			if n, hasNeg := f.neg[setKey{cur, typ}]; hasNeg && len(m.Answer) == 0 {
				m.Rcode = n.rcode
				m.Ns = cloneSet(n.auth)
			}
			break
		}
		m.Answer = append(m.Answer, cloneSet(cn)...)
		for _, sig := range f.sigs[setKey{cur, dns.TypeCNAME}] {
			m.Answer = append(m.Answer, sig.Clone())
		}
		cur = canon(cn[0].(*dns.CNAME).Target)
	}
	if typ == dns.TypeDS && len(m.Answer) == 0 && len(m.Ns) == 0 {
		f.denyDS(m, name)
	}
	if f.hook != nil {
		f.hook(m)
	}
	return m
}

// denyDS synthesizes the signed NODATA/NXDOMAIN proof an authoritative parent would return for a
// DS query at a name that is not a delegation point.
func (f *fakeNet) denyDS(m *dns.Msg, name string) {
	var zone *fakeZone
	for _, candidate := range f.zones {
		if within(candidate.name, parentName(name)) && (zone == nil || len(candidate.name) > len(zone.name)) {
			zone = candidate
		}
	}
	if zone == nil {
		return
	}
	nsec := &dns.NSEC{Hdr: hdr(zone.name, 300)}
	nsec.NextDomain = zone.name
	nsec.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG, dns.TypeNSEC}
	exists := false
	var types []uint16
	for key := range f.sets {
		if key.owner == name {
			exists = true
			types = append(types, key.typ)
		}
	}
	if exists {
		nsec.Hdr.Name = name
		types = append(types, dns.TypeRRSIG, dns.TypeNSEC)
		for i := range types { // insertion sort keeps the bitmap ordered
			for j := i; j > 0 && types[j] < types[j-1]; j-- {
				types[j], types[j-1] = types[j-1], types[j]
			}
		}
		nsec.TypeBitMap = types
	} else {
		m.Rcode = dns.RcodeNameError
	}
	f.sign(zone, []dns.RR{nsec})
	sigs := f.sigs[setKey{canon(nsec.Hdr.Name), dns.TypeNSEC}]
	m.Ns = []dns.RR{nsec, sigs[len(sigs)-1].Clone()}
}

func (f *fakeNet) resolver() *Resolver {
	anchor := f.root.key.ToDS(dns.SHA256)
	anchor.Hdr = hdr(".", 3600)
	return newResolver(resolverConfig{
		servers: func() []string { return []string{"fake"} },
		exchange: func(_ context.Context, q *dns.Msg, _ string) (*dns.Msg, error) {
			return f.respond(q), nil
		},
		local: func(_ context.Context, host string) ([]netip.Addr, error) {
			f.locals = append(f.locals, host)
			return []netip.Addr{netip.MustParseAddr("10.1.2.3")}, nil
		},
		anchors: []*dns.DS{anchor},
		now:     func() time.Time { return f.now },
	})
}

func lookup(t *testing.T, r *Resolver, host string) ([]netip.Addr, bool, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return r.LookupAddrs(ctx, host)
}

func (f *fakeNet) zoneByName(name string) *fakeZone { return f.zones[name] }
