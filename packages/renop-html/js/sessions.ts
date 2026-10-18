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
import {el, retriggerClass} from '@renop/ui/dom';
import {morphElementHeight} from '@renop/ui/height-anim';
import {createLoadingState} from '@renop/ui/loading';
import {apiRequest, fetchProto, postProto, PROTO_CONTENT_TYPE} from './api.js';
import {AccountIPBansResponse, BanAccountIPRequest, SessionList, StatusOk} from '@renop/proto';
import {RenopDialog} from './components/dialog.js';
import {createButton} from './components/button.js';
import {createBadge} from './components/badge.js';
import {createEmptyState} from './components/empty-state.js';
import {logout} from './auth.js';
import {formatTimestamp} from './time.js';
import {caughtErrorMessage, localizedResponseError} from './response-errors.js';

export interface SessionView {
    public_id?: string;
    username?: string;
    ip?: string;
    user_agent?: string;
    created_at?: number;
    last_active?: number;
    expires_at?: number;
    current?: boolean;
    login_method?: string;
    os?: string;
    os_version?: string;
    browser?: string;
    browser_version?: string;
    architecture?: string;
    device_model?: string;
    recent_ips?: string[];
    recentIps?: string[];
}

export interface SessionsDialogOptions {
    mode: 'self' | 'admin';
    username?: string;
}

/**
 * Resolve display text for login method.
 */
function formatLoginMethod(method?: string): string {
    if (method === 'basic_auth') return t('sessions.methodBasicAuth');
    if (method === 'api_token') return t('sessions.methodAPIToken');
    const [primary, factor] = String(method || '').split('+');
    let label = primary.startsWith('oauth:') ? t('oauth.sessionMethod', {provider: primary.slice(6)})
        : t(primary === 'fido' ? 'sessions.methodFido' : primary === 'github' ? 'sessions.methodGithub' : 'sessions.methodPassword');
    if (factor === 'totp') label += ' + ' + t('mfa.authenticator');
    if (factor === 'passkey') label += ' + ' + t('sessions.methodFido');
    return label;
}

/**
 * Shorten public id to an 8-character identification string.
 */
function shortSessionId(publicId?: string): string {
    const id = (publicId || '').trim();
    if (!id) return '—';
    if (id.length <= 8) return id;
    return id.slice(0, 8);
}

/**
 * Format a millisecond timestamp for display, or return an em dash if invalid.
 */
function formatDateTime(ms: number | string | null | undefined): string {
    return formatTimestamp(ms, {fallback: '—'});
}

/**
 * Shorten a user-agent string for the sessions table device column.
 */
function shortDevice(userAgent?: string): string {
    const ua = (userAgent || '').trim();
    if (!ua) return t('sessions.unknownDevice');
    if (ua.length <= 72) return ua;
    return ua.slice(0, 69) + '…';
}

function formatSessionDevice(session?: SessionView | null): string {
    if (!session) return t('sessions.unknownDevice');
    const parts: string[] = [];
    if (session.os) {
        let osStr = session.os;
        if (session.os_version && !session.os.includes(session.os_version)) {
            osStr += ' (' + session.os_version + ')';
        }
        parts.push(osStr);
    }
    if (session.browser) {
        let bStr = session.browser;
        if (session.browser_version) {
            bStr += ' ' + session.browser_version;
        }
        parts.push(bStr);
    }
    if (session.architecture) {
        parts.push(session.architecture);
    }
    if (session.device_model) {
        parts.push(session.device_model);
    }
    if (parts.length > 0) {
        return parts.join(' · ');
    }
    return shortDevice(session.user_agent);
}

function getSessionIPs(session: SessionView): string[] {
    const list = Array.isArray(session.recent_ips) && session.recent_ips.length > 0
        ? session.recent_ips
        : (Array.isArray(session.recentIps) && session.recentIps.length > 0 ? session.recentIps : (session.ip ? [session.ip] : []));
    return list.slice(0, 10);
}

/**
 * Build the API URL used to list sessions for the given dialog mode.
 */
