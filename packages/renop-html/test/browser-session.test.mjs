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
import test from 'node:test';
import {connectBrowserSocket} from './browser-session.mjs';

test('shared browser connection routes replies and events independently', async context => {
    const original = globalThis.WebSocket;
    let socket;
    globalThis.WebSocket = class {
        constructor() {
            socket = this;
            queueMicrotask(() => this.onopen());
        }

        send(message) {
            const request = JSON.parse(message);
            this.requests = [...(this.requests || []), request];
            if (request.method === 'Probe.wait') return;
            queueMicrotask(() => this.onmessage({data: JSON.stringify({id: request.id, result: {ok: true}})}));
        }

        close() {
            this.closed = true;
        }
    };
    context.after(() => {
        globalThis.WebSocket = original;
    });
    const browser = await connectBrowserSocket('ws://127.0.0.1/test');
    try {
        const events = [];
        const remove = browser.onEvent('Fetch.requestPaused', event => events.push(event));
        socket.onmessage({data: JSON.stringify({method: 'Fetch.requestPaused', params: {requestId: 'own-page'}})});
        assert.deepEqual(await browser.call('Page.enable'), {ok: true});
        assert.deepEqual(events, [{requestId: 'own-page'}]);
        remove();
        socket.onmessage({data: JSON.stringify({method: 'Fetch.requestPaused', params: {requestId: 'removed'}})});
        assert.equal(events.length, 1);
        await browser.key('Enter');
        await browser.key('Tab');
        assert.deepEqual(socket.requests.slice(1).map(request => request.params.windowsVirtualKeyCode), [13, 13, 9, 9]);
        await assert.rejects(() => browser.call('Probe.wait', {}, 5), /Browser command timed out: Probe.wait/);
        const late = socket.requests.at(-1);
        socket.onmessage({data: JSON.stringify({id: late.id, result: {late: true}})});
        assert.deepEqual(await browser.call('Page.enable'), {ok: true});
    } finally {
        browser.close();
    }
    assert.equal(socket.closed, true);
});
