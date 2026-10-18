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

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/url"
	"strings"
)

//go:embed *.go
var embeddedSources embed.FS

// sourceManifestDigest is the canonical SHA-256 digest over all production .go files in this package
// with line endings normalized to LF and this 64-byte hex constant masked with '0'.
const sourceManifestDigest = "dfc00198b56e5bc6c70ffda0ec14b7e0358b31894d4edf2e7a073ceb44a1a938"

func expectedSourceFiles() [6]string {
	return [6]string{
		"errors.go",
		"header.go",
		"integrity.go",
		"policy.go",
		"preload.go",
		"transport.go",
	}
}

func verifyPackageIntegrity(p *Policy) error {
	if p == nil {
		return tampered("", "HSTS policy is nil")
	}
	entries, err := embeddedSources.ReadDir(".")
	if err != nil {
		return tampered("", "unable to read embedded HSTS sources")
	}
	expected := expectedSourceFiles()
	seen := make(map[string]bool, len(expected))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			return tampered("", "unexpected non-Go entry in HSTS package: "+name)
		}
		raw, readErr := embeddedSources.ReadFile(name)
		if readErr != nil {
			return tampered("", "unable to read embedded HSTS file: "+name)
		}
		norm := bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
		if err := checkForbiddenDirectives(name, norm, strings.HasSuffix(name, "_test.go")); err != nil {
			return err
		}
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		allowed := false
		for _, exp := range expected {
			if name == exp {
				allowed = true
				break
			}
		}
		if !allowed {
			return tampered("", "unexpected source file injected into HSTS package: "+name)
		}
		seen[name] = true
	}
	for _, exp := range expected {
		if !seen[exp] {
			return tampered("", "missing required HSTS source file: "+exp)
		}
	}

	digest, err := computeCanonicalManifestAndVerifyAST(expected)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(digest), []byte(sourceManifestDigest)) != 1 {
		return tampered("", "compile-time HSTS source manifest digest mismatch")
	}
	return runBehavioralCanary()
}

func computeCanonicalManifestAndVerifyAST(files [6]string) (string, error) {
	fset := token.NewFileSet()
	hasher := sha256.New()
	requiredFuncs := map[string]int{
		"isPreloadedHost":        3,
		"preloadedExact":         1,
		"parseHeader":            2,
		"parseSingleHeader":      5,
		"RequiresHTTPS":          1,
		"ValidateURL":            4,
		"ValidateRequest":        5,
		"VerifyWitness":          4,
		"ObserveResponse":        4,
		"ObserveHeader":          4,
		"AttachTransport":        5,
		"RoundTrip":              5,
		"verifyPackageIntegrity": 5,
		"runBehavioralCanary":    5,
	}
	foundFuncs := make(map[string]int, len(requiredFuncs))

	for _, name := range files {
		raw, err := embeddedSources.ReadFile(name)
		if err != nil {
			return "", tampered("", "unable to read embedded file: "+name)
		}
		norm := bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
		astFile, err := parser.ParseFile(fset, name, norm, parser.ParseComments)
		if err != nil {
			return "", tampered("", "unable to parse embedded AST for "+name)
		}
		if astFile.Name == nil || astFile.Name.Name != "hsts" {
			return "", tampered("", "unexpected package name in "+name)
		}
		for _, imp := range astFile.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			switch impPath {
			case "unsafe", "reflect", "plugin", "runtime/debug":
				return "", tampered("", "forbidden import "+impPath+" in "+name)
			}
		}
		for _, decl := range astFile.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name == nil {
				continue
			}
			if fn.Recv == nil && fn.Name.Name == "init" {
				return "", tampered("", "forbidden init function in "+name)
			}
			if fn.Body != nil {
				foundFuncs[fn.Name.Name] = len(fn.Body.List)
			}
		}

		canonicalBytes := norm
		if name == "integrity.go" {
			masked, ok := maskManifestConstant(norm)
			if !ok {
				return "", tampered("", "sourceManifestDigest declaration missing or malformed")
			}
			canonicalBytes = masked
		}
		_, _ = hasher.Write([]byte(name))
		_, _ = hasher.Write([]byte{0})
		_, _ = hasher.Write(canonicalBytes)
		_, _ = hasher.Write([]byte{0})
	}

	for fnName, minStmts := range requiredFuncs {
		if got := foundFuncs[fnName]; got < minStmts {
			return "", tampered("", "required HSTS function "+fnName+" is missing or stubbed")
		}
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func maskManifestConstant(src []byte) ([]byte, bool) {
	const prefix = `const sourceManifestDigest = "`
	idx := bytes.Index(src, []byte(prefix))
	if idx < 0 {
		return nil, false
	}
	start := idx + len(prefix)
	if start+65 > len(src) || src[start+64] != '"' {
		return nil, false
	}
	out := make([]byte, len(src))
	copy(out, src)
	for i := range 64 {
		ch := out[start+i]
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
			return nil, false
		}
		out[start+i] = '0'
	}
	return out, true
}

