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
import {showAlert} from '../alert.ts';
import {el} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {createFieldRow as makeFieldRow, RenopDialog} from '../components.ts';
import {
    createRepositoryDraft,
    getRepositoryFormat,
    isValidRepositorySlug,
    listRepositoryFormats
} from '../repository-formats.ts';
import {RepositoriesConfig, RepositorySettingsEntry, SaveRepoSettingsOptions} from './types.ts';

export function repositoryFormatOptions(): Array<{value: string; label: string}> {
    const options: Array<{value: string; label: string}> = [];
    for (const format of listRepositoryFormats()) {
        options.push({value: format.id, label: t(format.labelKey)});
    }
    return options;
}

export function focusRepositoryName(input: HTMLInputElement): void {
    input.focus();
}

export interface CreateRepositoryDialogOptions {
    getConfig: () => RepositoriesConfig | null;
    setConfig: (config: RepositoriesConfig) => void;
    saveRepoSettings: (repoKey: string, repo: RepositorySettingsEntry, options?: SaveRepoSettingsOptions) => Promise<boolean>;
    onCreated: (container: HTMLElement | null, config: RepositoriesConfig, repoKey: string) => void;
}

/**
 * Open the repository creation dialog. Format is chosen before the first API
 * request and is immutable after creation.
 * @param options - Dialog context and persistence callbacks.
 */
export function openRepositoryCreateDialog(options: CreateRepositoryDialogOptions): void {
    const {getConfig, setConfig, saveRepoSettings, onCreated} = options;

    const nameInput = el('input', {
        id: 'repository-create-name',
        type: 'text',
        autocomplete: 'off',
        maxlength: '64',
        placeholder: t('repos.namePlaceholder'),
        required: true
    }) as HTMLInputElement;
    let selectedFormat = 'maven';

    function handleCreateFormatChange(value: string): void {
        selectedFormat = getRepositoryFormat(value).id;
    }

    const formatSelect = makeCustomSelect(
        repositoryFormatOptions(),
        selectedFormat,
        handleCreateFormatChange
    );
    const body = el('div', {class: 'cfg-fields repository-create-fields'},
        makeFieldRow(t('repos.name'), t('repos.nameHint'), nameInput),
        makeFieldRow(t('repos.format'), t('repos.formatCreateDesc'), formatSelect)
    );

    async function submitRepositoryCreation(event: SubmitEvent, dialog: RenopDialog<boolean>): Promise<void> {
        event.preventDefault();
        const repoName = nameInput.value.trim();
        if (!isValidRepositorySlug(repoName)) {
            showAlert(t('repos.invalidRepoName'), 'error');
            return;
        }
        let currentConfig = getConfig();
        if (!currentConfig) {
            currentConfig = {repositories: {}};
            setConfig(currentConfig);
        }
        if (!currentConfig.repositories) currentConfig.repositories = {};
        let repositoryExists = false;
        for (const configuredName of Object.keys(currentConfig.repositories)) {
            if (configuredName.toLowerCase() === repoName.toLowerCase()) {
                repositoryExists = true;
                break;
            }
        }
        if (repositoryExists) {
            showAlert(t('repos.repoExists'), 'error');
            return;
        }
        const repo = createRepositoryDraft(repoName, selectedFormat) as RepositorySettingsEntry;
        currentConfig.repositories[repoName] = repo;
        const ok = await saveRepoSettings(repoName, repo, {silent: true, isCreate: true});
        if (!ok) {
            delete currentConfig.repositories[repoName];
            return;
        }
        dialog.close(true);
        showAlert(t('repos.createdSuccess', {name: repoName}), 'success');
        const container = document.getElementById('repositories-container');
        onCreated(container, currentConfig, repoName);
    }

    function cancelRepositoryCreation(event: Event, dialog: RenopDialog<boolean>): void {
        event.preventDefault();
        dialog.close(false);
    }

    RenopDialog.show<boolean>({
        id: 'repository-create-dialog',
        maxWidth: '560px',
        icon: 'box',
        title: t('repos.createTitle'),
        subtitle: t('repos.createSubtitle'),
        form: {id: 'repository-create-form', onSubmit: submitRepositoryCreation},
        body,
        footer: [
            {text: t('common.create'), className: 'action-btn primary-btn', type: 'submit'},
            {text: t('common.cancel'), className: 'action-btn', onClick: cancelRepositoryCreation}
        ]
    });
    requestAnimationFrame(focusRepositoryName.bind(null, nameInput));
}
