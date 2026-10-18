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
	"sync"

	"renop/internal/core"
)

const (
	maxSuperTeamMutationMembers = 20
	maxSuperTeamLimit           = 1000
)

var superTeamMutationLock sync.Mutex

// SuperTeamStore manages data persistence for global teams, memberships, invitations, and limits.
type SuperTeamStore struct {
	db *DB
}

// SuperTeam returns a SuperTeamStore instance for executing global team operations.
func (db *DB) SuperTeam() *SuperTeamStore {
	return &SuperTeamStore{db: db}
}

func sanitizeSuperTeamPrefix(prefix string) (string, bool) {
	prefix = SanitizeInputString(strings.TrimSpace(prefix), core.MaxSuperTeamPrefixLength)
	return core.NormalizeSuperTeamPrefix(prefix)
}

func normalizeSuperTeam(team *core.SuperTeam) error {
	if team == nil {
		return errors.New("global team is missing")
	}
	prefix, valid := sanitizeSuperTeamPrefix(team.Prefix)
	if !valid {
		return errors.New("global team prefix is invalid")
	}
	name, valid := core.NormalizeSuperTeamText(team.Name, core.MaxSuperTeamNameRunes, false)
	if !valid {
		return errors.New("global team name is invalid")
	}
	description, valid := core.NormalizeSuperTeamText(team.Description, core.MaxSuperTeamDescription, true)
	if !valid {
		return errors.New("global team description is invalid")
	}
	links, valid := core.NormalizePublicLinks(team.Links)
	if !valid {
		return errors.New("global team links are invalid")
	}
	team.Prefix = prefix
	team.Name = name
	team.Description = description
	team.Links = links
	return nil
}

func effectiveSuperTeamLimitsTx(tx *Tx, userID string, globalCreateLimit, globalJoinLimit int) (
	createLimit, joinLimit int, createInherited, joinInherited bool, err error,
) {
	if globalCreateLimit < 1 || globalCreateLimit > maxSuperTeamLimit ||
		globalJoinLimit < 1 || globalJoinLimit > maxSuperTeamLimit {
		return 0, 0, false, false, errors.New("global team limits are invalid")
	}
	createLimit = globalCreateLimit
	joinLimit = globalJoinLimit
	createInherited = true
	joinInherited = true
	var createOverride, joinOverride int
	err = tx.QueryRow(`SELECT create_limit, join_limit FROM user_super_team_limits WHERE user_id = ?`, userID).
		Scan(&createOverride, &joinOverride)
	if errors.Is(err, sql.ErrNoRows) {
		return createLimit, joinLimit, createInherited, joinInherited, nil
	}
	if err != nil {
		return 0, 0, false, false, fmt.Errorf("load global team limit override: %w", err)
	}
	if createOverride >= 0 {
		createLimit = createOverride
		createInherited = false
	}
	if joinOverride >= 0 {
		joinLimit = joinOverride
		joinInherited = false
	}
	return createLimit, joinLimit, createInherited, joinInherited, nil
}

func superTeamUsageTx(tx *Tx, userID string) (created, joined int, err error) {
	if err := tx.QueryRow(`SELECT COUNT(*) FROM super_teams WHERE created_by = ?`, userID).Scan(&created); err != nil {
		return 0, 0, fmt.Errorf("count created global teams: %w", err)
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM super_team_members WHERE user_id = ?`, userID).Scan(&joined); err != nil {
		return 0, 0, fmt.Errorf("count joined global teams: %w", err)
	}
	return created, joined, nil
}
