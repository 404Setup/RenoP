/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import assert from 'node:assert/strict';
import {existsSync, readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';

function readSource(rel) {
    let url = new URL(rel, import.meta.url);
    if (!existsSync(url) && rel.endsWith('.js')) {
        const tsUrl = new URL(rel.replace(/\.js$/, '.ts'), import.meta.url);
        if (existsSync(tsUrl)) url = tsUrl;
    }
    let code = readFileSync(url, 'utf8');
    if (url.pathname.endsWith('.ts')) code = stripTypeScriptTypes(code);
    return code;
}
import test from 'node:test';
import vm from 'node:vm';
import {runButtonAction} from '@renop/ui/button';
import {
    MailReceipt,
    PasswordResetConfirmRequest,
    PasswordResetConfirmResponse,
    PasswordResetRequest,
    PasswordResetStatusResponse,
    protoObjectOptions,
} from '@renop/proto';

test('email recovery gates mail, submits once, polls privately, and clears stale page state', async () => {
    const elements = new Map(), timers = new Map(), requests = [], navigation = [], links = [{hidden: true}];
    let timerID = 0, pagehide, enabled = false, status = 'queued', allowWeak = true, failConfirm = true,
        failPoll = false, delaySend = false, release;
    const field = id => {
        if (!elements.has(id)) elements.set(id, {
            value: '',
            textContent: '',
            disabled: false,
            hidden: false,
            handlers: {},
            focus() {
            },
            reportValidity() {
                return this.value.includes('@');
            },
            addEventListener(name, fn) {
                this.handlers[name] = fn;
            }
        });
        return elements.get(id);
    };
    const form = field('password-reset-form');
    const submit = field('submit');
    form.querySelector = () => submit;
    form.reset = () => {
        for (const element of elements.values()) element.value = '';
    };
    field('password-reset-fields').disabled = true;

    class LocalizedResponseError extends Error {
    }

    const context = vm.createContext({
        console,
        MailReceipt,
        PasswordResetConfirmRequest,
        PasswordResetConfirmResponse,
        PasswordResetRequest,
        PasswordResetStatusResponse,
        protoObjectOptions,
        Uint8Array,
        ArrayBuffer,
        Headers,
        document: {getElementById: field, querySelectorAll: () => links},
        navigator: {languages: ['en-US'], language: 'en-US'}, location: {protocol: 'https:'},
        window: {
            addEventListener: (name, fn) => {
                pagehide = fn;
            }
        },
        URLSearchParams, AbortSignal: {timeout: () => undefined},
        setTimeout: fn => {
            timers.set(++timerID, fn);
            return timerID;
        },
        clearTimeout: id => {
            timers.delete(id);
        },
        t: key => key, LocalizedResponseError,
        responseErrorMessage: async () => 'login.emailCodeInvalid',
        mailStatusLabel: status => 'mail.status.' + status,
        attachPasswordStrength: () => ({
            reset() {
            }
        }),
        getPasswordLengthError: value => value.length < 6 ? 'short' : '',
        confirmWeakPasswordIfNeeded: async () => allowWeak,
        loginReturnTo: () => '/account/reviews',
        navigateToLogin: (path, options) => {
            navigation.push(['login', path, options.replace]);
        },
        logout: async reason => {
            navigation.push(['logout', reason]);
            context.updatePasswordRecoveryPage(false);
        },
        showAlert: () => {
            navigation.push(['success']);
        },
        fetch: async (url, options) => {
            requests.push({url, options});
            assert.equal(options.credentials, 'include');
            assert.equal(options.cache, 'no-store');
            if (url.endsWith('/status')) {
                const protoBuf = PasswordResetStatusResponse.encode({enabled}).finish();
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers({'content-type': 'application/x-protobuf'}),

                    arrayBuffer: async () => protoBuf.buffer.slice(protoBuf.byteOffset, protoBuf.byteOffset + protoBuf.byteLength),
                    json: async () => ({enabled})
                };
            }
            if (url.endsWith('/request')) {
                if (delaySend) await new Promise(resolve => {
                    release = resolve;
                });
                const protoBuf = MailReceipt.encode({id: 'job', ticket: 'private-ticket', status: 'queued'}).finish();
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers({'content-type': 'application/x-protobuf'}),

                    arrayBuffer: async () => protoBuf.buffer.slice(protoBuf.byteOffset, protoBuf.byteOffset + protoBuf.byteLength),
                    json: async () => ({id: 'job', ticket: 'private-ticket', status: 'queued'})
                };
            }
            if (url.endsWith('/confirm')) {
                if (failConfirm) return {
                    ok: false, status: 401,
                    headers: new Headers({'content-type': 'application/x-protobuf'}),
                    arrayBuffer: async () => new ArrayBuffer(0)
                };
                const protoBuf = PasswordResetConfirmResponse.encode({username: 'alice'}).finish();
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers({'content-type': 'application/x-protobuf'}),

                    arrayBuffer: async () => protoBuf.buffer.slice(protoBuf.byteOffset, protoBuf.byteOffset + protoBuf.byteLength),
                    json: async () => ({username: 'alice'})
                };
            }
            assert.equal(url, '/api/auth/mail/job');
            assert.equal(options.headers['X-Renop-Mail-Ticket'], 'private-ticket');
            if (failPoll) throw new Error('network');
            return {
                ok: true, status: 200,
                headers: new Headers({'content-type': 'application/x-protobuf'}),
                arrayBuffer: async () => MailReceipt.encode({id: 'job', status}).finish(),
                json: async () => ({status})
            };
        },
    });
    context.captchaFetch = context.fetch;
    context.document.documentElement = {lang: 'en-US'};
    context.localizedResponseError = async response => new LocalizedResponseError(await context.responseErrorMessage(response), response.status);
    const apiSource = readSource('../js/api.js');
    vm.runInContext(apiSource.replace(/^import\s+[\s\S]*?from\s+['"][^'"]+['"];?/gm, '').replace(/^import\s+[^;]+;?/gm, '').replaceAll('export ', ''), context);
    const action = runButtonAction;
    const pending = [];
    context.runButtonAction = (button, fn) => {
        const promise = action(button, fn);
        pending.push(promise);
        return promise;
    };
    const source = readSource('../js/password-recovery.js');
    vm.runInContext(source.replace(/^import\s+[\s\S]*?from\s+['"][^'"]+['"];?/gm, '').replace(/^import\s+[^;]+;?/gm, '').replaceAll('export ', ''), context);
    const drain = async () => {
        await Promise.all(pending.splice(0));
        await new Promise(resolve => setImmediate(resolve));
    };
    const click = id => field(id).handlers.click();
    const send = () => form.handlers.submit({
        preventDefault() {
        }
    });
    const fill = () => {
        field('password-reset-email').value = 'alice@example.com';
        field('password-reset-code').value = '12345678';
        field('password-reset-password').value = field('password-reset-confirmation').value = 'a valid password';
    };
    context.updatePasswordRecoveryPage(true, true);
    await context.refreshPasswordRecoveryAvailability();
    fill();
    click('password-reset-send');
    send();
    await drain();
    assert.equal(requests.length, 1);
    assert.equal(links[0].hidden, true);
    enabled = true;
    await context.refreshPasswordRecoveryAvailability();
    assert.equal(field('password-reset-fields').disabled, false);
    assert.equal(links[0].hidden, false);
    field('password-reset-confirmation').value = 'different';
    send();
    await drain();
    assert.equal(field('password-reset-error').textContent, 'login.passwordsDoNotMatch');
    fill();
    allowWeak = false;
    send();
    await drain();
    assert.equal(requests.filter(request => request.url.endsWith('/confirm')).length, 0);
    allowWeak = true;
    click('password-reset-send');
    click('password-reset-send');
    await drain();
    assert.equal(requests.filter(request => request.url.endsWith('/request')).length, 1);
    assert.equal(field('password-reset-delivery').textContent, 'mail.status.queued');
    assert.equal(timers.size, 1);
    [...timers.values()][0]();
    await drain();
    assert.equal(timers.size, 1);
    failPoll = true;
    [...timers.values()][0]();
    await drain();
    assert.equal(timers.size, 0);
    assert.equal(field('password-reset-refresh').hidden, false);
    failPoll = false;
    status = 'failed';
    click('password-reset-refresh');
    await drain();
    assert.equal(field('password-reset-delivery').textContent, 'mail.status.failed');
    assert.equal(timers.size, 0);
    send();
    send();
    await drain();
    assert.equal(requests.filter(request => request.url.endsWith('/confirm')).length, 1);
    assert.equal(field('password-reset-error').textContent, 'login.emailCodeInvalid');
    assert.deepEqual(navigation, []);
    failConfirm = false;
    send();
    await drain();
    assert.deepEqual(navigation, [['logout', 'silent'], ['login', '/account/reviews', true], ['success']]);
    assert.equal(field('username').value, 'alice');
    assert.equal(field('password-reset-code').value, '');
    assert.equal(field('password-reset-password').value, '');
    context.updatePasswordRecoveryPage(true, true);
    fill();
    delaySend = true;
    click('password-reset-send');
    await new Promise(resolve => setImmediate(resolve));
    pagehide();
    release();
    await drain();
    assert.equal(field('password-reset-delivery').textContent, '');
    assert.equal(timers.size, 0);
    assert.equal(field('password-reset-email').value, '');
});
