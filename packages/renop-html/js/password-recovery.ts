/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createJSONClient, fetchProto, postProto} from './api.js';
import {
    MailReceipt,
    type MailReceiptData,
    PasswordResetConfirmRequest,
    PasswordResetConfirmResponse,
    type PasswordResetConfirmResponseData,
    PasswordResetRequest,
    PasswordResetStatusResponse,
    type PasswordResetStatusResponseData
} from '@renop/proto';
import {localizedResponseError, LocalizedResponseError} from './response-errors.js';
import {showAlert} from './alert.js';
import {logout} from './auth.js';
import {loginReturnTo, navigateToLogin} from './login-route.js';
import {runButtonAction} from './components/button.js';
import {t} from './i18n.js';
import {
    attachPasswordStrength,
    confirmWeakPasswordIfNeeded,
    getPasswordLengthError,
    type PasswordStrengthController
} from './password-strength.js';
import {mailStatusLabel} from './mail-status.js';

export interface PasswordRecoveryReceipt {
    id: string;
    ticket: string;
    status: string;
    deadline: number;
}

const form = document.getElementById('password-reset-form') as HTMLFormElement;
const fields = document.getElementById('password-reset-fields') as HTMLFieldSetElement;
const email = document.getElementById('password-reset-email') as HTMLInputElement;
const code = document.getElementById('password-reset-code') as HTMLInputElement;
const password = document.getElementById('password-reset-password') as HTMLInputElement;
const confirmation = document.getElementById('password-reset-confirmation') as HTMLInputElement;
const error = document.getElementById('password-reset-error') as HTMLElement;
const availability = document.getElementById('password-reset-availability') as HTMLElement;
const delivery = document.getElementById('password-reset-delivery') as HTMLElement;
const refresh = document.getElementById('password-reset-refresh') as HTMLElement;

let active = false;
let epoch = 0;
let availabilityEpoch = 0;
let receipt: PasswordRecoveryReceipt | null = null;
let timer: number | undefined;
let strength: PasswordStrengthController | null = null;
let cachedAvailability: PasswordResetStatusResponseData | null = null;
let pendingAvailability: Promise<PasswordResetStatusResponseData | undefined> | null = null;

const requestJSON = createJSONClient('/api/auth/', 'login.recoveryFailed', {publicRequest: true, timeoutMS: 15000});

function applyPasswordRecoveryAvailability(result: PasswordResetStatusResponseData): void {
    const wasDisabled = fields.disabled;
    fields.disabled = result.enabled !== true;
    if (active && wasDisabled && !fields.disabled) email.focus({preventScroll: true});
    availability.textContent = fields.disabled ? t('mail.disabled') : '';
    document.querySelectorAll('[data-password-reset-link]').forEach(link => {
        (link as HTMLElement).hidden = fields.disabled;
    });
}

/** Apply the live mail switch to the public entry links and reset form. */
export async function refreshPasswordRecoveryAvailability(force = true): Promise<PasswordResetStatusResponseData | undefined> {
    if (!force && cachedAvailability) {
        applyPasswordRecoveryAvailability(cachedAvailability);
        return cachedAvailability;
    }
    if (!force && pendingAvailability) return pendingAvailability;
    const revision = ++availabilityEpoch;
    let task: Promise<PasswordResetStatusResponseData | undefined> | null = null;
    task = (async (): Promise<PasswordResetStatusResponseData | undefined> => {
        try {
            const {
                response,
                data: result
            } = await fetchProto('/api/auth/password-reset/status', PasswordResetStatusResponse);
            if (!response.ok || !result) throw await localizedResponseError(response, 'login.recoveryFailed');
            if (revision !== availabilityEpoch) return undefined;
            cachedAvailability = result as PasswordResetStatusResponseData;
            applyPasswordRecoveryAvailability(cachedAvailability);
            return cachedAvailability;
        } catch {
            if (revision !== availabilityEpoch) return undefined;
            cachedAvailability = null;
            fields.disabled = true;
            availability.textContent = t('login.recoveryFailed');
            document.querySelectorAll('[data-password-reset-link]').forEach(link => {
                (link as HTMLElement).hidden = true;
            });
            return undefined;
        } finally {
            if (pendingAvailability === task) pendingAvailability = null;
        }
    })();
    pendingAvailability = task;
    return task;
}

/** Discard the private status capability when its email or page changes. */
function clearDelivery(): void {
    if (timer !== undefined) clearTimeout(timer);
    receipt = null;
    delivery.textContent = '';
    refresh.hidden = true;
}

