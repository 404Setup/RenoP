/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package db_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"renop/pkg/db"
)

func TestRebindPostgres(t *testing.T) {
	assert.Equal(t, "SELECT * FROM t", db.RebindPostgres("SELECT * FROM t"))
	assert.Equal(t, "SELECT * FROM t WHERE a = $1 AND b = $2", db.RebindPostgres("SELECT * FROM t WHERE a = ? AND b = ?"))
	assert.Equal(t, "SELECT * FROM t WHERE a = 'x?y' AND b = $1", db.RebindPostgres("SELECT * FROM t WHERE a = 'x?y' AND b = ?"))
}

func TestRebindClickHouse(t *testing.T) {
	assert.Equal(t,
		"ALTER TABLE tokens UPDATE description = ? WHERE name = ?",
		db.RebindClickHouse("UPDATE tokens SET description = ? WHERE name = ?"),
	)
	assert.Equal(t,
		"SELECT path FROM t WHERE like(path, replaceAll(replaceRegexpAll(replaceAll(?, char(92), concat(char(92), char(92))), '!(.)', concat(char(92), char(92), char(92), '1')), concat(char(92), '!'), '!'))",
		db.RebindClickHouse("SELECT path FROM t WHERE path LIKE ? ESCAPE '!'"),
	)
}

func TestSanitizeHelpers(t *testing.T) {
	assert.Equal(t, "user:****@tcp(localhost:3306)/renop", db.SanitizeDSN("user:secret@tcp(localhost:3306)/renop"))
	assert.Contains(t, db.BuildSQLiteDSN("renop.db"), "_pragma=journal_mode(WAL)")
	assert.Equal(t, "abc", db.SanitizeInputString("a\x00bcdef", 3))

	var integer int
	require.NoError(t, db.AssignClickHouseValue(&integer, uint64(42)))
	assert.Equal(t, 42, integer)
}
