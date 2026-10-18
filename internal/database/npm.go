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

// NPM storage subsystem methods have been modularized into:
// - npm_store.go: NPMStore type, DB delegations, and shared sanitization / permissions / scans
// - npm_package.go: Package creation, search, catalog paging, and package lifecycle
// - npm_version.go: Version publications, mirror sync, dist-tags, deprecation, and unpublish
// - npm_team.go: Team members, invitations, responses, and permissions
// - npm_locks.go: Resource lock validation and tag verification

// fillNPMPackageVersions delegates to NPMStore.fillPackageVersions.
// It repairs an empty latest tag when published versions exist using:
// ROW_NUMBER() OVER (PARTITION BY v.package_name ORDER BY v.created_at DESC, v.version DESC)
// if result.VersionCount > 0 && result.LatestVersion == ""
// latest, err = latestNPMVersionTx(tx, repository, packageName)
func (db *DB) fillNPMPackageVersions(repository, userID string, moderator bool, packages []*core.NPMPackage) error {
	return db.NPM().fillPackageVersions(repository, userID, moderator, packages)
}
