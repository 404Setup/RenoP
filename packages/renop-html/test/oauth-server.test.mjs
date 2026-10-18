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
import * as messages from '@renop/proto/oauth-server';
import {
    applicationMetadata,
    oauthRouteFromPath,
    pendingOAuthAuthorization,
    rememberOAuthAuthorization
} from '../js/oauth-server-model.ts';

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

test('OAuth metadata round-trips through actual deferred snake-case protobuf bindings', () => {
    const metadata = applicationMetadata({
        name: ' Client ',
        description: ' Description ',
        websiteUrl: 'https://client.test',
        privacyUrl: 'https://client.test/privacy',
        redirectUris: 'https://client.test/callback\r\n',
        scopes: ['profile', 'email'],
        publicClient: true
    });
    const result = messages.OAuthClientMetadata.decode(messages.OAuthClientMetadata.encode(metadata).finish());
    assert.equal(result.website_url, 'https://client.test');
    assert.equal(result.privacy_url, 'https://client.test/privacy');
    assert.deepEqual(result.redirect_uris, ['https://client.test/callback']);
    assert.equal(result.public_client, true);
    assert.ok(oauthRouteFromPath('/account/applications'));
    assert.ok(oauthRouteFromPath('/oauth/consent/'));
    assert.equal(oauthRouteFromPath('/oauth/consent/unknown'), false);
});

test('OAuth login resumes public authorization parameters without retaining tokens or consent secrets', () => {
    const values = new Map();
    const storage = {setItem: (key, value) => values.set(key, value), getItem: key => values.get(key)};
    rememberOAuthAuthorization({
        pathname: '/oauth/consent',
        search: '?client_id=client&state=state&code_challenge=challenge'
    }, storage);
    assert.equal(pendingOAuthAuthorization({search: ''}, storage), '?client_id=client&state=state&code_challenge=challenge');
    rememberOAuthAuthorization({
        pathname: '/oauth/consent',
        search: '?client_id=client&state=state&access_token=private&intent=secret'
    }, storage);
    assert.equal(pendingOAuthAuthorization({search: ''}, storage), '?client_id=client&state=state');
    rememberOAuthAuthorization({pathname: '/account/applications', search: '?token=private'}, storage);
    assert.equal(values.size, 1);
    assert.doesNotMatch([...values.values()].join(''), /private|intent|access_token/);
    assert.equal(pendingOAuthAuthorization({search: ''}, null), '');
});

function pageFixture({pending = false} = {}) {
    const events = new Map(), waits = [], requests = [];
    const node = (tag, attributes = {}, ...children) => ({
        tag, ...attributes, children, value: attributes.value || '',
        append(...items) {
            this.children.push(...items);
        }, replaceChildren(...items) {
            this.children = items;
        },
        addEventListener() {
        }, focus() {
        }, reportValidity: () => true,
        querySelector(selector) {
            return find(this, child => child.tag === selector);
        },
    });
    const find = (root, predicate) => {
        for (const child of root.children || []) {
            if (child && typeof child === 'object') {
                if (predicate(child)) return child;
                const result = find(child, predicate);
                if (result) return result;
            }
        }
        return null;
    };
    const container = node('div');
    const window = {
        location: {pathname: '/account/applications', search: ''},
        sessionStorage: {getItem: () => null},
        addEventListener: (name, callback) => events.set(name, callback)
    };
    const context = vm.createContext({
        window,
        document: {getElementById: () => container, querySelector: () => container.querySelector('form')},
        URL,
        URLSearchParams,
        el: node,
        t: key => key,
        messages,
        cachedIsManager: false,
        oauthRouteFromPath,
        applicationMetadata,
        pendingOAuthAuthorization,
        rememberOAuthAuthorization,
        createActionButton: (label, callback, props) => ({
            ...node('button', props, label),
            label,
            callback,
            click: callback
        }),
        responseErrorMessage: async () => 'failed',
        caughtErrorMessage: (err, key) => err?.message || key,
        LocalizedResponseError: Error,
        createIcon: (name, props = {}) => node('span', {class: 'icon', ...props}),
        createUserIdentity: (username) => node('span', {class: 'user-identity'}, username),
        formatTimestamp: value => String(value),
        exitProtectedRouteOnDenial: () => false,
        fetchProto: path => {
            requests.push(path);
            const result = {
                response: {ok: true},
                data: path.includes('review=1')
                    ? {
                        applications: [
                            {
                                id: 'app-approved',
                                owner_id: 'u1',
                                owner_username: 'alice',
                                owner_nickname: 'Alice',
                                approved: {name: 'Approved App', scopes: ['profile']},
                                created_at: 1000
                            },
                            {
                                id: 'app-pending',
                                owner_id: 'u2',
                                owner_username: 'bob',
                                owner_nickname: 'Bob',
                                pending: {name: 'Pending App', scopes: ['profile', 'email']},
                                created_at: 2000
                            }
                        ]
                    }
                    : path.includes('applications')
                        ? {applications: []}
                        : path.includes('grants')
                            ? {grants: []}
                            : {enabled: true}
            };
            return pending ? new Promise(resolve => waits.push(() => resolve(result))) : Promise.resolve(result);
        },
    });
    const source = readSource('../js/oauth-server.js');
    vm.runInContext(
        source
            .replace(/^import [\s\S]*? from '[^']+';\r?\n/gm, '')
            .replace(/^import .*?;\r?\n/gm, '')
            .replace("import('@renop/proto/oauth-server')", 'Promise.resolve(messages)')
            .replace(/export (async )?function /g, '$1function '),
        context
    );
    return {context, container, events, waits, requests, find};
}