/** Focus on entry and clear passwords and verification state on departure. */
export function updatePasswordRecoveryPage(isActive: boolean, entering = false): void {
    active = isActive;
    if (!active) {
        epoch++;
        clearDelivery();
        form.reset();
        strength?.reset();
        error.textContent = '';
        return;
    }
    strength = attachPasswordStrength(password);
    if (entering) email.focus({preventScroll: true});
}

/** Poll only this page's current receipt, for at most the code's ten-minute lifetime. */
async function updateDelivery(): Promise<void> {
    if (timer !== undefined) clearTimeout(timer);
    const current = receipt;
    if (!active || !current) return;
    refresh.hidden = true;
    try {
        const {
            response,
            data: job
        } = await fetchProto<MailReceiptData>('/api/auth/mail/' + encodeURIComponent(current.id), MailReceipt, {
            headers: {'X-Renop-Mail-Ticket': current.ticket},
            cache: 'no-store'
        });
        if (!response.ok || !job) throw new Error('mail status unavailable');
        if (!active || receipt !== current) return;
        delivery.textContent = mailStatusLabel(job.status || '');
        if (['queued', 'paused', 'sending', 'checking'].includes(job.status || '') && Date.now() < current.deadline) {
            timer = setTimeout(() => {
                void updateDelivery();
            }, 3000);
        }
    } catch {
        if (!active || receipt !== current) return;
        delivery.textContent = t('mail.requestFailed');
        refresh.hidden = false;
    }
}

email.addEventListener('input', clearDelivery);
window.addEventListener('pagehide', () => updatePasswordRecoveryPage(false));
refresh.addEventListener('click', () => {
    void runButtonAction(refresh, updateDelivery);
});
const send = document.getElementById('password-reset-send') as HTMLElement;
send.addEventListener('click', () => {
    void runButtonAction(send, async () => {
        if (!active || fields.disabled || !email.reportValidity()) return;
        error.textContent = '';
        const revision = epoch;
        const address = email.value.trim();
        try {
            const {
                response,
                data: result
            } = await postProto('/api/auth/password-reset/request', PasswordResetRequest, {email: address}, MailReceipt);
            if (!response.ok || !result) throw await localizedResponseError(response, 'login.recoveryFailed');
            const mailData = result as MailReceiptData;

            if (!active || revision !== epoch || email.value.trim() !== address) return;
            clearDelivery();
            receipt = {
                id: mailData.id || '',
                ticket: mailData.ticket || '',
                status: mailData.status || '',
                deadline: Date.now() + 10 * 60 * 1000
            };
            delivery.textContent = mailStatusLabel(receipt.status);
            code.focus();
            timer = setTimeout(() => {
                void updateDelivery();
            }, 3000);
        } catch (failure) {
            if (active && revision === epoch) {
                error.textContent = failure instanceof LocalizedResponseError ? failure.message : t('login.recoveryFailed');
            }
        }
    });
});

form.addEventListener('submit', event => {
    event.preventDefault();
    const submitBtn = form.querySelector('[type="submit"]') as HTMLElement | null;
    void runButtonAction(submitBtn, async () => {
        if (!active || fields.disabled) return;
        error.textContent = '';
        const passwordError = getPasswordLengthError(password.value);
        if (passwordError) {
            error.textContent = passwordError;
            password.focus();
            return;
        }
        if (password.value !== confirmation.value) {
            error.textContent = t('login.passwordsDoNotMatch');
            confirmation.focus();
            return;
        }
        const revision = epoch;
        const returnTo = loginReturnTo();
        const request = {email: email.value.trim(), code: code.value.trim(), new_password: password.value};
        if (!(await confirmWeakPasswordIfNeeded(request.new_password)) || !active || revision !== epoch) return;
        try {
            const {
                response,
                data: result
            } = await postProto('/api/auth/password-reset/confirm', PasswordResetConfirmRequest, request, PasswordResetConfirmResponse);
            if (!response.ok || !result) throw await localizedResponseError(response, 'login.recoveryFailed');
            const confirmData = result as PasswordResetConfirmResponseData;

            const returnToSignIn = active && revision === epoch;
            await logout('silent');
            if (!returnToSignIn) return;
            updatePasswordRecoveryPage(false);
            navigateToLogin(returnTo, {replace: true});
            const loginUsername = document.getElementById('username') as HTMLInputElement | null;
            if (loginUsername) loginUsername.value = String(confirmData.username || '');
            document.getElementById('password')?.focus();
            showAlert(t('login.recoverySuccess'), 'success');
        } catch (failure) {
            if (active && revision === epoch) {
                error.textContent = failure instanceof LocalizedResponseError ? failure.message : t('login.recoveryFailed');
            }
        }
    });
});
