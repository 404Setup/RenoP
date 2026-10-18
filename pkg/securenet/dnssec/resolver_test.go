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
	"net/netip"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

// secureWorld builds ".", "com." and a signed "example.com." serving www.example.com.
func secureWorld(t *testing.T) (*fakeNet, *fakeZone) {
	t.Helper()
	f := newFakeNet(t)
	com := f.newZone("com.", f.root)
	example := f.newZone("example.com.", com)
	f.add(example, f.a("www.example.com.", "93.184.216.34"))
	return f, example
}

func TestSecureAnswerIsValidated(t *testing.T) {
	f, _ := secureWorld(t)
	addrs, secure, err := lookup(t, f.resolver(), "WWW.Example.COM")
	if err != nil {
		t.Fatalf("lookup failed: %v", err)
	}
	if !secure || len(addrs) != 1 || addrs[0] != netip.MustParseAddr("93.184.216.34") {
		t.Fatalf("addrs=%v secure=%v", addrs, secure)
	}
}

func TestResultsAreCached(t *testing.T) {
	f, _ := secureWorld(t)
	r := f.resolver()
	if _, _, err := lookup(t, r, "www.example.com"); err != nil {
		t.Fatal(err)
	}
	before := f.queries.Load()
	if _, _, err := lookup(t, r, "www.example.com"); err != nil {
		t.Fatal(err)
	}
	if f.queries.Load() != before {
		t.Fatalf("second lookup sent %d queries", f.queries.Load()-before)
	}
}

func TestTamperedAnswerIsBogus(t *testing.T) {
	f, _ := secureWorld(t)
	f.hook = func(m *dns.Msg) {
		for _, rr := range m.Answer {
			if a, ok := rr.(*dns.A); ok {
				a.Addr = netip.MustParseAddr("203.0.113.66")
			}
		}
	}
	if _, _, err := lookup(t, f.resolver(), "www.example.com"); !IsBogus(err) {
		t.Fatalf("want bogus, got %v", err)
	}
}

func TestStrippedSignaturesAreBogus(t *testing.T) {
	f, _ := secureWorld(t)
	f.hook = func(m *dns.Msg) {
		kept := m.Answer[:0]
		for _, rr := range m.Answer {
			if _, ok := rr.(*dns.RRSIG); !ok {
				kept = append(kept, rr)
			}
		}
		m.Answer = kept
	}
	if _, _, err := lookup(t, f.resolver(), "www.example.com"); err == nil {
		t.Fatal("answers without signatures from a signed zone must fail")
	}
}

func TestExpiredSignatureIsBogus(t *testing.T) {
	f, _ := secureWorld(t)
	r := f.resolver()
	f.now = f.now.Add(30 * 24 * time.Hour)
	if _, _, err := lookup(t, r, "www.example.com"); err == nil {
		t.Fatal("expired signatures must fail")
	}
}

func TestWrongTrustAnchorIsBogus(t *testing.T) {
	f, _ := secureWorld(t)
	r := f.resolver()
	other := newFakeNet(t)
	anchor := other.root.key.ToDS(dns.SHA256)
	anchor.Hdr = hdr(".", 3600)
	r.cfg.anchors = []*dns.DS{anchor}
	if _, _, err := lookup(t, r, "www.example.com"); !IsBogus(err) {
		t.Fatalf("want bogus, got %v", err)
	}
}

func TestUnsignedDelegationIsAllowed(t *testing.T) {
	f, _ := secureWorld(t)
	f.delegateInsecure(f.zoneByName("com."), "plain.com.")
	f.add(nil, f.a("www.plain.com.", "198.51.100.7"))
	addrs, secure, err := lookup(t, f.resolver(), "www.plain.com")
	if err != nil {
		t.Fatalf("unsigned domains must resolve: %v", err)
	}
	if secure || len(addrs) != 1 {
		t.Fatalf("addrs=%v secure=%v", addrs, secure)
	}
}

