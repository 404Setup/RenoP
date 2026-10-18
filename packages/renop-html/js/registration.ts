/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createJSONClient, decodeProtoResponse, fetchProto} from './api.js';
import {
    MailReceipt,
    type MailReceiptData,
    RegistrationStatusResponse,
    type RegistrationStatusResponseData
} from '@renop/proto';
import {ensureLegalConsent} from './legal-consent.js';
import {t} from './i18n.js';
import {showAlert} from './alert.js';
import {runButtonAction} from '@renop/ui';
import {loginReturnTo, navigateToLogin} from './login-route.js';
import {
    attachPasswordStrength,
    confirmWeakPasswordIfNeeded,
    getPasswordLengthError,
    type PasswordStrengthController
} from './password-strength.js';
import {LocalizedResponseError} from './response-errors.js';
import {mailStatusLabel} from './mail-status.js';

export interface PendingRegistration {
    provider?: string;
    provider_name?: string;
    email?: string;
    email_required?: boolean;
    username?: string;
    username_available?: boolean;
    nickname?: string;
    expires_at: number;
    avatar_available?: boolean;
}

export interface DeliveryReceipt {
    id: string;
    ticket: string;
    status: string;
    deadline: number;
}

export interface RegistrationResult {
    username: string;
    avatar_imported?: boolean;
}

const form = document.getElementById('registration-form') as HTMLFormElement;
const fields = document.getElementById('registration-fields') as HTMLFieldSetElement;
const username = document.getElementById('registration-username') as HTMLInputElement;
const nickname = document.getElementById('registration-nickname') as HTMLInputElement;
const email = document.getElementById('registration-email') as HTMLInputElement;
const code = document.getElementById('registration-code') as HTMLInputElement;
const password = document.getElementById('registration-password') as HTMLInputElement;
const confirmation = document.getElementById('registration-confirmation') as HTMLInputElement;
const error = document.getElementById('registration-error') as HTMLElement;
const availability = document.getElementById('registration-availability') as HTMLElement;
const delivery = document.getElementById('registration-delivery') as HTMLElement;
const send = document.getElementById('registration-send') as HTMLButtonElement;
const importProfile = document.getElementById('registration-import') as HTMLInputElement;

let active = false;
let epoch = 0;
let availabilityEpoch = 0;
let pending: PendingRegistration | null = null;
let receipt: DeliveryReceipt | null = null;
let timer: number | undefined;
let expiryTimer: number | undefined;
let strength: PasswordStrengthController | null = null;
let cachedAvailability: RegistrationStatusResponseData | null = null;
let pendingAvailability: Promise<RegistrationStatusResponseData | undefined> | null = null;

const requestJSON = createJSONClient('/api/auth/', 'registration.unavailable', {publicRequest: true, timeoutMS: 15000});

function applyRegistrationAvailability(status: RegistrationStatusResponseData): void {
    document.querySelectorAll('[data-registration-link]').forEach(link => {
        (link as HTMLElement).hidden = status.enabled !== true;
    });
    if (!active) return;
    fields.disabled = status.enabled !== true;
    availability.textContent = fields.disabled ? t('registration.disabled') : '';
    if (fields.disabled) return;
    email.required = status.email_required === true || Boolean(pending?.provider);
    email.readOnly = Boolean(pending?.provider) && pending?.email_required !== true;
    code.required = pending?.provider ? pending.email_required === true : status.email_required === true;
    const wrapper = code.closest('.account-field') as HTMLElement | null;
    if (wrapper) wrapper.hidden = !code.required;
    send.hidden = !code.required;
    if (code.required && status.email_required !== true) {
        fields.disabled = true;
        availability.textContent = t('oauth.mailRequired');
    }
    if (pending?.provider && pending.expires_at <= Date.now()) {
        fields.disabled = true;
        availability.textContent = t('registration.expired');
    }
}

