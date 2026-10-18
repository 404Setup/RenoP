/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from './i18n.js';
import {showAlert} from './alert.js';
import {apiRequest, fetchProto, getAuthHeaders} from './api.js';
import {createUserRow, createUsersSkeletonRow} from './components.js';
import type {UserTokenData} from './components/user-row.js';
import {editUser as openEditModal, initUsersModal, setUsersRefreshHandler} from './users/modal.js';
import {el, retriggerClass} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {createLoadingState} from '@renop/ui/loading';
import {logout} from './auth.js';
import {AccessTokenList, FidoDeviceList} from '@renop/proto';
import {openSessionsDialog} from './sessions.js';
import {closeModalWithAnim} from './app-ui.js';
import {openAuditLogsDialog} from './audit.js';
import {morphElementHeight} from '@renop/ui/height-anim';
import {formatTimestamp, timestampMilliseconds} from './time.js';
import {responseErrorMessage} from './response-errors.js';
import {exitProtectedRouteOnDenial} from './protected-route.js';
import {openPublicationQuotaDialog} from './publication-quota.js';
import {openTrafficQuotaDialog} from './traffic-quota.js';
import {invalidateUserProfiles} from './user-profiles.js';
import {openUserBanDialog} from './users/ban.js';
import {openAccountRetentionDialog} from './users/retention.js';

export type UserToken = UserTokenData;

export interface FidoDevice {
    id?: string;
    name?: string;
    created_at?: number | string;
}

let previousStats: Record<'total' | 'admin' | 'key', number> = {total: -1, admin: -1, key: -1};
let allTokens: UserToken[] = [];
let currentPage = 1;
let pageSize = 5;
let searchQuery = '';
let sortKey: 'name' | 'created_at' | 'permissions' = 'name';
let sortDir: 'asc' | 'desc' = 'asc';
let sortHeadersReady = false;
let userFidoLoadSeq = 0;

/**
 * Locale-aware string compare by first character / full string for table sorting.
 */
function compareByFirstChar(a?: string, b?: string): number {
    return String(a || '').localeCompare(String(b || ''), undefined, {
        sensitivity: 'base',
        numeric: true,
        caseFirst: 'upper'
    });
}

/**
 * Build a sortable string key from a token's formatted permission tags.
 */
function permissionsSortKey(token: { permissions?: string[] }): string {
    const perms = token.permissions || [];
    if (perms.length === 0) return '';
    return perms
        .map(p => formatPermissionTag(p))
        .join(', ')
        .toLowerCase();
}

/**
 * Return a new array of tokens sorted by the current sort key and direction.
 */
function sortTokens(tokens: UserToken[]): UserToken[] {
    return [...tokens].sort((a, b) => {
        let cmp: number;
        if (sortKey === 'created_at') {
            const ta = timestampMilliseconds(a.created_at || 0);
            const tb = timestampMilliseconds(b.created_at || 0);
            cmp = (Number.isFinite(ta) ? ta : 0) - (Number.isFinite(tb) ? tb : 0);
        } else if (sortKey === 'permissions') {
            cmp = compareByFirstChar(permissionsSortKey(a), permissionsSortKey(b));
        } else {
            cmp = compareByFirstChar(a.name, b.name);
        }
        if (cmp === 0 && sortKey !== 'name') {
            cmp = compareByFirstChar(a.name, b.name);
        }
        return sortDir === 'asc' ? cmp : -cmp;
    });
}

/**
 * Sync sortable column header classes and aria-sort with the current sort state.
 */
