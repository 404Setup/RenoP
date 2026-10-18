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
	"os"
	"testing"
	"time"

	"renop/pkg/securenet/sysdns"
)

// TestLiveInternet validates real signed and unsigned names against the production trust anchors.
// It needs outbound DNS and is opt-in: set RENOP_TEST_DNSSEC_LIVE=1.
func TestLiveInternet(t *testing.T) {
	if os.Getenv("RENOP_TEST_DNSSEC_LIVE") != "1" {
		t.Skip("set RENOP_TEST_DNSSEC_LIVE=1 to query the public DNS")
	}
	r := NewResolver(sysdns.Servers)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for _, host := range []string{"cloudflare.com", "www.ietf.org", "example.com", "github.com", "google.com", "registry.npmjs.org", "proxy.golang.org"} {
		addrs, secure, err := r.LookupAddrs(ctx, host)
		t.Logf("%-22s secure=%-5v addrs=%v err=%v", host, secure, addrs, err)
		if err != nil {
			t.Errorf("%s: %v", host, err)
		}
	}
	if _, secure, err := r.LookupAddrs(ctx, "cloudflare.com"); err != nil || !secure {
		t.Errorf("cloudflare.com must validate as secure (secure=%v err=%v)", secure, err)
	}
	_, _, err := r.LookupAddrs(ctx, "www.dnssec-failed.org")
	t.Logf("dnssec-failed.org -> %v", err)
}
