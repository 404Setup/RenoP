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
	"fmt"
	"slices"
	"strings"
)

func initRepositorySettingsTable(db *sql.DB, mysql bool) error {
	textType := "TEXT"
	if mysql {
		textType = "MEDIUMTEXT"
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS repository_settings (
		id INT PRIMARY KEY, payload ` + textType + ` NOT NULL
	);`)
	return err
}

func initPackageDeprecationTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS package_deprecations (
		id VARCHAR(64) PRIMARY KEY,
		format VARCHAR(16) NOT NULL,
		repository VARCHAR(255) NOT NULL,
		package_key TEXT NOT NULL,
		deprecated_at BIGINT NOT NULL
	);`)
	return err
}

func initDockerImageBlobTables(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS docker_image_blobs (
		repository VARCHAR(64) NOT NULL,
		image_name VARCHAR(255) NOT NULL,
		manifest_digest VARCHAR(128) NOT NULL,
		blob_digest VARCHAR(128) NOT NULL,
		PRIMARY KEY (repository, image_name, manifest_digest, blob_digest)
	);`)
	return err
}

func initGitHubIdentityTables(db *sql.DB) error {
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS oauth_identities (
			identity_hash VARCHAR(64) PRIMARY KEY, provider_id VARCHAR(32) NOT NULL,
			subject VARCHAR(255) NOT NULL, authority VARCHAR(64) NOT NULL,
			user_id VARCHAR(36) NOT NULL, login VARCHAR(255) NOT NULL, namespaces_json TEXT NOT NULL, authorized_at BIGINT NOT NULL,
			UNIQUE (user_id, provider_id)
		);`,
		`CREATE TABLE IF NOT EXISTS github_identities (
			github_user_id BIGINT PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL UNIQUE,
			github_login VARCHAR(39) NOT NULL,
			authorized_at BIGINT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS github_principals (
			user_id VARCHAR(36) NOT NULL,
			principal_type VARCHAR(16) NOT NULL,
			github_principal_id BIGINT NOT NULL,
			github_login VARCHAR(39) NOT NULL,
			authorized_at BIGINT NOT NULL,
			PRIMARY KEY (user_id, principal_type, github_principal_id)
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initAccountSecurityTables(db *sql.DB, mysql bool) error {
	registrationText := "TEXT"
	if mysql {
		registrationText = "MEDIUMTEXT"
	}
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS user_mfa (
			user_id VARCHAR(36) PRIMARY KEY, secret TEXT NOT NULL, revision VARCHAR(36) NOT NULL,
			passkey_enabled INT NOT NULL, last_step BIGINT NOT NULL,
			window_start BIGINT NOT NULL, failures INT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS account_ip_bans (
			user_id VARCHAR(36) NOT NULL, ip VARCHAR(45) NOT NULL,
			PRIMARY KEY (user_id, ip)
		);`,
		`CREATE TABLE IF NOT EXISTS user_account_security (
			user_id VARCHAR(36) PRIMARY KEY,
			email VARCHAR(254) NULL UNIQUE,
			password_login_enabled INT NOT NULL DEFAULT 1,
			updated_at BIGINT NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS user_email_addresses (
			email VARCHAR(254) PRIMARY KEY, user_id VARCHAR(36) NOT NULL,
			retained INT NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS user_primary_email_history (
			user_id VARCHAR(36) NOT NULL, email VARCHAR(254) NOT NULL, expires_at BIGINT NOT NULL,
			PRIMARY KEY (user_id, email)
		);`,
		`CREATE TABLE IF NOT EXISTS user_password_resets (
            email VARCHAR(254) PRIMARY KEY, user_id VARCHAR(36) NOT NULL,
            code_hash CHAR(64) NOT NULL, credential_hash CHAR(64) NOT NULL,
            security_updated_at BIGINT NOT NULL, attempts INT NOT NULL,
            created_at BIGINT NOT NULL, expires_at BIGINT NOT NULL
        );`,
		`CREATE TABLE IF NOT EXISTS user_email_logins (
            email VARCHAR(254) PRIMARY KEY, user_id VARCHAR(36) NOT NULL,
            code_hash CHAR(64) NOT NULL, attempts INT NOT NULL,
            created_at BIGINT NOT NULL, expires_at BIGINT NOT NULL
        );`,
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS account_registrations (
			id_hash CHAR(64) PRIMARY KEY, ip_hash CHAR(64) NOT NULL, provider_key VARCHAR(128) NOT NULL,
			email VARCHAR(254) NOT NULL, code_hash VARCHAR(64) NOT NULL, profile_json %s NOT NULL, attempts INT NOT NULL,
			created_at BIGINT NOT NULL, expires_at BIGINT NOT NULL, cooldown_until BIGINT NOT NULL
		);`, registrationText),
		`CREATE TABLE IF NOT EXISTS registration_ips (ip_hash CHAR(64) PRIMARY KEY, used BIGINT NOT NULL,
			period_start BIGINT NOT NULL, expires_at BIGINT NOT NULL);`,
		`CREATE TABLE IF NOT EXISTS user_email_changes (
			user_id VARCHAR(36) PRIMARY KEY, email VARCHAR(254) NOT NULL,
			code_hash CHAR(64) NOT NULL, snapshot CHAR(64) NOT NULL, session_hash CHAR(64) NOT NULL,
			attempts INT NOT NULL, created_at BIGINT NOT NULL, expires_at BIGINT NOT NULL,
			is_alias INT NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS user_recovery_codes (
			user_id VARCHAR(36) NOT NULL,
			selector_hash CHAR(64) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at BIGINT NOT NULL,
			used_at BIGINT NOT NULL DEFAULT 0,
			PRIMARY KEY (user_id, selector_hash)
		);`,
		`CREATE TABLE IF NOT EXISTS user_api_tokens (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL,
			name VARCHAR(80) NOT NULL,
			secret_hash CHAR(64) NOT NULL UNIQUE,
			scopes_json TEXT NOT NULL,
			created_at BIGINT NOT NULL,
			expires_at BIGINT NULL,
			disabled INT NOT NULL DEFAULT 0,
			UNIQUE (user_id, name)
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initDownloadStatisticsTables(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS download_statistics (
		id CHAR(64) PRIMARY KEY,
		user_id VARCHAR(36) NOT NULL,
		username VARCHAR(255) NOT NULL,
		repository VARCHAR(64) NOT NULL,
		format VARCHAR(32) NOT NULL,
		namespace VARCHAR(253) NOT NULL,
		package_name VARCHAR(512) NOT NULL,
		version VARCHAR(255) NOT NULL,
		download_count BIGINT NOT NULL DEFAULT 0,
		download_bytes BIGINT NOT NULL DEFAULT 0,
		updated_at BIGINT NOT NULL
	);`); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS download_statistics_daily (
		id CHAR(64) PRIMARY KEY,
		day_ts BIGINT NOT NULL,
		user_id VARCHAR(36) NOT NULL,
		username VARCHAR(255) NOT NULL,
		repository VARCHAR(64) NOT NULL,
		format VARCHAR(32) NOT NULL,
		namespace VARCHAR(253) NOT NULL,
		package_name VARCHAR(512) NOT NULL,
		version VARCHAR(255) NOT NULL,
		download_count BIGINT NOT NULL DEFAULT 0,
		download_bytes BIGINT NOT NULL DEFAULT 0,
		updated_at BIGINT NOT NULL
	);`); err != nil {
		return err
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS statistics_migrations (
		id VARCHAR(64) PRIMARY KEY,
		migrated_rows BIGINT NOT NULL DEFAULT 0,
		migrated_at BIGINT NOT NULL DEFAULT 0
	);`)
	return err
}

func initSuperTeamTables(db *sql.DB) error {
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS super_teams (
			prefix VARCHAR(64) PRIMARY KEY,
			name VARCHAR(320) NOT NULL,
			description VARCHAR(2048) NOT NULL,
			website_url VARCHAR(2048) NOT NULL DEFAULT '',
			github_url VARCHAR(2048) NOT NULL DEFAULT '',
			discord_url VARCHAR(2048) NOT NULL DEFAULT '',
			custom_link_name VARCHAR(160) NOT NULL DEFAULT '',
			custom_link_url VARCHAR(2048) NOT NULL DEFAULT '',
			created_by VARCHAR(36) NOT NULL,
			created_by_name VARCHAR(255) NOT NULL,
			created_at BIGINT NOT NULL,
			updated_at BIGINT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS super_team_members (
			team_prefix VARCHAR(64) NOT NULL,
			user_id VARCHAR(36) NOT NULL,
			role_level INT NOT NULL,
			public_visible INT NOT NULL DEFAULT 1,
			added_at BIGINT NOT NULL,
			PRIMARY KEY (team_prefix, user_id)
		);`,
		`CREATE TABLE IF NOT EXISTS super_team_invitations (
			id CHAR(36) PRIMARY KEY,
			team_prefix VARCHAR(64) NOT NULL,
			inviter_id VARCHAR(36) NOT NULL,
			recipient_id VARCHAR(36) NOT NULL,
			role_level INT NOT NULL,
			created_at BIGINT NOT NULL,
			expires_at BIGINT NOT NULL,
			UNIQUE (team_prefix, recipient_id)
		);`,
		`CREATE TABLE IF NOT EXISTS user_super_team_limits (
			user_id VARCHAR(36) PRIMARY KEY,
			create_limit INT NOT NULL DEFAULT -1,
			join_limit INT NOT NULL DEFAULT -1,
			updated_at BIGINT NOT NULL
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initPublicationQuotaTables(db *sql.DB) error {
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS publication_quota_overrides (
			owner_type VARCHAR(16) NOT NULL,
			owner_key VARCHAR(64) NOT NULL,
			file_limit BIGINT NOT NULL DEFAULT -1,
			byte_limit BIGINT NOT NULL DEFAULT -1,
			publication_limit BIGINT NOT NULL DEFAULT -1,
			quota_period VARCHAR(8) NOT NULL DEFAULT '',
			unlimited INT NOT NULL DEFAULT -1,
			updated_at BIGINT NOT NULL,
			PRIMARY KEY (owner_type, owner_key)
		);`,
		`CREATE TABLE IF NOT EXISTS publication_quota_usage (
			owner_type VARCHAR(16) NOT NULL,
			owner_key VARCHAR(64) NOT NULL,
			period_start BIGINT NOT NULL,
			files_used BIGINT NOT NULL DEFAULT 0,
			bytes_used BIGINT NOT NULL DEFAULT 0,
			publications_used BIGINT NOT NULL DEFAULT 0,
			updated_at BIGINT NOT NULL,
			PRIMARY KEY (owner_type, owner_key, period_start)
		);`,
		`CREATE TABLE IF NOT EXISTS publication_quota_reservations (
			id CHAR(36) PRIMARY KEY,
			owner_type VARCHAR(16) NOT NULL,
			owner_key VARCHAR(64) NOT NULL,
			period_start BIGINT NOT NULL,
			files_reserved BIGINT NOT NULL,
			bytes_reserved BIGINT NOT NULL,
			publications_reserved BIGINT NOT NULL,
			expires_at BIGINT NOT NULL,
			created_at BIGINT NOT NULL
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initTrafficQuotaTables(db *sql.DB, payloadTypes ...string) error {
	payloadType := "TEXT"
	if len(payloadTypes) > 0 {
		payloadType = payloadTypes[0]
	}
	tables := [...]string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS traffic_subjects (subject VARCHAR(255) PRIMARY KEY, payload %s NOT NULL);`, payloadType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS traffic_reset_cards (id VARCHAR(64) PRIMARY KEY, code_hash VARCHAR(64) NOT NULL, owner_id VARCHAR(36) NOT NULL, payload %s NOT NULL, expires_at BIGINT NOT NULL, used_at BIGINT NOT NULL);`, payloadType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS traffic_deduction_logs (id VARCHAR(64) PRIMARY KEY, payload %s NOT NULL, created_at BIGINT NOT NULL);`, payloadType),
		`CREATE TABLE IF NOT EXISTS traffic_quota_user_overrides (
			username VARCHAR(255) PRIMARY KEY,
			hourly_limit_bytes BIGINT NOT NULL DEFAULT -1,
			daily_limit_bytes BIGINT NOT NULL DEFAULT -1,
			monthly_limit_bytes BIGINT NOT NULL DEFAULT -1,
			hourly_enabled INT NOT NULL DEFAULT -1,
			daily_enabled INT NOT NULL DEFAULT -1,
			monthly_enabled INT NOT NULL DEFAULT -1,
			recovery_amount_bytes BIGINT NOT NULL DEFAULT -1,
			recovery_interval_s BIGINT NOT NULL DEFAULT -1,
			unlimited INT NOT NULL DEFAULT 0,
			updated_at BIGINT NOT NULL
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initIPQueryTables(db *sql.DB) error {
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS ip_query_cache (
			vendor VARCHAR(64) NOT NULL,
			ip VARCHAR(64) NOT NULL,
			country VARCHAR(128) NOT NULL DEFAULT '',
			country_code VARCHAR(16) NOT NULL DEFAULT '',
			region VARCHAR(128) NOT NULL DEFAULT '',
			city VARCHAR(128) NOT NULL DEFAULT '',
			isp VARCHAR(255) NOT NULL DEFAULT '',
			created_at BIGINT NOT NULL,
			expires_at BIGINT NOT NULL,
			PRIMARY KEY (vendor, ip)
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initNPMTables(db *sql.DB) error {
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS npm_packages (
			repository VARCHAR(64) NOT NULL,
			package_name VARCHAR(214) NOT NULL,
			description TEXT NOT NULL,
			publisher VARCHAR(255) NOT NULL,
			latest_version VARCHAR(128) NOT NULL,
			super_team_prefix VARCHAR(64) NOT NULL DEFAULT '',
			private INT NOT NULL DEFAULT 0,
			archived INT NOT NULL DEFAULT 0,
			mirrored INT NOT NULL DEFAULT 0,
			publish_enabled INT NOT NULL DEFAULT 1,
			revision BIGINT NOT NULL DEFAULT 1,
			created_at BIGINT NOT NULL,
			updated_at BIGINT NOT NULL,
			PRIMARY KEY (repository, package_name)
		);`,
		`CREATE TABLE IF NOT EXISTS npm_versions (
			repository VARCHAR(64) NOT NULL,
			package_name VARCHAR(214) NOT NULL,
			version VARCHAR(128) NOT NULL,
			manifest_json TEXT NOT NULL,
			publisher VARCHAR(255) NOT NULL,
			tarball_path VARCHAR(1024) NOT NULL,
			pnpr_path VARCHAR(1024) NOT NULL DEFAULT '',
			shasum CHAR(40) NOT NULL,
			integrity VARCHAR(255) NOT NULL,
			size BIGINT NOT NULL DEFAULT 0,
			tar_shasum CHAR(40) NOT NULL DEFAULT '',
			tar_integrity VARCHAR(255) NOT NULL DEFAULT '',
			tar_size BIGINT NOT NULL DEFAULT 0,
			zst_size BIGINT NOT NULL DEFAULT 0,
			pnpr_ready INT NOT NULL DEFAULT 0,
			signed INT NOT NULL DEFAULT 0,
			upstream_tarball VARCHAR(2048) NOT NULL DEFAULT '',
			upstream_is_pnpr INT NOT NULL DEFAULT 0,
			deprecated TEXT NOT NULL,
			unpublished INT NOT NULL DEFAULT 0,
			mirrored INT NOT NULL DEFAULT 0,
			created_at BIGINT NOT NULL,
			PRIMARY KEY (repository, package_name, version)
		);`,
		`CREATE TABLE IF NOT EXISTS npm_dist_tags (
			repository VARCHAR(64) NOT NULL,
			package_name VARCHAR(214) NOT NULL,
			tag VARCHAR(128) NOT NULL,
			version VARCHAR(128) NOT NULL,
			updated_at BIGINT NOT NULL,
			PRIMARY KEY (repository, package_name, tag)
		);`,
		`CREATE TABLE IF NOT EXISTS npm_members (
			repository VARCHAR(64) NOT NULL,
			package_name VARCHAR(214) NOT NULL,
			username VARCHAR(255) NOT NULL,
			user_id VARCHAR(36) NULL,
			permission_level INT NOT NULL,
			added_at BIGINT NOT NULL,
			PRIMARY KEY (repository, package_name, username),
			UNIQUE (repository, package_name, user_id)
		);`,
		`CREATE TABLE IF NOT EXISTS npm_invitations (
			id CHAR(36) PRIMARY KEY,
			repository VARCHAR(64) NOT NULL,
			package_name VARCHAR(214) NOT NULL,
			inviter VARCHAR(255) NOT NULL,
			recipient VARCHAR(255) NOT NULL,
			permission_level INT NOT NULL,
			created_at BIGINT NOT NULL,
			UNIQUE (repository, package_name, recipient)
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initMavenTables(db *sql.DB, readmeColumnDefinition, versionColumnDefinition string) error {
	if readmeColumnDefinition == "" {
		readmeColumnDefinition = "TEXT NOT NULL"
	}
	if versionColumnDefinition == "" {
		versionColumnDefinition = "VARCHAR(255) NOT NULL"
	}
	tables := [...]string{
		`CREATE TABLE IF NOT EXISTS maven_domains (
			repository VARCHAR(64) NOT NULL,
			domain VARCHAR(253) NOT NULL,
			verification_type VARCHAR(16) NOT NULL,
			verification_host VARCHAR(253) NOT NULL,
			verification_code VARCHAR(128) NOT NULL,
			super_team_prefix VARCHAR(64) NOT NULL DEFAULT '',
			verified INT NOT NULL DEFAULT 0,
			created_at BIGINT NOT NULL,
			verified_at BIGINT NOT NULL DEFAULT 0,
			last_check_at BIGINT NOT NULL DEFAULT 0,
			closed_at BIGINT NOT NULL DEFAULT 0,
			release_at BIGINT NOT NULL DEFAULT 0,
			claim_status VARCHAR(32) NOT NULL DEFAULT '',
			claim_verified_at BIGINT NOT NULL DEFAULT 0,
			provider_type VARCHAR(16) NOT NULL DEFAULT '',
			provider_id VARCHAR(32) NOT NULL DEFAULT '',
			health_status VARCHAR(16) NOT NULL DEFAULT '',
			health_checked_at BIGINT NOT NULL DEFAULT 0,
			health_next_check_at BIGINT NOT NULL DEFAULT 0,
			health_expires_at BIGINT NOT NULL DEFAULT 0,
			health_locked_at BIGINT NOT NULL DEFAULT 0,
			health_release_at BIGINT NOT NULL DEFAULT 0,
			health_lock_reason VARCHAR(16) NOT NULL DEFAULT '',
			PRIMARY KEY (repository, domain)
		);`,
		`CREATE TABLE IF NOT EXISTS maven_domain_members (
			repository VARCHAR(64) NOT NULL,
			domain VARCHAR(253) NOT NULL,
			username VARCHAR(255) NOT NULL,
			user_id VARCHAR(36) NULL,
			permission_level INT NOT NULL,
			added_at BIGINT NOT NULL,
			PRIMARY KEY (repository, domain, username),
			UNIQUE (repository, domain, user_id)
		);`,
		`CREATE TABLE IF NOT EXISTS maven_domain_invitations (
			id CHAR(36) PRIMARY KEY,
			repository VARCHAR(64) NOT NULL,
			domain VARCHAR(253) NOT NULL,
			inviter VARCHAR(255) NOT NULL,
			recipient VARCHAR(255) NOT NULL,
			permission_level INT NOT NULL,
			created_at BIGINT NOT NULL,
			UNIQUE (repository, domain, recipient)
		);`,
		`CREATE TABLE IF NOT EXISTS maven_artifacts (
			repository VARCHAR(64) NOT NULL,
			domain VARCHAR(253) NOT NULL,
			group_id VARCHAR(253) NOT NULL,
			artifact_id VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			readme ` + readmeColumnDefinition + `,
			publisher VARCHAR(255) NOT NULL,
			latest_version VARCHAR(255) NOT NULL,
			super_team_prefix VARCHAR(64) NOT NULL DEFAULT '',
			mirrored INT NOT NULL DEFAULT 0,
			created_at BIGINT NOT NULL,
			updated_at BIGINT NOT NULL,
			reclaim_hold_at BIGINT NOT NULL DEFAULT 0,
			PRIMARY KEY (repository, group_id, artifact_id)
		);`,
		`CREATE TABLE IF NOT EXISTS maven_versions (
			repository VARCHAR(64) NOT NULL,
			group_id VARCHAR(253) NOT NULL,
			artifact_id VARCHAR(255) NOT NULL,
			version ` + versionColumnDefinition + `,
			publisher VARCHAR(255) NOT NULL,
			size BIGINT NOT NULL DEFAULT 0,
			mirrored INT NOT NULL DEFAULT 0,
			created_at BIGINT NOT NULL,
			PRIMARY KEY (repository, group_id, artifact_id, version)
		);`,
		`CREATE TABLE IF NOT EXISTS maven_repository_upgrades (
			repository VARCHAR(64) PRIMARY KEY,
			completed_at BIGINT NOT NULL
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

func initNetworkTrafficTables(db *sql.DB) error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS network_traffic_totals (
			id VARCHAR(32) PRIMARY KEY,
			inbound_bytes BIGINT NOT NULL DEFAULT 0,
			outbound_bytes BIGINT NOT NULL DEFAULT 0,
			total_connections BIGINT NOT NULL DEFAULT 0,
			updated_at BIGINT NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS network_traffic_daily (
			day_ts BIGINT PRIMARY KEY,
			inbound_bytes BIGINT NOT NULL DEFAULT 0,
			outbound_bytes BIGINT NOT NULL DEFAULT 0,
			total_connections BIGINT NOT NULL DEFAULT 0,
			updated_at BIGINT NOT NULL DEFAULT 0
		);`,
	}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}
	return nil
}

type Dialect interface {
	Name() string
	InitTables(db *sql.DB) error
	UpsertTokenQuery() string
	UpsertSessionQuery() string
	UpsertGPGPublicKeyQuery() string
	UpsertGPGSignatureQuery() string
	Rebind(query string) string
}

type SchemaMigration struct {
	Name       string
	Query      string
	MySQLQuery string
}

var sharedIndexMigrations = []SchemaMigration{
	{Name: "idx_traffic_cards_code", Query: "CREATE INDEX IF NOT EXISTS idx_traffic_cards_code ON traffic_reset_cards(code_hash, owner_id);"},
	{Name: "idx_traffic_cards_owner", Query: "CREATE INDEX IF NOT EXISTS idx_traffic_cards_owner ON traffic_reset_cards(owner_id, used_at, expires_at);"},
	{Name: "idx_traffic_logs_created", Query: "CREATE INDEX IF NOT EXISTS idx_traffic_logs_created ON traffic_deduction_logs(created_at);"},
	{Name: "idx_audit_logs_initiator_time", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_initiator_time ON audit_logs(initiator, created_at);"},
	{Name: "idx_audit_logs_kind_time", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_kind_time ON audit_logs(kind, created_at, id);"},
	{Name: "idx_audit_logs_action_time", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_action_time ON audit_logs(action, created_at);"},
	{Name: "idx_audit_logs_trigger_time", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_trigger_time ON audit_logs(trigger_source, created_at);"},
	{Name: "idx_sessions_username", Query: "CREATE INDEX IF NOT EXISTS idx_sessions_username ON sessions(username);"},
	{Name: "idx_account_ip_bans_ip", Query: "CREATE INDEX IF NOT EXISTS idx_account_ip_bans_ip ON account_ip_bans(ip);"},
	{Name: "idx_user_email_addresses_owner", Query: "CREATE INDEX IF NOT EXISTS idx_user_email_addresses_owner ON user_email_addresses(user_id);"},
	{Name: "idx_primary_email_history_expiry", Query: "CREATE INDEX IF NOT EXISTS idx_primary_email_history_expiry ON user_primary_email_history(expires_at, user_id);"},
	{Name: "idx_sessions_last_active", Query: "CREATE INDEX IF NOT EXISTS idx_sessions_last_active ON sessions(last_active);"},
	{Name: "idx_sessions_user_public", Query: "CREATE INDEX IF NOT EXISTS idx_sessions_user_public ON sessions(username, public_id);"},
	{Name: "idx_tokens_expires_at", Query: "CREATE INDEX IF NOT EXISTS idx_tokens_expires_at ON tokens(expires_at) WHERE expires_at IS NOT NULL;"},
	{Name: "idx_tokens_email_retention", Query: "CREATE INDEX IF NOT EXISTS idx_tokens_email_retention ON tokens(email_released_at, deleted_at, name);"},
	{Name: "idx_tokens_audit_retention", Query: "CREATE INDEX IF NOT EXISTS idx_tokens_audit_retention ON tokens(audit_purged_at, deleted_at, name);"},
	{Name: "idx_package_deprecations_repository", Query: "CREATE INDEX IF NOT EXISTS idx_package_deprecations_repository ON package_deprecations(format, repository);"},
	{Name: "idx_resource_locks_package", Query: "CREATE INDEX IF NOT EXISTS idx_resource_locks_package ON resource_locks(package_id);"},
	{Name: "idx_resource_locks_repository", Query: "CREATE INDEX IF NOT EXISTS idx_resource_locks_repository ON resource_locks(repository);"},
	{Name: "idx_resource_locks_visibility", Query: "CREATE INDEX IF NOT EXISTS idx_resource_locks_visibility ON resource_locks(format, repository, mode, version);"},
	{Name: "idx_fido_username", Query: "CREATE INDEX IF NOT EXISTS idx_fido_username ON fido_devices(username);"},
	{Name: "idx_fido_credential_id", Query: "CREATE INDEX IF NOT EXISTS idx_fido_credential_id ON fido_devices(credential_id);"},
	{Name: "idx_gpg_alias_fingerprint", Query: "CREATE INDEX IF NOT EXISTS idx_gpg_alias_fingerprint ON gpg_key_aliases(fingerprint);"},
	{Name: "idx_gpg_alias_identifier", Query: "CREATE INDEX IF NOT EXISTS idx_gpg_alias_identifier ON gpg_key_aliases(identifier);"},
	{Name: "idx_user_gpg_username", Query: "CREATE INDEX IF NOT EXISTS idx_user_gpg_username ON user_gpg_keys(username);"},
	{Name: "idx_gpg_signatures_repository", Query: "CREATE INDEX IF NOT EXISTS idx_gpg_signatures_repository ON gpg_signatures(repository);"},
	{Name: "idx_gpg_releases_user_time", Query: "CREATE INDEX IF NOT EXISTS idx_gpg_releases_user_time ON gpg_releases(uploader, created_at DESC);"},
	{Name: "idx_gpg_releases_queue", Query: "CREATE INDEX IF NOT EXISTS idx_gpg_releases_queue ON gpg_releases(status, created_at);"},
	{Name: "idx_gpg_releases_cleanup", Query: "CREATE INDEX IF NOT EXISTS idx_gpg_releases_cleanup ON gpg_releases(cleanup_pending, updated_at);"},
	{Name: "idx_audit_logs_user_time", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_user_time ON audit_logs(username, created_at DESC);"},
	{Name: "idx_audit_logs_user_id", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(username, id DESC);"},
	{Name: "idx_audit_logs_operator", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_operator ON audit_logs(operator);"},
	{Name: "idx_audit_logs_created_at", Query: "CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);"},
	{Name: "idx_user_messages_recipient_time", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_recipient_time ON user_messages(recipient, created_at DESC, id DESC);"},
	{Name: "idx_user_messages_recipient_session_time", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_recipient_session_time ON user_messages(recipient, session_id, created_at DESC, id DESC);"},
	{Name: "idx_user_messages_unread", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_unread ON user_messages(recipient, read_at, expires_at);"},
	{Name: "idx_user_messages_read_session", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_read_session ON user_messages(recipient, read_at, session_id, expires_at);"},
	{Name: "idx_user_messages_recipient_session_unread", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_recipient_session_unread ON user_messages(recipient, session_id, read_at, expires_at);"},
	{Name: "idx_user_messages_action", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_action ON user_messages(action_kind, action_status, expires_at);"},
	{Name: "idx_cargo_packages_search", Query: "CREATE INDEX IF NOT EXISTS idx_cargo_packages_search ON cargo_packages(repository, archived, normalized_name);"},
	{Name: "idx_cargo_versions_package", Query: "CREATE INDEX IF NOT EXISTS idx_cargo_versions_package ON cargo_versions(repository, normalized_name, created_at DESC);"},
	{Name: "idx_cargo_members_user", Query: "CREATE INDEX IF NOT EXISTS idx_cargo_members_user ON cargo_members(username, repository);"},
	{Name: "idx_cargo_invitations_recipient", Query: "CREATE INDEX IF NOT EXISTS idx_cargo_invitations_recipient ON cargo_invitations(recipient, created_at);"},
	{Name: "idx_docker_tags_repo_img", Query: "CREATE INDEX IF NOT EXISTS idx_docker_tags_repo_img ON docker_tags(repository, image_name, updated_at DESC);"},
	{Name: "idx_docker_tags_digest", Query: "CREATE INDEX IF NOT EXISTS idx_docker_tags_digest ON docker_tags(repository, digest);"},
	{Name: "idx_docker_manifests_repo_img", Query: "CREATE INDEX IF NOT EXISTS idx_docker_manifests_repo_img ON docker_manifests(repository, image_name);"},
	{Name: "idx_docker_images_search", Query: "CREATE INDEX IF NOT EXISTS idx_docker_images_search ON docker_images(repository, image_name);"},
	{Name: "idx_docker_blobs_repo", Query: "CREATE INDEX IF NOT EXISTS idx_docker_blobs_repo ON docker_blobs(repository, digest);"},
	{Name: "idx_docker_members_user", Query: "CREATE INDEX IF NOT EXISTS idx_docker_members_user ON docker_members(username, repository);"},
	{Name: "idx_docker_invitations_recipient", Query: "CREATE INDEX IF NOT EXISTS idx_docker_invitations_recipient ON docker_invitations(recipient, created_at);"},
	{Name: "idx_npm_packages_search", Query: "CREATE INDEX IF NOT EXISTS idx_npm_packages_search ON npm_packages(repository, archived, package_name);"},
	{Name: "idx_npm_versions_package", Query: "CREATE INDEX IF NOT EXISTS idx_npm_versions_package ON npm_versions(repository, package_name, created_at DESC);"},
	{Name: "idx_npm_tags_package", Query: "CREATE INDEX IF NOT EXISTS idx_npm_tags_package ON npm_dist_tags(repository, package_name);"},
	{Name: "idx_npm_members_user", Query: "CREATE INDEX IF NOT EXISTS idx_npm_members_user ON npm_members(username, repository);"},
	{Name: "idx_npm_invitations_recipient", Query: "CREATE INDEX IF NOT EXISTS idx_npm_invitations_recipient ON npm_invitations(recipient, created_at);"},
	{Name: "idx_download_statistics_user", Query: "CREATE INDEX IF NOT EXISTS idx_download_statistics_user ON download_statistics(user_id, repository);"},
	{Name: "idx_download_statistics_repository", Query: "CREATE INDEX IF NOT EXISTS idx_download_statistics_repository ON download_statistics(repository, format);"},
	{Name: "idx_download_statistics_namespace", Query: "CREATE INDEX IF NOT EXISTS idx_download_statistics_namespace ON download_statistics(repository, namespace);"},
	{Name: "idx_download_statistics_package", Query: "CREATE INDEX IF NOT EXISTS idx_download_statistics_package ON download_statistics(repository, package_name);"},
	{Name: "idx_dl_stats_daily_day", Query: "CREATE INDEX IF NOT EXISTS idx_dl_stats_daily_day ON download_statistics_daily(day_ts, repository);"},
	{Name: "idx_dl_stats_daily_repo", Query: "CREATE INDEX IF NOT EXISTS idx_dl_stats_daily_repo ON download_statistics_daily(repository, format, day_ts);"},
	{Name: "idx_dl_stats_daily_user", Query: "CREATE INDEX IF NOT EXISTS idx_dl_stats_daily_user ON download_statistics_daily(user_id, day_ts);"},
	{Name: "idx_dl_stats_daily_pkg", Query: "CREATE INDEX IF NOT EXISTS idx_dl_stats_daily_pkg ON download_statistics_daily(repository, package_name, day_ts);"},
	{Name: "idx_super_teams_creator", Query: "CREATE INDEX IF NOT EXISTS idx_super_teams_creator ON super_teams(created_by, prefix);"},
	{Name: "idx_super_team_members_user", Query: "CREATE INDEX IF NOT EXISTS idx_super_team_members_user ON super_team_members(user_id, team_prefix);"},
	{Name: "idx_super_team_invitations_recipient", Query: "CREATE INDEX IF NOT EXISTS idx_super_team_invitations_recipient ON super_team_invitations(recipient_id, expires_at);"},
	{Name: "idx_cargo_packages_super_team", Query: "CREATE INDEX IF NOT EXISTS idx_cargo_packages_super_team ON cargo_packages(super_team_prefix, repository);"},
	{Name: "idx_docker_images_super_team", Query: "CREATE INDEX IF NOT EXISTS idx_docker_images_super_team ON docker_images(super_team_prefix, repository);"},
	{Name: "idx_npm_packages_super_team", Query: "CREATE INDEX IF NOT EXISTS idx_npm_packages_super_team ON npm_packages(super_team_prefix, repository);"},
	{Name: "idx_maven_domains_super_team", Query: "CREATE INDEX IF NOT EXISTS idx_maven_domains_super_team ON maven_domains(super_team_prefix, domain);"},
	{Name: "idx_maven_artifacts_super_team", Query: "CREATE INDEX IF NOT EXISTS idx_maven_artifacts_super_team ON maven_artifacts(super_team_prefix, repository);"},
	{Name: "idx_native_resources_repository", Query: "CREATE INDEX IF NOT EXISTS idx_native_resources_repository ON native_resources(repository, name);"},
	{Name: "idx_native_members_user", Query: "CREATE INDEX IF NOT EXISTS idx_native_members_user ON native_members(user_id, resource_id);"},
	{Name: "idx_native_artifacts_resource", Query: "CREATE INDEX IF NOT EXISTS idx_native_artifacts_resource ON native_artifacts(resource_id, version);"},
	{Name: "idx_native_artifacts_visibility", Query: "CREATE INDEX IF NOT EXISTS idx_native_artifacts_visibility ON native_artifacts(published, resource_id);"},
	{Name: "idx_native_artifacts_repository", Query: "CREATE INDEX IF NOT EXISTS idx_native_artifacts_repository ON native_artifacts(repository);"},
	{Name: "idx_review_tasks_team", Query: "CREATE INDEX IF NOT EXISTS idx_review_tasks_team ON review_tasks(review_team_prefix, status, kind, created_at);"},
	{Name: "idx_review_tasks_requester", Query: "CREATE INDEX IF NOT EXISTS idx_review_tasks_requester ON review_tasks(requested_by_id, status, created_at);"},
	{Name: "idx_review_task_files_task", Query: "CREATE INDEX IF NOT EXISTS idx_review_task_files_task ON review_task_files(task_id, added_at);"},
	{Name: "idx_publication_quota_reservation_owner", Query: "CREATE INDEX IF NOT EXISTS idx_publication_quota_reservation_owner ON publication_quota_reservations(owner_type, owner_key, period_start, expires_at);"},
	{Name: "idx_publication_quota_reservation_expiry", Query: "CREATE INDEX IF NOT EXISTS idx_publication_quota_reservation_expiry ON publication_quota_reservations(expires_at);"},
	{Name: "idx_publication_quota_usage_window", Query: "CREATE INDEX IF NOT EXISTS idx_publication_quota_usage_window ON publication_quota_usage(period_start);"},
	{Name: "idx_ticket_messages_task", Query: "CREATE INDEX IF NOT EXISTS idx_ticket_messages_task ON ticket_messages(task_id, created_at);"},
}

var oauthSessionIndexMigrations = []SchemaMigration{
	{Name: "idx_sessions_oauth_subject", Query: "CREATE INDEX IF NOT EXISTS idx_sessions_oauth_subject ON sessions(oauth_provider, oauth_authority, oauth_subject_hash);"},
	{Name: "idx_sessions_oauth_sid", Query: "CREATE INDEX IF NOT EXISTS idx_sessions_oauth_sid ON sessions(oauth_provider, oauth_authority, oauth_sid_hash);"},
	{Name: "idx_oauth_revocations_scope", Query: "CREATE INDEX IF NOT EXISTS idx_oauth_revocations_scope ON oauth_revocations(provider_id, authority, issued_at);"},
	{Name: "idx_oauth_revocations_expiry", Query: "CREATE INDEX IF NOT EXISTS idx_oauth_revocations_expiry ON oauth_revocations(expires_at);"},
}

func applySharedIndexMigrations(db *sql.DB) error {
	for _, migration := range append(slices.Clip(sharedIndexMigrations), oauthSessionIndexMigrations...) {
		if _, err := db.Exec(migration.Query); err != nil {
			return fmt.Errorf("failed to apply migration %s: %w", migration.Name, err)
		}
	}
	return nil
}

var sharedColumnMigrations = []SchemaMigration{
	{Name: "sessions.environment", Query: "ALTER TABLE sessions ADD COLUMN environment VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "ip_query_cache.security_json", Query: "ALTER TABLE ip_query_cache ADD COLUMN security_json TEXT;"},
	{Name: "ip_query_cache.proxy", Query: "ALTER TABLE ip_query_cache ADD COLUMN proxy INT NOT NULL DEFAULT 0;"},
	{Name: "ip_query_cache.abuse", Query: "ALTER TABLE ip_query_cache ADD COLUMN abuse INT NOT NULL DEFAULT 0;"},
	{Name: "ip_query_cache.hosting", Query: "ALTER TABLE ip_query_cache ADD COLUMN hosting INT NOT NULL DEFAULT 0;"},
	{Name: "ip_query_cache.network", Query: "ALTER TABLE ip_query_cache ADD COLUMN network VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_subject_hash", Query: "ALTER TABLE sessions ADD COLUMN oauth_subject_hash VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_sid_hash", Query: "ALTER TABLE sessions ADD COLUMN oauth_sid_hash VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_provider", Query: "ALTER TABLE sessions ADD COLUMN oauth_provider VARCHAR(32) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_authority", Query: "ALTER TABLE sessions ADD COLUMN oauth_authority VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_subject", Query: "ALTER TABLE sessions ADD COLUMN oauth_subject VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_sid", Query: "ALTER TABLE sessions ADD COLUMN oauth_sid VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "sessions.oauth_authorized_at", Query: "ALTER TABLE sessions ADD COLUMN oauth_authorized_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "sessions.oauth_grant", Query: "ALTER TABLE sessions ADD COLUMN oauth_grant TEXT;"},
	{Name: "user_messages.session_id", Query: "ALTER TABLE user_messages ADD COLUMN session_id VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "resource_locks.reason_text", Query: "ALTER TABLE resource_locks ADD COLUMN reason_text VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "user_messages.email_processed_at", Query: "ALTER TABLE user_messages ADD COLUMN email_processed_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "audit_logs.initiator", Query: "ALTER TABLE audit_logs ADD COLUMN initiator VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "audit_logs.kind", Query: "ALTER TABLE audit_logs ADD COLUMN kind VARCHAR(16) NOT NULL DEFAULT 'audit';"},
	{Name: "audit_logs.trigger_source", Query: "ALTER TABLE audit_logs ADD COLUMN trigger_source VARCHAR(64) NOT NULL DEFAULT 'unknown';"},
	{Name: "audit_logs.severity", Query: "ALTER TABLE audit_logs ADD COLUMN severity VARCHAR(16) NOT NULL DEFAULT 'info';"},
	{Name: "sessions.login_method", Query: "ALTER TABLE sessions ADD COLUMN login_method VARCHAR(64) NOT NULL DEFAULT 'password';"},
	{Name: "fido_devices.user_present", Query: "ALTER TABLE fido_devices ADD COLUMN user_present INT NOT NULL DEFAULT 0;"},
	{Name: "fido_devices.user_verified", Query: "ALTER TABLE fido_devices ADD COLUMN user_verified INT NOT NULL DEFAULT 0;"},
	{Name: "fido_devices.backup_eligible", Query: "ALTER TABLE fido_devices ADD COLUMN backup_eligible INT NOT NULL DEFAULT 0;"},
	{Name: "fido_devices.backup_state", Query: "ALTER TABLE fido_devices ADD COLUMN backup_state INT NOT NULL DEFAULT 0;"},
	{Name: "cargo_packages.repository_url", Query: "ALTER TABLE cargo_packages ADD COLUMN repository_url VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "cargo_packages.homepage", Query: "ALTER TABLE cargo_packages ADD COLUMN homepage VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "cargo_packages.documentation", Query: "ALTER TABLE cargo_packages ADD COLUMN documentation VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "cargo_packages.readme", Query: "ALTER TABLE cargo_packages ADD COLUMN readme TEXT;", MySQLQuery: "ALTER TABLE cargo_packages ADD COLUMN readme MEDIUMTEXT;"},
	{Name: "cargo_packages.mirrored", Query: "ALTER TABLE cargo_packages ADD COLUMN mirrored INT NOT NULL DEFAULT 0;"},
	{Name: "cargo_versions.size", Query: "ALTER TABLE cargo_versions ADD COLUMN size BIGINT NOT NULL DEFAULT 0;"},
	{Name: "cargo_versions.checksum", Query: "ALTER TABLE cargo_versions ADD COLUMN checksum VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "cargo_versions.rust_version", Query: "ALTER TABLE cargo_versions ADD COLUMN rust_version VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "cargo_versions.license", Query: "ALTER TABLE cargo_versions ADD COLUMN license VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "cargo_versions.repository_url", Query: "ALTER TABLE cargo_versions ADD COLUMN repository_url VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "cargo_versions.homepage", Query: "ALTER TABLE cargo_versions ADD COLUMN homepage VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "cargo_versions.documentation", Query: "ALTER TABLE cargo_versions ADD COLUMN documentation VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "cargo_versions.mirrored", Query: "ALTER TABLE cargo_versions ADD COLUMN mirrored INT NOT NULL DEFAULT 0;"},
	{Name: "maven_artifacts.mirrored", Query: "ALTER TABLE maven_artifacts ADD COLUMN mirrored INT NOT NULL DEFAULT 0;"},
	{Name: "maven_artifacts.readme", Query: "ALTER TABLE maven_artifacts ADD COLUMN readme TEXT;", MySQLQuery: "ALTER TABLE maven_artifacts ADD COLUMN readme MEDIUMTEXT;"},
	{Name: "maven_versions.mirrored", Query: "ALTER TABLE maven_versions ADD COLUMN mirrored INT NOT NULL DEFAULT 0;"},
	{Name: "docker_images.publisher", Query: "ALTER TABLE docker_images ADD COLUMN publisher VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "docker_images.pull_count", Query: "ALTER TABLE docker_images ADD COLUMN pull_count BIGINT NOT NULL DEFAULT 0;"},
	{Name: "docker_images.private", Query: "ALTER TABLE docker_images ADD COLUMN private INT NOT NULL DEFAULT 0;"},
	{Name: "docker_images.push_enabled", Query: "ALTER TABLE docker_images ADD COLUMN push_enabled INT NOT NULL DEFAULT 1;"},
	{Name: "docker_tags.publisher", Query: "ALTER TABLE docker_tags ADD COLUMN publisher VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "docker_manifests.publisher", Query: "ALTER TABLE docker_manifests ADD COLUMN publisher VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "cargo_packages.super_team_prefix", Query: "ALTER TABLE cargo_packages ADD COLUMN super_team_prefix VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "docker_images.super_team_prefix", Query: "ALTER TABLE docker_images ADD COLUMN super_team_prefix VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "npm_packages.super_team_prefix", Query: "ALTER TABLE npm_packages ADD COLUMN super_team_prefix VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "maven_domains.super_team_prefix", Query: "ALTER TABLE maven_domains ADD COLUMN super_team_prefix VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "maven_domains.closed_at", Query: "ALTER TABLE maven_domains ADD COLUMN closed_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.release_at", Query: "ALTER TABLE maven_domains ADD COLUMN release_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.claim_status", Query: "ALTER TABLE maven_domains ADD COLUMN claim_status VARCHAR(32) NOT NULL DEFAULT '';"},
	{Name: "maven_domains.claim_verified_at", Query: "ALTER TABLE maven_domains ADD COLUMN claim_verified_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.provider_type", Query: "ALTER TABLE maven_domains ADD COLUMN provider_type VARCHAR(16) NOT NULL DEFAULT '';"},
	{Name: "maven_domains.provider_id", Query: "ALTER TABLE maven_domains ADD COLUMN provider_id VARCHAR(32) NOT NULL DEFAULT '';"},
	{Name: "maven_domains.health_status", Query: "ALTER TABLE maven_domains ADD COLUMN health_status VARCHAR(16) NOT NULL DEFAULT '';"},
	{Name: "maven_domains.health_checked_at", Query: "ALTER TABLE maven_domains ADD COLUMN health_checked_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.health_next_check_at", Query: "ALTER TABLE maven_domains ADD COLUMN health_next_check_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.health_expires_at", Query: "ALTER TABLE maven_domains ADD COLUMN health_expires_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.health_locked_at", Query: "ALTER TABLE maven_domains ADD COLUMN health_locked_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.health_release_at", Query: "ALTER TABLE maven_domains ADD COLUMN health_release_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_domains.health_lock_reason", Query: "ALTER TABLE maven_domains ADD COLUMN health_lock_reason VARCHAR(16) NOT NULL DEFAULT '';"},
	{Name: "maven_artifacts.reclaim_hold_at", Query: "ALTER TABLE maven_artifacts ADD COLUMN reclaim_hold_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "maven_artifacts.super_team_prefix", Query: "ALTER TABLE maven_artifacts ADD COLUMN super_team_prefix VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "user_profiles.locale", Query: "ALTER TABLE user_profiles ADD COLUMN locale VARCHAR(16) NOT NULL DEFAULT '';"},
	{Name: "user_profiles.is_private", Query: "ALTER TABLE user_profiles ADD COLUMN is_private INT NOT NULL DEFAULT 0;"},
	{Name: "user_profiles.website_url", Query: "ALTER TABLE user_profiles ADD COLUMN website_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "user_profiles.github_url", Query: "ALTER TABLE user_profiles ADD COLUMN github_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "user_profiles.show_github", Query: "ALTER TABLE user_profiles ADD COLUMN show_github INT NOT NULL DEFAULT 0;"},
	{Name: "user_profiles.show_gitlab", Query: "ALTER TABLE user_profiles ADD COLUMN show_gitlab INT NOT NULL DEFAULT 0;"},
	{Name: "user_profiles.discord_url", Query: "ALTER TABLE user_profiles ADD COLUMN discord_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "user_profiles.custom_link_name", Query: "ALTER TABLE user_profiles ADD COLUMN custom_link_name VARCHAR(160) NOT NULL DEFAULT '';"},
	{Name: "user_profiles.custom_link_url", Query: "ALTER TABLE user_profiles ADD COLUMN custom_link_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "super_teams.website_url", Query: "ALTER TABLE super_teams ADD COLUMN website_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "super_teams.github_url", Query: "ALTER TABLE super_teams ADD COLUMN github_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "super_teams.discord_url", Query: "ALTER TABLE super_teams ADD COLUMN discord_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "super_teams.custom_link_name", Query: "ALTER TABLE super_teams ADD COLUMN custom_link_name VARCHAR(160) NOT NULL DEFAULT '';"},
	{Name: "super_teams.custom_link_url", Query: "ALTER TABLE super_teams ADD COLUMN custom_link_url VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "super_team_members.public_visible", Query: "ALTER TABLE super_team_members ADD COLUMN public_visible INT NOT NULL DEFAULT 1;"},
	{Name: "user_api_tokens.disabled", Query: "ALTER TABLE user_api_tokens ADD COLUMN disabled INT NOT NULL DEFAULT 0;"},
	{Name: "tokens.ban_reason", Query: "ALTER TABLE tokens ADD COLUMN ban_reason VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "tokens.ban_reason_code", Query: "ALTER TABLE tokens ADD COLUMN ban_reason_code VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "tokens.banned_at", Query: "ALTER TABLE tokens ADD COLUMN banned_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "user_email_changes.is_alias", Query: "ALTER TABLE user_email_changes ADD COLUMN is_alias INT NOT NULL DEFAULT 0;"},
	{Name: "tokens.banned_until", Query: "ALTER TABLE tokens ADD COLUMN banned_until BIGINT NULL;"},
	{Name: "tokens.deleted_at", Query: "ALTER TABLE tokens ADD COLUMN deleted_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "tokens.email_released_at", Query: "ALTER TABLE tokens ADD COLUMN email_released_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "tokens.audit_purged_at", Query: "ALTER TABLE tokens ADD COLUMN audit_purged_at BIGINT NOT NULL DEFAULT 0;"},
	{Name: "user_profiles.user_id", Query: "ALTER TABLE user_profiles ADD COLUMN user_id VARCHAR(36) NULL;"},
	{Name: "cargo_members.user_id", Query: "ALTER TABLE cargo_members ADD COLUMN user_id VARCHAR(36) NULL;"},
	{Name: "docker_members.user_id", Query: "ALTER TABLE docker_members ADD COLUMN user_id VARCHAR(36) NULL;"},
	{Name: "native_resources.archived", Query: "ALTER TABLE native_resources ADD COLUMN archived INT NOT NULL DEFAULT 0;"},
	{Name: "docker_images.readme", Query: "ALTER TABLE docker_images ADD COLUMN readme TEXT NOT NULL DEFAULT '';", MySQLQuery: "ALTER TABLE docker_images ADD COLUMN readme MEDIUMTEXT;"},
	{Name: "idx_user_messages_recipient_session_time", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_recipient_session_time ON user_messages(recipient, session_id, created_at DESC, id DESC);"},
	{Name: "idx_user_messages_recipient_session_unread", Query: "CREATE INDEX IF NOT EXISTS idx_user_messages_recipient_session_unread ON user_messages(recipient, session_id, read_at, expires_at);"},
	{Name: "sessions.os", Query: "ALTER TABLE sessions ADD COLUMN os VARCHAR(128) NOT NULL DEFAULT '';"},
	{Name: "sessions.os_version", Query: "ALTER TABLE sessions ADD COLUMN os_version VARCHAR(128) NOT NULL DEFAULT '';"},
	{Name: "sessions.browser", Query: "ALTER TABLE sessions ADD COLUMN browser VARCHAR(128) NOT NULL DEFAULT '';"},
	{Name: "sessions.browser_version", Query: "ALTER TABLE sessions ADD COLUMN browser_version VARCHAR(128) NOT NULL DEFAULT '';"},
	{Name: "sessions.device_model", Query: "ALTER TABLE sessions ADD COLUMN device_model VARCHAR(128) NOT NULL DEFAULT '';"},
	{Name: "sessions.architecture", Query: "ALTER TABLE sessions ADD COLUMN architecture VARCHAR(64) NOT NULL DEFAULT '';"},
	{Name: "idx_traffic_logs_created_id", Query: "CREATE INDEX IF NOT EXISTS idx_traffic_logs_created_id ON traffic_deduction_logs(created_at, id DESC);"},
	{Name: "idx_traffic_cards_owner_id", Query: "CREATE INDEX IF NOT EXISTS idx_traffic_cards_owner_id ON traffic_reset_cards(owner_id, id DESC);"},
	{Name: "npm_versions.pnpr_path", Query: "ALTER TABLE npm_versions ADD COLUMN pnpr_path VARCHAR(1024) NOT NULL DEFAULT '';"},
	{Name: "npm_versions.tar_shasum", Query: "ALTER TABLE npm_versions ADD COLUMN tar_shasum CHAR(40) NOT NULL DEFAULT '';"},
	{Name: "npm_versions.tar_integrity", Query: "ALTER TABLE npm_versions ADD COLUMN tar_integrity VARCHAR(255) NOT NULL DEFAULT '';"},
	{Name: "npm_versions.tar_size", Query: "ALTER TABLE npm_versions ADD COLUMN tar_size BIGINT NOT NULL DEFAULT 0;"},
	{Name: "npm_versions.zst_size", Query: "ALTER TABLE npm_versions ADD COLUMN zst_size BIGINT NOT NULL DEFAULT 0;"},
	{Name: "npm_versions.pnpr_ready", Query: "ALTER TABLE npm_versions ADD COLUMN pnpr_ready INT NOT NULL DEFAULT 0;"},
	{Name: "npm_versions.signed", Query: "ALTER TABLE npm_versions ADD COLUMN signed INT NOT NULL DEFAULT 0;"},
	{Name: "npm_versions.upstream_tarball", Query: "ALTER TABLE npm_versions ADD COLUMN upstream_tarball VARCHAR(2048) NOT NULL DEFAULT '';"},
	{Name: "npm_versions.upstream_is_pnpr", Query: "ALTER TABLE npm_versions ADD COLUMN upstream_is_pnpr INT NOT NULL DEFAULT 0;"},
}

func NewDialect(driver string) Dialect {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "clickhouse", "ch":
		return &ClickHouseDialect{}
	case "mysql":
		return &MySQLDialect{}
	case "postgres", "postgresql", "pgx", "pg":
		return &PostgresDialect{}
	default:
		return &SQLiteDialect{}
	}
}
