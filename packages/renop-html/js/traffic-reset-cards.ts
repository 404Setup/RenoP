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
import {makeCustomSelect} from '@renop/ui/custom-select';
import type {TrafficToolsUI} from './traffic-tools.js';

const kinds = ['penalty', 'hourly', 'daily', 'monthly', 'complete', 'traffic_credit', 'publication_reset', 'publication_credit', 'publication_unlimited', 'unlimited'] as const;

interface DraftResetCard {
    kind: string;
    automatic: boolean;
    expires_at: number;
    penalties: number;
    extra_validity_seconds: number;
    hourly_bytes?: number;
    daily_bytes?: number;
    monthly_bytes?: number;
    file_limit?: number;
    byte_limit?: number;
    publication_limit?: number;

    [key: string]: string | number | boolean | undefined;
}

export async function openResetCards(ui: TrafficToolsUI, onChanged: () => void = () => {
}): Promise<void> {
    const {
        RenopDialog, createFieldRow, runUIAction, showAlert, showConfirm,
        t, caughtErrorMessage, formatTimestamp, listResetCards, useResetCard, claimCard
    } = ui;
    const content = el('div', {class: 'cfg-fields'});
    const code = el('input', {
        type: 'text',
        class: 'cfg-input',
        maxlength: '48',
        autocomplete: 'off',
        placeholder: t('trafficCards.code') || 'CDKEY'
    }) as HTMLInputElement;

    const list = el('div', {class: 'cfg-fields', style: {marginTop: '1rem'}});

    const refresh = async (): Promise<void> => {
        const data = await listResetCards();
        if (!data) throw new Error(t('trafficCards.failed'));

        const now = Date.now();
        const cards = data.cards || [];
        if (!cards.length) {
            list.replaceChildren(el('p', {class: 'hint-text'}, t('trafficCards.empty')));
            return;
        }

        list.replaceChildren(...cards.map(card => {
            const isUsed = Boolean(card.used);
            const isExpired = Number(card.expires_at) > 0 && now >= Number(card.expires_at);

            let actionElement: HTMLElement;
            if (isUsed) {
                actionElement = el('span', {class: 'cfg-badge'}, t('trafficCards.statusUsed') || '已使用');
            } else if (isExpired) {
                actionElement = el('span', {class: 'cfg-badge cfg-badge--warning'}, t('trafficCards.statusExpired') || '已过期');
            } else {
                const use = el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--primary pill-btn--sm'
                }, t('trafficCards.use')) as HTMLButtonElement;
                use.addEventListener('click', () => {
                    void runUIAction(use, async () => {
                        if (!await showConfirm(t('trafficCards.confirmUse'))) return;
                        await useResetCard(card.id || '');
                        await refresh();
                        onChanged();
                    }, {errorKey: 'trafficCards.failed'});
                });
                actionElement = use;
            }

            const expTime = Number(card.expires_at) ? formatTimestamp(Number(card.expires_at)) : t('trafficCards.permanent');
            return createFieldRow(t(`trafficCards.kind.${card.kind || ''}`), expTime, actionElement);
        }));
    };

    const claim = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--primary'
    }, t('trafficCards.claim')) as HTMLButtonElement;
    claim.addEventListener('click', () => {
        void runUIAction(claim, async () => {
            const rawCode = code.value.trim();
            if (!rawCode) return;
            const preview = await claimCard(rawCode, false);
            const card = preview.cards?.[0];
            if (!card || !await showConfirm(t('trafficCards.confirmClaim', {kind: t(`trafficCards.kind.${card.kind || ''}`)}))) return;
            await claimCard(rawCode, true);
            code.value = '';
            await refresh();
            onChanged();
            showAlert(t('trafficCards.claimSuccess') || '兑换成功', 'success');
        }, {errorKey: 'trafficCards.failed'});
    });

    const claimRow = el('div', {style: {display: 'flex', gap: '0.75rem', alignItems: 'center'}},
        code,
        claim
    );

    content.append(createFieldRow(t('trafficCards.code'), '', claimRow), list);
    try {
        await refresh();
    } catch (err) {
        const error = err as Error;
        showAlert(caughtErrorMessage(error, 'trafficCards.failed'), 'error');
        return;
    }
    await RenopDialog.show({title: t('trafficCards.title'), body: content, maxWidth: '760px'});
}

