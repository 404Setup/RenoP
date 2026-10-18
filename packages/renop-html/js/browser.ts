/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t, updatePageTranslations} from './i18n.js';
import {showAlert, showConfirm} from './alert.js';
import {fetchProto, getAuthHeaders} from './api.js';
import {createBreadcrumbLink, createBreadcrumbSep, createFileItem, createMetaGrid, RenopDialog} from './components.js';
import {
    type FileItemDeleteDetail,
    type FileItemNavigationDetail,
    type FileItemSignatureDetail
} from './components/file-item.js';
import {lockElementHeight, morphElementHeight} from '@renop/ui/height-anim';
import {
    applyAdjustments,
    breadcrumbPathParts,
    decodePathSegment,
    encodePathSegment,
    formatBytes,
    initUtils,
} from './browser/utils.js';
import {hideSnippets, updateSnippets} from './browser/snippets.js';
import {initUpload, updateUploadZone} from './browser/upload.js';
import {fetchRepoDetails, hideRepoStats, updateRepoStats} from './browser/stats.js';
import {localizeRepositorySearch, updateRepositorySearch} from './browser/search.js';
import {FileDetails, type FileDetailsData, GpgSignatureDetails, type RepoDetailsResponseData} from '@renop/proto';
import {getRepositoryFormat} from './repository-formats.js';
import {getRepositoryBrowserEngine, hideOtherRepositoryEngines} from './browser/engines.js';
import {formatTimestamp} from './time.js';
import {caughtErrorMessage, localizedResponseError} from './response-errors.js';

export interface BreadcrumbItem {
    name: string;
    path: string;
}

export interface FileItemData {
    name: string;
    path: string;
    size?: number;
    is_dir?: boolean;
    modified_at?: string;
    sha256?: string;
}

export interface RepositoryDetailsData {
    name: string;
    format: string;
    is_public?: boolean;
    storage_name?: string;
    [key: string]: unknown;
}

export type RepositoryFormat =
    'maven'
    | 'cargo'
    | 'npm'
    | 'docker'
    | 'apk'
    | 'apt'
    | 'rpm'
    | 'conda'
    | 'conan'
    | 'files';

const fileList = document.getElementById('file-list') as HTMLElement | null;
const fileListContainer = document.getElementById('file-list-container') as HTMLElement | null;
const emptyState = document.getElementById('empty-state') as HTMLElement | null;
const errorState = document.getElementById('error-state') as HTMLElement | null;
const breadcrumbLinks = document.getElementById('breadcrumb-links') as HTMLElement | null;
const browserAdjustments = document.querySelector('.browser-adjustments') as HTMLElement | null;

let currentLoadSeq = 0;
let listTransitionTimer: ReturnType<typeof setTimeout> | null = null;
let lastDirectoryPath = '';
let currentRepositoryFormat: string = 'maven';
let currentRepoDetailsPromise: Promise<RepoDetailsResponseData | null> | null = null;
let currentRepoDetails: RepoDetailsResponseData | null = null;
let currentRepositoryName = '';
let currentDirectoryPath = '';

export function getCurrentRepositoryName(): string {
    return currentRepositoryName;
}

export function getCurrentRepositoryFormat(): RepositoryFormat {
    return currentRepositoryFormat as RepositoryFormat;
}

export function getCurrentDirectoryPath(): string {
    return currentDirectoryPath;
}

export function setRepositoryContext(name: string, format: RepositoryFormat, path: string = ''): void {
    currentRepositoryName = name;
    currentRepositoryFormat = format;
    currentDirectoryPath = path;
}

const MAX_PREFETCH_CACHE_ENTRIES = 128;
const prefetchCache = new Map<string, HTMLLinkElement | null>();

/**
 * Drop repository-detail reuse after settings change a mutable policy or Maven layout.
 */
function handleRepositorySettingsChanged(event: CustomEvent): void {
    if (String(event.detail?.repository || '') !== currentRepositoryName) return;
    currentRepoDetails = null;
    currentRepoDetailsPromise = null;
    currentRepositoryName = '';
}

