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
import {apiRequest} from '../../api.ts';
import {showAlert} from '../../alert.ts';
import {createIcon, createMetaGrid, createUserIdentity, RenopDialog, runButtonAction} from '../../components.ts';
import {dockerResponseError} from '../../docker-errors.ts';
import {t} from '../../i18n.ts';
import {createResourceLockNotices} from '../../resource-locks.ts';
import {copyWithFeedback} from '../copy-feedback.ts';
import {createProtocolCopyButton} from '../protocol-ui.ts';
import {formatBytes} from '../utils.ts';
import {
    formatDockerTimestamp,
    formatOciPlatform,
    parseOciManifestJson,
    shortenDockerDigest,
    shortOciMediaType,
    utf8ByteLength
} from './helpers.ts';
import type {DockerManifestResponse, OciDescriptor} from './types.ts';

/**
 * Copy text with visual button feedback for manifest digest pills.
 */
export async function triggerDockerCopy(element: HTMLElement, text: string): Promise<void> {
    if (!text) return;
    try {
        await copyWithFeedback(element as HTMLButtonElement, text, {
            copiedLabel: t('details.copied'),
            preserveContent: element.classList.contains('docker-tag-digest')
        });
    } catch (err) {
        console.error('Failed to copy', err);
        showAlert(t('docker.copyFailed'), 'error');
    }
}

function buildDigestPill(digest: string | undefined): HTMLElement {
    if (!digest) return el('span', {}, '-');
    return el('button', {
        type: 'button',
        class: 'docker-tag-digest docker-manifest-digest-btn',
        title: `${digest} (${t('docker.copyDigest')})`,
        onclick: (event: MouseEvent) => {
            void triggerDockerCopy(event.currentTarget as HTMLElement, digest);
        }
    }, createIcon('fileHash', {class: 'icon-svg'}), el('span', {}, shortenDockerDigest(digest, 23)));
}

function buildDescriptorListSection(
    title: string,
    items: OciDescriptor[],
    mode: 'manifests' | 'layers'
): HTMLElement | null {
    if (items.length === 0) return null;
    return el('div', {class: 'docker-manifest-section'},
        el('div', {class: 'docker-manifest-section-head'},
            el('strong', {}, title),
            el('span', {class: 'protocol-section-count'}, String(items.length))
        ),
        el('div', {class: 'docker-manifest-list'},
            ...items.map((item, idx) => {
                const badgeText = mode === 'manifests'
                    ? formatOciPlatform(item.platform)
                    : `#${idx + 1}`;
                const sizeText = (item.size ?? 0) > 0 ? formatBytes(item.size ?? 0) : '';
                return el('div', {class: 'docker-manifest-row'},
                    el('div', {class: 'docker-manifest-row-main'},
                        el('span', {class: 'docker-manifest-badge'}, badgeText),
                        item.mediaType
                            ? el('span', {class: 'docker-manifest-mediatype', title: item.mediaType}, shortOciMediaType(item.mediaType))
                            : null
                    ),
                    el('div', {class: 'docker-manifest-row-meta'},
                        sizeText ? el('span', {class: 'docker-manifest-size'}, sizeText) : null,
                        item.digest ? buildDigestPill(item.digest) : null
                    )
                );
            })
        )
    );
}

/**
 * Fetch and display a Docker/OCI manifest modal with parsed multi-arch manifests, layers, and raw JSON.
 */
export async function openDockerManifestDialog(params: {
    repoName: string;
    imageName: string;
    digest?: string;
    tag?: string;
    icon: string;
    isCurrent: () => boolean;
}): Promise<void> {
    const {repoName, imageName, digest, tag, icon, isCurrent} = params;
    const reference = digest || tag || '';
    try {
        const resp = await apiRequest(
            `/api/docker/repositories/${encodeURIComponent(repoName)}/manifests?image=${encodeURIComponent(imageName)}&ref=${encodeURIComponent(reference)}`
        );
        if (!resp.ok) {
            showAlert(t('docker.manifestLoadFailed'), 'error');
            return;
        }
        const manifest = (await resp.json()) as DockerManifestResponse;
        if (!isCurrent()) return;

        const bodyNodes: HTMLElement[] = [];
        const lockNotice = createResourceLockNotices(manifest.locks);
        if (lockNotice) bodyNodes.push(lockNotice);

        const parsed = parseOciManifestJson(manifest.raw_json);
        const gridItems: Array<{label: string; value: string | HTMLElement; isCode?: boolean}> = [
            {label: t('docker.digest'), value: manifest.digest ? buildDigestPill(manifest.digest) : '-', isCode: !manifest.digest},
            {label: t('docker.mediaType'), value: manifest.media_type || parsed?.mediaType || '-', isCode: true},
            {label: t('docker.size'), value: (manifest.size ?? 0) > 0 ? formatBytes(manifest.size ?? 0) : '-'},
            {label: t('docker.updated'), value: formatDockerTimestamp(manifest.created_at) || '-'}
        ];
        if (manifest.config_digest || parsed?.config?.digest) {
            const cfgDigest = manifest.config_digest || parsed?.config?.digest || '';
            gridItems.push({label: t('docker.configDigest'), value: buildDigestPill(cfgDigest)});
        }
        if (manifest.publisher) {
            gridItems.push({label: t('docker.publisher'), value: createUserIdentity(manifest.publisher)});
        }
        const metaGrid = createMetaGrid(gridItems);
        if (metaGrid) bodyNodes.push(metaGrid);

        if (parsed?.manifests.length) {
            const multiArchEl = buildDescriptorListSection(t('docker.manifestDetails'), parsed.manifests, 'manifests');
            if (multiArchEl) bodyNodes.push(multiArchEl);
        }
        if (parsed?.layers.length) {
            const layersEl = buildDescriptorListSection(
                t('docker.layerCount', {count: parsed.layers.length}),
                parsed.layers,
                'layers'
            );
            if (layersEl) bodyNodes.push(layersEl);
        }

        if (manifest.raw_json) {
            let formattedRaw = manifest.raw_json;
            try {
                formattedRaw = JSON.stringify(JSON.parse(manifest.raw_json), null, 2);
            } catch {
                // Preserve server raw string when not valid JSON.
            }
            const rawDetails = el('details', {class: 'docker-raw-manifest-details'},
                el('summary', {class: 'docker-raw-manifest-summary'},
                    el('span', {}, t('docker.rawManifest')),
                    el('span', {
                        onclick: (event: MouseEvent) => event.stopPropagation()
                    }, createProtocolCopyButton(formattedRaw))
                ),
                el('pre', {class: 'docker-raw-json-block'}, el('code', {}, formattedRaw))
            );
            bodyNodes.push(rawDetails);
        }

        RenopDialog.show({
            title: t('docker.manifestDetails'),
            subtitle: `${imageName}:${tag || 'latest'}`,
            icon,
            maxWidth: '680px',
            body: el('div', {class: 'docker-manifest-dialog-body'}, ...bodyNodes),
            footer: [
                {
                    text: t('common.close'),
                    className: 'action-btn primary-btn',
                    onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(true)
                }
            ]
        });
    } catch (error) {
        console.error('Failed to load manifest details', error);
        showAlert(t('docker.manifestLoadFailed'), 'error');
    }
}

