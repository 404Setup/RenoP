/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {byId, el} from '@renop/ui/dom';
import {makeCustomSelect, type CustomSelectController} from '@renop/ui/custom-select';
import {createLoadingState} from '@renop/ui/loading';
import {AccessTokenList} from '@renop/proto';
import {
    TrafficLogList,
    TrafficResetCardActionResponse,
    TrafficResetCardAssignRequest,
    TrafficResetCardList,
    TrafficResetCardRequest,
    type TrafficLogListData,
    type TrafficResetCardData,
} from '@renop/proto/traffic';

type TrafficDeductionLogData = NonNullable<TrafficLogListData['logs']>[number];
import {deleteProto, fetchProto, postProto} from './api.js';
import {showAlert, showConfirm} from './alert.js';
import {navigateBack} from './back-navigation.js';
import {formatBytes} from './browser/utils.js';
import {writeClipboardText} from './clipboard.js';
import {animateFieldsToggle} from './cfg-ui.js';
import {createFieldRow, RenopDialog} from './components.js';
import {t} from './i18n.js';
import {
    navigateToDashboard,
    navigateTrafficSubpage,
    navigateToTrafficCardCreate,
    navigateToTrafficCardStatus,
    navigateToTrafficCards,
    navigateToTrafficLogs,
    trafficRouteForTab,
    trafficSubpageFromPath,
    type TrafficSubpageRouteMatch,
} from './subpage-routes.js';
export {
    navigateToTrafficCardCreate,
    navigateToTrafficCardStatus,
    navigateToTrafficCards,
    navigateToTrafficLogs,
    trafficRouteForTab,
    trafficSubpageFromPath,
    type TrafficSubpageRouteMatch,
};
import {exitProtectedRouteOnDenial} from './protected-route.js';
import {responseErrorMessage} from './response-errors.js';
import {formatTimestamp} from './time.js';
import {formatCompactCount} from './analytics-charts.js';

const CARD_KINDS = [
    'penalty',
    'hourly',
    'daily',
    'monthly',
    'complete',
    'traffic_credit',
    'publication_reset',
    'publication_credit',
    'publication_unlimited',
    'unlimited',
] as const;

type CardStatusBucket = 'active' | 'unclaimed' | 'used' | 'expired';

let cachedCards: TrafficResetCardData[] = [];
let statusFilter: 'all' | CardStatusBucket = 'all';
let kindFilter = 'all';
let cardSearch = '';
let selectedStatusCardId = '';
let statusGeneratedKeys = new Map<string, string>();
let knownUsernames: string[] = [];
let usersLoaded = false;

let loadedLogs: TrafficDeductionLogData[] = [];
let logsNextCursor = '';
let logsFilterText = '';
let subnavBound = false;
let managementBound = false;
let createFormBuilt = false;
let statusBound = false;
let logsBound = false;
let kindFilterController: CustomSelectController | null = null;
let statusCardSelectController: CustomSelectController | null = null;

function animateSectionUpdate(container: HTMLElement | null, staggerSelector?: string): void {
    if (!container || typeof container.animate !== 'function') return;
    if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    container.animate(
        [{opacity: 0.45, transform: 'translateY(6px)'}, {opacity: 1, transform: 'none'}],
        {duration: 220, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)'}
    );
    if (!staggerSelector) return;
    const children = container.querySelectorAll<HTMLElement>(staggerSelector);
    children.forEach((child, index) => {
        if (index >= 16 || typeof child.animate !== 'function') return;
        child.animate(
            [{opacity: 0, transform: 'translateY(8px)'}, {opacity: 1, transform: 'none'}],
            {
                duration: 220,
                delay: Math.min(index * 20, 160),
                fill: 'backwards',
                easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)',
            }
        );
    });
}

function attachSelectHost(
    hostId: string,
    prevController: CustomSelectController | null,
    options: Array<{value: string; label: string}>,
    currentValue: string,
    onChange: (value: string) => void
): CustomSelectController | null {
    const host = byId(hostId);
    if (!host) return prevController;
    if (prevController && prevController.isConnected) {
        prevController.setOptions(options, currentValue);
        return prevController;
    }
    prevController?.destroy();
    const ctrl = makeCustomSelect(options, currentValue, onChange);
    const btn = ctrl.querySelector('button');
    const fieldLabel = host.parentElement?.querySelector('label');
    if (btn?.id && fieldLabel) {
        fieldLabel.htmlFor = btn.id;
    }
    host.replaceChildren(ctrl);
    return ctrl;
}

function bindSharedSubnavClicks(): void {
    if (subnavBound) return;
    subnavBound = true;
    document.addEventListener('click', (event) => {
        const btn = (event.target as HTMLElement | null)?.closest<HTMLButtonElement>('[data-traffic-nav]');
        if (!btn) return;
        const target = btn.dataset.trafficNav as TrafficSubpageRouteMatch['tabId'] | undefined;
        if (!target) return;
        navigateTrafficSubpage(target, target === 'traffic-card-status' ? selectedStatusCardId : '');
    });
}

function classifyCardStatus(card: TrafficResetCardData, now: number = Date.now()): CardStatusBucket {
    if (card.used) return 'used';
    const exp = Number(card.expires_at || 0);
    if (exp > 0 && exp <= now) return 'expired';
    if (!card.owner_username) return 'unclaimed';
    return 'active';
}

function cardStatusLabel(bucket: CardStatusBucket): string {
    if (bucket === 'used') return t('trafficCards.statusUsed') || 'Used';
    if (bucket === 'expired') return t('trafficCards.statusExpired') || 'Expired';
    if (bucket === 'unclaimed') return t('trafficCards.statusUnclaimed') || 'Unclaimed';
    return t('trafficCards.statusActive') || 'Active';
}

function describeCardBenefits(card: TrafficResetCardData): string[] {
    const tags: string[] = [];
    if (Number(card.penalties || 0) > 0) {
        tags.push(`${t('trafficCards.field.penalties')}: ${card.penalties}`);
    }
    if (Number(card.hourly_bytes || 0) > 0) {
        tags.push(`+1h ${formatBytes(Number(card.hourly_bytes))}`);
    }
    if (Number(card.daily_bytes || 0) > 0) {
        tags.push(`+24h ${formatBytes(Number(card.daily_bytes))}`);
    }
    if (Number(card.monthly_bytes || 0) > 0) {
        tags.push(`+30d ${formatBytes(Number(card.monthly_bytes))}`);
    }
    if (Number(card.file_limit || 0) > 0) {
        tags.push(`+${card.file_limit} ${t('profile.files') || 'files'}`);
    }
    if (Number(card.byte_limit || 0) > 0) {
        tags.push(`+${formatBytes(Number(card.byte_limit))}`);
    }
    if (Number(card.publication_limit || 0) > 0) {
        tags.push(`+${card.publication_limit} pub`);
    }
    if (Number(card.extra_validity_seconds || 0) > 0) {
        tags.push(`${card.extra_validity_seconds}s`);
    }
    return tags;
}