window.addEventListener('repositorySettingsChanged', handleRepositorySettingsChanged as EventListener);

/**
 * Prefetch a URL once via a `<link rel="prefetch">` tag (deduped).
 */
function prefetchUrl(url: string): void {
    if (!url || prefetchCache.has(url)) return;
    if (prefetchCache.size >= MAX_PREFETCH_CACHE_ENTRIES) {
        const oldest = prefetchCache.keys().next().value;
        if (oldest) {
            prefetchCache.get(oldest)?.remove();
            prefetchCache.delete(oldest);
        }
    }
    const link = document.createElement('link');
    link.rel = 'prefetch';
    link.href = url;
    prefetchCache.set(url, link);
    link.addEventListener('load', () => {
        link.remove();
        if (prefetchCache.get(url) === link) prefetchCache.set(url, null);
    }, {once: true});
    link.addEventListener('error', () => {
        link.remove();
        if (prefetchCache.get(url) === link) prefetchCache.delete(url);
    }, {once: true});
    document.head.appendChild(link);
}

/**
 * Wait for a CSS transition on `el` to end, or fall back after `timeoutMs`.
 */
function waitForTransition(el: HTMLElement | null, timeoutMs: number = 280): Promise<void> {
    if (!el) return Promise.resolve();
    return new Promise(resolve => {
        let settled = false;
        const done = (): void => {
            if (settled) return;
            settled = true;
            el.removeEventListener('transitionend', onEnd);
            resolve();
        };
        const onEnd = (e: Event): void => {
            if (e.target === el) done();
        };
        el.addEventListener('transitionend', onEnd);
        setTimeout(done, timeoutMs);
    });
}

/**
 * Start a file-list navigation transition (exit / loading state).
 */
async function beginListTransition(direction: 'fade' | 'forward' | 'backward' = 'fade'): Promise<void> {
    if (!fileListContainer) return;
    if (listTransitionTimer) {
        clearTimeout(listTransitionTimer);
        listTransitionTimer = null;
    }

    const hasContent = fileListContainer.classList.contains('is-ready')
        || fileListContainer.classList.contains('is-empty')
        || fileListContainer.classList.contains('is-error');

    lockElementHeight(fileListContainer);

    fileListContainer.classList.remove('is-ready', 'is-empty', 'is-error', 'is-nav-forward', 'is-nav-backward', 'is-nav-fade', 'is-exiting');
    fileListContainer.classList.add('is-loading', `is-nav-${direction}`);

    if (direction === 'backward') {
        return;
    }

    if (hasContent) {
        fileListContainer.classList.add('is-exiting');
        await waitForTransition(fileListContainer.querySelector('.file-list-viewport') as HTMLElement | null, 220);
        fileListContainer.classList.remove('is-exiting');
    }
}

/**
 * Finish a file-list transition into ready, empty, or error mode.
 */
function finishListTransition(mode: 'ready' | 'empty' | 'error' = 'ready'): void {
    if (!fileListContainer) return;

    fileListContainer.classList.remove('is-loading', 'is-exiting', 'is-ready', 'is-empty', 'is-error');
    void fileListContainer.offsetWidth;
    fileListContainer.classList.add('is-entering');
    if (mode === 'empty') fileListContainer.classList.add('is-empty');
    else if (mode === 'error') fileListContainer.classList.add('is-error');
    else fileListContainer.classList.add('is-ready');

    morphElementHeight(fileListContainer, null, {duration: 340});

    if (listTransitionTimer) clearTimeout(listTransitionTimer);
    listTransitionTimer = setTimeout(() => {
        fileListContainer?.classList.remove('is-entering', 'is-nav-forward', 'is-nav-backward', 'is-nav-fade');
        listTransitionTimer = null;
    }, 420);
}

/**
 * Whether `path` is a single-segment repository root (not a static asset path).
 */
