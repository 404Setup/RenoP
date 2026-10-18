/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {RenopDialog} from './components/dialog.js';
import {runButtonAction} from '@renop/ui/button';
import {PasskeyAssertionOptions, passkeyErrorMessage, requestPasskeyAssertion} from './fido-utils.js';
import {caughtErrorMessage, localizedResponseError} from './response-errors.js';
import {
    SecurityPasskeyResponse,
    SecurityVerificationRequest,
    SecurityVerificationResponse,
    StatusOk,
} from '@renop/proto/security';
import {t} from './i18n.js';
import {el} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {postProto as apiPostProto} from './api.js';

let verifying = false;

export interface SecurityVerificationClient {
    apiRequest: (url: string, options?: RequestInit) => Promise<Response>;
    postProto: typeof apiPostProto;
}

interface SecurityStatusResponse {
    totp_enabled?: boolean;
    passkey_second_factor?: boolean;
}

interface SecurityProof {
    factor: string;
    totp_code?: string;
    challenge_id?: string;
    passkey_credential?: Uint8Array;
}

function verificationBody(body: BodyInit | null | undefined): Uint8Array | null {
    if (body == null) return new Uint8Array();
    if (typeof body === 'string') return new TextEncoder().encode(body);
    if (body instanceof ArrayBuffer) return new Uint8Array(body.slice(0));
    if (ArrayBuffer.isView(body)) return new Uint8Array(body.buffer, body.byteOffset, body.byteLength).slice();
    return null;
}

