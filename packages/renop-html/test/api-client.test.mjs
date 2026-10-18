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
import test from 'node:test';
import vm from 'node:vm';
import {runButtonAction} from '@renop/ui/button';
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


test('JSON clients preserve public login failures, encode bodies, and retain caller cancellation', async () => {
    const requests = [], logouts = [];
    let status = 200;
    const context = vm.createContext({
        AbortSignal, URLSearchParams, document: {documentElement: {lang: 'ja-JP'}},
        navigator: {languages: ['ja-JP'], language: 'ja-JP'}, location: {protocol: 'https:'},
        logout: reason => logouts.push(reason),
        localizedResponseError: async response => Object.assign(new Error('localized'), {status: response.status}),
        captchaFetch: async (url, options) => {
            requests.push({url, options});
            return {ok: status < 400, status, json: async () => ({saved: true})};
        }
    });
    const source = readSource('../js/api.js');
    vm.runInContext(source.replace(/^import [\s\S]*? from '[^']+';/gm, '').replace(/^export /gm, ''), context);
    const privateClient = context.createJSONClient('/private', 'failed');
    const publicClient = context.createJSONClient('/public', 'failed', {publicRequest: true, timeoutMS: 15000});
    const controller = new AbortController();
    await publicClient('/code', {json: {email: 'alice@example.com'}, signal: controller.signal});
    const options = requests[0].options;
    assert.equal(requests[0].url, '/public/code');
    assert.equal(options.method, 'POST');
    assert.equal(options.credentials, 'include');
    assert.equal(options.cache, 'no-store');
    assert.equal(options.headers['Accept-Language'], 'ja-JP');
    assert.equal(options.headers['Content-Type'], 'application/json');
    assert.deepEqual(JSON.parse(options.body), {email: 'alice@example.com'});
    controller.abort();
    assert.equal(options.signal.aborted, true);
    status = 401;
    await assert.rejects(publicClient('/confirm'), {message: 'localized', status: 401});
    assert.deepEqual(logouts, []);
    status = 403;
    await assert.rejects(privateClient('/permission'), {message: 'localized', status: 403});
    assert.deepEqual(logouts, []);
    status = 204;
    assert.equal(await privateClient('/delete', {method: 'DELETE'}), null);
    status = 401;
    await assert.rejects(privateClient('/expired'), {message: 'Unauthorized'});
    assert.deepEqual(logouts, ['kicked']);
});

test('UI actions suppress double clicks and cancellation success while restoring failed buttons', async () => {
    const alerts = [];
    const context = vm.createContext({
        showAlert: (...args) => alerts.push(args), t: key => key,
        caughtErrorMessage: (_error, key) => key,
        runButtonAction,
    });
    let source = readFileSync(new URL(existsSync(new URL('../js/components/button.ts', import.meta.url)) ? '../js/components/button.ts' : '../js/components/button.js', import.meta.url), 'utf8');
    source = stripTypeScriptTypes(source);
    vm.runInContext(source.replace(/^import [\s\S]*? from '[^']+';/gm, '').replace(/^export /gm, ''), context);
    const button = {disabled: false}, feedback = {errorKey: 'failed', successKey: 'saved'};
    let calls = 0, release;
    const action = () => {
        calls++;
        return new Promise(resolve => {
            release = resolve;
        });
    };
    const pending = context.runUIAction(button, action, feedback);
    await context.runUIAction(button, action, feedback);
    assert.equal(calls, 1);
    assert.equal(button.disabled, true);
    release(false);
    await pending;
    assert.equal(button.disabled, false);
    assert.deepEqual(alerts, []);
    await context.runUIAction(button, () => {
        throw new Error('private runtime details');
    }, feedback);
    assert.deepEqual(alerts, [['failed', 'error']]);
    assert.equal(button.disabled, false);
    await context.runUIAction(button, () => undefined, feedback);
    assert.deepEqual(alerts.at(-1), ['saved', 'success']);
});

test('security retries bind immutable bytes, preserve Headers, and never loop', async () => {
    const requests = [];
    const original = new Uint8Array([1, 2, 3]);
    let proofs = 0;
    const context = vm.createContext({
        AbortSignal, Headers, URLSearchParams,
        document: {documentElement: {lang: 'en-US'}}, navigator: {languages: ['en-US']}, location: {protocol: 'https:'},
        logout: () => assert.fail('a verification challenge must not log out'),
        requestSecurityVerification: async (_url, options) => {
            proofs++;
            assert.deepEqual(Array.from(options.body), [1, 2, 3]);
            return 'one-use-proof';
        },
        captchaFetch: async (_url, options) => {
            requests.push(options);
            original[0] = 99;
            return new Response(null, {status: 428, headers: {'X-Renop-Error-Code': 'SECURITY_VERIFICATION_REQUIRED'}});
        },
    });
    const source = readSource('../js/api.js');
    vm.runInContext(source.replace(/^import [\s\S]*? from '[^']+';/gm, '').replace(/^export /gm, '')
        .replace("const {requestSecurityVerification} = await import('./security-verification.js');", ''), context);
    const headers = new Headers({'Content-Type': 'application/x-protobuf', 'X-Caller': 'kept'});
    const response = await context.apiRequest('/api/auth/profile/api-tokens', {
        method: 'POST',
        headers,
        body: original
    });
    assert.equal(response.status, 428);
    assert.equal(proofs, 1);
    assert.equal(requests.length, 2);
    assert.equal(requests[1].headers['x-caller'], 'kept');
    assert.equal(requests[1].headers['x-renop-security-verification'], 'one-use-proof');
    assert.equal(headers.has('X-Renop-Security-Verification'), false);
    assert.deepEqual(Array.from(requests[1].body), [1, 2, 3]);
    const arrayHeaders = context.withCredentials({headers: [['X-Caller', 'array-header']]});
    assert.equal(arrayHeaders.headers['X-Caller'], 'array-header');
});

test('protobuf login failures retain public semantics and cancelled verification cannot retry', async () => {
    let requests = 0, status = 401;
    const controller = new AbortController();
    const context = vm.createContext({
        AbortSignal, Headers, URLSearchParams,
        document: {documentElement: {lang: 'en-US'}}, navigator: {languages: ['en-US']}, location: {protocol: 'https:'},
        logout: () => assert.fail('protobuf login errors are handled by the login form'),
        requestSecurityVerification: async () => {
            controller.abort();
            return 'cancelled-proof';
        },
        captchaFetch: async () => {
            requests++;
            return new Response(null, {status, headers: {'X-Renop-Error-Code': 'SECURITY_VERIFICATION_REQUIRED'}});
        },
    });
    const source = readSource('../js/api.js');
    vm.runInContext(source.replace(/^import [\s\S]*? from '[^']+';/gm, '').replace(/^export /gm, '')
        .replace("const {requestSecurityVerification} = await import('./security-verification.js');", ''), context);
    const login = await context.sendProto('/api/auth/login', 'POST');
    assert.equal(login.response.status, 401);
    status = 428;
    const mutation = await context.apiRequest('/api/auth/profile/api-tokens', {
        method: 'POST',
        signal: controller.signal
    });
    assert.equal(mutation.status, 428);
    assert.equal(requests, 2);
});