function isRepoRootPath(path: string): boolean {
    const raw = (path || '').split('?')[0].split('#')[0];
    const parts = raw.split('/').filter(p => p.length > 0);
    if (parts.length !== 1) return false;
    const name = parts[0];
    if (name === 'index.html') return false;
    return !['css', 'js', 'svg', 'api', 'javadocs', 'assets'].includes(name);
}

/**
 * Set the empty-state copy for either a repo root or a nested directory.
 */
function updateEmptyStateMessage(path: string): void {
    if (!emptyState) return;
    const isRepoRoot = isRepoRootPath(path);
    const key = isRepoRoot ? 'browser.repoEmptyState' : 'browser.emptyState';
    emptyState.setAttribute('data-i18n', key);
    emptyState.textContent = t(key);
}

/**
 * Toggle visibility of the empty, error, and file-list panels.
 */
function setStateVisibility({empty = false, error = false}: { empty?: boolean; error?: boolean } = {}): void {
    if (emptyState) {
        emptyState.hidden = !empty;
        if (!empty) {
            emptyState.style.removeProperty('display');
        }
    }
    if (errorState) {
        errorState.hidden = !error;
        if (!error) {
            errorState.style.removeProperty('display');
        }
    }
    if (fileList) {
        fileList.hidden = empty || error;
        if (empty || error) {
            fileList.style.removeProperty('display');
        }
    }
}

/**
 * Switch the main browser column between the root file tree and a format-specific repository view.
 */
function setRepositoryContentMode(format: string = ''): void {
    const customMode = Boolean(getRepositoryBrowserEngine(format));
    if (fileListContainer) {
        fileListContainer.hidden = customMode;
        if (customMode) {
            fileListContainer.style.removeProperty('height');
            fileListContainer.style.removeProperty('overflow');
            fileListContainer.style.removeProperty('box-sizing');
            fileListContainer.classList.remove(
                'is-loading', 'is-exiting', 'is-entering', 'is-ready', 'is-empty', 'is-error',
                'is-nav-forward', 'is-nav-backward', 'is-nav-fade'
            );
        }
    }
    if (browserAdjustments instanceof HTMLElement) browserAdjustments.hidden = customMode;
    hideOtherRepositoryEngines(format);
}

/**
 * Animate a file list item out, then remove it from the DOM.
 */
function removeFileItemAnimated(item: HTMLElement | null): Promise<void> {
    return new Promise(resolve => {
        if (!item || !item.parentNode) {
            resolve();
            return;
        }
        if (!item.classList.contains('is-removing')) {
            item.classList.add('is-removing');
        }
        item.style.setProperty('--remove-index', '0');
        let settled = false;
        const finish = (): void => {
            if (settled) return;
            settled = true;
            if (item.parentNode) item.remove();
            resolve();
        };
        item.addEventListener('animationend', finish, {once: true});
        setTimeout(finish, 420);
    });
}

/**
 * If no non-removing file items remain, show the empty state for `path`.
 */
function showEmptyIfNoFiles(path: string): void {
    if (!fileList) return;
    const remaining = Array.from(fileList.children).filter(li => !li.classList.contains('is-removing'));
    if (remaining.length === 0) {
        fileList.innerHTML = '';
        updateEmptyStateMessage(path);
        setStateVisibility({empty: true});
        finishListTransition('empty');
    }
}

initUtils(() => loadDirectory(window.location.pathname));
initUpload();

/**
 * Render or reconcile the breadcrumb trail and up-directory control for `path`.
 */
