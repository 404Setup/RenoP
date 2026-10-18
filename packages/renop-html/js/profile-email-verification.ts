/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {apiRequest, decodeProtoResponse} from './api.js';
import {
    AccountSecurityResponse,
    type AccountSecurityResponseData,
    MailReceipt,
    type MailReceiptData
} from '@renop/proto';
import {RenopDialog, runButtonAction} from './components.js';
import {responseErrorMessage} from './response-errors.js';
import {mailStatusLabel} from './mail-status.js';
import {t} from './i18n.js';
import {el} from '@renop/ui/dom';

export interface VerifyProfileEmailOptions {
    titleKey?: string;
    descriptionKey?: string;
    errorKey?: string;
    confirm?: (code: string, signal?: AbortSignal) => Promise<Response>;
}

export interface MailReceiptLike {
    id?: string;
    ticket?: string;
    status?: string;
}

/** Confirm a queued security-email change while keeping its code and status ticket inside the dialog. */
export async function verifyProfileEmail(
    email: string,
    receipt: MailReceiptLike,
    options: VerifyProfileEmailOptions = {}
): Promise<AccountSecurityResponseData | boolean | null> {
    const controller = new AbortController();
    const route = window.location.pathname;
    const deadline = Date.now() + 10 * 60 * 1000;
    let timer: number | undefined;
    const code = el('input', {
        id: 'profile-email-code', type: 'text', inputmode: 'numeric',
        autocomplete: 'one-time-code', pattern: '[0-9]{8}', minlength: '8', maxlength: '8', required: true
    }) as HTMLInputElement;
    const error = el('p', {class: 'account-form-error', role: 'alert', hidden: true});
    const status = el('p', {class: 'profile-security-hint', role: 'status'}, mailStatusLabel(receipt.status || ''));
    const refresh = el('button', {
        class: 'action-btn',
        type: 'button',
        hidden: true
    }, t('mail.refreshStatus')) as HTMLButtonElement;
    const form = el('form', {class: 'account-verification'},
        el('p', {}, t(options.descriptionKey || 'profile.emailVerificationSent', {email})),
        el('div', {class: 'account-field'}, el('label', {for: 'profile-email-code'}, t('login.emailCode')), code),
        status, refresh, error) as HTMLFormElement;

    const close = (): void => {
        const dialog = document.getElementById('profile-email-verification-dialog') as (HTMLElement & {
            close: (result: null) => void
        }) | null;
        dialog?.close(null);
    };
    const active = (): boolean => !controller.signal.aborted && window.location.pathname === route;
    const poll = async (): Promise<void> => {
        if (timer !== undefined) clearTimeout(timer);
        if (!active()) {
            close();
            return;
        }
        refresh.hidden = true;
        try {
            const response = await apiRequest('/api/auth/mail/' + encodeURIComponent(receipt.id || ''), {
                signal: controller.signal, headers: {'X-Renop-Mail-Ticket': receipt.ticket || ''},
            });
            if (!response.ok) throw new Error('Email status unavailable');
            const job = (typeof (response as any).arrayBuffer === 'function' && response.headers?.get?.('Content-Type')?.includes('application/x-protobuf'))
                ? await decodeProtoResponse<MailReceiptData>(response, MailReceipt)
                : ((await response.json()) as MailReceiptData);
            if (!active()) return;
            status.textContent = mailStatusLabel(job.status || '');
            if (['queued', 'paused', 'sending', 'checking'].includes(job.status || '') && Date.now() < deadline) {
                timer = setTimeout(() => void poll(), 3000);
            }
        } catch {
            if (!active()) return;
            status.textContent = t('mail.requestFailed');
            refresh.hidden = false;
        }
    };
    refresh.addEventListener('click', () => void runButtonAction(refresh, poll));
    form.addEventListener('submit', event => {
        event.preventDefault();
        if (!active()) return;
        void runButtonAction(document.getElementById('profile-email-verify'), async () => {
            error.hidden = true;
            try {
                const response = options.confirm
                    ? await options.confirm(code.value, controller.signal)
                    : await apiRequest('/api/auth/profile/email/confirm', {
                        method: 'POST', signal: controller.signal, headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({email, code: code.value}),
                    });
                code.value = '';
                if (!active()) return;
                if (!response.ok) {
                    error.textContent = await responseErrorMessage(response, options.errorKey || 'profile.privateEmailSaveFailed');
                    error.hidden = false;
                    code.focus();
                    return;
                }
                const security: AccountSecurityResponseData | boolean = options.confirm
                    ? true
                    : (response.headers?.get?.('Content-Type')?.includes('application/x-protobuf')
                        ? await decodeProtoResponse(response, AccountSecurityResponse)
                        : (await response.json()) as AccountSecurityResponseData);
                if (active()) {
                    const dialog = document.getElementById('profile-email-verification-dialog') as (HTMLElement & {
                        close: (result: AccountSecurityResponseData | boolean) => void
                    }) | null;
                    dialog?.close(security);
                }
            } catch {
                if (!active()) return;
                error.textContent = t(options.errorKey || 'profile.privateEmailSaveFailed');
                error.hidden = false;
            }
        });
    });
    window.addEventListener('pagehide', close);
    window.addEventListener('popstate', close);
    window.addEventListener('authChanged', close);
    timer = setTimeout(() => void poll(), 3000);
    return (await RenopDialog.show({
        id: 'profile-email-verification-dialog',
        title: t(options.titleKey || 'profile.verifyPrivateEmail'),
        icon: 'send',
        maxWidth: '480px',
        body: form,
        footer: [
            {text: t('common.cancel'), className: 'action-btn', onClick: close},
            {
                id: 'profile-email-verify',
                text: t('mfa.verify'),
                className: 'action-btn primary-btn',
                onClick: () => form.requestSubmit()
            },
        ],
        onClose: () => {
            controller.abort();
            if (timer !== undefined) clearTimeout(timer);
            code.value = '';
            receipt.ticket = '';
            window.removeEventListener('pagehide', close);
            window.removeEventListener('popstate', close);
            window.removeEventListener('authChanged', close);
        },
    })) as AccountSecurityResponseData | boolean | null;
}
