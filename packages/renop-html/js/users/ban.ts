/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from '../i18n.js';
import {showAlert} from '../alert.js';
import {getSharedSDK} from '../sdk-client.ts';
import {type AccountBanStatusData} from '@renop/proto';
import {caughtErrorMessage} from '../response-errors.js';
import {createIcon, DialogButtonConfig, RenopDialog, runButtonAction} from '../components.js';
import {el} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {morphElementHeight} from '@renop/ui/height-anim';
import {accountBanReasonLabel, BAN_REASON_CODES} from './ban-reasons.js';
import {formatTimestamp} from '../time.js';

const maxBanReasonLength = 512;

function localDateTimeValue(timestamp: number | string | null | undefined): string {
    const date = new Date(Number(timestamp));
    if (!Number.isFinite(date.getTime())) return '';
    return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
}

export interface UserAccountForBan {
    name?: string;
}

/**
 * Open the administrator suspension editor for one account.
 * @param account - Account list record.
 * @param refresh - Users-list refresh callback.
 */
export async function openUserBanDialog(account: UserAccountForBan, refresh?: (() => void | Promise<void>) | null): Promise<void> {
    const accountName = account.name || '';
    if (!accountName) return;
    let status: AccountBanStatusData;
    try {
        status = await getSharedSDK().users.getAccountBanStatus(accountName);
    } catch (err) {
        showAlert(caughtErrorMessage(err, 'users.banFailed'), 'error');
        return;
    }
    if (!status.ban && status.protected_role) {
        showAlert(t('users.banProtected'), 'error');
        return;
    }
    const currentBan = status.ban;
    let reasonCode = currentBan?.reason_code && (BAN_REASON_CODES as readonly string[]).includes(currentBan.reason_code)
        ? currentBan.reason_code
        : 'other';
    const banIP = el('input', {id: 'user-ban-ip', type: 'checkbox', checked: Number(status.ip_count || 0) > 0}) as HTMLInputElement;
    const reason = el('input', {
        id: 'user-ban-reason', type: 'text', maxlength: maxBanReasonLength,
        value: reasonCode === 'other' ? currentBan?.reason || '' : '', class: 'user-ban-input', autocomplete: 'off',
        placeholder: t('users.banReasonPlaceholder'),
    }) as HTMLInputElement;
    const reasonField = el('label', {class: 'user-ban-field', htmlFor: reason.id},
        el('span', {}, t('users.banReasonOther')), reason);
    const animateModalHeight = (mutate: () => void) => {
        const modalContent = document.getElementById('user-ban-modal')?.querySelector?.('.modal-content')
            || document.querySelector?.('#user-ban-modal .modal-content')
            || document.getElementById('user-ban-modal');
        if (modalContent) {
            void morphElementHeight(modalContent as HTMLElement, mutate, {duration: 240});
        } else {
            mutate();
        }
    };

    const syncReason = () => {
        reasonField.hidden = reasonCode !== 'other';
        reason.disabled = reasonCode !== 'other';
        reason.required = reasonCode === 'other';
    };
    const preset = makeCustomSelect([
        ...BAN_REASON_CODES.map(value => ({value, label: t(`users.banReason.${value}`)})),
        {value: 'other', label: t('users.banReasonOther')},
    ], reasonCode, (value: string) => {
        reasonCode = value;
        animateModalHeight(() => syncReason());
    });
    preset.querySelector('button')?.setAttribute('aria-label', t('users.banReasonLabel'));
    syncReason();
    const permanent = el('input', {
        id: 'user-ban-permanent', type: 'checkbox', checked: !currentBan?.expires_at,
    }) as HTMLInputElement;
    const minimumExpiry = Date.now() + 60000;
    const expiresAt = el('input', {
        id: 'user-ban-expires-at', type: 'datetime-local', class: 'user-ban-input',
        min: localDateTimeValue(minimumExpiry),
        value: localDateTimeValue(currentBan?.expires_at || Date.now() + 24 * 60 * 60 * 1000),
    }) as HTMLInputElement;
    const expiryGroup = el('label', {class: 'user-ban-field', htmlFor: expiresAt.id},
        el('span', {}, t('users.banUntilLabel')), expiresAt);
    const syncExpiry = () => {
        expiryGroup.hidden = permanent.checked;
        expiresAt.disabled = permanent.checked;
    };
    permanent.addEventListener('change', () => animateModalHeight(() => syncExpiry()));
    syncExpiry();

    const body = el('div', {class: 'user-ban-body'},
        ...(currentBan ? [el('div', {class: 'user-ban-current'},
            createIcon('warning', {width: 18, height: 18}),
            el('div', {},
                el('strong', {}, t(currentBan.expires_at
                    ? 'users.banCurrentUntil'
                    : 'users.banCurrentPermanent', {
                    date: formatTimestamp(currentBan.expires_at, {fallback: t('common.unknown')})
                })),
                el('p', {}, t('users.banCurrentReason', {reason: accountBanReasonLabel(currentBan)}))
            ))] : []),
        el('div', {class: 'user-ban-field'}, el('span', {}, t('users.banReasonLabel')), preset),
        reasonField,
        el('label', {class: 'user-ban-permanent', htmlFor: permanent.id},
            permanent, el('span', {}, t('users.banPermanent'))),
        expiryGroup,
        el('label', {class: 'user-ban-permanent', htmlFor: banIP.id}, banIP, el('span', {}, t('users.banIP'))),
        el('p', {class: 'user-ban-current'}, t('users.banIPHint')),
        ...(Number(status.ip_count || 0) > 0 ? [el('p', {}, t('users.banIPCount', {count: Number(status.ip_count || 0)}))] : []),
    );

    const submit = async (event: SubmitEvent, dialog: RenopDialog) => {
        event.preventDefault();
        const normalizedReason = reasonCode === 'other' ? reason.value.trim() : '';
        if (reasonCode === 'other' && !normalizedReason) {
            showAlert(t('users.banReasonRequired'), 'error');
            reason.focus();
            return;
        }
        let expiry: number | null = null;
        if (!permanent.checked) {
            expiry = Date.parse(expiresAt.value);
            if (!Number.isFinite(expiry)) {
                showAlert(t('users.banExpiryRequired'), 'error');
                expiresAt.focus();
                return;
            }
            if (expiry <= Date.now()) {
                showAlert(t('users.banExpiryFuture'), 'error');
                expiresAt.focus();
                return;
            }
        }
        const button = document.getElementById('user-ban-save') as HTMLButtonElement | null;
        await runButtonAction(button, async () => {
            try {
                await getSharedSDK().users.setAccountBan(accountName, {
                    reason: normalizedReason,
                    reason_code: reasonCode === 'other' ? '' : reasonCode,
                    expires_at: expiry,
                    ban_ip: banIP.checked
                });
                dialog.close(true);
                showAlert(t('users.banSaved'), 'success');
                await refresh?.();
            } catch (err) {
                showAlert(caughtErrorMessage(err, 'users.banFailed'), 'error');
            }
        });
    };

    const footer: DialogButtonConfig[] = [
        {
            text: t('common.cancel'),
            className: 'action-btn',
            onClick: (_event: Event, dialog: RenopDialog) => dialog.close(false)
        },
    ];
    if (currentBan) {
        footer.push({
            text: t('users.unban'), className: 'action-btn danger-btn',
            onClick: async (event: Event, dialog: RenopDialog) => {
                await runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                    try {
                        await getSharedSDK().users.liftAccountBan(accountName);
                        dialog.close(true);
                        showAlert(t('users.unbanned'), 'success');
                        await refresh?.();
                    } catch (err) {
                        showAlert(caughtErrorMessage(err, 'users.banFailed'), 'error');
                    }
                });
            },
        });
    }
    footer.push({text: t('common.save'), className: 'action-btn primary-btn', type: 'submit', id: 'user-ban-save'});

    const pending = RenopDialog.show({
        id: 'user-ban-modal', maxWidth: '560px', icon: 'warning',
        title: t('users.banDialogTitle', {user: accountName}),
        subtitle: t('users.manageBanDesc'),
        form: {id: 'user-ban-form', className: 'user-ban-form', onSubmit: submit},
        bodyClass: 'modal-body', body, footer,
    });
    requestAnimationFrame(() => (reasonCode === 'other' ? reason : preset.querySelector<HTMLButtonElement>('button'))?.focus());
    await pending;
}