export function renderBreadcrumb(path: string): void {
    if (!breadcrumbLinks) return;

    const upDirBtn = document.getElementById('up-dir-btn') as HTMLAnchorElement | null;
    if (upDirBtn) {
        upDirBtn.removeEventListener('click', navigate as EventListener);
        upDirBtn.addEventListener('click', navigate as EventListener);

        if (!path || path === '/') {
            const hideNow = (): void => {
                upDirBtn.hidden = true;
                upDirBtn.style.display = 'none';
                upDirBtn.classList.remove('is-visible', 'is-hiding');
            };
            if (upDirBtn.classList.contains('is-visible') && !upDirBtn.classList.contains('is-hiding')) {
                upDirBtn.classList.remove('is-visible');
                upDirBtn.classList.add('is-hiding');
                const onHideEnd = (e?: AnimationEvent): void => {
                    if (e && e.target !== upDirBtn) return;
                    hideNow();
                };
                upDirBtn.addEventListener('animationend', onHideEnd as EventListener, {once: true});
                setTimeout(hideNow, 220);
            } else if (!upDirBtn.classList.contains('is-hiding')) {
                hideNow();
            }
        } else {
            upDirBtn.classList.remove('is-hiding');
            upDirBtn.hidden = false;
            upDirBtn.style.display = 'inline-flex';
            if (!upDirBtn.classList.contains('is-visible')) {
                requestAnimationFrame(() => upDirBtn.classList.add('is-visible'));
            }
            const pathParts = breadcrumbPathParts(path, currentRepositoryFormat);
            if (pathParts.length <= 1) {
                upDirBtn.href = '/';
            } else {
                pathParts.pop();
                upDirBtn.href = '/' + pathParts.join('/');
            }
        }
    }

    const parts = breadcrumbPathParts(path, currentRepositoryFormat);

    interface DesiredBreadcrumb {
        type: 'link' | 'sep';
        href?: string;
        text: string;
        isCurrent?: boolean;
        i18nKey?: string;
    }

    const desired: DesiredBreadcrumb[] = [];
    desired.push({
        type: 'link',
        href: '/',
        text: t('browser.root'),
        isCurrent: parts.length === 0,
        i18nKey: 'browser.root'
    });
    let currentPath = '';
    for (let i = 0; i < parts.length; i++) {
        currentPath += '/' + parts[i];
        const isLast = i === parts.length - 1;
        const decoded = decodePathSegment(parts[i]);
        const packagesRoute = (currentRepositoryFormat === 'cargo' || currentRepositoryFormat === 'npm') &&
            i === 1 && decoded === 'packages';
        desired.push({type: 'sep', text: '/'});
        desired.push({
            type: 'link',
            href: currentPath,
            text: packagesRoute ? t(currentRepositoryFormat === 'npm' ? 'npm.packages' : 'cargo.packagesTitle') : decoded,
            isCurrent: isLast,
            i18nKey: packagesRoute ? (currentRepositoryFormat === 'npm' ? 'npm.packages' : 'cargo.packagesTitle') : undefined
        });
    }

    const existing = Array.from(breadcrumbLinks.children);
    let matchCount = 0;
    for (let i = 0; i < Math.min(existing.length, desired.length); i++) {
        const el = existing[i] as HTMLElement;
        const des = desired[i];
        if (des.type === 'sep' && el.classList.contains('breadcrumb-sep')) {
            matchCount++;
        } else if (des.type === 'link' && el.classList.contains('breadcrumb-seg') && el.getAttribute('href') === des.href) {
            el.classList.toggle('is-current', Boolean(des.isCurrent));
            if (des.isCurrent) el.setAttribute('aria-current', 'page');
            else el.removeAttribute('aria-current');
            if (des.i18nKey) {
                el.setAttribute('data-i18n', des.i18nKey);
                el.textContent = des.text;
            } else {
                el.removeAttribute('data-i18n');
            }
            matchCount++;
        } else {
            break;
        }
    }

    for (let i = existing.length - 1; i >= matchCount; i--) {
        existing[i].remove();
    }

    for (let i = matchCount; i < desired.length; i++) {
        const des = desired[i];
        if (des.type === 'sep') {
            breadcrumbLinks.appendChild(createBreadcrumbSep(i));
        } else {
            breadcrumbLinks.appendChild(createBreadcrumbLink({
                href: des.href || '/',
                text: des.text,
                isCurrent: des.isCurrent,
                i18nKey: des.i18nKey,
                index: i,
                onClick: navigate
            }));
        }
    }

    requestAnimationFrame(() => {
        breadcrumbLinks.scrollLeft = breadcrumbLinks.scrollWidth;
    });
}

