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

// Cargo storage subsystem methods have been modularized into:
// - cargo_store.go: CargoStore type, DB delegations, and shared sanitization / removal specs
// - cargo_crate.go: Crate lifecycle, search, catalog paging, and details
// - cargo_version.go: Version publications, yank/unyank, review rollback, and deletion
// - cargo_member.go: Access levels, memberships, invitations, and permissions