async function ensureUserSuggestions(datalist: HTMLDataListElement | null): Promise<void> {
    if (!datalist) return;
    if (!usersLoaded) {
        try {
            const {response, data} = await fetchProto('/api/users', AccessTokenList);
            if (response.ok && data?.tokens) {
                knownUsernames = data.tokens
                    .map(tok => String(tok.name || '').trim())
                    .filter(name => name && name.toLowerCase() !== 'guest')
                    .sort((a, b) => a.localeCompare(b));
                usersLoaded = true;
            }
        } catch {
            // Autocomplete suggestions are optional; admins can still type a username directly.
        }
    }
    datalist.replaceChildren(...knownUsernames.map(name => el('option', {value: name})));
}

async function fetchAllCards(): Promise<{ok: boolean; cards: TrafficResetCardData[]; error?: string}> {
    const {response, data} = await fetchProto('/api/traffic-quota/cards?all=1', TrafficResetCardList);
    if (exitProtectedRouteOnDenial(response)) {
        return {ok: false, cards: []};
    }
    if (!response.ok || !data) {
        return {ok: false, cards: [], error: await responseErrorMessage(response, 'trafficCards.failed')};
    }
    cachedCards = data.cards || [];
    return {ok: true, cards: cachedCards};
}

async function revokeCardById(cardId: string): Promise<boolean> {
    const confirmed = await showConfirm(
        t('trafficCards.confirmRevoke', {id: cardId}) || `Revoke reset card ${cardId}? This permanently deletes the card.`,
        {danger: true}
    );
    if (!confirmed) return false;
    try {
        const {response, data} = await deleteProto(`/api/traffic-quota/cards/${encodeURIComponent(cardId)}`, TrafficResetCardActionResponse);
        if (exitProtectedRouteOnDenial(response)) return false;
        if (!response.ok || !data?.revoked) {
            showAlert(await responseErrorMessage(response, 'trafficCards.revokeFailed'), 'error');
            return false;
        }
        statusGeneratedKeys.delete(cardId);
        showAlert(t('trafficCards.revokeSuccess') || 'Reset card revoked.', 'success');
        return true;
    } catch {
        showAlert(t('trafficCards.revokeFailed') || 'Failed to revoke reset card.', 'error');
        return false;
    }
}

async function regenerateCardKeyById(cardId: string): Promise<string | null> {
    const confirmed = await showConfirm(
        t('trafficCards.confirmRegenerateKey') || 'Regenerate this card CDKEY? Any previous unredeemed key for this card will immediately stop working.'
    );
    if (!confirmed) return null;
    try {
        const {response, data} = await postProto(
            `/api/traffic-quota/cards/${encodeURIComponent(cardId)}/regenerate-key`,
            null,
            null,
            TrafficResetCardActionResponse
        );
        if (exitProtectedRouteOnDenial(response)) return null;
        if (!response.ok || !data?.cdkey) {
            showAlert(await responseErrorMessage(response, 'trafficCards.regenerateKeyFailed'), 'error');
            return null;
        }
        statusGeneratedKeys.set(cardId, data.cdkey);
        showAlert(t('trafficCards.regenerateKeySuccess') || 'Generated a new CDKEY for this card.', 'success');
        return data.cdkey;
    } catch {
        showAlert(t('trafficCards.regenerateKeyFailed') || 'Failed to regenerate card CDKEY.', 'error');
        return null;
    }
}

async function assignCardById(cardId: string, username: string): Promise<boolean> {
    const trimmed = username.trim();
    if (!trimmed) {
        showAlert(t('trafficCards.assignUsernameRequired') || 'Please enter a username.', 'error');
        return false;
    }
    try {
        const {response, data} = await postProto(
            `/api/traffic-quota/cards/${encodeURIComponent(cardId)}/assign`,
            TrafficResetCardAssignRequest,
            {username: trimmed},
            TrafficResetCardActionResponse
        );
        if (exitProtectedRouteOnDenial(response)) return false;
        if (!response.ok || !data?.card) {
            showAlert(await responseErrorMessage(response, 'trafficCards.assignFailed'), 'error');
            return false;
        }
        statusGeneratedKeys.delete(cardId);
        showAlert(t('trafficCards.assignSuccess', {username: trimmed}) || `Reset card assigned to ${trimmed}.`, 'success');
        return true;
    } catch {
        showAlert(t('trafficCards.assignFailed') || 'Failed to assign reset card.', 'error');
        return false;
    }
}

function buildKeyRevealBox(cdkey: string): HTMLElement {
    const copyBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm'
    }, t('trafficCards.copyCode') || 'Copy CDKEY') as HTMLButtonElement;
    copyBtn.onclick = async () => {
        try {
            await writeClipboardText(cdkey);
            showAlert(t('trafficCards.copied') || 'Copied to clipboard.', 'success');
        } catch {
            showAlert(t('common.error') || 'Failed to copy.', 'error');
        }
    };
    return el('div', {class: 'traffic-key-reveal-box'},
        el('div', {class: 'analytics-kpi-label'}, t('trafficCards.newKeyLabel') || 'Active CDKEY (copy now, shown once)'),
        el('div', {class: 'traffic-key-secret-line'},
            el('code', {}, cdkey),
            copyBtn
        )
    );
}

function goBackOrRoute(fallbackNav: () => unknown): void {
    if (Number((window.history.state as Record<string, unknown> | null)?.renopHistoryDepth || 0) > 0) {
        navigateBack();
    } else {
        fallbackNav();
    }
}

