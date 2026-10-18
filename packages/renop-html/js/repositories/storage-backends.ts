/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from '../i18n.ts';
import {el} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {createFieldRow as makeFieldRow, createSubHeader, createToggleRow as makeToggleRow} from '../components.ts';
import {animateFieldsToggle, makeCfgInput} from '../cfg-ui.ts';
import {RepositoryEngineDescriptor} from '../repository-formats.ts';
import {RepositoryGitPolicy, RepositoryS3Config, RepositorySettingsEntry} from './types.ts';

/**
 * Builds the S3 configuration subsection for an individual repository card.
 * @param repoKey - Repository name/key.
 * @param repo - Repository settings object (s3 property mutated).
 * @param onSave - Callback to save repository settings.
 * @returns Wrapper element containing S3 controls.
 */
export function buildS3Section(
    repoKey: string,
    repo: RepositorySettingsEntry,
    onSave: (repoKey: string, repo: RepositorySettingsEntry) => Promise<boolean> | void
): HTMLElement {
    const s3: RepositoryS3Config = repo.s3 || {
        enabled: false, endpoint: '', bucket: '', region: 'auto',
        access_key_id: '', secret_access_key: '', key_prefix: '',
        force_path_style: true, redirect_downloads: false
    };
    if (!repo.s3) repo.s3 = s3;

    const wrapper = el('div', {});
    wrapper.appendChild(createSubHeader('storage', t('repos.s3Title')));

    const s3Fields = el('div', {class: 'cfg-fields'});

    const fieldsContainer = el('form', {
        class: 'cfg-fields',
        action: 'javascript:void(0);',
        onsubmit: (e: SubmitEvent) => e.preventDefault(),
        style: {display: s3.enabled ? '' : 'none'}
    }) as HTMLFormElement;

    s3Fields.appendChild(makeToggleRow(
        t('repos.enableS3'),
        t('repos.enableS3Desc'),
        s3.enabled === true,
        checked => {
            repo.s3!.enabled = checked;
            animateFieldsToggle(fieldsContainer, checked);
            void onSave(repoKey, repo);
        }
    ));

    const textFields: Array<{ id: keyof RepositoryS3Config; label: string; hint: string; placeholder: string; type?: string }> = [
        {
            id: 'endpoint',
            label: t('repos.s3Endpoint'),
            hint: t('repos.s3EndpointHint'),
            placeholder: 'https://...'
        },
        {id: 'bucket', label: t('repos.s3Bucket'), hint: t('repos.s3BucketHint'), placeholder: 'my-repo-bucket'},
        {
            id: 'key_prefix',
            label: t('repos.s3KeyPrefix'),
            hint: t('repos.s3KeyPrefixHint'),
            placeholder: 'renop/production'
        },
        {id: 'region', label: t('repos.s3Region'), hint: t('repos.s3RegionHint'), placeholder: 'auto'},
        {id: 'access_key_id', label: t('repos.s3AccessKey'), hint: t('repos.s3AccessKeyHint'), placeholder: 'AKIA...'},
        {
            id: 'secret_access_key',
            label: t('repos.s3SecretKey'),
            hint: t('repos.s3SecretKeyHint'),
            placeholder: '••••••',
            type: 'password'
        },
    ];

    textFields.forEach(f => {
        const input = makeCfgInput(String(s3[f.id] || ''), f.placeholder, f.type || 'text', v => {
            repo.s3![f.id] = v;
            void onSave(repoKey, repo);
        });
        fieldsContainer.appendChild(makeFieldRow(f.label, f.hint, input));
    });

    fieldsContainer.appendChild(makeToggleRow(
        t('repos.s3ForcePathStyle'),
        t('repos.s3ForcePathStyleHint'),
        s3.force_path_style === true,
        checked => {
            repo.s3!.force_path_style = checked;
            void onSave(repoKey, repo);
        }
    ));

    fieldsContainer.appendChild(makeToggleRow(
        t('repos.s3RedirectDownloads'),
        t('repos.s3RedirectDownloadsHint'),
        s3.redirect_downloads === true,
        checked => {
            repo.s3!.redirect_downloads = checked;
            void onSave(repoKey, repo);
        }
    ));

    s3Fields.appendChild(fieldsContainer);
    wrapper.appendChild(s3Fields);
    return wrapper;
}

/**
 * Builds the Git repository mirror policy subsection.
 * @param repoKey - Repository name/key.
 * @param repo - Repository settings object.
 * @param format - Format descriptor.
 * @param onSave - Callback to save repository settings.
 * @returns Wrapper element containing Git policy controls.
 */
