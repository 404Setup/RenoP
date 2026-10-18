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
import {getRepositoryFormat} from '../repository-formats.ts';
import {decodePathSegment} from './utils.ts';
import {copyWithFeedback} from './copy-feedback.ts';

type SnippetContentContainer = HTMLElement & {
    __heightTimeout?: ReturnType<typeof setTimeout> | number;
    __fadeTimeout?: ReturnType<typeof setTimeout> | number;
};

let currentSnippets: Record<string, string> = {};
let snippetUpdateSequence = 0;
let tabsResizeObserver: ResizeObserver | null = null;

/**
 * Return the localized tab label for a snippet type.
 * @param type - Catalog snippet tab ID.
 * @returns Localized or product-standard tab label.
 */
function snippetTabLabel(type: string): string {
    switch (type) {
        case 'native-client':
            return t('details.nativeClientTab');
        case 'gradle-kotlin':
            return 'Gradle Kotlin';
        case 'gradle-groovy':
            return 'Gradle Groovy';
        case 'sbt':
            return 'SBT';
        case 'cargo-registry':
            return t('details.cargoRegistryTab');
        case 'cargo-source':
            return t('details.cargoSourceTab');
        case 'cargo-login':
            return t('details.cargoLoginTab');
        case 'cargo-publish':
            return t('details.cargoPublishTab');
        case 'docker-pull':
            return t('details.dockerPullTab');
        case 'docker-tag':
            return t('details.dockerTagTab');
        case 'docker-push':
            return t('details.dockerPushTab');
        case 'docker-login':
            return t('details.dockerLoginTab');
        case 'npm-config':
            return t('details.npmConfigTab');
        case 'npm-install':
            return t('details.npmInstallTab');
        case 'npm-publish':
            return t('details.npmPublishTab');
        case 'releases':
            return t('details.releasesTab');
        case 'actions':
            return t('details.actionsTab');
        default:
            return 'Maven';
    }
}

/**
 * Scroll the activated tab into view and update the sliding indicator.
 * @param tab - Activated snippet tab.
 */
function revealSnippetTab(tab: HTMLButtonElement): void {
    const container = tab.parentElement;
    if (!container) return;
    const left = tab.offsetLeft;
    const right = left + tab.offsetWidth;
    if (left < container.scrollLeft) {
        container.scrollTo({left, behavior: 'smooth'});
    } else if (right > container.scrollLeft + container.clientWidth) {
        container.scrollTo({left: right - container.clientWidth, behavior: 'smooth'});
    }
    syncTabIndicator(container);
}

/**
 * Release an explicit snippet-content height after its transition.
 * @param container - Snippet content container.
 */
function releaseSnippetHeight(container: SnippetContentContainer): void {
    container.style.height = 'auto';
    container.style.transition = '';
    container.__heightTimeout = 0;
}

/**
 * Replace code text and animate the content container to its new height.
 */
function applySnippetChange(
    container: SnippetContentContainer,
    code: HTMLElement,
    snippetType: string,
    oldHeight: number
): void {
    code.textContent = currentSnippets[snippetType] || '';
    container.style.height = 'auto';
    const newHeight = container.getBoundingClientRect().height;
    container.style.height = `${oldHeight}px`;
    void container.offsetHeight;
    code.classList.remove('code-changing');
    container.style.transition = 'height 0.22s cubic-bezier(0.2, 0.8, 0.2, 1)';
    container.style.height = `${newHeight}px`;
    container.__heightTimeout = setTimeout(releaseSnippetHeight.bind(null, container), 220);
    container.__fadeTimeout = 0;
}

/**
 * Activate a snippet tab and animate the code replacement.
 */
function handleSnippetTabClick(event: MouseEvent): void {
    const tab = event.currentTarget;
    if (!(tab instanceof HTMLButtonElement)) return;
    const code = document.getElementById('snippet-code');
    const container = code?.closest('.snippet-content') as SnippetContentContainer | null;
    if (!code || !container) return;
    for (const candidate of document.querySelectorAll('.snippet-tab')) {
        candidate.classList.toggle('active', candidate === tab);
    }
    revealSnippetTab(tab);
    if (container.__heightTimeout) clearTimeout(container.__heightTimeout);
    if (container.__fadeTimeout) clearTimeout(container.__fadeTimeout);
    container.style.transition = '';
    const oldHeight = container.getBoundingClientRect().height;
    container.style.height = `${oldHeight}px`;
    code.classList.add('code-changing');
    container.__fadeTimeout = setTimeout(
        applySnippetChange.bind(null, container, code, tab.dataset.snippet || '', oldHeight),
        75
    );
}

/**
 * Keep the active tab indicator aligned after container resizing.
 */
function handleSnippetTabsResize(entries: ResizeObserverEntry[]): void {
    const container = entries[0]?.target;
    if (container instanceof HTMLElement) syncTabIndicator(container);
}

/**
 * Render format-specific snippet tabs and select the first one.
 */
function renderSnippetTabs(types: readonly string[]): string {
    const container = document.querySelector('.snippet-tabs') as HTMLElement | null;
    if (!container) return types[0] || '';
    const existingTabs = Array.from(container.querySelectorAll<HTMLButtonElement>('.snippet-tab'));
    const sameTypes = existingTabs.length === types.length &&
        existingTabs.every((tab, index) => tab.dataset.snippet === types[index]);
    if (sameTypes) {
        existingTabs.forEach((tab, index) => {
            tab.textContent = snippetTabLabel(types[index] || '');
        });
        syncTabIndicator(container);
        const activeTab = container.querySelector<HTMLButtonElement>('.snippet-tab.active');
        return activeTab?.dataset.snippet || types[0] || '';
    }
    container.innerHTML = '';
    for (let index = 0; index < types.length; index++) {
        const type = types[index] || '';
        const tab = el('button', {
            type: 'button',
            class: `snippet-tab${index === 0 ? ' active' : ''}`,
            'data-snippet': type,
            onClick: handleSnippetTabClick
        }, snippetTabLabel(type)) as HTMLButtonElement;
        container.appendChild(tab);
    }
    syncTabIndicator(container);
    if (tabsResizeObserver) tabsResizeObserver.disconnect();
    tabsResizeObserver = new ResizeObserver(handleSnippetTabsResize);
    tabsResizeObserver.observe(container);
    return types[0] || '';
}

