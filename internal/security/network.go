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
	"errors"
	"math"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

type Location struct {
	IP          string  `json:"ip"`
	Country     string  `json:"country,omitempty"`
	Region      string  `json:"region,omitempty"`
	City        string  `json:"city,omitempty"`
	District    string  `json:"district,omitempty"`
	ISP         string  `json:"isp,omitempty"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	ASN         uint32  `json:"asn,omitempty"`
	Coordinates bool    `json:"coordinates,omitempty"`
	Proxy       bool    `json:"proxy,omitempty"`
	Abuse       bool    `json:"abuse,omitempty"`
	Hosting     bool    `json:"hosting,omitempty"`
}

func (location Location) Unsafe() bool { return location.Proxy || location.Abuse || location.Hosting }

type Rule struct {
	Kind      string  `json:"kind"`
	Value     string  `json:"value"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	RadiusKM  float64 `json:"radius_km,omitempty"`
}

type IPPolicy struct {
	Enabled      bool   `json:"enabled"`
	CommonNearby bool   `json:"common_nearby"`
	Rules        []Rule `json:"rules,omitempty"`
}

func (policy *IPPolicy) Validate() error {
	if policy == nil {
		return nil
	}
	if len(policy.Rules) > 128 {
		return errors.New("IP policy exceeds 128 rules")
	}
	for index := range policy.Rules {
		rule := &policy.Rules[index]
		rule.Kind = strings.ToLower(strings.TrimSpace(rule.Kind))
		rule.Value = strings.TrimSpace(rule.Value)
		if len(rule.Value) > 256 {
			return errors.New("IP rule is too long")
		}
		switch rule.Kind {
		case "ip":
			address, err := netip.ParseAddr(rule.Value)
			if err != nil || address.Zone() != "" {
				return errors.New("invalid IP address")
			}
			rule.Value = address.Unmap().String()
		case "cidr":
			prefix, err := netip.ParsePrefix(rule.Value)
			if err != nil {
				return err
			}
			if prefix.Addr().Is4In6() {
				if prefix.Bits() < 96 {
					return errors.New("invalid mapped IPv4 prefix")
				}
				prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
			}
			rule.Value = prefix.Masked().String()
		case "range":
			start, end, valid := addressRange(rule.Value)
			if !valid || start.Compare(end) > 0 {
				return errors.New("invalid IP range")
			}
			rule.Value = start.String() + "-" + end.String()
		case "asn":
			value, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(rule.Value), "AS"), 10, 32)
			if err != nil || value == 0 {
				return errors.New("invalid ASN")
			}
			rule.Value = strconv.FormatUint(value, 10)
		case "country":
			if len(rule.Value) != 2 || strings.IndexFunc(strings.ToUpper(rule.Value), func(character rune) bool { return character < 'A' || character > 'Z' }) >= 0 {
				return errors.New("country requires ISO alpha-2 code")
			}
			rule.Value = strings.ToUpper(rule.Value)
		case "region", "city", "district":
			if rule.Value == "" || strings.ContainsAny(rule.Value, "\x00\r\n") {
				return errors.New("invalid location rule")
			}
		case "geo":
			if !ValidCoordinates(rule.Latitude, rule.Longitude) || math.IsNaN(rule.RadiusKM) || math.IsInf(rule.RadiusKM, 0) || rule.RadiusKM <= 0 || rule.RadiusKM > 20000 {
				return errors.New("invalid geofence")
			}
		default:
			return errors.New("unsupported IP rule kind")
		}
	}
	return nil
}

func addressRange(value string) (netip.Addr, netip.Addr, bool) {
	first, last, ok := strings.Cut(value, "-")
	start, firstErr := netip.ParseAddr(strings.TrimSpace(first))
	end, lastErr := netip.ParseAddr(strings.TrimSpace(last))
	start, end = start.Unmap(), end.Unmap()
	return start, end, ok && firstErr == nil && lastErr == nil && start.Zone() == "" && end.Zone() == "" && start.BitLen() == end.BitLen()
}

