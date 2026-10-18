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

import "codeberg.org/miekg/dns"

// rootAnchors returns the IANA root zone trust anchors (https://data.iana.org/root-anchors/root-anchors.xml)
// as DS records. A function returns fresh values on every call so the anchors cannot be mutated.
func rootAnchors() []*dns.DS {
	anchor := func(tag uint16, digest string) *dns.DS {
		ds := &dns.DS{Hdr: dns.Header{Name: ".", Class: dns.ClassINET}}
		ds.KeyTag, ds.Algorithm, ds.DigestType, ds.Digest = tag, dns.RSASHA256, dns.SHA256, digest
		return ds
	}
	return []*dns.DS{
		// KSK-2017
		anchor(20326, "E06D44B80B8F1D39A95C0B0D7C65D08458E880409BBC683457104237C7F8EC8D"),
		// KSK-2024
		anchor(38696, "683D2D0ACB8C9B712A1948B27F741219298D0A450D612C483AF444A4C0FB2B16"),
	}
}
