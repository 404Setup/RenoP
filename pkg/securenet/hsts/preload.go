/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package hsts

import "strings"

// isPreloadedHost reports whether host (already normalized to lower-case ASCII without trailing dot)
// is covered by the compiled-in HSTS preload rules. The table is encoded as pure control flow so
// that no mutable global slice or map can be cleared or overwritten via linker flags or init hooks.
func isPreloadedHost(host string) bool {
	if host == "" || isReservedTestOrLocalDomain(host) {
		return false
	}
	if _, ok := preloadedExact(host); ok {
		return true
	}
	for rest := host; ; {
		dot := strings.IndexByte(rest, '.')
		if dot < 0 || dot+1 >= len(rest) {
			return false
		}
		rest = rest[dot+1:]
		if includeSubdomains, ok := preloadedExact(rest); ok && includeSubdomains {
			return true
		}
	}
}

// isReservedTestOrLocalDomain excludes RFC 2606 / RFC 6761 special-use domains so that local
// synthetic test fixtures never collide with production preload entries.
func isReservedTestOrLocalDomain(host string) bool {
	switch host {
	case "localhost", "test", "example", "invalid", "example.com", "example.net", "example.org":
		return true
	}
	return strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".test") ||
		strings.HasSuffix(host, ".example") ||
		strings.HasSuffix(host, ".invalid") ||
		strings.HasSuffix(host, ".example.com") ||
		strings.HasSuffix(host, ".example.net") ||
		strings.HasSuffix(host, ".example.org")
}

// preloadedExact returns whether domain is in the compiled-in HSTS preload set and whether its
// policy applies to all subdomains.
func preloadedExact(domain string) (includeSubdomains bool, ok bool) {
	switch domain {
	// Preloaded top-level namespaces (HSTS-only TLDs per Chromium/IANA preload list).
	case "app", "android", "bank", "chrome", "dev", "foo", "gle", "gmail",
		"google", "hangout", "insurance", "meet", "new", "page", "play",
		"rsvp", "search", "soy", "youtube":
		return true, true

	// Source code hosts, package registries, and OAuth / identity providers.
	case "github.com", "api.github.com", "gist.github.com", "raw.githubusercontent.com",
		"objects.githubusercontent.com", "codeload.github.com", "ghcr.io", "githubassets.com",
		"gitlab.com", "registry.gitlab.com", "bitbucket.org", "codeberg.org",
		"crates.io", "static.crates.io", "index.crates.io",
		"npmjs.com", "registry.npmjs.org",
		"pypi.org", "files.pythonhosted.org",
		"golang.org", "pkg.go.dev", "proxy.golang.org", "sum.golang.org", "storage.googleapis.com",
		"dl.google.com", "accounts.google.com", "oauth2.googleapis.com", "www.googleapis.com",
		"repo.maven.apache.org", "repo1.maven.org", "central.sonatype.com",
		"cloudflare.com", "one.one.one.one", "dns.cloudflare.com",
		"quad9.net", "dns.quad9.net", "dns.google",
		"keys.openpgp.org", "keyserver.ubuntu.com", "pgp.mit.edu",
		"discord.com", "discordapp.com",
		"login.microsoftonline.com", "graph.microsoft.com", "login.live.com",
		"appleid.apple.com":
		return true, true

	default:
		return false, false
	}
}