async function promptQuickAssign(cardId: string, onDone: () => Promise<void>): Promise<void> {
    const datalist = el('datalist', {id: 'traffic-quick-assign-users'}) as HTMLDataListElement;
    const input = el('input', {
        type: 'text',
        class: 'cfg-input',
        list: 'traffic-quick-assign-users',
        placeholder: t('trafficCards.username') || 'Account username'
    }) as HTMLInputElement;
    const body = el('div', {class: 'cfg-fields'},
        createFieldRow(t('trafficCards.username') || 'Account username', t('trafficCards.assignHint') || 'Deliver this reset card directly to an account.', input),
        datalist
    );
    void ensureUserSuggestions(datalist);
    let assigned = false;
    await RenopDialog.show({
        title: t('trafficCards.assignBtn') || 'Assign to user',
        body,
        maxWidth: '460px',
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(null)
            },
            {
                text: t('trafficCards.assignBtn') || 'Assign to user',
                className: 'action-btn primary',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    const btn = event.currentTarget as HTMLButtonElement | null;
                    if (btn) btn.disabled = true;
                    const ok = await assignCardById(cardId, input.value);
                    if (btn) btn.disabled = false;
                    if (ok) {
                        assigned = true;
                        dialog.close(true);
                    }
                }
            }
        ]
    });
    if (assigned) {
        await onDone();
    }
}

function renderCardsKPIs(cards: TrafficResetCardData[]): void {
    const host = byId('traffic-cards-kpis');
    if (!host) return;
    const now = Date.now();
    let activeCount = 0;
    let unclaimedCount = 0;
    let usedOrExpiredCount = 0;
    for (const c of cards) {
        const bucket = classifyCardStatus(c, now);
        if (bucket === 'active') activeCount++;
        else if (bucket === 'unclaimed') unclaimedCount++;
        else usedOrExpiredCount++;
    }
    const items = [
        {label: t('trafficCards.kpiTotal') || 'Total Reset Cards', value: formatCompactCount(cards.length)},
        {label: t('trafficCards.statusActive') || 'Active (Assigned)', value: formatCompactCount(activeCount)},
        {label: t('trafficCards.statusUnclaimed') || 'Unclaimed (CDKEY / Pool)', value: formatCompactCount(unclaimedCount)},
        {label: t('trafficCards.kpiCompleted') || 'Used / Expired', value: formatCompactCount(usedOrExpiredCount)},
    ];
    host.replaceChildren(...items.map(item =>
        el('div', {class: 'analytics-kpi-card'},
            el('div', {class: 'analytics-kpi-head'}, el('span', {class: 'analytics-kpi-label'}, item.label)),
            el('div', {class: 'analytics-kpi-value'}, item.value)
        )
    ));
    animateSectionUpdate(host, '.analytics-kpi-card');
}

function renderManagementGrid(): void {
    const grid = byId('traffic-cards-grid');
    if (!grid) return;
    const now = Date.now();
    const q = cardSearch.trim().toLowerCase();
    const filtered = cachedCards.filter(card => {
        const bucket = classifyCardStatus(card, now);
        if (statusFilter !== 'all' && bucket !== statusFilter) return false;
        if (kindFilter !== 'all' && (card.kind || '') !== kindFilter) return false;
        if (q) {
            const hay = [
                card.id || '',
                card.kind || '',
                t(`trafficCards.kind.${card.kind || ''}`) || '',
                card.owner_username || '',
                card.used_by || ''
            ].join(' ').toLowerCase();
            if (!hay.includes(q)) return false;
        }
        return true;
    });

    if (!filtered.length) {
        grid.replaceChildren(el('div', {class: 'analytics-empty-box'}, t('trafficCards.empty') || 'No matching reset cards found.'));
        return;
    }

    grid.replaceChildren(...filtered.map(card => {
        const cardId = String(card.id || '');
        const bucket = classifyCardStatus(card, now);
        const benefits = describeCardBenefits(card);
        const generatedKey = statusGeneratedKeys.get(cardId);

        const btnInspect = el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm'
        }, t('trafficCards.viewStatus') || 'Status') as HTMLButtonElement;
        btnInspect.onclick = () => navigateToTrafficCardStatus(cardId);

        const actions: HTMLElement[] = [btnInspect];
        if (!card.used) {
            if (!card.owner_username) {
                const btnAssign = el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--soft pill-btn--sm'
                }, t('trafficCards.assignBtn') || 'Assign') as HTMLButtonElement;
                btnAssign.onclick = () => void promptQuickAssign(cardId, refreshManagementCards);
                actions.push(btnAssign);
            }
            const btnRegen = el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm'
            }, t('trafficCards.regenerateKeyBtn') || 'New KEY') as HTMLButtonElement;
            btnRegen.onclick = async () => {
                btnRegen.disabled = true;
                const cdkey = await regenerateCardKeyById(cardId);
                btnRegen.disabled = false;
                if (cdkey) await refreshManagementCards();
            };
            actions.push(btnRegen);
        }

        const btnRevoke = el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm'
        }, t('trafficCards.revokeBtn') || 'Revoke') as HTMLButtonElement;
        btnRevoke.onclick = async () => {
            btnRevoke.disabled = true;
            const revoked = await revokeCardById(cardId);
            btnRevoke.disabled = false;
            if (revoked) await refreshManagementCards();
        };
        actions.push(btnRevoke);

        return el('article', {class: 'traffic-card-item'},
            el('div', {class: 'traffic-card-item-head'},
                el('div', {},
                    el('div', {style: 'font-weight: 700; margin-bottom: 0.2rem;'}, t(`trafficCards.kind.${card.kind || ''}`) || card.kind || '-'),
                    el('div', {class: 'traffic-card-code'}, cardId)
                ),
                el('span', {class: `traffic-status-pill is-${bucket}`}, cardStatusLabel(bucket))
            ),
            el('div', {class: 'traffic-card-meta-grid'},
                el('div', {class: 'traffic-card-meta-row'},
                    el('span', {}, t('trafficCards.username') || 'Owner'),
                    el('strong', {}, card.owner_username || (t('trafficCards.statusUnclaimed') || 'Unclaimed'))
                ),
                el('div', {class: 'traffic-card-meta-row'},
                    el('span', {}, t('trafficCards.expires') || 'Expires'),
                    el('strong', {}, Number(card.expires_at) ? formatTimestamp(Number(card.expires_at)) : (t('trafficCards.permanent') || 'No expiration'))
                ),
                el('div', {class: 'traffic-card-meta-row'},
                    el('span', {}, t('trafficCards.keyPresenceLabel') || 'CDKEY'),
                    el('strong', {}, card.has_key ? (t('common.yes') || 'Yes') : (t('common.no') || 'No'))
                ),
                el('div', {class: 'traffic-card-meta-row'},
                    el('span', {}, t('trafficCards.mode') || 'Mode'),
                    el('strong', {}, card.automatic ? (t('trafficCards.modeShortHard') || 'Hard reset') : (t('trafficCards.modeShortBank') || 'Bank reset'))
                )
            ),
            benefits.length
                ? el('div', {class: 'analytics-tag-row'}, ...benefits.map(b => el('span', {class: 'analytics-tag'}, b)))
                : null,
            generatedKey ? buildKeyRevealBox(generatedKey) : null,
            el('div', {class: 'traffic-card-actions'}, ...actions)
        );
    }));
    animateSectionUpdate(grid, '.traffic-card-item');
}