function updateSortHeaderUI(): void {
    const headers = document.querySelectorAll('#tokens-table thead th.sortable-th');
    headers.forEach(th => {
        const key = (th as HTMLElement).dataset.sortKey;
        const isActive = key === sortKey;
        th.classList.toggle('is-sorted', isActive);
        th.classList.toggle('is-sorted-asc', isActive && sortDir === 'asc');
        th.classList.toggle('is-sorted-desc', isActive && sortDir === 'desc');
        th.setAttribute('aria-sort', isActive ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none');
    });
}

/**
 * Make users-table column headers sortable (idempotent after first setup).
 */
function setupUsersSortHeaders(): void {
    if (sortHeadersReady) {
        updateSortHeaderUI();
        return;
    }
    const table = document.getElementById('tokens-table');
    if (!table) return;

    const headerRow = table.querySelector('thead tr');
    if (!headerRow) return;

    const sortConfig: Array<{ index: number; key: 'name' | 'created_at' | 'permissions'; i18n: string }> = [
        {index: 0, key: 'name', i18n: 'users.thUser'},
        {index: 1, key: 'permissions', i18n: 'users.thPermissions'},
        {index: 2, key: 'created_at', i18n: 'users.thCreatedAt'},
    ];

    sortConfig.forEach(({index, key, i18n}) => {
        const th = headerRow.children[index] as HTMLElement | undefined;
        if (!th) return;
        const i18nKey = th.getAttribute('data-i18n') || i18n;
        const initialText = th.textContent?.trim() || t(i18nKey);
        th.removeAttribute('data-i18n');
        th.classList.add('sortable-th');
        th.dataset.sortKey = key;
        th.dataset.i18nKey = i18nKey;
        th.setAttribute('role', 'columnheader');
        th.setAttribute('tabindex', '0');
        const translatedTitle = t(i18nKey);
        th.title = (translatedTitle !== i18nKey) ? translatedTitle : initialText;
        th.setAttribute('data-i18n-title', i18nKey);

        th.innerHTML = '';
        const label = el('span', {
            class: 'th-sort-label',
            'data-i18n-key': i18nKey
        });

        const textSpan = el('span', {
            class: 'th-sort-text',
            'data-i18n': i18nKey
        }, (translatedTitle !== i18nKey) ? translatedTitle : initialText);

        const indicator = el('span', {
            class: 'th-sort-indicator',
            'aria-hidden': 'true'
        });

        label.appendChild(textSpan);
        label.appendChild(indicator);
        th.appendChild(label);

        const activate = () => {
            if (sortKey === key) {
                sortDir = sortDir === 'asc' ? 'desc' : 'asc';
            } else {
                sortKey = key;
                sortDir = key === 'created_at' ? 'desc' : 'asc';
            }
            currentPage = 1;
            updateSortHeaderUI();
            renderUsersPage();
        };

        th.addEventListener('click', activate);
        th.addEventListener('keydown', (e: KeyboardEvent) => {
            if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                activate();
            }
        });
    });

    sortHeadersReady = true;
    updateSortHeaderUI();
}

/**
 * Update a stats counter element and pulse when its value changes.
 */
function updateStatWithPulse(elId: string, key: 'total' | 'admin' | 'key', newValue: number): void {
    const targetEl = document.getElementById(elId);
    if (!targetEl) return;
    const oldVal = previousStats[key];
    targetEl.textContent = String(newValue);
    if (oldVal !== -1 && oldVal !== newValue) {
        retriggerClass(targetEl, 'stat-value-update');
    }
    previousStats[key] = newValue;
}

/**
 * Attach the users search input handler and ensure sort headers are set up.
 */
function setupUsersSearch(): void {
    const searchInput = document.getElementById('users-search-input') as HTMLInputElement | null;
    if (!searchInput) return;

    searchInput.oninput = (e: Event) => {
        searchQuery = (e.target as HTMLInputElement).value;
        currentPage = 1;
        renderUsersPage();
    };
    setupUsersSortHeaders();
}

/**
 * Map a raw permission string to a localized display tag.
 */
export function formatPermissionTag(perm?: string): string {
    if (!perm || typeof perm !== 'string') return perm || '';
    const p = perm.trim();
    const upper = p.toUpperCase();

    if (upper === 'ADMIN' || upper === 'MANAGER' || upper === 'ACCESS-TOKEN:MANAGER') return t('users.tagAdmin');
    if (upper === 'BASE') return t('users.tagBase');
    if (upper === 'SHOWING') return t('users.tagShowing');
    if (upper === 'ALLVIEW') return t('users.tagAllview');

    if (upper === 'CANVIEW:*' || upper === 'ROUTE:READ' || upper === 'READ') return t('users.tagCanviewAll');
    if (upper === 'CANMODERATE:*') return t('users.tagModeratorAll');
    if (upper === 'CANUPDATE:*' || upper === 'ROUTE:WRITE' || upper === 'WRITE') return t('users.tagCanupdateAll');

    if (upper.startsWith('CANVIEW:')) {
        const target = p.substring(8).trim();
        const repoName = target.includes(':') ? target.split(':').slice(1).join(':') : target;
        return t('users.tagCanviewRepo', {repo: repoName});
    }

    if (upper.startsWith('CANUPDATE:')) {
        const target = p.substring(10).trim();
        const repoName = target.includes(':') ? target.split(':').slice(1).join(':') : target;
        return t('users.tagCanupdateRepo', {repo: repoName});
    }

    if (upper.startsWith('CANMODERATE:')) {
        const repoName = p.substring(12).trim();
        return t('users.tagModeratorRepo', {repo: repoName});
    }

    return p;
}

