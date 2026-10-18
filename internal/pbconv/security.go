/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package pbconv

import (
	"renop/internal/core"
	"renop/internal/security"

	"github.com/404Setup/RenoP/pkg/pb"
)

func LocationFromMessage(value *pb.IPQueryResponse) security.Location {
	if value == nil {
		return security.Location{}
	}
	return security.Location{
		IP: value.Ip, Country: value.CountryCode, Region: value.Region, City: value.City,
		District: value.District, ISP: value.Isp, ASN: value.Asn, Latitude: value.Latitude,
		Longitude: value.Longitude, Coordinates: value.Coordinates, Proxy: value.Proxy,
		Abuse: value.Abuse, Hosting: value.Hosting,
	}
}

func LocationMessage(value security.Location) *pb.IPQueryResponse {
	return &pb.IPQueryResponse{
		Ip: value.IP, CountryCode: value.Country, Region: value.Region, City: value.City,
		District: value.District, Isp: value.ISP, Asn: value.ASN, Latitude: value.Latitude,
		Longitude: value.Longitude, Coordinates: value.Coordinates, Proxy: value.Proxy,
		Abuse: value.Abuse, Hosting: value.Hosting,
	}
}

func IPPolicyMessage(value *security.IPPolicy) *pb.APITokenIPPolicy {
	response := &pb.APITokenIPPolicy{}
	if value == nil {
		return response
	}
	response.Enabled, response.CommonNearby = value.Enabled, value.CommonNearby
	response.Rules = make([]*pb.IPPolicyRule, len(value.Rules))
	for i, rule := range value.Rules {
		response.Rules[i] = &pb.IPPolicyRule{
			Kind: rule.Kind, Value: rule.Value, Latitude: rule.Latitude,
			Longitude: rule.Longitude, RadiusKm: rule.RadiusKM,
		}
	}
	return response
}

func IPPolicyFromMessage(value *pb.APITokenIPPolicy) *security.IPPolicy {
	if value == nil {
		return nil
	}
	rules := value.GetRules()
	policy := &security.IPPolicy{
		Enabled: value.GetEnabled(), CommonNearby: value.GetCommonNearby(),
		Rules: make([]security.Rule, len(rules)),
	}
	for i, rule := range rules {
		policy.Rules[i] = security.Rule{
			Kind: rule.GetKind(), Value: rule.GetValue(), Latitude: rule.GetLatitude(),
			Longitude: rule.GetLongitude(), RadiusKM: rule.GetRadiusKm(),
		}
	}
	return policy
}

// AccountSecurityMessage converts core.AccountSecurity into protobuf AccountSecurityResponse.
func AccountSecurityMessage(security *core.AccountSecurity) *pb.AccountSecurityResponse {
	if security == nil {
		return &pb.AccountSecurityResponse{}
	}
	res := &pb.AccountSecurityResponse{
		Email:                     security.Email,
		EmailAliases:              security.EmailAliases,
		SecurityHoldUntil:         security.SecurityHoldUntil,
		RecoveryGeneratedAt:       security.RecoveryGeneratedAt,
		RecoveryCodeCount:         int32(security.RecoveryCodeCount),
		RecoveryCodesRemaining:    int32(security.RecoveryCodesRemaining),
		FidoDeviceCount:           int32(security.FidoDeviceCount),
		OauthIdentityCount:        int32(security.OAuthIdentityCount),
		TotpEnabled:               security.TOTPEnabled,
		PasskeySecondFactor:       security.PasskeySecondFactor,
		EmailVerificationRequired: security.EmailVerificationRequired,
		PasswordLoginEnabled:      security.PasswordLoginEnabled,
		PasswordConfigured:        security.PasswordConfigured,
		GithubLinked:              security.GitHubLinked,
		CanDisablePasswordLogin:   security.CanDisablePasswordLogin,
	}
	if len(security.PreviousPrimaryEmails) > 0 {
		res.PreviousPrimaryEmails = make([]*pb.PreviousPrimaryEmail, len(security.PreviousPrimaryEmails))
		for i, p := range security.PreviousPrimaryEmails {
			res.PreviousPrimaryEmails[i] = &pb.PreviousPrimaryEmail{
				Email:     p.Email,
				ExpiresAt: p.ExpiresAt,
			}
		}
	}
	return res
}
