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
import {createServer} from 'node:http';
import {readdirSync, readFileSync} from 'node:fs';
import {join} from 'node:path';
import {fileURLToPath} from 'node:url';
import {rolldown} from 'rolldown';
import {APITokenList, APITokenScopes} from '@renop/proto/security';
import {
    DemoInfo,
    FileDetails,
    InstanceStatus,
    LegalMetadata,
    PublicOAuthProviders,
    SessionDetails,
    UnreadCountResponse,
    UserProfilesResponse,
} from '@renop/proto';
import {connectBrowserSocket} from './browser-session.mjs';

async function fixtureAssets() {
    const build = await rolldown({
        input: fileURLToPath(new URL('./fixtures/browser-ui.mjs', import.meta.url)),
        platform: 'browser',
    });
    try {
        const {output} = await build.generate({
            format: 'esm', entryFileNames: 'fixture.js', chunkFileNames: 'chunks/[name]-[hash].js',
        });
        const assets = new Map(output.map(asset => ['/' + asset.fileName, {
            body: asset.type === 'chunk' ? asset.code : asset.source,
            type: asset.fileName.endsWith('.js') ? 'text/javascript' : 'application/octet-stream',
        }]));
        const dist = fileURLToPath(new URL('../dist/', import.meta.url));
        assets.set('/style.css', {body: readFileSync(join(dist, 'css/style.css')), type: 'text/css'});
        for (const filename of readdirSync(join(dist, 'assets/i18n'))) {
            if (filename.endsWith('.pb')) assets.set('/assets/i18n/' + filename, {
                body: readFileSync(join(dist, 'assets/i18n', filename)), type: 'application/x-protobuf',
            });
        }
        return assets;
    } finally {
        await build.close();
    }
}

export async function connectBrowserFixture(endpoint, kind) {
    const target = new URL(endpoint);
    assert.ok(['127.0.0.1', '[::1]'].includes(target.hostname), 'Use a loopback browser debugger.');
    assert.ok(['select', 'token'].includes(kind));
    const assets = await fixtureAssets();
    const replies = new Map([
        ['/api/auth/profile/api-tokens', APITokenList.encode({tokens: [], limit: 50}).finish()],
        ['/api/auth/profile/api-tokens/scopes', APITokenScopes.encode({
            scopes: ['repository:read'], target_kinds: {'repository:read': 'repository'}, target_limit: 128,
        }).finish()],
        ['/api/repositories/details', FileDetails.encode({files: [{name: 'fixture-repository'}]}).finish()],
        ['/api/legal', LegalMetadata.encode({revision: '0'.repeat(64), cookie_banner: false}).finish()],
        ['/api/demo', DemoInfo.encode({enabled: false}).finish()],
        ['/api/auth/me', SessionDetails.encode({access_token: {name: 'browser-fixture'}}).finish()],
        ['/api/auth/oauth/providers', PublicOAuthProviders.encode({providers: []}).finish()],
        ['/api/status/instance', InstanceStatus.encode({version: 'browser-fixture'}).finish()],
        ['/api/repositories/details/', FileDetails.encode({files: []}).finish()],
        ['/api/messages/unread-count', UnreadCountResponse.encode({unread_count: 0}).finish()],
        ['/api/users/profiles', UserProfilesResponse.encode({profiles: [{username: 'browser-fixture'}]}).finish()],
    ]);
    const jsonReplies = new Map([
        ['/api/status/hash', 'browser-fixture'],
        ['/api/users/browser-fixture/profile', {username: 'browser-fixture', display_name: 'Browser fixture'}],
        ['/api/auth/profile/locale', {username: 'browser-fixture', user_id: 'browser-fixture-user', locale: 'en-US'}],
    ]);
    const unexpectedRequests = [];
    const server = createServer((request, response) => {
        const pathname = new URL(request.url, 'http://127.0.0.1').pathname;
        if (request.method !== 'GET' || (pathname.startsWith('/api/') && !replies.has(pathname) && !jsonReplies.has(pathname))) {
            unexpectedRequests.push(request.method + ' ' + pathname);
            response.writeHead(405).end();
        } else if (replies.has(pathname)) {
            response.writeHead(200, {'Content-Type': 'application/x-protobuf'}).end(replies.get(pathname));
        } else if (jsonReplies.has(pathname)) {
            response.writeHead(200, {'Content-Type': 'application/json'}).end(JSON.stringify(jsonReplies.get(pathname)));
        } else if (pathname === '/') {
            response.writeHead(200, {'Content-Type': 'text/html'}).end(`<!doctype html>
                <html lang="en"><meta charset="utf-8"><title>Isolated UI contract</title>
                <link rel="stylesheet" href="/style.css"><body>
                <div id="app" data-title="Isolated UI contract"></div>
                <script>
                window.addEventListener('error', event => { window.fixtureError = event.error?.stack || event.message || 'Module loading failed'; });
                window.addEventListener('unhandledrejection', event => { window.fixtureError = String(event.reason); });
                </script>
                <script type="module" src="/fixture.js"></script></body></html>`);
        } else if (assets.has(pathname)) {
            const asset = assets.get(pathname);
            response.writeHead(200, {'Content-Type': asset.type}).end(asset.body);
        } else response.writeHead(404).end();
    });
    await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
    let control, page, contextId;
    const close = async () => {
        page?.close();
        try {
            if (contextId) await control.call('Target.disposeBrowserContext', {browserContextId: contextId});
        } finally {
            control?.close();
            server.closeAllConnections();
            await new Promise(resolve => server.close(resolve));
        }
        assert.deepEqual(unexpectedRequests, [], 'The UI fixture must not mutate accounts or call unexpected APIs.');
    };
    try {
        const version = await (await fetch(endpoint + '/json/version')).json();
        control = await connectBrowserSocket(version.webSocketDebuggerUrl);
        contextId = (await control.call('Target.createBrowserContext')).browserContextId;
        const created = await control.call('Target.createTarget', {
            url: `http://127.0.0.1:${server.address().port}/?kind=${kind}`, browserContextId: contextId,
        });
        const pages = await (await fetch(endpoint + '/json/list')).json();
        page = await connectBrowserSocket(pages.find(value => value.id === created.targetId).webSocketDebuggerUrl);
        const deadline = Date.now() + 10000;
        do {
            const state = await page.evaluate('({ready: window.fixtureReady, error: window.fixtureError})');
            assert.equal(state.error, undefined, state.error);
            if (state.ready) return {...page, close};
            await new Promise(resolve => setTimeout(resolve, 50));
        } while (Date.now() < deadline);
        throw new Error('The isolated UI fixture did not become ready.');
    } catch (error) {
        try {
            await close();
        } catch (cleanupError) {
            throw new AggregateError([error, cleanupError], 'The UI fixture and its cleanup both failed.');
        }
        throw error;
    }
}
