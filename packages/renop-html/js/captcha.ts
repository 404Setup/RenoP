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
import {readResponseBytes} from '@renop/ui/response-bytes';
import {CaptchaConfigResponse, CaptchaVerifyRequest, CaptchaVerifyResponse} from '@renop/proto';
import {closeModalWithAnim, openModalWithAnim} from '@renop/ui/modal';
import {t} from './i18n.js';
import {openCookiePreferences, optionalServicesAllowed} from './cookie-consent.js';
import {LocalizedResponseError} from './response-errors.js';
import {createIcon} from '@renop/ui';

export type CaptchaScope =
    | 'password_login'
    | 'registration'
    | 'manual_mail'
    | 'super_team_create'
    | 'domain_create'
    | 'package_create'
    | 'anti_abuse';

export type CaptchaProvider =
    | 'recaptcha_v2'
    | 'recaptcha_invisible'
    | 'recaptcha_v3'
    | 'turnstile'
    | 'hcaptcha'
    | 'friendlycaptcha';

const scopes = new Set<string>([
    'password_login',
    'registration',
    'manual_mail',
    'super_team_create',
    'domain_create',
    'package_create',
    'anti_abuse',
]);

const providers = new Set<string>([
    'recaptcha_v2',
    'recaptcha_invisible',
    'recaptcha_v3',
    'turnstile',
    'hcaptcha',
    'friendlycaptcha',
]);

let queue: Promise<any> = Promise.resolve();
let generation = 0;
let pending = 0;
let activeController: AbortController | undefined;

/** Invalidate queued actions and remove active provider frames when their initiating context is left. */
function cancelChallenges(): void {
    generation++;
    activeController?.abort();
}

for (const event of ['popstate', 'pagehide', 'appNavigation', 'authChanged', 'captchaSettingsChanged']) {
    window.addEventListener(event, cancelChallenges);
}
window.addEventListener('cookiePreferencesChanged', (event: any) => {
    if (!event.detail?.optional && activeController) cancelChallenges();
});