export async function openCreateResetCards(ui: TrafficToolsUI): Promise<void> {
    const {
        RenopDialog,
        createFieldRow,
        runUIAction,
        showConfirm,
        showAlert,
        t,
        caughtErrorMessage,
        writeClipboardText,
        createResetCards
    } = ui;
    const card: DraftResetCard = {
        kind: 'monthly',
        automatic: false,
        expires_at: 0,
        penalties: 1,
        extra_validity_seconds: 0
    };
    let target = 'cdkey';
    const body = el('div', {class: 'cfg-fields'});

    const username = el('input', {
        type: 'text',
        class: 'cfg-input',
        autocomplete: 'off',
        placeholder: 'username'
    }) as HTMLInputElement;
    const expires = el('input', {type: 'datetime-local', class: 'cfg-input'}) as HTMLInputElement;

    const numericInputs: Record<string, HTMLInputElement> = {};
    const numericKeys = [
        'penalties', 'hourly_bytes', 'daily_bytes', 'monthly_bytes',
        'extra_validity_seconds', 'file_limit', 'byte_limit', 'publication_limit'
    ] as const;

    for (const key of numericKeys) {
        const input = el('input', {
            type: 'number',
            class: 'cfg-input',
            min: '0',
            max: String(Number.MAX_SAFE_INTEGER),
            step: '1',
            value: String(card[key] || 0)
        }) as HTMLInputElement;
        input.addEventListener('input', () => {
            card[key] = Number(input.value);
        });
        numericInputs[key] = input;
    }

    const usernameRow = createFieldRow(t('trafficCards.username'), '', username);
    const penaltiesRow = createFieldRow(t('trafficCards.field.penalties'), '', numericInputs.penalties);
    const hourlyRow = createFieldRow(t('trafficCards.field.hourly_bytes'), '', numericInputs.hourly_bytes);
    const dailyRow = createFieldRow(t('trafficCards.field.daily_bytes'), '', numericInputs.daily_bytes);
    const monthlyRow = createFieldRow(t('trafficCards.field.monthly_bytes'), '', numericInputs.monthly_bytes);
    const validityRow = createFieldRow(t('trafficCards.field.extra_validity_seconds'), '', numericInputs.extra_validity_seconds);
    const fileLimitRow = createFieldRow(t('trafficCards.field.file_limit'), '', numericInputs.file_limit);
    const byteLimitRow = createFieldRow(t('trafficCards.field.byte_limit'), '', numericInputs.byte_limit);
    const pubLimitRow = createFieldRow(t('trafficCards.field.publication_limit'), '', numericInputs.publication_limit);

    function updateVisibility() {
        usernameRow.style.display = target === 'user' ? '' : 'none';

        const k = card.kind;
        penaltiesRow.style.display = k === 'penalty' ? '' : 'none';

        const isTrafficCredit = k === 'traffic_credit';
        hourlyRow.style.display = isTrafficCredit ? '' : 'none';
        dailyRow.style.display = isTrafficCredit ? '' : 'none';
        monthlyRow.style.display = isTrafficCredit ? '' : 'none';

        const isPubCredit = k === 'publication_credit';
        fileLimitRow.style.display = isPubCredit ? '' : 'none';
        byteLimitRow.style.display = isPubCredit ? '' : 'none';
        pubLimitRow.style.display = isPubCredit ? '' : 'none';

        const hasValidity = isTrafficCredit || isPubCredit || k === 'publication_unlimited' || k === 'unlimited';
        validityRow.style.display = hasValidity ? '' : 'none';
    }

    const kind = makeCustomSelect(kinds.map(value => ({
        value,
        label: t(`trafficCards.kind.${value}`)
    })), card.kind, value => {
        card.kind = value;
        updateVisibility();
    });

    const delivery = makeCustomSelect(['cdkey', 'user', 'all'].map(value => ({
        value,
        label: t(`trafficCards.target.${value}`)
    })), target, value => {
        target = value;
        updateVisibility();
    });

    const mode = makeCustomSelect(['bank', 'hard'].map(value => ({
        value,
        label: t(`trafficCards.mode.${value}`)
    })), 'bank', value => {
        card.automatic = value === 'hard';
    });

    const expiresRow = createFieldRow(t('trafficCards.expires'), t('trafficCards.permanent'), expires);

    body.append(
        createFieldRow(t('trafficCards.kind'), '', kind),
        createFieldRow(t('trafficCards.delivery'), '', delivery),
        usernameRow,
        createFieldRow(t('trafficCards.mode'), '', mode),
        expiresRow,
        penaltiesRow,
        hourlyRow,
        dailyRow,
        monthlyRow,
        fileLimitRow,
        byteLimitRow,
        pubLimitRow,
        validityRow
    );

    updateVisibility();

    const submit = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--primary',
        style: {marginTop: '1rem'}
    }, t('trafficCards.create')) as HTMLButtonElement;
    submit.addEventListener('click', () => {
        void runUIAction(submit, async () => {
            card.expires_at = expires.value ? new Date(expires.value).getTime() : 0;
            for (const value of Object.values(card)) {
                if (typeof value === 'number' && (!Number.isSafeInteger(value) || value < 0)) throw new Error(t('trafficCards.failed'));
            }
            if (target === 'all' && !await showConfirm(t('trafficCards.confirmAll'))) return;
            const result = await createResetCards({
                card: card as any,
                cdkey: target === 'cdkey',
                all_users: target === 'all',
                username: target === 'user' ? username.value.trim() : ''
            });

            const createDialog = document.getElementById('traffic-card-create-dialog') as any;
            if (createDialog?.close) createDialog.close();

            if (result.cdkey) {
                const resBody = el('div', {class: 'traffic-card-result-box'});
                const codeBox = el('div', {class: 'traffic-card-code-display'});
                const cdkeyCode = el('code', {}, result.cdkey);
                const copyBtn = el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--primary pill-btn--sm'
                }, t('trafficCards.copyCode') || '复制 CDKEY') as HTMLButtonElement;

                copyBtn.addEventListener('click', async () => {
                    await writeClipboardText(result.cdkey || '');
                    showAlert(t('trafficCards.copied') || '已复制到剪贴板', 'success');
                });

                codeBox.append(cdkeyCode, copyBtn);
                resBody.append(
                    el('p', {class: 'hint-text'}, t('trafficCards.createdHint') || '请妥善保管以下 CDKEY，兑换后立即生效或存入账户：'),
                    codeBox
                );

                await RenopDialog.show({
                    id: 'traffic-card-result-dialog',
                    title: t('trafficCards.createdTitle') || '重置卡创建成功',
                    body: resBody,
                    maxWidth: '600px'
                });
            } else {
                showAlert(t('trafficCards.sent', {count: result.cards?.length || 0}), 'success');
            }
        }, {errorKey: 'trafficCards.failed'});
    });

    body.append(submit);
    await RenopDialog.show({
        id: 'traffic-card-create-dialog',
        title: t('trafficCards.create'),
        body,
        maxWidth: '760px'
    });
}

