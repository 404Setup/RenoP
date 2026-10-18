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
	"strings"
	"time"

	"codeberg.org/miekg/dns"
)

// enclosing returns the state of the zone that contains name: a secure zone with validated
// keys, an insecure zone (a provably unsigned delegation lies on the path) or an absent
// top-level domain. It fails with a validation error if any link of the chain is broken.
func (r *Resolver) enclosing(ctx context.Context, name string) (*zoneInfo, error) {
	name = canon(name)
	if labelCount(name) > maxNameLabels {
		return nil, indeterminate(name, "name has too many labels")
	}
	if isReservedSpecialUseDomain(name) {
		return &zoneInfo{name: name, absent: true, expires: r.now().Add(maxZoneTTL)}, nil
	}
	if info, ok := r.getZone(name); ok {
		return info, nil
	}
	value, err := r.sharedCall(ctx, "zone|"+name, func(ctx context.Context) (any, error) {
		return r.buildChain(ctx, name)
	})
	if err != nil {
		return nil, err
	}
	return value.(*zoneInfo), nil
}

// isReservedSpecialUseDomain reports whether name is in an RFC 6761 special-use top-level domain
// that is guaranteed never to be delegated in the global root zone.
func isReservedSpecialUseDomain(name string) bool {
	switch {
	case name == "localhost." || strings.HasSuffix(name, ".localhost."):
		return true
	case name == "test." || strings.HasSuffix(name, ".test."):
		return true
	case name == "example." || strings.HasSuffix(name, ".example."):
		return true
	case name == "invalid." || strings.HasSuffix(name, ".invalid."):
		return true
	default:
		return false
	}
}

func (r *Resolver) buildChain(ctx context.Context, name string) (*zoneInfo, error) {
	cur, err := r.rootZone(ctx)
	if err != nil {
		return nil, err
	}
	for _, child := range suffixes(name) {
		if cur.insecure || cur.absent {
			return cur, nil
		}
		if info, ok := r.getZone(child); ok {
			cur = info
			continue
		}
		info, entryExpiry, err := r.classify(ctx, child, cur)
		if err != nil {
			return nil, err
		}
		r.putZone(child, info, entryExpiry)
		cur = info
	}
	return cur, nil
}

// rootZone returns the root zone keys validated against the trust anchors.
func (r *Resolver) rootZone(ctx context.Context) (*zoneInfo, error) {
	if info, ok := r.getZone("."); ok {
		return info, nil
	}
	info, err := r.fetchKeys(ctx, ".", r.cfg.anchors)
	if err != nil {
		return nil, err
	}
	if info.insecure {
		return nil, bogus(".", "root trust anchors use no supported algorithm")
	}
	r.putZone(".", info, info.expires)
	return info, nil
}

// fetchKeys retrieves the DNSKEY RRset of zone and authenticates it against the DS records
// (or trust anchors) in anchors. If none of the DS records is usable, the zone is insecure.
func (r *Resolver) fetchKeys(ctx context.Context, zone string, anchors []*dns.DS) (*zoneInfo, error) {
	usable := make([]*dns.DS, 0, len(anchors))
	for _, ds := range anchors {
		if supportedAlgorithm(ds.Algorithm) && supportedDigest(ds.DigestType) {
			usable = append(usable, ds)
		}
	}
	if len(usable) == 0 {
		return &zoneInfo{name: zone, insecure: true, expires: r.now().Add(maxZoneTTL)}, nil
	}
	msg, err := r.query(ctx, zone, dns.TypeDNSKEY, true)
	if err != nil {
		return nil, err
	}
	if msg.Rcode != dns.RcodeSuccess {
		return nil, bogus(zone, "signed delegation has no DNSKEY")
	}
	s := collect(msg.Answer)
	k := setKey{zone, dns.TypeDNSKEY}
	keySet, sigs := s.rr[k], s.sig[k]
	if len(keySet) == 0 || len(sigs) == 0 {
		return nil, bogus(zone, "DNSKEY RRset or its signature is missing")
	}
	var keys []*dns.DNSKEY
	for _, rr := range keySet {
		if key, ok := rr.Clone().(*dns.DNSKEY); ok {
			keys = append(keys, key)
		}
	}
	now := r.now()
	for _, entry := range keys {
		if entry.Flags&dns.FlagZONE == 0 || entry.Flags&dns.FlagREVOKE != 0 || entry.Protocol != 3 ||
			!supportedAlgorithm(entry.Algorithm) || !matchesDS(entry, usable) {
			continue
		}
		candidate := &zoneInfo{name: zone, keys: []*dns.DNSKEY{entry}}
		for _, sig := range sigs {
			if sig.KeyTag != entry.KeyTag() || sig.Algorithm != entry.Algorithm {
				continue
			}
			if res, ok := r.verifySet(keySet, []*dns.RRSIG{sig}, candidate); ok {
				return &zoneInfo{
					name:    zone,
					keys:    usableKeys(keys),
					expires: now.Add(clampTTL(res.ttl, maxZoneTTL)),
				}, nil
			}
		}
	}
	return nil, bogus(zone, "no DNSKEY matching the delegation signer produced a valid signature")
}