/** Obtain a single-use approval while keeping third-party scripts within a disposable frame. */
async function challenge(scope: string, signal?: AbortSignal | null, epoch?: number): Promise<string> {
    if (epoch !== generation || signal?.aborted) throw new LocalizedResponseError(t('captcha.cancelled'));
    const metadataResponse = await fetch('/api/captcha', {
        credentials: 'include',
        cache: 'no-store',
        signal: AbortSignal.any([AbortSignal.timeout(15000), ...(signal ? [signal] : [])]),
    });
    if (!metadataResponse.ok) throw new LocalizedResponseError(t('captcha.unavailable'));
    const metadataBytes = await readResponseBytes(metadataResponse, ['application/x-protobuf', 'application/protobuf'], 4096);
    const metadata = CaptchaConfigResponse.decode(metadataBytes);
    if (metadata.provider === 'disabled' || !(metadata.scopes as Record<string, boolean>)?.[scope]) return '';
    if (!metadata.provider || !providers.has(metadata.provider) || typeof metadata.site_key !== 'string') throw new LocalizedResponseError(t('captcha.unavailable'));
    if (epoch !== generation || signal?.aborted) throw new LocalizedResponseError(t('captcha.cancelled'));
    const controller = new AbortController();
    activeController = controller;
    const abort = (): void => controller.abort();
    signal?.addEventListener('abort', abort, {once: true});
    const previousFocus = document.activeElement as HTMLElement | null;
    const modal = el('div', {
        class: 'modal captcha-modal',
        role: 'dialog',
        'aria-modal': 'true',
        'aria-labelledby': 'captcha-title',
        style: {display: 'none'},
    });
    const backdrop = el('div', {class: 'modal-backdrop'});
    const modalContent = el('div', {class: 'modal-content modal-glass modal-sm captcha-content'});
    const closeBtn = el('button', {
        type: 'button',
        class: 'close-btn',
        ariaLabel: t('modal.close') || 'Close',
        onclick: abort,
    });
    closeBtn.appendChild(createIcon('close'));
    const header = el('div', {class: 'modal-header'},
        el('h3', {
            class: 'modal-title',
            id: 'captcha-title',
        }, createIcon('compliance'), el('span', {}, t('captcha.title'))),
        closeBtn,
    );
    const isHiddenByDefault = metadata.provider === 'turnstile' || metadata.provider === 'recaptcha_invisible' || metadata.provider === 'recaptcha_v3';
    const status = el('p', {
        role: 'status',
        'aria-live': 'polite',
        class: 'captcha-status',
    }, t(isHiddenByDefault ? 'captcha.verifying' : 'captcha.loading'));
    const host = el('div', {class: 'captcha-widget-host'});
    if (isHiddenByDefault) host.style.display = 'none';

    const preferences = el('button', {
        type: 'button', class: 'action-btn', onclick: () => {
            abort();
            void openCookiePreferences();
        },
    }, t('legal.cookiePreferences'));
    const retry = el('button', {type: 'button', class: 'action-btn primary-btn', hidden: true}, t('offline.retryBtn'));
    const cancel = el('button', {type: 'button', class: 'action-btn', onclick: abort}, t('common.cancel'));
    const footer = el('div', {class: 'modal-footer captcha-actions'}, preferences, retry, cancel);
    const body = el('div', {class: 'modal-body'}, status, host);
    modalContent.append(header, body, footer);
    modal.append(backdrop, modalContent);
    document.body.appendChild(modal);
    openModalWithAnim(modal);

    const onKeydown = (e: KeyboardEvent): void => {
        if (e.key === 'Escape') {
            e.preventDefault();
            abort();
        }
    };
    document.addEventListener('keydown', onKeydown);
    backdrop.addEventListener('click', abort);

    let frame: HTMLIFrameElement | undefined;
    let nonce: string | undefined;
    let frameTimer: ReturnType<typeof setTimeout> | undefined;
    let verifying = false;
    try {
        return await new Promise<string>((resolve, reject) => {
            let settled = false;
            const finish = (proof: string, error?: Error): void => {
                if (settled) return;
                settled = true;
                clearTimeout(timer);
                if (frameTimer) clearTimeout(frameTimer);
                window.removeEventListener('message', onMessage);
                window.removeEventListener('cookiePreferencesChanged', onPreferences);
                if (error) reject(error);
                else resolve(proof);
            };
            const failed = (): void => {
                if (settled) return;
                if (frameTimer) clearTimeout(frameTimer);
                frame?.remove();
                frame = undefined;
                verifying = false;
                host.style.display = 'none';
                status.textContent = t('captcha.failed');
                retry.hidden = false;
            };
            const render = async (): Promise<void> => {
                try {
                    if (frame || verifying || settled) return;
                    if (!await optionalServicesAllowed()) {
                        host.style.display = 'none';
                        status.textContent = t('captcha.consent');
                        return;
                    }
                    if (frame || verifying || settled || controller.signal.aborted) return;
                    retry.hidden = true;
                    if (isHiddenByDefault) {
                        host.style.display = 'none';
                        status.textContent = t('captcha.verifying');
                    } else {
                        host.style.display = '';
                        status.textContent = t('captcha.loading');
                    }
                    nonce = Array.from(crypto.getRandomValues(new Uint8Array(16)), byte => byte.toString(16).padStart(2, '0')).join('');
                    frame = el('iframe', {
                        class: 'captcha-frame',
                        title: t('captcha.title'),
                        src: '/api/captcha/widget',
                        sandbox: 'allow-scripts allow-same-origin allow-forms allow-popups',
                        referrerPolicy: 'same-origin',
                    }) as HTMLIFrameElement;
                    const currentFrame = frame;
                    const currentNonce = nonce;
                    frameTimer = setTimeout(failed, 25000);
                    frame.addEventListener('load', () => {
                        if (frame !== currentFrame || controller.signal.aborted) return;
                        currentFrame.contentWindow?.postMessage({
                            ...metadata, kind: 'renop-captcha-init', nonce: currentNonce,
                            action: 'renop_' + scope, language: document.documentElement.lang,
                            theme: document.documentElement.classList.contains('dark') ? 'dark' : 'light',
                        }, location.origin);
                    }, {once: true});
                    host.replaceChildren(frame);
                } catch {
                    failed();
                }
            };
            const onMessage = async (event: MessageEvent): Promise<void> => {
                const message = event.data;
                if (settled || !frame || event.source !== frame.contentWindow || event.origin !== location.origin || message?.nonce !== nonce) return;
                if (frameTimer) clearTimeout(frameTimer);
                if (message.kind === 'renop-captcha-size') {
                    if (Number.isFinite(message.height) && message.height >= 50 && message.height <= 900) frame.style.height = message.height + 'px';
                } else if (message.kind === 'renop-captcha-interactive') {
                    host.style.display = '';
                    status.textContent = t('captcha.loading');
                } else if (message.kind === 'renop-captcha-error' || message.kind === 'renop-captcha-expired') failed();
                else if (message.kind === 'renop-captcha-complete' && !verifying && typeof message.response === 'string' && message.response.length <= 16384) {
                    verifying = true;
                    host.style.display = 'none';
                    status.textContent = t('captcha.verifying');
                    frame.remove();
                    frame = undefined;
                    try {
                        const response = await fetch('/api/captcha/verify', {
                            method: 'POST',
                            headers: {'Content-Type': 'application/x-protobuf', Accept: 'application/x-protobuf'},
                            credentials: 'include',
                            cache: 'no-store',
                            signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]),
                            body: CaptchaVerifyRequest.encode({
                                scope,
                                provider: metadata.provider,
                                site_key: metadata.site_key,
                                response: message.response,
                            }).finish() as BodyInit,
                        });
                        if (!response.ok) {
                            if (response.status === 409) finish('', new LocalizedResponseError(t('captcha.changed')));
                            else failed();
                            return;
                        }
                        const result = CaptchaVerifyResponse.decode(await readResponseBytes(response, ['application/x-protobuf', 'application/protobuf'], 4096));
                        if (typeof result.proof !== 'string' || result.proof.length > 128 || !result.proof) {
                            failed();
                            return;
                        }
                        if (epoch !== generation || controller.signal.aborted || !await optionalServicesAllowed()) {
                            abort();
                            return;
                        }
                        finish(result.proof);
                    } catch {
                        if (!controller.signal.aborted) failed();
                    }
                }
            };
            const onPreferences = (event: any): void => {
                if (event.detail?.optional) void render();
            };
            const timer = setTimeout(() => finish('', new LocalizedResponseError(t('captcha.failed'))), 300000);
            controller.signal.addEventListener('abort', () => finish('', new LocalizedResponseError(t('captcha.cancelled'))), {once: true});
            retry.addEventListener('click', () => void render());
            window.addEventListener('message', onMessage);
            window.addEventListener('cookiePreferencesChanged', onPreferences);
            void render();
        });
    } finally {
        controller.abort();
        frame?.remove();
        document.removeEventListener('keydown', onKeydown);
        signal?.removeEventListener('abort', abort);
        if (activeController === controller) activeController = undefined;
        if (previousFocus?.isConnected) previousFocus.focus({preventScroll: true});
        closeModalWithAnim(modal, () => {
            modal.remove();
        });
    }
}