/**
 * Open the modal dialog for updating a Docker image's short description (max 60 UTF-8 bytes).
 */
export function openDockerDescriptionDialog(
    repoName: string,
    imageName: string,
    currentDesc: string,
    icon: string,
    onSaved: () => void
): void {
    const descInput = el('input', {
        type: 'text',
        class: 'docker-edit-description-input',
        value: currentDesc || '',
        placeholder: t('docker.descriptionPlaceholder')
    }) as HTMLInputElement;

    const saveBtnText = t('docker.saveDescription');
    RenopDialog.show({
        title: t('docker.editDescription'),
        subtitle: imageName,
        icon,
        maxWidth: '520px',
        body: el('div', {style: {padding: '0.25rem 0'}}, descInput),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(false)
            },
            {
                text: saveBtnText,
                className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    const desc = descInput.value.trim();
                    if (utf8ByteLength(desc) > 60) {
                        showAlert(t('docker.descriptionTooLarge'), 'error');
                        return;
                    }
                    const btn = event.currentTarget as HTMLElement;
                    await runButtonAction(btn, async () => {
                        try {
                            const resp = await apiRequest(
                                `/api/docker/repositories/${encodeURIComponent(repoName)}/images?image=${encodeURIComponent(imageName)}`,
                                {
                                    method: 'PUT',
                                    headers: {'Content-Type': 'application/json'},
                                    body: JSON.stringify({description: desc})
                                }
                            );
                            if (!resp.ok) {
                                showAlert(dockerResponseError(resp, 'docker.updateDescriptionFailed'), 'error');
                                return;
                            }
                            showAlert(t('docker.descriptionSaved'), 'success');
                            dialog.close(true);
                            onSaved();
                        } catch (error) {
                            console.error('Failed to save Docker description', error);
                            showAlert(t('docker.updateDescriptionFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}

/**
 * Open the modal dialog for editing the markdown README of a Docker image.
 */
export function openDockerReadmeDialog(
    repoName: string,
    imageName: string,
    currentReadme: string,
    icon: string,
    onSaved: (newReadme: string) => void
): void {
    const readmeTextarea = el('textarea', {
        class: 'docker-readme-textarea',
        rows: 14,
        placeholder: t('docker.readmePlaceholder'),
        value: currentReadme || ''
    }) as HTMLTextAreaElement;

    const saveBtnText = t('docker.saveReadme');
    RenopDialog.show({
        title: t('docker.editReadme'),
        subtitle: imageName,
        icon,
        maxWidth: '720px',
        body: el('div', {style: {padding: '0.25rem 0'}}, readmeTextarea),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(false)
            },
            {
                text: saveBtnText,
                className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    const nextReadme = readmeTextarea.value;
                    if (utf8ByteLength(nextReadme) > 512 * 1024) {
                        showAlert(t('docker.readmeTooLarge'), 'error');
                        return;
                    }
                    const btn = event.currentTarget as HTMLElement;
                    await runButtonAction(btn, async () => {
                        try {
                            const resp = await apiRequest(
                                `/api/docker/repositories/${encodeURIComponent(repoName)}/images?image=${encodeURIComponent(imageName)}`,
                                {
                                    method: 'PUT',
                                    headers: {'Content-Type': 'application/json'},
                                    body: JSON.stringify({readme: nextReadme})
                                }
                            );
                            if (!resp.ok) {
                                showAlert(dockerResponseError(resp, 'docker.updateReadmeFailed'), 'error');
                                return;
                            }
                            showAlert(t('docker.readmeSaved'), 'success');
                            dialog.close(true);
                            onSaved(nextReadme);
                        } catch (error) {
                            console.error('Failed to save Docker README', error);
                            showAlert(t('docker.updateReadmeFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}