/**
 * Copy the currently visible snippet and show bounded success feedback.
 */
async function copyCurrentSnippet(event: MouseEvent): Promise<void> {
    const button = event.currentTarget;
    const code = document.getElementById('snippet-code');
    if (!(button instanceof HTMLButtonElement) || !code) return;
    try {
        await copyWithFeedback(button, code.textContent || '', {copiedLabel: t('details.copied')});
    } catch (error) {
        console.error('Failed to copy repository snippet', error);
    }
}

/**
 * Bind the stable copy button without accumulating listeners across navigation.
 */
function bindCopyButton(): void {
    const button = document.getElementById('copy-snippet-btn');
    if (!button) return;
    button.removeEventListener('click', copyCurrentSnippet as any);
    button.addEventListener('click', copyCurrentSnippet as any);
}

/**
 * Hide the repository snippets card and collapse the right sidebar when no details are available.
 */
export function hideSnippets(): void {
    snippetUpdateSequence++;
    currentSnippets = {};
    const card = document.getElementById('repo-snippets-card');
    const colRight = document.querySelector('.col-right') as HTMLElement | null;
    const layoutTwoCol = document.querySelector('.layout-two-col');
    if (card) card.style.display = 'none';
    if (colRight) colRight.hidden = true;
    if (layoutTwoCol) layoutTwoCol.classList.add('no-sidebar');
}

/**
 * Update dependency or registry snippets for the current repository format.
 */
export async function updateSnippets(path: string, detailsPromise?: Promise<any | null> | null): Promise<void> {
    const pathParts = path.split('/').filter(Boolean).map(decodePathSegment);

    if (pathParts.length === 0 || pathParts[0] === 'index.html') {
        hideSnippets();
        return;
    }

    const sequence = ++snippetUpdateSequence;
    const card = document.getElementById('repo-snippets-card');
    const colRight = document.querySelector('.col-right') as HTMLElement | null;
    const layoutTwoCol = document.querySelector('.layout-two-col');
    const wasCardVisible = Boolean(card && card.style.display !== 'none');

    const code = document.getElementById('snippet-code');
    if (!code) return;
    const title = document.getElementById('details-card-title');
    const subtitle = document.getElementById('details-card-subtitle');
    let details: any = null;
    try {
        details = detailsPromise ? await detailsPromise : null;
    } catch (error) {
        console.error('Failed to load repository format for snippets', error);
    }
    if (sequence !== snippetUpdateSequence) return;
    if (!details) {
        currentSnippets = {};
        if (card) card.style.display = 'none';
        if (colRight) colRight.hidden = true;
        if (layoutTwoCol) layoutTwoCol.classList.add('no-sidebar');
        return;
    }
    if (colRight) colRight.hidden = false;
    if (layoutTwoCol) layoutTwoCol.classList.remove('no-sidebar');
    const format = getRepositoryFormat(details?.format);
    if (!format.buildSnippets || format.snippetTabs.length === 0) {
        if (card) card.style.display = 'none';
        currentSnippets = {};
        return;
    }
    const snippetState = await format.buildSnippets(path, pathParts);
    if (sequence !== snippetUpdateSequence) return;
    currentSnippets = snippetState?.snippets || {};
    if (title && snippetState?.titleKey) title.textContent = t(snippetState.titleKey);
    if (subtitle && snippetState?.subtitleKey) subtitle.textContent = t(snippetState.subtitleKey);
    if (card) card.style.display = '';
    const activeType = renderSnippetTabs(format.snippetTabs) || format.snippetTabs[0] || '';
    const nextCode = currentSnippets[activeType] || '';
    const snippetContainer = code.closest('.snippet-content') as SnippetContentContainer | null;
    if (wasCardVisible && snippetContainer && code.textContent && code.textContent !== nextCode) {
        if (snippetContainer.__heightTimeout) clearTimeout(snippetContainer.__heightTimeout);
        if (snippetContainer.__fadeTimeout) clearTimeout(snippetContainer.__fadeTimeout);
        snippetContainer.style.transition = '';
        const oldHeight = snippetContainer.getBoundingClientRect().height;
        snippetContainer.style.height = `${oldHeight}px`;
        code.classList.add('code-changing');
        snippetContainer.__fadeTimeout = setTimeout(
            applySnippetChange.bind(null, snippetContainer, code, activeType, oldHeight),
            75
        );
    } else {
        code.textContent = nextCode;
    }
    bindCopyButton();
}

/**
 * Position the sliding active-tab indicator under the current snippet tab.
 */
function syncTabIndicator(container: HTMLElement | null): void {
    if (!container) return;
    const activeTab = container.querySelector<HTMLElement>('.snippet-tab.active');
    if (!activeTab) return;
    let indicator = container.querySelector<HTMLElement>('.snippet-tab-indicator');
    if (!indicator) {
        indicator = el('div', {class: 'snippet-tab-indicator'}) as HTMLElement;
        container.appendChild(indicator);
    }
    indicator.style.left = `${activeTab.offsetLeft}px`;
    indicator.style.width = `${activeTab.offsetWidth}px`;
}