/** Return retry headers only for a server denial emitted before its mutation begins. */
export async function captchaHeaders(response: Response, url: string, signal?: AbortSignal | null): Promise<Record<string, string> | null> {
    if (response.status !== 428 || response.headers.get('X-Renop-Error-Code') !== 'captcha_required') return null;
    if (new URL(url, location.href).origin !== location.origin) return null;
    const scope = response.headers.get('X-Renop-Captcha-Scope');
    if (!scope || !scopes.has(scope)) throw new LocalizedResponseError(t('captcha.unavailable'));
    if (pending >= 8) throw new LocalizedResponseError(t('captcha.unavailable'));
    const epoch = generation;
    pending++;
    const task = queue.then(() => challenge(scope, signal, epoch)).finally(() => {
        pending--;
    });
    queue = task.catch(() => {
    });
    const proof = await task;
    if (epoch !== generation || signal?.aborted) throw new LocalizedResponseError(t('captcha.cancelled'));
    return proof ? {'X-Renop-Captcha': proof} : {};
}

/** Retry exactly once after CAPTCHA's explicit pre-mutation denial; other responses are never replayed. */
export async function captchaFetch(url: string, options: RequestInit = {}): Promise<Response> {
    const response = await fetch(url, options);
    if (typeof ReadableStream !== 'undefined' && options.body instanceof ReadableStream) return response;
    let approval: Record<string, string> | null = null;
    try {
        approval = await captchaHeaders(response, url, options.signal);
    } catch (error) {
        await response.body?.cancel().catch(() => {
        });
        throw error;
    }
    if (approval === null) return response;
    await response.body?.cancel().catch(() => {
    });
    const headers = new Headers(options.headers);
    for (const [key, value] of Object.entries(approval)) headers.set(key, value);
    return fetch(url, {...options, headers});
}

/** Acquire a single-use CAPTCHA proof token before an action, or empty string if disabled. */
export async function acquireCaptchaProof(scope: string, signal?: AbortSignal | null): Promise<string> {
    if (!scopes.has(scope)) return '';
    if (pending >= 8) throw new LocalizedResponseError(t('captcha.unavailable'));
    const epoch = generation;
    pending++;
    const task = queue.then(() => challenge(scope, signal, epoch)).finally(() => {
        pending--;
    });
    queue = task.catch(() => {
    });
    const proof = await task;
    if (epoch !== generation || signal?.aborted) throw new LocalizedResponseError(t('captcha.cancelled'));
    return proof || '';
}