async function refreshManagementCards(): Promise<void> {
    const grid = byId('traffic-cards-grid');
    if (grid && !grid.childElementCount) {
        grid.replaceChildren(createLoadingState(t('common.loading') || 'Loading...'));
    }
    const res = await fetchAllCards();
    if (!res.ok) {
        if (grid && res.error) grid.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, res.error));
        return;
    }
    renderCardsKPIs(res.cards);
    renderManagementGrid();
}

function bindManagementEvents(): void {
    if (managementBound) return;
    managementBound = true;

    const backBtn = byId('btn-traffic-cards-back');
    if (backBtn) {
        backBtn.onclick = () => goBackOrRoute(() => {
            navigateToDashboard();
        });
    }

    const refreshBtn = byId('btn-traffic-cards-refresh');
    if (refreshBtn) {
        refreshBtn.onclick = () => void refreshManagementCards();
    }

    const filterGroup = byId('traffic-cards-status-filter');
    if (filterGroup) {
        filterGroup.onclick = (event) => {
            const btn = (event.target as HTMLElement | null)?.closest<HTMLButtonElement>('[data-status]');
            const st = btn?.dataset.status as typeof statusFilter | undefined;
            if (!st) return;
            statusFilter = st;
            filterGroup.querySelectorAll<HTMLElement>('[data-status]').forEach(elBtn => {
                elBtn.classList.toggle('is-active', elBtn.dataset.status === st);
            });
            renderManagementGrid();
        };
    }

    const kindOptions = [
        {value: 'all', label: t('trafficCards.allKinds') || 'All card types'},
        ...CARD_KINDS.map(kind => ({value: kind, label: t(`trafficCards.kind.${kind}`) || kind})),
    ];
    kindFilterController = attachSelectHost(
        'traffic-cards-kind-filter-host',
        kindFilterController,
        kindOptions,
        kindFilter,
        val => {
            kindFilter = val || 'all';
            renderManagementGrid();
        }
    );

    const searchInput = byId('traffic-cards-search') as HTMLInputElement | null;
    if (searchInput) {
        searchInput.oninput = () => {
            cardSearch = searchInput.value;
            renderManagementGrid();
        };
    }
}

/** Load the redesigned Reset Card Management overview subpage. */
export async function loadTrafficCardsPage(): Promise<void> {
    bindSharedSubnavClicks();
    bindManagementEvents();
    await refreshManagementCards();
}

