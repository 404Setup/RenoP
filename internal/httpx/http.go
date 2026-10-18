/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package httpx

import (
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/MoeForge/moego/base64"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/security"
	"renop/internal/utils"
)

// HasUploadBody returns true if the request contains or declares an upload payload.
func HasUploadBody(c fiber.Ctx) bool {
	if c == nil {
		return false
	}
	method := c.Method()
	if method != fiber.MethodPost && method != fiber.MethodPut && method != fiber.MethodPatch {
		return false
	}
	if c.Request().Header.ContentLength() > 0 {
		return true
	}
	if c.Request().Header.IsHTTP11() && len(c.Request().Header.Peek("Transfer-Encoding")) > 0 {
		return true
	}
	contentType := string(c.Request().Header.ContentType())
	return strings.HasPrefix(contentType, "multipart/form-data") ||
		strings.HasPrefix(contentType, "application/octet-stream")
}

// RejectUploadEarly aborts an unauthorized or forbidden request that carries an upload body,
// resetting the request body and closing the connection to prevent large files from being
// read or buffered into memory.
func RejectUploadEarly(c fiber.Ctx) {
	if c == nil {
		return
	}
	if reqCtx := c.RequestCtx(); reqCtx != nil {
		reqCtx.SetConnectionClose()
	}
	c.Set(fiber.HeaderConnection, "close")
	if stream := c.Request().BodyStream(); stream != nil {
		if closer, ok := stream.(io.Closer); ok {
			_ = closer.Close()
		}
	}
	c.Request().ResetBody()
	c.Request().SetBodyStream(http.NoBody, 0)
}

const MaxJSONBodySize int64 = 1 << 20

// ReadRequestBodyLimited returns a bounded request body and preserves streamed
// bytes for any later decoder fallback on the same request.
func ReadRequestBodyLimited(c fiber.Ctx, maxSize int64) ([]byte, error) {
	if maxSize <= 0 {
		return nil, fiber.ErrRequestEntityTooLarge
	}
	req := c.Request()
	if contentLength := req.Header.ContentLength(); int64(contentLength) > maxSize {
		return nil, fiber.ErrRequestEntityTooLarge
	}
	if stream := req.BodyStream(); stream != nil {
		body, err := utils.ReadAllLimited(stream, maxSize)
		if errors.Is(err, utils.ErrResponseTooLarge) {
			return nil, fiber.ErrRequestEntityTooLarge
		}
		if err != nil {
			return nil, err
		}
		req.SetBodyRaw(body)
		return body, nil
	}
	body := req.Body()
	if int64(len(body)) > maxSize {
		return nil, fiber.ErrRequestEntityTooLarge
	}
	return body, nil
}

// ReadJSONLimited decodes a JSON request without allowing an unknown-length
// stream to grow beyond the endpoint's control-plane body budget.
func ReadJSONLimited[T any](c fiber.Ctx, dst *T, maxSize int64) error {
	body, err := ReadRequestBodyLimited(c, maxSize)
	if err != nil {
		return err
	}
	return json.UnmarshalOf(body, dst)
}

func ParseRange(rangeStr string, fileSize uint64) (uint64, uint64, bool) {
	rangeStr = strings.TrimSpace(rangeStr)
	if !strings.HasPrefix(rangeStr, "bytes=") {
		return 0, 0, false
	}

	ranges := rangeStr[6:]
	before, after, ok := strings.Cut(ranges, "-")
	if !ok {
		return 0, 0, false
	}

	startStr := strings.TrimSpace(before)
	endStr := strings.TrimSpace(after)

	if startStr == "" {
		suffixLen, err := strconv.ParseUint(endStr, 10, 64)
		if err != nil || suffixLen == 0 || fileSize == 0 {
			return 0, 0, false
		}
		start := uint64(0)
		if fileSize > suffixLen {
			start = fileSize - suffixLen
		}
		return start, fileSize - 1, true
	}
	start, err := strconv.ParseUint(startStr, 10, 64)
	if err != nil || start >= fileSize {
		return 0, 0, false
	}

	if endStr == "" {
		if fileSize == 0 {
			return start, 0, true
		}
		return start, fileSize - 1, true
	}
	end, err := strconv.ParseUint(endStr, 10, 64)
	if err != nil {
		return 0, 0, false
	}
	if end >= start {
		if end > fileSize-1 && fileSize > 0 {
			end = fileSize - 1
		} else if fileSize == 0 {
			end = 0
		}
		return start, end, true
	}

	return 0, 0, false
}

