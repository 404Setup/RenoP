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
import {showAlert, showConfirm} from '../alert.ts';
import {apiRequest, putProto, sendProto} from '../api.ts';
import {
    RepositoryDownloadStatisticsEntry,
    RepositoryPublicationReviewEntry,
    StatusOk,
    UpdateRepositoryDownloadStatisticsRequest,
    UpdateRepositoryPublicationReviewRequest,
} from '@renop/proto';
import {el} from '@renop/ui/dom';
import {type CustomSelectController, makeCustomSelect} from '@renop/ui/custom-select';
import {
    createButton,
    createFieldRow as makeFieldRow,
    createToggleRow as makeToggleRow,
    runButtonAction,
} from '../components.ts';
import {getRepositoryFormat, type RepositoryEngineDescriptor} from '../repository-formats.ts';
import {responseErrorMessage} from '../response-errors.ts';
import type {GlobalProxyConfig, RepositorySettingsEntry} from './types.ts';

/**
 * Builds mirror routing options from the global proxy settings.
 */
export function mirrorProxyOptions(
    globalProxyConfig: GlobalProxyConfig,
    selected: string,
): Array<{value: string; label: string}> {
    const current = typeof selected === 'string' ? selected.trim() : '';
    const options: Array<{value: string; label: string}> = [
        {value: '', label: t('repos.proxyGlobal')},
        {value: 'direct', label: t('repos.proxyDirect')},
    ];
    const proxies = Array.isArray(globalProxyConfig.proxies) ? globalProxyConfig.proxies : [];
    const names = new Set<string>();
    for (const proxy of proxies) {
        const name = String(proxy?.name || '').trim();
        if (!name || names.has(name.toLowerCase())) continue;
        names.add(name.toLowerCase());
        options.push({value: name, label: name});
    }
    if (
        current &&
        current.toLowerCase() !== 'direct' &&
        !names.has(current.toLowerCase()) &&
        !['global', 'inherit'].includes(current.toLowerCase())
    ) {
        options.push({value: current, label: current});
    }
    return options;
}

/**
 * Build repository download-statistics enable and reset controls.
 */
export function buildDownloadStatisticsControls(
    repository: string,
    settings: RepositorySettingsEntry,
): HTMLElement[] {
    let enabled = settings._download_statistics_enabled === true;
    let updating = false;
    let toggle: (HTMLElement & { checked?: boolean; disabled?: boolean }) | null = null;
    const toggleRow = makeToggleRow(
        t('repos.downloadStatistics'),
        t('repos.downloadStatisticsDesc'),
        enabled,
        checked => {
            if (updating) {
                if (toggle) toggle.checked = enabled;
                return;
            }
            updating = true;
            if (toggle) toggle.setAttribute('disabled', '');
            void (async () => {
                try {
                    const {response} = await putProto(
                        `/api/settings/repositories/${encodeURIComponent(repository)}/download-statistics`,
                        UpdateRepositoryDownloadStatisticsRequest,
                        {enabled: checked},
                        RepositoryDownloadStatisticsEntry,
                    );
                    if (!response.ok) {
                        showAlert(await responseErrorMessage(response, 'repos.downloadStatisticsUpdateFailed'), 'error');
                        if (toggle) toggle.checked = enabled;
                        return;
                    }
                    enabled = checked;
                    settings._download_statistics_enabled = checked;
                    showAlert(t('repos.downloadStatisticsSaved'), 'success');
                } catch (error) {
                    console.error('Failed to update repository download statistics', error);
                    if (toggle) toggle.checked = enabled;
                    showAlert(t('repos.downloadStatisticsUpdateFailed'), 'error');
                } finally {
                    updating = false;
                    if (toggle) toggle.removeAttribute('disabled');
                }
            })();
        },
    );
    toggle = toggleRow.querySelector('renop-toggle');
    const resetButton = createButton(t('repos.resetDownloadStatistics'), {
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        icon: 'refresh',
        title: t('repos.resetDownloadStatistics'),
    });
    resetButton.addEventListener('click', async () => {
        const confirmFn = window.showConfirm ?? showConfirm;
        if (!(await confirmFn(t('repos.resetDownloadStatisticsConfirm', {name: repository}), {danger: true}))) {
            return;
        }
        await runButtonAction(resetButton, async () => {
            try {
                const response = await apiRequest(
                    `/api/settings/repositories/${encodeURIComponent(repository)}/download-statistics`,
                    {method: 'DELETE'},
                );
                if (!response.ok) {
                    showAlert(await responseErrorMessage(response, 'repos.resetDownloadStatisticsFailed'), 'error');
                    return;
                }
                showAlert(t('repos.resetDownloadStatisticsSuccess'), 'success');
            } catch (error) {
                console.error('Failed to reset repository download statistics', error);
                showAlert(t('repos.resetDownloadStatisticsFailed'), 'error');
            }
        });
    });
    return [
        toggleRow,
        makeFieldRow(t('repos.resetDownloadStatistics'), t('repos.resetDownloadStatisticsDesc'), resetButton),
    ];
}

