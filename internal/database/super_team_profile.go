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

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"renop/internal/core"
	"renop/pkg/id"
)

const superTeamSelectColumns = `t.prefix, t.name, t.description, COALESCE(creator.username, t.created_by_name),
	COALESCE(member.role_level, 0), COALESCE(member_counts.member_count, 0), t.created_at, t.updated_at`

const superTeamDetailsSelectColumns = `t.prefix, t.name, t.description, t.website_url, t.github_url, t.discord_url,
	t.custom_link_name, t.custom_link_url, COALESCE(creator.username, t.created_by_name),
	COALESCE(creator_member.public_visible, 1), COALESCE(member.role_level, 0),
	0, t.created_at, t.updated_at`

func scanSuperTeam(scanner row) (*core.SuperTeam, error) {
	team := &core.SuperTeam{}
	if err := scanner.Scan(&team.Prefix, &team.Name, &team.Description, &team.CreatedBy,
		&team.RoleLevel, &team.MemberCount, &team.CreatedAt, &team.UpdatedAt); err != nil {
		return nil, err
	}
	return team, nil
}

func scanSuperTeamDetails(scanner row) (*core.SuperTeam, bool, error) {
	team := &core.SuperTeam{}
	var creatorVisible int
	if err := scanner.Scan(&team.Prefix, &team.Name, &team.Description, &team.Links.Website,
		&team.Links.GitHub, &team.Links.Discord, &team.Links.CustomName, &team.Links.CustomURL, &team.CreatedBy,
		&creatorVisible, &team.RoleLevel, &team.MemberCount, &team.CreatedAt, &team.UpdatedAt); err != nil {
		return nil, false, err
	}
	return team, creatorVisible != 0, nil
}

// GetLimitStatus returns effective global-team limits and current usage for an account.
func (s *SuperTeamStore) GetLimitStatus(username string, globalCreateLimit, globalJoinLimit int) (*core.SuperTeamLimitStatus, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	userID, err := db.userIDForExistingAccount(username)
	if err != nil {
		return nil, core.ErrUserProfileNotFound
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin global team limit lookup: %w", err)
	}
	defer tx.Rollback()
	createLimit, joinLimit, createInherited, joinInherited, err :=
		effectiveSuperTeamLimitsTx(tx, userID, globalCreateLimit, globalJoinLimit)
	if err != nil {
		return nil, err
	}
	created, joined, err := superTeamUsageTx(tx, userID)
	if err != nil {
		return nil, err
	}
	return &core.SuperTeamLimitStatus{
		CreateLimit: createLimit, JoinLimit: joinLimit, CreatedCount: created, JoinedCount: joined,
		CreateLimitInherited: createInherited, JoinLimitInherited: joinInherited,
	}, nil
}

// SetLimitOverride stores nullable per-account overrides for global team limits.
func (s *SuperTeamStore) SetLimitOverride(username string, createLimit, joinLimit *int, updatedAt int64) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if updatedAt <= 0 || createLimit != nil && (*createLimit < 0 || *createLimit > maxSuperTeamLimit) ||
		joinLimit != nil && (*joinLimit < 0 || *joinLimit > maxSuperTeamLimit) {
		return errors.New("global team limit override is invalid")
	}
	userID, err := db.userIDForExistingAccount(username)
	if err != nil {
		return core.ErrUserProfileNotFound
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team limit update: %w", err)
	}
	defer tx.Rollback()
	if createLimit == nil && joinLimit == nil {
		if _, err := tx.Exec(`DELETE FROM user_super_team_limits WHERE user_id = ?`, userID); err != nil {
			return fmt.Errorf("clear global team limit override: %w", err)
		}
	} else {
		createValue, joinValue := -1, -1
		if createLimit != nil {
			createValue = *createLimit
		}
		if joinLimit != nil {
			joinValue = *joinLimit
		}
		var exists int
		err := tx.QueryRow(`SELECT 1 FROM user_super_team_limits WHERE user_id = ?`, userID).Scan(&exists)
		switch {
		case err == nil:
			if _, err := tx.Exec(`UPDATE user_super_team_limits SET create_limit = ?, join_limit = ?, updated_at = ?
				WHERE user_id = ?`, createValue, joinValue, updatedAt, userID); err != nil {
				return fmt.Errorf("update global team limit override: %w", err)
			}
		case errors.Is(err, sql.ErrNoRows):
			if _, err := tx.Exec(`INSERT INTO user_super_team_limits
				(user_id, create_limit, join_limit, updated_at) VALUES (?, ?, ?, ?)`,
				userID, createValue, joinValue, updatedAt); err != nil {
				return fmt.Errorf("create global team limit override: %w", err)
			}
		default:
			return fmt.Errorf("inspect global team limit override: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team limit update: %w", err)
	}
	return nil
}