function buildCreateResetCardForm(): void {
    if (createFormBuilt) return;
    const container = byId('traffic-create-form-container');
    const resultPanel = byId('traffic-create-result-panel');
    if (!container || !resultPanel) return;
    createFormBuilt = true;

    let syncVisibility = (_animate = true): void => {};

    const kindSelect = makeCustomSelect(
        CARD_KINDS.map(k => ({value: k, label: t(`trafficCards.kind.${k}`) || k})),
        'daily',
        () => syncVisibility(true)
    );

    const deliverySelect = makeCustomSelect(
        [
            {value: 'cdkey', label: t('trafficCards.target.cdkey') || 'CDKEY'},
            {value: 'user', label: t('trafficCards.target.user') || 'Specified account'},
            {value: 'all', label: t('trafficCards.target.all') || 'All eligible accounts'},
        ],
        'cdkey',
        () => syncVisibility(true)
    );

    const modeSelect = makeCustomSelect(
        [
            {value: 'bank', label: t('trafficCards.mode.bank') || 'Bank reset: save for later'},
            {value: 'hard', label: t('trafficCards.mode.hard') || 'Hard reset: activate on receipt'},
        ],
        'bank'
    );

    const userDatalist = el('datalist', {id: 'traffic-create-users-datalist'}) as HTMLDataListElement;
    const usernameInput = el('input', {
        type: 'text',
        class: 'cfg-input',
        list: 'traffic-create-users-datalist',
        placeholder: t('trafficCards.username') || 'Account username'
    }) as HTMLInputElement;
    const expiresInput = el('input', {type: 'datetime-local', class: 'cfg-input'}) as HTMLInputElement;

    const numKeys = [
        'penalties',
        'hourly_bytes',
        'daily_bytes',
        'monthly_bytes',
        'extra_validity_seconds',
        'file_limit',
        'byte_limit',
        'publication_limit',
    ] as const;

    const numericInputs = Object.fromEntries(numKeys.map(key => [
        key,
        el('input', {
            type: 'number',
            min: key === 'penalties' ? '1' : '0',
            max: key === 'penalties' ? '3' : undefined,
            class: 'cfg-input',
            value: key === 'penalties' ? '1' : key === 'extra_validity_seconds' ? '86400' : '0'
        }) as HTMLInputElement
    ])) as Record<(typeof numKeys)[number], HTMLInputElement>;

    const usernameRow = createFieldRow(t('trafficCards.username') || 'Account username', '', usernameInput);
    const modeRow = createFieldRow(t('trafficCards.mode') || 'Activation mode', '', modeSelect);
    const penaltiesRow = createFieldRow(t('trafficCards.field.penalties') || 'Penalties (1-3)', '', numericInputs.penalties);
    const hourlyRow = createFieldRow(t('trafficCards.field.hourly_bytes') || 'Additional hourly bytes', '', numericInputs.hourly_bytes);
    const dailyRow = createFieldRow(t('trafficCards.field.daily_bytes') || 'Additional daily bytes', '', numericInputs.daily_bytes);
    const monthlyRow = createFieldRow(t('trafficCards.field.monthly_bytes') || 'Additional monthly bytes', '', numericInputs.monthly_bytes);
    const validityRow = createFieldRow(t('trafficCards.field.extra_validity_seconds') || 'Validity seconds', '', numericInputs.extra_validity_seconds);
    const fileLimitRow = createFieldRow(t('trafficCards.field.file_limit') || 'Additional files', '', numericInputs.file_limit);
    const byteLimitRow = createFieldRow(t('trafficCards.field.byte_limit') || 'Additional storage bytes', '', numericInputs.byte_limit);
    const pubLimitRow = createFieldRow(t('trafficCards.field.publication_limit') || 'Additional publications', '', numericInputs.publication_limit);

    type AnimatedGroup = HTMLElement & { _fieldsVisible?: boolean };
    const makeConditionalGroup = (...rows: HTMLElement[]): AnimatedGroup =>
        el('div', {class: 'traffic-conditional-group'}, ...rows) as AnimatedGroup;

    const usernameGroup = makeConditionalGroup(usernameRow);
    const modeGroup = makeConditionalGroup(modeRow);
    const penaltiesGroup = makeConditionalGroup(penaltiesRow);
    const trafficCreditGroup = makeConditionalGroup(hourlyRow, dailyRow, monthlyRow);
    const pubCreditGroup = makeConditionalGroup(fileLimitRow, byteLimitRow, pubLimitRow);
    const validityGroup = makeConditionalGroup(validityRow);

    const setGroupVisibility = (group: AnimatedGroup, show: boolean, animate: boolean): void => {
        if (!animate) {
            group.hidden = !show;
            group.style.display = show ? '' : 'none';
            group.inert = !show;
            group._fieldsVisible = show;
            group.classList.toggle('is-visible', show);
            return;
        }
        animateFieldsToggle(group, show);
    };

    syncVisibility = (animate = true) => {
        const target = deliverySelect.getValue();
        const k = kindSelect.getValue();
        const isTrafficCredit = k === 'traffic_credit';
        const isPubCredit = k === 'publication_credit';
        const hasValidity = isTrafficCredit || isPubCredit || k === 'publication_unlimited' || k === 'unlimited';

        setGroupVisibility(usernameGroup, target === 'user', animate);
        setGroupVisibility(modeGroup, target !== 'cdkey', animate);
        setGroupVisibility(penaltiesGroup, k === 'penalty', animate);
        setGroupVisibility(trafficCreditGroup, isTrafficCredit, animate);
        setGroupVisibility(pubCreditGroup, isPubCredit, animate);
        setGroupVisibility(validityGroup, hasValidity, animate);
    };

    syncVisibility(false);

    resultPanel.replaceChildren(
        el('div', {class: 'analytics-empty-hint'}, t('trafficCards.createResultEmpty') || 'Configure options on the left and submit to issue one or more reset cards.')
    );

    const submitBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--primary'
    }, t('trafficCards.create') || 'Create reset card') as HTMLButtonElement;

    submitBtn.onclick = async () => {
        const target = deliverySelect.getValue();
        if (target === 'all' && !(await showConfirm(t('trafficCards.confirmAll') || 'Send this card to all eligible accounts?'))) {
            return;
        }
        const expiresAt = expiresInput.value ? new Date(expiresInput.value).getTime() : 0;
        if (expiresInput.value && (!Number.isFinite(expiresAt) || expiresAt <= Date.now())) {
            showAlert(t('trafficCards.invalidExpiration') || 'Card expiration must be in the future.', 'error');
            return;
        }

        const payloadCard: Record<string, unknown> = {
            kind: kindSelect.getValue(),
            automatic: target !== 'cdkey' && modeSelect.getValue() === 'hard',
            expires_at: expiresAt,
            penalties: Number(numericInputs.penalties.value || 1),
            hourly_bytes: Number(numericInputs.hourly_bytes.value || 0),
            daily_bytes: Number(numericInputs.daily_bytes.value || 0),
            monthly_bytes: Number(numericInputs.monthly_bytes.value || 0),
            extra_validity_seconds: Number(numericInputs.extra_validity_seconds.value || 0),
            file_limit: Number(numericInputs.file_limit.value || 0),
            byte_limit: Number(numericInputs.byte_limit.value || 0),
            publication_limit: Number(numericInputs.publication_limit.value || 0),
        };

        submitBtn.disabled = true;
        try {
            const {response, data} = await postProto(
                '/api/traffic-quota/cards',
                TrafficResetCardRequest,
                {
                    card: payloadCard as TrafficResetCardData,
                    username: target === 'user' ? usernameInput.value.trim() : '',
                    all_users: target === 'all',
                    cdkey: target === 'cdkey',
                },
                TrafficResetCardList
            );
            if (exitProtectedRouteOnDenial(response)) return;
            if (!response.ok || !data) {
                showAlert(await responseErrorMessage(response, 'trafficCards.failed'), 'error');
                return;
            }

            const firstId = data.cards?.[0]?.id ? String(data.cards[0].id) : '';
            if (data.cdkey) {
                if (firstId) statusGeneratedKeys.set(firstId, data.cdkey);
                const btnStatus = el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--soft pill-btn--sm',
                    style: 'margin-top: 0.75rem;'
                }, t('trafficCards.inspectCreatedBtn') || 'Open Card Status');
                btnStatus.onclick = () => navigateToTrafficCardStatus(firstId);
                resultPanel.replaceChildren(
                    el('div', {class: 'traffic-key-reveal-box'},
                        el('strong', {}, t('trafficCards.createdTitle') || 'Reset card created'),
                        el('p', {class: 'hint-text', style: 'margin: 0.2rem 0;'}, t('trafficCards.createdHint') || 'Keep this CDKEY safe:'),
                        buildKeyRevealBox(data.cdkey),
                        firstId ? el('div', {class: 'analytics-item-sub', style: 'margin-top: 0.45rem;'}, `ID: ${firstId}`) : null,
                        firstId ? btnStatus : null
                    )
                );
                animateSectionUpdate(resultPanel);
            } else {
                const count = (data.cards || []).length;
                showAlert(t('trafficCards.sent', {count}) || `Sent to ${count} accounts.`, 'success');
                const btnStatus = el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--soft pill-btn--sm',
                    style: 'margin-top: 0.75rem;'
                }, t('trafficCards.viewStatus') || 'View Card Status');
                btnStatus.onclick = () => navigateToTrafficCardStatus(firstId);
                resultPanel.replaceChildren(
                    el('div', {class: 'analytics-kpi-card'},
                        el('strong', {}, t('trafficCards.sent', {count}) || `Sent to ${count} accounts.`),
                        firstId ? el('div', {class: 'analytics-item-sub'}, `ID: ${firstId}`) : null,
                        btnStatus
                    )
                );
                animateSectionUpdate(resultPanel);
            }
        } catch {
            showAlert(t('trafficCards.failed') || 'Failed to create reset card.', 'error');
        } finally {
            submitBtn.disabled = false;
        }
    };

    const backBtn = byId('btn-traffic-create-back');
    if (backBtn) {
        backBtn.onclick = () => goBackOrRoute(navigateToTrafficCards);
    }

    container.replaceChildren(
        userDatalist,
        createFieldRow(t('trafficCards.kind') || 'Reset type', '', kindSelect),
        createFieldRow(t('trafficCards.delivery') || 'Delivery target', '', deliverySelect),
        usernameGroup,
        modeGroup,
        createFieldRow(t('trafficCards.expires') || 'Card expiration', t('trafficCards.expiresOptionalHint') || 'Leave blank for no expiration.', expiresInput),
        penaltiesGroup,
        trafficCreditGroup,
        pubCreditGroup,
        validityGroup,
        el('div', {style: 'margin-top: 0.75rem;'}, submitBtn)
    );
    void ensureUserSuggestions(userDatalist);
}

