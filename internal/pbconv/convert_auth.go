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
	"time"

	"renop/internal/core"
	"renop/internal/security"

	"github.com/404Setup/RenoP/pkg/pb"
)

const SessionStoreFormatVersion uint32 = 1

func FromStatusSnapshots(snapshots []core.StatusSnapshot) *pb.StatusSnapshotList {
	out := &pb.StatusSnapshotList{
		Snapshots: make([]*pb.StatusSnapshot, len(snapshots)),
	}
	for i := range snapshots {
		s := &snapshots[i]
		out.Snapshots[i] = &pb.StatusSnapshot{
			Timestamp:   s.Timestamp,
			UsedMemory:  s.UsedMemory,
			VssMemory:   s.VssMemory,
			UsedThreads: s.UsedThreads,
			OpenFiles:   s.OpenFiles,
		}
	}
	return out
}

func FromAccessTokenDto(t core.AccessTokenDto) *pb.AccessTokenDto {
	msg := &pb.AccessTokenDto{
		Identifier: &pb.AccessTokenIdentifier{
			Type:  string(t.Identifier.Type),
			Value: t.Identifier.Value,
		},
		Name:        t.Name,
		CreatedAt:   t.CreatedAt,
		Description: t.Description,
		Tokens:      append([]string(nil), t.Tokens...),
		Permissions: append([]string(nil), t.Permissions...),
		DeletedAt:   t.DeletedAt,
	}
	if t.ExpiresAt != nil {
		msg.ExpiresAt = t.ExpiresAt
	}
	if t.Ban != nil {
		msg.Ban = &pb.AccountBan{Reason: t.Ban.Reason, ReasonCode: t.Ban.ReasonCode, CreatedAt: t.Ban.CreatedAt}
		if t.Ban.ExpiresAt != nil {
			msg.Ban.ExpiresAt = t.Ban.ExpiresAt
		}
	}
	return msg
}

func FromSessionDetails(d core.SessionDetails) *pb.SessionDetails {
	perms := make([]*pb.AccessTokenPermission, len(d.Permissions))
	for i, p := range d.Permissions {
		perms[i] = &pb.AccessTokenPermission{
			Identifier: p.Identifier,
			Shortcut:   p.Shortcut,
		}
	}
	routes := make([]*pb.Route, len(d.Routes))
	for i, r := range d.Routes {
		routes[i] = &pb.Route{
			Path: r.Path,
			Permission: &pb.RoutePermission{
				Identifier: r.Permission.Identifier,
				Shortcut:   r.Permission.Shortcut,
			},
		}
	}
	return &pb.SessionDetails{
		AccessToken:  FromAccessTokenDto(d.AccessToken),
		Permissions:  perms,
		Routes:       routes,
		SessionToken: d.SessionToken,
		Profile:      FromUserProfile(d.Profile, true, time.Now().UnixMilli()),
		UserId:       d.UserID,
		Locale:       d.Locale,
		UnreadCount:  d.UnreadCount,
	}
}