export async function requestSecurityVerification(
    url: string,
    options: RequestInit,
    {apiRequest, postProto}: SecurityVerificationClient
): Promise<string | null> {
    if (verifying) return null;
    const requestBody = verificationBody(options.body);
    if (!requestBody || requestBody.byteLength > 1048576) return null;
    const route = window.location.pathname;
    const target = new URL(url, window.location.origin);
    if (target.origin !== window.location.origin) return null;
    const controller = new AbortController();
    const signal = options.signal && typeof AbortSignal.any === 'function'
        ? AbortSignal.any([options.signal, controller.signal])
        : controller.signal;
    const active = (): boolean => !signal.aborted && window.location.pathname === route;
    const close = (): void => {
        controller.abort();
        const dialog = document.getElementById('security-verification-dialog') as (HTMLElement & {
            close?: (v: string | null) => void
        }) | null;
        dialog?.close?.(null);
    };
    let picker: (HTMLElement & { destroy?: () => void }) | undefined;
    verifying = true;
    window.addEventListener('pagehide', close);
    window.addEventListener('popstate', close);
    window.addEventListener('authChanged', close);
    try {
        const response = await apiRequest('/api/auth/profile/security', {signal});
        if (!response.ok) throw await localizedResponseError(response, 'mfa.unavailable');
        const security = (await response.json()) as SecurityStatusResponse;
        if (!active()) return null;
        const choices: Array<{ value: string; label: string }> = [];
        if (security.totp_enabled) choices.push({value: 'totp', label: t('mfa.authenticator')});
        if (security.passkey_second_factor) choices.push({value: 'passkey', label: t('mfa.usePasskey')});
        if (!choices.length) return null;
        let factor = choices[0].value;
        const code = el('input', {
            id: 'security-verification-code', type: 'text', inputmode: 'numeric', autocomplete: 'one-time-code',
            pattern: '[0-9]{6}', minlength: '6', maxlength: '6',
        }) as HTMLInputElement;
        const codeField = el('div', {class: 'account-field'}, el('label', {for: code.id}, t('mfa.code')), code) as HTMLDivElement;
        const error = el('p', {class: 'account-form-error', role: 'alert', hidden: true}) as HTMLParagraphElement;
        const update = (): void => {
            codeField.hidden = factor !== 'totp';
            codeField.inert = factor !== 'totp';
            code.required = factor === 'totp';
            code.value = '';
            error.hidden = true;
        };
        picker = makeCustomSelect(choices, factor, (value: string) => {
            factor = value;
            update();
        }) as HTMLElement & { destroy?: () => void };
        picker.querySelector('button')?.setAttribute('aria-label', t('mfa.verify'));
        const form = el('form', {class: 'account-verification'}, picker, codeField, error) as HTMLFormElement;
        update();
        form.addEventListener('submit', (event: SubmitEvent) => {
            event.preventDefault();
            if (!active()) return;
            const selectedFactor = factor;
            const submitBtn = document.getElementById('security-verification-submit') as HTMLButtonElement | null;
            if (!submitBtn) return;
            void runButtonAction(submitBtn, async () => {
                form.inert = true;
                error.hidden = true;
                try {
                    let proof: SecurityProof = {factor: 'totp', totp_code: code.value};
                    if (selectedFactor === 'passkey') {
                        const {response: passkeyResp, data: passkeyData} = await postProto(
                            '/api/auth/profile/security/passkey/begin',
                            StatusOk,
                            {},
                            SecurityPasskeyResponse,
                            {signal}
                        );
                        if (!passkeyResp.ok || !passkeyData) throw await localizedResponseError(passkeyResp, 'mfa.unavailable');
                        if (!active()) return;
                        const dataRecord = passkeyData as { options?: Uint8Array | string; challenge_id?: string };
                        const rawOpts = dataRecord.options;
                        const bytes = typeof rawOpts === 'string'
                            ? Uint8Array.from(atob(rawOpts), character => character.charCodeAt(0))
                            : (rawOpts || new Uint8Array(0));
                        const parsedOpts = JSON.parse(new TextDecoder().decode(bytes)) as PasskeyAssertionOptions;
                        const credential = await requestPasskeyAssertion(parsedOpts, {
                            signal,
                            button: document.getElementById('security-verification-submit') as HTMLElement || undefined,
                        });
                        proof = {
                            factor: 'passkey',
                            challenge_id: dataRecord.challenge_id,
                            passkey_credential: new TextEncoder().encode(JSON.stringify(credential)),
                        };
                    }
                    const {
                        response: verifyResp,
                        data: verifyData,
                    } = await postProto(
                        '/api/auth/profile/security/verify',
                        SecurityVerificationRequest,
                        {
                            ...proof,
                            method: (options.method || 'GET').toUpperCase(),
                            path: target.pathname,
                            request_body: requestBody,
                        },
                        SecurityVerificationResponse,
                        {signal}
                    );
                    code.value = '';
                    if (!verifyResp.ok) throw await localizedResponseError(verifyResp, 'mfa.invalid');
                    const verifyRecord = verifyData as { verification_id?: string } | null;
                    if (active() && verifyRecord?.verification_id) {
                        const dialog = document.getElementById('security-verification-dialog') as (HTMLElement & {
                            close?: (v: string | null) => void
                        }) | null;
                        dialog?.close?.(verifyRecord.verification_id);
                    }
                } catch (failure) {
                    if (!active()) return;
                    error.textContent = failure instanceof DOMException
                        ? passkeyErrorMessage(failure)
                        : caughtErrorMessage(failure as Error, 'mfa.unavailable');
                    error.hidden = false;
                } finally {
                    code.value = '';
                    form.inert = false;
                }
            });
        });
        const result = await RenopDialog.show<string | null>({
            id: 'security-verification-dialog',
            title: t('mfa.verify'),
            icon: 'fileKey',
            maxWidth: '480px',
            body: form,
            footer: [
                {text: t('common.cancel'), className: 'action-btn', onClick: close},
                {
                    id: 'security-verification-submit',
                    text: t('mfa.verify'),
                    className: 'action-btn primary-btn',
                    onClick: () => form.requestSubmit(),
                },
            ],
            onClose: () => {
                controller.abort();
                code.value = '';
            },
        });
        return typeof result === 'string' ? result : null;
    } finally {
        controller.abort();
        verifying = false;
        window.removeEventListener('pagehide', close);
        window.removeEventListener('popstate', close);
        window.removeEventListener('authChanged', close);
        picker?.destroy?.();
    }
}
