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
import {morphElementHeight} from '@renop/ui/height-anim';
import {fetchProto} from '../api.ts';
import {createIcon} from '../components.ts';
import {t} from '../i18n.ts';
import {RepositorySearchResponse} from '@renop/proto';
import {getRepositoryFormat} from '../repository-formats.ts';

const SEARCH_DELAY_MS = 180;
const SEARCH_CLOSE_MS = 150;
const dockerRepositoryIcon = getRepositoryFormat('docker').icon;
let initialized = false;
let activeRepository = '';
let activeFormat = 'maven';
let activeRepositoryIcon = getRepositoryFormat(activeFormat).icon;
let activeNavigate: ((path: string) => void) | null = null;
let searchTimer: ReturnType<typeof setTimeout> | number = 0;
let searchVersion = 0;
let closeTimer: ReturnType<typeof setTimeout> | number = 0;
let requestController: AbortController | null = null;
let resultsPanel: HTMLElement | null = null;

/**
 * Encode an application path without allowing package names to alter its segments.
 * @param repository - Repository route segment.
 * @param relativePath - Search-result path below the repository.
 * @returns Safe same-origin path.
 */
function resultPath(repository: string, relativePath: string): string {
    const segments = String(relativePath || '').split('/').filter(Boolean).map(encodeURIComponent);
    return `/${encodeURIComponent(repository)}/${segments.join('/')}`;
}

/**
 * Return the shared body-level result panel, creating it on first use.
 * @returns Search result panel.
 */
function ensureResultsPanel(): HTMLElement {
    if (resultsPanel?.isConnected) return resultsPanel;
    resultsPanel = el('div', {
        id: 'repository-search-results',
        class: 'repository-search-results',
        role: 'listbox',
        hidden: true
    }) as HTMLElement;
    resultsPanel.addEventListener('click', handleResultClick);
    document.body.appendChild(resultsPanel);
    return resultsPanel;
}

/**
 * Position the body-level search results below or above the search field.
 */
function positionResultsPanel(): void {
    const form = document.getElementById('repository-search');
    const panel = ensureResultsPanel();
    if (!(form instanceof HTMLElement) || panel.hidden) return;
    const rect = form.getBoundingClientRect();
    const viewportPadding = 12;
    const width = Math.min(Math.max(rect.width, 320), window.innerWidth - viewportPadding * 2);
    const left = Math.min(Math.max(rect.left, viewportPadding), window.innerWidth - width - viewportPadding);
    panel.style.left = `${left}px`;
    panel.style.width = `${width}px`;
    panel.style.top = `${rect.bottom + 7}px`;
    panel.style.bottom = '';

    const panelHeight = panel.getBoundingClientRect().height;
    if (rect.bottom + panelHeight + 12 > window.innerHeight && rect.top > panelHeight + 12) {
        panel.style.top = 'auto';
        panel.style.bottom = `${window.innerHeight - rect.top + 7}px`;
        panel.classList.add('opens-upward');
    } else {
        panel.classList.remove('opens-upward');
    }
}

/**
 * Reveal the result panel with a non-layout-affecting transition.
 */
function openResultsPanel(): void {
    const panel = ensureResultsPanel();
    if (closeTimer) {
        clearTimeout(closeTimer);
        closeTimer = 0;
    }
    panel.hidden = false;
    panel.classList.remove('is-leaving');
    positionResultsPanel();
    requestAnimationFrame(() => panel.classList.add('is-visible'));
}

/**
 * Hide the result panel after its exit transition.
 * @param immediate - Skip animation during route teardown.
 */
function closeResultsPanel(immediate = false): void {
    const panel = ensureResultsPanel();
    if (closeTimer) clearTimeout(closeTimer);
    panel.classList.remove('is-visible');
    if (immediate || panel.hidden) {
        panel.classList.remove('is-leaving');
        panel.hidden = true;
        closeTimer = 0;
        return;
    }
    panel.classList.add('is-leaving');
    closeTimer = setTimeout(() => {
        panel.hidden = true;
        panel.classList.remove('is-leaving');
        closeTimer = 0;
    }, SEARCH_CLOSE_MS);
}

/**
 * Replace visible search content while smoothly adapting the panel height.
 */
function replaceResultsContent(mutate: () => void): void {
    const panel = ensureResultsPanel();
    if (panel.hidden || !panel.classList.contains('is-visible')) {
        mutate();
        openResultsPanel();
        return;
    }
    void morphElementHeight(panel, mutate, {
        duration: 220,
        easing: 'cubic-bezier(0.16, 1, 0.3, 1)'
    }).then(positionResultsPanel);
}