func usableKeys(keys []*dns.DNSKEY) []*dns.DNSKEY {
	out := make([]*dns.DNSKEY, 0, len(keys))
	for _, key := range keys {
		if key.Flags&dns.FlagZONE != 0 && key.Flags&dns.FlagREVOKE == 0 && key.Protocol == 3 && supportedAlgorithm(key.Algorithm) {
			out = append(out, key)
		}
	}
	return out
}

func matchesDS(key *dns.DNSKEY, anchors []*dns.DS) bool {
	tag := key.KeyTag()
	for _, ds := range anchors {
		if ds.KeyTag != tag || ds.Algorithm != key.Algorithm {
			continue
		}
		if computed := key.ToDS(ds.DigestType); computed != nil && strings.EqualFold(computed.Digest, ds.Digest) {
			return true
		}
	}
	return false
}

// classify determines what lies at child, a direct descendant label of the secure zone parent.
// It returns the zone governing child (parent itself when no delegation exists) and how long
// that conclusion may be cached.
func (r *Resolver) classify(ctx context.Context, child string, parent *zoneInfo) (*zoneInfo, time.Time, error) {
	msg, err := r.query(ctx, child, dns.TypeDS, true)
	if err != nil {
		return nil, time.Time{}, err
	}
	now := r.now()
	s := collect(msg.Answer, msg.Ns)
	dsKey := setKey{child, dns.TypeDS}
	if msg.Rcode == dns.RcodeSuccess {
		if set := s.rr[dsKey]; len(set) > 0 {
			res, ok := r.verifySet(set, s.sig[dsKey], parent)
			if !ok {
				return nil, time.Time{}, bogus(child, "DS RRset signature is invalid")
			}
			records := make([]*dns.DS, 0, len(set))
			for _, rr := range set {
				if ds, isDS := rr.(*dns.DS); isDS {
					records = append(records, ds)
				}
			}
			info, err := r.fetchKeys(ctx, child, records)
			if err != nil {
				return nil, time.Time{}, err
			}
			info.name = child
			if !info.insecure {
				info.expires = minTime(info.expires, now.Add(clampTTL(res.ttl, maxZoneTTL)))
			}
			return info, info.expires, nil
		}
		// A CNAME owner cannot be a delegation point.
		if set := s.rr[setKey{child, dns.TypeCNAME}]; len(set) > 0 {
			res, ok := r.verifySet(set, s.sig[setKey{child, dns.TypeCNAME}], parent)
			if !ok {
				return nil, time.Time{}, bogus(child, "CNAME RRset signature is invalid")
			}
			return parent, now.Add(clampTTL(res.ttl, maxZoneTTL)), nil
		}
	}
	outcome, ttl, err := r.proveNoDS(s, msg.Rcode, child, parent)
	if err != nil {
		return nil, time.Time{}, err
	}
	expiry := now.Add(clampTTL(ttl, maxZoneTTL))
	switch outcome {
	case outcomeInsecure:
		return &zoneInfo{name: child, insecure: true, expires: expiry}, expiry, nil
	case outcomeNonexistent:
		if parent.name == "." {
			return &zoneInfo{name: child, absent: true, expires: expiry}, expiry, nil
		}
	}
	return parent, expiry, nil
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