/** Load the independent Create Reset Card subpage. */
export function loadTrafficCardCreatePage(): void {
    bindSharedSubnavClicks();
    buildCreateResetCardForm();
}

function renderStatusDetailAndOps(): void {
    const detailPanel = byId('traffic-status-detail-panel');
    const opsPanel = byId('traffic-status-ops-panel');
    const listPanel = byId('traffic-status-list-panel');
    const idInput = byId('traffic-status-card-id-input') as HTMLInputElement | null;

    const statusOptions = [
        {value: '', label: t('trafficCards.selectCardPlaceholder') || '-- Select a card --'},
        ...cachedCards.map(c => {
            const cid = String(c.id || '');
            const label = `${cid.slice(0, 10)} · ${t(`trafficCards.kind.${c.kind || ''}`) || c.kind || ''} · ${c.owner_username || cardStatusLabel(classifyCardStatus(c))}`;
            return {value: cid, label};
        }),
    ];
    const currentCardValue = cachedCards.some(c => c.id === selectedStatusCardId) ? selectedStatusCardId : '';
    statusCardSelectController = attachSelectHost(
        'traffic-status-card-select-host',
        statusCardSelectController,
        statusOptions,
        currentCardValue,
        nextId => {
            if (nextId !== selectedStatusCardId) {
                navigateToTrafficCardStatus(nextId);
            }
        }
    );
    if (idInput) {
        idInput.value = selectedStatusCardId;
    }

    const activeCard = cachedCards.find(c => String(c.id || '') === selectedStatusCardId) || null;

    if (detailPanel) {
        if (!selectedStatusCardId) {
            detailPanel.replaceChildren(
                el('div', {class: 'analytics-empty-hint'}, t('trafficCards.selectCardPrompt') || 'Choose a card from the list above or click any card below to inspect and manage it.')
            );
        } else if (!activeCard) {
            detailPanel.replaceChildren(
                el('div', {class: 'analytics-empty-box is-error'}, t('trafficCards.cardNotFound', {id: selectedStatusCardId}) || `Card not found: ${selectedStatusCardId}`)
            );
        } else {
            const bucket = classifyCardStatus(activeCard);
            const benefits = describeCardBenefits(activeCard);
            const cardId = String(activeCard.id || '');
            const generatedKey = statusGeneratedKeys.get(cardId);
            detailPanel.replaceChildren(
                el('div', {class: 'traffic-card-item'},
                    el('div', {class: 'traffic-card-item-head'},
                        el('div', {},
                            el('div', {style: 'font-weight: 700; font-size: 1.05rem;'}, t(`trafficCards.kind.${activeCard.kind || ''}`) || activeCard.kind || '-'),
                            el('div', {class: 'traffic-card-code'}, cardId)
                        ),
                        el('span', {class: `traffic-status-pill is-${bucket}`}, cardStatusLabel(bucket))
                    ),
                    el('div', {class: 'traffic-card-meta-grid'},
                        el('div', {class: 'traffic-card-meta-row'},
                            el('span', {}, t('trafficCards.username') || 'Owner'),
                            el('strong', {}, activeCard.owner_username || (t('trafficCards.statusUnclaimed') || 'Unclaimed'))
                        ),
                        el('div', {class: 'traffic-card-meta-row'},
                            el('span', {}, t('trafficCards.keyPresenceLabel') || 'CDKEY'),
                            el('strong', {}, activeCard.has_key ? (t('trafficCards.hasKeyYes') || 'Active KEY bound') : (t('trafficCards.hasKeyNo') || 'No KEY bound'))
                        ),
                        el('div', {class: 'traffic-card-meta-row'},
                            el('span', {}, t('trafficCards.createdAtLabel') || 'Created'),
                            el('strong', {}, Number(activeCard.created_at) ? formatTimestamp(Number(activeCard.created_at)) : '-')
                        ),
                        el('div', {class: 'traffic-card-meta-row'},
                            el('span', {}, t('trafficCards.expires') || 'Expires'),
                            el('strong', {}, Number(activeCard.expires_at) ? formatTimestamp(Number(activeCard.expires_at)) : (t('trafficCards.permanent') || 'No expiration'))
                        ),
                        el('div', {class: 'traffic-card-meta-row'},
                            el('span', {}, t('trafficCards.usedAtLabel') || 'Used at'),
                            el('strong', {}, Number(activeCard.used_at) ? formatTimestamp(Number(activeCard.used_at)) : '-')
                        ),
                        el('div', {class: 'traffic-card-meta-row'},
                            el('span', {}, t('trafficCards.usedByLabel') || 'Used by'),
                            el('strong', {}, activeCard.used_by || '-')
                        )
                    ),
                    benefits.length
                        ? el('div', {class: 'analytics-tag-row'}, ...benefits.map(b => el('span', {class: 'analytics-tag'}, b)))
                        : null,
                    generatedKey ? buildKeyRevealBox(generatedKey) : null
                )
            );
        }
        animateSectionUpdate(detailPanel);
    }

    if (opsPanel) {
        if (!activeCard) {
            opsPanel.replaceChildren(
                el('div', {class: 'analytics-empty-hint'}, t('trafficCards.operationsIdle') || 'Select a reset card to enable Assign User, Regenerate KEY, and Revoke actions.')
            );
        } else {
            const cardId = String(activeCard.id || '');
            const isAssignLocked = Boolean(activeCard.used || activeCard.owner_username);
            const assignInput = el('input', {
                type: 'search',
                class: 'cfg-input traffic-assign-input',
                id: 'traffic-status-assign-input',
                autocomplete: 'off',
                placeholder: t('trafficCards.username') || 'Account username',
                disabled: isAssignLocked,
                value: activeCard.owner_username || '',
            }) as HTMLInputElement;
            const assignBtn = el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--primary pill-btn--sm',
                id: 'btn-traffic-status-assign',
                disabled: isAssignLocked
            }, t('trafficCards.assignBtn') || 'Assign to user') as HTMLButtonElement;
            const chipsWrap = el('div', {class: 'traffic-assign-chips'});

            const renderUserChips = () => {
                if (isAssignLocked) {
                    chipsWrap.hidden = true;
                    chipsWrap.replaceChildren();
                    return;
                }
                const query = assignInput.value.trim().toLowerCase();
                const matches = knownUsernames
                    .filter(name => !query || name.toLowerCase().includes(query))
                    .slice(0, 10);
                if (!matches.length) {
                    chipsWrap.hidden = true;
                    chipsWrap.replaceChildren();
                    return;
                }
                chipsWrap.hidden = false;
                chipsWrap.replaceChildren(...matches.map(name => {
                    const chip = el('button', {
                        type: 'button',
                        class: `traffic-assign-chip${assignInput.value.trim() === name ? ' is-selected' : ''}`,
                    }, name) as HTMLButtonElement;
                    chip.onclick = () => {
                        assignInput.value = name;
                        renderUserChips();
                        assignInput.focus();
                    };
                    return chip;
                }));
            };

            assignInput.oninput = renderUserChips;
            assignBtn.onclick = async () => {
                assignBtn.disabled = true;
                const ok = await assignCardById(cardId, assignInput.value);
                assignBtn.disabled = false;
                if (ok) await refreshStatusCards();
            };

            const regenBtn = el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm',
                id: 'btn-traffic-status-regen',
                disabled: Boolean(activeCard.used)
            }, t('trafficCards.regenerateKeyBtn') || 'Regenerate KEY') as HTMLButtonElement;
            regenBtn.onclick = async () => {
                regenBtn.disabled = true;
                const cdkey = await regenerateCardKeyById(cardId);
                regenBtn.disabled = false;
                if (cdkey) await refreshStatusCards();
            };

            const revokeBtn = el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--danger pill-btn--sm',
                id: 'btn-traffic-status-revoke'
            }, t('trafficCards.revokeBtn') || 'Revoke Reset Card') as HTMLButtonElement;
            revokeBtn.onclick = async () => {
                revokeBtn.disabled = true;
                const revoked = await revokeCardById(cardId);
                revokeBtn.disabled = false;
                if (revoked) {
                    selectedStatusCardId = '';
                    navigateToTrafficCardStatus('');
                }
            };

            const assignStatusBadge = activeCard.owner_username
                ? el('span', {class: 'traffic-status-pill is-active'}, activeCard.owner_username)
                : el('span', {class: 'traffic-status-pill is-assigned'}, t('trafficCards.statusUnclaimed') || 'Unclaimed');

            opsPanel.replaceChildren(
                el('div', {class: 'traffic-ops-stack'},
                    el('div', {class: 'traffic-op-card traffic-op-card--assign'},
                        el('div', {class: 'traffic-op-header'},
                            el('strong', {}, t('trafficCards.assignSectionTitle') || 'Assign to Specified User'),
                            assignStatusBadge
                        ),
                        el('p', {class: 'traffic-op-desc'},
                            activeCard.owner_username
                                ? (t('trafficCards.alreadyAssignedHint', {username: activeCard.owner_username}) || `Already owned by ${activeCard.owner_username}. Regenerate KEY first if you want to unbind ownership.`)
                                : (t('trafficCards.assignHint') || 'Deliver this reset card directly to an account.')
                        ),
                        el('div', {class: 'traffic-assign-box'},
                            el('div', {class: 'traffic-assign-row'},
                                assignInput,
                                assignBtn
                            ),
                            chipsWrap
                        )
                    ),
                    el('div', {class: 'traffic-op-card'},
                        el('div', {class: 'traffic-op-header'},
                            el('strong', {}, t('trafficCards.regenerateSectionTitle') || 'Regenerate CDKEY')
                        ),
                        el('p', {class: 'traffic-op-desc'},
                            t('trafficCards.regenerateHint') || 'Generates a fresh 48-character CDKEY, invalidating any old key or unclaimed assignment.'
                        ),
                        el('div', {class: 'traffic-op-actions'}, regenBtn)
                    ),
                    el('div', {class: 'traffic-op-card traffic-op-card--danger'},
                        el('div', {class: 'traffic-op-header'},
                            el('strong', {}, t('trafficCards.revokeSectionTitle') || 'Revoke Reset Card')
                        ),
                        el('p', {class: 'traffic-op-desc'},
                            t('trafficCards.revokeHint') || 'Permanently revokes and removes this reset card record.'
                        ),
                        el('div', {class: 'traffic-op-actions'}, revokeBtn)
                    )
                )
            );
            if (!isAssignLocked) {
                void ensureUserSuggestions(null).then(renderUserChips);
            } else {
                renderUserChips();
            }
        }
        animateSectionUpdate(opsPanel, '.traffic-op-card');
    }

    if (listPanel) {
        if (!cachedCards.length) {
            listPanel.replaceChildren();
        } else {
            listPanel.replaceChildren(
                el('h4', {style: 'margin-bottom: 0.65rem;'}, t('trafficCards.allCards') || 'All cards'),
                el('div', {class: 'analytics-breakdown-list'},
                    ...cachedCards.slice(0, 20).map(card => {
                        const cid = String(card.id || '');
                        const bucket = classifyCardStatus(card);
                        const rowBtn = el('button', {
                                type: 'button',
                                class: `analytics-breakdown-row${cid === selectedStatusCardId ? ' is-selected' : ''}`
                            },
                            el('div', {class: 'analytics-breakdown-head'},
                                el('strong', {}, `${t(`trafficCards.kind.${card.kind || ''}`) || card.kind || '-'} (${cid.slice(0, 8)})`),
                                el('span', {class: `traffic-status-pill is-${bucket}`}, cardStatusLabel(bucket))
                            ),
                            el('div', {class: 'analytics-item-sub'}, card.owner_username || (t('trafficCards.statusUnclaimed') || 'Unclaimed'))
                        ) as HTMLButtonElement;
                        rowBtn.onclick = () => navigateToTrafficCardStatus(cid);
                        return rowBtn;
                    })
                )
            );
            animateSectionUpdate(listPanel, '.analytics-breakdown-row');
        }
    }
}

