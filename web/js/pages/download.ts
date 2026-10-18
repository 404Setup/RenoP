/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {getCurrentLang, t} from '../i18n.ts';
import {clear, el, registerTabContainer, retriggerClass, updateTabIndicator} from '@renop/ui';
import {bindModalChrome, closeModalWithAnim, openModalWithAnim} from '@renop/ui/modal';
import {
    detectPlatform,
    fetchPreviewReleases,
    fetchStableReleases,
    findTargetForPlatform,
    formatDate,
    getArchOptionsForOs,
    normalizePlatform,
    packageDownloadUrl,
    ParsedTarget,
    PlatformOption,
    PLATFORMS,
    ReleaseCardItem,
    triggerBrowserDownload,
    X64_VERSIONS,
} from '../lib/official.ts';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {downloadVerifiedUpdate, isBrotliUpdateTarget} from '../lib/update-package.ts';

const STORAGE_OS = 'renop_web_os';
const STORAGE_ARCH = 'renop_web_arch';
const STABLE_PAGE_SIZE = 5;

export type CustomSelectInstance = ReturnType<typeof makeCustomSelect>;

export interface CustomFieldResult {
    field: HTMLElement;
    select: CustomSelectInstance;
}

export interface X64DialogInstance {
    dialogEl: HTMLElement;
    open: () => void;
    close: () => void;
    destroy: () => void;
}

export interface ReleaseCardOptions {
    title: string;
    badge?: string;
    badgeClass?: string;
    date?: string;
    buildVersion?: string;
    body?: string;
    onDownload?: () => void;
    statusId: string;
    disabled?: boolean;
    index?: number;
}

export interface ReleaseCardController {
    card: HTMLElement;
    setDisabled: (disabled: boolean) => void;
    release?: ReleaseCardItem;
    globalIndex?: number;
}

export type BrotliDownloadChoice = 'brotli' | 'zip' | null;

export interface RouteContext {
    root: HTMLElement;
}

export type CleanupFunction = () => void;

/**
 * Load saved OS/arch from localStorage, falling back to auto-detection.
 */
function loadSavedPlatform(): { os: string; arch: string } {
    const detected = detectPlatform();
    const os = localStorage.getItem(STORAGE_OS) || detected.os;
    const arch = localStorage.getItem(STORAGE_ARCH) || detected.arch;
    return normalizePlatform(os, arch);
}

function savePlatform(os?: string, arch?: string): void {
    if (os) localStorage.setItem(STORAGE_OS, os);
    if (arch) localStorage.setItem(STORAGE_ARCH, arch);
}

function platformSelected(os: string, arch: string): boolean {
    return Boolean(os && arch);
}

function createCustomField(
    label: string,
    options: Array<PlatformOption | string>,
    value: string,
    onChange: (value: string) => void,
): CustomFieldResult {
    const field = el('div', {class: 'download-field'},
        el('label', {}, label),
    );
    const select = makeCustomSelect(options, value, onChange);
    field.appendChild(select.wrap);
    return {field, select};
}

function createX64Field(
    labelText: string,
    options: Array<{ value: string; label: string }>,
    value: string,
    onChange: (value: string) => void,
    onInfoClick: () => void,
): CustomFieldResult {
    const infoBtn = el('button', {
        type: 'button',
        class: 'x64-info-btn',
        title: t('download.x64InfoTitle'),
        'aria-label': t('download.x64InfoTitle'),
        onClick: (e: MouseEvent) => {
            e.stopPropagation();
            onInfoClick();
        },
    }, '?');

    const label = el('div', {class: 'download-field-label'},
        el('span', {}, labelText),
        infoBtn,
    );

    const field = el('div', {class: 'download-field download-field-x64'}, label);
    const select = makeCustomSelect(options, value, onChange);
    field.appendChild(select.wrap);
    return {field, select};
}

