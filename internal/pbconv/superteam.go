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

	"github.com/404Setup/RenoP/pkg/pb"
)

// FromResourceLock converts a core.ResourceLock to its protobuf representation.
func FromResourceLock(l *core.ResourceLock) *pb.ResourceLockDto {
	if l == nil {
		return nil
	}
	return &pb.ResourceLockDto{
		Format:     l.Format,
		Repository: l.Repository,
		Name:       l.Name,
		Version:    l.Version,
		Source:     l.Source,
		Mode:       l.Mode,
		Reason:     l.Reason,
		ReasonText: l.ReasonText,
		LockedAt:   l.LockedAt,
		Inherited:  l.Inherited,
	}
}

// FromSuperTeam converts a core.SuperTeam to its protobuf representation.
func FromSuperTeam(t *core.SuperTeam) *pb.SuperTeamDto {
	if t == nil {
		return nil
	}
	var locks []*pb.ResourceLockDto
	if len(t.Locks) > 0 {
		locks = make([]*pb.ResourceLockDto, len(t.Locks))
		for i, l := range t.Locks {
			locks[i] = FromResourceLock(l)
		}
	}
	return &pb.SuperTeamDto{
		Prefix:      t.Prefix,
		Name:        t.Name,
		Description: t.Description,
		Links: &pb.UserProfileLinks{
			Website:    t.Links.Website,
			Github:     t.Links.GitHub,
			Discord:    t.Links.Discord,
			CustomName: t.Links.CustomName,
			CustomUrl:  t.Links.CustomURL,
		},
		CreatedBy:   t.CreatedBy,
		RoleLevel:   int32(t.RoleLevel),
		MemberCount: int32(t.MemberCount),
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Locks:       locks,
	}
}

// FromSuperTeamList converts a list of teams to a SuperTeamListResponse message.
func FromSuperTeamList(teams []*core.SuperTeam, total int, limit, offset int, admin bool) *pb.SuperTeamListResponse {
	out := &pb.SuperTeamListResponse{
		Teams:         make([]*pb.SuperTeamDto, len(teams)),
		Total:         int64(total),
		Limit:         int64(limit),
		Offset:        int64(offset),
		Administrator: admin,
	}
	for i, t := range teams {
		out.Teams[i] = FromSuperTeam(t)
	}
	return out
}

// FromSuperTeamMember converts a member to its protobuf representation.
func FromSuperTeamMember(m *core.SuperTeamMember) *pb.SuperTeamMemberDto {
	if m == nil {
		return nil
	}
	return &pb.SuperTeamMemberDto{
		Username: m.Username,
		Level:    int32(m.Level),
		Visible:  m.Visible,
		AddedAt:  m.AddedAt,
	}
}

// FromSuperTeamDetails converts core.SuperTeamDetails to SuperTeamDetailsResponse.
func FromSuperTeamDetails(d *core.SuperTeamDetails) *pb.SuperTeamDetailsResponse {
	if d == nil {
		return nil
	}
	members := make([]*pb.SuperTeamMemberDto, len(d.Members))
	for i, m := range d.Members {
		members[i] = FromSuperTeamMember(m)
	}
	return &pb.SuperTeamDetailsResponse{
		Team:          FromSuperTeam(d.Team),
		Members:       members,
		Moderator:     d.Moderator,
		Administrator: d.Administrator,
	}
}

// ToSuperTeamLinks converts a pb.UserProfileLinks to core.PublicLinks.
func ToSuperTeamLinks(l *pb.UserProfileLinks) core.PublicLinks {
	if l == nil {
		return core.PublicLinks{}
	}
	return core.PublicLinks{
		Website:    l.Website,
		GitHub:     l.Github,
		Discord:    l.Discord,
		CustomName: l.CustomName,
		CustomURL:  l.CustomUrl,
	}
}

// FromSuperTeamResources converts team resources to SuperTeamResourcesResponse.
func FromSuperTeamResources(resources []*core.SuperTeamResource, total int, limit, offset int) *pb.SuperTeamResourcesResponse {
	out := &pb.SuperTeamResourcesResponse{
		Resources: make([]*pb.SuperTeamResourceDto, len(resources)),
		Total:     int64(total),
		Limit:     int64(limit),
		Offset:    int64(offset),
	}
	for i, r := range resources {
		out.Resources[i] = &pb.SuperTeamResourceDto{
			Format:      r.Format,
			Repository:  r.Repository,
			Name:        r.Name,
			Description: r.Description,
			Archived:    r.Archived,
		}
	}
	return out
}

// FromManageableSuperTeams converts eligible manageable teams to SuperTeamEligibleResponse.
func FromManageableSuperTeams(teams []*core.SuperTeam, total int, limit, offset int) *pb.SuperTeamEligibleResponse {
	out := &pb.SuperTeamEligibleResponse{
		Teams:  make([]*pb.SuperTeamEligibleTeamDto, len(teams)),
		Total:  int64(total),
		Limit:  int64(limit),
		Offset: int64(offset),
	}
	for i, t := range teams {
		out.Teams[i] = &pb.SuperTeamEligibleTeamDto{
			Prefix:      t.Prefix,
			Name:        t.Name,
			Description: t.Description,
			RoleLevel:   int32(t.RoleLevel),
			MemberCount: int32(t.MemberCount),
		}
	}
	return out
}

// FromSuperTeamUserSearch converts a user search list to SuperTeamUserSearchResponse.
func FromSuperTeamUserSearch(users []string) *pb.SuperTeamUserSearchResponse {
	return &pb.SuperTeamUserSearchResponse{
		Users: append([]string(nil), users...),
	}
}

// FromUserSuperTeams converts a list of UserSuperTeamMembership to UserSuperTeamsResponse.
func FromUserSuperTeams(teams []*core.UserSuperTeamMembership, total int, limit, offset int) *pb.UserSuperTeamsResponse {
	out := &pb.UserSuperTeamsResponse{
		Teams:  make([]*pb.UserSuperTeamMembershipDto, len(teams)),
		Total:  int64(total),
		Limit:  int64(limit),
		Offset: int64(offset),
	}
	for i, t := range teams {
		out.Teams[i] = &pb.UserSuperTeamMembershipDto{
			Prefix:      t.Prefix,
			Name:        t.Name,
			Description: t.Description,
			Level:       int32(t.Level),
			Visible:     t.Visible,
		}
	}
	return out
}

// FromUserPackageMemberships converts package memberships to UserPackageMembershipsResponse.
func FromUserPackageMemberships(memberships []*core.UserPackageMembership) *pb.UserPackageMembershipsResponse {
	out := &pb.UserPackageMembershipsResponse{
		Memberships: make([]*pb.UserPackageMembershipDto, len(memberships)),
	}
	for i, m := range memberships {
		out.Memberships[i] = &pb.UserPackageMembershipDto{
			Format:          m.Format,
			Repository:      m.Repository,
			Name:            m.Name,
			PermissionLevel: int32(m.PermissionLevel),
			Description:     m.Description,
			Archived:        m.Archived,
		}
	}
	return out
}