func FromUserProfile(profile *core.UserProfile, own bool, now int64) *pb.UserProfileDto {
	if profile == nil {
		return nil
	}
	var providers []*pb.ProviderProfileLink
	if len(profile.Links.Providers) > 0 {
		providers = make([]*pb.ProviderProfileLink, len(profile.Links.Providers))
		for i, p := range profile.Links.Providers {
			providers[i] = &pb.ProviderProfileLink{Name: p.Name, Url: p.URL}
		}
	}
	var vis *pb.ProfileLinkVisibility
	if own && profile.Links.Visibility != nil {
		vis = &pb.ProfileLinkVisibility{
			Github: profile.Links.Visibility.GitHub,
			Gitlab: profile.Links.Visibility.GitLab,
		}
	}
	avatarURL := ""
	if profile.AvatarHash != "" {
		avatarURL = "/api/users/" + profile.Username + "/avatar?v=" + profile.AvatarHash
	}
	var changesRemaining int32
	var windowResetsAt int64
	if own {
		windowActive := profile.UsernameChangeWindowAt > 0 && now >= profile.UsernameChangeWindowAt &&
			now-profile.UsernameChangeWindowAt < core.UsernameChangeWindowMillis
		if windowActive {
			changesRemaining = int32(max(core.MaxUsernameChangesPerDay-profile.UsernameChangeCount, 0))
			windowResetsAt = profile.UsernameChangeWindowAt + core.UsernameChangeWindowMillis
		} else {
			changesRemaining = int32(core.MaxUsernameChangesPerDay)
		}
	}
	return &pb.UserProfileDto{
		Private:                      profile.Private,
		UserId:                       profile.UserID,
		Username:                     profile.Username,
		Nickname:                     profile.Nickname,
		CreatedAt:                    profile.CreatedAt,
		OwnProfile:                   own,
		UsernameChangesRemaining:     changesRemaining,
		UsernameChangeWindowResetsAt: windowResetsAt,
		MavenDomainCount:             int32(profile.MavenDomainCount),
		CargoPackageCount:            int32(profile.CargoPackageCount),
		DockerImageCount:             int32(profile.DockerImageCount),
		NpmPackageCount:              int32(profile.NPMPackageCount),
		Links: &pb.UserProfileLinks{
			Website:    profile.Links.Website,
			Github:     profile.Links.GitHub,
			Discord:    profile.Links.Discord,
			CustomName: profile.Links.CustomName,
			CustomUrl:  profile.Links.CustomURL,
			Providers:  providers,
			Visibility: vis,
		},
		AvatarUrl: avatarURL,
	}
}

func FromAccessTokenList(tokens []core.AccessTokenDto) *pb.AccessTokenList {
	out := &pb.AccessTokenList{
		Tokens: make([]*pb.AccessTokenDto, len(tokens)),
	}
	for i := range tokens {
		out.Tokens[i] = FromAccessTokenDto(tokens[i])
	}
	return out
}

func FromSessionDto(s core.SessionDto) *pb.SessionDto {
	lm := s.LoginMethod
	if lm == "" {
		lm = "password"
	}
	osName := s.OS
	osVersion := s.OSVersion
	browser := s.Browser
	browserVersion := s.BrowserVersion
	deviceModel := s.DeviceModel
	architecture := s.Architecture
	if osName == "" && s.UserAgent != "" {
		info := security.ParseClientInfo(s.UserAgent, "", "", "", "", "", "", "")
		osName = info.OSName
		osVersion = info.OSVersion
		browser = info.Browser
		browserVersion = info.BrowserVersion
		if deviceModel == "" {
			deviceModel = info.Model
		}
		if architecture == "" {
			architecture = info.Architecture
		}
	}
	return &pb.SessionDto{
		PublicId:       s.PublicID,
		Username:       s.Username,
		Ip:             s.IP,
		UserAgent:      s.UserAgent,
		CreatedAt:      s.CreatedAt,
		LastActive:     s.LastActive,
		ExpiresAt:      s.ExpiresAt,
		Current:        s.Current,
		LoginMethod:    lm,
		RecentIps:      append([]string(nil), s.RecentIPs...),
		Os:             osName,
		OsVersion:      osVersion,
		Browser:        browser,
		BrowserVersion: browserVersion,
		DeviceModel:    deviceModel,
		Architecture:   architecture,
	}
}

func FromSessionList(sessions []core.SessionDto) *pb.SessionList {
	out := &pb.SessionList{
		Sessions: make([]*pb.SessionDto, len(sessions)),
	}
	for i := range sessions {
		out.Sessions[i] = FromSessionDto(sessions[i])
	}
	return out
}

func FromSessionDBDtos(dtos []core.SessionDBDto) *pb.SessionStore {
	store := &pb.SessionStore{
		FormatVersion: SessionStoreFormatVersion,
		Sessions:      make([]*pb.StoredSession, len(dtos)),
	}
	for i := range dtos {
		d := &dtos[i]
		lm := d.LoginMethod
		if lm == "" {
			lm = "password"
		}
		store.Sessions[i] = &pb.StoredSession{
			PublicId:     d.PublicID,
			SessionToken: d.SessionToken,
			Username:     d.Username,
			Ip:           d.IP,
			UserAgent:    d.UserAgent,
			CreatedAt:    d.CreatedAt,
			LastActive:   d.LastActive,
			LoginMethod:  lm,
		}
	}
	return store
}