function createX64InfoDialog(): X64DialogInstance {
    const backdrop = el('div', {class: 'modal-backdrop', id: 'x64-info-backdrop'});
    const closeBtn = el('button', {
        type: 'button',
        class: 'close-btn',
        id: 'x64-info-close-btn',
        'aria-label': t('modal.close'),
    }, '×');

    const modalBody = el('div', {class: 'modal-body x64-modal-body'},
        el('div', {class: 'x64-version-list'},
            el('div', {class: 'x64-version-item'},
                el('h4', {class: 'x64-version-name'}, 'v1'),
                el('p', {class: 'x64-version-desc'}, t('download.x64V1Desc')),
            ),
            el('div', {class: 'x64-version-item'},
                el('h4', {class: 'x64-version-name'}, 'v2'),
                el('p', {class: 'x64-version-desc'}, t('download.x64V2Desc')),
            ),
            el('div', {class: 'x64-version-item'},
                el('h4', {class: 'x64-version-name'}, 'v3'),
                el('p', {class: 'x64-version-desc'}, t('download.x64V3Desc')),
            ),
            el('div', {class: 'x64-version-item'},
                el('h4', {class: 'x64-version-name'}, 'v4'),
                el('p', {class: 'x64-version-desc'}, t('download.x64V4Desc')),
            ),
        ),
        el('div', {class: 'x64-advice-box'},
            el('h4', {class: 'x64-advice-title'}, t('download.x64AdviceTitle')),
            el('p', {class: 'x64-advice-desc'}, t('download.x64AdviceDesc')),
        ),
    );

    const dialogEl = el('div', {
            id: 'x64-info-modal',
            class: 'modal x64-info-modal',
            style: {display: 'none'},
        },
        backdrop,
        el('div', {class: 'modal-content x64-modal-content', style: {maxWidth: '560px'}},
            closeBtn,
            el('div', {class: 'modal-header'},
                el('h3', {class: 'modal-title'}, t('download.x64DialogTitle')),
                el('p', {class: 'modal-subtitle'}, t('download.x64DialogSubtitle')),
            ),
            modalBody,
        ),
    );

    document.body.appendChild(dialogEl);

    const chrome = bindModalChrome({
        modal: dialogEl,
        closeTriggers: [closeBtn, backdrop],
        escape: true,
    });

    return {
        dialogEl,
        open: () => chrome?.open(),
        close: () => chrome?.close(),
        destroy: () => {
            chrome?.close();
            dialogEl.remove();
        },
    };
}

function releaseCard({
                         title,
                         badge,
                         badgeClass,
                         date,
                         buildVersion,
                         body,
                         onDownload,
                         statusId,
                         disabled = false,
                         index = 0,
                     }: ReleaseCardOptions): ReleaseCardController {
    const card = el('article', {
        class: 'card release-card release-card-enter',
        style: {
            animationDelay: `${index * 60}ms`,
        },
    });
    const metaParts = [`${t('download.releasedAt')}: ${date || '—'}`];
    if (buildVersion) {
        metaParts.push(`Build ${buildVersion}`);
    }
    const header = el('div', {class: 'release-header'},
        el('div', {},
            el('h3', {class: 'release-title'},
                title,
                badge ? el('span', {class: `release-badge${badgeClass ? ` ${badgeClass}` : ''}`}, badge) : null,
            ),
            el('p', {class: 'release-meta'},
                metaParts.join(' · '),
            ),
        ),
    );
    card.appendChild(header);

    const changelog = el('div', {
        class: `release-changelog${body ? '' : ' is-empty'}`,
        'data-empty': t('download.changelogEmpty'),
    }, body || '');
    card.appendChild(changelog);

    const actions = el('div', {class: 'release-actions'});

    const disabledBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--disabled',
        disabled: true,
        style: disabled ? {} : {display: 'none'},
    }, t('download.buildUnavailable'));

    const primaryBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--primary',
        style: disabled ? {display: 'none'} : {},
        onClick: onDownload,
    }, t('download.downloadBtn'));

    actions.appendChild(disabledBtn);
    actions.appendChild(primaryBtn);
    actions.appendChild(el('span', {class: 'release-status', id: statusId}, ''));
    card.appendChild(actions);

    return {
        card,
        setDisabled(nextDisabled: boolean) {
            disabledBtn.style.display = nextDisabled ? '' : 'none';
            primaryBtn.style.display = nextDisabled ? 'none' : '';
        },
    };
}

function setStatus(id: string, message?: string, kind?: 'error' | 'ok' | null): void {
    const elStatus = document.getElementById(id);
    if (!elStatus) return;
    elStatus.textContent = message || '';
    elStatus.classList.toggle('is-error', kind === 'error');
    elStatus.classList.toggle('is-ok', kind === 'ok');
}

/**
 * Ask whether a raw Brotli package should be downloaded directly or converted to legacy ZIP.
 */