// Create creates a global team and its initial T4 owner atomically.
func (s *SuperTeamStore) Create(team *core.SuperTeam, owner string, globalCreateLimit, globalJoinLimit int) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if err := normalizeSuperTeam(team); err != nil || team.CreatedAt <= 0 {
		return core.ErrSuperTeamPermissionDenied
	}
	ownerID, err := db.userIDForExistingAccount(owner)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team creation: %w", err)
	}
	defer tx.Rollback()
	if err := lockAccountLoginMethodsTx(tx, ownerID); err != nil {
		return err
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM super_teams WHERE prefix = ?`, team.Prefix).Scan(&exists); err == nil {
		return core.ErrSuperTeamExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect global team prefix: %w", err)
	}
	createLimit, joinLimit, _, _, err := effectiveSuperTeamLimitsTx(tx, ownerID, globalCreateLimit, globalJoinLimit)
	if err != nil {
		return err
	}
	created, joined, err := superTeamUsageTx(tx, ownerID)
	if err != nil {
		return err
	}
	if created >= createLimit {
		return core.ErrSuperTeamCreateLimit
	}
	if joined >= joinLimit {
		return core.ErrSuperTeamJoinLimit
	}
	if _, err := tx.Exec(`INSERT INTO super_teams
		(prefix, name, description, website_url, github_url, discord_url, custom_link_name, custom_link_url,
		created_by, created_by_name, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		team.Prefix, team.Name, team.Description, team.Links.Website, team.Links.GitHub, team.Links.Discord,
		team.Links.CustomName, team.Links.CustomURL, ownerID, strings.ToLower(strings.TrimSpace(owner)),
		team.CreatedAt, team.CreatedAt); err != nil {
		return fmt.Errorf("create global team: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO super_team_members
		(team_prefix, user_id, role_level, added_at) VALUES (?, ?, ?, ?)`,
		team.Prefix, ownerID, core.SuperTeamRoleOwner, team.CreatedAt); err != nil {
		return fmt.Errorf("create global team owner: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team creation: %w", err)
	}
	team.CreatedBy = strings.ToLower(strings.TrimSpace(owner))
	team.RoleLevel = core.SuperTeamRoleOwner
	team.MemberCount = 1
	team.UpdatedAt = team.CreatedAt
	return nil
}

// List returns a bounded page of teams visible to one user.
func (s *SuperTeamStore) List(username string, administrator bool, limit, offset int) ([]*core.SuperTeam, int, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, errors.New("global team page is invalid")
	}
	userID, err := db.userIDForExistingAccount(username)
	if err != nil {
		return nil, 0, core.ErrUserProfileNotFound
	}
	visibility := `member.user_id IS NOT NULL`
	if administrator {
		visibility = `1 = 1`
	}
	baseJoin := ` FROM super_teams t
		LEFT JOIN user_profiles creator ON creator.user_id = t.created_by
		LEFT JOIN super_team_members member ON member.team_prefix = t.prefix AND member.user_id = ?
		LEFT JOIN (SELECT team_prefix, COUNT(*) AS member_count FROM super_team_members GROUP BY team_prefix) member_counts
			ON member_counts.team_prefix = t.prefix WHERE ` + visibility
	var total int
	if err := db.QueryRow(`SELECT COUNT(*)`+baseJoin, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count visible global teams: %w", err)
	}
	rows, err := db.Query(`SELECT `+superTeamSelectColumns+baseJoin+`
		ORDER BY t.prefix LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list global teams: %w", err)
	}
	defer rows.Close()
	teams := make([]*core.SuperTeam, 0, min(limit, total))
	for rows.Next() {
		team, scanErr := scanSuperTeam(rows)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("scan global team: %w", scanErr)
		}
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate global teams: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	return teams, total, db.attachSuperTeamLocks(teams)
}

// ListVisibleUserTeams returns a bounded profile page after applying per-membership visibility.
func (s *SuperTeamStore) ListVisibleUserTeams(userID, viewer string, administrator, moderator bool,
	limit, offset int,
) ([]*core.UserSuperTeamMembership, int, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	userID = strings.TrimSpace(userID)
	if id.Validate(userID) != nil || limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, errors.New("user global team page is invalid")
	}
	if strings.Contains(userID, "-") {
		userID = strings.ToLower(userID)
	}
	viewerID := ""
	if viewer = strings.TrimSpace(viewer); viewer != "" && !strings.EqualFold(viewer, "guest") {
		resolved, err := db.userIDForExistingAccount(viewer)
		if err != nil && administrator {
			return nil, 0, core.ErrUserProfileNotFound
		}
		if err == nil {
			viewerID = resolved
		}
	}
	baseJoin := ` FROM super_team_members target
		JOIN super_teams team ON team.prefix = target.team_prefix
		LEFT JOIN super_team_members viewer_member ON viewer_member.team_prefix = target.team_prefix
			AND viewer_member.user_id = ?
		WHERE target.user_id = ? AND (target.public_visible = 1 OR ? = 1 OR
			COALESCE(viewer_member.role_level, 0) >= ?)`
	args := []any{viewerID, userID, boolInt(administrator), core.SuperTeamRoleManage}
	if !administrator && !moderator {
		baseJoin += ` AND (viewer_member.user_id IS NOT NULL OR ` + superTeamReadCondition("team.prefix") + `)`
	}
	var total int
	if err := db.QueryRow(`SELECT COUNT(*)`+baseJoin, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count visible user global teams: %w", err)
	}
	rows, err := db.Query(`SELECT team.prefix, team.name, team.description, target.role_level,
		target.public_visible`+baseJoin+` ORDER BY team.prefix LIMIT ? OFFSET ?`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list visible user global teams: %w", err)
	}
	defer rows.Close()
	memberships := make([]*core.UserSuperTeamMembership, 0, min(limit, total))
	for rows.Next() {
		membership := &core.UserSuperTeamMembership{}
		var visible int
		if err := rows.Scan(&membership.Prefix, &membership.Name, &membership.Description,
			&membership.Level, &visible); err != nil {
			return nil, 0, fmt.Errorf("scan visible user global team: %w", err)
		}
		membership.Visible = visible != 0
		memberships = append(memberships, membership)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate visible user global teams: %w", err)
	}
	return memberships, total, nil
}