/**
 * Build the publication-review policy selector row when supported by the plugin.
 */
export function buildPublicationReviewControl(
    repository: string,
    settings: RepositorySettingsEntry,
    onPolicyApplied?: (policy: string) => void,
): HTMLElement {
    let reviewSelect: CustomSelectController | null = null;

    async function handlePublicationReviewChange(policy: string, control: CustomSelectController): Promise<void> {
        const previous = settings._publication_review || 'off';
        const button = control.querySelector('button');
        control.setAttribute('aria-busy', 'true');
        if (button) button.disabled = true;
        try {
            const {response} = await putProto(
                `/api/settings/repositories/${encodeURIComponent(repository)}/publication-review`,
                UpdateRepositoryPublicationReviewRequest,
                {policy},
                RepositoryPublicationReviewEntry,
            );
            if (!response.ok) {
                showAlert(await responseErrorMessage(response, 'repos.publicationReviewUpdateFailed'), 'error');
                control.setValue(previous);
                return;
            }
            settings._publication_review = policy;
            onPolicyApplied?.(policy);
            showAlert(t('repos.publicationReviewSaved'), 'success');
        } catch (error) {
            console.error('Failed to update publication review policy', error);
            control.setValue(previous);
            showAlert(t('repos.publicationReviewUpdateFailed'), 'error');
        } finally {
            control.removeAttribute('aria-busy');
            if (button) button.disabled = false;
        }
    }

    reviewSelect = makeCustomSelect(
        [
            {value: 'off', label: t('repos.publicationReviewOff')},
            {value: 'new_packages', label: t('repos.publicationReviewNewPackages')},
            {value: 'every_version', label: t('repos.publicationReviewEveryVersion')},
        ],
        settings._publication_review || 'off',
        value => {
            if (reviewSelect) void handlePublicationReviewChange(value, reviewSelect);
        },
    );

    return makeFieldRow(
        t('repos.publicationReview'),
        t('repos.publicationReviewDesc'),
        reviewSelect,
    );
}

function repositoryMigrationErrorMessage(response: Response): string {
    if (response.headers.get('X-Renop-Error-Code') === 'repository_migration_pending_gpg') {
        return t('repos.migrationPendingGpg');
    }
    if (response.headers.get('X-Renop-Error-Code') === 'repository_migration_pending_review') {
        return t('repos.migrationPendingReview');
    }
    return t('repos.migrationFailed');
}

/**
 * Build the plugin-declared repository engine migration control when configured.
 */
export function buildRepositoryMigrationControl(
    repository: string,
    format: RepositoryEngineDescriptor,
    onMigrated: () => Promise<void>,
): HTMLElement | null {
    const migration = format.migration;
    if (!migration) return null;

    const target = migration.targetFormat;
    const button = createButton(t(migration.buttonKey), {
        class: 'pill-btn pill-btn--soft repository-migration-button',
        icon: 'refresh',
    });
    button.addEventListener('click', async event => {
        event.stopPropagation();
        const confirmFn = window.showConfirm ?? showConfirm;
        const confirmed = await confirmFn(t(migration.confirmKey, {name: repository}), {danger: false});
        if (!confirmed) return;
        await runButtonAction(button, async () => {
            try {
                const {response} = await sendProto(
                    `/api/settings/repositories/${encodeURIComponent(repository)}/migrate/${encodeURIComponent(target)}`,
                    'POST',
                    null,
                    null,
                    StatusOk,
                );
                if (!response.ok) {
                    showAlert(repositoryMigrationErrorMessage(response), 'error');
                    return;
                }
                const targetFormat = getRepositoryFormat(target);
                showAlert(t('repos.migrationSuccess', {format: t(targetFormat.labelKey || '')}), 'success');
                window.dispatchEvent(new CustomEvent('repositorySettingsChanged', {
                    detail: {repository, format: targetFormat.id},
                }));
                await onMigrated();
            } catch (error) {
                console.error('Failed to migrate repository engine', error);
                showAlert(t('repos.migrationFailed'), 'error');
            }
        });
    });
    return el('div', {class: 'repository-migration-control'},
        el('div', {class: 'repository-migration-copy'},
            el('strong', {}, t('repos.engineMigration')),
            el('span', {}, t(migration.hintKey)),
        ),
        button,
    );
}