export function buildGitRepoSection(
    repoKey: string,
    repo: RepositorySettingsEntry,
    format: RepositoryEngineDescriptor,
    onSave: (repoKey: string, repo: RepositorySettingsEntry) => Promise<boolean> | void
): HTMLElement {
    const gitPolicy: RepositoryGitPolicy = repo.git_repo || {
        mode: 'lax',
        max_version_size_bytes: 300 * 1024 * 1024,
        max_daily_traffic_bytes: 25 * 1024 * 1024 * 1024,
        retain_latest_workflow_runs: true,
        retain_latest_releases: true,
        quota_request_cooldown_hours: 72,
        owner: '',
        registered_repos: []
    };
    if (!repo.git_repo) repo.git_repo = gitPolicy;

    const wrapper = el('div', {class: 'cfg-git-repo-section'});
    wrapper.appendChild(createSubHeader('box', t('repos.gitPolicyTitle')));

    const fields = el('div', {class: 'cfg-fields'});

    const modeSelect = makeCustomSelect([
        {value: 'lax', label: t('repos.gitModeLax')},
        {value: 'strict', label: t('repos.gitModeStrict')}
    ], gitPolicy.mode || 'lax', value => {
        gitPolicy.mode = value;
        void onSave(repoKey, repo);
    });
    fields.appendChild(makeFieldRow(t('repos.gitMode'), t('repos.gitModeHint'), modeSelect));

    const curSizeMib = Math.max(0, Math.round((Number(gitPolicy.max_version_size_bytes) || 0) / 1048576));
    const maxVersionInput = el('input', {
        type: 'number', min: '0', step: 'any', class: 'cfg-input',
        value: String(curSizeMib),
        'aria-label': t('repos.gitMaxVersionSize'),
    }) as HTMLInputElement;
    maxVersionInput.addEventListener('change', () => {
        const mib = Number(maxVersionInput.value);
        const bytes = mib > 0 ? Math.round(mib * 1048576) : 0;
        gitPolicy.max_version_size_bytes = bytes;
        void onSave(repoKey, repo);
    });
    fields.appendChild(makeFieldRow(t('repos.gitMaxVersionSize'), t('repos.gitMaxVersionSizeHint'), maxVersionInput));

    const curTrafficGib = Math.max(0, Math.round((Number(gitPolicy.max_daily_traffic_bytes) || 0) / 1073741824));
    const dailyTrafficInput = el('input', {
        type: 'number', min: '0', step: 'any', class: 'cfg-input',
        value: String(curTrafficGib),
        'aria-label': t('repos.gitDailyTraffic'),
    }) as HTMLInputElement;
    dailyTrafficInput.addEventListener('change', () => {
        const gib = Number(dailyTrafficInput.value);
        const bytes = gib > 0 ? Math.round(gib * 1073741824) : 0;
        gitPolicy.max_daily_traffic_bytes = bytes;
        void onSave(repoKey, repo);
    });
    fields.appendChild(makeFieldRow(t('repos.gitDailyTraffic'), t('repos.gitDailyTrafficHint'), dailyTrafficInput));

    fields.appendChild(makeToggleRow(
        t('repos.gitRetainWorkflows'),
        t('repos.gitRetainWorkflowsHint'),
        gitPolicy.retain_latest_workflow_runs !== false,
        checked => {
            gitPolicy.retain_latest_workflow_runs = checked;
            void onSave(repoKey, repo);
        }
    ));

    fields.appendChild(makeToggleRow(
        t('repos.gitRetainReleases'),
        t('repos.gitRetainReleasesHint'),
        gitPolicy.retain_latest_releases !== false,
        checked => {
            gitPolicy.retain_latest_releases = checked;
            void onSave(repoKey, repo);
        }
    ));

    const cooldownInput = el('input', {
        type: 'number', min: '0', step: '1', class: 'cfg-input',
        value: String(gitPolicy.quota_request_cooldown_hours ?? 72),
        'aria-label': t('repos.gitQuotaCooldown'),
    }) as HTMLInputElement;
    cooldownInput.addEventListener('change', () => {
        const hrs = parseInt(cooldownInput.value, 10);
        gitPolicy.quota_request_cooldown_hours = Number.isFinite(hrs) && hrs >= 0 ? hrs : 72;
        void onSave(repoKey, repo);
    });
    fields.appendChild(makeFieldRow(t('repos.gitQuotaCooldown'), t('repos.gitQuotaCooldownHint'), cooldownInput));

    const tokenField: 'github_token' | 'gitlab_token' = format.protocol === 'github' ? 'github_token' : 'gitlab_token';
    const tokenLabel = format.protocol === 'github' ? t('repos.gitGitHubToken') : t('repos.gitGitLabToken');
    const tokenInput = makeCfgInput('', '••••••••', 'password', val => {
        if (val.trim()) {
            repo[tokenField] = val.trim();
        } else {
            delete repo[tokenField];
        }
        void onSave(repoKey, repo);
    });
    fields.appendChild(makeFieldRow(tokenLabel, t('repos.gitTokenHint'), tokenInput));

    wrapper.appendChild(fields);
    return wrapper;
}