function chooseBrotliDownloadFormat(filename: string): Promise<BrotliDownloadChoice> {
    return new Promise((resolve) => {
        const backdrop = el('div', {class: 'modal-backdrop'});
        const close = el('button', {type: 'button', class: 'close-btn', 'aria-label': t('modal.close')}, '×');
        const modal = el('div', {class: 'modal', style: {display: 'none'}},
            backdrop,
            el('div', {class: 'modal-content brotli-download-modal'},
                close,
                el('div', {class: 'modal-header'},
                    el('h3', {class: 'modal-title'}, t('download.brotliChoiceTitle')),
                    el('p', {class: 'modal-subtitle'}, t('download.brotliChoiceBody', {file: filename})),
                ),
                el('div', {class: 'modal-footer brotli-download-actions'},
                    el('button', {
                        type: 'button',
                        class: 'pill-btn',
                        'data-choice': 'brotli'
                    }, t('download.keepBrotli')),
                    el('button', {
                        type: 'button',
                        class: 'pill-btn pill-btn--primary',
                        'data-choice': 'zip'
                    }, t('download.convertZip')),
                ),
            ),
        );
        document.body.appendChild(modal);
        let settled = false;
        const settle = (choice: BrotliDownloadChoice): void => {
            if (settled) return;
            settled = true;
            document.removeEventListener('keydown', handleEscape);
            closeModalWithAnim(modal, () => modal.remove());
            resolve(choice);
        };
        const handleEscape = (event: KeyboardEvent): void => {
            if (event.key === 'Escape') settle(null);
        };
        close.addEventListener('click', () => settle(null));
        backdrop.addEventListener('click', () => settle(null));
        modal.querySelectorAll('[data-choice]').forEach((button) => {
            button.addEventListener('click', () => {
                const choice = button.getAttribute('data-choice') as BrotliDownloadChoice;
                settle(choice);
            });
        });
        document.addEventListener('keydown', handleEscape);
        openModalWithAnim(modal);
    });
}

