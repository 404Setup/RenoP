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
import {getAuthHeaders} from '../api.ts';
import {el} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {createFieldRow as makeFieldRow, createIcon, createToggleRow as makeToggleRow,} from '../components.ts';
import {
    getDisabledFeatureTags,
    getRepositoryFormat,
    hasRepositoryFeature,
    isRepositoryFeatureDisabled,
} from '../repository-formats.ts';
import {responseErrorMessage} from '../response-errors.ts';
import {buildMirrorsSection} from './mirror-section.ts';
import {
    buildDownloadStatisticsControls,
    buildPublicationReviewControl,
    buildRepositoryMigrationControl,
    mirrorProxyOptions,
} from './policy-controls.ts';
import {buildGitRepoSection, buildS3Section} from './storage-backends.ts';
import type {GlobalProxyConfig, RepositorySettingsEntry, SaveRepoSettingsOptions} from './types.ts';

/**
 * Build the color-only repository visibility indicator with an accessible label.
 */
export function repositoryVisibilityIndicator(visibility: string): HTMLSpanElement {
    const normalized = ['PUBLIC', 'HIDDEN', 'PRIVATE'].includes(visibility) ? visibility : 'PUBLIC';
    const labelKey: Record<string, string> = {
        PUBLIC: 'repos.visibilityPublic',
        HIDDEN: 'repos.visibilityHidden',
        PRIVATE: 'repos.visibilityPrivate',
    };
    const label = t(labelKey[normalized] || 'repos.visibilityPublic');
    return el('span', {
        class: `cfg-repository-visibility is-${normalized.toLowerCase()}`,
        role: 'img',
        title: label,
        'aria-label': label,
    }) as HTMLSpanElement;
}

export interface RepoSectionParams {
    repoKey: string;
    repo: RepositorySettingsEntry;
    getGlobalProxyConfig: () => GlobalProxyConfig;
    saveRepoSettings: (repoKey: string, repo: RepositorySettingsEntry, options?: SaveRepoSettingsOptions) => Promise<boolean>;
    onDenied: (response: Response) => boolean;
    onDeleted: (repoKey: string, section: HTMLElement) => void;
    onMigrated: () => Promise<void>;
}

/**
 * Builds a collapsible UI section for a package repository driven by plugin capabilities and disabled feature tags.
 */
