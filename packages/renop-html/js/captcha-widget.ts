/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {captchaLocale} from './captcha-locale.js';

interface CaptchaInitMessage {
    kind: 'renop-captcha-init';
    nonce: string;
    site_key: string;
    language?: string;
    provider: string;
    theme?: string;
    friendly_region?: string;
    action?: string;
}

declare global {
    interface Window {
        renopCaptchaReady?: () => void;
        turnstile?: {
            render: (container: HTMLElement | string, options: Record<string, string | number | boolean | Function | undefined>) => string;
        };
        hcaptcha?: {
            render: (container: HTMLElement | string, options: Record<string, string | number | boolean | Function | undefined>) => string;
        };
        grecaptcha?: {
            ready: (cb: () => void) => void;
            execute: (siteKeyOrId: string, options?: { action?: string }) => Promise<string>;
            render: (container: HTMLElement | string, options: Record<string, string | number | boolean | Function | undefined>) => string;
        };
    }
}

let started = false;

/** Run one provider inside its disposable frame without installing provider code in the application shell. */
window.addEventListener('message', async (event: MessageEvent<CaptchaInitMessage>) => {
    if (started || parent === window || event.source !== parent || event.origin !== location.origin || event.data?.kind !== 'renop-captcha-init') return;
    const options = event.data;
    if (typeof options.nonce !== 'string' || options.nonce.length > 64 || typeof options.site_key !== 'string' || options.site_key.length > 256) return;
    started = true;
    const send = (kind: string, extra: Record<string, string | number | boolean> = {}): void => {
        parent.postMessage({kind, nonce: options.nonce, ...extra}, location.origin);
    };
    const complete = (response: string | null | undefined): void => {
        if (typeof response === 'string' && response.length > 0 && response.length <= 16384) send('renop-captcha-complete', {response});
        else send('renop-captcha-error');
    };
    const failed = (): void => send('renop-captcha-error');
    const expired = (): void => send('renop-captcha-expired');
    const preferredLanguage = options.language || navigator.language || document.documentElement.lang;
    document.documentElement.lang = preferredLanguage;
    document.body.style.cssText = 'margin:0;padding:6px;box-sizing:border-box;min-width:0;background:transparent;display:flex;justify-content:center;align-items:center;min-height:100%;overflow:visible;';
    const widget = document.getElementById('widget');
    if (widget && widget.style) widget.style.cssText = 'display:flex;justify-content:center;align-items:center;width:100%;min-width:0;overflow:visible;';
    const size = options.provider === 'recaptcha_invisible' ? 'invisible' : 'normal';
    const language = captchaLocale(preferredLanguage);
    let lastHeight = 0;
    const isHiddenByDefault = options.provider === 'turnstile' || options.provider === 'recaptcha_invisible' || options.provider === 'recaptcha_v3';
    const observer = new MutationObserver(() => {
        let height = 0;
        for (const child of Array.from(document.querySelectorAll('iframe'))) {
            const rectangle = child.getBoundingClientRect();
            if (rectangle.width && getComputedStyle(child).visibility !== 'hidden') {
                height = Math.max(height, rectangle.height + 12);
                if (rectangle.height > 20) send('renop-captcha-interactive');
            }
        }
        if (widget?.firstElementChild) {
            const rect = widget.firstElementChild.getBoundingClientRect();
            if (rect.height > 0) height = Math.max(height, rect.height + 12);
        }
        if (height === 0) height = isHiddenByDefault ? 0 : 90;
        height = Math.min(900, Math.ceil(height));
        if (height !== lastHeight && height > 0) {
            lastHeight = height;
            send('renop-captcha-size', {height});
        }
    });
    observer.observe(document.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ['style', 'height', 'class']
    });

    /** Load a pinned provider entry point and wait for its supported readiness callback. */
    const load = (src: string, {module = false, callback = false}: {
        module?: boolean;
        callback?: boolean
    } = {}): Promise<void> =>
        new Promise((resolve, reject) => {
            const script = document.createElement('script');
            const timer = setTimeout(() => reject(new Error('Provider load timed out')), 20000);
            const done = (): void => {
                clearTimeout(timer);
                resolve();
            };
            if (callback) window.renopCaptchaReady = done;
            else script.onload = done;
            script.onerror = (): void => {
                clearTimeout(timer);
                reject(new Error('Provider load failed'));
            };
            if (module) script.type = 'module';
            script.src = src;
            document.head.appendChild(script);
        });

    try {
        if (!widget) {
            failed();
            return;
        }
        if (options.provider === 'friendlycaptcha') {
            widget.className = 'frc-captcha';
            Object.assign(widget.dataset, {
                sitekey: options.site_key,
                start: 'auto',
                theme: options.theme,
                apiEndpoint: options.friendly_region || 'global'
            });
            widget.addEventListener('frc:widget.complete', (e: Event) => {
                const custom = e as CustomEvent<{ response?: string }>;
                complete(custom.detail?.response);
            });
            widget.addEventListener('frc:widget.error', failed);
            widget.addEventListener('frc:widget.expire', expired);
            await load('https://cdn.jsdelivr.net/npm/@friendlycaptcha/sdk@1.1.1/site.min.js', {module: true});
        } else if (options.provider === 'turnstile') {
            await load('https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit&onload=renopCaptchaReady', {callback: true});
            window.turnstile?.render(widget, {
                sitekey: options.site_key, action: options.action, theme: options.theme, size,
                language, appearance: 'interaction-only',
                callback: complete, 'error-callback': failed, 'expired-callback': expired,
                'before-interactive-callback': () => send('renop-captcha-interactive')
            });
        } else if (options.provider === 'hcaptcha') {
            await load('https://js.hcaptcha.com/1/api.js?render=explicit&recaptchacompat=off&onload=renopCaptchaReady&hl=' + encodeURIComponent(language), {callback: true});
            window.hcaptcha?.render(widget, {
                sitekey: options.site_key, theme: options.theme, size,
                callback: complete, 'error-callback': failed, 'expired-callback': expired
            });
        } else if (options.provider.startsWith('recaptcha')) {
            const render = options.provider === 'recaptcha_v3' ? options.site_key : 'explicit';
            await load('https://www.google.com/recaptcha/api.js?' + new URLSearchParams({
                render,
                hl: language,
                onload: 'renopCaptchaReady'
            }), {callback: true});
            if (options.provider === 'recaptcha_v3') {
                window.grecaptcha?.ready(() => {
                    window.grecaptcha?.execute(options.site_key, {action: options.action}).then(complete, failed);
                });
            } else {
                const id = window.grecaptcha?.render(widget, {
                    sitekey: options.site_key, theme: options.theme,
                    size: options.provider === 'recaptcha_invisible' ? 'invisible' : size, badge: 'inline',
                    callback: complete, 'error-callback': failed, 'expired-callback': expired
                });
                if (options.provider === 'recaptcha_invisible' && id !== undefined) window.grecaptcha?.execute(id);
            }
        } else failed();
    } catch {
        failed();
    }
});