export async function openAdminResetCards(ui: TrafficToolsUI): Promise<void> {
    const {
        fetchProto,
        RenopDialog,
        runUIAction,
        showAlert,
        t,
        formatTimestamp,
        localizedResponseError,
        caughtErrorMessage,
        writeClipboardText,
        listResetCards
    } = ui;
    const body = el('div', {class: 'cfg-fields'});
    const filterContainer = el('div', {class: 'traffic-admin-filters'});
    const list = el('div', {class: 'traffic-admin-cards-list'});

    type AdminCardFilter = 'all' | 'active' | 'unclaimed' | 'used' | 'expired';
    let currentFilter: AdminCardFilter = 'all';
    let allCards: any[] = [];

    const renderFilteredCards = () => {
        const now = Date.now();
        const filtered = allCards.filter(card => {
            const isUsed = Boolean(card.used);
            const isExpired = Number(card.expires_at) > 0 && now >= Number(card.expires_at);
            const isUnclaimed = !card.claimed;
            const isActive = !isUsed && !isExpired && card.claimed;

            if (currentFilter === 'active') return isActive;
            if (currentFilter === 'unclaimed') return isUnclaimed;
            if (currentFilter === 'used') return isUsed;
            if (currentFilter === 'expired') return isExpired;
            return true;
        });

        if (!filtered.length) {
            list.replaceChildren(el('p', {class: 'hint-text'}, t('trafficCards.empty')));
            return;
        }

        list.replaceChildren(...filtered.map(card => {
            const isUsed = Boolean(card.used);
            const isExpired = Number(card.expires_at) > 0 && now >= Number(card.expires_at);
            const isUnclaimed = !card.claimed;

            let badgeClass = 'cfg-badge';
            let badgeText = t('trafficCards.statusActive') || '可使用';

            if (isUsed) {
                badgeClass = 'cfg-badge';
                badgeText = t('trafficCards.statusUsed') || '已使用';
            } else if (isExpired) {
                badgeClass = 'cfg-badge cfg-badge--warning';
                badgeText = t('trafficCards.statusExpired') || '已过期';
            } else if (isUnclaimed) {
                badgeClass = 'cfg-badge';
                badgeText = t('trafficCards.statusUnclaimed') || '未兑换';
            } else {
                badgeClass = 'cfg-badge cfg-badge--success';
                badgeText = t('trafficCards.statusActive') || '可使用';
            }

            const item = el('div', {class: 'traffic-admin-card-item'},
                el('div', {class: 'traffic-admin-card-info'},
                    el('div', {class: 'traffic-admin-card-header'},
                        el('strong', {}, t(`trafficCards.kind.${card.kind || ''}`)),
                        el('span', {class: badgeClass}, badgeText)
                    ),
                    el('div', {class: 'traffic-admin-card-meta'},
                        el('span', {}, (t('trafficCards.username') || '用户') + ': ' + (card.owner_username || t('trafficCards.statusUnclaimed') || '未兑换')),
                        el('span', {}, (t('trafficCards.expires') || '到期') + ': ' + (Number(card.expires_at) ? formatTimestamp(Number(card.expires_at)) : t('trafficCards.permanent'))),
                        card.used_at ? el('span', {}, (t('trafficCards.statusUsed') || '使用时间') + ': ' + formatTimestamp(Number(card.used_at))) : null
                    )
                )
            );
            return item;
        }));
    };

    const filterOptions: Array<{ id: AdminCardFilter, label: string }> = [
        {id: 'all', label: t('trafficCards.allCards') || '全部'},
        {id: 'active', label: t('trafficCards.statusActive') || '可使用'},
        {id: 'unclaimed', label: t('trafficCards.statusUnclaimed') || '未兑换'},
        {id: 'used', label: t('trafficCards.statusUsed') || '已使用'},
        {id: 'expired', label: t('trafficCards.statusExpired') || '已过期'}
    ];

    for (const opt of filterOptions) {
        const btn = el('button', {
            type: 'button',
            class: `traffic-admin-filter-btn ${currentFilter === opt.id ? 'is-active' : ''}`
        }, opt.label) as HTMLButtonElement;

        btn.addEventListener('click', () => {
            currentFilter = opt.id;
            filterContainer.querySelectorAll('.traffic-admin-filter-btn').forEach(b => b.classList.remove('is-active'));
            btn.classList.add('is-active');
            renderFilteredCards();
        });
        filterContainer.append(btn);
    }

    const refreshBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm'
    }, t('common.refresh') || '刷新') as HTMLButtonElement;
    refreshBtn.addEventListener('click', () => {
        void runUIAction(refreshBtn, async () => {
            const data = await listResetCards(true);
            allCards = data.cards || [];
            renderFilteredCards();
        }, {errorKey: 'trafficCards.failed'});
    });

    const topBar = el('div', {
            style: {
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                marginBottom: '0.75rem',
                flexWrap: 'wrap',
                gap: '0.5rem'
            }
        },
        filterContainer,
        refreshBtn
    );

    body.append(topBar, list);

    try {
        const data = await listResetCards(true);
        allCards = data.cards || [];
        renderFilteredCards();
    } catch (err) {
        showAlert(caughtErrorMessage(err as Error, 'trafficCards.failed'), 'error');
        return;
    }

    await RenopDialog.show({title: t('trafficCards.viewStatus') || '重置卡状态', body, maxWidth: '850px'});
}