/**
 * Render one status message inside the search result panel.
 */
function renderSearchStatus(message: string, isError = false): void {
    replaceResultsContent(() => {
        ensureResultsPanel().replaceChildren(el('p', {
            class: `repository-search-status${isError ? ' is-error' : ''}`,
            role: 'status'
        }, message));
    });
}

/**
 * Return a localized type label for a repository search result.
 */
function searchResultTypeLabel(type: string): string {
    const normalized = String(type || '').toUpperCase();
    if (normalized === 'DIRECTORY') return t('search.directory');
    if (normalized === 'DOMAIN') return t('search.domain');
    if (normalized === 'PACKAGE') return t('search.package');
    if (normalized === 'IMAGE') return t('search.image');
    if (normalized === 'REPOSITORY') return t('search.repository') || t('search.package');
    return t('search.file');
}

/**
 * Build one repository search result row.
 */
function buildSearchResult(result: any): HTMLButtonElement {
    const type = String(result?.type || '').toUpperCase();
    const row = el('button', {
        class: 'repository-search-result',
        type: 'button',
        role: 'option',
        'data-search-path': String(result?.path || ''),
        'data-search-type': type
    }) as HTMLButtonElement;
    let iconName = 'file';
    if (type === 'DIRECTORY') iconName = 'folder';
    else if (type === 'DOMAIN') iconName = 'network';
    else if (type === 'IMAGE') iconName = dockerRepositoryIcon;
    else if (type === 'PACKAGE' || type === 'REPOSITORY') iconName = activeRepositoryIcon;
    const icon = createIcon(iconName);
    icon.classList.add('repository-search-result-icon');
    const copy = el('span', {class: 'repository-search-result-copy'},
        el('strong', {}, String(result?.name || '')),
        el('span', {}, String(result?.description || result?.path || ''))
    );
    const meta = el('span', {class: 'repository-search-result-meta'}, searchResultTypeLabel(type));
    if (result?.latest_version) {
        meta.appendChild(el('span', {class: 'repository-search-version'}, String(result.latest_version)));
    }
    row.append(icon, copy, meta);
    return row;
}

/**
 * Render a completed repository search response.
 */
function renderSearchResults(payload: any): void {
    const results = Array.isArray(payload?.results) ? payload.results : [];
    replaceResultsContent(() => {
        const panel = ensureResultsPanel();
        panel.replaceChildren();
        if (results.length === 0) {
            panel.appendChild(el('p', {class: 'repository-search-status', role: 'status'}, t('search.noResults')));
        } else {
            const summary = t('search.resultCount', {count: Number(payload?.total || results.length)});
            panel.appendChild(el('p', {class: 'repository-search-summary'}, summary));
            const list = el('div', {class: 'repository-search-result-list'});
            for (const result of results) list.appendChild(buildSearchResult(result));
            panel.appendChild(list);
            if (payload?.has_more === true) {
                panel.appendChild(el('p', {class: 'repository-search-more'}, t('search.moreResults')));
            }
        }
    });
}

/**
 * Fetch bounded search results for the current repository.
 */
async function fetchRepositorySearch(query: string, version: number): Promise<void> {
    if (!activeRepository) return;
    if (requestController) requestController.abort();
    requestController = new AbortController();
    try {
        const {response, data: payload} = await fetchProto(
            `/api/repositories/search/${encodeURIComponent(activeRepository)}?q=${encodeURIComponent(query)}&limit=20`,
            RepositorySearchResponse,
            {signal: requestController.signal}
        );
        if (version !== searchVersion) return;
        if (!response.ok || !payload) throw new Error(t('search.failed'));
        renderSearchResults(payload);
    } catch (error: any) {
        if (error?.name === 'AbortError' || version !== searchVersion) return;
        console.error('Repository search failed', error);
        renderSearchStatus(t('search.failed'), true);
    }
}

/**
 * Debounce repository search as the user types.
 */
function handleSearchInput(event: Event): void {
    if (searchTimer) clearTimeout(searchTimer);
    const input = event.currentTarget as HTMLInputElement | null;
    const query = String(input?.value || '').trim();
    document.getElementById('repository-search-clear')?.toggleAttribute('hidden', query.length === 0);
    const version = ++searchVersion;
    if (!query) {
        if (requestController) requestController.abort();
        closeResultsPanel();
        return;
    }
    renderSearchStatus(t('search.searching'));
    searchTimer = setTimeout(fetchRepositorySearch.bind(null, query, version), SEARCH_DELAY_MS);
}

