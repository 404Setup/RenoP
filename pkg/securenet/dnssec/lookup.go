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
	"errors"
	"net/netip"
	"strings"
	"time"

	"codeberg.org/miekg/dns"
)

// answer is the authenticated result for one (name, type) query.
type answer struct {
	rrs []dns.RR
	// secure is true only when every RRset on the path was validated; false means the
	// data came from a provably unsigned zone.
	secure bool
	// local means the name is outside the global DNS and must use the system resolver.
	local bool
	ttl   time.Duration
}

// LookupAddrs returns the validated IPv4 and IPv6 addresses of host. Names below an unsigned
// delegation are returned without validation; names whose chain of trust is broken fail.
func (r *Resolver) LookupAddrs(ctx context.Context, host string) (addrs []netip.Addr, secure bool, err error) {
	if addr, ok := parseHostLiteral(host); ok {
		return []netip.Addr{addr}, false, nil
	}
	name := canon(host)
	if isLoopbackDomain(name) {
		return []netip.Addr{
			netip.AddrFrom4([4]byte{127, 0, 0, 1}),
			netip.AddrFrom16([16]byte{15: 1}),
		}, false, nil
	}
	if item, ok := r.cachedAddrs(name); ok {
		return item.addrs, item.secure, nil
	}
	value, err := r.sharedCall(ctx, "addr|"+name, func(ctx context.Context) (any, error) {
		return r.lookupAddrs(ctx, name)
	})
	if err != nil {
		return nil, false, err
	}
	item := value.(addrItem)
	return item.addrs, item.secure, nil
}