func TestStrippedDenialProofIsRejected(t *testing.T) {
	f, _ := secureWorld(t)
	// The attacker claims example.com is unsigned: no DS and no proof.
	f.hook = func(m *dns.Msg) {
		if dns.RRToType(m.Question[0]) == dns.TypeDS && canon(m.Question[0].Header().Name) == "example.com." {
			m.Answer, m.Ns = nil, nil
		}
	}
	if _, _, err := lookup(t, f.resolver(), "www.example.com"); !IsValidationFailure(err) {
		t.Fatalf("a missing DS must not downgrade a signed zone, got %v", err)
	}
}

func TestForgedDenialIsRejected(t *testing.T) {
	f, _ := secureWorld(t)
	forged := &dns.NSEC{Hdr: hdr("example.com.", 300)}
	forged.NextDomain = "com."
	forged.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG, dns.TypeNSEC}
	f.hook = func(m *dns.Msg) {
		if dns.RRToType(m.Question[0]) == dns.TypeDS && canon(m.Question[0].Header().Name) == "example.com." {
			m.Answer, m.Ns = nil, []dns.RR{forged.Clone()}
		}
	}
	if _, _, err := lookup(t, f.resolver(), "www.example.com"); !IsValidationFailure(err) {
		t.Fatalf("an unsigned denial must not downgrade a signed zone, got %v", err)
	}
}

func TestDenialThatContradictsBitmapIsBogus(t *testing.T) {
	f, _ := secureWorld(t)
	com := f.zoneByName("com.")
	nsec := &dns.NSEC{Hdr: hdr("example.com.", 300)}
	nsec.NextDomain = "com."
	nsec.TypeBitMap = []uint16{dns.TypeNS, dns.TypeDS, dns.TypeRRSIG, dns.TypeNSEC}
	f.sign(com, []dns.RR{nsec})
	signed := f.sigs[setKey{"example.com.", dns.TypeNSEC}][0]
	f.hook = func(m *dns.Msg) {
		if dns.RRToType(m.Question[0]) == dns.TypeDS && canon(m.Question[0].Header().Name) == "example.com." {
			m.Answer, m.Ns = nil, []dns.RR{nsec.Clone(), signed.Clone()}
		}
	}
	if _, _, err := lookup(t, f.resolver(), "www.example.com"); !IsBogus(err) {
		t.Fatalf("want bogus, got %v", err)
	}
}

func TestUndelegatedTopLevelDomainUsesLocalResolver(t *testing.T) {
	f, _ := secureWorld(t)
	f.denyName(f.root, "com.", "net.", "internal.", dns.TypeDS)
	f.denyName(f.root, "com.", "net.", "lab.", dns.TypeDS)
	addrs, secure, err := lookup(t, f.resolver(), "registry.internal")
	if err != nil || secure || len(addrs) != 1 || addrs[0] != netip.MustParseAddr("10.1.2.3") {
		t.Fatalf("addrs=%v secure=%v err=%v", addrs, secure, err)
	}
	if len(f.locals) == 0 || f.locals[0] != "registry.internal" {
		t.Fatalf("local resolver calls: %v", f.locals)
	}
}

func TestSingleLabelNamesAreNotGlobal(t *testing.T) {
	f, _ := secureWorld(t)
	f.denyName(f.root, "com.", "net.", "minio.", dns.TypeDS)
	if _, _, err := lookup(t, f.resolver(), "minio"); err != nil {
		t.Fatal(err)
	}
	if len(f.locals) != 1 {
		t.Fatalf("local resolver calls: %v", f.locals)
	}
}

func TestCNAMEAcrossSignedZones(t *testing.T) {
	f, example := secureWorld(t)
	net := f.newZone("net.", f.root)
	cdn := f.newZone("cdn.net.", net)
	f.add(example, f.cname("alias.example.com.", "edge.cdn.net."))
	f.add(cdn, f.a("edge.cdn.net.", "192.0.2.55"))
	addrs, secure, err := lookup(t, f.resolver(), "alias.example.com")
	if err != nil || !secure || len(addrs) != 1 || addrs[0] != netip.MustParseAddr("192.0.2.55") {
		t.Fatalf("addrs=%v secure=%v err=%v", addrs, secure, err)
	}
}

