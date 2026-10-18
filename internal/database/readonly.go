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

import pkgdb "renop/pkg/db"

// OpenReadOnlySQLite opens an existing preset database without migrations, journals, or data changes.
// Both the file access mode and every connection's query_only pragma reject writes.
func OpenReadOnlySQLite(path string) (*DB, error) {
	connection, err := pkgdb.OpenReadOnlySQLite(path)
	if err != nil {
		return nil, err
	}
	dialect := NewDialect("sqlite")
	return newDatabaseCaches(&DB{
		DialectName: dialect.Name(),
		ReadOnly:    true,
		SQLDB:       connection,
		RebindFn:    dialect.Rebind,
		Dialect:     dialect,
	}), nil
}
