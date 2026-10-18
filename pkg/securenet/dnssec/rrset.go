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
	"slices"
	"strings"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

const (
	// signatureSkew tolerates small clock differences between this host and signers.
	signatureSkew = 5 * time.Minute
	maxNameLabels = 127
)

type setKey struct {
	owner string
	typ   uint16
}

// sets groups the records of one or more message sections into RRsets and their signatures.
type sets struct {
	rr  map[setKey][]dns.RR
	sig map[setKey][]*dns.RRSIG
}

func canon(name string) string { return dnsutil.Canonical(name) }

func labelCount(name string) int { return dnsutil.Labels(name) }

// parentName returns the parent of a canonical name; the parent of a TLD is ".".
func parentName(name string) string {
	if name == "." || name == "" {
		return "."
	}
	i := strings.IndexByte(name, '.')
	if i < 0 || i == len(name)-1 {
		return "."
	}
	return name[i+1:]
}

// within reports whether name equals zone or is a descendant of it. Both must be canonical.
func within(zone, name string) bool {
	if zone == "." {
		return true
	}
	return name == zone || strings.HasSuffix(name, "."+zone)
}

// suffixes returns the canonical ancestors of name from the top-level domain down to name itself.
func suffixes(name string) []string {
	if name == "." {
		return nil
	}
	n := labelCount(name)
	out := make([]string, n)
	cur := name
	for i := n - 1; i >= 0; i-- {
		out[i] = cur
		cur = parentName(cur)
	}
	return out
}

// trimTo returns the last n labels of name (n >= 0).
func trimTo(name string, n int) string {
	total := labelCount(name)
	for total > n {
		name = parentName(name)
		total--
	}
	return name
}

func collect(sections ...[]dns.RR) *sets {
	s := &sets{rr: make(map[setKey][]dns.RR), sig: make(map[setKey][]*dns.RRSIG)}
	for _, section := range sections {
		for _, rr := range section {
			if rr == nil || rr.Header().Class != dns.ClassINET {
				continue
			}
			owner := canon(rr.Header().Name)
			if sig, ok := rr.(*dns.RRSIG); ok {
				k := setKey{owner, sig.TypeCovered}
				s.sig[k] = append(s.sig[k], sig)
				continue
			}
			k := setKey{owner, dns.RRToType(rr)}
			s.rr[k] = append(s.rr[k], rr)
		}
	}
	return s
}

func cloneSet(set []dns.RR) []dns.RR {
	out := make([]dns.RR, len(set))
	for i, rr := range set {
		out[i] = rr.Clone()
	}
	return out
}

func minTTL(set []dns.RR) time.Duration {
	ttl := uint32(1<<32 - 1)
	for _, rr := range set {
		ttl = min(ttl, rr.Header().TTL)
	}
	return time.Duration(ttl) * time.Second
}

func supportedAlgorithm(alg uint8) bool {
	switch alg {
	case dns.RSASHA1, dns.RSASHA1NSEC3SHA1, dns.RSASHA256, dns.RSASHA512,
		dns.ECDSAP256SHA256, dns.ECDSAP384SHA384, dns.ED25519:
		return true
	default:
		return false
	}
}

func supportedDigest(digest uint8) bool {
	switch digest {
	case dns.SHA1, dns.SHA256, dns.SHA384:
		return true
	}
	return false
}

func hasType(bitmap []uint16, typ uint16) bool {
	return slices.Contains(bitmap, typ)
}

// verified is the outcome of authenticating one RRset.
type verified struct {
	ttl      time.Duration
	wildcard bool
	labels   int
}

// verifySet authenticates an RRset against the validated keys of zone. The signer must be the
// zone itself, the signature must be inside its validity window and cover the owner name.
func (r *Resolver) verifySet(set []dns.RR, sigs []*dns.RRSIG, zone *zoneInfo) (verified, bool) {
	if len(set) == 0 || zone == nil || zone.insecure || zone.absent {
		return verified{}, false
	}
	owner := canon(set[0].Header().Name)
	typ := dns.RRToType(set[0])
	now := r.now()
	ownerLabels := labelCount(owner)
	for _, sig := range sigs {
		if sig.TypeCovered != typ || !supportedAlgorithm(sig.Algorithm) ||
			canon(sig.SignerName) != zone.name || !within(zone.name, owner) ||
			int(sig.Labels) > ownerLabels {
			continue
		}
		if !sig.ValidPeriod(now.Add(-signatureSkew)) && !sig.ValidPeriod(now.Add(signatureSkew)) {
			continue
		}
		for _, key := range zone.keys {
			if key.Algorithm != sig.Algorithm || key.KeyTag() != sig.KeyTag {
				continue
			}
			// RRSIG.Verify rewrites names to canonical form in place; never touch the message.
			signature, ok := sig.Clone().(*dns.RRSIG)
			if !ok || signature.Verify(key, cloneSet(set), &dns.SignOption{}) != nil {
				continue
			}
			remaining := max(time.Unix(int64(sig.Expiration), 0).Sub(now), 0)
			return verified{
				ttl:      min(minTTL(set), time.Duration(sig.OrigTTL)*time.Second, remaining),
				wildcard: int(sig.Labels) < ownerLabels,
				labels:   int(sig.Labels),
			}, true
		}
	}
	return verified{}, false
}
