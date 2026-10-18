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
	"strings"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

// maxNSEC3Iterations bounds hashing work per proof (RFC 9276). Signed proofs above the bound
// are treated as insecure rather than bogus, as RFC 5155 section 10.3 permits.
const maxNSEC3Iterations = 150

const nsec3OptOut = 1

type outcome uint8

const (
	// outcomeInherit: no delegation exists at the name; it belongs to the parent zone.
	outcomeInherit outcome = iota
	// outcomeInsecure: the name is an unsigned delegation.
	outcomeInsecure
	// outcomeNonexistent: the name does not exist in the parent zone.
	outcomeNonexistent
)

// proofs holds the NSEC and NSEC3 records of a message whose signatures verified.
type proofs struct {
	nsec  []*dns.NSEC
	nsec3 []*dns.NSEC3
	ttl   time.Duration
}

func (r *Resolver) verifiedProofs(s *sets, zone *zoneInfo) proofs {
	p := proofs{ttl: maxZoneTTL}
	for key, set := range s.rr {
		if key.typ != dns.TypeNSEC && key.typ != dns.TypeNSEC3 {
			continue
		}
		res, ok := r.verifySet(set, s.sig[key], zone)
		if !ok {
			continue
		}
		p.ttl = min(p.ttl, res.ttl)
		for _, rr := range set {
			switch record := rr.(type) {
			case *dns.NSEC:
				p.nsec = append(p.nsec, record)
			case *dns.NSEC3:
				p.nsec3 = append(p.nsec3, record)
			}
		}
	}
	return p
}

// coversName reports whether name sorts strictly between owner and next in canonical order,
// including the wrap-around span of the last record in a zone.
func coversName(owner, next, name string) bool {
	cmpOwnerNext := dns.CompareName(owner, next)
	cmpOwnerName := dns.CompareName(owner, name)
	cmpNameNext := dns.CompareName(name, next)
	if cmpOwnerNext < 0 {
		return cmpOwnerName < 0 && cmpNameNext < 0
	} else if cmpOwnerNext > 0 {
		return cmpOwnerName < 0 || cmpNameNext < 0
	}
	return cmpOwnerName != 0
}

// nsec3View is a set of NSEC3 records sharing one parameter set.
type nsec3View struct {
	records []*dns.NSEC3
	salt    string
	iter    uint16
	zone    string
}

func newNSEC3View(records []*dns.NSEC3, zone string) (*nsec3View, bool) {
	view := &nsec3View{zone: zone}
	for _, record := range records {
		if record.Hash != 1 || canon(parentName(canon(record.Hdr.Name))) != zone {
			continue
		}
		if len(view.records) == 0 {
			view.salt, view.iter = record.Salt, record.Iterations
		} else if !strings.EqualFold(record.Salt, view.salt) || record.Iterations != view.iter {
			return nil, false
		}
		view.records = append(view.records, record)
	}
	return view, len(view.records) > 0
}

func (v *nsec3View) excessive() bool { return v.iter > maxNSEC3Iterations }

func (v *nsec3View) hash(name string) string {
	return strings.ToUpper(dnsutil.NSEC3Name(name, v.salt, v.iter))
}

func ownerHash(record *dns.NSEC3) string {
	name := record.Hdr.Name
	if i := strings.IndexByte(name, '.'); i > 0 {
		name = name[:i]
	}
	return strings.ToUpper(name)
}

func (v *nsec3View) matching(hash string) *dns.NSEC3 {
	for _, record := range v.records {
		if ownerHash(record) == hash {
			return record
		}
	}
	return nil
}

func (v *nsec3View) covering(hash string) *dns.NSEC3 {
	var fallback *dns.NSEC3
	for _, record := range v.records {
		owner, next := ownerHash(record), strings.ToUpper(record.NextDomain)
		if owner < next {
			if owner < hash && hash < next {
				return record
			}
		} else if owner > next {
			if hash > owner || hash < next {
				return record
			}
		} else {
			if hash != owner {
				if record.Flags&nsec3OptOut != 0 {
					return record
				}
				if fallback == nil {
					fallback = record
				}
			}
		}
	}
	return fallback
}

