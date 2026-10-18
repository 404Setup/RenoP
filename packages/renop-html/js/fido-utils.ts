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

export interface RequestCredentialControls {
    signal?: AbortSignal;
    button?: HTMLElement;
}

export interface PasskeyAssertionOptions {
    publicKey: {
        challenge: string;
        timeout?: number | string;
        userVerification?: UserVerificationRequirement;
        allowCredentials?: Array<{
            id: string;
            type: PublicKeyCredentialType;
            transports?: AuthenticatorTransport[];
        }>;
        rpId?: string;
        [key: string]: string | number | boolean | object | undefined;
    };
}

export interface PasskeyRegistrationOptions {
    publicKey: {
        challenge: string;
        timeout?: number | string;
        rp?: PublicKeyCredentialRpEntity;
        user: {
            id: string;
            name?: string;
            displayName?: string;
        };
        pubKeyCredParams?: PublicKeyCredentialParameters[];
        authenticatorSelection?: AuthenticatorSelectionCriteria;
        excludeCredentials?: Array<{
            id: string;
            type: PublicKeyCredentialType;
            transports?: AuthenticatorTransport[];
        }>;
        attestation?: AttestationConveyancePreference;
        [key: string]: string | number | boolean | object | undefined;
    };
}

export interface PasskeyAssertionResult {
    id: string;
    rawId: string;
    type: string;
    response: {
        authenticatorData: string;
        clientDataJSON: string;
        signature: string;
        userHandle: string | null;
    };
}

export interface PasskeyRegistrationResult {
    id: string;
    rawId: string;
    type: string;
    response: {
        attestationObject: string;
        clientDataJSON: string;
    };
}

/**
 * Convert base64 / base64url string to ArrayBuffer.
 */
export function base64urlToBuffer(base64url: string | null | undefined): ArrayBuffer {
    if (!base64url) return new Uint8Array(0).buffer as ArrayBuffer;
    let base64 = String(base64url).replace(/-/g, '+').replace(/_/g, '/');
    while (base64.length % 4 !== 0) {
        base64 += '=';
    }
    const binary = atob(base64);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
        bytes[i] = binary.charCodeAt(i);
    }
    return bytes.buffer as ArrayBuffer;
}

/**
 * Convert ArrayBuffer / Uint8Array to base64url string.
 */
export function bufferToBase64url(buffer: ArrayBuffer | Uint8Array | null | undefined): string {
    if (!buffer) return '';
    const bytes = new Uint8Array(buffer);
    let binary = '';
    for (let i = 0; i < bytes.byteLength; i++) {
        binary += String.fromCharCode(bytes[i]);
    }
    const base64 = btoa(binary);
    return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=/g, '');
}

/** Map browser failures to safe, localized messages. */
export function passkeyErrorMessage(error: Error | { name?: string } | null | undefined): string {
    const keys: Record<string, string> = {
        TimeoutError: 'fido.timeout',
        NotAllowedError: 'fido.cancelled',
        AbortError: 'fido.cancelled',
        InvalidStateError: 'fido.alreadyRegistered',
        NotSupportedError: 'login.fidoUnsupported',
        SecurityError: 'fido.insecure',
        ConstraintError: 'fido.verificationUnavailable',
    };
    const errName = error?.name || '';
    return t(keys[errName] || 'login.fidoFailed');
}

