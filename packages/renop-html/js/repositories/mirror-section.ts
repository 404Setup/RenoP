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
import {createButton, createCallout, createFieldRow as makeFieldRow, createSubHeader,} from '../components.ts';
import {animateFieldsToggle, makeCfgInput, makeInlineNumber, makeInlineToggle, makeTagListInput} from '../cfg-ui.ts';
import {DEFAULT_MIRROR_CONFIG} from '../repository-engines/plugin.ts';
import {getRepositoryFormat, hasRepositoryFeature} from '../repository-formats.ts';
import {mirrorProxyOptions} from './policy-controls.ts';
import type {GlobalProxyConfig, RepositoryMirror, RepositorySettingsEntry, SaveRepoSettingsOptions,} from './types.ts';

type MirrorBlockElement = HTMLDivElement & { _updateMirrorLabel?: () => void };

export interface MirrorsSectionParams {
    repoKey: string;
    repo: RepositorySettingsEntry;
    metaNode: HTMLElement | null;
    getGlobalProxyConfig: () => GlobalProxyConfig;
    saveRepoSettings: (repoKey: string, repo: RepositorySettingsEntry, options?: SaveRepoSettingsOptions) => Promise<boolean>;
}

/**
 * Builds the mirrors list subsection using the repository plugin's mirror extension metadata.
 */
export function buildMirrorsSection(params: MirrorsSectionParams): HTMLElement {
    const {repoKey, repo, metaNode, getGlobalProxyConfig, saveRepoSettings} = params;
    const section = el('div', {});
    const addBtn = createButton(t('repos.addMirror'), {
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        icon: 'plus',
        iconProps: {width: '14', height: '14'},
        title: t('repos.addMirror'),
    });

    const subHeader = createSubHeader('network', t('details.mirrors'), addBtn);
    const list = el('div', {class: 'mirrors-list'});
    addBtn.addEventListener('click', () => {
        if (!repo.mirrors) repo.mirrors = [];
        const newMirror: RepositoryMirror = {
            name: t('details.unnamedMirror') + ' ' + (repo.mirrors.length + 1),
            url: '',
            persist: true,
            negative_cache: true,
            cache_ttl_secs: 3600,
            timeout_secs: 30,
            enabled_date: new Date().toISOString().split('T')[0],
        };
        repo.mirrors.push(newMirror);
        void saveRepoSettings(repoKey, repo);

        if (metaNode) {
            const subtitle = metaNode.querySelector('.cfg-section-subtitle');
            if (subtitle) {
                subtitle.textContent = t('repos.mirrorCount', {count: repo.mirrors.length});
            }
        }

        const emptyNotice = list.querySelector('.no-mirrors-msg');
        if (emptyNotice) {
            emptyNotice.remove();
        }

        const newIdx = repo.mirrors.length - 1;
        const newBlock = buildMirrorBlock({
            repoKey,
            repo,
            mirror: newMirror,
            idx: newIdx,
            metaNode,
            getGlobalProxyConfig,
            saveRepoSettings,
        });

        newBlock.style.overflow = 'hidden';
        newBlock.style.maxHeight = '0';
        newBlock.style.opacity = '0';
        newBlock.style.transition = 'max-height 0.35s cubic-bezier(0.16, 1, 0.3, 1), opacity 0.3s ease';

        list.appendChild(newBlock);

        const targetHeight = Math.max(newBlock.scrollHeight, 400);

        void newBlock.offsetHeight;

        newBlock.style.maxHeight = targetHeight + 'px';
        newBlock.style.opacity = '1';

        setTimeout(() => {
            newBlock.style.maxHeight = '';
            newBlock.style.overflow = '';
        }, 350);
    });

    section.appendChild(subHeader);

    if (!repo.mirrors || repo.mirrors.length === 0) {
        list.appendChild(el('div', {
            class: 'no-mirrors-msg',
            style: {
                padding: '1.25rem 1.5rem',
                fontSize: '0.85rem',
                opacity: '0.5',
                fontStyle: 'italic',
            },
        }, t('repos.noMirrors')));
    } else {
        repo.mirrors.forEach((mirror, idx) => {
            list.appendChild(buildMirrorBlock({
                repoKey,
                repo,
                mirror,
                idx,
                metaNode,
                getGlobalProxyConfig,
                saveRepoSettings,
            }));
        });
    }

    section.appendChild(list);
    return section;
}