function listUrl(opts: SessionsDialogOptions): string {
    if (opts.mode === 'admin') {
        return `/api/users/${encodeURIComponent(opts.username || '')}/sessions`;
    }
    return '/api/auth/profile/sessions';
}

/**
 * Build the API URL used to revoke a single session.
 */
function revokeOneUrl(opts: SessionsDialogOptions, publicId: string): string {
    if (opts.mode === 'admin') {
        return `/api/users/${encodeURIComponent(opts.username || '')}/sessions/${encodeURIComponent(publicId)}`;
    }
    return `/api/auth/profile/sessions/${encodeURIComponent(publicId)}`;
}

/**
 * Build the API URL used for bulk session revoke (all / others).
 */
function revokeBulkUrl(opts: SessionsDialogOptions): string {
    if (opts.mode === 'admin') {
        return `/api/users/${encodeURIComponent(opts.username || '')}/sessions/revoke-all`;
    }
    return '/api/auth/profile/sessions/revoke-others';
}

/**
 * Fetch the session list for the current dialog mode.
 */
async function loadSessions(opts: SessionsDialogOptions): Promise<SessionView[]> {
    const {response, data} = await fetchProto(listUrl(opts), SessionList);
    if (response.status === 401 || response.status === 403) {
        if (opts.mode === 'self') logout('kicked');
        throw await localizedResponseError(response, 'sessions.loadFailed');
    }
    if (!response.ok) throw await localizedResponseError(response, 'sessions.loadFailed');
    return (data as { sessions?: SessionView[] })?.sessions || [];
}

/**
 * Perform a credentialed session mutation request (DELETE/POST).
 */
async function mutateSessions(url: string, method: string): Promise<Response> {
    return apiRequest(url, {
        method,
        headers: {
            Accept: PROTO_CONTENT_TYPE,
            'Content-Type': PROTO_CONTENT_TYPE,
        },
        body: method === 'POST' ? new Uint8Array(0) : undefined,
    });
}

/**
 * Revoke a single session by public id.
 */
async function revokeOne(opts: SessionsDialogOptions, publicId: string): Promise<void> {
    const response = await mutateSessions(revokeOneUrl(opts, publicId), 'DELETE');
    if (response.status === 401 || response.status === 403) {
        if (opts.mode === 'self') logout('kicked');
        throw await localizedResponseError(response, 'sessions.revokeFailed');
    }
    if (!response.ok) throw await localizedResponseError(response, 'sessions.revokeFailed');
}

/**
 * Revoke all (admin) or other (self) sessions in bulk.
 */
async function revokeBulk(opts: SessionsDialogOptions): Promise<void> {
    const response = await mutateSessions(revokeBulkUrl(opts), 'POST');
    if (response.status === 401 || response.status === 403) {
        if (opts.mode === 'self') logout('kicked');
        throw await localizedResponseError(response, 'sessions.revokeOthersFailed');
    }
    if (!response.ok) throw await localizedResponseError(response, 'sessions.revokeOthersFailed');
}

/**
 * Sort sessions with the current session first, then by last active descending.
 */
function sortSessions(sessions: SessionView[]): SessionView[] {
    return [...sessions].sort((a, b) => {
        if (a.current && !b.current) return -1;
        if (!a.current && b.current) return 1;
        return (b.last_active || 0) - (a.last_active || 0);
    });
}

/**
 * Resolve after the given delay (used for leave animations).
 */
function waitMs(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms));
}

/**
 * Enable click-drag (and trackpad-friendly) horizontal scrolling on a container.
 */
