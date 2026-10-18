/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';
import {createDropzone, createFileCard, RenopDialog} from '../../components.ts';
import {showAlert} from '../../alert.ts';
import {t} from '../../i18n.ts';
import {getAuthHeaders} from '../../api.ts';
import {formatBytes} from '../utils.ts';
import {getRepositoryFormat} from '../../repository-formats.ts';
import {caughtErrorMessage, responseErrorMessage} from '../../response-errors.ts';

export interface CargoDocUploadOptions {
    packageName: string;
    version: string;
    repository: string;
    onUploaded?: () => Promise<void> | void;
}

/**
 * Show a modal dialog allowing users to upload a cargo doc archive (.tar.gz, .tgz, .zip).
 * @param options - Upload context including repository, package, and version.
 * @returns Promise resolving to boolean dialog result.
 */
export function openCargoDocUploadDialog(options: CargoDocUploadOptions): Promise<boolean> {
    const {packageName, version, repository, onUploaded} = options;
    if (!packageName || !version) return Promise.resolve(false);

    const cargoRepositoryIcon = getRepositoryFormat('cargo').icon;
    let selectedFile: File | null = null;

    const getBtn = (): HTMLButtonElement | null => {
        const dlg = document.getElementById('cargo-doc-upload-dialog');
        return dlg ? dlg.querySelector('.primary-btn') : null;
    };

    const disableBtn = (): void => {
        const btn = getBtn();
        if (btn) btn.disabled = true;
    };

    const enableBtn = (): void => {
        const btn = getBtn();
        if (btn) btn.disabled = false;
    };

    const updateFileDisplay = (file: File | null): void => {
        disableBtn();
        if (!file) {
            selectedFile = null;
            fileCard.style.display = 'none';
            dropzone.style.display = 'flex';
            return;
        }

        const lowerName = file.name.toLowerCase();
        if (!lowerName.endsWith('.tar.gz') && !lowerName.endsWith('.tgz') && !lowerName.endsWith('.zip')) {
            showAlert(t('cargo.uploadDocsHint') + ' (.tar.gz, .tgz, .zip)', 'error');
            return;
        }

        selectedFile = file;
        dropzone.style.display = 'none';
        fileCard.style.display = 'flex';
        fileCard.innerHTML = '';

        const card = createFileCard(file.name, formatBytes(file.size), {
            icon: cargoRepositoryIcon,
            onRemove: () => updateFileDisplay(null)
        });
        fileCard.appendChild(card);
        enableBtn();
    };

    const dropzone = createDropzone({
        title: t('cargo.uploadDocsHint'),
        hint: '.tar.gz, .tgz, .zip',
        accept: '.tar.gz,.tgz,.zip',
        onSelect: (file: File) => updateFileDisplay(file)
    });

    const fileCard = el('div', {class: 'file-info-card', style: {display: 'none'}});
    const dropzoneContainer = el('div', {class: 'dropzone-container'}, dropzone, fileCard);

    const progressMsg = el('span', {class: 'modal-notes-label'});
    const progressFill = el('div', {class: 'upload-progress-fill'});
    const progressBar = el('div', {
        class: 'upload-progress-bar',
        style: {position: 'relative', height: '6px', borderRadius: '3px', marginTop: '4px'}
    }, progressFill);

    const progressContainer = el('div', {
        class: 'modal-notes-container',
        style: {display: 'none'}
    }, progressMsg, progressBar);

    const btnOkConfig = {
        text: t('cargo.uploadDocs'),
        className: 'action-btn primary-btn',
        disabled: true,
        onClick: async (_e: Event, dialog: any) => {
            if (!selectedFile) return;

            const btnOk = dialog.querySelector('.primary-btn') as HTMLButtonElement | null;
            const btnCancel = dialog.querySelector('.action-btn:not(.primary-btn)') as HTMLButtonElement | null;
            const closeBtn = dialog.querySelector('.close-btn') as HTMLButtonElement | null;

            if (btnOk) btnOk.disabled = true;
            if (btnCancel) btnCancel.disabled = true;
            if (closeBtn) closeBtn.disabled = true;

            progressContainer.style.display = 'flex';
            progressMsg.textContent = t('common.loading');
            progressFill.style.width = '30%';

            const resetProgressUI = () => {
                progressContainer.style.display = 'none';
                progressFill.style.width = '0%';
                progressMsg.textContent = '';
                if (btnOk) btnOk.disabled = false;
                if (btnCancel) btnCancel.disabled = false;
                if (closeBtn) closeBtn.disabled = false;
            };

            try {
                const targetUrl = `/${encodeURIComponent(repository)}/api/v1/crates/${encodeURIComponent(packageName)}/${encodeURIComponent(version)}/docs`;
                const headers = getAuthHeaders() as Record<string, string>;
                headers['Content-Type'] = 'application/octet-stream';

                const response = await fetch(targetUrl, {
                    method: 'PUT',
                    headers,
                    body: selectedFile
                });

                if (response.ok) {
                    progressFill.style.width = '100%';
                    showAlert(t('cargo.docsUploaded'), 'success');
                    dialog.close(true);
                    if (onUploaded) await onUploaded();
                } else {
                    showAlert(await responseErrorMessage(response, 'cargo.operationFailed'), 'error');
                    resetProgressUI();
                }
            } catch (err) {
                console.error('Failed to upload Cargo documentation', err);
                showAlert(caughtErrorMessage(err, 'cargo.operationFailed'), 'error');
                resetProgressUI();
            }
        }
    };

    return RenopDialog.show({
        id: 'cargo-doc-upload-dialog',
        glass: true,
        size: 'md',
        centered: true,
        title: `${t('cargo.uploadDocsTitle')} (${packageName} v${version})`,
        bodyClass: 'modal-body modal-body-flex',
        body: [dropzoneContainer, progressContainer],
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_e: Event, d: any) => {
                    d.close(false);
                }
            },
            btnOkConfig
        ]
    });
}
