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
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"codeberg.org/miekg/dns"
	"golang.org/x/sync/singleflight"
)

const (
	maxCacheEntries = 4096
	minCacheTTL     = 10 * time.Second
	maxAnswerTTL    = 5 * time.Minute
	maxZoneTTL      = time.Hour
	sharedTimeout   = 15 * time.Second
	maxCNAMEHops    = 8
)

// exchanger sends one query to one server and returns the matching response.
type exchanger func(ctx context.Context, query *dns.Msg, server string) (*dns.Msg, error)

// localLookup resolves names that are not part of the global DNS (single-label names,
// non-delegated top-level domains) through the operating system resolver.
type localLookup func(ctx context.Context, host string) ([]netip.Addr, error)

type resolverConfig struct {
	servers  func() []string
	exchange exchanger
	local    localLookup
	anchors  []*dns.DS
	now      func() time.Time
}

type zoneInfo struct {
	name string
	keys []*dns.DNSKEY
	// insecure means a provably unsigned delegation exists at or above name.
	insecure bool
	// absent means the root proved the top-level domain does not exist.
	absent  bool
	expires time.Time
}

type zoneItem struct {
	info    *zoneInfo
	expires time.Time
}

type addrItem struct {
	addrs   []netip.Addr
	secure  bool
	expires time.Time
}

type txtItem struct {
	values  []string
	secure  bool
	expires time.Time
}

// Resolver is a caching validating resolver. It is safe for concurrent use.
type Resolver struct {
	cfg    resolverConfig
	group  singleflight.Group
	mu     sync.Mutex
	zones  map[string]zoneItem
	addrs  map[string]addrItem
	txts   map[string]txtItem
	nextID atomic.Uint32
	// preferred is the index of the server that answered last.
	preferred atomic.Uint32
}

func newResolver(cfg resolverConfig) *Resolver {
	if cfg.now == nil {
		cfg.now = time.Now
	}
	return &Resolver{
		cfg:   cfg,
		zones: make(map[string]zoneItem),
		addrs: make(map[string]addrItem),
		txts:  make(map[string]txtItem),
	}
}

func (r *Resolver) now() time.Time { return r.cfg.now() }

func clampTTL(ttl, maximum time.Duration) time.Duration {
	return max(minCacheTTL, min(ttl, maximum))
}

// query asks the configured servers for (name, qtype) with DO set and returns the first usable response.
func (r *Resolver) query(ctx context.Context, name string, qtype uint16, requireSigned bool) (*dns.Msg, error) {
	servers := r.cfg.servers()
	if len(servers) == 0 {
		return nil, upstream(name, "no DNS server is configured")
	}
	start := int(r.preferred.Load()) % len(servers)
	var (
		last         error
		unsignedResp *dns.Msg
		unsignedIdx  uint32
	)
	for i := range servers {
		if err := ctx.Err(); err != nil {
			return nil, upstream(name, err.Error())
		}
		idx := (start + i) % len(servers)
		q := dns.NewMsg(name, qtype)
		if q == nil {
			return nil, upstream(name, "unsupported query type")
		}
		q.RecursionDesired = true
		q.Security = true
		q.CheckingDisabled = true
		q.UDPSize = 1232
		resp, err := r.cfg.exchange(ctx, q, servers[idx])
		if err != nil {
			last = err
			continue
		}
		switch resp.Rcode {
		case dns.RcodeSuccess, dns.RcodeNameError:
			if len(servers) > 1 && strippedDNSSEC(qtype, requireSigned, resp) {
				if unsignedResp == nil {
					unsignedResp = resp
					unsignedIdx = uint32(idx)
				}
				continue
			}
			r.preferred.Store(uint32(idx))
			return resp, nil
		default:
			last = upstream(name, "server returned an error response")
		}
	}
	if unsignedResp != nil {
		r.preferred.Store(unsignedIdx)
		return unsignedResp, nil
	}
	if last == nil {
		last = upstream(name, "no response")
	}
	if errorKind(last) != 0 {
		return nil, last
	}
	return nil, upstream(name, last.Error())
}

func strippedDNSSEC(qtype uint16, requireSigned bool, msg *dns.Msg) bool {
	if !requireSigned || hasRRSIG(msg) {
		return false
	}
	return qtype == dns.TypeDNSKEY || qtype == dns.TypeDS || len(msg.Answer) > 0
}

func hasRRSIG(msg *dns.Msg) bool {
	for _, rr := range msg.Answer {
		if _, ok := rr.(*dns.RRSIG); ok {
			return true
		}
	}
	for _, rr := range msg.Ns {
		if _, ok := rr.(*dns.RRSIG); ok {
			return true
		}
	}
	return false
}

// sharedCall runs fn once for concurrent callers using the same key. The computation is detached
// from any single caller's cancellation but bounded in time.
func (r *Resolver) sharedCall(ctx context.Context, key string, fn func(context.Context) (any, error)) (any, error) {
	ch := r.group.DoChan(key, func() (any, error) {
		detached, cancel := context.WithTimeout(context.WithoutCancel(ctx), sharedTimeout)
		defer cancel()
		return fn(detached)
	})
	select {
	case res := <-ch:
		return res.Val, res.Err
	case <-ctx.Done():
		return nil, upstream(key, ctx.Err().Error())
	}
}

func (r *Resolver) getZone(name string) (*zoneInfo, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.zones[name]
	if !ok {
		return nil, false
	}
	now := r.now()
	if !now.Before(item.expires) || !now.Before(item.info.expires) {
		delete(r.zones, name)
		return nil, false
	}
	return item.info, true
}

func (r *Resolver) putZone(name string, info *zoneInfo, expires time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.zones) >= maxCacheEntries {
		r.evictLocked()
	}
	r.zones[name] = zoneItem{info: info, expires: expires}
}

func (r *Resolver) evictLocked() {
	now := r.now()
	for k, v := range r.zones {
		if !now.Before(v.expires) {
			delete(r.zones, k)
		}
	}
	for k, v := range r.addrs {
		if !now.Before(v.expires) {
			delete(r.addrs, k)
		}
	}
	for k, v := range r.txts {
		if !now.Before(v.expires) {
			delete(r.txts, k)
		}
	}
	if len(r.zones) >= maxCacheEntries {
		clear(r.zones)
	}
	if len(r.addrs) >= maxCacheEntries {
		clear(r.addrs)
	}
	if len(r.txts) >= maxCacheEntries {
		clear(r.txts)
	}
}

// networkLocal adapts the operating system resolver for names outside the global DNS.
func networkLocal(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}