/** Keep registration links and the active form aligned with the live administrator switch. */
export async function refreshRegistrationAvailability(force = true): Promise<RegistrationStatusResponseData | undefined> {
    if (!force && cachedAvailability) {
        applyRegistrationAvailability(cachedAvailability);
        return cachedAvailability;
    }
    if (!force && pendingAvailability) return pendingAvailability;
    const revision = ++availabilityEpoch;
    let task: Promise<RegistrationStatusResponseData | undefined> | null = null;
    task = (async (): Promise<RegistrationStatusResponseData | undefined> => {
        try {
            const {
                response,
                data: status
            } = await fetchProto('/api/auth/registration/status', RegistrationStatusResponse, {cache: 'no-store'});
            if (!response.ok || !status) throw new Error('Registration status unavailable');
            if (revision !== availabilityEpoch) return undefined;
            cachedAvailability = status as RegistrationStatusResponseData;
            applyRegistrationAvailability(cachedAvailability);
            return cachedAvailability;
        } catch {
            if (revision !== availabilityEpoch) return undefined;
            cachedAvailability = null;
            document.querySelectorAll('[data-registration-link]').forEach(link => {
                (link as HTMLElement).hidden = true;
            });
            if (active) {
                fields.disabled = true;
                availability.textContent = t('registration.unavailable');
            }
            return undefined;
        } finally {
            if (pendingAvailability === task) pendingAvailability = null;
        }
    })();
    pendingAvailability = task;
    return task;
}

/** Clear the private delivery receipt when an address or page changes. */
function clearDelivery(): void {
    if (timer !== undefined) clearTimeout(timer);
    receipt = null;
    delivery.textContent = '';
}

/** Restore a browser-bound confirmation without storing passwords, codes, or status tickets. */
async function loadRegistration(): Promise<void> {
    const revision = epoch;
    availabilityEpoch++;
    pendingAvailability = null;
    fields.disabled = true;
    const hasProviderParam = typeof URLSearchParams === 'function' &&
        new URLSearchParams(window.location?.search || '').has('provider');
    if (hasProviderParam) {
        try {
            const result = (await requestJSON('registration/pending')) as any as PendingRegistration;
            if (!active || revision !== epoch) return;
            pending = result;
            email.value = result.email || '';
            if (result.provider) {
                const info = document.getElementById('registration-provider-info');
                if (info) info.hidden = false;
                const hint = document.getElementById('registration-provider-hint');
                if (hint) {
                    hint.textContent = result.provider === 'github'
                        ? t('registration.providerHint')
                        : t(result.email_required ? 'oauth.providerEmailHint' : 'oauth.providerHint', {provider: result.provider_name || result.provider});
                }
                if (!result.username_available) error.textContent = t('registration.chooseUsername');
                expiryTimer = setTimeout(() => {
                    if (!active || pending !== result) return;
                    fields.disabled = true;
                    availability.textContent = t('registration.expired');
                }, Math.max(0, result.expires_at - Date.now()));
            }
        } catch (failure) {
            if (!active || revision !== epoch) return;
            if (hasProviderParam) {
                fields.disabled = true;
                availability.textContent = t('registration.expired');
                return;
            }
            if (!(failure instanceof LocalizedResponseError) || failure.status !== 400) {
                error.textContent = t('registration.unavailable');
            }
        }
    }
    if (!active || revision !== epoch) return;
    await refreshRegistrationAvailability();
    if (active && revision === epoch && !fields.disabled) username.focus({preventScroll: true});
}

/** Start the registration page and discard transient credentials on departure. */
export function updateRegistrationPage(isActive: boolean, entering = false): void {
    active = isActive;
    if (!active) {
        epoch++;
        clearDelivery();
        if (expiryTimer !== undefined) clearTimeout(expiryTimer);
        pending = null;
        form.reset();
        strength?.reset();
        error.textContent = '';
        fields.disabled = true;
        const info = document.getElementById('registration-provider-info');
        if (info) info.hidden = true;
        return;
    }
    strength = attachPasswordStrength(password);
    if (entering) {
        epoch++;
        void loadRegistration();
    }
}

