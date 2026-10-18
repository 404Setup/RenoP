/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t, translateError} from './i18n.js';
import {el} from '@renop/ui/dom';
import {createAlert, createDropzone, createFileCard, createMetaGrid, RenopAlert, RenopDialog} from './components.js';
import {fetchProto} from './api.js';
import {
    ChunkState,
    renderChunkProgressStrip,
    shouldUseChunkedUpload,
    uploadFileChunked,
    uploadUpdaterSingle,
} from './chunked-upload.js';
import {InstanceStatus} from '@renop/proto';
import {writeClipboardText} from './clipboard.js';
import {formatTimestamp} from './time.js';
import {updaterErrorMessage} from './updater-errors.js';
import {formatBytes} from './browser/utils.js';

export interface ConfirmOptions {
    title?: string;
    confirmText?: string;
    cancelText?: string;
    danger?: boolean;
}

export interface PromptOptions {
    title?: string;
    cancelText?: string;
    okText?: string;
}

export interface UpdateModalData {
    latest_version?: string;
    current_version?: string;
    size?: number | string;
    release_date?: string;
    release_notes?: string;
    channel?: string;
    commit_sha?: string;
    is_release?: boolean;
    estimated_disk_space?: number | string;
}

declare global {
    interface Window {
        showAlert?: typeof showAlert;
        showConfirm?: typeof showConfirm;
        showPrompt?: typeof showPrompt;
        showUpdateModal?: typeof showUpdateModal;
        showOfflineUpdateModal?: typeof showOfflineUpdateModal;
        fetchUpdaterStatusQuietly?: () => Promise<unknown>;
    }
}

/**
 * Show a transient toast alert that auto-dismisses after 5 seconds.
 */
export function showAlert(message: string, type: 'info' | 'success' | 'error' | 'warning' | string = 'info'): void {
    let alertContainer = document.getElementById('renop-alert-container');
    if (!alertContainer) {
        alertContainer = document.createElement('div');
        alertContainer.id = 'renop-alert-container';
        document.body.appendChild(alertContainer);
    }

    const translatedMessage = translateError(message);
    const alertEl = createAlert(translatedMessage, type as 'info' | 'success' | 'error' | 'warning') as RenopAlert & {
        dismiss?: () => void
    };

    alertContainer.appendChild(alertEl);

    setTimeout(() => {
        if (alertEl && typeof alertEl.dismiss === 'function') {
            alertEl.dismiss();
        }
    }, 5000);
}

window.showAlert = showAlert;

/**
 * Show a confirm dialog and resolve with the user's choice.
 */
export function showConfirm(message: string, options: ConfirmOptions = {}): Promise<boolean> {
    const rawTitle = options.title || t('confirm.title');
    const rawConfirm = options.confirmText || t('confirm.confirmBtn');
    const rawCancel = options.cancelText || t('confirm.cancelBtn');
    const danger = options.danger !== false;

    const msgSpan = el('p', {class: 'modal-message'}, translateError(message));

    return RenopDialog.show({
        id: 'renop-confirm-container',
        size: 'sm',
        title: rawTitle,
        body: msgSpan,
        footer: [
            {
                text: rawCancel,
                className: 'action-btn',
                onClick: (_e: Event, d: { close: (v: boolean) => void }) => d.close(false)
            },
            {
                text: rawConfirm,
                className: danger ? 'action-btn primary-btn btn-danger' : 'action-btn primary-btn',
                onClick: (_e: Event, d: { close: (v: boolean) => void }) => d.close(true)
            }
        ]
    }) as Promise<boolean>;
}

window.showConfirm = showConfirm;

/**
 * Show a prompt dialog with a text input; optionally read-only with click-to-copy.
 */
