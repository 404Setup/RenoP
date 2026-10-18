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
    SecurityPasskeyResponse,
    SecurityVerificationRequest,
    SecurityVerificationResponse,
    StatusOk
} from '@renop/proto/security';

function verificationFixture({failShow = false} = {}) {
    const elements = new Map(), events = new Map(), requests = [];
    let destroyed = 0, pendingAction, readyResolve, dialogResolve, dialogOptions;
    const ready = new Promise(resolve => {
        readyResolve = resolve;
    });
    const element = (tag, attributes = {}, ...children) => {
        const handlers = new Map();
        const node = {
            ...attributes, tag, children, value: '', disabled: false,
            setAttribute(name, value) {
                this[name] = value;
            },
            querySelector: () => element('button'),
            addEventListener: (name, handler) => handlers.set(name, handler),
            requestSubmit: () => handlers.get('submit')({
                preventDefault() {
                }
            }),
        };
        if (node.id) elements.set(node.id, node);
        return node;
    };
    const window = {
        location: {pathname: '/user/alice', origin: 'https://renop.test'},
        addEventListener: (name, handler) => events.set(name, handler),
        removeEventListener: name => events.delete(name),
    };
    const context = vm.createContext({
        window, document: {getElementById: identifier => elements.get(identifier)},
        URL, AbortController, AbortSignal, TextEncoder, TextDecoder, DOMException,
        SecurityPasskeyResponse, SecurityVerificationRequest, SecurityVerificationResponse, StatusOk,
        el: element, t: key => key, caughtErrorMessage: error => error.message,
        makeCustomSelect: () => {
            const picker = element('div');
            picker.destroy = () => {
                destroyed++;
            };
            return picker;
        },
        runButtonAction: (button, action) => {
            pendingAction = runButtonAction(button, action);
            return pendingAction;
        },
        RenopDialog: {
            show: async options => {
                dialogOptions = options;
                if (failShow) throw new Error('dialog_failed');
                for (const footer of options.footer) if (footer.id) element('button', {id: footer.id});
                elements.set(options.id, {
                    close: value => {
                        options.onClose();
                        dialogResolve(value);
                    }
                });
                const result = new Promise(resolve => {
                    dialogResolve = resolve;
                });
                readyResolve();
                return result;
            }
        },
    });
    const source = readSource('../js/security-verification.js');
    vm.runInContext(source.replace(/^import [\s\S]*? from '[^']+';\r?\n/gm, '').replace(/^import .*?;\r?\n/gm, '').replace('export async function ', 'async function '), context);
    const begin = options => context.requestSecurityVerification('/api/auth/profile/api-tokens/example/state', options, {
        apiRequest: async () => ({ok: true, json: async () => ({totp_enabled: true})}),
        postProto: async (url, RequestType, body, ResponseType, options) => {
            const encoded = RequestType.encode(body).finish();
            requests.push({url, body: RequestType.decode(encoded), signal: options.signal});
            return {response: {ok: true}, data: {verification_id: 'single-use-proof'}};
        },
    });
    return {
        begin, ready, requests, elements, events,
        destroyed: () => destroyed,
        action: () => pendingAction,
        dialog: () => dialogOptions,
    };
}

test('security verification binds original bytes, clears the code and destroys the factor picker', async () => {
    const fixture = verificationFixture();
    const body = new Uint8Array([1, 2, 3]);
    const pending = fixture.begin({method: 'put', body});
    body[0] = 9;
    await fixture.ready;
    fixture.elements.get('security-verification-code').value = '012345';
    fixture.dialog().footer[1].onClick();
    await fixture.action();
    assert.equal(await pending, 'single-use-proof');
    assert.equal(fixture.requests.length, 1);
    const request = fixture.requests[0];
    assert.equal(request.url, '/api/auth/profile/security/verify');
    assert.equal(request.body.method, 'PUT');
    assert.equal(request.body.path, '/api/auth/profile/api-tokens/example/state');
    assert.equal(request.body.totp_code, '012345');
    assert.deepEqual(Array.from(request.body.request_body), [1, 2, 3]);
    assert.equal(fixture.elements.get('security-verification-code').value, '');
    assert.equal(fixture.elements.get('security-verification-submit').disabled, false);
    assert.equal(fixture.events.size, 0);
    assert.equal(fixture.destroyed(), 1);
});

test('account changes cancel security verification and release all dialog listeners', async () => {
    const fixture = verificationFixture();
    const pending = fixture.begin({method: 'DELETE'});
    await fixture.ready;
    fixture.events.get('authChanged')();
    assert.equal(await pending, null);
    assert.equal(fixture.requests.length, 0);
    assert.equal(fixture.events.size, 0);
    assert.equal(fixture.destroyed(), 1);
});

test('dialog mounting failures release the factor picker and verification guard', async () => {
    const fixture = verificationFixture({failShow: true});
    await assert.rejects(fixture.begin({method: 'DELETE'}), /dialog_failed/);
    assert.equal(fixture.destroyed(), 1);
    assert.equal(fixture.events.size, 0);
    await assert.rejects(fixture.begin({method: 'DELETE'}), /dialog_failed/);
    assert.equal(fixture.destroyed(), 2);
});