/** Bound the native prompt even when a browser ignores its timeout or abort signal. */
async function requestCredential(
    method: 'get' | 'create',
    publicKey: Record<string, string | number | boolean | object | undefined>,
    {signal, button}: RequestCredentialControls = {}
): Promise<PublicKeyCredential> {
    if (!window.PublicKeyCredential || !navigator.credentials?.[method]) throw new DOMException('', 'NotSupportedError');
    if (window.isSecureContext === false) throw new DOMException('', 'SecurityError');
    const timeout = Math.min(Number(publicKey.timeout) > 0 ? Number(publicKey.timeout) : 60000, 60000);
    const expires = Date.now() + timeout;
    const controller = new AbortController();
    const cancel = (): void => controller.abort(new DOMException('', 'AbortError'));
    const original = button ? [...button.childNodes] : [];
    const busy = button?.getAttribute('aria-busy') ?? null;
    const update = (): void => {
        button?.replaceChildren(t('fido.waiting', {seconds: Math.max(0, Math.ceil((expires - Date.now()) / 1000))}));
    };
    const timer = setTimeout(() => controller.abort(new DOMException('', 'TimeoutError')), timeout);
    const countdown = button ? setInterval(update, 1000) : undefined;
    let rejectAbort: (() => void) | undefined;
    try {
        button?.setAttribute('aria-busy', 'true');
        update();
        signal?.addEventListener('abort', cancel, {once: true});
        window.addEventListener('pagehide', cancel);
        window.addEventListener('popstate', cancel);
        if (signal?.aborted) cancel();
        controller.signal.throwIfAborted();
        const aborted = new Promise<PublicKeyCredential>((_, reject) => {
            rejectAbort = () => reject(controller.signal.reason);
            controller.signal.addEventListener('abort', rejectAbort, {once: true});
        });
        const options = {publicKey: {...publicKey, timeout}, signal: controller.signal};
        const credential = await Promise.race([
            (method === 'create'
                ? navigator.credentials.create(options as CredentialCreationOptions)
                : navigator.credentials.get(options as CredentialRequestOptions)) as Promise<PublicKeyCredential | null>,
            aborted,
        ]);
        controller.signal.throwIfAborted();
        if (Date.now() >= expires) throw new DOMException('', 'TimeoutError');
        if (!credential) throw new DOMException('', 'NotAllowedError');
        const fields = method === 'get' ? ['authenticatorData', 'clientDataJSON', 'signature'] : ['attestationObject', 'clientDataJSON'];
        const resp = credential.response as AuthenticatorResponse & Record<string, ArrayBuffer | undefined>;
        if (credential.type !== 'public-key' || !credential.id || !credential.rawId?.byteLength ||
            fields.some(field => !(resp[field]?.byteLength))) throw new DOMException('', 'DataError');
        return credential;
    } finally {
        clearTimeout(timer);
        if (countdown !== undefined) clearInterval(countdown);
        signal?.removeEventListener('abort', cancel);
        window.removeEventListener('pagehide', cancel);
        window.removeEventListener('popstate', cancel);
        if (rejectAbort) controller.signal.removeEventListener('abort', rejectAbort);
        controller.abort();
        if (button) {
            button.replaceChildren(...original);
            if (busy === null) button.removeAttribute('aria-busy');
            else button.setAttribute('aria-busy', busy);
        }
    }
}

/** Request a Passkey assertion using the server's verification policy. */
export async function requestPasskeyAssertion(
    options: PasskeyAssertionOptions,
    controls?: RequestCredentialControls
): Promise<PasskeyAssertionResult> {
    if (!options?.publicKey?.challenge) throw new DOMException('', 'DataError');
    const publicKey: Record<string, string | number | boolean | object | undefined> = {
        ...options.publicKey,
        challenge: base64urlToBuffer(options.publicKey.challenge),
    };
    if (options.publicKey.allowCredentials?.length) {
        publicKey.allowCredentials = options.publicKey.allowCredentials.map(credential => ({
            ...credential,
            id: base64urlToBuffer(credential.id)
        }));
    } else {
        delete publicKey.allowCredentials;
    }
    publicKey.userVerification = (publicKey.userVerification as string) || 'preferred';
    const assertion = await requestCredential('get', publicKey, controls);
    const response = assertion.response as AuthenticatorAssertionResponse;
    return {
        id: assertion.id,
        rawId: bufferToBase64url(assertion.rawId),
        type: assertion.type,
        response: {
            authenticatorData: bufferToBase64url(response.authenticatorData),
            clientDataJSON: bufferToBase64url(response.clientDataJSON),
            signature: bufferToBase64url(response.signature),
            userHandle: response.userHandle ? bufferToBase64url(response.userHandle) : null,
        },
    };
}

/** Register a Passkey with the same bounded prompt as authentication. */
export async function requestPasskeyRegistration(
    options: PasskeyRegistrationOptions,
    controls?: RequestCredentialControls
): Promise<PasskeyRegistrationResult> {
    if (!options?.publicKey?.challenge || !options.publicKey.user?.id) throw new DOMException('', 'DataError');
    const authSelection = {...(options.publicKey.authenticatorSelection || {})};
    delete (authSelection as { authenticatorAttachment?: string }).authenticatorAttachment;
    authSelection.userVerification = authSelection.userVerification || 'preferred';
    authSelection.residentKey = authSelection.residentKey || 'preferred';

    const publicKey: Record<string, string | number | boolean | object | undefined> = {
        ...options.publicKey,
        challenge: base64urlToBuffer(options.publicKey.challenge),
        user: {...options.publicKey.user, id: base64urlToBuffer(options.publicKey.user.id)},
        authenticatorSelection: authSelection,
    };
    if (options.publicKey.excludeCredentials?.length) {
        publicKey.excludeCredentials = options.publicKey.excludeCredentials.map(credential => ({
            ...credential,
            id: base64urlToBuffer(credential.id)
        }));
    } else {
        delete publicKey.excludeCredentials;
    }
    const credential = await requestCredential('create', publicKey, controls);
    const response = credential.response as AuthenticatorAttestationResponse;
    return {
        id: credential.id,
        rawId: bufferToBase64url(credential.rawId),
        type: credential.type,
        response: {
            attestationObject: bufferToBase64url(response.attestationObject),
            clientDataJSON: bufferToBase64url(response.clientDataJSON),
        },
    };
}
