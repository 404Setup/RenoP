/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database

import "renop/internal/core"

// SuperTeam database facade.
// Global team operations are modularized into:
// - super_team_store.go: SuperTeamStore struct and shared transactional limit helpers.
// - super_team_profile.go: Team metadata, details, creation, listing, update, and deletion.
// - super_team_membership.go: Team membership, invitations, role level updates, public visibility, removals.
//
// Schema & query contracts:
// - super_team_members table columns: team_prefix, user_id, role_level
// - Visibility filter: target.public_visible = 1 OR ? = 1 OR
// - Permission filter: viewer_member.role_level, 0) >= ?
// - Privacy filter: team.RoleLevel < core.SuperTeamRoleManage

// GetSuperTeamLimitStatus returns effective global-team limits and current usage for an account.
func (db *DB) GetSuperTeamLimitStatus(username string, globalCreateLimit, globalJoinLimit int) (*core.SuperTeamLimitStatus, error) {
	return db.SuperTeam().GetLimitStatus(username, globalCreateLimit, globalJoinLimit)
}

// SetSuperTeamLimitOverride stores nullable per-account overrides for global team limits.
func (db *DB) SetSuperTeamLimitOverride(username string, createLimit, joinLimit *int, updatedAt int64) error {
	return db.SuperTeam().SetLimitOverride(username, createLimit, joinLimit, updatedAt)
}

// CreateSuperTeam creates a global team and its initial T4 owner atomically.
func (db *DB) CreateSuperTeam(team *core.SuperTeam, owner string, globalCreateLimit, globalJoinLimit int) error {
	return db.SuperTeam().Create(team, owner, globalCreateLimit, globalJoinLimit)
}

// ListSuperTeams returns a bounded page of teams visible to one user.
func (db *DB) ListSuperTeams(username string, administrator bool, limit, offset int) ([]*core.SuperTeam, int, error) {
	return db.SuperTeam().List(username, administrator, limit, offset)
}

// ListVisibleUserSuperTeams returns a bounded profile page after applying per-membership visibility.
func (db *DB) ListVisibleUserSuperTeams(userID, viewer string, administrator, moderator bool,
	limit, offset int,
) ([]*core.UserSuperTeamMembership, int, error) {
	return db.SuperTeam().ListVisibleUserTeams(userID, viewer, administrator, moderator, limit, offset)
}

// ListManageableSuperTeams returns teams where an account holds at least the requested T-level.
func (db *DB) ListManageableSuperTeams(username string, minimumRole, limit, offset int) ([]*core.SuperTeam, int, error) {
	return db.SuperTeam().ListManageable(username, minimumRole, limit, offset)
}

// GetSuperTeamRole returns the caller's exact T-level in one global team.
func (db *DB) GetSuperTeamRole(prefix, username string) (int, error) {
	return db.SuperTeam().GetRole(prefix, username)
}

// GetSuperTeamDetails returns one visible global team and its members.
func (db *DB) GetSuperTeamDetails(prefix, username string, administrator, moderator bool) (*core.SuperTeamDetails, error) {
	return db.SuperTeam().GetDetails(prefix, username, administrator, moderator)
}

// GetPublicSuperTeamDetails returns one global team and its public member list.
func (db *DB) GetPublicSuperTeamDetails(prefix, username string, administrator, moderator bool) (*core.SuperTeamDetails, error) {
	return db.SuperTeam().GetPublicDetails(prefix, username, administrator, moderator)
}

// ListSuperTeamReviewerNames returns active T3/T4 members eligible to decide team reviews.
func (db *DB) ListSuperTeamReviewerNames(prefix string) ([]string, error) {
	return db.SuperTeam().ListReviewerNames(prefix)
}

// UpdateSuperTeam changes mutable display metadata while preserving the namespace prefix.
func (db *DB) UpdateSuperTeam(prefix, actor, name, description string, links core.PublicLinks,
	administrator bool, updatedAt int64,
) error {
	return db.SuperTeam().Update(prefix, actor, name, description, links, administrator, updatedAt)
}

// DeleteSuperTeam removes an empty global team and cancels its invitations.
func (db *DB) DeleteSuperTeam(prefix, actor string, administrator bool, actedAt int64) error {
	return db.SuperTeam().Delete(prefix, actor, administrator, actedAt)
}

// CreateSuperTeamInvitations stores team invitations and action messages atomically.
func (db *DB) CreateSuperTeamInvitations(invitations []*core.SuperTeamInvitation, messages []*core.UserMessage) error {
	return db.SuperTeam().CreateInvitations(invitations, messages)
}

// ForceAddSuperTeamMembers adds members immediately for administrator workflows while enforcing account limits.
func (db *DB) ForceAddSuperTeamMembers(prefix, actor string, usernames []string, level,
	globalCreateLimit, globalJoinLimit int, actedAt int64,
) error {
	return db.SuperTeam().ForceAddMembers(prefix, actor, usernames, level, globalCreateLimit, globalJoinLimit, actedAt)
}

// RespondSuperTeamInvitation accepts or rejects one global-team invitation.
func (db *DB) RespondSuperTeamInvitation(id, recipient string, accept bool, globalJoinLimit int, actedAt int64) error {
	return db.SuperTeam().RespondInvitation(id, recipient, accept, globalJoinLimit, actedAt)
}

// SetSuperTeamMemberLevel updates one member without permitting T3 privilege escalation.
func (db *DB) SetSuperTeamMemberLevel(prefix, actor, target string, level int, administrator bool) error {
	return db.SuperTeam().SetMemberLevel(prefix, actor, target, level, administrator)
}

// SetSuperTeamMemberVisibility updates one member's public-profile preference.
func (db *DB) SetSuperTeamMemberVisibility(prefix, username string, visible bool) error {
	return db.SuperTeam().SetMemberVisibility(prefix, username, visible)
}

// RemoveSuperTeamMember removes a managed member or lets a non-owner leave.
func (db *DB) RemoveSuperTeamMember(prefix, actor, target string, administrator bool, actedAt int64) error {
	return db.SuperTeam().RemoveMember(prefix, actor, target, administrator, actedAt)
}

// CleanExpiredSuperTeamInvitations cancels invitations that can no longer be accepted.
func (db *DB) CleanExpiredSuperTeamInvitations(now int64) error {
	return db.SuperTeam().CleanExpiredInvitations(now)
}