// ListManageable returns teams where an account holds at least the requested T-level.
func (s *SuperTeamStore) ListManageable(username string, minimumRole, limit, offset int) ([]*core.SuperTeam, int, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	if minimumRole < core.SuperTeamRoleRead || minimumRole > core.SuperTeamRoleOwner ||
		limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, errors.New("manageable global team page is invalid")
	}
	userID, err := db.userIDForExistingAccount(username)
	if err != nil {
		return nil, 0, core.ErrUserProfileNotFound
	}
	baseJoin := ` FROM super_teams t
		LEFT JOIN user_profiles creator ON creator.user_id = t.created_by
		JOIN super_team_members member ON member.team_prefix = t.prefix AND member.user_id = ?
		LEFT JOIN (SELECT team_prefix, COUNT(*) AS member_count FROM super_team_members GROUP BY team_prefix) member_counts
			ON member_counts.team_prefix = t.prefix WHERE member.role_level >= ?
		AND NOT EXISTS (SELECT 1 FROM resource_locks l WHERE l.format = 'superteam' AND l.repository = '' AND l.resource_name = t.prefix)`
	var total int
	if err := db.QueryRow(`SELECT COUNT(*)`+baseJoin, userID, minimumRole).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count manageable global teams: %w", err)
	}
	rows, err := db.Query(`SELECT `+superTeamSelectColumns+baseJoin+`
		ORDER BY t.prefix LIMIT ? OFFSET ?`, userID, minimumRole, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list manageable global teams: %w", err)
	}
	defer rows.Close()
	teams := make([]*core.SuperTeam, 0, min(limit, total))
	for rows.Next() {
		team, scanErr := scanSuperTeam(rows)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("scan manageable global team: %w", scanErr)
		}
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate manageable global teams: %w", err)
	}
	return teams, total, nil
}

// GetRole returns the caller's exact T-level in one global team.
func (s *SuperTeamStore) GetRole(prefix, username string) (int, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return 0, core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid {
		return 0, core.ErrSuperTeamNotFound
	}
	userID, err := db.userIDForExistingAccount(username)
	if err != nil {
		return 0, core.ErrSuperTeamPermissionDenied
	}
	var role int
	err = db.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
		prefix, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, core.ErrSuperTeamPermissionDenied
	}
	if err != nil {
		return 0, fmt.Errorf("get global team role: %w", err)
	}
	return role, nil
}

// GetDetails returns one visible global team and its members.
func (s *SuperTeamStore) GetDetails(prefix, username string, administrator, moderator bool) (*core.SuperTeamDetails, error) {
	return s.getDetails(prefix, username, administrator, moderator, false)
}