/** Poll this page's current delivery receipt only during its ten-minute lifetime. */
async function pollDelivery(): Promise<void> {
    if (timer !== undefined) clearTimeout(timer);
    const current = receipt;
    if (!active || !current) return;
    try {
        const response = await fetch('/api/auth/mail/' + encodeURIComponent(current.id), {
            credentials: 'include',
            cache: 'no-store',
            headers: {'X-Renop-Mail-Ticket': current.ticket},
            signal: AbortSignal.timeout(15000),
        });
        if (!response.ok) throw new Error('mail status unavailable');
        const result = (typeof (response as any).arrayBuffer === 'function' && response.headers?.get?.('Content-Type')?.includes('application/x-protobuf'))
            ? await decodeProtoResponse<MailReceiptData>(response, MailReceipt)
            : ((await response.json()) as MailReceiptData);
        if (!response.ok || !result) throw new Error('mail status unavailable');
        if (!active || receipt !== current) return;
        delivery.textContent = mailStatusLabel(result.status || '');
        if (['queued', 'paused', 'sending', 'checking', 'queued_provider'].includes(result.status || '') && Date.now() < current.deadline) {
            timer = setTimeout(() => {
                void pollDelivery();
            }, 3000);
        }
    } catch {
        if (active && receipt === current) delivery.textContent = t('mail.requestFailed');
    }
}

email.addEventListener('input', clearDelivery);
window.addEventListener('pagehide', () => updateRegistrationPage(false));
importProfile.addEventListener('change', () => {
    if (!pending?.provider) return;
    username.value = importProfile.checked && pending.username_available ? (pending.username || '') : '';
    nickname.value = importProfile.checked ? (pending.nickname || '') : '';
});
send.addEventListener('click', () => runButtonAction(send, async () => {
    if (!active || fields.disabled || !email.reportValidity() || !(await ensureLegalConsent('registration'))) return;
    const revision = epoch;
    const address = email.value.trim();
    error.textContent = '';
    try {
        const result = (await requestJSON('registration/code', {
            json: {
                email: address,
                provider: pending?.provider || ''
            }
        })) as { id: string; ticket: string; status: string };
        if (!active || revision !== epoch || address !== email.value.trim()) return;
        clearDelivery();
        receipt = {...result, deadline: Date.now() + 600000};
        delivery.textContent = mailStatusLabel(result.status);
        code.focus();
        timer = setTimeout(() => {
            void pollDelivery();
        }, 3000);
    } catch (failure) {
        if (active && revision === epoch) {
            error.textContent = failure instanceof LocalizedResponseError ? failure.message : t('registration.unavailable');
        }
    }
}));
form.addEventListener('submit', event => {
    event.preventDefault();
    const submitBtn = form.querySelector('[type="submit"]') as HTMLButtonElement | null;
    void runButtonAction(submitBtn, async () => {
        if (!active || fields.disabled || !(await ensureLegalConsent('registration'))) return;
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
        const body = {
            username: username.value.trim(),
            nickname: nickname.value.trim(),
            email: email.value.trim(),
            password: password.value,
            code: code.value.trim(),
            provider: pending?.provider || '',
            import_avatar: importProfile.checked && pending?.avatar_available !== false
        };
        if (!(await confirmWeakPasswordIfNeeded(body.password)) || !active || revision !== epoch) return;
        try {
            const result = (await requestJSON('registration', {json: body})) as any as RegistrationResult;
            if (!active || revision !== epoch) return;
            updateRegistrationPage(false);
            navigateToLogin(returnTo, {replace: true});
            const loginUsername = document.getElementById('username') as HTMLInputElement | null;
            if (loginUsername) loginUsername.value = result.username;
            document.getElementById('password')?.focus();
            showAlert(t(body.import_avatar && !result.avatar_imported ? 'registration.avatarSkipped' : 'registration.success'), 'success');
        } catch (failure) {
            if (active && revision === epoch) {
                error.textContent = failure instanceof LocalizedResponseError ? failure.message : t('registration.unavailable');
            }
        }
    });
});
