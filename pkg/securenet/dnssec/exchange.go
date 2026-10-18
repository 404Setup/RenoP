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
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"time"

	"codeberg.org/miekg/dns"
)

// NewResolver returns a validating resolver bound to the IANA root trust anchors. servers returns
// the recursive resolvers ("host:port") to consult, in order of preference; their answers are never
// trusted without local validation, so untrusted or public resolvers are acceptable.
func NewResolver(servers func() []string) *Resolver {
	return newResolver(resolverConfig{
		servers:  servers,
		exchange: networkExchange(),
		local:    networkLocal,
		anchors:  rootAnchors(),
	})
}

func randomID() uint16 {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("dnssec: system randomness is unavailable")
	}
	return binary.BigEndian.Uint16(b[:])
}

func networkExchange() exchanger {
	client := &dns.Client{Transport: &dns.Transport{
		Dialer:       &net.Dialer{Timeout: 3 * time.Second, KeepAlive: -1},
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 2 * time.Second,
	}}
	return func(ctx context.Context, query *dns.Msg, server string) (*dns.Msg, error) {
		query.ID = randomID()
		response, err := exchangeChecked(ctx, client, query, "udp", server)
		if err != nil {
			return nil, err
		}
		if response.Truncated {
			query.ID = randomID()
			return exchangeChecked(ctx, client, query, "tcp", server)
		}
		return response, nil
	}
}

func exchangeChecked(ctx context.Context, client *dns.Client, query *dns.Msg, network, server string) (*dns.Msg, error) {
	if len(query.Question) != 1 {
		return nil, errors.New("query must carry exactly one question")
	}
	name, qtype := canon(query.Question[0].Header().Name), dns.RRToType(query.Question[0])
	id := query.ID
	response, _, err := client.Exchange(ctx, query, network, server)
	if err != nil {
		return nil, err
	}
	if response.ID != id || !response.Response || len(response.Question) != 1 ||
		canon(response.Question[0].Header().Name) != name || dns.RRToType(response.Question[0]) != qtype {
		return nil, errors.New("response does not match the query")
	}
	return response, nil
}