interface MirrorBlockParams {
    repoKey: string;
    repo: RepositorySettingsEntry;
    mirror: RepositoryMirror;
    idx: number;
    metaNode: HTMLElement | null;
    getGlobalProxyConfig: () => GlobalProxyConfig;
    saveRepoSettings: (repoKey: string, repo: RepositorySettingsEntry, options?: SaveRepoSettingsOptions) => Promise<boolean>;
}

/**
 * Builds a single mirror configuration block driven by the plugin's `mirror` descriptor.
 */
function buildMirrorBlock(params: MirrorBlockParams): MirrorBlockElement {
    const {repoKey, repo, mirror, idx, metaNode, getGlobalProxyConfig, saveRepoSettings} = params;
    const format = getRepositoryFormat(repo.format);
    const mirrorConfig = {...DEFAULT_MIRROR_CONFIG, ...(format.mirror || {})};
    const block = el('div', {
        class: 'mirror-block',
        style: {
            borderBottom: '1px solid color-mix(in srgb, var(--border-color) 60%, transparent)',
        },
    }) as MirrorBlockElement;

    const mirrorHeader = el('div', {
        style: {
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            padding: '0.7rem 1.5rem',
            background: 'color-mix(in srgb, var(--item-hover-bg) 15%, transparent)',
            borderBottom: '1px solid color-mix(in srgb, var(--border-color) 40%, transparent)',
        },
    });
    const mirrorLabel = el('span', {
        style: {fontSize: '0.82rem', fontWeight: '600', opacity: '0.7'},
    });

    function updateMirrorLabel(): void {
        const curIdx = (repo.mirrors || []).indexOf(mirror);
        const displayIdx = curIdx !== -1 ? curIdx + 1 : idx + 1;
        mirrorLabel.textContent = t('repos.mirrorLabel', {
            index: displayIdx,
            name: mirror.name || t('details.unnamedMirror'),
        });
    }

    updateMirrorLabel();
    block._updateMirrorLabel = updateMirrorLabel;

    const removeBtn = createButton(t('common.remove'), {
        class: 'pill-btn pill-btn--ghost-danger pill-btn--sm',
        icon: 'close',
        iconProps: {width: '14', height: '14'},
        title: t('repos.removeMirrorTitle'),
    });
    removeBtn.addEventListener('click', () => {
        const curIdx = (repo.mirrors || []).indexOf(mirror);
        if (curIdx !== -1) {
            repo.mirrors!.splice(curIdx, 1);
        }
        void saveRepoSettings(repoKey, repo);

        if (metaNode) {
            const subtitle = metaNode.querySelector('.cfg-section-subtitle');
            if (subtitle) {
                subtitle.textContent = t('repos.mirrorCount', {count: (repo.mirrors || []).length});
            }
        }

        block.style.overflow = 'hidden';
        block.style.maxHeight = block.offsetHeight + 'px';
        block.style.opacity = '1';
        block.style.transition = 'max-height 0.3s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.25s ease';
        void block.offsetHeight;
        block.style.maxHeight = '0';
        block.style.opacity = '0';

        setTimeout(() => {
            const parentList = block.parentElement;
            block.remove();
            if (parentList) {
                const remainingBlocks = parentList.querySelectorAll('.mirror-block') as NodeListOf<MirrorBlockElement>;
                remainingBlocks.forEach((b) => {
                    if (b._updateMirrorLabel) b._updateMirrorLabel();
                });

                if (!repo.mirrors || repo.mirrors.length === 0) {
                    const emptyEl = el('div', {
                        class: 'no-mirrors-msg',
                        style: {
                            padding: '1.25rem 1.5rem',
                            fontSize: '0.85rem',
                            opacity: '0.5',
                            fontStyle: 'italic',
                        },
                    }, t('repos.noMirrors'));
                    parentList.appendChild(emptyEl);
                }
            }
        }, 300);
    });
    mirrorHeader.appendChild(mirrorLabel);
    mirrorHeader.appendChild(removeBtn);
    block.appendChild(mirrorHeader);

    const fields = el('div', {class: 'cfg-fields'});

    function handleMirrorNameChange(value: string): void {
        mirror.name = value;
        updateMirrorLabel();
        void saveRepoSettings(repoKey, repo);
    }

    function handleMirrorUrlChange(value: string): void {
        mirror.url = value;
        void saveRepoSettings(repoKey, repo);
    }

    fields.appendChild(makeFieldRow(
        t('repos.mirrorName'),
        t('repos.mirrorNameHint'),
        makeCfgInput(mirror.name || '', mirrorConfig.namePlaceholder || 'Maven Central', 'text', handleMirrorNameChange),
    ));

    fields.appendChild(makeFieldRow(
        t(mirrorConfig.urlLabelKey || 'repos.mavenMirrorUrl'),
        t(mirrorConfig.urlHintKey || 'repos.mavenMirrorUrlHint'),
        makeCfgInput(mirror.url || '', mirrorConfig.urlPlaceholder || 'https://repo1.maven.org/maven2/', 'text', handleMirrorUrlChange),
    ));

    if (hasRepositoryFeature(format, 'artifactTemplate')) {
        const updateArtifactUrl = (value: string): void => {
            if (value) mirror.artifact_url = value;
            else delete mirror.artifact_url;
            void saveRepoSettings(repoKey, repo);
        };
        fields.appendChild(makeFieldRow(
            t('repos.artifactUrl'),
            t('repos.artifactUrlHint'),
            makeCfgInput(
                mirror.artifact_url || '',
                mirrorConfig.artifactPlaceholder || 'https://static.crates.io/crates/{crate}/{crate}-{version}.crate',
                'text',
                updateArtifactUrl,
            ),
        ));
    }

    const proxySelection = typeof mirror.proxy === 'string' ? mirror.proxy.trim() : '';
    const proxySelect = makeCustomSelect(
        mirrorProxyOptions(getGlobalProxyConfig(), proxySelection),
        proxySelection,
        value => {
            if (value) {
                mirror.proxy = value;
            } else {
                delete mirror.proxy;
            }
            void saveRepoSettings(repoKey, repo);
        },
    );
    fields.appendChild(makeFieldRow(
        t('repos.proxyMode'),
        t('repos.proxyModeHint'),
        proxySelect,
    ));

    const conflictWarningEl = createCallout('warning', t('repos.ruleConflictWarning'), 'warning') as HTMLElement;
    conflictWarningEl.className = 'cfg-warning-banner';
    conflictWarningEl.style.display = (Array.isArray(mirror.allow_artifacts) && mirror.allow_artifacts.length > 0 &&
        Array.isArray(mirror.deny_artifacts) && mirror.deny_artifacts.length > 0) ? 'flex' : 'none';

    function updateConflictWarning(): void {
        const hasAllow = Array.isArray(mirror.allow_artifacts) && mirror.allow_artifacts.length > 0;
        const hasDeny = Array.isArray(mirror.deny_artifacts) && mirror.deny_artifacts.length > 0;
        animateFieldsToggle(conflictWarningEl, hasAllow && hasDeny);
    }

    const addRulePlaceholder = mirrorConfig.addRulePlaceholderKey || 'repos.addRulePlaceholder';
    const allowInput = makeTagListInput({
        items: mirror.allow_artifacts || [],
        type: 'allow',
        placeholder: t(addRulePlaceholder),
        emptyText: t(mirrorConfig.emptyAllowListKey || 'repos.emptyAllowList'),
        onChange: (newList: string[]) => {
            if (newList.length > 0) mirror.allow_artifacts = newList;
            else delete mirror.allow_artifacts;
            updateConflictWarning();
            void saveRepoSettings(repoKey, repo);
        },
    });

    const denyInput = makeTagListInput({
        items: mirror.deny_artifacts || [],
        type: 'deny',
        placeholder: t(addRulePlaceholder),
        emptyText: t(mirrorConfig.emptyDenyListKey || 'repos.emptyDenyList'),
        onChange: (newList: string[]) => {
            if (newList.length > 0) mirror.deny_artifacts = newList;
            else delete mirror.deny_artifacts;
            updateConflictWarning();
            void saveRepoSettings(repoKey, repo);
        },
    });

    fields.appendChild(makeFieldRow(
        t('repos.mirrorAllowList'),
        t(mirrorConfig.allowListHintKey || 'repos.mirrorAllowListHint'),
        allowInput,
        'cfg-field-row--top-align',
    ));
    fields.appendChild(makeFieldRow(
        t('repos.mirrorDenyList'),
        t(mirrorConfig.denyListHintKey || 'repos.mirrorDenyListHint'),
        denyInput,
        'cfg-field-row--top-align',
    ));
    fields.appendChild(conflictWarningEl);

    let currentMethod = (mirror.authorization && mirror.authorization.method)
        ? String(mirror.authorization.method).toLowerCase()
        : 'none';
    if (currentMethod === 'username/password') currentMethod = 'basic';
    if (currentMethod === 'bearer') currentMethod = 'token';
    if (currentMethod === 'custom_header' || currentMethod === 'request-header' || currentMethod === 'header') {
        currentMethod = 'custom-header';
    }
    if (currentMethod !== 'none' && currentMethod !== 'basic' && currentMethod !== 'token' && currentMethod !== 'custom-header') {
        currentMethod = 'none';
    }

    type AnimatableForm = HTMLFormElement & { _fieldsVisible?: boolean; _animTimer1?: number };
    const credsRow = el('form', {
        action: 'javascript:void(0);',
        onsubmit: (e: SubmitEvent) => e.preventDefault(),
        style: {
            display: currentMethod === 'none' ? 'none' : 'flex',
            flexDirection: 'column',
            gap: '0',
        },
    }) as AnimatableForm;
    credsRow._fieldsVisible = currentMethod !== 'none';

    const userInput = makeCfgInput(
        mirror.authorization ? mirror.authorization.login || '' : '',
        currentMethod === 'custom-header' ? t('repos.headerName') : t('repos.username'),
        'text',
        v => {
            if (mirror.authorization) {
                mirror.authorization.login = v;
                void saveRepoSettings(repoKey, repo);
            }
        },
        {autocomplete: 'username'},
    );
    const passInput = makeCfgInput(
        mirror.authorization ? mirror.authorization.password || '' : '',
        (currentMethod === 'token' || currentMethod === 'custom-header') ? t('repos.tokenSecret') : t('repos.password'),
        'password',
        v => {
            if (mirror.authorization) {
                mirror.authorization.password = v;
                void saveRepoSettings(repoKey, repo);
            }
        },
        {autocomplete: 'new-password'},
    );

    const authOptions = [
        {value: 'none', label: t('repos.authNone')},
        {value: 'basic', label: t('repos.authBasic')},
        {value: 'token', label: t('repos.authToken')},
        {value: 'custom-header', label: t('repos.authCustomHeader')},
    ];

    type AnimatableRow = HTMLElement & { _fieldsVisible?: boolean };
    const userFieldRow = makeFieldRow(
        currentMethod === 'custom-header' ? t('repos.headerName') : t('repos.username'),
        '',
        userInput,
    ) as AnimatableRow;
    let userFieldVisible = currentMethod !== 'token';
    userFieldRow.style.display = userFieldVisible ? '' : 'none';
    userFieldRow._fieldsVisible = userFieldVisible;
    const passFieldRow = makeFieldRow(
        (currentMethod === 'token' || currentMethod === 'custom-header') ? t('repos.tokenSecret') : t('repos.password'),
        '',
        passInput,
    );

    const authSelect = makeCustomSelect(authOptions, currentMethod, val => {
        const credentialsVisible = credsRow._fieldsVisible === true &&
            credsRow.style.display !== 'none' && !credsRow._animTimer1;
        if (val === 'none') {
            delete mirror.authorization;
            animateFieldsToggle(credsRow, false);
        } else {
            mirror.authorization = {
                method: val === 'token' ? 'bearer' : val,
                login: userInput.value,
                password: passInput.value,
            };
            const showUser = val !== 'token';
            if (val === 'token') {
                passInput.placeholder = t('repos.tokenSecret');
                userFieldRow.querySelector('.cfg-label-text')!.textContent = t('repos.username');
                passFieldRow.querySelector('.cfg-label-text')!.textContent = t('repos.tokenSecret');
            } else if (val === 'custom-header') {
                userInput.placeholder = t('repos.headerName');
                passInput.placeholder = t('repos.tokenSecret');
                userFieldRow.querySelector('.cfg-label-text')!.textContent = t('repos.headerName');
                passFieldRow.querySelector('.cfg-label-text')!.textContent = t('repos.tokenSecret');
            } else {
                userInput.placeholder = t('repos.username');
                passInput.placeholder = t('repos.password');
                userFieldRow.querySelector('.cfg-label-text')!.textContent = t('repos.username');
                passFieldRow.querySelector('.cfg-label-text')!.textContent = t('repos.password');
            }

            if (!credentialsVisible) {
                userFieldVisible = showUser;
                userFieldRow.style.display = showUser ? '' : 'none';
                userFieldRow.style.height = '';
                userFieldRow.style.transition = '';
                userFieldRow.style.overflow = '';
                animateFieldsToggle(credsRow, true);
            } else if (showUser !== userFieldVisible) {
                userFieldVisible = showUser;
                animateFieldsToggle(userFieldRow, showUser);
            }
        }
        void saveRepoSettings(repoKey, repo);
    });

    fields.appendChild(makeFieldRow(t('repos.authMethod'), t('repos.authMethodHint'), authSelect));

    credsRow.appendChild(userFieldRow);
    credsRow.appendChild(passFieldRow);
    fields.appendChild(credsRow);

    const optionsRow = el('div', {
        class: 'cfg-field-row',
        style: {flexWrap: 'wrap', gap: '1.5rem'},
    });

    const optLabel = el('div', {class: 'cfg-field-label'});
    optLabel.appendChild(el('span', {class: 'cfg-label-text'}, t('repos.cacheOptions')));
    optLabel.appendChild(el('span', {class: 'cfg-label-hint'}, t('repos.cacheOptionsHint')));
    optionsRow.appendChild(optLabel);

    const optControl = el('div', {
        class: 'cfg-field-control',
        style: {display: 'flex', flexWrap: 'wrap', gap: '1.25rem', alignItems: 'center', justifyContent: 'flex-end'},
    });

    optControl.appendChild(makeInlineToggle(t('repos.optPersist'), mirror.persist !== false, checked => {
        mirror.persist = checked;
        void saveRepoSettings(repoKey, repo);
    }));
    optControl.appendChild(makeInlineToggle(t('repos.optNegCache'), mirror.negative_cache !== false, checked => {
        mirror.negative_cache = checked;
        void saveRepoSettings(repoKey, repo);
    }));
    optControl.appendChild(makeInlineNumber(t('repos.optTtl'), mirror.cache_ttl_secs ?? 3600, v => {
        const n = Number(v);
        if (!Number.isFinite(n) || n < 0) return;
        mirror.cache_ttl_secs = Math.trunc(n);
        void saveRepoSettings(repoKey, repo);
    }));
    optControl.appendChild(makeInlineNumber(t('repos.optTimeout'), mirror.timeout_secs ?? 30, v => {
        const n = Number(v);
        if (!Number.isFinite(n) || n < 0) return;
        mirror.timeout_secs = Math.trunc(n);
        void saveRepoSettings(repoKey, repo);
    }));

    optionsRow.appendChild(optControl);
    fields.appendChild(optionsRow);

    block.appendChild(fields);
    return block;
}