export async function openUserFidoDialog(username: string): Promise<void> {
    const modal = document.getElementById('user-fido-modal');
    const title = document.getElementById('user-fido-modal-title');
    const list = document.getElementById('user-fido-list');
    const closeBtn = document.getElementById('close-user-fido-modal');
    if (!modal || !list) return;

    if (title) {
        title.textContent = t('users.fidoModalTitle', {user: username}) || `Passkeys for "${username}"`;
    }

    const loadDevices = async () => {
        const seq = ++userFidoLoadSeq;
        void morphElementHeight(list, () => {
            list.replaceChildren(
                createLoadingState(t('fido.loading') || t('common.loading') || 'Loading...', 'sessions-loading')
            );
        }, {duration: 300});

        try {
            const {
                response,
                data
            } = await fetchProto(`/api/auth/users/${encodeURIComponent(username)}/fido`, FidoDeviceList);
            if (seq !== userFidoLoadSeq) return;

            if (!response.ok || !data) {
                await morphElementHeight(list, () => {
                    list.replaceChildren(
                        el('div', {
                            style: {
                                padding: '1rem',
                                textAlign: 'center',
                                color: '#ef4444',
                            }
                        }, t('error.fidoLoadFailed') || 'Failed to load Passkeys')
                    );
                }, {duration: 300});
                return;
            }
            const devices: FidoDevice[] = (data as { devices?: FidoDevice[] }).devices || [];

            await morphElementHeight(list, () => {
                list.replaceChildren();
                if (!Array.isArray(devices) || devices.length === 0) {
                    list.appendChild(el('div', {
                        style: {
                            padding: '1.5rem',
                            textAlign: 'center',
                            opacity: '0.6',
                            fontSize: '0.9rem',
                        }
                    }, t('common.none')));
                    return;
                }

                devices.forEach(dev => {
                    const nameEl = el('span', {
                        style: 'font-weight: 600; font-size: 0.9rem;'
                    }, dev.name || t('profile.fidoTitle'));

                    const dateEl = el('span', {
                        style: 'font-size: 0.78rem; opacity: 0.65;'
                    }, formatTimestamp(dev.created_at, {fallback: t('common.unknown')}));

                    const info = el('div', {
                        style: 'display: flex; flex-direction: column; gap: 2px;'
                    }, nameEl, dateEl);

                    const delBtn = el('button', {
                        type: 'button',
                        class: 'pill-btn pill-btn--danger',
                        style: 'padding: 4px 10px; font-size: 0.8rem;'
                    }, t('common.delete'));

                    delBtn.addEventListener('click', async () => {
                        const confirmMsg = t('users.confirmDeleteUserFido', {
                            user: username,
                            name: dev.name || ''
                        });
                        if (await (window as unknown as {
                            showConfirm: (msg: string) => Promise<boolean>
                        }).showConfirm(confirmMsg)) {
                            try {
                                const delRes = await apiRequest(`/api/auth/users/${encodeURIComponent(username)}/fido/${dev.id}`, {method: 'DELETE'});
                                if (delRes.ok) {
                                    showAlert(t('profile.fidoDeleted'), 'success');
                                    loadDevices();
                                } else {
                                    showAlert(await responseErrorMessage(delRes, 'error.fidoDeleteFailed'), 'error');
                                }
                            } catch (err) {
                                console.error('Failed to delete user FIDO device', err);
                                showAlert(t('error.fidoDeleteFailed'), 'error');
                            }
                        }
                    });

                    const item = el('div', {
                        class: 'fido-device-item',
                        style: 'display: flex; align-items: center; justify-content: space-between; padding: 0.6rem 0.8rem; border: 1px solid var(--border-color, #e5e7eb); border-radius: 8px; margin-bottom: 0.5rem; background: var(--card-bg, #ffffff);'
                    }, info, delBtn);

                    list.appendChild(item);
                });
            }, {duration: 300});
        } catch (err) {
            if (seq !== userFidoLoadSeq) return;
            console.error('Failed to load user FIDO devices:', err);
            await morphElementHeight(list, () => {
                list.replaceChildren(
                    el('div', {
                        style: {
                            padding: '1rem',
                            textAlign: 'center',
                            color: '#ef4444',
                        }
                    }, t('error.fidoLoadFailed') || 'Error loading Passkeys')
                );
            }, {duration: 300});
        }
    };

    if (closeBtn && !closeBtn.dataset.listenerAttached) {
        closeBtn.dataset.listenerAttached = 'true';
        closeBtn.addEventListener('click', () => {
            userFidoLoadSeq += 1;
            closeModalWithAnim(modal);
        });
    }

    const backdrop = document.getElementById('user-fido-backdrop');
    if (backdrop && !backdrop.dataset.listenerAttached) {
        backdrop.dataset.listenerAttached = 'true';
        backdrop.addEventListener('click', () => {
            userFidoLoadSeq += 1;
            closeModalWithAnim(modal);
        });
    }

    modal.style.display = 'flex';
    if ((window as unknown as { updateModalInertState?: () => void }).updateModalInertState) {
        (window as unknown as { updateModalInertState: () => void }).updateModalInertState();
    }
    loadDevices();
}

