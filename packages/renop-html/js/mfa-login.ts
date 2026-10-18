/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {ensureLegalConsent} from './legal-consent.js';
import {retriggerClass} from '@renop/ui/dom';
import {t} from './i18n.js';
import {responseErrorMessage} from './response-errors.js';
import {type PasskeyAssertionOptions, passkeyErrorMessage, requestPasskeyAssertion} from './fido-utils.js';
import {runButtonAction} from './components/button.js';
import {decodeProtoResponse} from './api.js';
import {
    MFAChallengeResponse,
    type MFAChallengeResponseData,
    MFAPasskeyBeginResponse,
    type MFAPasskeyBeginResponseData,
    MFAPasskeyFinishRequest,
    MFAVerifyTOTPRequest,
    SessionDetails,
    type SessionDetailsData
} from '@renop/proto';

export interface MFAChallengeState {
    totp?: boolean;
    passkey?: boolean;
    expires_at?: number | string;
}

export interface ShowMFALoginOptions {
    silent?: boolean;
    status?: MFAChallengeState | null;
}

const form = document.getElementById('mfa-login-form') as HTMLFormElement;
const code = document.getElementById('mfa-login-code') as HTMLInputElement;
const errorBox = document.getElementById('mfa-login-error') as HTMLElement;
const passwordForm = document.getElementById('login-form') as HTMLFormElement;
const passkey = document.getElementById('mfa-login-passkey') as HTMLButtonElement;

let sequence = 0;
let active = false;
let deadline: number | undefined;
let abort: AbortController | undefined;

/** Keep errors visible even if the pending challenge cannot be loaded. */
function showChallengeError(message: string): void {
    const target = active ? errorBox : document.getElementById('login-error');
    if (!target) return;
    target.textContent = message;
    target.hidden = false;
    if (!active) target.style.display = 'block';
}

/** Send a private second-factor request without treating a rejected code as a lost session. */
function mfaRequest(path = '', body?: BodyInit | Record<string, unknown> | Uint8Array, method = 'POST'): Promise<Response> {
    const isProto = typeof Uint8Array !== 'undefined' && body instanceof Uint8Array;
    let requestBody: BodyInit | undefined;
    if (body !== undefined) {
        if (isProto) {
            requestBody = (body as Uint8Array).buffer.slice(
                (body as Uint8Array).byteOffset,
                (body as Uint8Array).byteOffset + (body as Uint8Array).byteLength
            ) as ArrayBuffer;
        } else if (typeof body === 'string') {
            requestBody = body;
        } else {
            requestBody = JSON.stringify(body);
        }
    }
    return fetch('/api/auth/mfa' + path, {
        method, credentials: 'include', cache: 'no-store',
        headers: {
            'Content-Type': isProto ? 'application/x-protobuf' : 'application/json',
            'Accept': 'application/x-protobuf, application/json',
        },
        body: requestBody,
        signal: abort?.signal,
    });
}

/** Show the second-factor step only for a live server-side login challenge. */
export async function showMFALogin({
                                       silent = false,
                                       status: initialStatus = null
                                   }: ShowMFALoginOptions = {}): Promise<void> {
    const current = ++sequence;
    try {
        let status: MFAChallengeState | MFAChallengeResponseData | null = initialStatus && typeof initialStatus === 'object' &&
        (typeof initialStatus.totp === 'boolean' || typeof initialStatus.passkey === 'boolean')
            ? initialStatus
            : null;
        if (!status) {
            const response = await mfaRequest('', undefined, 'GET');
            if (current !== sequence) return;
            if (!response.ok) {
                if (!silent) showChallengeError(await responseErrorMessage(response, 'mfa.invalid'));
                return;
            }
            if (response.headers?.get?.('Content-Type')?.includes('application/x-protobuf') && typeof decodeProtoResponse === 'function' && typeof MFAChallengeResponse !== 'undefined') {
                status = await decodeProtoResponse(response, MFAChallengeResponse);
            } else {
                status = (await response.json()) as MFAChallengeState;
            }
            if (current !== sequence || !status) return;
        }
        active = true;
        passwordForm.reset();
        passwordForm.hidden = true;
        form.hidden = false;
        if (form.classList) {
            retriggerClass(form, 'mfa-login-enter');
        }
        errorBox.hidden = true;
        form.reset();
        const totpSection = document.getElementById('mfa-login-totp');
        if (totpSection) totpSection.hidden = !status.totp;
        code.disabled = !status.totp;
        const submitBtn = document.getElementById('mfa-login-submit');
        if (submitBtn) submitBtn.hidden = !status.totp;
        passkey.hidden = !status.passkey;
        passkey.disabled = false;
        (status.totp ? code : passkey).focus({preventScroll: true});
        if (deadline !== undefined) clearTimeout(deadline);
        deadline = setTimeout(() => {
            if (current !== sequence) return;
            resetMFALogin();
            showChallengeError(t('mfa.invalid'));
        }, Math.max(0, Number(status.expires_at || 0) - Date.now()));
    } catch {
        if (!silent && current === sequence) showChallengeError(t('mfa.unavailable'));
    }
}