// closestEncloser finds the longest existing ancestor of name that has a matching NSEC3 record
// and the NSEC3 record covering the next closer name (RFC 5155 section 8.3).
func (v *nsec3View) closestEncloser(name string) (encloser string, cover *dns.NSEC3, ok bool) {
	for ce := parentName(name); ; ce = parentName(ce) {
		if !within(v.zone, ce) {
			return "", nil, false
		}
		if v.matching(v.hash(ce)) != nil || ce == v.zone {
			next := trimTo(name, labelCount(ce)+1)
			if c := v.covering(v.hash(next)); c != nil {
				return ce, c, true
			}
			if ce == v.zone {
				return "", nil, false
			}
		}
		if ce == v.zone {
			return "", nil, false
		}
	}
}

// proveNoDS evaluates a negative answer to a DS query for child, signed by parent.
func (r *Resolver) proveNoDS(s *sets, rcode uint16, child string, parent *zoneInfo) (outcome, time.Duration, error) {
	p := r.verifiedProofs(s, parent)
	if len(p.nsec) == 0 && len(p.nsec3) == 0 {
		return 0, 0, indeterminate(child, "negative DS response carries no valid denial proof")
	}
	for _, nsec := range p.nsec {
		owner := canon(nsec.Hdr.Name)
		if owner == child {
			switch {
			case hasType(nsec.TypeBitMap, dns.TypeDS):
				return 0, 0, bogus(child, "DS record is denied but the NSEC bitmap asserts it exists")
			case hasType(nsec.TypeBitMap, dns.TypeSOA):
				return 0, 0, indeterminate(child, "DS denial was issued by the child zone")
			case hasType(nsec.TypeBitMap, dns.TypeNS):
				return outcomeInsecure, p.ttl, nil
			}
			return outcomeInherit, p.ttl, nil
		}
		if coversName(owner, canon(nsec.NextDomain), child) {
			if hasType(nsec.TypeBitMap, dns.TypeNS) && !hasType(nsec.TypeBitMap, dns.TypeSOA) && within(owner, child) {
				return 0, 0, indeterminate(child, "name is occluded by a delegation")
			}
			return outcomeNonexistent, p.ttl, nil
		}
	}
	view, ok := newNSEC3View(p.nsec3, parent.name)
	if !ok {
		return 0, 0, indeterminate(child, "denial proof does not cover the name")
	}
	if view.excessive() {
		return outcomeInsecure, p.ttl, nil
	}
	if match := view.matching(view.hash(child)); match != nil {
		switch {
		case hasType(match.TypeBitMap, dns.TypeDS):
			return 0, 0, bogus(child, "DS record is denied but the NSEC3 bitmap asserts it exists")
		case hasType(match.TypeBitMap, dns.TypeSOA):
			return 0, 0, indeterminate(child, "DS denial was issued by the child zone")
		case hasType(match.TypeBitMap, dns.TypeNS):
			return outcomeInsecure, p.ttl, nil
		}
		return outcomeInherit, p.ttl, nil
	}
	_, cover, found := view.closestEncloser(child)
	if !found {
		if c := view.covering(view.hash(child)); c != nil && c.Flags&nsec3OptOut != 0 {
			return outcomeInsecure, p.ttl, nil
		}
		return 0, 0, bogus(child, "NSEC3 closest-encloser proof is incomplete")
	}
	if cover.Flags&nsec3OptOut != 0 {
		return outcomeInsecure, p.ttl, nil
	}
	return outcomeNonexistent, p.ttl, nil
}

// proveWildcard checks that an answer synthesized from a wildcard is accompanied by a signed
// proof that the queried name itself does not exist (RFC 4035 section 5.3.4). insecure is
// reported when the proof uses more NSEC3 iterations than this resolver is willing to compute.
func (r *Resolver) proveWildcard(s *sets, owner string, signedLabels int, zone *zoneInfo) (proved, insecure bool) {
	p := r.verifiedProofs(s, zone)
	nextCloser := trimTo(owner, signedLabels+1)
	for _, nsec := range p.nsec {
		if coversName(canon(nsec.Hdr.Name), canon(nsec.NextDomain), nextCloser) {
			return true, false
		}
	}
	view, ok := newNSEC3View(p.nsec3, zone.name)
	if !ok {
		return false, false
	}
	if view.excessive() {
		return true, true
	}
	return view.covering(view.hash(nextCloser)) != nil, false
}