function enableDragScroll(container: HTMLElement | null): void {
    if (!container || container.dataset.dragScroll === '1') return;
    container.dataset.dragScroll = '1';

    let isDown = false;
    let startX = 0;
    let startScrollLeft = 0;
    let targetScrollLeft = 0;
    let moved = false;
    let rafId: number | null = null;
    let lastX = 0;
    let velocity = 0;
    let lastTime = 0;
    let inertiaRaf: number | null = null;

    const stopInertia = () => {
        if (inertiaRaf) {
            cancelAnimationFrame(inertiaRaf);
            inertiaRaf = null;
        }
    };

    const updateScroll = () => {
        container.scrollLeft = targetScrollLeft;
        rafId = null;
    };

    const requestScroll = () => {
        if (!rafId) {
            rafId = requestAnimationFrame(updateScroll);
        }
    };

    const onMove = (clientX: number, e?: Event) => {
        if (!isDown) return;
        const now = performance.now();
        const dt = now - (lastTime || now);
        const dx = clientX - startX;

        if (dt > 0) {
            velocity = (clientX - lastX) / dt;
        }
        lastX = clientX;
        lastTime = now;

        if (Math.abs(dx) > 3) moved = true;
        if (moved && e && e.cancelable) e.preventDefault();

        targetScrollLeft = startScrollLeft - dx;
        requestScroll();
    };

    const onMouseMove = (e: MouseEvent) => onMove(e.clientX, e);

    const applyInertia = () => {
        if (Math.abs(velocity) < 0.05) {
            velocity = 0;
            return;
        }
        container.scrollLeft -= velocity * 14;
        velocity *= 0.90;
        inertiaRaf = requestAnimationFrame(applyInertia);
    };

    const onMouseUp = () => {
        if (!isDown) return;
        isDown = false;
        container.classList.remove('is-dragging');
        window.removeEventListener('mousemove', onMouseMove);
        window.removeEventListener('mouseup', onMouseUp);

        if (moved && Math.abs(velocity) > 0.1) {
            inertiaRaf = requestAnimationFrame(applyInertia);
        }
    };

    container.addEventListener('mousedown', (e: MouseEvent) => {
        if (e.button !== 0) return;
        if ((e.target as HTMLElement | null)?.closest('button, a, input, select, textarea, label')) return;
        stopInertia();
        isDown = true;
        moved = false;
        container.classList.add('is-dragging');
        startX = e.clientX;
        lastX = e.clientX;
        lastTime = performance.now();
        velocity = 0;
        startScrollLeft = container.scrollLeft;
        targetScrollLeft = startScrollLeft;
        window.addEventListener('mousemove', onMouseMove);
        window.addEventListener('mouseup', onMouseUp);
    });

    container.addEventListener('touchstart', (e: TouchEvent) => {
        if (!e.touches[0]) return;
        if ((e.target as HTMLElement | null)?.closest('button, a, input, select, textarea, label')) return;
        stopInertia();
        isDown = true;
        moved = false;
        container.classList.add('is-dragging');
        startX = e.touches[0].clientX;
        lastX = e.touches[0].clientX;
        lastTime = performance.now();
        velocity = 0;
        startScrollLeft = container.scrollLeft;
        targetScrollLeft = startScrollLeft;
    }, {passive: true});

    container.addEventListener('touchmove', (e: TouchEvent) => {
        if (!e.touches[0]) return;
        onMove(e.touches[0].clientX, e);
    }, {passive: false});

    const onTouchEnd = () => {
        if (!isDown) return;
        isDown = false;
        container.classList.remove('is-dragging');
        if (moved && Math.abs(velocity) > 0.1) {
            inertiaRaf = requestAnimationFrame(applyInertia);
        }
    };
    container.addEventListener('touchend', onTouchEnd);
    container.addEventListener('touchcancel', onTouchEnd);

    container.addEventListener('wheel', (e: WheelEvent) => {
        if (container.scrollWidth <= container.clientWidth + 1) return;
        const mostlyVertical = Math.abs(e.deltaY) > Math.abs(e.deltaX);
        if (mostlyVertical && e.deltaY !== 0) {
            stopInertia();
            container.scrollLeft += e.deltaY;
            e.preventDefault();
        }
    }, {passive: false});

    container.addEventListener('click', (e: MouseEvent) => {
        if (moved) {
            e.preventDefault();
            e.stopPropagation();
            moved = false;
        }
    }, true);
}

/**
 * Open the sessions management dialog for the current user or an admin target.
 */