async function refreshStatusCards(): Promise<void> {
    const detailPanel = byId('traffic-status-detail-panel');
    if (detailPanel && !detailPanel.childElementCount) {
        detailPanel.replaceChildren(createLoadingState(t('common.loading') || 'Loading...'));
    }
    const res = await fetchAllCards();
    if (!res.ok) {
        if (detailPanel && res.error) detailPanel.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, res.error));
        return;
    }
    renderStatusDetailAndOps();
}

function bindStatusEvents(): void {
    if (statusBound) return;
    statusBound = true;

    const backBtn = byId('btn-traffic-status-back');
    if (backBtn) {
        backBtn.onclick = () => goBackOrRoute(navigateToTrafficCards);
    }

    const refreshBtn = byId('btn-traffic-status-refresh');
    if (refreshBtn) {
        refreshBtn.onclick = () => void refreshStatusCards();
    }

    const lookupBtn = byId('btn-traffic-status-lookup');
    const idInput = byId('traffic-status-card-id-input') as HTMLInputElement | null;
    if (lookupBtn && idInput) {
        lookupBtn.onclick = () => navigateToTrafficCardStatus(idInput.value.trim());
        idInput.onkeydown = (e) => {
            if (e.key === 'Enter') {
                e.preventDefault();
                navigateToTrafficCardStatus(idInput.value.trim());
            }
        };
    }
}