export function showPrompt(message: string, defaultValue: string = '', readOnly: boolean = false, options: PromptOptions = {}): Promise<string | null> {
    return new Promise((resolve) => {
        const msgSpan = el('p', {class: 'modal-message modal-message--spaced'}, translateError(message));
        const input = el('input', {
            type: 'text',
            autocomplete: 'off',
            value: defaultValue,
            class: readOnly ? 'settings-input modal-input is-readonly' : 'settings-input modal-input'
        }) as HTMLInputElement;
        if (readOnly) {
            input.readOnly = true;
            input.title = t('prompt.clickToCopy');
            input.onclick = async () => {
                input.select();
                try {
                    await writeClipboardText(input.value);
                    showAlert(t('prompt.copied'), 'success');
                } catch (e) {
                    console.error('Failed to copy prompt value', e);
                }
            };
        }

        const rawTitle = options.title || t('prompt.title');
        const rawCancel = options.cancelText || t('common.cancel');
        const rawOk = options.okText || t('common.ok');

        void RenopDialog.show({
            id: 'renop-prompt-container',
            size: 'sm',
            title: rawTitle,
            body: [msgSpan, input],
            footer: [
                {
                    text: rawCancel,
                    className: 'action-btn',
                    onClick: (_e: Event, d: { close: (v: string | null) => void }) => d.close(null)
                },
                {
                    text: rawOk,
                    className: 'action-btn primary-btn',
                    onClick: (_e: Event, d: { close: (v: string | null) => void }) => d.close(input.value)
                }
            ],
            onClose: (res?: string | false | null) => resolve(typeof res === 'string' ? res : null)
        });

        setTimeout(() => {
            input.focus();
            input.addEventListener('keydown', (e: KeyboardEvent) => {
                if (e.key === 'Enter') {
                    const dialog = document.getElementById('renop-prompt-container') as (HTMLElement & {
                        close?: (v: string) => void
                    }) | null;
                    if (dialog && typeof dialog.close === 'function') dialog.close(input.value);
                }
            });
        }, 10);
    });
}

window.showPrompt = showPrompt;

/**
 * Displays a detailed update confirmation modal showing version, file size, release date, channel/commit, and release notes.
 */
export function showUpdateModal(updateData: UpdateModalData = {}): Promise<boolean> {
    const numSize = Number(updateData.size || 0);
    const numEstDisk = Number(updateData.estimated_disk_space || (numSize > 0 ? numSize * 3 : 0));
    const formattedSize = numSize > 0 ? formatBytes(numSize) : t('common.unknownSize');
    const formattedEstDisk = numEstDisk > 0 ? formatBytes(numEstDisk) : t('common.unknownSize');
    const formattedDate = updateData.release_date
        ? formatTimestamp(updateData.release_date, {fallback: updateData.release_date})
        : t('common.unknown');

    const channelLabel = updateData.channel === 'nightly' ? t('settings.channelNightly') : t('settings.channelRelease');
    const commitText = updateData.commit_sha ? (updateData.commit_sha.length > 7 ? updateData.commit_sha.substring(0, 7) : updateData.commit_sha) : '';

    const metaGridItems: Array<{ label: string; value: string; colon?: boolean; isCode?: boolean }> = [
        {label: t('dashboard.version'), value: updateData.latest_version || '-'},
        {label: t('updater.releaseDate'), value: formattedDate, colon: false},
        {label: t('updater.fileSize'), value: formattedSize, colon: false},
        {label: t('updater.estimatedDiskSpace'), value: formattedEstDisk, colon: false},
        {label: t('settings.updateChannel'), value: channelLabel}
    ];
    if (commitText) {
        metaGridItems.push({label: 'Commit', value: commitText, isCode: true});
    }
    const metaGrid = createMetaGrid(metaGridItems);

    const notesContainer = el('div', {class: 'modal-notes-container'},
        el('label', {class: 'modal-notes-label'}, t('updater.releaseNotes')),
        el('div', {class: 'modal-notes-box'}, updateData.release_notes || t('updater.noReleaseNotes'))
    );

    return RenopDialog.show({
        id: 'renop-update-modal-container',
        glass: true,
        size: 'md',
        centered: true,
        title: t('updater.foundNewVersion', {version: updateData.latest_version || ''}),
        bodyClass: 'modal-body modal-body-flex',
        body: [metaGrid, notesContainer],
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_e: Event, d: { close: (v: boolean) => void }) => d.close(false)
            },
            {
                text: t('updater.downloadAndInstall'),
                className: 'action-btn primary-btn',
                onClick: (_e: Event, d: { close: (v: boolean) => void }) => d.close(true)
            }
        ]
    }) as Promise<boolean>;
}

window.showUpdateModal = showUpdateModal;

/**
 * Check whether a selected offline update uses the supported ZIP or raw Brotli format.
 */
function isSupportedOfflineUpdate(file: File | null | undefined): boolean {
    const name = String(file?.name || '').toLowerCase();
    return name.endsWith('.zip') || name.endsWith('.br');
}

interface InstanceStatusDto {
    disk_used?: number | string;
    diskUsed?: number | string;
    disk_total?: number | string;
    diskTotal?: number | string;
}

