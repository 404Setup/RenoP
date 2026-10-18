/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {buildBaseRepositoryDraft, defineRepositoryPlugin, extendRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin, RepositoryPluginOverride} from './types.ts';

/**
 * Shared base plugin for Git upstream mirror repository formats (GitHub Releases / GitLab Releases).
 */
export const GIT_MIRROR_BASE: RepositoryPlugin = defineRepositoryPlugin({
    id: 'git-mirror-base',
    protocol: 'git-mirror-base',
    offered: false,
    icon: 'repositoryGithub',
    labelKey: 'repos.formatGithub',
    descriptionKey: 'repos.formatGithubDesc',
    features: {
        gitMirror: true,
        downloadStatistics: true,
        browserUpload: false,
        mirrors: false,
        uploadHelpers: false,
    },
    disabledTags: {
        browserUpload: 'remote-git-mirror',
        redeployment: 'remote-git-mirror',
        gpg: 'remote-git-mirror',
        pnpr: 'remote-git-mirror',
        signature: 'remote-git-mirror',
        artifactTemplate: 'remote-git-mirror',
        uploadHelpers: 'remote-git-mirror',
        mirrors: 'uses-git-upstream-section',
        publicationReview: 'remote-git-mirror',
        snapshots: 'remote-git-mirror',
        releaseRetention: 'remote-git-mirror',
        versionLocks: 'remote-git-mirror',
        layoutSwitching: 'remote-git-mirror',
        managedNative: 'remote-git-mirror',
    },
    snippetTabs: Object.freeze(['releases', 'actions']),
    createDraft(name, plugin) {
        const draft = buildBaseRepositoryDraft(name, plugin);
        draft.git_repo = {
            mode: 'lax',
            max_version_size_bytes: 300 * 1024 * 1024,
            max_daily_traffic_bytes: 25 * 1024 * 1024 * 1024,
            retain_latest_workflow_runs: true,
            retain_latest_releases: true,
            quota_request_cooldown_hours: 72,
            owner: '',
            registered_repos: [],
        };
        return draft;
    },
    renderSettingsSections(ctx) {
        ctx.body.appendChild(
            ctx.buildGitRepoSection(ctx.repo, ctx.notifyChange, { disabled: ctx.controlsDisabled }),
        );
    },
});

/**
 * Defines a Git mirror protocol plugin inheriting GIT_MIRROR_BASE capabilities, disabled tags, draft, and UI sections.
 */
export function defineGitMirrorPlugin(overrides: RepositoryPluginOverride): RepositoryPlugin {
    return extendRepositoryPlugin(GIT_MIRROR_BASE, {
        offered: true,
        protocol: overrides.protocol || overrides.id,
        ...overrides,
    });
}