func TestCNAMETargetCannotBeForged(t *testing.T) {
	f, example := secureWorld(t)
	net := f.newZone("net.", f.root)
	cdn := f.newZone("cdn.net.", net)
	f.add(example, f.cname("alias.example.com.", "edge.cdn.net."))
	f.add(cdn, f.a("edge.cdn.net.", "192.0.2.55"))
	f.hook = func(m *dns.Msg) {
		for _, rr := range m.Answer {
			if a, ok := rr.(*dns.A); ok {
				a.Addr = netip.MustParseAddr("203.0.113.9")
			}
		}
	}
	if _, _, err := lookup(t, f.resolver(), "alias.example.com"); !IsBogus(err) {
		t.Fatalf("want bogus, got %v", err)
	}
}

func TestWildcardExpansionNeedsProof(t *testing.T) {
	f, example := secureWorld(t)
	f.add(example, f.a("*.example.com.", "192.0.2.77"))
	// Serve the wildcard signature under the expanded owner name.
	expanded := f.a("anything.example.com.", "192.0.2.77")
	f.sets[setKey{"anything.example.com.", dns.TypeA}] = []dns.RR{expanded}
	sig := f.sigs[setKey{"*.example.com.", dns.TypeA}][0].Clone().(*dns.RRSIG)
	sig.Hdr.Name = "anything.example.com."
	f.sigs[setKey{"anything.example.com.", dns.TypeA}] = []*dns.RRSIG{sig}
	if _, _, err := lookup(t, f.resolver(), "anything.example.com"); !IsBogus(err) {
		t.Fatalf("wildcard answers without NSEC proof must fail, got %v", err)
	}

	// owner < anything.example.com. < next proves the next closer name does not exist.
	cover := &dns.NSEC{Hdr: hdr("example.com.", 300)}
	cover.NextDomain = "www.example.com."
	cover.TypeBitMap = []uint16{dns.TypeNS, dns.TypeSOA, dns.TypeRRSIG, dns.TypeNSEC, dns.TypeDNSKEY}
	f.sign(example, []dns.RR{cover})
	coverSig := f.sigs[setKey{"example.com.", dns.TypeNSEC}][0]
	f.hook = func(m *dns.Msg) {
		if dns.RRToType(m.Question[0]) == dns.TypeA && canon(m.Question[0].Header().Name) == "anything.example.com." {
			m.Ns = append(m.Ns, cover.Clone(), coverSig.Clone())
		}
	}
	addrs, secure, err := lookup(t, f.resolver(), "anything.example.com")
	if err != nil || !secure || len(addrs) != 1 {
		t.Fatalf("wildcard with proof: addrs=%v secure=%v err=%v", addrs, secure, err)
	}
}

func TestNSEC3OptOutDelegationIsInsecure(t *testing.T) {
	f, _ := secureWorld(t)
	com := f.zoneByName("com.")
	const salt = "AABB"
	hash := func(name string) string { return dnsutil.NSEC3Name(name, salt, 1) }
	// A single NSEC3 spanning the whole hash space with opt-out set covers every absent name.
	owner := "00000000000000000000000000000000"
	covering := &dns.NSEC3{Hdr: hdr(owner+".com.", 300)}
	covering.Hash, covering.Flags, covering.Iterations = 1, nsec3OptOut, 1
	covering.SaltLength, covering.Salt = 2, salt
	covering.HashLength, covering.NextDomain = 20, "00000000000000000000000000000000"
	covering.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG}
	// The closest encloser (com.) needs a matching NSEC3.
	match := &dns.NSEC3{Hdr: hdr(hash("com.")+".com.", 300)}
	match.Hash, match.Iterations, match.SaltLength, match.Salt = 1, 1, 2, salt
	match.HashLength, match.NextDomain = 20, hash("com.")
	match.TypeBitMap = []uint16{dns.TypeNS, dns.TypeSOA, dns.TypeRRSIG, dns.TypeDNSKEY}
	f.sign(com, []dns.RR{covering})
	f.sign(com, []dns.RR{match})
	coverSig := f.sigs[setKey{canon(covering.Hdr.Name), dns.TypeNSEC3}][0]
	matchSig := f.sigs[setKey{canon(match.Hdr.Name), dns.TypeNSEC3}][0]
	f.neg[setKey{"optout.com.", dns.TypeDS}] = negative{
		rcode: dns.RcodeSuccess,
		auth:  []dns.RR{covering, coverSig, match, matchSig},
	}
	f.add(nil, f.a("www.optout.com.", "198.51.100.99"))
	_, secure, err := lookup(t, f.resolver(), "www.optout.com")
	if err != nil {
		t.Fatalf("opt-out delegation must be insecure but valid: %v", err)
	}
	if secure {
		t.Fatal("opt-out delegation must not be reported secure")
	}
}