func ToSessionDBDtos(store *pb.SessionStore) []core.SessionDBDto {
	if store == nil || len(store.Sessions) == 0 {
		return []core.SessionDBDto{}
	}
	out := make([]core.SessionDBDto, 0, len(store.Sessions))
	for _, s := range store.Sessions {
		if s == nil {
			continue
		}
		lm := s.LoginMethod
		if lm == "" {
			lm = "password"
		}
		out = append(out, core.SessionDBDto{
			PublicID:     s.PublicId,
			SessionToken: s.SessionToken,
			Username:     s.Username,
			IP:           s.Ip,
			UserAgent:    s.UserAgent,
			CreatedAt:    s.CreatedAt,
			LastActive:   s.LastActive,
			LoginMethod:  lm,
		})
	}
	return out
}

func FromFidoDeviceDto(d core.FidoDeviceDto) *pb.FidoDeviceDto {
	return &pb.FidoDeviceDto{
		Id:        d.ID,
		Username:  d.Username,
		Name:      d.Name,
		CreatedAt: d.CreatedAt,
	}
}

func FromFidoDeviceList(devs []core.FidoDeviceDto) *pb.FidoDeviceList {
	out := &pb.FidoDeviceList{
		Devices: make([]*pb.FidoDeviceDto, len(devs)),
	}
	for i := range devs {
		out.Devices[i] = FromFidoDeviceDto(devs[i])
	}
	return out
}

func FromCreateAccessTokenResponse(res core.CreateAccessTokenResponse) *pb.CreateAccessTokenResponse {
	return &pb.CreateAccessTokenResponse{
		AccessToken: FromAccessTokenDto(res.AccessToken),
		Secret:      res.Secret,
	}
}

func FromAccountBan(b *core.AccountBan) *pb.AccountBan {
	if b == nil {
		return nil
	}
	msg := &pb.AccountBan{
		Reason:     b.Reason,
		CreatedAt:  b.CreatedAt,
		ReasonCode: b.ReasonCode,
	}
	if b.ExpiresAt != nil {
		msg.ExpiresAt = b.ExpiresAt
	}
	return msg
}

func FromAccountBanStatus(s *core.AccountBanStatus) *pb.AccountBanStatus {
	if s == nil {
		return nil
	}
	return &pb.AccountBanStatus{
		Ban:           FromAccountBan(s.Ban),
		IpCount:       int32(s.IPCount),
		ProtectedRole: s.ProtectedRole,
	}
}

func FromAccountRetirementStatus(s *core.AccountRetirementStatus) *pb.AccountRetirementStatus {
	if s == nil {
		return nil
	}
	msg := &pb.AccountRetirementStatus{
		Username:       s.Username,
		DeletedAt:      s.DeletedAt,
		EmailReleaseAt: s.EmailReleaseAt,
		AuditPurgeAt:   s.AuditPurgeAt,
	}
	if s.EmailReleasedAt > 0 {
		msg.EmailReleasedAt = &s.EmailReleasedAt
	}
	if s.AuditPurgedAt > 0 {
		msg.AuditPurgedAt = &s.AuditPurgedAt
	}
	return msg
}

func FromAccountRetirementPlan(p *core.AccountRetirementPlan) *pb.AccountRetirementPlan {
	if p == nil {
		return nil
	}
	return &pb.AccountRetirementPlan{
		Username:              p.Username,
		Eligible:              p.Eligible,
		ProtectedRole:         p.ProtectedRole,
		SuperTeamOwnerCount:   int32(p.SuperTeamOwnerCount),
		MavenDomainOwnerCount: int32(p.MavenDomainOwnerCount),
		PackageOwnerCount:     int32(p.PackageOwnerCount),
		PendingReviewCount:    int32(p.PendingReviewCount),
	}
}