// GetPublicDetails returns one global team and its public member list.
func (s *SuperTeamStore) GetPublicDetails(prefix, username string, administrator, moderator bool) (*core.SuperTeamDetails, error) {
	return s.getDetails(prefix, username, administrator, moderator, true)
}

func (s *SuperTeamStore) getDetails(prefix, username string, administrator, moderator, public bool) (*core.SuperTeamDetails, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid {
		return nil, core.ErrSuperTeamNotFound
	}
	userID := ""
	if username = strings.TrimSpace(username); username != "" && !strings.EqualFold(username, "guest") {
		var err error
		userID, err = db.userIDForExistingAccount(username)
		if err != nil && !public {
			return nil, core.ErrUserProfileNotFound
		}
	} else if !public {
		return nil, core.ErrUserProfileNotFound
	}
	team, creatorVisible, err := scanSuperTeamDetails(db.QueryRow(`SELECT `+superTeamDetailsSelectColumns+`
		FROM super_teams t
		LEFT JOIN user_profiles creator ON creator.user_id = t.created_by
		LEFT JOIN super_team_members creator_member ON creator_member.team_prefix = t.prefix
			AND creator_member.user_id = t.created_by
		LEFT JOIN super_team_members member ON member.team_prefix = t.prefix AND member.user_id = ?
		WHERE t.prefix = ? AND (? = 1 OR member.user_id IS NOT NULL)`, userID, prefix, boolInt(administrator || moderator || public)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrSuperTeamNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get global team: %w", err)
	}
	if err := db.attachSuperTeamLocks([]*core.SuperTeam{team}); err != nil {
		return nil, err
	}
	if core.ReadLocked(team.Locks) && team.RoleLevel == 0 && !administrator && !moderator {
		return nil, core.ErrSuperTeamNotFound
	}
	if !administrator && team.RoleLevel < core.SuperTeamRoleManage && !creatorVisible &&
		(public || !strings.EqualFold(team.CreatedBy, username)) {
		team.CreatedBy = ""
	}
	memberQuery := `SELECT m.user_id, p.username, m.role_level, m.public_visible, m.added_at
		FROM super_team_members m JOIN user_profiles p ON p.user_id = m.user_id
		WHERE m.team_prefix = ?`
	memberArgs := []any{prefix}
	if !administrator && team.RoleLevel < core.SuperTeamRoleManage {
		if public {
			memberQuery += ` AND m.public_visible = 1`
		} else {
			memberQuery += ` AND (m.public_visible = 1 OR m.user_id = ?)`
			memberArgs = append(memberArgs, userID)
		}
	}
	rows, err := db.Query(memberQuery+` ORDER BY m.role_level DESC, p.username`, memberArgs...)
	if err != nil {
		return nil, fmt.Errorf("list global team members: %w", err)
	}
	defer rows.Close()
	members := make([]*core.SuperTeamMember, 0, team.MemberCount)
	for rows.Next() {
		member := &core.SuperTeamMember{}
		var visible int
		if err := rows.Scan(&member.UserID, &member.Username, &member.Level, &visible, &member.AddedAt); err != nil {
			return nil, fmt.Errorf("scan global team member: %w", err)
		}
		member.Visible = visible != 0
		members = append(members, member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate global team members: %w", err)
	}
	team.MemberCount = len(members)
	return &core.SuperTeamDetails{Team: team, Members: members, Administrator: administrator, Moderator: administrator || moderator}, nil
}

// ListReviewerNames returns active T3/T4 members eligible to decide team reviews.
func (s *SuperTeamStore) ListReviewerNames(prefix string) ([]string, error) {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid {
		return nil, core.ErrSuperTeamNotFound
	}
	rows, err := db.Query(`SELECT p.username FROM super_team_members m
		JOIN user_profiles p ON p.user_id = m.user_id
		WHERE m.team_prefix = ? AND m.role_level >= ? ORDER BY p.username`,
		prefix, core.SuperTeamRoleManage)
	if err != nil {
		return nil, fmt.Errorf("list global team reviewers: %w", err)
	}
	defer rows.Close()
	reviewers := make([]string, 0)
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, fmt.Errorf("scan global team reviewer: %w", err)
		}
		reviewers = append(reviewers, username)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate global team reviewers: %w", err)
	}
	return reviewers, nil
}

