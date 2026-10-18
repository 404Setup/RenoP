/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package security

import (
	"math"
	"testing"
)

func TestIPPolicyRules(t *testing.T) {
	tests := []struct {
		name     string
		rule     Rule
		location Location
		allowed  bool
	}{
		{"single", Rule{Kind: "ip", Value: "127.0.0.1"}, Location{IP: "::ffff:127.0.0.1"}, true},
		{"cidr", Rule{Kind: "cidr", Value: "127.0.0.1/16"}, Location{IP: "127.0.255.255"}, true},
		{"cidr outside", Rule{Kind: "cidr", Value: "127.0.0.1/16"}, Location{IP: "127.1.0.1"}, false},
		{"range", Rule{Kind: "range", Value: "127.0.0.1-127.1.1.1"}, Location{IP: "127.1.1.1"}, true},
		{"range outside", Rule{Kind: "range", Value: "127.0.0.1-127.1.1.1"}, Location{IP: "127.1.1.2"}, false},
		{"ipv6", Rule{Kind: "range", Value: "2001:db8::1-2001:db8::ffff"}, Location{IP: "2001:db8::2"}, true},
		{"asn", Rule{Kind: "asn", Value: "AS13335"}, Location{IP: "1.1.1.1", ASN: 13335}, true},
		{"missing asn", Rule{Kind: "asn", Value: "AS13335"}, Location{IP: "1.1.1.1"}, false},
		{"country", Rule{Kind: "country", Value: "us"}, Location{IP: "1.1.1.1", Country: "US"}, true},
		{"city", Rule{Kind: "city", Value: "Chicago"}, Location{IP: "1.1.1.1", City: "chicago"}, true},
		{"geo", Rule{Kind: "geo", Latitude: 41.88, Longitude: -87.63, RadiusKM: 10}, Location{IP: "1.1.1.1", Latitude: 41.89, Longitude: -87.64, Coordinates: true}, true},
		{"missing geo", Rule{Kind: "geo", Latitude: 0, Longitude: 0, RadiusKM: 10}, Location{IP: "1.1.1.1"}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			policy := &IPPolicy{Enabled: true, Rules: []Rule{test.rule}}
			if err := policy.Validate(); err != nil {
				t.Fatal(err)
			}
			if result := policy.Allows(test.location, nil); result != test.allowed {
				t.Fatalf("allowed = %v, want %v", result, test.allowed)
			}
		})
	}
}

func TestIPPolicyRejectsInvalidRules(t *testing.T) {
	for _, rule := range []Rule{{Kind: "unknown"}, {Kind: "range", Value: "fe80::1%zone-fe80::2%zone"}, {Kind: "range", Value: "127.1.1.1-127.0.0.1"}, {Kind: "range", Value: "::1-127.0.0.1"}, {Kind: "cidr", Value: "127.0.0.1/33"}, {Kind: "asn", Value: "0"}, {Kind: "country", Value: "USA"}, {Kind: "geo", RadiusKM: math.NaN()}} {
		if err := (&IPPolicy{Rules: []Rule{rule}}).Validate(); err == nil {
			t.Fatalf("accepted invalid rule %+v", rule)
		}
	}
	policy := &IPPolicy{Enabled: true}
	if policy.Allows(Location{IP: "127.0.0.1"}, nil) {
		t.Fatal("empty enabled policy must deny")
	}
	policy.CommonNearby = true
	if policy.Allows(Location{IP: "127.0.0.1", Proxy: true}, []Location{{IP: "127.0.0.1"}}) {
		t.Fatal("unsafe IP matched common addresses")
	}
}

func TestCommonAddressLearningAndRisk(t *testing.T) {
	now := 100 * DayMillis
	location := Location{IP: "192.0.2.1", Country: "US", City: "Chicago", Region: "Illinois", ASN: 100}
	profile := &LoginProfile{}
	profile.Learn(location, now)
	profile.Learn(location, now+1)
	profile.Learn(location, now+DayMillis)
	profile.Learn(location, now+2*DayMillis)
	if len(profile.Common(now+2*DayMillis)) != 1 || profile.Addresses[0].Count != 3 {
		t.Fatal("successful days not learned")
	}
	other := location
	other.IP = "192.0.2.2"
	other.ASN = 200
	if !profile.Risky(other, "device", now+2*DayMillis) {
		t.Fatal("different provider must be risky")
	}
	profile.Approvals = append(profile.Approvals, DeviceApproval{Fingerprint: "device", ExpiresAt: now + 30*DayMillis})
	other.Proxy = true
	if profile.Risky(other, "device", now+2*DayMillis) {
		t.Fatal("approved environment rejected")
	}
	profile.Learn(other, now+2*DayMillis)
	if len(profile.Addresses) != 1 || !profile.ProxyObserved {
		t.Fatal("proxy must not become common")
	}
	profile.Prune(now + 100*DayMillis)
	if len(profile.Addresses) != 0 || len(profile.Approvals) != 0 {
		t.Fatal("expired trust retained")
	}
}

func TestEnvironmentFingerprint(t *testing.T) {
	baseline := Fingerprint("en", "en,fr", "browser", "192.0.2.1")
	for _, fingerprint := range []string{Fingerprint("fr", "en,fr", "browser", "192.0.2.1"), Fingerprint("en", "en", "browser", "192.0.2.1"), Fingerprint("en", "en,fr", "other", "192.0.2.1"), Fingerprint("en", "en,fr", "browser", "192.0.2.2")} {
		if fingerprint == baseline {
			t.Fatal("environment change not detected")
		}
	}
}

func TestProxyInferenceUsesOnlyRecentSafeCommonCoordinates(t *testing.T) {
	now := 100 * DayMillis
	profile := &LoginProfile{Addresses: []KnownAddress{
		{Location: Location{IP: "192.0.2.1", Coordinates: true, Latitude: 41.88, Longitude: -87.63, ASN: 100}, Count: 3, LastSeen: now},
		{Location: Location{IP: "192.0.2.2", Coordinates: true, Proxy: true}, Count: 3, LastSeen: now},
	}}
	if len(profile.InferredRealLocations(now)) != 0 {
		t.Fatal("inferred proxy use without evidence")
	}
	profile.ProxyObserved = true
	if locations := profile.InferredRealLocations(now); len(locations) != 1 || locations[0].IP != "192.0.2.1" {
		t.Fatalf("inferred locations = %+v", locations)
	}
	if len(profile.InferredRealLocations(now+91*DayMillis)) != 0 {
		t.Fatal("inferred expired address")
	}
}