function triggerBlobDownload(blob: Blob, filename: string): void {
    const url = URL.createObjectURL(blob);
    triggerBrowserDownload(url, filename);
    window.setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

/**
 * Render the download page: stable/preview channels from the official update host.
 */
export async function renderDownload({root}: RouteContext): Promise<CleanupFunction> {
    root.innerHTML = '';
    document.title = `RenoP — ${t('download.title')}`;

    let channel = 'stable';
    let currentPage = 1;
    let cachedReleases: ReleaseCardItem[] | null = null;
    let listRequestId = 0;
    const platform = loadSavedPlatform();
    let os = platform.os;
    let mainArch = platform.arch.startsWith('amd64') ? 'amd64' : platform.arch;
    let x64Version = platform.arch.startsWith('amd64') ? platform.arch : 'amd64';

    function getEffectiveArch(): string {
        return mainArch === 'amd64' ? x64Version : mainArch;
    }

    const hero = el('header', {class: 'page-hero'},
        el('h1', {}, t('download.title')),
    );

    const tabsContainer = el('div', {class: 'tabs-container'},
        el('div', {class: 'tabs'},
            el('button', {
                type: 'button',
                class: 'tab active',
                'data-channel': 'stable',
            }, t('download.stable')),
            el('button', {
                type: 'button',
                class: 'tab',
                'data-channel': 'preview',
            }, t('download.preview')),
        ),
    );

    const tabsEl = tabsContainer.querySelector('.tabs') as HTMLElement;
    registerTabContainer(tabsEl);

    let renderedCardControllers: ReleaseCardController[] = [];

    function updatePlatformState(): void {
        const effectiveArch = getEffectiveArch();
        renderedCardControllers.forEach((ctrl) => {
            if (!ctrl.release) return;
            const target = findTargetForPlatform(ctrl.release.targets, os, effectiveArch);
            const isAvailable = (ctrl.release.downloadable !== false) && Boolean(target?.file);
            ctrl.setDisabled(!isAvailable);
        });
    }

    const x64Dialog = createX64InfoDialog();

    const osField = createCustomField(t('download.os'), PLATFORMS.os, os, (v) => {
        os = v;
        mainArch = archField.select.setOptions(getArchOptionsForOs(os), mainArch);
        syncX64Visibility();
        savePlatform(os, getEffectiveArch());
        ensurePlatform();
        updatePlatformState();
    });

    const archField = createCustomField(
        t('download.arch'),
        getArchOptionsForOs(os),
        mainArch,
        (v) => {
            mainArch = v;
            syncX64Visibility();
            savePlatform(os, getEffectiveArch());
            ensurePlatform();
            updatePlatformState();
        },
    );

    const x64Field = createX64Field(
        t('download.x64Version'),
        X64_VERSIONS,
        x64Version,
        (v) => {
            x64Version = v;
            savePlatform(os, getEffectiveArch());
            ensurePlatform();
            updatePlatformState();
        },
        () => x64Dialog.open(),
    );

    function syncX64Visibility(): void {
        if (mainArch === 'amd64') {
            x64Field.field.classList.add('is-visible');
        } else {
            x64Field.field.classList.remove('is-visible');
        }
    }

    syncX64Visibility();

    const toolbar = el('div', {class: 'download-toolbar'},
        osField.field,
        archField.field,
        x64Field.field,
    );

    const platformWarn = el('p', {
        class: 'platform-required',
        style: {display: 'none'},
    }, t('download.platformRequired'));

    const list = el('div', {class: 'download-list'});
    const paginationWrapper = el('div', {class: 'download-pagination-wrapper'});

    root.appendChild(hero);
    root.appendChild(tabsContainer);
    root.appendChild(toolbar);
    root.appendChild(platformWarn);
    root.appendChild(list);
    root.appendChild(paginationWrapper);

    requestAnimationFrame(() => updateTabIndicator(tabsEl));

    function ensurePlatform(): boolean {
        const ok = platformSelected(os, getEffectiveArch());
        platformWarn.style.display = ok ? 'none' : 'block';
        return ok;
    }

    function setActiveTab(nextChannel: string): void {
        if (channel === nextChannel) return;
        channel = nextChannel;
        currentPage = 1;
        cachedReleases = null;

        tabsEl.querySelectorAll('.tab').forEach((b) => {
            b.classList.toggle('active', b.getAttribute('data-channel') === nextChannel);
        });
        updateTabIndicator(tabsEl);

        retriggerClass(list, 'is-switching');

        void fetchAndRender();
    }

    tabsEl.querySelectorAll('.tab').forEach((btn) => {
        btn.addEventListener('click', () => {
            const next = btn.getAttribute('data-channel');
            if (next) setActiveTab(next);
        });
    });

    async function downloadPackage(
        channelKey: 'stable' | 'nightly',
        release: { version?: string; tag?: string; downloadable?: boolean; targets: ParsedTarget[] },
        statusId: string,
    ): Promise<void> {
        if (!ensurePlatform()) return;
        const version = release.version || release.tag || '';
        const selectedOS = os;
        const selectedArch = getEffectiveArch();
        const target = findTargetForPlatform(release.targets, selectedOS, selectedArch);
        if (!target?.file || (!target.downloadUrl && !version)) {
            setStatus(statusId, t('download.noAsset'), 'error');
            return;
        }
        const url = packageDownloadUrl(channelKey, version, target.file, target.downloadUrl, release.downloadable);
        const targetArch = String(target.arch || selectedArch).toLowerCase().replace(/^amd64v1$/, 'amd64');
        const brotli = isBrotliUpdateTarget(target);
        const choice = brotli ? await chooseBrotliDownloadFormat(target.file) : 'zip';
        if (!choice) return;
        try {
            const converted = await downloadVerifiedUpdate({
                url,
                size: target.size,
                uncompressedSize: target.uncompressedSize,
                sha256: target.sha256,
                executableName: target.executable || (selectedOS === 'windows' ? 'renop.exe' : 'renop'),
                filename: target.file,
                format: brotli ? 'brotli' : 'zip',
                os: selectedOS,
                arch: targetArch,
            }, choice === 'zip', (phase: string, progress?: number) => {
                const key = phase === 'download' ? 'download.brotliDownloading' : 'download.brotliConverting';
                setStatus(statusId, t(key, {progress: Number(progress) || 0}));
            });
            triggerBlobDownload(converted.blob, converted.filename);
            setStatus(statusId, t('download.ready'), 'ok');
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : String(error || '');
            const key = message === 'integrity_failed'
                ? 'download.brotliIntegrityFailed'
                : /^(signature_|key_status_)/.test(message) ? 'download.verificationFailed' : 'download.brotliConvertFailed';
            setStatus(statusId, t(key), 'error');
        }
    }

    function animateAndRenderPage(): void {
        retriggerClass(list, 'is-switching');
        renderPageContent();
    }

    function renderPageContent(): void {
        clear(list);
        clear(paginationWrapper);
        renderedCardControllers = [];

        const releases = cachedReleases || [];
        if (!releases.length) {
            list.appendChild(el('p', {class: 'download-empty animate-fade-in'}, t('download.noReleases')));
            return;
        }

        const isStable = channel === 'stable';
        const pageSize = STABLE_PAGE_SIZE;
        const totalPages = Math.ceil(releases.length / pageSize) || 1;

        if (currentPage > totalPages) currentPage = totalPages;
        if (currentPage < 1) currentPage = 1;

        const startIdx = (currentPage - 1) * pageSize;
        const pageReleases = releases.slice(startIdx, startIdx + pageSize);

        pageReleases.forEach((rel, index) => {
            const globalIndex = startIdx + index;
            const statusId = `status-${channel}-${globalIndex}`;
            const target = findTargetForPlatform(rel.targets, os, getEffectiveArch());
            const isAvailable = (rel.downloadable !== false) && Boolean(target?.file);
            let ctrl: ReleaseCardController;
            if (isStable) {
                ctrl = releaseCard({
                    title: rel.tag || rel.name,
                    badge: t('download.stableBadge'),
                    date: formatDate(rel.publishedAt, getCurrentLang()),
                    buildVersion: rel.buildVersion,
                    body: rel.body,
                    statusId,
                    index,
                    disabled: !isAvailable,
                    onDownload: () => downloadPackage('stable', {
                        version: rel.id || rel.tag,
                        tag: rel.tag,
                        downloadable: rel.downloadable,
                        targets: rel.targets,
                    }, statusId),
                });
            } else {
                ctrl = releaseCard({
                    title: rel.name || t('download.latestPreview'),
                    badge: t('download.previewBadge'),
                    badgeClass: 'release-badge--preview',
                    date: formatDate(rel.publishedAt, getCurrentLang()),
                    buildVersion: rel.buildVersion,
                    body: rel.body,
                    statusId,
                    index,
                    disabled: !isAvailable,
                    onDownload: () => downloadPackage('nightly', {
                        version: rel.version,
                        tag: rel.tag,
                        downloadable: rel.downloadable,
                        targets: rel.targets,
                    }, statusId),
                });
            }
            ctrl.release = rel;
            ctrl.globalIndex = globalIndex;
            renderedCardControllers.push(ctrl);
            list.appendChild(ctrl.card);
        });

        if (totalPages > 1) {
            const prevBtn = el('button', {
                type: 'button',
                class: `pill-btn pill-btn--soft pill-btn--sm${currentPage <= 1 ? ' pill-btn--disabled' : ''}`,
                disabled: currentPage <= 1,
                onClick: () => {
                    if (currentPage > 1) {
                        currentPage--;
                        animateAndRenderPage();
                    }
                },
            }, t('download.prev'));

            const pageInfo = el('span', {class: 'download-page-info'},
                t('download.page', {page: currentPage, total: totalPages})
            );

            const nextBtn = el('button', {
                type: 'button',
                class: `pill-btn pill-btn--soft pill-btn--sm${currentPage >= totalPages ? ' pill-btn--disabled' : ''}`,
                disabled: currentPage >= totalPages,
                onClick: () => {
                    if (currentPage < totalPages) {
                        currentPage++;
                        animateAndRenderPage();
                    }
                },
            }, t('download.next'));

            paginationWrapper.appendChild(
                el('div', {class: 'download-pagination'},
                    prevBtn,
                    pageInfo,
                    nextBtn,
                )
            );
        }
    }

    async function fetchAndRender(): Promise<void> {
        const requestId = ++listRequestId;
        const requestedChannel = channel;

        clear(list);
        clear(paginationWrapper);
        list.appendChild(el('p', {class: 'download-loading animate-fade-in'}, t('download.loading')));

        try {
            let releases: ReleaseCardItem[] = [];
            if (requestedChannel === 'stable') {
                releases = await fetchStableReleases(getCurrentLang());
            } else {
                releases = await fetchPreviewReleases(getCurrentLang());
            }

            if (requestId !== listRequestId || channel !== requestedChannel) return;

            cachedReleases = releases || [];
            renderPageContent();
        } catch (err) {
            if (requestId !== listRequestId) return;
            console.error(err);
            clear(list);
            clear(paginationWrapper);
            list.appendChild(el('p', {class: 'download-error animate-fade-in'}, t('download.loadError')));
        }
    }

    ensurePlatform();
    await fetchAndRender();

    return () => {
        listRequestId += 1;
        osField.select.destroy();
        archField.select.destroy();
        x64Field.select.destroy();
        x64Dialog.destroy();
    };
}