// defaultCDNHeaders defines mainstream CDN real client IP request headers checked in priority order.
var defaultCDNHeaders = []string{
	"CF-Connecting-IP",
	"True-Client-IP",
	"X-Real-IP",
	"X-Forwarded-For",
	"Fastly-Client-IP",
	"CloudFront-Viewer-Address",
	"X-Client-IP",
	"X-Cluster-Client-IP",
}

// cdnHeadersToCheck orders headers: custom configured headers first, then built-in mainstream headers.
func cdnHeadersToCheck(serverConfig *config.ServerConfig) []string {
	seen := make(map[string]bool, len(defaultCDNHeaders)+4)
	list := make([]string, 0, len(defaultCDNHeaders)+4)

	if serverConfig != nil && strings.TrimSpace(serverConfig.CdnIPHeader) != "" {
		for custom := range strings.SplitSeq(serverConfig.CdnIPHeader, ",") {
			custom = strings.TrimSpace(custom)
			if custom != "" && !seen[strings.ToLower(custom)] {
				seen[strings.ToLower(custom)] = true
				list = append(list, custom)
			}
		}
	}

	for _, hdr := range defaultCDNHeaders {
		if !seen[strings.ToLower(hdr)] {
			seen[strings.ToLower(hdr)] = true
			list = append(list, hdr)
		}
	}
	return list
}

// ExtractIP returns the client IP for rate limiting and sessions.
// Automatically checks multiple mainstream CDN headers, honors custom user-defined headers first,
// and skips intermediate CDN edge node IPs to identify the true client.
func ExtractIP(c fiber.Ctx, serverConfig *config.ServerConfig) string {
	rawIP := peerIP(c)
	if serverConfig == nil {
		return rawIP
	}

	// Only trust forwarding headers if the socket peer is a configured trusted proxy or a recognized CDN edge node
	if !serverConfig.IsTrustedProxy(rawIP) && !security.IsCDNIP(rawIP) {
		return rawIP
	}

	headers := cdnHeadersToCheck(serverConfig)
	for _, headerName := range headers {
		val := strings.TrimSpace(c.Get(headerName))
		if val == "" {
			continue
		}

		// CloudFront-Viewer-Address is typically "IP:port"
		parts := strings.Split(val, ",")
		// Walk right-to-left: for X-Forwarded-For the rightmost entry is the nearest hop.
		// Skip IPs that are themselves trusted proxies or CDN edge nodes.
		for _, part := range slices.Backward(parts) {
			candidate := normalizeForwardedIP(part)
			if candidate == "" || net.ParseIP(candidate) == nil {
				continue
			}
			if serverConfig.IsTrustedProxy(candidate) || security.IsCDNIP(candidate) {
				continue
			}
			return candidate
		}

		// If all hops were trusted proxies or CDN edge nodes, pick the leftmost
		// valid entry (preferring non-CDN IP) rather than falling back to peer IP.
		var fallback string
		for _, part := range parts {
			candidate := normalizeForwardedIP(part)
			if candidate != "" && net.ParseIP(candidate) != nil {
				if !security.IsCDNIP(candidate) {
					return candidate
				}
				if fallback == "" {
					fallback = candidate
				}
			}
		}
		if fallback != "" {
			return fallback
		}
	}

	return rawIP
}

// peerIP is the TCP remote address (never derived from spoofable headers).
func peerIP(c fiber.Ctx) string {
	// With TrustProxy disabled (our default), c.IP() is fasthttp RemoteIP.
	return c.IP()
}

// normalizeForwardedIP trims space and optional surrounding quotes, and strips a
// trailing :port when present (some proxies append it).
func normalizeForwardedIP(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'`)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "[") {
		if end := strings.IndexByte(s, ']'); end != -1 {
			return s[1:end]
		}
		return ""
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		return host
	}
	return s
}

func DecodeB64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

// IsHTTPSRequest recognizes the HTTPS hints used when securing browser cookies.
func IsHTTPSRequest(c fiber.Ctx) bool {
	if c == nil {
		return false
	}
	if c.Secure() {
		return true
	}
	forwardedProto := strings.TrimSpace(c.Get("X-Forwarded-Proto"))
	if before, _, ok := strings.Cut(forwardedProto, ","); ok {
		forwardedProto = strings.TrimSpace(before)
	}
	if strings.EqualFold(forwardedProto, "https") {
		return true
	}
	forwardedScheme := strings.TrimSpace(c.Get("X-Forwarded-Scheme"))
	if before, _, ok := strings.Cut(forwardedScheme, ","); ok {
		forwardedScheme = strings.TrimSpace(before)
	}
	if strings.EqualFold(forwardedScheme, "https") {
		return true
	}
	return strings.Contains(c.Get("CF-Visitor"), `"scheme":"https"`)
}
