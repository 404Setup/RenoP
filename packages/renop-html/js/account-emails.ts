/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {putProto, sendProto} from './api.js';
import {
    AccountSecurityResponse,
    AccountSecurityResponseData,
    DeleteEmailAliasRequest,
    MailReceipt,
    UpdatePrivateEmailRequest
} from '@renop/proto';
import {showAlert} from './alert.js';
import {runButtonAction} from './components.js';
import {responseErrorMessage} from './response-errors.js';
import {verifyProfileEmail} from './profile-email-verification.js';
import {t} from './i18n.js';
import {el} from '@renop/ui/dom';

export type AccountSecurityState = AccountSecurityResponseData;

export interface EmailReceiptState {
    id: string;
    status: string;
    ticket: string;
}

/** Render private email aliases and reuse the existing proof dialog for additions. */
export function renderAccountEmailAliases(
    security: AccountSecurityState,
    onUpdated: (next: AccountSecurityState) => void,
    onFailure: (response: Response) => Promise<void> | void
): void {
    const list = document.getElementById('profile-email-aliases') as HTMLElement | null;
    const form = document.getElementById('profile-email-alias-form') as HTMLFormElement | null;
    const input = document.getElementById('profile-email-alias') as HTMLInputElement | null;
    if (!list || !form || !input) return;
    const emails = security.email_aliases || [];
    list.replaceChildren(...emails.map((email: string) => {
        const remove = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft',
            'aria-label': t('profile.removeEmailAlias', {email}),
            disabled: (security.previous_primary_emails || []).some(entry => entry.email === email && Number(entry.expires_at) > Date.now()),
            title: (security.previous_primary_emails || []).some(entry => entry.email === email && Number(entry.expires_at) > Date.now()) ? t('profile.securityHold') : ''
        }, t('common.remove')) as HTMLButtonElement;
        remove.addEventListener('click', () => void runButtonAction(remove, async (): Promise<void> => {
            const route = window.location.pathname;
            try {
                const {response, data: next} = await sendProto(
                    '/api/auth/profile/email/alias',
                    'DELETE',
                    DeleteEmailAliasRequest,
                    {email},
                    AccountSecurityResponse
                );
                if (window.location.pathname !== route) return;
                if (!response.ok || !next) {
                    await onFailure(response);
                    return;
                }
                if (window.location.pathname === route) onUpdated(next);
            } catch {
                showAlert(t('profile.privateEmailSaveFailed'), 'error');
            }
        }));
        return el('li', {}, el('span', {}, email), remove);
    }));
    if (emails.length === 0) list.replaceChildren(el('li', {class: 'profile-security-hint'}, t('common.none')));
    const unavailable = !security.email_verification_required;
    input.disabled = unavailable;
    const submitButton = form.querySelector<HTMLButtonElement>('button[type="submit"]');
    if (submitButton) submitButton.disabled = unavailable;
    const mailDisabledNotice = document.getElementById('profile-email-alias-mail-disabled');
    if (mailDisabledNotice) mailDisabledNotice.hidden = !unavailable;
    if (form.dataset.bound) return;
    form.dataset.bound = 'true';
    form.addEventListener('submit', (event: SubmitEvent) => {
        event.preventDefault();
        if (!input.reportValidity() || !submitButton) return;
        void runButtonAction(submitButton, async (): Promise<void> => {
            const email = input.value.trim();
            const route = window.location.pathname;
            try {
                const {response, data: receipt} = await putProto(
                    '/api/auth/profile/email',
                    UpdatePrivateEmailRequest,
                    {email, alias: true},
                    MailReceipt
                );
                if (window.location.pathname !== route) return;
                if (!response.ok || !receipt) {
                    showAlert(await responseErrorMessage(response, 'profile.privateEmailSaveFailed'), 'error');
                    return;
                }
                const next = await verifyProfileEmail(email, receipt) as AccountSecurityState | null;
                if (next && window.location.pathname === route) {
                    input.value = '';
                    onUpdated(next);
                    showAlert(t('profile.privateEmailSaved'), 'success');
                }
            } catch {
                showAlert(t('profile.privateEmailSaveFailed'), 'error');
            }
        });
    });
}