func TestIPLiteralsAndLocalhostAvoidNetworkQueries(t *testing.T) {
	f, _ := secureWorld(t)
	r := f.resolver()
	before := f.queries.Load()

	addrs, secure, err := lookup(t, r, "198.51.100.42")
	if err != nil || secure || len(addrs) != 1 || addrs[0] != netip.MustParseAddr("198.51.100.42") {
		t.Fatalf("IPv4 literal: addrs=%v secure=%v err=%v", addrs, secure, err)
	}
	addrs, secure, err = lookup(t, r, "[2001:db8::1]")
	if err != nil || secure || len(addrs) != 1 || addrs[0] != netip.MustParseAddr("2001:db8::1") {
		t.Fatalf("IPv6 literal: addrs=%v secure=%v err=%v", addrs, secure, err)
	}
	addrs, secure, err = lookup(t, r, "sub.localhost")
	if err != nil || secure || len(addrs) != 2 {
		t.Fatalf("localhost: addrs=%v secure=%v err=%v", addrs, secure, err)
	}
	if f.queries.Load() != before {
		t.Fatalf("unexpected DNS queries sent: %d", f.queries.Load()-before)
	}
}

func TestFallbackServerUsedWhenPrimaryStripsDNSSEC(t *testing.T) {
	f, _ := secureWorld(t)
	anchor := f.root.key.ToDS(dns.SHA256)
	anchor.Hdr = hdr(".", 3600)
	r := newResolver(resolverConfig{
		servers: func() []string { return []string{"stripping", "validating"} },
		exchange: func(_ context.Context, q *dns.Msg, server string) (*dns.Msg, error) {
			resp := f.respond(q)
			if server == "stripping" {
				keptAns := resp.Answer[:0]
				for _, rr := range resp.Answer {
					if _, ok := rr.(*dns.RRSIG); !ok {
						keptAns = append(keptAns, rr)
					}
				}
				resp.Answer = keptAns
				keptNs := resp.Ns[:0]
				for _, rr := range resp.Ns {
					if _, ok := rr.(*dns.RRSIG); !ok {
						keptNs = append(keptNs, rr)
					}
				}
				resp.Ns = keptNs
			}
			return resp, nil
		},
		local: func(_ context.Context, _ string) ([]netip.Addr, error) {
			return nil, nil
		},
		anchors: []*dns.DS{anchor},
		now:     func() time.Time { return f.now },
	})

	addrs, secure, err := lookup(t, r, "www.example.com")
	if err != nil || !secure || len(addrs) != 1 || addrs[0] != netip.MustParseAddr("93.184.216.34") {
		t.Fatalf("fallback lookup: addrs=%v secure=%v err=%v", addrs, secure, err)
	}
}

func TestCoversNameWrapAround(t *testing.T) {
	// Normal span: a.example.com to m.example.com
	if !coversName("a.example.com.", "m.example.com.", "f.example.com.") {
		t.Fatal("expected f to be covered by [a, m)")
	}
	if coversName("a.example.com.", "m.example.com.", "z.example.com.") {
		t.Fatal("expected z not to be covered by [a, m)")
	}

	// Wrap-around span: z.example.com wraps to b.example.com
	// In canonical DNS order: apex < a < b < ... < z
	// The span covers anything > z OR anything < b
	if !coversName("z.example.com.", "b.example.com.", "a.example.com.") {
		t.Fatal("expected a to be covered by wrap-around [z, b)")
	}
	if !coversName("z.example.com.", "b.example.com.", "zz.example.com.") {
		t.Fatal("expected zz to be covered by wrap-around [z, b)")
	}
	if coversName("z.example.com.", "b.example.com.", "m.example.com.") {
		t.Fatal("expected m not to be covered by wrap-around [z, b)")
	}
}