func parseHostLiteral(host string) (netip.Addr, bool) {
	trimmed := strings.TrimSpace(host)
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	if trimmed == "" {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

func isLoopbackDomain(name string) bool {
	return name == "localhost." || strings.HasSuffix(name, ".localhost.")
}

func (r *Resolver) cachedAddrs(name string) (addrItem, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.addrs[name]
	if ok && !r.now().Before(item.expires) {
		delete(r.addrs, name)
		return addrItem{}, false
	}
	return item, ok
}

func (r *Resolver) lookupAddrs(ctx context.Context, name string) (addrItem, error) {
	type result struct {
		ans *answer
		err error
	}
	results := [2]result{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		results[1].ans, results[1].err = r.resolve(ctx, name, dns.TypeAAAA)
	}()
	results[0].ans, results[0].err = r.resolve(ctx, name, dns.TypeA)
	<-done

	for _, res := range results {
		if res.err != nil && IsValidationFailure(res.err) {
			if !r.isSignedHost(ctx, name, res.err) {
				return r.lookupInsecureAddrs(ctx, name)
			}
			return addrItem{}, res.err
		}
	}
	if results[0].err != nil && results[1].err != nil {
		if !r.isSignedHost(ctx, name, results[0].err) {
			if item, err := r.lookupInsecureAddrs(ctx, name); err == nil && len(item.addrs) > 0 {
				return item, nil
			}
		}
		if labelCount(name) == 1 && IsUnavailable(results[0].err) {
			return r.lookupLocalAddrs(ctx, name)
		}
		return addrItem{}, results[0].err
	}
	var (
		addrs  []netip.Addr
		secure = true
		ttl    = maxAnswerTTL
		local  bool
	)
	for _, res := range results {
		if res.err != nil || res.ans == nil {
			// One address family failing at the transport level is tolerated when the other answered.
			continue
		}
		local = local || res.ans.local
		secure = secure && res.ans.secure
		ttl = min(ttl, res.ans.ttl)
		for _, rr := range res.ans.rrs {
			switch record := rr.(type) {
			case *dns.A:
				addrs = append(addrs, record.Addr.Unmap())
			case *dns.AAAA:
				addrs = append(addrs, record.Addr)
			}
		}
	}
	if local {
		return r.lookupLocalAddrs(ctx, name)
	}
	if len(addrs) == 0 {
		return addrItem{}, noHost(name)
	}
	item := addrItem{addrs: addrs, secure: secure, expires: r.now().Add(clampTTL(ttl, maxAnswerTTL))}
	r.storeAddrs(name, item)
	return item, nil
}

func (r *Resolver) lookupLocalAddrs(ctx context.Context, name string) (addrItem, error) {
	found, err := r.cfg.local(ctx, strings.TrimSuffix(name, "."))
	if err != nil || len(found) == 0 {
		return addrItem{}, noHost(name)
	}
	item := addrItem{addrs: found, secure: false, expires: r.now().Add(minCacheTTL)}
	r.storeAddrs(name, item)
	return item, nil
}

func (r *Resolver) storeAddrs(name string, item addrItem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.addrs) >= maxCacheEntries {
		r.evictLocked()
	}
	r.addrs[name] = item
}

// LookupTXT returns the validated TXT strings of host.
func (r *Resolver) LookupTXT(ctx context.Context, host string) (values []string, secure bool, err error) {
	name := canon(host)
	r.mu.Lock()
	item, ok := r.txts[name]
	if ok && !r.now().Before(item.expires) {
		delete(r.txts, name)
		ok = false
	}
	r.mu.Unlock()
	if ok {
		return item.values, item.secure, nil
	}
	value, err := r.sharedCall(ctx, "txt|"+name, func(ctx context.Context) (any, error) {
		ans, err := r.resolve(ctx, name, dns.TypeTXT)
		if err != nil {
			if IsValidationFailure(err) && !r.isSignedHost(ctx, name, err) {
				return r.lookupInsecureTXT(ctx, name)
			}
			return nil, err
		}
		if ans.local {
			return txtItem{}, upstream(name, "name is outside the global DNS")
		}
		var out []string
		for _, rr := range ans.rrs {
			if txt, isTXT := rr.(*dns.TXT); isTXT {
				out = append(out, strings.Join(txt.Txt, ""))
			}
		}
		result := txtItem{values: out, secure: ans.secure, expires: r.now().Add(clampTTL(ans.ttl, maxAnswerTTL))}
		r.mu.Lock()
		if len(r.txts) >= maxCacheEntries {
			r.evictLocked()
		}
		r.txts[name] = result
		r.mu.Unlock()
		return result, nil
	})
	if err != nil {
		return nil, false, err
	}
	result := value.(txtItem)
	return result.values, result.secure, nil
}

// Validate authenticates the DNS data of host without returning it. It is used when another party,
// such as a proxy, performs the connection-time resolution. Only genuine validation failures are
// reported: an unreachable resolver or a missing name leaves the decision to the proxy.
func (r *Resolver) Validate(ctx context.Context, host string) error {
	_, _, err := r.LookupAddrs(ctx, host)
	if err == nil || !IsValidationFailure(err) {
		return nil
	}
	return err
}

// resolve fetches (name, qtype), following and authenticating CNAME and DNAME chains.
func (r *Resolver) resolve(ctx context.Context, name string, qtype uint16) (*answer, error) {
	zone, err := r.enclosing(ctx, name)
	if err != nil {
		return nil, err
	}
	if zone.absent {
		return &answer{local: true, ttl: minCacheTTL}, nil
	}
	result := &answer{secure: true, ttl: maxAnswerTTL}
	current := name
	for range maxCNAMEHops {
		queried := current
		msg, err := r.query(ctx, queried, qtype, !zone.insecure)
		if err != nil {
			return nil, err
		}
		s := collect(msg.Answer, msg.Ns)
		for range maxCNAMEHops {
			zone, err := r.enclosing(ctx, current)
			if err != nil {
				return nil, err
			}
			if zone.absent {
				return nil, indeterminate(current, "alias target is outside the global DNS")
			}
			if set := s.rr[setKey{current, qtype}]; len(set) > 0 {
				ttl, secure, err := r.authenticate(s, set, zone)
				if err != nil {
					return nil, err
				}
				result.rrs = append(result.rrs, set...)
				result.secure = result.secure && secure
				result.ttl = min(result.ttl, ttl)
				return result, nil
			}
			target, ok, err := r.followAlias(ctx, s, current, zone, result)
			if err != nil {
				return nil, err
			}
			if !ok {
				break
			}
			current = target
		}
		if msg.Rcode == dns.RcodeNameError || current == queried {
			// Authoritative absence is not security relevant: no addresses are produced.
			return result, nil
		}
	}
	return nil, indeterminate(name, "alias chain is too long")
}

// followAlias authenticates the CNAME (or DNAME-synthesized CNAME) at current and returns its target.
func (r *Resolver) followAlias(ctx context.Context, s *sets, current string, zone *zoneInfo, result *answer) (string, bool, error) {
	if set := s.rr[setKey{current, dns.TypeCNAME}]; len(set) == 1 {
		cname, ok := set[0].(*dns.CNAME)
		if !ok {
			return "", false, nil
		}
		ttl, secure, err := r.authenticate(s, set, zone)
		if err != nil {
			return "", false, err
		}
		result.secure = result.secure && secure
		result.ttl = min(result.ttl, ttl)
		return canon(cname.Target), true, nil
	}
	// A DNAME at an ancestor synthesizes the CNAME, which carries no signature of its own.
	for owner := parentName(current); owner != "."; owner = parentName(owner) {
		set := s.rr[setKey{owner, dns.TypeDNAME}]
		if len(set) != 1 {
			continue
		}
		dname, ok := set[0].(*dns.DNAME)
		if !ok {
			continue
		}
		dnameZone, err := r.enclosing(ctx, owner)
		if err != nil {
			return "", false, err
		}
		ttl, secure, err := r.authenticate(s, set, dnameZone)
		if err != nil {
			return "", false, err
		}
		prefix := strings.TrimSuffix(current, owner)
		target := canon(prefix + canon(dname.Target))
		if cnames := s.rr[setKey{current, dns.TypeCNAME}]; len(cnames) == 1 {
			if cn, isCNAME := cnames[0].(*dns.CNAME); isCNAME && canon(cn.Target) != target {
				return "", false, bogus(current, "synthesized CNAME does not match the DNAME")
			}
		}
		result.secure = result.secure && secure
		result.ttl = min(result.ttl, ttl)
		return target, true, nil
	}
	return "", false, nil
}

// authenticate validates set within zone and reports its cache lifetime and whether it was signed.
func (r *Resolver) authenticate(s *sets, set []dns.RR, zone *zoneInfo) (time.Duration, bool, error) {
	owner := canon(set[0].Header().Name)
	typ := dns.RRToType(set[0])
	if zone.insecure {
		return minTTL(set), false, nil
	}
	res, ok := r.verifySet(set, s.sig[setKey{owner, typ}], zone)
	if !ok {
		return 0, false, bogus(owner, "RRset is unsigned or its signature is invalid")
	}
	if res.wildcard {
		proved, insecure := r.proveWildcard(s, owner, res.labels, zone)
		if !proved {
			return 0, false, bogus(owner, "wildcard expansion lacks a proof of non-existence")
		}
		if insecure {
			return res.ttl, false, nil
		}
	}
	return res.ttl, true, nil
}

// isSignedHost reports whether name or its governing zone below the TLD
// has a DS signature in DNS, meaning DNSSEC validation must be enforced.
func (r *Resolver) isSignedHost(ctx context.Context, name string, err error) bool {
	c := canon(name)
	if c == "." || c == "" {
		return false
	}
	var errName string
	if target, ok := errors.AsType[*Error](err); ok {
		errName = target.Name
	}
	// If the validation failure is on a specific delegation domain below the TLD,
	// it represents a broken delegation for that domain itself.
	if errName != "" && errName != "." && parentName(errName) != "." {
		return true
	}
	// If the failure is at the root (.) or a top-level domain (like com. or org.),
	// check whether the target domain or an enclosing apex below the TLD actually
	// has a DS record. Domains without DS signatures must remain accessible.
	for cur := c; cur != "." && cur != ""; cur = parentName(cur) {
		if parentName(cur) == "." {
			break
		}
		msg, qErr := r.query(ctx, cur, dns.TypeDS, false)
		if qErr != nil || msg == nil {
			continue
		}
		for _, rr := range msg.Answer {
			if _, ok := rr.(*dns.DS); ok {
				return true
			}
		}
	}
	return false
}

func (r *Resolver) lookupInsecureAddrs(ctx context.Context, name string) (addrItem, error) {
	type result struct {
		rrs []dns.RR
		ttl time.Duration
		err error
	}
	results := [2]result{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		msg, err := r.query(ctx, name, dns.TypeAAAA, false)
		if err == nil && msg != nil {
			results[1].rrs = msg.Answer
			results[1].ttl = minTTL(msg.Answer)
		} else {
			results[1].err = err
		}
	}()
	msg, err := r.query(ctx, name, dns.TypeA, false)
	if err == nil && msg != nil {
		results[0].rrs = msg.Answer
		results[0].ttl = minTTL(msg.Answer)
	} else {
		results[0].err = err
	}
	<-done

	var addrs []netip.Addr
	ttl := maxAnswerTTL
	for _, res := range results {
		if res.err != nil || len(res.rrs) == 0 {
			continue
		}
		ttl = min(ttl, res.ttl)
		for _, rr := range res.rrs {
			switch record := rr.(type) {
			case *dns.A:
				addrs = append(addrs, record.Addr.Unmap())
			case *dns.AAAA:
				addrs = append(addrs, record.Addr)
			}
		}
	}
	if len(addrs) == 0 {
		return r.lookupLocalAddrs(ctx, name)
	}
	item := addrItem{addrs: addrs, secure: false, expires: r.now().Add(clampTTL(ttl, maxAnswerTTL))}
	r.storeAddrs(name, item)
	return item, nil
}

func (r *Resolver) lookupInsecureTXT(ctx context.Context, name string) (txtItem, error) {
	msg, err := r.query(ctx, name, dns.TypeTXT, false)
	if err != nil {
		return txtItem{}, err
	}
	var out []string
	ttl := maxAnswerTTL
	if msg != nil {
		ttl = min(ttl, minTTL(msg.Answer))
		for _, rr := range msg.Answer {
			if txt, isTXT := rr.(*dns.TXT); isTXT {
				out = append(out, strings.Join(txt.Txt, ""))
			}
		}
	}
	result := txtItem{values: out, secure: false, expires: r.now().Add(clampTTL(ttl, maxAnswerTTL))}
	r.mu.Lock()
	if len(r.txts) >= maxCacheEntries {
		r.evictLocked()
	}
	r.txts[name] = result
	r.mu.Unlock()
	return result, nil
}
