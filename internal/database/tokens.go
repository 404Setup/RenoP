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

// Token database facade.
// AccessToken operations are modularized into:
// - token_store.go: TokenStore struct, constants, cache updates, and JSON escaping helpers.
// - token_lifecycle.go: Token queries, creation, updates, and transaction handlers.
// - token_retire.go: Cascading deletion, account retirement, and personal data erasure.
// - token_rename.go: Cascading username renaming across all subsystem entities.

// GetTokenByName looks up an access token by username.
func (db *DB) GetTokenByName(name string) (*core.AccessToken, error) {
	return db.Token().GetByName(name)
}

// GetTokenBySecret looks up an access token by an API secret.
func (db *DB) GetTokenBySecret(secret string) (*core.AccessToken, error) {
	return db.Token().GetBySecret(secret)
}

// SaveToken persists an AccessToken record.
func (db *DB) SaveToken(token *core.AccessToken) error {
	return db.Token().Save(token)
}

// UpdateToken applies one mutation to the latest persisted token while holding the account write lock.
func (db *DB) UpdateToken(name string, updateFn func(*core.AccessToken)) error {
	return db.Token().Update(name, updateFn)
}

// CreateToken inserts a new account and immutable profile atomically without replacing an existing username.
func (db *DB) CreateToken(token *core.AccessToken, nickname string, changedAt int64) error {
	return db.Token().Create(token, nickname, changedAt)
}

// DeleteToken removes an account and cascades deletions across resources and memberships.
func (db *DB) DeleteToken(name string) error {
	return db.Token().Delete(name)
}

// RetireAccount permanently reserves an account identity and removes its credentials and memberships.
func (db *DB) RetireAccount(name string, retiredAt int64) error {
	return db.Token().Retire(name, retiredAt)
}

// RetireAccountWithErasure permanently reserves an account identity and erases audit/traffic personal data.
func (db *DB) RetireAccountWithErasure(name string, retiredAt int64) error {
	return db.Token().RetireWithErasure(name, retiredAt)
}

// RenameToken changes an account username and updates references across memberships, audit logs, and packages.
func (db *DB) RenameToken(oldName, newName string, token *core.AccessToken) error {
	return db.Token().Rename(oldName, newName, token)
}

// CountTokens returns the total count of non-deleted tokens.
func (db *DB) CountTokens() (uint64, error) {
	return db.Token().Count()
}

// GetAllTokens loads all access tokens and refreshes local caches.
func (db *DB) GetAllTokens() ([]*core.AccessToken, error) {
	return db.Token().GetAll()
}

// SearchTokenNames returns a bounded, index-friendly prefix match without
// loading token secrets or permission data into the autocomplete request path.
func (db *DB) SearchTokenNames(prefix string, limit int, now int64, includePrivate bool) ([]string, error) {
	return db.Token().SearchNames(prefix, limit, now, includePrivate)
}
