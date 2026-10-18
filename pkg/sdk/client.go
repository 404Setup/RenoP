/*
 *    Copyright 2026 404Setup
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

// Package rpsdk provides a type-safe client SDK for interacting with RenoP package repository instances.
package rpsdk

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/404Setup/RenoP/pkg/pb"
)

const (
	// ProtobufContentType is the binary protobuf media type accepted by RenoP APIs.
	ProtobufContentType = "application/x-protobuf"
	defaultTimeout      = 30 * time.Second
)

var (
	sdkDefaultClients sync.Map // map[time.Duration]*http.Client
)

func cachedSDKHTTPClient(timeout time.Duration) *http.Client {
	if cached, ok := sdkDefaultClients.Load(timeout); ok {
		return cached.(*http.Client)
	}
	client := &http.Client{
		Timeout: timeout,
	}
	actual, _ := sdkDefaultClients.LoadOrStore(timeout, client)
	return actual.(*http.Client)
}

// Client is a RenoP API client communicating over binary protobuf.
type Client struct {
	baseURL              *url.URL
	httpClient           *http.Client
	customHTTPClient     bool
	token                string
	sessionID            string
	securityVerification string
	headers              http.Header
}

// Option configures a Client instance.
type Option func(*Client)

// WithToken sets an API Bearer token for authentication.
func WithToken(token string) Option {
	return func(c *Client) {
		c.token = strings.TrimSpace(token)
	}
}

// WithSession sets a session cookie/header for session-bound authentication.
func WithSession(sessionID string) Option {
	return func(c *Client) {
		c.sessionID = strings.TrimSpace(sessionID)
	}
}

// WithSecurityVerification sets the X-Renop-Security-Verification proof token.
func WithSecurityVerification(verificationID string) Option {
	return func(c *Client) {
		c.securityVerification = strings.TrimSpace(verificationID)
	}
}

// WithHTTPClient overrides the default HTTP client.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
			c.customHTTPClient = true
		}
	}
}

// WithTimeout sets a timeout for client requests.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if !c.customHTTPClient {
			c.httpClient = cachedSDKHTTPClient(d)
		} else if c.httpClient != nil {
			c.httpClient.Timeout = d
		}
	}
}

// WithHeader adds a custom default header to every outgoing request.
func WithHeader(key, value string) Option {
	return func(c *Client) {
		c.headers.Set(key, value)
	}
}

// NewClient creates a new RenoP client targeting baseURL.
func NewClient(rawURL string, opts ...Option) (*Client, error) {
	if rawURL == "" {
		return nil, errors.New("baseURL must not be empty")
	}
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme)
	}

	c := &Client{
		baseURL:    parsedURL,
		httpClient: cachedSDKHTTPClient(defaultTimeout),
		headers:    make(http.Header),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c, nil
}

// SetToken updates the client's Bearer token.
func (c *Client) SetToken(token string) {
	c.token = strings.TrimSpace(token)
}

// SetSession updates the client's session ID.
func (c *Client) SetSession(sessionID string) {
	c.sessionID = strings.TrimSpace(sessionID)
}

// SetSecurityVerification updates the verification proof header for subsequent requests.
func (c *Client) SetSecurityVerification(verificationID string) {
	c.securityVerification = strings.TrimSpace(verificationID)
}

// ClearSecurityVerification removes any configured security verification proof.
func (c *Client) ClearSecurityVerification() {
	c.securityVerification = ""
}

// DoProto executes a binary protobuf request and unmarshals the response into resp.
func (c *Client) DoProto(ctx context.Context, method, reqPath string, req proto.Message, resp proto.Message) error {
	relPath, err := url.Parse(strings.TrimPrefix(reqPath, "/"))
	if err != nil {
		return fmt.Errorf("invalid request path: %w", err)
	}

	targetURL := c.baseURL.ResolveReference(relPath)

	var bodyReader io.Reader
	if req != nil {
		data, err := proto.Marshal(req)
		if err != nil {
			return fmt.Errorf("failed to marshal protobuf request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, targetURL.String(), bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create http request: %w", err)
	}

	httpReq.Header.Set("Accept", ProtobufContentType)
	if req != nil {
		httpReq.Header.Set("Content-Type", ProtobufContentType)
	}

	if c.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.token)
	} else if c.sessionID != "" {
		httpReq.Header.Set("Authorization", "Session "+c.sessionID)
		httpReq.AddCookie(&http.Cookie{Name: "renop_session", Value: c.sessionID})
	}

	if c.securityVerification != "" {
		httpReq.Header.Set("X-Renop-Security-Verification", c.securityVerification)
	}

	for k, vv := range c.headers {
		for _, v := range vv {
			httpReq.Header.Add(k, v)
		}
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode >= 400 {
		return c.handleErrorResponse(httpResp)
	}

	if resp != nil {
		respBody, err := io.ReadAll(io.LimitReader(httpResp.Body, 10<<20))
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		if err := proto.Unmarshal(respBody, resp); err != nil {
			return fmt.Errorf("failed to unmarshal protobuf response: %w", err)
		}
	}

	return nil
}

func (c *Client) handleErrorResponse(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	errorCode := resp.Header.Get("X-Renop-Error-Code")

	if errorCode == "MFA_REQUIRED" {
		var mfaResp pb.MFAChallengeResponse
		if err := proto.Unmarshal(body, &mfaResp); err == nil {
			return &MFARequiredError{
				StatusCode: resp.StatusCode,
				Challenge:  &mfaResp,
			}
		}
		return &MFARequiredError{
			StatusCode: resp.StatusCode,
			Challenge:  nil,
		}
	}

	if errorCode == "SECURITY_VERIFICATION_REQUIRED" {
		return &SecurityVerificationRequiredError{
			StatusCode: resp.StatusCode,
			Message:    "security verification is required for this action",
		}
	}

	// Try unmarshaling as ErrorMessage protobuf
	var errMsg pb.ErrorMessage
	if err := proto.Unmarshal(body, &errMsg); err == nil && errMsg.Error != "" {
		return &APIError{
			StatusCode: resp.StatusCode,
			Code:       errorCode,
			Message:    errMsg.Error,
		}
	}

	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Code:       errorCode,
		Message:    msg,
	}
}