func TestNSEC3CoveringWrapAround(t *testing.T) {
	view := &nsec3View{
		zone: "com.",
		records: []*dns.NSEC3{
			{
				Hdr:        hdr("V0000000000000000000000000000000.com.", 300),
				NextDomain: "A0000000000000000000000000000000",
			},
		},
	}

	// Hash in lower part of wrap-around span (e.g. 7K... < A0...)
	if c := view.covering("7K68P0594D4QKGQGAP4ODROI5BG2MEBC"); c == nil {
		t.Fatal("expected 7K... to be covered by wrap-around [V0..., A0...)")
	}

	// Hash in upper part of wrap-around span (e.g. W0... > V0...)
	if c := view.covering("W0000000000000000000000000000000"); c == nil {
		t.Fatal("expected W0... to be covered by wrap-around [V0..., A0...)")
	}

	// Hash outside wrap-around span (e.g. M0...)
	if c := view.covering("M0000000000000000000000000000000"); c != nil {
		t.Fatal("expected M0... not to be covered by wrap-around [V0..., A0...)")
	}
}

func TestNSEC3OptOutGithubUserContent(t *testing.T) {
	f, _ := secureWorld(t)
	com := f.zoneByName("com.")

	// Real-world .com parameters: iter 0, no salt
	hash := func(name string) string { return dnsutil.NSEC3Name(name, "", 0) }
	ghHash := hash("githubusercontent.com.")
	_ = ghHash
	comHash := hash("com.")

	// Wrap-around covering NSEC3 record in .com covering githubusercontent.com
	// owner = V..., next = A... (since ghHash starts with '7', it sorts < 'A')
	covering := &dns.NSEC3{Hdr: hdr("V0000000000000000000000000000000.com.", 300)}
	covering.Hash, covering.Flags, covering.Iterations = 1, nsec3OptOut, 0
	covering.HashLength, covering.NextDomain = 20, "A0000000000000000000000000000000"
	covering.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG}

	// Apex matching NSEC3 record for com.
	match := &dns.NSEC3{Hdr: hdr(comHash+".com.", 300)}
	match.Hash, match.Iterations = 1, 0
	match.HashLength, match.NextDomain = 20, comHash
	match.TypeBitMap = []uint16{dns.TypeNS, dns.TypeSOA, dns.TypeRRSIG, dns.TypeDNSKEY}

	f.sign(com, []dns.RR{covering})
	f.sign(com, []dns.RR{match})
	coverSig := f.sigs[setKey{canon(covering.Hdr.Name), dns.TypeNSEC3}][0]
	matchSig := f.sigs[setKey{canon(match.Hdr.Name), dns.TypeNSEC3}][0]

	f.neg[setKey{"githubusercontent.com.", dns.TypeDS}] = negative{
		rcode: dns.RcodeSuccess,
		auth:  []dns.RR{covering, coverSig, match, matchSig},
	}
	f.add(nil, f.a("raw.githubusercontent.com.", "185.199.108.133"))

	addrs, secure, err := lookup(t, f.resolver(), "raw.githubusercontent.com")
	if err != nil {
		t.Fatalf("githubusercontent.com resolution failed: %v", err)
	}
	if secure {
		t.Fatal("unsigned opt-out delegation must not be marked secure")
	}
	if len(addrs) != 1 || addrs[0] != netip.MustParseAddr("185.199.108.133") {
		t.Fatalf("unexpected addrs: %v", addrs)
	}
}

