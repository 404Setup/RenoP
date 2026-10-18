/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	xproxy "golang.org/x/net/proxy"

	"renop/internal/config"
	"renop/internal/service/proxy/outbound"
	"renop/internal/utils"
	"renop/pkg/securenet"
)

const maxOutboundProxyClients = 16

type outboundProxyKey struct {
	url      string
	username string
	password string
}

type cachedOutboundProxyClient struct {
	client   *http.Client
	lastUsed uint64
}

type outboundProxyClientPool struct {
	sync.Mutex
	clients map[outboundProxyKey]cachedOutboundProxyClient
	tick    uint64
}

var outboundProxyClients = outboundProxyClientPool{
	clients: make(map[outboundProxyKey]cachedOutboundProxyClient),
}

type socksBaseDialer struct {
	dialContext func(ctx context.Context, network, addr string) (net.Conn, error)
}

func (d socksBaseDialer) Dial(network, addr string) (net.Conn, error) {
	return d.dialContext(context.Background(), network, addr)
}

func (d socksBaseDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	return d.dialContext(ctx, network, addr)
}

func parseMirrorProxy(proxyConfig *config.MirrorProxy) (*url.URL, error) {
	if proxyConfig == nil || strings.TrimSpace(proxyConfig.URL) == "" {
		return nil, nil
	}
	if len(proxyConfig.URL) > 2048 || len(proxyConfig.Username) > 256 || len(proxyConfig.Password) > 1024 {
		return nil, errors.New("mirror proxy configuration is too long")
	}

	proxyURL, err := url.Parse(strings.TrimSpace(proxyConfig.URL))
	if err != nil || proxyURL.Hostname() == "" {
		return nil, errors.New("mirror proxy URL is invalid")
	}
	if proxyURL.User != nil {
		return nil, errors.New("mirror proxy credentials must use the username and password fields")
	}
	if proxyURL.Path != "" || proxyURL.RawQuery != "" || proxyURL.Fragment != "" {
		return nil, errors.New("mirror proxy URL must not contain a path, query, or fragment")
	}

	proxyURL.Scheme = strings.ToLower(proxyURL.Scheme)
	switch proxyURL.Scheme {
	case "http", "https":
	case "socks5":
		if proxyURL.Port() == "" {
			return nil, errors.New("SOCKS5 mirror proxy URL must include a port")
		}
	default:
		return nil, errors.New("mirror proxy URL must use http, https, or socks5")
	}
	return proxyURL, nil
}

// ValidateMirrorProxy validates a per-mirror proxy without opening a connection.
func ValidateMirrorProxy(proxyConfig *config.MirrorProxy) error {
	_, err := parseMirrorProxy(proxyConfig)
	return err
}

func newMirrorProxyClient(proxyConfig *config.MirrorProxy) (*http.Client, error) {
	proxyURL, err := parseMirrorProxy(proxyConfig)
	if err != nil {
		return nil, err
	}
	if proxyURL == nil {
		return httpClient, nil
	}

	key := outboundProxyKey{
		url:      proxyURL.String(),
		username: proxyConfig.Username,
		password: proxyConfig.Password,
	}
	return outboundProxyClients.getOrCreate(key, func() (*http.Client, error) {
		transport := utils.DefaultTransport.Clone()
		switch proxyURL.Scheme {
		case "http", "https":
			if proxyConfig.Username != "" || proxyConfig.Password != "" {
				proxyURL.User = url.UserPassword(proxyConfig.Username, proxyConfig.Password)
			}
			transport.Proxy = securenet.WrapProxyFunc(http.ProxyURL(proxyURL))
			transport.DialContext = securenet.DialContext(10*time.Second, 30*time.Second)
		case "socks5":
			var auth *xproxy.Auth
			if proxyConfig.Username != "" || proxyConfig.Password != "" {
				auth = &xproxy.Auth{User: proxyConfig.Username, Password: proxyConfig.Password}
			}
			dialer, err := xproxy.SOCKS5("tcp", proxyURL.Host, auth, socksBaseDialer{
				dialContext: securenet.DialContext(10*time.Second, 30*time.Second),
			})
			if err != nil {
				return nil, fmt.Errorf("create SOCKS5 mirror proxy: %w", err)
			}
			contextDialer, ok := dialer.(xproxy.ContextDialer)
			if !ok {
				return nil, errors.New("SOCKS5 mirror proxy does not support cancellation")
			}
			transport.Proxy = nil
			transport.DialContext = securenet.WrapProxyDialContext(contextDialer.DialContext)
		}
		securenet.HardenTransport(transport)
		return &http.Client{Transport: transport, CheckRedirect: checkMirrorRedirect}, nil
	})
}

func newOutboundProxyClient(proxyConfig *config.OutboundProxy) (*http.Client, error) {
	if proxyConfig == nil {
		return httpClient, nil
	}
	transport := utils.DefaultTransport.Clone()
	if err := outboundproxy.ConfigureTransport(transport, proxyConfig); err != nil {
		return nil, err
	}
	securenet.HardenTransport(transport)
	return &http.Client{Transport: transport, CheckRedirect: checkMirrorRedirect}, nil
}

// ClientForMirror resolves the mirror selector and returns a shared direct
// client or a bounded cached client for the selected named global proxy.
func ClientForMirror(mirror *config.Mirror, proxyConfig config.ProxyConfig) (*http.Client, error) {
	return clientForMirror(mirror, proxyConfig)
}

func clientForMirror(mirror *config.Mirror, proxyConfig config.ProxyConfig) (*http.Client, error) {
	selection := ""
	if mirror != nil {
		selection = mirror.ProxyMode
	}
	selected, err := outboundproxy.ResolveMirrorSelection(selection, proxyConfig)
	if err != nil {
		return nil, err
	}
	if selected == nil {
		return httpClient, nil
	}

	key := outboundProxyKey{
		url:      strings.TrimSpace(selected.URL),
		username: selected.Username,
		password: selected.Password,
	}
	return outboundProxyClients.getOrCreate(key, func() (*http.Client, error) {
		return newOutboundProxyClient(selected)
	})
}

func (p *outboundProxyClientPool) getOrCreate(key outboundProxyKey, build func() (*http.Client, error)) (*http.Client, error) {
	p.Lock()
	defer p.Unlock()
	p.tick++
	if cached, ok := p.clients[key]; ok {
		cached.lastUsed = p.tick
		p.clients[key] = cached
		return cached.client, nil
	}

	client, err := build()
	if err != nil {
		return nil, err
	}
	if len(p.clients) >= maxOutboundProxyClients {
		var oldestKey outboundProxyKey
		var oldest cachedOutboundProxyClient
		first := true
		for candidateKey, candidate := range p.clients {
			if first || candidate.lastUsed < oldest.lastUsed {
				oldestKey = candidateKey
				oldest = candidate
				first = false
			}
		}
		delete(p.clients, oldestKey)
	}
	p.clients[key] = cachedOutboundProxyClient{client: client, lastUsed: p.tick}
	return client, nil
}