/**
 * Clear the current query and close its result panel.
 */
function clearRepositorySearch(focus = false): void {
    const input = document.getElementById('repository-search-input');
    if (input instanceof HTMLInputElement) {
        input.value = '';
        if (focus) input.focus();
    }
    document.getElementById('repository-search-clear')?.setAttribute('hidden', '');
    searchVersion++;
    if (requestController) requestController.abort();
    closeResultsPanel();
}

/**
 * Clear the repository search from its visible clear button.
 */
function handleSearchClearClick(): void {
    clearRepositorySearch(true);
}

/**
 * Keep Enter inside the live-search form from navigating or reloading the page.
 */
function handleSearchSubmit(event: SubmitEvent): void {
    event.preventDefault();
}

/**
 * Navigate to or download a selected search result.
 */
function handleResultClick(event: MouseEvent): void {
    const target = event.target as HTMLElement | null;
    const row = target?.closest('[data-search-path]');
    if (!(row instanceof HTMLElement)) return;
    const path = resultPath(activeRepository, row.dataset.searchPath || '');
    closeResultsPanel();
    if (row.dataset.searchType === 'FILE') {
        window.location.assign(path);
        return;
    }
    if (typeof activeNavigate === 'function') activeNavigate(path);
}

/**
 * Close search results when focus moves elsewhere or Escape is pressed.
 */
function handleSearchKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') closeResultsPanel();
}

/**
 * Close search results after an outside click.
 */
function handleDocumentClick(event: MouseEvent): void {
    const form = document.getElementById('repository-search');
    const target = event.target as Node | null;
    if (form?.contains(target) || resultsPanel?.contains(target)) return;
    closeResultsPanel();
}

/**
 * Keep an open body-level panel anchored during scrolling.
 */
function handleViewportChange(): void {
    if (resultsPanel && !resultsPanel.hidden) positionResultsPanel();
}

/**
 * Attach stable repository search listeners once.
 */
function initializeRepositorySearch(): void {
    if (initialized) return;
    initialized = true;
    document.getElementById('repository-search')?.addEventListener('submit', handleSearchSubmit as any);
    document.getElementById('repository-search-input')?.addEventListener('input', handleSearchInput);
    document.getElementById('repository-search-input')?.addEventListener('keydown', handleSearchKeydown as any);
    document.getElementById('repository-search-clear')?.addEventListener('click', handleSearchClearClick);
    document.addEventListener('click', handleDocumentClick);
    window.addEventListener('scroll', handleViewportChange, {passive: true});
    window.addEventListener('resize', handleViewportChange, {passive: true});
}

/**
 * Return the localized search placeholder for a repository format.
 */
function getSearchPlaceholder(format: string): string {
    if (format === 'cargo') return t('search.cargoPlaceholder');
    if (format === 'docker') return t('search.dockerPlaceholder') || t('docker.searchPlaceholder');
    if (format === 'npm') return t('search.npmPlaceholder');
    if (format === 'github' || format === 'gitlab') return t('search.gitPlaceholder');
    if (getRepositoryFormat(format).managedNative) return t('search.nativePlaceholder');
    if (format === 'files') return t('search.filesPlaceholder');
    return t('search.mavenPlaceholder');
}

/**
 * Configure search for the active repository or hide it outside repositories.
 */
export function updateRepositorySearch(
    repository: string,
    format: string,
    navigate: (path: string) => void
): void {
    initializeRepositorySearch();
    const form = document.getElementById('repository-search');
    const input = document.getElementById('repository-search-input');
    if (!form || !(input instanceof HTMLInputElement)) return;
    const changed = repository !== activeRepository || format !== activeFormat;
    activeRepository = repository;
    activeFormat = format || 'maven';
    activeRepositoryIcon = getRepositoryFormat(activeFormat).icon;
    activeNavigate = navigate;
    form.hidden = !activeRepository;
    input.placeholder = getSearchPlaceholder(activeFormat);
    input.setAttribute('aria-label', input.placeholder);
    if (changed || !activeRepository) clearRepositorySearch();
}

/**
 * Refresh localized search copy without discarding an active query.
 */
export function localizeRepositorySearch(): void {
    const input = document.getElementById('repository-search-input');
    if (!(input instanceof HTMLInputElement) || !activeRepository) return;
    input.placeholder = getSearchPlaceholder(activeFormat);
    input.setAttribute('aria-label', input.placeholder);
}