func TestNSEC3OptOutWithoutApexMatch(t *testing.T) {
	f, _ := secureWorld(t)
	com := f.zoneByName("com.")

	// Test case where recursive resolver only returns the covering opt-out NSEC3 (no apex match)
	covering := &dns.NSEC3{Hdr: hdr("00000000000000000000000000000000.com.", 300)}
	covering.Hash, covering.Flags, covering.Iterations = 1, nsec3OptOut, 0
	covering.HashLength, covering.NextDomain = 20, "VVVVVVVVVVVVVVVVVVVVVVVVVVVVVVVV"
	covering.TypeBitMap = []uint16{dns.TypeNS, dns.TypeRRSIG}

	f.sign(com, []dns.RR{covering})
	coverSig := f.sigs[setKey{canon(covering.Hdr.Name), dns.TypeNSEC3}][0]

	f.neg[setKey{"unsigned.com.", dns.TypeDS}] = negative{
		rcode: dns.RcodeSuccess,
		auth:  []dns.RR{covering, coverSig},
	}
	f.add(nil, f.a("www.unsigned.com.", "192.0.2.1"))

	addrs, secure, err := lookup(t, f.resolver(), "www.unsigned.com")
	if err != nil {
		t.Fatalf("unsigned.com resolution failed without apex match: %v", err)
	}
	if secure {
		t.Fatal("must be insecure")
	}
	if len(addrs) != 1 || addrs[0] != netip.MustParseAddr("192.0.2.1") {
		t.Fatalf("unexpected addrs: %v", addrs)
	}
}

func TestUnsignedDomainResolvesWhenRootDNSKEYMissing(t *testing.T) {
	f, example := secureWorld(t)
	f.add(nil, f.a("raw.githubusercontent.com.", "185.199.108.133"))
	f.add(nil, &dns.TXT{Hdr: hdr("raw.githubusercontent.com.", 300), Txt: []string{"test-token"}})
	f.add(example, &dns.TXT{Hdr: hdr("www.example.com.", 300), Txt: []string{"signed-token"}})

	// Hook: strip signatures from root "." DNSKEY queries so root zone validation fails
	f.hook = func(m *dns.Msg) {
		if len(m.Question) > 0 && dns.RRToType(m.Question[0]) == dns.TypeDNSKEY && canon(m.Question[0].Header().Name) == "." {
			kept := m.Answer[:0]
			for _, rr := range m.Answer {
				if _, ok := rr.(*dns.RRSIG); !ok {
					kept = append(kept, rr)
				}
			}
			m.Answer = kept
		}
	}

	r := f.resolver()

	// 1. Unsigned domain without DS should resolve with secure=false, err=nil
	addrs, secure, err := lookup(t, r, "raw.githubusercontent.com")
	if err != nil {
		t.Fatalf("unsigned domain must resolve even when root DNSKEY is unsigned/stripped: %v", err)
	}
	if secure {
		t.Fatal("unsigned domain must not be marked secure")
	}
	if len(addrs) != 1 || addrs[0] != netip.MustParseAddr("185.199.108.133") {
		t.Fatalf("unexpected addrs: %v", addrs)
	}

	txts, secureTxt, err := r.LookupTXT(context.Background(), "raw.githubusercontent.com")
	if err != nil {
		t.Fatalf("unsigned domain TXT must resolve even when root DNSKEY is unsigned/stripped: %v", err)
	}
	if secureTxt {
		t.Fatal("unsigned domain TXT must not be marked secure")
	}
	if len(txts) != 1 || txts[0] != "test-token" {
		t.Fatalf("unexpected txts: %v", txts)
	}

	// 2. Signed domain with DS in com (www.example.com) must fail DNSSEC validation
	_, _, err = lookup(t, r, "www.example.com")
	if err == nil {
		t.Fatal("signed domain with DS must fail DNSSEC validation when root DNSKEY is stripped")
	}
	if !IsValidationFailure(err) {
		t.Fatalf("expected validation failure, got: %v", err)
	}

	_, _, err = r.LookupTXT(context.Background(), "www.example.com")
	if err == nil {
		t.Fatal("signed domain with DS must fail TXT DNSSEC validation when root DNSKEY is stripped")
	}
	if !IsValidationFailure(err) {
		t.Fatalf("expected validation failure on TXT, got: %v", err)
	}
}