/** Clear codes and unfinished challenges when leaving or restarting sign-in. */
export function resetMFALogin(): void {
    const hadChallenge = active;
    ++sequence;
    active = false;
    if (deadline !== undefined) clearTimeout(deadline);
    abort?.abort();
    abort = undefined;
    form.reset();
    form.hidden = true;
    errorBox.hidden = true;
    code.disabled = false;
    passkey.disabled = false;
    passwordForm.hidden = false;
    if (passwordForm.classList) {
        retriggerClass(passwordForm, 'mfa-login-enter');
    }
    if (hadChallenge) {
        void mfaRequest('', undefined, 'DELETE').catch(() => {
        });
    }
}

/** Restore a pending OAuth or refreshed login challenge when the login route opens. */
export function updateMFALoginPage(visible: boolean, entering = false): void {
    if (!visible) resetMFALogin();
    else if (entering) {
        const search = typeof window !== 'undefined' ? (window.location?.search || '') : '';
        const hasChallengeParam = typeof URLSearchParams === 'function'
            ? new URLSearchParams(search).has('mfa')
            : search.includes('mfa');
        if (hasChallengeParam || active) void showMFALogin({silent: true});
    }
}

/** Complete one explicitly selected factor and publish the authenticated session to the login UI. */
async function verifyFactor(factor: 'totp' | 'passkey'): Promise<void> {
    if (!active) return;
    const current = sequence;
    abort?.abort();
    const controller = new AbortController();
    abort = controller;
    errorBox.hidden = true;
    try {
        if (!(await ensureLegalConsent('login')) || current !== sequence || controller.signal.aborted) return;
        let payload: BodyInit | Record<string, unknown> | Uint8Array;
        if (factor === 'passkey') {
            const begin = await mfaRequest('/passkey/begin', {});
            controller.signal.throwIfAborted();
            if (!begin.ok) {
                errorBox.textContent = await responseErrorMessage(begin, 'mfa.invalid');
                errorBox.hidden = false;
                return;
            }
            let options: PasskeyAssertionOptions;
            if (begin.headers?.get?.('Content-Type')?.includes('application/x-protobuf') && typeof decodeProtoResponse === 'function' && typeof MFAPasskeyBeginResponse !== 'undefined') {
                const proto = (await decodeProtoResponse(begin, MFAPasskeyBeginResponse)) as MFAPasskeyBeginResponseData;
                options = JSON.parse(proto.options ? new TextDecoder().decode(proto.options) : '{}') as PasskeyAssertionOptions;
            } else {
                const res = (await begin.json()) as { options: PasskeyAssertionOptions };
                options = res.options;
            }
            controller.signal.throwIfAborted();
            const credential = await requestPasskeyAssertion(options, {
                signal: controller.signal,
                button: passkey
            });
            const hasPasskeyEncoder = typeof MFAPasskeyFinishRequest !== 'undefined' && typeof MFAPasskeyFinishRequest.encode === 'function';
            payload = hasPasskeyEncoder
                ? MFAPasskeyFinishRequest.encode({credential: new TextEncoder().encode(JSON.stringify(credential))}).finish()
                : {credential};
        } else {
            const hasTOTPEncoder = typeof MFAVerifyTOTPRequest !== 'undefined' && typeof MFAVerifyTOTPRequest.encode === 'function';
            payload = hasTOTPEncoder
                ? MFAVerifyTOTPRequest.encode({code: code.value}).finish()
                : {code: code.value};
        }
        controller.signal.throwIfAborted();
        const response = await mfaRequest(factor === 'totp' ? '/totp' : '/passkey/finish', payload);
        if (current !== sequence || controller.signal.aborted) return;
        code.value = '';
        if (!response.ok) {
            errorBox.textContent = await responseErrorMessage(response, 'mfa.invalid');
            errorBox.hidden = false;
            code.focus();
            return;
        }
        let session: SessionDetailsData | Record<string, unknown>;
        const contentType = response.headers?.get?.('Content-Type') || '';
        if (contentType.includes('application/x-protobuf') && typeof decodeProtoResponse === 'function' && typeof SessionDetails !== 'undefined') {
            session = (await decodeProtoResponse(response, SessionDetails)) as SessionDetailsData;
        } else {
            session = (await response.json()) as Record<string, unknown>;
        }
        if (current !== sequence || controller.signal.aborted) return;
        active = false;
        resetMFALogin();
        window.dispatchEvent(new CustomEvent('mfaLoginCompleted', {detail: session}));
    } catch (error: unknown) {
        if (current !== sequence || controller.signal.aborted) return;
        if ((error as { name?: string })?.name === 'TimeoutError') resetMFALogin();
        showChallengeError(factor === 'passkey' ? passkeyErrorMessage(error as Error) : t('mfa.unavailable'));
    }
}

form?.addEventListener('submit', event => {
    event.preventDefault();
    if (code.checkValidity()) void runButtonAction(document.getElementById('mfa-login-submit'), () => verifyFactor('totp'));
});
passkey?.addEventListener('click', () => void runButtonAction(passkey, () => verifyFactor('passkey')));
document.getElementById('mfa-login-restart')?.addEventListener('click', () => {
    resetMFALogin();
    document.getElementById('username')?.focus();
});
window.addEventListener('pagehide', resetMFALogin);