/**
 * Create a users-table row wired to edit/delete/reset/sessions/fido handlers.
 */
function createUserRowElement(token: UserToken): HTMLTableRowElement {
    const currentUsername = localStorage.getItem('username') || '';
    return createUserRow(token, {
        formatPermissionTag,
        onEdit: (tok: UserToken) => openEditModal(tok),
        onDelete: (tok: UserToken) => deleteToken(tok.name || ''),
        onSessions: (tok: UserToken) => openSessionsDialog({mode: 'admin', username: tok.name}),
        onFido: (tok: UserToken) => openUserFidoDialog(tok.name || ''),
        onAuditLogs: (tok: UserToken) => openAuditLogsDialog({mode: 'user', username: tok.name}),
        onQuota: (tok) => openPublicationQuotaDialog({ownerType: 'user', ownerKey: tok.name || ''}),
        onTrafficQuota: (tok) => openTrafficQuotaDialog({username: tok.name || ''}),
        onRetention: (tok: UserToken) => openAccountRetentionDialog(tok, fetchTokens),
        onBan: currentUsername.toLowerCase() === String(token.name || '').toLowerCase()
            ? undefined
            : (tok: UserToken) => openUserBanDialog(tok, fetchTokens),
    });
}

/**
 * Render skeleton placeholder rows while tokens are loading (if empty).
 */
function renderUsersSkeleton(): void {
    const tbody = document.getElementById('tokens-table-body');
    if (!tbody || tbody.querySelectorAll('tr[data-user-name]').length > 0) return;
    tbody.classList.remove('is-content-entering');
    tbody.replaceChildren(createUsersSkeletonRow(), createUsersSkeletonRow());
}

/**
 * Render pagination info, page-size select, and page navigation controls.
 */