/** Load the independent Reset Card Status subpage. */
export async function loadTrafficCardStatusPage(cardId: string = selectedStatusCardId): Promise<void> {
    selectedStatusCardId = cardId;
    bindSharedSubnavClicks();
    bindStatusEvents();
    await refreshStatusCards();
}

function renderTrafficLogsTable(): void {
    const wrap = byId('traffic-logs-table-wrap');
    const countEl = byId('traffic-logs-count');
    const moreBtn = byId('btn-traffic-logs-more') as HTMLButtonElement | null;
    if (!wrap) return;

    const q = logsFilterText.trim().toLowerCase();
    const visible = q
        ? loadedLogs.filter(entry =>
            [entry.username, entry.ip, entry.repository, entry.file, entry.path]
                .filter(Boolean)
                .join(' ')
                .toLowerCase()
                .includes(q)
        )
        : loadedLogs;

    if (countEl) {
        countEl.textContent = t('trafficLogs.loadedCount', {count: visible.length}) || `Showing ${visible.length} entries`;
    }
    if (moreBtn) {
        moreBtn.style.display = logsNextCursor ? '' : 'none';
        moreBtn.disabled = false;
    }

    if (!visible.length) {
        wrap.replaceChildren(el('div', {class: 'analytics-empty-box'}, t('trafficLogs.empty') || 'No traffic deductions recorded.'));
        return;
    }

    wrap.replaceChildren(
        el('table', {class: 'analytics-table'},
            el('thead', {},
                el('tr', {},
                    el('th', {}, t('trafficLogs.created_at') || 'Time'),
                    el('th', {}, t('trafficLogs.username') || 'Account'),
                    el('th', {}, t('trafficLogs.ip') || 'IP address'),
                    el('th', {}, t('trafficLogs.repository') || 'Repository'),
                    el('th', {}, t('trafficLogs.file') || 'File'),
                    el('th', {class: 'is-num'}, t('trafficLogs.deducted_bytes') || 'Deducted'),
                    el('th', {class: 'is-num'}, t('trafficLogs.threads') || 'Threads'),
                    el('th', {}, t('trafficLogs.resumed') || 'Resumed')
                )
            ),
            el('tbody', {},
                ...visible.map(entry =>
                    el('tr', {},
                        el('td', {}, Number(entry.created_at) ? formatTimestamp(Number(entry.created_at)) : '-'),
                        el('td', {}, el('strong', {}, entry.username || '-')),
                        el('td', {}, el('code', {}, entry.ip || '-')),
                        el('td', {}, entry.repository || '-'),
                        el('td', {},
                            el('div', {class: 'analytics-item-main'},
                                el('span', {}, entry.file || '-'),
                                entry.path ? el('span', {class: 'analytics-item-sub'}, entry.path) : null
                            )
                        ),
                        el('td', {class: 'is-num'}, formatBytes(Number(entry.deducted_bytes || 0))),
                        el('td', {class: 'is-num'}, String(entry.threads ?? '0')),
                        el('td', {}, entry.resumed ? (t('common.yes') || 'Yes') : (t('common.no') || 'No'))
                    )
                )
            )
        )
    );
}

async function fetchTrafficLogsPage(reset: boolean): Promise<void> {
    const wrap = byId('traffic-logs-table-wrap');
    const moreBtn = byId('btn-traffic-logs-more') as HTMLButtonElement | null;
    if (reset) {
        loadedLogs = [];
        logsNextCursor = '';
        if (wrap) wrap.replaceChildren(createLoadingState(t('common.loading') || 'Loading...'));
    }
    if (moreBtn) moreBtn.disabled = true;

    try {
        const suffix = logsNextCursor ? `?cursor=${encodeURIComponent(logsNextCursor)}` : '';
        const {response, data} = await fetchProto(`/api/traffic-quota/logs${suffix}`, TrafficLogList);
        if (exitProtectedRouteOnDenial(response)) return;
        if (!response.ok || !data) {
            const msg = await responseErrorMessage(response, 'trafficLogs.loadFailed');
            if (reset && wrap) wrap.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, msg));
            else showAlert(msg, 'error');
            return;
        }
        loadedLogs = loadedLogs.concat(data.logs || []);
        logsNextCursor = data.next_cursor || '';
        renderTrafficLogsTable();
    } catch {
        const msg = t('trafficLogs.loadFailed') || 'Failed to load traffic deduction logs.';
        if (reset && wrap) wrap.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, msg));
        else showAlert(msg, 'error');
    } finally {
        if (moreBtn) moreBtn.disabled = false;
    }
}

function bindLogsEvents(): void {
    if (logsBound) return;
    logsBound = true;

    const backBtn = byId('btn-traffic-logs-back');
    if (backBtn) {
        backBtn.onclick = () => goBackOrRoute(() => {
            navigateToDashboard();
        });
    }

    const refreshBtn = byId('btn-traffic-logs-refresh');
    if (refreshBtn) {
        refreshBtn.onclick = () => void fetchTrafficLogsPage(true);
    }

    const moreBtn = byId('btn-traffic-logs-more');
    if (moreBtn) {
        moreBtn.onclick = () => void fetchTrafficLogsPage(false);
    }

    const searchInput = byId('traffic-logs-search') as HTMLInputElement | null;
    if (searchInput) {
        searchInput.oninput = () => {
            logsFilterText = searchInput.value;
            renderTrafficLogsTable();
        };
    }
}

/** Load the independent Traffic Deduction Logs subpage. */
export async function loadTrafficLogsPage(): Promise<void> {
    bindSharedSubnavClicks();
    bindLogsEvents();
    await fetchTrafficLogsPage(true);
}
