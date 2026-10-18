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
import {setTimeout as delay} from 'node:timers/promises';
import {connectBrowserSocket} from '../../../../packages/renop-html/test/browser-session.mjs';

const [endpoint, origin, encodedPaths] = process.argv.slice(2);
assert.ok(['127.0.0.1', 'localhost', '[::1]'].includes(new URL(endpoint).hostname));
assert.equal(new URL(origin).hostname, '127.0.0.1');
const version = await (await fetch(endpoint + '/json/version')).json();
const control = await connectBrowserSocket(version.webSocketDebuggerUrl);
let contextId;
let page;
try {
    contextId = (await control.call('Target.createBrowserContext')).browserContextId;
    const target = await control.call('Target.createTarget', {url: origin, browserContextId: contextId});
    const pages = await (await fetch(endpoint + '/json/list')).json();
    page = await connectBrowserSocket(pages.find(value => value.id === target.targetId).webSocketDebuggerUrl);
    await page.call('Runtime.enable');
    const deadline = Date.now() + 10000;
    while (Date.now() < deadline && !await page.evaluate(`location.origin === ${JSON.stringify(origin)} && document.readyState === 'complete'`)) {
        await delay(50);
    }
    assert.equal(await page.evaluate('location.origin'), origin);
    const expression = `(${async function (paths) {
        const results = [];
        for (const path of paths) {
            const response = await fetch(path, {cache: 'no-store', signal: AbortSignal.timeout(30000)});
            const chunks = [];
            let length = 0;
            const reader = response.body.getReader();
            while (true) {
                const {value, done} = await reader.read();
                if (done) break;
                length += value.length;
                if (length > 1 << 20) {
                    await reader.cancel();
                    throw new Error('The browser probe only accepts small artifacts.');
                }
                chunks.push(value);
            }
            const body = new Uint8Array(length);
            let offset = 0;
            for (const chunk of chunks) {
                body.set(chunk, offset);
                offset += chunk.length;
            }
            const digest = Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256', body)), value => value.toString(16).padStart(2, '0')).join('');
            results.push({status: response.status, bytes: length, digest});
        }
        return results;
    }})(${encodedPaths})`;
    const result = await page.call('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true}, 35000);
    assert.equal(result.exceptionDetails, undefined, JSON.stringify(result.exceptionDetails));
    console.log(JSON.stringify(result.result.value));
} finally {
    page?.close();
    if (contextId) await control.call('Target.disposeBrowserContext', {browserContextId: contextId});
    control.close();
}