func ValidCoordinates(latitude, longitude float64) bool {
	return !math.IsNaN(latitude) && !math.IsNaN(longitude) && !math.IsInf(latitude, 0) && !math.IsInf(longitude, 0) && math.Abs(latitude) <= 90 && math.Abs(longitude) <= 180
}

func DistanceKM(firstLat, firstLon, lastLat, lastLon float64) float64 {
	latDelta := (lastLat - firstLat) * math.Pi / 180
	lonDelta := (lastLon - firstLon) * math.Pi / 180
	distance := math.Pow(math.Sin(latDelta/2), 2) + math.Cos(firstLat*math.Pi/180)*math.Cos(lastLat*math.Pi/180)*math.Pow(math.Sin(lonDelta/2), 2)
	return 6371 * 2 * math.Asin(math.Sqrt(min(1, max(0, distance))))
}

func Nearby(first, last Location, radius float64) bool {
	if first.IP == last.IP && first.IP != "" {
		return true
	}
	if first.Coordinates && last.Coordinates && ValidCoordinates(first.Latitude, first.Longitude) && ValidCoordinates(last.Latitude, last.Longitude) {
		return DistanceKM(first.Latitude, first.Longitude, last.Latitude, last.Longitude) <= radius
	}
	return first.Country != "" && strings.EqualFold(first.Country, last.Country) && first.Region != "" && strings.EqualFold(first.Region, last.Region) && first.City != "" && strings.EqualFold(first.City, last.City)
}

func SameProvider(first, last Location) bool {
	if first.ASN != 0 && last.ASN != 0 {
		return first.ASN == last.ASN
	}
	return first.ISP != "" && last.ISP != "" && strings.EqualFold(first.ISP, last.ISP)
}

func (policy *IPPolicy) Allows(location Location, common []Location) bool {
	if policy == nil || !policy.Enabled {
		return true
	}
	address, err := netip.ParseAddr(location.IP)
	if err != nil {
		return false
	}
	address = address.Unmap()
	for _, rule := range policy.Rules {
		switch rule.Kind {
		case "ip":
			allowed, err := netip.ParseAddr(rule.Value)
			if err == nil && address == allowed.Unmap() {
				return true
			}
		case "cidr":
			prefix, err := netip.ParsePrefix(rule.Value)
			if err == nil && prefix.Contains(address) {
				return true
			}
		case "range":
			start, end, valid := addressRange(rule.Value)
			if valid && start.BitLen() == address.BitLen() && start.Compare(address) <= 0 && end.Compare(address) >= 0 {
				return true
			}
		case "country":
			if location.Country != "" && strings.EqualFold(location.Country, rule.Value) {
				return true
			}
		case "region":
			if location.Region != "" && strings.EqualFold(location.Region, rule.Value) {
				return true
			}
		case "city":
			if location.City != "" && strings.EqualFold(location.City, rule.Value) {
				return true
			}
		case "district":
			if location.District != "" && strings.EqualFold(location.District, rule.Value) {
				return true
			}
		case "asn":
			if location.ASN != 0 && strconv.FormatUint(uint64(location.ASN), 10) == rule.Value {
				return true
			}
		case "geo":
			if location.Coordinates && ValidCoordinates(location.Latitude, location.Longitude) && DistanceKM(location.Latitude, location.Longitude, rule.Latitude, rule.Longitude) <= rule.RadiusKM {
				return true
			}
		}
	}
	if policy.CommonNearby && !location.Unsafe() {
		return slices.ContainsFunc(common, func(known Location) bool { return Nearby(known, location, 100) })
	}
	return false
}

func (policy *IPPolicy) NeedsLocation() bool {
	return policy != nil && (policy.CommonNearby || slices.ContainsFunc(policy.Rules, func(rule Rule) bool { return rule.Kind != "ip" && rule.Kind != "cidr" && rule.Kind != "range" }))
}