function renderPaginationControls(startIdx: number, endIdx: number, totalItems: number, totalPages: number): void {
    const container = document.getElementById('users-pagination');
    if (!container) return;

    container.innerHTML = '';

    const startNum = totalItems === 0 ? 0 : startIdx + 1;
    const endNum = endIdx;

    const infoSpan = el('span', {class: 'pagination-info-text'},
        t('users.paginationShowing', {
            start: startNum,
            end: endNum,
            total: totalItems
        }) || `Showing ${startNum}-${endNum} of ${totalItems}`
    );

    const selectOptions = [5, 10, 20, 30].map(size => ({
        value: String(size),
        label: t('users.paginationPerPage', {size}) || `${size} / page`
    }));

    const sizeSelectWrapper = makeCustomSelect(selectOptions, String(pageSize), (newSize: string | number) => {
        const val = typeof newSize === 'number' ? newSize : parseInt(newSize, 10);
        if (val !== pageSize) {
            pageSize = val;
            currentPage = 1;
            renderUsersPage('next');
        }
    });
    sizeSelectWrapper.classList.add('pagination-size-custom-select');

    const infoWrapper = el('div', {class: 'pagination-info'}, infoSpan, sizeSelectWrapper);

    const controlsWrapper = el('div', {class: 'pagination-controls'});

    const prevBtn = el('button', {
        type: 'button',
        class: 'pagination-btn',
        disabled: currentPage <= 1,
        title: t('users.paginationPrev') || 'Previous'
    }) as HTMLButtonElement;
    prevBtn.innerHTML = `&#8249;`;
    prevBtn.addEventListener('click', () => {
        if (currentPage > 1) {
            currentPage--;
            renderUsersPage('prev');
        }
    });
    controlsWrapper.appendChild(prevBtn);

    const getPageNumbers = (current: number, total: number): (number | string)[] => {
        if (total <= 7) {
            return Array.from({length: total}, (_, i) => i + 1);
        }
        const pages: (number | string)[] = [];
        pages.push(1);
        if (current > 3) pages.push('...');
        const start = Math.max(2, current - 1);
        const end = Math.min(total - 1, current + 1);
        for (let i = start; i <= end; i++) pages.push(i);
        if (current < total - 2) pages.push('...');
        pages.push(total);
        return pages;
    };

    const pageNumbers = getPageNumbers(currentPage, totalPages);
    pageNumbers.forEach(p => {
        if (p === '...') {
            const ellipsis = el('span', {
                class: 'pagination-ellipsis',
                style: 'padding: 0 0.25rem; opacity: 0.5; font-size: 0.82rem;'
            }, '...');
            controlsWrapper.appendChild(ellipsis);
        } else {
            const btn = el('button', {
                type: 'button',
                class: `pagination-btn${p === currentPage ? ' is-active' : ''}`,
                onClick: () => {
                    if (p !== currentPage) {
                        const dir = (p as number) > currentPage ? 'next' : 'prev';
                        currentPage = p as number;
                        renderUsersPage(dir);
                    }
                }
            }, String(p));
            controlsWrapper.appendChild(btn);
        }
    });

    const nextBtn = el('button', {
        type: 'button',
        class: 'pagination-btn',
        disabled: currentPage >= totalPages,
        title: t('users.paginationNext') || 'Next',
        onClick: () => {
            if (currentPage < totalPages) {
                currentPage++;
                renderUsersPage('next');
            }
        }
    }) as HTMLButtonElement;
    nextBtn.innerHTML = `&#8250;`;
    controlsWrapper.appendChild(nextBtn);

    container.appendChild(infoWrapper);
    container.appendChild(controlsWrapper);
}

/**
 * Filter, sort, and render the current page of users in the table.
 */
function renderUsersPage(direction: 'next' | 'prev' | null = null): void {
    const tbody = document.getElementById('tokens-table-body');
    if (!tbody) return;

    const query = searchQuery.toLowerCase().trim();
    const filteredTokens = allTokens.filter(token => {
        if (!query) return true;
        const name = (token.name || '').toLowerCase();
        const perms = (token.permissions || []).map(p => formatPermissionTag(p).toLowerCase()).join(' ');
        return name.includes(query) || perms.includes(query);
    });
    const sortedTokens = sortTokens(filteredTokens);

    const totalItems = sortedTokens.length;
    const totalPages = Math.max(1, Math.ceil(totalItems / pageSize));
    if (currentPage > totalPages) {
        currentPage = totalPages;
    }
    if (currentPage < 1) {
        currentPage = 1;
    }

    const startIdx = (currentPage - 1) * pageSize;
    const endIdx = Math.min(startIdx + pageSize, totalItems);
    const pageTokens = sortedTokens.slice(startIdx, endIdx);

    tbody.innerHTML = '';
    if (pageTokens.length === 0) {
        const emptyTr = el('tr', {},
            el('td', {
                colspan: '4',
                style: 'text-align: center; padding: 2rem; opacity: 0.6;'
            }, t('common.none') || 'None')
        );
        tbody.appendChild(emptyTr);
    } else {
        pageTokens.forEach(token => {
            tbody.appendChild(createUserRowElement(token));
        });
    }

    tbody.classList.remove('is-page-enter-next', 'is-page-enter-prev', 'is-content-entering');
    void tbody.offsetWidth;
    if (direction === 'next') {
        tbody.classList.add('is-page-enter-next');
    } else if (direction === 'prev') {
        tbody.classList.add('is-page-enter-prev');
    } else {
        tbody.classList.add('is-content-entering');
    }

    renderPaginationControls(startIdx, endIdx, totalItems, totalPages);
}

