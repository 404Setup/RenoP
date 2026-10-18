/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package ipquery

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"renop/internal/pbconv"
	"renop/pkg/cache/ttl"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/goccy/go-json"
	"github.com/oschwald/maxminddb-golang"

	"renop/internal/config"
	"renop/internal/configstore"
	"renop/internal/core"
	"renop/internal/security"
	"renop/internal/utils"
	"renop/pkg/locale"

	"github.com/404Setup/RenoP/pkg/pb"
)

type Service struct {
	state      *core.AppState
	mu         sync.RWMutex
	mmdbReader *maxminddb.Reader
	httpClient *http.Client
	apiCache   *ttl.TTLCache[string, *pb.IPQueryResponse]
}

type mmdbCityRecord struct {
	City struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"city"`
	Country struct {
		IsoCode string            `maxminddb:"iso_code"`
		Names   map[string]string `maxminddb:"names"`
	} `maxminddb:"country"`
	Subdivisions []struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
	Location struct {
		Latitude  *float64 `maxminddb:"latitude"`
		Longitude *float64 `maxminddb:"longitude"`
	} `maxminddb:"location"`
	ASN    uint32 `maxminddb:"autonomous_system_number"`
	Traits struct {
		ASN          uint32 `maxminddb:"autonomous_system_number"`
		ISP          string `maxminddb:"isp"`
		Organization string `maxminddb:"organization"`
		Proxy        bool   `maxminddb:"is_anonymous_proxy"`
		VPN          bool   `maxminddb:"is_anonymous_vpn"`
		Abuse        bool   `maxminddb:"is_abuser"`
		Hosting      bool   `maxminddb:"is_hosting_provider"`
	} `maxminddb:"traits"`
	Proxy   bool `maxminddb:"is_anonymous_proxy"`
	VPN     bool `maxminddb:"is_anonymous_vpn"`
	Abuse   bool `maxminddb:"is_abuser"`
	Hosting bool `maxminddb:"is_hosting_provider"`
}

func NewService(state *core.AppState) (*Service, error) {
	s := &Service{
		state:      state,
		apiCache:   ttl.NewTTLCacheWithCapacity[string, *pb.IPQueryResponse](time.Second, 1024),
		httpClient: utils.OutboundClient(10 * time.Second),
	}

	if state != nil && state.Inner != nil && state.Inner.Config != nil {
		cfg := state.Inner.Config.Load()
		if cfg != nil && cfg.IPDatabase.MMDBPath != "" {
			_ = s.loadMMDBFile(cfg.IPDatabase.MMDBPath)
		}
	}

	return s, nil
}

func (s *Service) loadMMDBFile(path string) error {
	reader, err := maxminddb.Open(path)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.mmdbReader != nil {
		_ = s.mmdbReader.Close()
	}
	s.mmdbReader = reader
	s.mu.Unlock()
	return nil
}

func (s *Service) IsMMDBLoaded() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mmdbReader != nil
}

func (s *Service) QueryIP(ctx context.Context, ipStr string) (*pb.IPQueryResponse, error) {
	return s.QueryIPLanguage(ctx, ipStr, locale.Default)
}

func (s *Service) QueryIPLanguage(ctx context.Context, ipStr, language string) (*pb.IPQueryResponse, error) {
	ipStr = strings.TrimSpace(ipStr)
	parsedIP := net.ParseIP(ipStr)
	if parsedIP == nil {
		return nil, fmt.Errorf("invalid IP address: %s", ipStr)
	}
	ipStr = parsedIP.String()

	if parsedIP.IsPrivate() || parsedIP.IsLoopback() || parsedIP.IsLinkLocalUnicast() || parsedIP.IsLinkLocalMulticast() || parsedIP.IsUnspecified() {
		return &pb.IPQueryResponse{
			Ip:          ipStr,
			CountryCode: "LAN",
			Source:      "private",
		}, nil
	}

	cfg := s.getConfig()
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))

	switch mode {
	case "mmdb":
		return s.queryMMDB(parsedIP, ipStr, language)
	case "api":
		return s.queryAPI(ctx, cfg, ipStr, language)
	default:
		return &pb.IPQueryResponse{
			Ip:     ipStr,
			Source: "disabled",
		}, nil
	}
}

func (s *Service) queryMMDB(ip net.IP, ipStr, language string) (*pb.IPQueryResponse, error) {
	s.mu.RLock()
	reader := s.mmdbReader
	defer s.mu.RUnlock()

	if reader == nil {
		return nil, errors.New("MMDB reader is not loaded; please upload an mmdb database")
	}

	var record mmdbCityRecord
	network, _, err := reader.LookupNetwork(ip, &record)
	if err != nil {
		return nil, fmt.Errorf("mmdb lookup failed: %w", err)
	}

	country := locale.LocalizedName(record.Country.Names, language)

	region := ""
	if len(record.Subdivisions) > 0 {
		region = locale.LocalizedName(record.Subdivisions[0].Names, language)
	}

	city := locale.LocalizedName(record.City.Names, language)

	isp := record.Traits.ISP
	if isp == "" {
		isp = record.Traits.Organization
	}

	result := &pb.IPQueryResponse{
		Ip:          ipStr,
		Country:     country,
		CountryCode: record.Country.IsoCode,
		Region:      region,
		City:        city,
		Isp:         isp,
		Source:      "mmdb",
		Vendor:      "maxmind",
		Proxy:       record.Proxy || record.VPN || record.Traits.Proxy || record.Traits.VPN,
		Abuse:       record.Abuse || record.Traits.Abuse,
		Hosting:     record.Hosting || record.Traits.Hosting,
		Asn:         max(record.ASN, record.Traits.ASN),
		Network: func() string {
			if network != nil {
				return network.String()
			}
			return ""
		}(),
	}
	if len(record.Subdivisions) > 1 {
		result.District = locale.LocalizedName(record.Subdivisions[len(record.Subdivisions)-1].Names, language)
	}
	if record.Location.Latitude != nil && record.Location.Longitude != nil && security.ValidCoordinates(*record.Location.Latitude, *record.Location.Longitude) {
		result.Latitude, result.Longitude, result.Coordinates = *record.Location.Latitude, *record.Location.Longitude, true
	}
	return result, nil
}

func (s *Service) queryAPI(ctx context.Context, cfg config.IPDatabaseConfig, ipStr, language string) (*pb.IPQueryResponse, error) {
	identity := sha256.Sum256([]byte(cfg.APIEndpoint + "\x00" + cfg.APIKey + "\x00" + cfg.Vendor))
	key := fmt.Sprintf("%x:%d:%s:%s", identity, cfg.CacheTTLSeconds, locale.Resolve(language), ipStr)
	result, err := s.apiCache.LoadCoalesced(key, func() (*pb.IPQueryResponse, error) {
		return s.queryAPIUncached(ctx, cfg, ipStr, language)
	})
	if err != nil {
		return nil, err
	}
	return proto.Clone(result).(*pb.IPQueryResponse), nil
}

func apiCacheVendor(cfg config.IPDatabaseConfig, language string) string {
	identity := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d", cfg.APIEndpoint, cfg.APIKey, strings.ToLower(strings.TrimSpace(cfg.Vendor)), locale.Resolve(language), cfg.CacheTTLSeconds)))
	return fmt.Sprintf("%x", identity)
}

func (s *Service) queryAPIUncached(ctx context.Context, cfg config.IPDatabaseConfig, ipStr, language string) (*pb.IPQueryResponse, error) {
	vendor := strings.ToLower(strings.TrimSpace(cfg.Vendor))
	if vendor == "" {
		vendor = "ip-api"
	}
	cacheVendor := apiCacheVendor(cfg, language)

	// 1. Check vendor-isolated database cache
	if s.state != nil {
		if db := s.state.GetDB(); db != nil {
			if rec, err := db.GetCachedIP(cacheVendor, ipStr); err == nil && rec != nil {
				now := time.Now().UnixMilli()
				if now <= rec.ExpiresAt {
					result := pbconv.FromIPCacheRecord(rec)
					result.Vendor = vendor
					return result, nil
				}
			}
		}
	}

	// 2. Query vendor HTTP API
	endpoint := cfg.APIEndpoint
	if endpoint == "" {
		if vendor == "ipinfo" {
			endpoint = "https://ipinfo.io/%s/json"
		} else {
			endpoint = "https://ip-api.com/json/%s"
		}
	}

	queryURL := endpoint
	if strings.Contains(endpoint, "%s") {
		queryURL = fmt.Sprintf(endpoint, ipStr)
	} else if strings.HasSuffix(endpoint, "/") {
		queryURL = endpoint + ipStr
	} else {
		queryURL = endpoint + "/" + ipStr
	}

	parsedURL, err := url.Parse(queryURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" || parsedURL.User != nil {
		return nil, errors.New("invalid API endpoint URL")
	}
	if vendor == "ip-api" {
		query := parsedURL.Query()
		if query.Get("fields") == "" {
			query.Set("fields", "status,message,country,countryCode,regionName,city,isp,proxy,hosting,query,as,lat,lon")
		}
		parsedURL.RawQuery = query.Encode()
		queryURL = parsedURL.String()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, queryURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "RenoP-IPQuery/1.0")
	if cfg.APIKey != "" {
		if vendor == "ipinfo" {
			req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		} else {
			req.Header.Set("X-API-Key", cfg.APIKey)
		}
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("remote IP API request failed: %w", err)
	}
	defer utils.DrainAndClose(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("remote IP API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(body) > 1<<20 {
		return nil, errors.New("IP information provider response is too large")
	}

	parsedResp, err := parseVendorResponseLanguage(vendor, ipStr, body, language)
	if err != nil {
		return nil, err
	}

	// 3. Save into vendor-isolated database cache
	ttl := cfg.CacheTTLSeconds
	if ttl <= 0 {
		ttl = 86400
	}
	if s.state != nil {
		if db := s.state.GetDB(); db != nil {
			now := time.Now().UnixMilli()
			_ = db.SaveCachedIP(&core.IPCacheRecord{
				Security:    func() *security.Location { location := pbconv.LocationFromMessage(parsedResp); return &location }(),
				Vendor:      cacheVendor,
				IP:          ipStr,
				Country:     parsedResp.Country,
				CountryCode: parsedResp.CountryCode,
				Region:      parsedResp.Region,
				City:        parsedResp.City,
				ISP:         parsedResp.Isp,
				Proxy:       parsedResp.Proxy, Abuse: parsedResp.Abuse, Hosting: parsedResp.Hosting, Network: parsedResp.Network,
				CreatedAt: now,
				ExpiresAt: now + ttl*1000,
			})
		}
	}

	return parsedResp, nil
}

func parseVendorResponse(vendor, ipStr string, data []byte) (*pb.IPQueryResponse, error) {
	return parseVendorResponseLanguage(vendor, ipStr, data, locale.Default)
}

func parseVendorResponseLanguage(vendor, ipStr string, data []byte, language string) (*pb.IPQueryResponse, error) {
	var raw map[string]any
	if err := json.UnmarshalOf(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse IP API response: %w", err)
	}

	getString := func(keys ...string) string {
		for _, key := range keys {
			if value, ok := raw[key].(string); ok && value != "" {
				return value
			}
			if values, ok := raw[key].(map[string]any); ok {
				if names, ok := values["names"].(map[string]any); ok {
					values = names
				}
				names := make(map[string]string, len(values))
				for code, value := range values {
					if name, ok := value.(string); ok {
						names[code] = name
					}
				}
				if name := locale.LocalizedName(names, language); name != "" {
					return name
				}
			}
		}
		return ""
	}

	country := getString("country", "country_name")
	countryCode := getString("countryCode", "country_code", "country")
	if len(countryCode) > 2 && len(country) == 0 {
		country = countryCode
		countryCode = ""
	}
	region := getString("regionName", "region", "region_name")
	city := getString("city")
	isp := getString("isp", "org", "organization")
	risk, _ := raw["security"].(map[string]any)
	privacy, _ := raw["privacy"].(map[string]any)
	getBool := func(keys ...string) bool {
		for _, values := range []map[string]any{raw, risk, privacy} {
			for _, key := range keys {
				if value, ok := values[key].(bool); ok && value {
					return true
				}
			}
		}
		return false
	}
	network := getString("network", "cidr")
	if asn, ok := raw["asn"].(map[string]any); ok && network == "" {
		network, _ = asn["route"].(string)
	}
	if raw["status"] == "fail" {
		return nil, errors.New("IP information provider lookup failed")
	}

	result := &pb.IPQueryResponse{
		Ip:          ipStr,
		Country:     country,
		CountryCode: countryCode,
		Region:      region,
		City:        city,
		District:    getString("district", "district_name"),
		Isp:         isp,
		Source:      "api",
		Vendor:      vendor,
		Proxy:       getBool("proxy", "vpn", "is_proxy", "is_vpn", "tor"),
		Abuse:       getBool("abuse", "is_abuser", "is_abuse", "is_attacker", "honeypot", "is_honeypot", "malware", "is_malware", "phishing", "is_phishing"),
		Hosting:     getBool("hosting", "is_hosting", "is_datacenter"),
		Network:     network,
	}
	getNumber := func(keys ...string) (float64, bool) {
		for _, key := range keys {
			if value, ok := raw[key].(float64); ok {
				return value, true
			}
			if value, ok := raw[key].(string); ok {
				number, err := strconv.ParseFloat(value, 64)
				if err == nil {
					return number, true
				}
			}
		}
		return 0, false
	}
	latitude, hasLatitude := getNumber("lat", "latitude")
	longitude, hasLongitude := getNumber("lon", "longitude")
	if location := getString("loc"); location != "" && !hasLatitude && !hasLongitude {
		if first, last, ok := strings.Cut(location, ","); ok {
			var firstErr, lastErr error
			latitude, firstErr = strconv.ParseFloat(strings.TrimSpace(first), 64)
			longitude, lastErr = strconv.ParseFloat(strings.TrimSpace(last), 64)
			hasLatitude, hasLongitude = firstErr == nil, lastErr == nil
		}
	}
	if hasLatitude && hasLongitude && security.ValidCoordinates(latitude, longitude) {
		result.Latitude, result.Longitude, result.Coordinates = latitude, longitude, true
	}
	if number, ok := getNumber("asn"); ok && number > 0 && number <= float64(^uint32(0)) && number == float64(uint32(number)) {
		result.Asn = uint32(number)
	} else {
		value := getString("as", "asn", "org")
		if nested, ok := raw["asn"].(map[string]any); ok {
			if number, ok := nested["asn"].(float64); ok && number > 0 && number <= float64(^uint32(0)) && number == float64(uint32(number)) {
				result.Asn = uint32(number)
			}
			if text, ok := nested["asn"].(string); ok {
				value = text
			}
		}
		if fields := strings.Fields(value); len(fields) > 0 && strings.HasPrefix(strings.ToUpper(fields[0]), "AS") {
			if number, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(fields[0]), "AS"), 10, 32); err == nil {
				result.Asn = uint32(number)
			}
		}
	}
	return result, nil
}

func (s *Service) UploadMMDB(filename string, data []byte) error {
	if len(data) == 0 {
		return errors.New("uploaded MMDB file is empty")
	}

	// Validate MMDB structure
	testReader, err := maxminddb.FromBytes(data)
	if err != nil {
		return fmt.Errorf("invalid MMDB database format: %w", err)
	}
	_ = testReader.Close()

	storagePath := s.getStoragePath()
	targetDir := filepath.Join(storagePath, "ipdb")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory for mmdb: %w", err)
	}

	output, err := os.CreateTemp(targetDir, "database-*.mmdb")
	if err != nil {
		return fmt.Errorf("failed to create mmdb file: %w", err)
	}
	targetFile := output.Name()
	installed := false
	defer func() {
		_ = output.Close()
		if !installed {
			_ = os.Remove(targetFile)
		}
	}()
	if _, err := output.Write(data); err != nil {
		return fmt.Errorf("failed to write mmdb file: %w", err)
	}
	if err := output.Sync(); err != nil {
		return err
	}
	if err := output.Close(); err != nil {
		return err
	}

	// Open reader
	newReader, err := maxminddb.Open(targetFile)
	if err != nil {
		return fmt.Errorf("failed to open newly saved mmdb file: %w", err)
	}

	safeFilename := filepath.Base(strings.TrimSpace(filename))
	if safeFilename == "." || safeFilename == "/" || safeFilename == "\\" || safeFilename == "" {
		safeFilename = "database.mmdb"
	}

	// Update live config and persist
	s.mu.Lock()
	defer s.mu.Unlock()
	previous := s.getConfig().MMDBPath
	err = s.updateConfig(func(c *config.Config) {
		c.IPDatabase.Mode = "mmdb"
		c.IPDatabase.MMDBPath = targetFile
		c.IPDatabase.MMDBFilename = safeFilename
		c.IPDatabase.MMDBFileSize = int64(len(data))
		c.IPDatabase.MMDBUploadedAt = time.Now().UnixMilli()
	})
	if err != nil {
		_ = newReader.Close()
		return err
	}
	if s.mmdbReader != nil {
		_ = s.mmdbReader.Close()
	}
	s.mmdbReader = newReader
	installed = true
	if filepath.Dir(previous) == targetDir && strings.HasPrefix(filepath.Base(previous), "database-") {
		_ = os.Remove(previous)
	}
	return nil
}

func (s *Service) UpdateSettings(update *pb.IPDatabaseConfig) error {
	if update == nil {
		return errors.New("empty settings update")
	}
	mode := strings.ToLower(strings.TrimSpace(update.Mode))
	if mode == "" {
		mode = s.getConfig().Mode
	}
	if mode != "disabled" && mode != "mmdb" && mode != "api" {
		return errors.New("invalid IP service mode")
	}
	if update.CacheTtlSeconds < 0 || update.CacheTtlSeconds > 31536000 {
		return errors.New("invalid IP cache lifetime")
	}

	if update.ApiEndpoint != "" {
		trimmed := strings.TrimSpace(update.ApiEndpoint)
		testURL := strings.ReplaceAll(trimmed, "%s", "0.0.0.0")
		u, err := url.Parse(testURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("API endpoint must be a valid http or https URL")
		}
	}

	return s.updateConfig(func(c *config.Config) {
		if update.Mode != "" {
			c.IPDatabase.Mode = strings.ToLower(strings.TrimSpace(update.Mode))
		}
		if mode == "disabled" {
			c.TrafficLimit.Enhanced.Enabled = false
		}
		if update.Vendor != "" {
			c.IPDatabase.Vendor = strings.ToLower(strings.TrimSpace(update.Vendor))
		}
		if update.ApiEndpoint != "" {
			c.IPDatabase.APIEndpoint = strings.TrimSpace(update.ApiEndpoint)
		}
		if update.ApiKey != "" {
			c.IPDatabase.APIKey = strings.TrimSpace(update.ApiKey)
		}
		if update.ClearApiKey {
			c.IPDatabase.APIKey = ""
		}
		if update.CacheTtlSeconds > 0 {
			c.IPDatabase.CacheTTLSeconds = update.CacheTtlSeconds
		}
	})
}

func (s *Service) GetConfigPb() *pb.IPDatabaseConfig {
	cfg := s.getConfig()
	return &pb.IPDatabaseConfig{
		Mode:             cfg.Mode,
		Vendor:           cfg.Vendor,
		ApiEndpoint:      cfg.APIEndpoint,
		ApiKeyConfigured: cfg.APIKey != "",
		CacheTtlSeconds:  cfg.CacheTTLSeconds,
		MmdbLoaded:       s.IsMMDBLoaded(),
		MmdbFilename:     cfg.MMDBFilename,
		MmdbFileSize:     cfg.MMDBFileSize,
		MmdbUploadedAt:   cfg.MMDBUploadedAt,
	}
}

func (s *Service) getConfig() config.IPDatabaseConfig {
	if s.state != nil && s.state.Inner != nil && s.state.Inner.Config != nil {
		if c := s.state.Inner.Config.Load(); c != nil {
			return c.IPDatabase
		}
	}
	return config.DefaultIPDatabaseConfig()
}

func (s *Service) getStoragePath() string {
	if s.state != nil && s.state.Inner != nil && s.state.Inner.Config != nil {
		if c := s.state.Inner.Config.Load(); c != nil && c.StoragePath != "" {
			return c.StoragePath
		}
	}
	return "storage"
}

func (s *Service) updateConfig(mutate func(c *config.Config)) error {
	if s.state != nil && s.state.IsDemo() {
		return core.ErrDatabaseUnavailable
	}
	if s.state == nil || s.state.Inner == nil || s.state.Inner.Config == nil {
		return errors.New("app state not initialized")
	}

	path := configstore.Path()
	s.state.Inner.ConfigWriteLock.Lock()
	defer s.state.Inner.ConfigWriteLock.Unlock()
	current := s.state.Inner.Config.Load()
	next := current.DeepCopy()
	mutate(next)

	if err := configstore.Save(path, next); err != nil {
		return err
	}
	s.state.Inner.Config.Store(next)
	return nil
}