test('OAuth page drops stale loads after account changes', async () => {
    const fixture = pageFixture({pending: true});
    const loading = fixture.context.loadOAuthPage();
    await new Promise(resolve => setImmediate(resolve));
    assert.equal(fixture.waits.length, 3);
    fixture.events.get('authChanged')({detail: {isLoggedIn: true, username: 'bob'}});
    fixture.waits.slice(0, 3).forEach(resolve => resolve());
    await loading;
    assert.equal(fixture.find(fixture.container, node => node.label === 'oauthServer.create'), null);
    await new Promise(resolve => setImmediate(resolve));
    assert.equal(fixture.waits.length, 6);
    fixture.waits.slice(3).forEach(resolve => resolve());
    await new Promise(resolve => setImmediate(resolve));
    assert.ok(fixture.find(fixture.container, node => node.label === 'oauthServer.create'));
});

test('OAuth page preserves an application draft when the same view is localized again', async () => {
    const fixture = pageFixture();
    await fixture.context.loadOAuthPage();
    await fixture.find(fixture.container, node => node.label === 'oauthServer.create').callback();
    const input = fixture.find(fixture.container, node => node.name === 'name');
    input.value = 'Unsaved draft';
    await fixture.context.loadOAuthPage();
    assert.equal(input.value, 'Unsaved draft');
    assert.equal(fixture.requests.length, 3);
    fixture.events.get('authChanged')({detail: {isLoggedIn: false}});
    assert.equal(fixture.container.children.length, 0);
});

test('OAuth page exits a denied protected view through the shared boundary', async () => {
    const fixture = pageFixture();
    const statuses = [];
    fixture.context.exitProtectedRouteOnDenial = response => statuses.push(response.status);
    fixture.context.fetchProto = async () => ({response: {ok: false, status: 403}});
    await fixture.context.loadOAuthPage();
    assert.ok(statuses.length > 0);
    assert.ok(statuses.every(status => status === 403));
    assert.ok(fixture.find(fixture.container, node => node.role === 'alert'));
});

test('OAuth page removes review controls when the same account loses management authority and omits OAuth server settings', async () => {
    const fixture = pageFixture();
    fixture.context.cachedIsManager = true;
    await fixture.context.loadOAuthPage();
    fixture.events.get('authChanged')({detail: {isLoggedIn: true, username: 'reviewer', isManager: true}});
    await new Promise(resolve => setImmediate(resolve));
    assert.equal(fixture.requests.some(p => p.includes('/api/settings/oauth-server')), false);
    assert.equal(fixture.find(fixture.container, node => node.label === 'settings.saveBtn'), null);

    const hasText = (node, text) => {
        if (!node || typeof node !== 'object') return false;
        for (const child of node.children || []) {
            if (child === text) return true;
            if (hasText(child, text)) return true;
        }
        return false;
    };
    const pendingSection = fixture.find(fixture.container, node =>
        node.tag === 'section' && hasText(node, 'oauthServer.pending')
    );
    assert.ok(pendingSection);
    assert.ok(hasText(pendingSection, 'Pending App'));
    assert.equal(hasText(pendingSection, 'Approved App'), false, 'pending review must not show approved-only apps');
    assert.ok(hasText(pendingSection, 'bob'), 'pending review must display applicant');

    const allSection = fixture.find(fixture.container, node =>
        node.tag === 'section' && hasText(node, 'oauthServer.allApps')
    );
    assert.ok(allSection, 'admin should see all applications section');
    assert.ok(hasText(allSection, 'Approved App'));
    assert.ok(hasText(allSection, 'Pending App'));

    fixture.context.cachedIsManager = false;
    fixture.events.get('authChanged')({detail: {isLoggedIn: true, username: 'reviewer', isManager: false}});
    await new Promise(resolve => setImmediate(resolve));
    assert.equal(hasText(fixture.container, 'oauthServer.allApps'), false);
    assert.equal(hasText(fixture.container, 'oauthServer.pending'), false);
    assert.ok(fixture.find(fixture.container, node => node.label === 'oauthServer.create'));
});
