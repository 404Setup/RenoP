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

function approvalPage() {
    const elements = new Map(['login-approval-form', 'login-approval-error', 'login-approval-result',
        'login-approval-allow', 'login-approval-deny'].map(id => [id, {
        hidden: true, disabled: false, textContent: '', addEventListener() {
        }
    }]));
    let resolveRequest;
    let calls = 0;
    const location = {
        hash: '#account=alice&challenge=' + 'a'.repeat(43),
        pathname: '/account/login-approval',
        search: ''
    };
    const source = readSource('../js/login-approval.js')
        .replace(/^import .*;\r?\n/gm, '').replace(/^export /gm, '');
    const module = new Function('document', 'window', 'postProto', 't', 'LoginApprovalRequest',
        `${source}\nreturn {updateLoginApprovalPage, submitApproval};`)(
        {getElementById: id => elements.get(id)},
        {
            location, history: {
                replaceState() {
                    location.hash = '';
                }
            }
        },
        () => {
            calls++;
            return new Promise(resolve => {
                resolveRequest = resolve;
            });
        },
        key => key, {}
    );
    return {
        ...module, elements, location, calls: () => calls,
        resolve: status => resolveRequest({response: {ok: status === 204, status}})
    };
}

test('approval needs an explicit decision and rejects duplicate submissions', async () => {
    const page = approvalPage();
    page.updateLoginApprovalPage(true, true);
    assert.equal(page.calls(), 0);
    const request = page.submitApproval(true);
    await page.submitApproval(false);
    assert.equal(page.calls(), 1);
    page.resolve(204);
    await request;
    assert.equal(page.location.hash, '');
    assert.equal(page.elements.get('login-approval-result').hidden, false);
    assert.equal(page.elements.get('login-approval-allow').disabled, true);
});

test('stale approval replies cannot overwrite a later route', async () => {
    const page = approvalPage();
    page.updateLoginApprovalPage(true, true);
    const request = page.submitApproval(true);
    page.updateLoginApprovalPage(false, false);
    page.location.hash = '#account=bob&challenge=' + 'b'.repeat(43);
    page.updateLoginApprovalPage(true, true);
    page.resolve(204);
    await request;
    assert.equal(page.elements.get('login-approval-result').hidden, true);
    assert.equal(page.elements.get('login-approval-allow').disabled, false);
    assert.match(page.location.hash, /account=bob/);
});