/**
 * Displays an offline update modal allowing the user to select/drag a .zip package and upload & install it.
 */
export function showOfflineUpdateModal(): Promise<boolean> {
    return new Promise((resolve) => {
        let selectedFile: File | null = null;

        const getBtn = (): HTMLButtonElement | null => {
            const dlg = document.getElementById('renop-offline-modal-container');
            return dlg ? dlg.querySelector('.primary-btn') as HTMLButtonElement | null : null;
        };

        const disableBtn = (): void => {
            const btn = getBtn();
            if (btn) {
                btn.disabled = true;
            }
        };

        const enableBtn = (): void => {
            const btn = getBtn();
            if (btn) {
                btn.disabled = false;
            }
        };

        let spaceCheckPassed = false;

        const dropzone = createDropzone({
            title: t('updater.dropzoneTitle'),
            hint: t('updater.dropzoneHint'),
            accept: '.br,.zip',
            onSelect: (file: File | null) => void updateFileDisplay(file)
        });

        const fileCard = el('div', {class: 'file-info-card', style: {display: 'none'}});
        const spaceWarning = el('div', {
            class: 'upload-space-warning',
            style: {display: 'none', color: '#ef4444', fontSize: '0.85rem', marginTop: '8px', fontWeight: '500'}
        });
        const dropzoneContainer = el('div', {class: 'dropzone-container'}, dropzone, fileCard, spaceWarning);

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

        /**
         * Checks disk space for the given file. Returns true if enough space, false otherwise.
         * Also updates spaceWarning element.
         */
        const checkDiskSpace = async (file: File): Promise<boolean> => {
            const requiredSpace = file.size * (file.name.toLowerCase().endsWith('.br') ? 6 : 3);
            try {
                const {response: resp, data} = await fetchProto('/api/status/instance', InstanceStatus);
                if (!resp.ok || !data) {
                    spaceWarning.textContent = t('updater.insufficientDiskSpace');
                    spaceWarning.style.display = 'block';
                    return false;
                }
                const instanceData = data as InstanceStatusDto;
                const diskUsed = instanceData.disk_used !== undefined ? instanceData.disk_used : instanceData.diskUsed;
                const diskTotal = instanceData.disk_total !== undefined ? instanceData.disk_total : instanceData.diskTotal;

                if (diskUsed === undefined || diskTotal === undefined || Number(diskTotal) <= 0) {
                    spaceWarning.textContent = t('updater.insufficientDiskSpace');
                    spaceWarning.style.display = 'block';
                    return false;
                }

                const freeSpace = Math.max(0, Number(diskTotal) - Number(diskUsed));
                if (freeSpace < requiredSpace || freeSpace <= 0) {
                    showAlert(t('updater.insufficientDiskSpace'), 'error');
                    spaceWarning.textContent = `${t('updater.insufficientDiskSpace')} (${t('updater.estimatedDiskSpace')} ${formatBytes(requiredSpace)}, ${t('updater.availableDiskSpace')} ${formatBytes(freeSpace)})`;
                    spaceWarning.style.display = 'block';
                    return false;
                }

                spaceWarning.style.display = 'none';
                return true;
            } catch (err) {
                console.error('Failed to check disk space', err);
                spaceWarning.textContent = t('updater.insufficientDiskSpace');
                spaceWarning.style.display = 'block';
                return false;
            }
        };

        const updateFileDisplay = async (file: File | null): Promise<void> => {
            spaceCheckPassed = false;
            disableBtn();

            if (!file) {
                selectedFile = null;
                fileCard.style.display = 'none';
                spaceWarning.style.display = 'none';
                dropzone.style.display = 'flex';
                return;
            }

            if (!isSupportedOfflineUpdate(file)) {
                showAlert(t('updater.invalidZip'), 'error');
                return;
            }

            selectedFile = file;
            const requiredSpace = file.size * (file.name.toLowerCase().endsWith('.br') ? 6 : 3);
            dropzone.style.display = 'none';
            fileCard.style.display = 'flex';
            fileCard.innerHTML = '';

            const card = createFileCard(file.name, formatBytes(file.size), {
                icon: 'box',
                onRemove: () => void updateFileDisplay(null)
            });
            const predInfo = el('div', {
                class: 'file-space-prediction',
                style: {marginTop: '4px', fontSize: '0.8rem', opacity: '0.8'}
            }, `${t('updater.estimatedDiskSpace')} ${formatBytes(requiredSpace)}`);
            card.appendChild(predInfo);
            fileCard.appendChild(card);

            spaceCheckPassed = await checkDiskSpace(file);
            if (spaceCheckPassed) {
                enableBtn();
            } else {
                disableBtn();
            }
        };

        const btnOkConfig = {
            text: t('updater.confirmUploadAndInstall'),
            className: 'action-btn primary-btn',
            disabled: true,
            onClick: async (_e: Event, dialog: HTMLElement & { close: (v: boolean) => void }) => {
                if (!selectedFile) {
                    showAlert(t('updater.selectZipFirst'), 'error');
                    return;
                }

                if (!isSupportedOfflineUpdate(selectedFile)) {
                    showAlert(t('updater.invalidZip'), 'error');
                    return;
                }

                const ok = await checkDiskSpace(selectedFile);
                if (!ok) {
                    showAlert(t('updater.insufficientDiskSpace'), 'error');
                    disableBtn();
                    spaceCheckPassed = false;
                    return;
                }

                const btnOk = dialog.querySelector('.primary-btn') as HTMLButtonElement | null;
                const btnCancel = dialog.querySelector('.action-btn:not(.primary-btn)') as HTMLButtonElement | null;
                const closeBtn = dialog.querySelector('.close-btn') as HTMLButtonElement | null;

                if (btnOk) btnOk.disabled = true;
                if (btnCancel) btnCancel.disabled = true;
                if (closeBtn) closeBtn.disabled = true;

                progressContainer.style.display = 'flex';
                progressMsg.textContent = t('updater.uploadingProgress', {progress: 0});
                progressFill.style.width = '0%';

                const resetProgressUI = (): void => {
                    progressContainer.style.display = 'none';
                    progressFill.style.width = '0%';
                    progressMsg.textContent = '';
                    if (btnOk) btnOk.disabled = false;
                    if (btnCancel) btnCancel.disabled = false;
                    if (closeBtn) closeBtn.disabled = false;
                };

                try {
                    const applyProgress = (loaded: number, total: number): void => {
                        if (!(total > 0)) return;
                        const pct = Math.round((loaded / total) * 100);
                        progressFill.style.width = `${pct}%`;
                        progressMsg.textContent = pct < 100
                            ? t('updater.uploadingProgress', {progress: pct})
                            : t('updater.extracting');
                    };

                    const applyChunkProgress = (chunks: ChunkState[]): void => {
                        const strip = renderChunkProgressStrip(progressContainer, chunks);
                        if (strip) strip.classList.add('upload-chunk-strip--modal');
                    };

                    let result: {
                        ok: boolean;
                        status: number;
                        body?: { status?: string } | null;
                        responseText?: string;
                        errorCode?: string
                    };
                    if (shouldUseChunkedUpload(selectedFile)) {
                        result = await uploadFileChunked(selectedFile, {
                            purpose: 'updater',
                            onProgress: applyProgress,
                            onChunkProgress: applyChunkProgress,
                        });
                    } else {
                        result = await uploadUpdaterSingle(selectedFile, applyProgress);
                    }

                    if (result.ok) {
                        progressFill.style.width = '100%';
                        showAlert(t('dashboard.versionReady'), 'success');
                        dialog.close(true);
                        if (window.fetchUpdaterStatusQuietly) {
                            await window.fetchUpdaterStatusQuietly();
                        }
                    } else {
                        showAlert(updaterErrorMessage(result, 'updater.uploadFailed'), 'error');
                        resetProgressUI();
                    }
                } catch (err) {
                    console.error('Offline update upload failed', err);
                    showAlert(t('updater.uploadFailed'), 'error');
                    resetProgressUI();
                }
            }
        };

        void RenopDialog.show({
            id: 'renop-offline-modal-container',
            glass: true,
            size: 'md',
            centered: true,
            title: t('updater.offlineTitle'),
            subtitle: t('updater.offlineSubtitle'),
            bodyClass: 'modal-body modal-body-flex',
            body: [dropzoneContainer, progressContainer],
            footer: [
                {
                    text: t('common.cancel'),
                    className: 'action-btn',
                    onClick: (_e: Event, d: { close: (v: boolean) => void }) => d.close(false)
                },
                btnOkConfig
            ],
            onClose: (res?: boolean) => resolve(Boolean(res))
        });
    });
}

window.showOfflineUpdateModal = showOfflineUpdateModal;
