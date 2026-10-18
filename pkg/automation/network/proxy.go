/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package network

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/http/httpproxy"

	"renop/pkg/securenet"
)

type systemProxyConfig struct {
	Enabled  bool
	Server   string
	Override string
}

var (
	cachedOSProxyOnce     sync.Once
	cachedOSProxy         systemProxyConfig
	sharedTransport       = sync.OnceValue(NewTransport)
	clientCache           sync.Map
	noRedirectClientCache sync.Map
)

func getOSSystemProxy() systemProxyConfig {
	cachedOSProxyOnce.Do(func() {
		cachedOSProxy = readOSSystemProxy()
	})
	return cachedOSProxy
}

func NewClient(timeout time.Duration) *http.Client {
	if cached, ok := clientCache.Load(timeout); ok {
		return cached.(*http.Client)
	}
	client := &http.Client{
		Timeout:       timeout,
		Transport:     sharedTransport(),
		CheckRedirect: securenet.WrapCheckRedirect(nil),
	}
	actual, _ := clientCache.LoadOrStore(timeout, client)
	return actual.(*http.Client)
}

func NewNoRedirectClient(timeout time.Duration) *http.Client {
	if cached, ok := noRedirectClientCache.Load(timeout); ok {
		return cached.(*http.Client)
	}
	client := &http.Client{
		Timeout:   timeout,
		Transport: sharedTransport(),
		CheckRedirect: securenet.WrapCheckRedirect(func(*http.Request, []*http.Request) error {
			return errors.New("redirects are not permitted")
		}),
	}
	actual, _ := noRedirectClientCache.LoadOrStore(timeout, client)
	return actual.(*http.Client)
}

func NewTransport() *http.Transport {
	return securenet.HardenTransport(&http.Transport{
		Proxy:                 securenet.WrapProxyFunc(resolveSystemProxy),
		DialContext:           securenet.DialContext(15*time.Second, 30*time.Second),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	})
}

func resolveSystemProxy(req *http.Request) (*url.URL, error) {
	if req == nil || req.URL == nil {
		return nil, nil
	}
	if IsLoopbackHost(req.URL.Hostname()) {
		return nil, nil
	}
	config := httpproxy.FromEnvironment()
	if hasAnyProxyEnv() {
		if allProxy := firstNonEmptyEnv("ALL_PROXY", "all_proxy"); allProxy != "" {
			if config.HTTPProxy == "" {
				config.HTTPProxy = allProxy
			}
			if config.HTTPSProxy == "" {
				config.HTTPSProxy = allProxy
			}
		}
		return config.ProxyFunc()(req.URL)
	}
	proxyURL, err := parseSystemProxyForURL(getOSSystemProxy(), req.URL)
	if err != nil || proxyURL == nil {
		return proxyURL, err
	}
	config.HTTPProxy = proxyURL.String()
	config.HTTPSProxy = proxyURL.String()
	return config.ProxyFunc()(req.URL)
}

func hasAnyProxyEnv() bool {
	return firstNonEmptyEnv("HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy") != ""
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func IsLoopbackHost(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

func isBypassedByOverride(host, override string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" || IsLoopbackHost(host) {
		return true
	}
	for pattern := range strings.SplitSeq(override, ";") {
		for sub := range strings.SplitSeq(pattern, ",") {
			sub = strings.ToLower(strings.TrimSpace(sub))
			if sub == "" {
				continue
			}
			if sub == "<local>" {
				if !strings.Contains(host, ".") && net.ParseIP(host) == nil {
					return true
				}
				continue
			}
			if h, _, err := net.SplitHostPort(sub); err == nil {
				sub = h
			}
			if sub == "*" || sub == host {
				return true
			}
			if strings.Contains(sub, "*") {
				if matched, _ := path.Match(sub, host); matched {
					return true
				}
			} else if strings.HasPrefix(sub, ".") && strings.HasSuffix(host, sub) {
				return true
			}
		}
	}
	return false
}

func parseSystemProxyForURL(cfg systemProxyConfig, reqURL *url.URL) (*url.URL, error) {
	if !cfg.Enabled || reqURL == nil {
		return nil, nil
	}
	raw := strings.TrimSpace(cfg.Server)
	if raw == "" {
		return nil, nil
	}
	host := reqURL.Hostname()
	if isBypassedByOverride(host, cfg.Override) {
		return nil, nil
	}

	targetScheme := strings.ToLower(reqURL.Scheme)
	if targetScheme == "" {
		targetScheme = "https"
	}

	// Windows per-protocol format: "http=127.0.0.1:7890;https=127.0.0.1:7890;socks=127.0.0.1:7891"
	protocol, _, perProtocol := strings.Cut(raw, "=")
	if perProtocol && !strings.Contains(protocol, "://") {
		byScheme := make(map[string]string)
		for part := range strings.SplitSeq(raw, ";") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			k, v, ok := strings.Cut(part, "=")
			if !ok {
				continue
			}
			k = strings.ToLower(strings.TrimSpace(k))
			v = strings.TrimSpace(v)
			if k != "" && v != "" {
				byScheme[k] = v
			}
		}
		if candidate := byScheme[targetScheme]; candidate != "" {
			return parseSingleProxySpec(candidate, "http")
		}
		if candidate := byScheme["http"]; candidate != "" {
			return parseSingleProxySpec(candidate, "http")
		}
		if candidate := byScheme["https"]; candidate != "" {
			return parseSingleProxySpec(candidate, "http")
		}
		if candidate := byScheme["socks"]; candidate != "" {
			return parseSingleProxySpec(candidate, "socks5")
		}
		if candidate := byScheme["socks5"]; candidate != "" {
			return parseSingleProxySpec(candidate, "socks5")
		}
		return nil, nil
	}

	return parseSingleProxySpec(raw, "http")
}

func parseSingleProxySpec(spec, defaultScheme string) (*url.URL, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, nil
	}
	if !strings.Contains(spec, "://") {
		if defaultScheme == "" {
			defaultScheme = "http"
		}
		spec = defaultScheme + "://" + spec
	}
	parsed, err := url.Parse(spec)
	if err != nil || parsed.Hostname() == "" {
		return nil, fmt.Errorf("invalid proxy address")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "socks5", "socks5h":
		return parsed, nil
	case "socks":
		parsed.Scheme = "socks5"
		return parsed, nil
	default:
		return nil, fmt.Errorf("unsupported proxy scheme: %s", parsed.Scheme)
	}
}