export function buildRepoSection(params: RepoSectionParams): HTMLElement {
    const {repoKey, repo, getGlobalProxyConfig, saveRepoSettings, onDenied, onDeleted, onMigrated} = params;
    const format = getRepositoryFormat(repo.format);
    const section = el('div', {class: 'cfg-section is-collapsed'});
    section.dataset.repository = repoKey;
    section.dataset.protocol = format.protocol;
    const disabledFeatures = getDisabledFeatureTags(format);
    if (disabledFeatures.length > 0) {
        section.dataset.disabledFeatures = disabledFeatures.join(',');
    }

    const header = el('div', {class: 'cfg-section-header'});

    const formatLabel = t(format.labelKey);
    let visibilityIndicator = repositoryVisibilityIndicator(repo.visibility || 'PUBLIC');
    const iconBox = el('div', {
        class: `cfg-section-icon cfg-repository-type-icon is-${format.protocol}`,
    },
    el('span', {
        class: 'cfg-repository-format-icon',
        role: 'img',
        title: formatLabel,
        'aria-label': formatLabel,
    }, createIcon(format.icon || 'repositoryFiles')),
    visibilityIndicator);

    const meta = el('div', {class: 'cfg-section-meta'});
    const titleRow = el('div', {class: 'cfg-section-title-row'});
    titleRow.appendChild(el('p', {class: 'cfg-section-title'}, repoKey));
    meta.appendChild(titleRow);

    if (hasRepositoryFeature(format, 'mirrors')) {
        const mirrorCount = (repo.mirrors || []).length;
        meta.appendChild(el('p', {class: 'cfg-section-subtitle'},
            t('repos.mirrorCount', {count: mirrorCount}),
        ));
    }

    const deleteBtn = el('button', {
        class: 'pill-btn pill-btn--danger pill-btn--sm cfg-repository-delete-btn',
        type: 'button',
        title: t('repos.deleteRepoTitle', {name: repoKey}),
        'aria-label': t('repos.deleteRepoTitle', {name: repoKey}),
    }, createIcon('delete'));
    deleteBtn.addEventListener('click', async e => {
        e.stopPropagation();
        const confirmFn = window.showConfirm ?? showConfirm;
        if (await confirmFn(t('repos.confirmDelete', {name: repoKey}))) {
            try {
                const headers = getAuthHeaders();
                const response = await fetch(`/api/settings/repositories/${encodeURIComponent(repoKey)}`, {
                    method: 'DELETE',
                    headers,
                });
                if (onDenied(response)) {
                    return;
                }
                if (response.ok) {
                    showAlert(t('repos.deletedSuccess', {name: repoKey}), 'success');
                    onDeleted(repoKey, section);
                } else {
                    showAlert(await responseErrorMessage(response, 'repos.failedDelete'), 'error');
                }
            } catch {
                showAlert(t('repos.failedDelete'), 'error');
            }
        }
    });

    const chevronBox = el('div', {class: 'cfg-section-chevron'}, createIcon('chevronDown'));

    header.appendChild(iconBox);
    header.appendChild(meta);
    header.appendChild(deleteBtn);
    header.appendChild(chevronBox);
    section.appendChild(header);

    header.addEventListener('click', () => {
        section.classList.toggle('is-collapsed');
    });

    const bodyInner = el('div', {class: 'cfg-section-body-inner'});
    const fields = el('div', {class: 'cfg-fields'});

    const formatValue = el('span', {class: 'cfg-readonly-value'}, t(format.labelKey));
    fields.appendChild(makeFieldRow(t('repos.format'), t('repos.formatImmutableDesc'), formatValue));

    const capacity = el('input', {
        type: 'number',
        min: '0',
        step: 'any',
        class: 'cfg-input',
        value: String((Number(repo.capacity_limit_bytes) || 0) / 1048576),
        'aria-label': t('repos.capacityLimit'),
    }) as HTMLInputElement;
    capacity.addEventListener('input', () => capacity.setCustomValidity(''));
    capacity.addEventListener('change', async () => {
        const mib = Number(capacity.value), bytes = Math.round(mib * 1048576);
        if (capacity.value.trim() === '' || !Number.isFinite(mib) || mib < 0 || !Number.isSafeInteger(bytes) || (mib > 0 && bytes === 0)) {
            capacity.setCustomValidity(t('repos.capacityInvalid'));
            capacity.reportValidity();
            return;
        }
        const previous = repo.capacity_limit_bytes || 0;
        repo.capacity_limit_bytes = bytes;
        capacity.disabled = true;
        try {
            if (!await saveRepoSettings(repoKey, repo)) {
                repo.capacity_limit_bytes = previous;
                capacity.value = String(previous / 1048576);
            }
        } finally {
            capacity.disabled = false;
        }
    });
    fields.appendChild(makeFieldRow(t('repos.capacityLimit'), t('repos.capacityHint'), capacity));

    const visOptions = [
        {value: 'PUBLIC', label: t('repos.visibilityPublic')},
        {value: 'HIDDEN', label: t('repos.visibilityHidden')},
        {value: 'PRIVATE', label: t('repos.visibilityPrivate')},
    ];
    const visSelect = makeCustomSelect(
        visOptions,
        repo.visibility || 'PUBLIC',
        value => {
            repo.visibility = value;
            if (visibilityIndicator.isConnected) {
                const newIndicator = repositoryVisibilityIndicator(value);
                iconBox.replaceChild(newIndicator, visibilityIndicator);
                visibilityIndicator = newIndicator;
            }
            void saveRepoSettings(repoKey, repo);
        },
    );
    fields.appendChild(makeFieldRow(t('repos.visibility'), t('repos.visibilityDesc'), visSelect));

    const notifyChange = (): void => {
        void saveRepoSettings(repoKey, repo);
    };

    format.renderSettingsFields?.({
        repo,
        grid: fields,
        format,
        controlsDisabled: false,
        notifyChange,
        buildSelect: makeCustomSelect,
        buildField: makeFieldRow,
        t,
    });

    let redeploymentToggle: (HTMLElement & { checked?: boolean; disabled?: boolean }) | null = null;
    if (hasRepositoryFeature(format, 'redeployment')) {
        const redeploymentRow = makeToggleRow(
            t('repos.allowRedeploy'),
            t('repos.allowRedeployDesc'),
            repo.allow_redeployment === true,
            checked => {
                repo.allow_redeployment = checked;
                notifyChange();
            },
        );
        redeploymentToggle = redeploymentRow.querySelector('renop-toggle');
        if (repo._publication_review && repo._publication_review !== 'off') {
            redeploymentToggle?.setAttribute('disabled', '');
        }
        fields.appendChild(redeploymentRow);
    }

    if (hasRepositoryFeature(format, 'gpg')) {
        fields.appendChild(makeToggleRow(
            t('repos.requireGpgSignature'),
            t('repos.requireGpgSignatureDesc'),
            repo.require_gpg_signature === true,
            checked => {
                repo.require_gpg_signature = checked;
                notifyChange();
            },
        ));
    }

    if (hasRepositoryFeature(format, 'pnpr')) {
        fields.appendChild(makeToggleRow(
            t('repos.pnprEnabled'),
            t('repos.pnprEnabledDesc'),
            repo.pnpr_enabled === true,
            checked => {
                repo.pnpr_enabled = checked;
                notifyChange();
            },
        ));
    }

    if (hasRepositoryFeature(format, 'signature')) {
        fields.appendChild(makeToggleRow(
            t('repos.requireSignature'),
            t('repos.requireSignatureDesc'),
            repo.require_signature === true,
            checked => {
                repo.require_signature = checked;
                notifyChange();
            },
        ));
    }

    if (hasRepositoryFeature(format, 'publicationReview')) {
        fields.appendChild(buildPublicationReviewControl(repoKey, repo, policy => {
            if (policy !== 'off') {
                repo.allow_redeployment = false;
                if (redeploymentToggle) {
                    redeploymentToggle.checked = false;
                    redeploymentToggle.setAttribute('disabled', '');
                }
            } else if (redeploymentToggle) {
                redeploymentToggle.removeAttribute('disabled');
            }
        }));
    }

    if (hasRepositoryFeature(format, 'downloadStatistics')) {
        fields.append(...buildDownloadStatisticsControls(repoKey, repo));
    }

    if (isRepositoryFeatureDisabled(format, 'mirrors')) {
        const proxySelection = typeof repo.proxy === 'string' ? repo.proxy.trim() : '';
        const proxySelect = makeCustomSelect(
            mirrorProxyOptions(getGlobalProxyConfig(), proxySelection),
            proxySelection,
            value => {
                if (value) {
                    repo.proxy = value;
                } else {
                    delete repo.proxy;
                }
                notifyChange();
            },
        );
        fields.appendChild(makeFieldRow(
            t('repos.proxyMode'),
            t('repos.proxyModeHint'),
            proxySelect,
        ));
    }

    const migrationControl = buildRepositoryMigrationControl(repoKey, format, onMigrated);
    if (migrationControl) fields.appendChild(migrationControl);

    bodyInner.appendChild(fields);
    bodyInner.appendChild(buildS3Section(repoKey, repo, saveRepoSettings));

    format.renderSettingsSections?.({
        repo,
        body: bodyInner,
        format,
        controlsDisabled: false,
        notifyChange,
        buildGitRepoSection: r => buildGitRepoSection(repoKey, r, format, saveRepoSettings),
    });

    if (hasRepositoryFeature(format, 'mirrors')) {
        bodyInner.appendChild(buildMirrorsSection({
            repoKey,
            repo,
            metaNode: meta,
            getGlobalProxyConfig,
            saveRepoSettings,
        }));
    }

    const bodyContainer = el('div', {class: 'cfg-section-body'}, bodyInner);
    section.appendChild(bodyContainer);

    return section;
}