/**
 * Build a file/directory list item with navigate, delete, and prefetch hooks.
 */
function createFileItemElement(file: FileDetailsData, index: number, path: string): HTMLElement {
    const formattedSize = file.type === 'FILE' && file.content_length !== undefined ? formatBytes(file.content_length) : null;
    const item = createFileItem(file, index, path, {
        formattedSize: formattedSize || undefined,
        allowDelete: currentRepositoryFormat !== 'cargo',
        onNavigate: (detail: FileItemNavigationDetail) => navigate(detail.event),
        onDelete: async (detail: FileItemDeleteDetail) => {
            if (await showConfirm(t('browser.confirmDelete', {name: detail.fileName}))) {
                try {
                    const delResp = await fetch(detail.fullPath, {method: 'DELETE', headers: getAuthHeaders()});
                    if (delResp.ok) {
                        showAlert(t('browser.deleteSuccess', {name: detail.fileName}), 'success');
                        await removeFileItemAnimated(item);
                        showEmptyIfNoFiles(path);
                    } else {
                        showAlert(t('browser.failedDelete'), 'error');
                    }
                } catch (err) {
                    console.error('Delete failed', err);
                    showAlert(t('browser.failedDelete'), 'error');
                }
            }
        },
        onSignature: (detail: FileItemSignatureDetail) => openSignatureDetails(detail)
    });

    const fullPath = (path.endsWith('/') ? path : path + '/') + encodePathSegment(file.name || '');
    const link = item.querySelector('.file-item-link');
    if (link && file.type === 'DIRECTORY') {
        const prefetchDirectoryDetails = (): void => {
            prefetchUrl(`/api/repositories/details${fullPath}`);
        };
        link.addEventListener('mouseenter', prefetchDirectoryDetails, {once: true});
    }

    const previewBtn = item.querySelector('.file-action-btn--docs, .file-action-btn--preview') as HTMLAnchorElement | null;
    if (previewBtn) {
        previewBtn.addEventListener('mouseenter', () => prefetchUrl(previewBtn.href), {once: true});
    }
    return item;
}

/**
 * Format a signature timestamp for the current browser locale.
 */
function formatSignatureTime(value?: number | string | null): string {
    return formatTimestamp(value ? Number(value) : null, {fallback: t('common.none')});
}

/**
 * Fetch and display verified GPG signature details for an artifact path.
 */
async function openSignatureDetails({fullPath}: { fullPath: string }): Promise<void> {
    try {
        const {response, data} = await fetchProto(`/api/repositories/signatures${fullPath}`, GpgSignatureDetails);
        if (!response.ok || !data) {
            showAlert(t('browser.signatureLoadFailed'), 'error');
            return;
        }
        const details = createMetaGrid([
            {label: t('browser.signatureIdentity'), value: data.primary_identity || t('common.none')},
            {label: t('browser.signatureFingerprint'), value: data.fingerprint || '', isCode: true},
            {label: t('browser.signatureKeyId'), value: data.key_id || '', isCode: true},
            {label: t('browser.signatureUploader'), value: data.uploader || ''},
            {label: t('browser.signatureCreated'), value: formatSignatureTime(data.signature_created_at)},
            {label: t('browser.signatureVerified'), value: formatSignatureTime(data.verified_at)},
            {label: t('browser.signatureHash'), value: data.hash_algorithm || ''},
            {label: t('browser.signatureAlgorithm'), value: data.public_key_algorithm || ''}
        ]);
        RenopDialog.show({
            id: 'gpg-signature-details-dialog',
            maxWidth: '620px',
            icon: 'fileLock',
            title: t('browser.signatureDetails'),
            subtitle: data.artifact_path || '',
            body: details,
            footer: [{
                text: t('common.ok'),
                className: 'action-btn primary-btn',
                onClick: (_event: Event, dialog: RenopDialog) => dialog.close(true)
            }]
        });
    } catch (error) {
        console.error('Failed to load GPG signature details', error);
        showAlert(t('browser.signatureLoadFailed'), 'error');
    }
}