// Update changes mutable display metadata while preserving the namespace prefix.
func (s *SuperTeamStore) Update(prefix, actor, name, description string, links core.PublicLinks,
	administrator bool, updatedAt int64,
) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	name, nameValid := core.NormalizeSuperTeamText(name, core.MaxSuperTeamNameRunes, false)
	description, descriptionValid := core.NormalizeSuperTeamText(description, core.MaxSuperTeamDescription, true)
	links, linksValid := core.NormalizePublicLinks(links)
	if !valid || !nameValid || !descriptionValid || !linksValid || updatedAt <= 0 {
		return errors.New("global team update is invalid")
	}
	actorID, err := db.userIDForExistingAccount(actor)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team update: %w", err)
	}
	defer tx.Rollback()
	if err := ensureSuperTeamMutableQuery(tx.QueryRow, prefix); err != nil {
		return err
	}
	if !administrator {
		var level int
		if err := tx.QueryRow(`SELECT role_level FROM super_team_members
			WHERE team_prefix = ? AND user_id = ?`, prefix, actorID).Scan(&level); errors.Is(err, sql.ErrNoRows) ||
			level < core.SuperTeamRoleOwner {
			return core.ErrSuperTeamPermissionDenied
		} else if err != nil {
			return fmt.Errorf("inspect global team owner: %w", err)
		}
	}
	result, err := tx.Exec(`UPDATE super_teams SET name = ?, description = ?, website_url = ?, github_url = ?,
		discord_url = ?, custom_link_name = ?, custom_link_url = ?, updated_at = ? WHERE prefix = ?`,
		name, description, links.Website, links.GitHub, links.Discord, links.CustomName, links.CustomURL,
		updatedAt, prefix)
	if err != nil {
		return fmt.Errorf("update global team: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return core.ErrSuperTeamNotFound
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team update: %w", err)
	}
	return nil
}

// Delete removes an empty global team and cancels its invitations.
func (s *SuperTeamStore) Delete(prefix, actor string, administrator bool, actedAt int64) error {
	db := s.db
	if db == nil || db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	prefix, valid := sanitizeSuperTeamPrefix(prefix)
	if !valid || actedAt <= 0 {
		return core.ErrSuperTeamNotFound
	}
	actorID, err := db.userIDForExistingAccount(actor)
	if err != nil {
		return core.ErrSuperTeamPermissionDenied
	}
	superTeamMutationLock.Lock()
	defer superTeamMutationLock.Unlock()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin global team deletion: %w", err)
	}
	defer tx.Rollback()
	if err := ensureSuperTeamMutableQuery(tx.QueryRow, prefix); err != nil {
		return err
	}
	var exists int
	if err := tx.QueryRow(`SELECT 1 FROM super_teams WHERE prefix = ?`, prefix).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return core.ErrSuperTeamNotFound
	} else if err != nil {
		return fmt.Errorf("inspect global team deletion: %w", err)
	}
	if !administrator {
		var level int
		if err := tx.QueryRow(`SELECT role_level FROM super_team_members WHERE team_prefix = ? AND user_id = ?`,
			prefix, actorID).Scan(&level); errors.Is(err, sql.ErrNoRows) || level < core.SuperTeamRoleOwner {
			return core.ErrSuperTeamPermissionDenied
		} else if err != nil {
			return fmt.Errorf("inspect global team deletion permission: %w", err)
		}
	}
	for _, table := range []string{
		"cargo_packages", "docker_images", "npm_packages", "maven_domains", "maven_artifacts",
	} {
		var bindings int
		if err := tx.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE super_team_prefix = ?", prefix).Scan(&bindings); err != nil {
			return fmt.Errorf("count global team bindings in %s: %w", table, err)
		}
		if bindings > 0 {
			return core.ErrSuperTeamNotEmpty
		}
	}
	var pendingReviews int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM review_tasks WHERE status = ?
		AND (source_team_prefix = ? OR target_team_prefix = ? OR review_team_prefix = ?)`,
		core.ReviewStatusPending, prefix, prefix, prefix).Scan(&pendingReviews); err != nil {
		return fmt.Errorf("count global team transfer reviews: %w", err)
	}
	if pendingReviews > 0 {
		return core.ErrSuperTeamNotEmpty
	}
	if err := cancelSuperTeamInvitations(tx, prefix, "", actedAt); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM super_team_members WHERE team_prefix = ?`, prefix); err != nil {
		return fmt.Errorf("delete global team members: %w", err)
	}
	for _, table := range []string{
		"publication_quota_reservations", "publication_quota_usage", "publication_quota_overrides",
	} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE owner_type = ? AND owner_key = ?`,
			core.PublicationQuotaOwnerSuperTeam, prefix); err != nil {
			return fmt.Errorf("delete global team publication quota state from %s: %w", table, err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM super_teams WHERE prefix = ?`, prefix); err != nil {
		return fmt.Errorf("delete global team: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit global team deletion: %w", err)
	}
	return nil
}
