/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {RepositoryEntryLike} from '../repository-list.ts';

export interface RepositoryMirrorAuth {
    method?: string;
    login?: string;
    password?: string;
}

export interface RepositoryMirror {
    name?: string;
    url?: string;
    artifact_url?: string;
    proxy?: string;
    persist?: boolean;
    negative_cache?: boolean;
    cache_ttl_secs?: number;
    timeout_secs?: number;
    enabled_date?: string;
    allow_artifacts?: string[];
    deny_artifacts?: string[];
    authorization?: RepositoryMirrorAuth;
}

export interface RepositoryS3Config {
    enabled?: boolean;
    endpoint?: string;
    bucket?: string;
    region?: string;
    access_key_id?: string;
    secret_access_key?: string;
    key_prefix?: string;
    force_path_style?: boolean;
    redirect_downloads?: boolean;
    [key: string]: string | number | boolean | object | undefined;
}

export interface RepositoryGitPolicy {
    mode?: string;
    max_version_size_bytes?: number;
    max_daily_traffic_bytes?: number;
    retain_latest_workflow_runs?: boolean;
    retain_latest_releases?: boolean;
    quota_request_cooldown_hours?: number;
    owner?: string;
    registered_repos?: string[];
    [key: string]: string | number | boolean | object | undefined;
}

export interface RepositorySettingsEntry extends RepositoryEntryLike {
    format?: string;
    visibility?: string;
    capacity_limit_bytes?: number;
    allow_redeployment?: boolean;
    require_gpg_signature?: boolean;
    pnpr_enabled?: boolean;
    require_signature?: boolean;
    proxy?: string;
    s3?: RepositoryS3Config;
    git_repo?: RepositoryGitPolicy;
    mirrors?: RepositoryMirror[];
    github_token?: string;
    gitlab_token?: string;
    _download_statistics_enabled?: boolean;
    _publication_review?: string;
    [key: string]: string | number | boolean | object | undefined;
}

export interface RepositoriesConfig {
    repositories?: Record<string, RepositorySettingsEntry>;
}

export interface ProxyEntry {
    name?: string;
    [key: string]: unknown;
}

export interface GlobalProxyConfig {
    selected?: string;
    proxies?: ProxyEntry[];
}

export interface SaveRepoSettingsOptions {
    silent?: boolean;
    isCreate?: boolean;
}