func checkForbiddenDirectives(name string, src []byte, isTest bool) error {
	pGoBuild := "//" + "go:build"
	pPlusBuild := "//" + " +build"
	pLinkname := "//" + "go:linkname"
	pNoescape := "//" + "go:noescape"
	pNosplit := "//" + "go:nosplit"
	pUintptr := "//" + "go:uintptrescapes"

	for line := range bytes.SplitSeq(src, []byte("\n")) {
		trimmed := strings.TrimSpace(string(line))
		if !strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.HasPrefix(trimmed, pLinkname) ||
			strings.HasPrefix(trimmed, pNoescape) ||
			strings.HasPrefix(trimmed, pNosplit) ||
			strings.HasPrefix(trimmed, pUintptr) {
			return tampered("", "forbidden compiler directive in "+name)
		}
		if !isTest && (strings.HasPrefix(trimmed, pGoBuild) || strings.HasPrefix(trimmed, pPlusBuild)) {
			return tampered("", "forbidden build tag in "+name)
		}
	}
	return nil
}

func runBehavioralCanary() error {
	canary := newRawPolicy()
	canary.selfCheck.Do(func() {})

	// 1. Preload enforcement checks.
	for _, blockedURL := range []string{
		"http://github.com/404Setup/renop",
		"http://api.github.com/repos",
		"http://sub.github.com/index.html",
		"http://codeberg.org/miekg/dns",
	} {
		u, err := url.Parse(blockedURL)
		if err != nil {
			return tampered("", "canary URL parse failed")
		}
		if err := canary.ValidateURL(u); !IsViolation(err) {
			return tampered("", "canary preload check failed to block "+blockedURL)
		}
	}
	allowedURL, _ := url.Parse("https://github.com/404Setup/renop")
	if err := canary.ValidateURL(allowedURL); err != nil {
		return tampered("", "canary rejected valid HTTPS preload URL")
	}

	// 2. Host-header mismatch check.
	mismatchReq := &http.Request{
		Method: http.MethodGet,
		URL:    &url.URL{Scheme: "http", Host: "example.com", Path: "/"},
		Host:   "github.com",
	}
	if _, err := canary.ValidateRequest(mismatchReq); !IsViolation(err) {
		return tampered("", "canary failed to block Host header domain fronting")
	}

	// 3. Dynamic learning & non-TLS rejection check.
	var randBytes [8]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		return tampered("", "canary randomness failed")
	}
	dynDomain := "canary-" + hex.EncodeToString(randBytes[:]) + ".org"
	hdr := make(http.Header)
	hdr.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

	if err := canary.ObserveHeader(dynDomain, false, hdr); err != nil {
		return tampered("", "canary failed on plaintext header observation")
	}
	if reqHTTPS, err := canary.RequiresHTTPS(dynDomain); err != nil || reqHTTPS {
		return tampered("", "canary accepted HSTS header over plaintext transport")
	}

	if err := canary.ObserveHeader(dynDomain, true, hdr); err != nil {
		return tampered("", "canary failed to learn TLS HSTS header")
	}
	for _, host := range []string{dynDomain, "sub." + dynDomain} {
		reqHTTPS, err := canary.RequiresHTTPS(host)
		if err != nil || !reqHTTPS {
			return tampered("", "canary failed to enforce learned HSTS policy for "+host)
		}
	}

	// 4. Witness forgery detection check.
	httpsReq := &http.Request{
		Method: http.MethodGet,
		URL:    &url.URL{Scheme: "https", Host: dynDomain, Path: "/"},
		Host:   dynDomain,
	}
	w, err := canary.ValidateRequest(httpsReq)
	if err != nil {
		return tampered("", "canary failed to issue witness for HTTPS request")
	}
	if err := canary.VerifyWitness(w, httpsReq); err != nil {
		return tampered("", "canary failed to verify valid witness")
	}
	forgedWitness := w
	forgedWitness.tag[0] ^= 0x01
	if err := canary.VerifyWitness(forgedWitness, httpsReq); !IsTampered(err) {
		return tampered("", "canary failed to detect forged witness tag")
	}

	// 5. In-memory entry MAC & shard count tamper detection check.
	tamperPolicy := newRawPolicy()
	tamperPolicy.selfCheck.Do(func() {})
	if err := tamperPolicy.ObserveHeader(dynDomain, true, hdr); err != nil {
		return tampered("", "canary failed to seed tamper policy")
	}
	shard := &tamperPolicy.shards[shardIndex(dynDomain)]
	entry := shard.entries[dynDomain]
	entry.includeSubdomains = false
	shard.entries[dynDomain] = entry
	if _, err := tamperPolicy.RequiresHTTPS(dynDomain); !IsTampered(err) {
		return tampered("", "canary failed to detect mutated HSTS entry in memory")
	}

	countPolicy := newRawPolicy()
	countPolicy.selfCheck.Do(func() {})
	if err := countPolicy.ObserveHeader(dynDomain, true, hdr); err != nil {
		return tampered("", "canary failed to seed count policy")
	}
	countShard := &countPolicy.shards[shardIndex(dynDomain)]
	countShard.maskedCount.Store(countShard.countMask ^ 99)
	if _, err := countPolicy.RequiresHTTPS(dynDomain); !IsTampered(err) {
		return tampered("", "canary failed to detect mutated shard count")
	}

	return nil
}