export function openSessionsDialog(options: SessionsDialogOptions = {mode: 'self'}): Promise<unknown> {
    const opts: { mode: 'self' | 'admin'; username: string } = {
        mode: options.mode === 'admin' ? 'admin' : 'self',
        username: options.username || '',
    };
    if (opts.mode === 'admin' && !opts.username) {
        showAlert(t('sessions.loadFailed'), 'error');
        return Promise.resolve(false);
    }

    const title = opts.mode === 'admin'
        ? t('sessions.adminTitle', {name: opts.username})
        : t('sessions.title');
    const subtitle = opts.mode === 'admin'
        ? t('sessions.adminSubtitle', {name: opts.username})
        : '';

    const bodyRoot = el('div', {class: 'sessions-dialog-body'});
    const sessionsView = el('div', {class: 'sessions-view'});
    const toolbar = el('div', {class: 'sessions-dialog-toolbar'});
    const listHost = el('div', {class: 'sessions-dialog-list'});
    sessionsView.append(toolbar, listHost);

    const bannedIpsView = el('div', {class: 'banned-ips-view', hidden: true});
    const bannedIpsToolbar = el('div', {class: 'sessions-dialog-toolbar'});
    const bannedIpsListHost = el('div', {class: 'banned-ips-list-host'});
    bannedIpsView.append(bannedIpsToolbar, bannedIpsListHost);

    bodyRoot.append(sessionsView, bannedIpsView);

    let dialogRef: (HTMLElement & { close?: (result?: unknown) => void }) | null = null;
    let sessions: SessionView[] = [];
    let hasLoadedOnce = false;
    let refreshInFlight = false;

    const refreshBtn = createButton(t('sessions.refresh'), {
        class: 'pill-btn pill-btn--soft pill-btn--sm sessions-toolbar-btn',
        icon: 'refresh',
        iconProps: {width: '14', height: '14'},
        onClick: () => {
            refresh({animate: true});
        },
    });

    const bulkLabel = opts.mode === 'admin'
        ? t('sessions.revokeAll')
        : t('sessions.revokeOthers');
    const bulkBtn = createButton(bulkLabel, {
        class: 'pill-btn pill-btn--danger pill-btn--sm sessions-toolbar-btn',
        icon: 'delete',
        iconProps: {width: '14', height: '14'},
        onClick: async () => {
            const confirmMsg = opts.mode === 'admin'
                ? t('sessions.confirmRevokeAll', {name: opts.username})
                : t('sessions.confirmRevokeOthers');
            if (!(await (window as unknown as {
                showConfirm: (msg: string) => Promise<boolean>
            }).showConfirm(confirmMsg))) return;
            try {
                bulkBtn.disabled = true;
                listHost.classList.add('is-busy');
                await revokeBulk(opts);
                showAlert(
                    opts.mode === 'admin' ? t('sessions.revokedAll') : t('sessions.revokedOthers'),
                    'success'
                );
                await refresh({animate: true, removeGone: true});
            } catch (e) {
                console.error('Failed to revoke sessions', e);
                showAlert(caughtErrorMessage(e, 'sessions.revokeOthersFailed'), 'error');
            } finally {
                listHost.classList.remove('is-busy');
                updateBulkDisabled();
            }
        },
    });

    const bannedIpsBtn = createButton(t('sessions.bannedIPsBtn'), {
        class: 'pill-btn pill-btn--soft pill-btn--sm sessions-toolbar-btn',
        icon: 'ssl',
        iconProps: {width: '14', height: '14'},
        onClick: () => {
            switchToView('banned_ips');
        }
    });
    toolbar.append(refreshBtn, bulkBtn, bannedIpsBtn);

    const backBtn = createButton(t('sessions.backToSessions') || 'Back', {
        class: 'pill-btn pill-btn--soft pill-btn--sm sessions-toolbar-btn',
        icon: 'chevronLeft',
        iconProps: {width: '14', height: '14'},
        onClick: () => {
            switchToView('sessions');
        }
    });
    bannedIpsToolbar.append(backBtn);

    function switchToView(targetView: 'sessions' | 'banned_ips') {
        const modalContent = dialogRef?.querySelector?.('.modal-content') || dialogRef || bodyRoot;
        const isGoingToBanned = targetView === 'banned_ips';

        const mutate = () => {
            if (isGoingToBanned) {
                sessionsView.hidden = true;
                sessionsView.classList.remove('sessions-view-enter-backward');
                bannedIpsView.hidden = false;
                retriggerClass(bannedIpsView, 'sessions-view-enter-forward');
                const titleEl = dialogRef?.querySelector?.('.modal-title');
                if (titleEl) titleEl.textContent = t('sessions.bannedIPsTitle');
                const subtitleEl = dialogRef?.querySelector?.('.modal-subtitle');
                if (subtitleEl) subtitleEl.textContent = t('sessions.bannedIPsSubtitle');
                loadBannedIPs();
            } else {
                bannedIpsView.hidden = true;
                bannedIpsView.classList.remove('sessions-view-enter-forward');
                sessionsView.hidden = false;
                retriggerClass(sessionsView, 'sessions-view-enter-backward');
                const titleEl = dialogRef?.querySelector?.('.modal-title');
                if (titleEl) titleEl.textContent = title;
                const subtitleEl = dialogRef?.querySelector?.('.modal-subtitle');
                if (subtitleEl) subtitleEl.textContent = subtitle;
            }
        };

        if (typeof morphElementHeight === 'function') {
            void morphElementHeight(modalContent as HTMLElement, mutate, {duration: 260});
        } else {
            mutate();
        }
    }

    async function loadBannedIPs() {
        bannedIpsListHost.replaceChildren(createLoadingState(t('sessions.loading'), 'sessions-loading'));
        try {
            const query = opts.mode === 'admin' && opts.username ? `?username=${encodeURIComponent(opts.username)}` : '';
            const {response: res, data} = await fetchProto('/api/auth/profile/ip-bans' + query, AccountIPBansResponse);
            if (!res.ok) throw new Error('Failed to load banned IPs');
            const ips: string[] = Array.isArray((data as { ips?: string[] })?.ips) ? ((data as {
                ips?: string[]
            }).ips || []) : [];
            bannedIpsListHost.replaceChildren();
            if (ips.length === 0) {
                bannedIpsListHost.appendChild(createEmptyState({
                    message: t('sessions.bannedIPsEmpty'),
                    icon: 'ssl'
                }));
                return;
            }
            const list = el('ul', {class: 'banned-ips-items'});
            ips.forEach(ip => {
                const ipSpan = el('span', {class: 'sessions-mono'}, ip);
                const unbanBtn = createButton(t('sessions.unban'), {
                    class: 'pill-btn pill-btn--danger pill-btn--sm',
                    icon: 'delete',
                    iconProps: {width: '14', height: '14'},
                    onClick: async () => {
                        if (!(await (window as unknown as {
                            showConfirm: (msg: string) => Promise<boolean>
                        }).showConfirm(t('sessions.confirmUnban', {ip})))) return;
                        try {
                            unbanBtn.disabled = true;
                            const delQuery = opts.mode === 'admin' && opts.username ? `?username=${encodeURIComponent(opts.username)}` : '';
                            const delRes = await apiRequest(`/api/auth/profile/ip-bans/${encodeURIComponent(ip)}${delQuery}`, {
                                method: 'DELETE'
                            });
                            if (!delRes.ok) throw new Error('Failed to unban IP');
                            showAlert(t('sessions.ipUnbanned'), 'success');
                            await loadBannedIPs();
                        } catch (err) {
                            console.error('Failed to unban IP', err);
                            showAlert(t('sessions.unbanFailed'), 'error');
                        } finally {
                            unbanBtn.disabled = false;
                        }
                    }
                });
                const item = el('li', {class: 'banned-ip-item'}, ipSpan, unbanBtn);
                list.appendChild(item);
            });
            bannedIpsListHost.appendChild(list);
        } catch (err) {
            console.error('Failed to load banned IPs', err);
            bannedIpsListHost.replaceChildren();
            showAlert(caughtErrorMessage(err, 'sessions.loadFailed'), 'error');
        }
    }

    function buildIPCell(session: SessionView): HTMLElement {
        const ips = getSessionIPs(session);
        if (!ips.length) {
            return el('td', {class: 'sessions-mono sessions-col-ip'}, '—');
        }
        const container = el('div', {class: 'sessions-ip-container'});
        ips.forEach(ip => {
            const item = el('div', {class: 'sessions-ip-item'});
            const text = el('span', {class: 'sessions-ip-text'}, ip);
            item.appendChild(text);
            const banBtn = createButton('', {
                class: 'sessions-ip-ban-btn',
                icon: 'delete',
                iconProps: {width: '12', height: '12'},
                title: t('sessions.banIp'),
                onClick: async (e) => {
                    e.stopPropagation();
                    if (!(await (window as unknown as {
                        showConfirm: (msg: string) => Promise<boolean>
                    }).showConfirm(t('sessions.confirmBanIp', {ip})))) return;
                    try {
                        banBtn.disabled = true;
                        const bodyData: { ip: string; username?: string } = {ip};
                        if (opts.mode === 'admin' && opts.username) {
                            bodyData.username = opts.username;
                        }
                        const {response: res} = await postProto('/api/auth/profile/ip-bans', BanAccountIPRequest, bodyData, StatusOk);
                        if (!res.ok) throw new Error('Failed to ban IP');
                        showAlert(t('sessions.ipBanned'), 'success');
                    } catch (err) {
                        console.error('Failed to ban IP', err);
                        showAlert(t('sessions.banIpFailed'), 'error');
                    } finally {
                        banBtn.disabled = false;
                    }
                }
            });
            item.appendChild(banBtn);
            container.appendChild(item);
        });
        return el('td', {class: 'sessions-col-ip'}, container);
    }

    function updateBulkDisabled(): void {
        const hasCurrent = sessions.some(s => s.current);
        const others = sessions.filter(s => !s.current).length;
        bulkBtn.disabled = hasCurrent ? others === 0 : sessions.length === 0;
    }

    function showInitialLoading(): void {
        listHost.replaceChildren();
        listHost.appendChild(createLoadingState(t('sessions.loading'), 'sessions-loading'));
    }

    function showEmpty(): void {
        listHost.replaceChildren();
        listHost.appendChild(createEmptyState({
            message: t('sessions.empty'),
            subtext: t('sessions.emptyHint'),
            icon: 'ssl',
        }));
    }

    function ensureTable(): { wrap: HTMLElement; tbody: HTMLElement } {
        let wrap = listHost.querySelector('.sessions-table-wrap') as HTMLElement | null;
        let tbody = listHost.querySelector('.sessions-table tbody') as HTMLElement | null;
        if (wrap && tbody) {
            return {wrap, tbody};
        }

        listHost.replaceChildren();
        const table = el('table', {class: 'sessions-table'});
        const thead = el('thead', {},
            el('tr', {},
                el('th', {class: 'sessions-col-id'}, t('sessions.colId')),
                el('th', {}, t('sessions.colDevice')),
                el('th', {class: 'sessions-col-method'}, t('sessions.colMethod')),
                el('th', {}, t('sessions.colIp')),
                el('th', {}, t('sessions.colLastActive')),
                el('th', {}, t('sessions.colExpires')),
                el('th', {class: 'sessions-col-actions'}, t('sessions.colActions')),
            )
        );
        tbody = el('tbody');
        table.append(thead, tbody);
        wrap = el('div', {class: 'sessions-table-wrap'}, table);
        listHost.appendChild(wrap);
        enableDragScroll(wrap);
        return {wrap, tbody};
    }

    function buildRow(session: SessionView): HTMLTableRowElement {
        const idSpan = el('span', {title: session.public_id || ''}, shortSessionId(session.public_id));
        const idCell = el('td', {class: 'sessions-mono sessions-col-id'}, idSpan);

        const deviceCell = el('td', {class: 'sessions-device-cell'});
        const deviceMain = el('div', {class: 'sessions-device-main'}, formatSessionDevice(session));
        deviceMain.title = session.user_agent || '';
        deviceCell.appendChild(deviceMain);
        const badgeHost = el('div', {class: 'sessions-badge-host'});
        if (session.current) {
            badgeHost.appendChild(createBadge(t('sessions.currentBadge'), 'admin'));
        }
        deviceCell.appendChild(badgeHost);

        const methodCell = el('td', {class: 'sessions-col-method'}, formatLoginMethod(session.login_method));

        const revokeBtn = createButton('', {
            class: 'table-action-btn delete-btn sessions-revoke-btn',
            icon: 'delete',
            title: t('sessions.revoke'),
            onClick: async () => {
                const msg = session.current
                    ? t('sessions.confirmRevokeCurrent')
                    : t('sessions.confirmRevoke');
                if (!(await (window as unknown as {
                    showConfirm: (msg: string) => Promise<boolean>
                }).showConfirm(msg))) return;
                try {
                    revokeBtn.disabled = true;
                    await revokeOne(opts, session.public_id || '');
                    if (session.current) {
                        showAlert(t('sessions.revokedCurrent'), 'success');
                        if (dialogRef && typeof dialogRef.close === 'function') {
                            dialogRef.close(true);
                        }
                        logout('kicked');
                        return;
                    }
                    showAlert(t('sessions.revoked'), 'success');
                    await animateRemoveRows([session.public_id || '']);
                    sessions = sessions.filter(s => s.public_id !== session.public_id);
                    if (!sessions.length) {
                        showEmpty();
                    }
                    updateBulkDisabled();
                } catch (e) {
                    revokeBtn.disabled = false;
                    console.error('Failed to revoke session', e);
                    showAlert(caughtErrorMessage(e, 'sessions.revokeFailed'), 'error');
                }
            },
        });
        revokeBtn.appendChild(el('span', {class: 'btn-text'}, t('sessions.revoke')));

        const row = el('tr', {
                class: session.current ? 'sessions-row sessions-row--current' : 'sessions-row',
            },
            idCell,
            deviceCell,
            methodCell,
            buildIPCell(session),
            el('td', {class: 'sessions-col-last-active'}, formatDateTime(session.last_active)),
            el('td', {class: 'sessions-col-expires'}, formatDateTime(session.expires_at)),
            el('td', {class: 'sessions-col-actions'}, revokeBtn),
        ) as HTMLTableRowElement;
        row.dataset.publicId = session.public_id || '';
        return row;
    }

    function updateRow(session: SessionView, row: HTMLTableRowElement): void {
        row.classList.toggle('sessions-row--current', !!session.current);
        const idCell = row.querySelector('.sessions-col-id span');
        if (idCell) {
            idCell.textContent = shortSessionId(session.public_id);
            idCell.setAttribute('title', session.public_id || '');
        }
        const deviceMain = row.querySelector('.sessions-device-main');
        if (deviceMain) {
            deviceMain.textContent = formatSessionDevice(session);
            deviceMain.setAttribute('title', session.user_agent || '');
        }
        const badgeHost = row.querySelector('.sessions-badge-host');
        if (badgeHost) {
            badgeHost.replaceChildren();
            if (session.current) {
                badgeHost.appendChild(createBadge(t('sessions.currentBadge'), 'admin'));
            }
        }
        const methodCell = row.querySelector('.sessions-col-method');
        if (methodCell) methodCell.textContent = formatLoginMethod(session.login_method);
        const ipCell = row.querySelector('.sessions-col-ip');
        if (ipCell) {
            ipCell.replaceWith(buildIPCell(session));
        }
        const lastCell = row.querySelector('.sessions-col-last-active');
        if (lastCell) lastCell.textContent = formatDateTime(session.last_active);
        const expCell = row.querySelector('.sessions-col-expires');
        if (expCell) expCell.textContent = formatDateTime(session.expires_at);
    }

    async function animateRemoveRows(publicIds: string[]): Promise<void> {
        if (!publicIds.length) return;
        const idSet = new Set(publicIds);
        const rows = ([...listHost.querySelectorAll('tr.sessions-row')] as HTMLTableRowElement[]).filter((row) => {
            const id = row.dataset.publicId;
            return id && idSet.has(id);
        });
        if (!rows.length) return;

        rows.forEach((row) => {
            row.style.height = `${row.getBoundingClientRect().height}px`;
            row.classList.add('sessions-row--leaving');
        });
        void (listHost as HTMLElement).offsetHeight;
        rows.forEach((row) => {
            row.style.height = '0px';
            row.style.paddingTop = '0';
            row.style.paddingBottom = '0';
            row.style.opacity = '0';
        });
        await waitMs(220);
        rows.forEach((row) => row.remove());
    }

    async function renderSessions({removeGone = true, animateIn = true}: {
        removeGone?: boolean;
        animateIn?: boolean
    } = {}): Promise<void> {
        if (!sessions.length) {
            showEmpty();
            updateBulkDisabled();
            return;
        }

        const sorted = sortSessions(sessions);
        const {tbody} = ensureTable();
        const existing = new Map(
            ([...tbody.querySelectorAll('tr.sessions-row')] as HTMLTableRowElement[]).map((row) => [row.dataset.publicId, row])
        );
        const nextIds = new Set(sorted.map((s) => s.public_id));

        if (removeGone) {
            const gone = [...existing.keys()].filter((id): id is string => !!id && !nextIds.has(id));
            if (gone.length) {
                await animateRemoveRows(gone);
                gone.forEach((id) => existing.delete(id));
            }
        }

        const frag = document.createDocumentFragment();
        const newRows: HTMLTableRowElement[] = [];

        sorted.forEach((session) => {
            let row = existing.get(session.public_id);
            if (row) {
                updateRow(session, row);
                frag.appendChild(row);
            } else {
                row = buildRow(session);
                if (animateIn) {
                    row.classList.add('sessions-row--enter');
                    newRows.push(row);
                }
                frag.appendChild(row);
            }
        });

        tbody.replaceChildren(frag);

        if (newRows.length) {
            requestAnimationFrame(() => {
                newRows.forEach((row) => row.classList.add('sessions-row--enter-active'));
                setTimeout(() => {
                    newRows.forEach((row) => {
                        row.classList.remove('sessions-row--enter', 'sessions-row--enter-active');
                    });
                }, 240);
            });
        }

        updateBulkDisabled();
    }

    async function refresh({animate = false, removeGone = true}: {
        animate?: boolean;
        removeGone?: boolean
    } = {}): Promise<void> {
        if (refreshInFlight) return;
        refreshInFlight = true;

        const showSkeleton = !hasLoadedOnce;
        if (showSkeleton) {
            showInitialLoading();
        } else if (animate) {
            listHost.classList.add('is-refreshing');
            refreshBtn.classList.add('is-spinning');
            refreshBtn.disabled = true;
        }

        try {
            sessions = await loadSessions(opts);
            hasLoadedOnce = true;
            await renderSessions({removeGone, animateIn: hasLoadedOnce});
        } catch (e) {
            if (!hasLoadedOnce) {
                sessions = [];
                showEmpty();
            }
            showAlert(caughtErrorMessage(e, 'sessions.loadFailed'), 'error');
            updateBulkDisabled();
        } finally {
            listHost.classList.remove('is-refreshing');
            refreshBtn.classList.remove('is-spinning');
            refreshBtn.disabled = false;
            refreshInFlight = false;
        }
    }

    showInitialLoading();

    const closePromise = RenopDialog.show({
        id: 'renop-sessions-dialog',
        className: 'sessions-dialog',
        maxWidth: '760px',
        title,
        subtitle,
        icon: 'ssl',
        body: bodyRoot,
        footer: [
            {
                text: t('sessions.close'),
                className: 'pill-btn pill-btn--soft pill-btn--sm',
                onClick: (_e: Event, d: { close: (res: boolean) => void }) => d.close(false),
            },
        ],
    });

    dialogRef = document.getElementById('renop-sessions-dialog') as (HTMLElement & {
        close?: (result?: unknown) => void
    }) | null;
    refresh();
    return closePromise;
}