/**
 * Load access tokens from the API, update stats, and refresh the users table.
 */
export async function fetchTokens(): Promise<void> {
    renderUsersSkeleton();
    try {
        const {response, data} = await fetchProto('/api/users', AccessTokenList);
        if (response.ok && data) {
            allTokens = (data as { tokens?: UserToken[] }).tokens || [];

            const totalUsers = allTokens.length;
            const adminUsers = allTokens.filter(tok => tok.permissions && (tok.permissions.includes('admin') || tok.permissions.includes('manager'))).length;
            const keyUsers = allTokens.filter(tok => tok.tokens && tok.tokens.length > 0).length;

            updateStatWithPulse('stat-total-users', 'total', totalUsers);
            updateStatWithPulse('stat-admin-users', 'admin', adminUsers);
            updateStatWithPulse('stat-key-users', 'key', keyUsers);

            renderUsersPage();
            setupUsersSearch();
        } else if (exitProtectedRouteOnDenial(response)) {
            if (response.status === 401) void logout('kicked');
        }
    } catch (e) {
        console.error('Failed to fetch tokens', e);
    }
}

/**
 * Open the edit-user modal for the given token.
 */
export async function editToken(token: UserToken): Promise<void> {
    openEditModal(token);
}

/**
 * Confirm and delete a user/token by name, then refresh the list.
 */
export async function deleteToken(name: string): Promise<void> {
    if (!(await (window as unknown as {
        showConfirm: (msg: string) => Promise<boolean>
    }).showConfirm(t('users.confirmDeleteToken', {name})))) return;

    const row = Array.from(document.querySelectorAll('#tokens-table-body tr')).find(r => (r as HTMLElement).dataset.userName === name);
    if (row) {
        row.classList.add('user-row--deleting');
    }

    try {
        const headers = getAuthHeaders();
        const response = await fetch(`/api/users/${name}`, {method: 'DELETE', headers});
        if (response.ok) {
            invalidateUserProfiles(name);
            setTimeout(() => {
                fetchTokens();
            }, 200);
        } else {
            if (row) row.classList.remove('user-row--deleting');
            showAlert(await responseErrorMessage(response, 'users.failedDeleteToken'), 'error');
        }
    } catch (e) {
        if (row) row.classList.remove('user-row--deleting');
        console.error('Failed to delete token', e);
        showAlert(t('users.failedDeleteToken'), 'error');
    }
}

/**
 * Refresh users-table header labels and re-render rows after a language change.
 */
export function updateUsersTableLanguage(): void {
    setupUsersSortHeaders();
    document.querySelectorAll('#tokens-table thead th.sortable-th').forEach(th => {
        const key = (th as HTMLElement).dataset.i18nKey;
        if (!key) return;
        (th as HTMLElement).title = t(key);
        const textSpan = th.querySelector('.th-sort-text');
        if (textSpan) {
            textSpan.textContent = t(key);
        } else {
            const label = th.querySelector('.th-sort-label');
            if (!label) return;
            const indicator = label.querySelector('.th-sort-indicator');
            label.replaceChildren(document.createTextNode(t(key)));
            if (indicator) label.appendChild(indicator);
        }
    });
    updateSortHeaderUI();
    renderUsersPage();
}

window.addEventListener('languageChanged', () => {
    updateUsersTableLanguage();
});

setUsersRefreshHandler(fetchTokens);

/**
 * Initialize users page search, sort headers, and create-user modal wiring.
 */
function initUsersPage(): void {
    setupUsersSearch();
    initUsersModal();
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initUsersPage);
} else {
    queueMicrotask(initUsersPage);
}