/**
 * Insert `node` at a visible (non-removing) index in `list`.
 */
function insertAtVisibleIndex(list: HTMLElement, node: HTMLElement, visibleIndex: number): void {
    const visible = Array.from(list.children).filter(
        c => c !== node && !c.classList.contains('is-removing')
    );
    const ref = visible[visibleIndex];
    if (ref) {
        list.insertBefore(node, ref);
        return;
    }
    const firstRemoving = Array.from(list.children).find(
        c => c !== node && c.classList.contains('is-removing')
    );
    if (firstRemoving) {
        list.insertBefore(node, firstRemoving);
    } else {
        list.appendChild(node);
    }
}

/**
 * Capture bounding rects of visible file items keyed by `data-file-name`.
 */
function captureFileItemRects(list: HTMLElement | null): Map<string, DOMRect> {
    const rects = new Map<string, DOMRect>();
    if (!list) return rects;
    Array.from(list.children).forEach(li => {
        if (li.classList.contains('is-removing')) return;
        const name = (li as HTMLElement).dataset.fileName;
        if (!name) return;
        rects.set(name, li.getBoundingClientRect());
    });
    return rects;
}

/**
 * FLIP-animate surviving file items from previous rects to their new positions.
 */
function animateFileListFLIP(list: HTMLElement | null, firstRects: Map<string, DOMRect> | null): void {
    if (!list || !firstRects || firstRects.size === 0) return;
    if (typeof window !== 'undefined' && window.matchMedia
        && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    Array.from(list.children).forEach(li => {
        if (li.classList.contains('is-removing') || li.classList.contains('file-item--added')) {
            return;
        }
        const htmlLi = li as HTMLElement;
        const name = htmlLi.dataset.fileName;
        if (!name) return;
        const firstRect = firstRects.get(name);
        if (!firstRect) return;

        const lastRect = htmlLi.getBoundingClientRect();
        const dx = firstRect.left - lastRect.left;
        const dy = firstRect.top - lastRect.top;
        if (dx === 0 && dy === 0) return;

        htmlLi.style.transition = 'none';
        htmlLi.style.transform = `translate3d(${dx}px, ${dy}px, 0)`;

        requestAnimationFrame(() => {
            requestAnimationFrame(() => {
                htmlLi.style.transition = 'transform 0.32s cubic-bezier(0.16, 1, 0.3, 1)';
                htmlLi.style.transform = 'translate3d(0, 0, 0)';
                const clear = (): void => {
                    htmlLi.style.transition = '';
                    htmlLi.style.transform = '';
                    htmlLi.removeEventListener('transitionend', onEnd);
                };
                const onEnd = (e: TransitionEvent): void => {
                    if (e.target === htmlLi && e.propertyName === 'transform') clear();
                };
                htmlLi.addEventListener('transitionend', onEnd as EventListener);
                setTimeout(clear, 360);
            });
        });
    });
}

/**
 * Diff-update the file list in place (add/remove/reorder) with animations.
 */
function renderFileListReconciled(filesToDisplay: FileDetailsData[], path: string): void {
    if (!fileList) return;

    const firstRects = captureFileItemRects(fileList);
    const lockedHeight = fileListContainer
        ? lockElementHeight(fileListContainer)
        : 0;

    const existingMap = new Map<string, HTMLElement>();
    Array.from(fileList.children).forEach(li => {
        const name = (li as HTMLElement).dataset.fileName;
        if (name) existingMap.set(name, li as HTMLElement);
    });

    const newNames = new Set(filesToDisplay.map(f => f.name));

    let removedCount = 0;
    existingMap.forEach((li, name) => {
        if (!newNames.has(name) && !li.classList.contains('is-removing')) {
            li.classList.add('is-removing');
            const idx = removedCount++;
            li.style.setProperty('--remove-index', String(idx));
            const totalTimeout = 380 + idx * 35;
            li.addEventListener('animationend', () => li.remove(), {once: true});
            setTimeout(() => {
                if (li.parentNode) li.remove();
            }, totalTimeout);
        }
    });

    let addedCount = 0;
    filesToDisplay.forEach((file, index) => {
        const existingLi = existingMap.get(file.name || '');
        if (existingLi && !existingLi.classList.contains('is-removing')) {
            existingLi.dataset.index = String(index);
            const shouldBeSigned = file.signed === true;
            const isSigned = existingLi.hasAttribute('signed');
            if (shouldBeSigned !== isSigned) {
                if (shouldBeSigned) {
                    existingLi.setAttribute('signed', '');
                } else {
                    existingLi.removeAttribute('signed');
                }
            }
            const badge = existingLi.querySelector('.file-type-badge');
            if (badge) {
                const i18nKey = badge.getAttribute('data-i18n');
                if (i18nKey) {
                    const translation = t(i18nKey);
                    if (translation) {
                        badge.textContent = translation;
                    }
                }
            }
            insertAtVisibleIndex(fileList, existingLi, index);
        } else {
            const li = createFileItemElement(file, index, path);
            li.classList.add('file-item--added');
            li.style.setProperty('--add-index', String(addedCount++));
            insertAtVisibleIndex(fileList, li, index);

            li.addEventListener('animationend', () => {
                li.classList.remove('file-item--added');
            }, {once: true});
            setTimeout(() => li.classList.remove('file-item--added'), 480 + addedCount * 35);
        }
    });

    animateFileListFLIP(fileList, firstRects);

    if (fileListContainer && lockedHeight > 0) {
        morphElementHeight(fileListContainer, null, {duration: 340});
    }
}

/**
 * Fetch and display directory contents for `path`, with transitions and stats.
 */
export async function loadDirectory(path: string): Promise<void> {
    const seq = ++currentLoadSeq;
    const pathParts = path.split('/').filter(p => p.length > 0);
    const repositoryName = pathParts[0] || '';
    const canReuseFormatDetails = Boolean(getRepositoryBrowserEngine(currentRepositoryFormat, path)) &&
        repositoryName !== '' && repositoryName === currentRepositoryName && currentRepoDetails !== null;

    let direction: 'fade' | 'forward' | 'backward' = 'fade';
    const isSameDirectory = (lastDirectoryPath === path);
    if (lastDirectoryPath && !isSameDirectory) {
        const normLast = lastDirectoryPath.endsWith('/') ? lastDirectoryPath : lastDirectoryPath + '/';
        const normPath = path.endsWith('/') ? path : path + '/';
        if (normPath.startsWith(normLast)) {
            direction = 'forward';
        } else if (normLast.startsWith(normPath)) {
            direction = 'backward';
        }
    }
    lastDirectoryPath = path;

    const exitPromise = (isSameDirectory || canReuseFormatDetails)
        ? Promise.resolve()
        : beginListTransition(direction);

    renderBreadcrumb(path);
    setStateVisibility({empty: false, error: false});

    let repoDetailsPromise: Promise<RepoDetailsResponseData | null> | null = null;
    if (pathParts.length >= 1 && pathParts[0] !== 'index.html') {
        repoDetailsPromise = canReuseFormatDetails
            ? Promise.resolve(currentRepoDetails)
            : fetchRepoDetails(pathParts[0]);
        if (!canReuseFormatDetails) void updateRepoStats(pathParts[0], repoDetailsPromise);
    } else {
        currentRepoDetails = null;
        currentRepositoryName = '';
        void hideRepoStats();
    }
    currentRepoDetailsPromise = repoDetailsPromise || null;
    void updateSnippets(path, repoDetailsPromise);
    void updateUploadZone(path, repoDetailsPromise || undefined);

    try {
        const [directoryResult, repoDetails] = await Promise.all([
            canReuseFormatDetails
                ? Promise.resolve(null)
                : fetchProto(`/api/repositories/details${path}`, FileDetails),
            repoDetailsPromise || Promise.resolve(null)
        ]);
        await exitPromise;
        if (seq !== currentLoadSeq) return;

        currentRepositoryFormat = getRepositoryFormat(repoDetails?.format).id;
        currentRepoDetails = repoDetails;
        currentRepositoryName = repoDetails ? repositoryName : '';
        const engineView = repoDetails && pathParts.length >= 1
            ? getRepositoryBrowserEngine(currentRepositoryFormat, path) : null;
        setRepositoryContentMode(engineView ? currentRepositoryFormat : '');
        updateRepositorySearch(repoDetails ? pathParts[0] : '', currentRepositoryFormat, navigateToPath);
        renderBreadcrumb(path);
        setStateVisibility({empty: false, error: false});

        if (engineView) {
            setStateVisibility({empty: false, error: false});
            await engineView.render(path, repoDetails, navigateToPath);
            return;
        }

        const {response, data} = directoryResult || {};

        if (!response?.ok || !data) {
            throw await localizedResponseError(response, 'browser.errorState');
        }

        if (seq !== currentLoadSeq) return;

        setStateVisibility({empty: false, error: false});

        let filesToDisplay = (data.files || []) as FileDetailsData[];
        filesToDisplay = applyAdjustments(filesToDisplay);

        if (filesToDisplay.length === 0) {
            if (fileList) fileList.innerHTML = '';
            updateEmptyStateMessage(path);
            setStateVisibility({empty: true});
            finishListTransition('empty');
            return;
        }

        if (isSameDirectory && fileList && fileList.children.length > 0) {
            renderFileListReconciled(filesToDisplay, path);
            finishListTransition('ready');
        } else {
            if (fileList) fileList.innerHTML = '';
            filesToDisplay.forEach((file: FileDetailsData, index: number) => {
                const li = createFileItemElement(file, index, path);
                fileList?.appendChild(li);
            });
            finishListTransition('ready');
        }

    } catch (error) {
        await exitPromise;
        if (seq !== currentLoadSeq) return;
        console.error('Error fetching directory details:', error);
        hideSnippets();
        void hideRepoStats();
        setRepositoryContentMode('');
        updateRepositorySearch('', 'maven', navigateToPath);
        if (fileList) fileList.innerHTML = '';
        if (errorState) {
            errorState.textContent = caughtErrorMessage(error, 'browser.errorState');
        }
        setStateVisibility({error: true});
        finishListTransition('error');
    }
}

/**
 * Navigate to an application path and refresh the format-aware repository view.
 */
export function navigateToPath(path: string, replace: boolean = false): void {
    if (!path || typeof path !== 'string' || !path.startsWith('/')) return;
    window.dispatchEvent(new Event('appNavigation'));
    if (replace) window.history.replaceState(null, '', path);
    else window.history.pushState(null, '', path);
    void loadDirectory(path);
}

/**
 * Handle in-app navigation from a breadcrumb or file link click.
 */
export function navigate(event: MouseEvent | CustomEvent): void {
    event.preventDefault();
    const currentTarget = (event.currentTarget || event.target) as HTMLAnchorElement | null;
    if (currentTarget && currentTarget.href) {
        const url = new URL(currentTarget.href);
        navigateToPath(url.pathname);
    }
}

/**
 * Re-render browser text and format-specific snippets after a locale change.
 */
function handleBrowserLanguageChanged(): void {
    const path = lastDirectoryPath || window.location.pathname;
    renderBreadcrumb(path);
    setStateVisibility({empty: false, error: false});
    updatePageTranslations();
    if (emptyState && !emptyState.hidden) {
        updateEmptyStateMessage(path);
    }
    if (errorState && !errorState.hidden && errorState.getAttribute('data-i18n') === 'browser.errorState') {
        errorState.textContent = t('browser.errorState');
    }
    if (fileList) {
        fileList.querySelectorAll('renop-file-item').forEach(item => {
            const fileItem = item as HTMLElement & { render?: () => void };
            if (typeof fileItem.render === 'function') {
                fileItem.render();
            }
        });
    }
    void updateSnippets(path, currentRepoDetailsPromise);
    localizeRepositorySearch();
}

window.addEventListener('languageChanged', handleBrowserLanguageChanged);
