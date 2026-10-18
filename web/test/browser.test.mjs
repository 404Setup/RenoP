/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {existsSync, readdirSync, readFileSync, writeFileSync} from 'node:fs';
import {extname, join, resolve, sep} from 'node:path';
import {fileURLToPath} from 'node:url';
import {setTimeout as delay} from 'node:timers/promises';
import test from 'node:test';
import {connectBrowserSocket} from '../../packages/renop-html/test/browser-session.mjs';

const endpoint = process.env.RENOP_TEST_WEB_BROWSER_CDP;
const root = resolve(fileURLToPath(new URL('../dist/', import.meta.url)));
const types = {
    '.html': 'text/html',
    '.js': 'text/javascript',
    '.css': 'text/css',
    '.json': 'application/json',
    '.pb': 'application/x-protobuf',
    '.md': 'text/markdown',
    '.svg': 'image/svg+xml',
    '.webp': 'image/webp'
};

test('built website supports localized API navigation, search, bookmarks and mobile controls', {
    skip: !endpoint, timeout: 120000,
}, async () => {
    assert.ok(['127.0.0.1', 'localhost', '[::1]'].includes(new URL(endpoint).hostname), 'Use a loopback CDP endpoint.');
    assert.ok(existsSync(join(root, 'index.html')), 'Build the website before browser contracts.');
    const server = createServer((request, response) => {
        const pathname = decodeURIComponent(new URL(request.url, 'http://localhost').pathname);
        let file = resolve(root, `.${pathname}`);
        if (file !== root && !file.startsWith(root + sep)) return response.writeHead(404).end();
        if (!extname(file)) file = join(root, 'index.html');
        if (!existsSync(file)) return response.writeHead(404).end();
        response.writeHead(200, {'Content-Type': types[extname(file)] || 'application/octet-stream'});
        response.end(readFileSync(file));
    });
    await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
    const origin = `http://127.0.0.1:${server.address().port}`;
    let control;
    let browser;
    let contextId;
    try {
        const version = await (await fetch(endpoint + '/json/version')).json();
        control = await connectBrowserSocket(version.webSocketDebuggerUrl);
        contextId = (await control.call('Target.createBrowserContext')).browserContextId;
        const targetId = (await control.call('Target.createTarget', {
            url: 'about:blank',
            browserContextId: contextId
        })).targetId;
        const pages = await (await fetch(endpoint + '/json/list')).json();
        browser = await connectBrowserSocket(pages.find(page => page.id === targetId).webSocketDebuggerUrl);
        const exceptions = [];
        browser.onEvent('Runtime.exceptionThrown', event => exceptions.push(event.exceptionDetails));
        browser.onEvent('Fetch.requestPaused', event => {
            const method = event.request.url.startsWith(origin + '/') ? 'Fetch.continueRequest' : 'Fetch.failRequest';
            const params = {requestId: event.requestId};
            if (method === 'Fetch.failRequest') params.errorReason = 'Aborted';
            browser.call(method, params).catch(() => {
            });
        });
        await browser.call('Runtime.enable');
        await browser.call('Page.enable');
        await browser.call('Fetch.enable', {patterns: [{urlPattern: '*', requestStage: 'Request'}]});
        const waitFor = async expression => {
            const deadline = Date.now() + 10000;
            while (Date.now() < deadline) {
                if (await browser.evaluate(expression)) return;
                await delay(50);
            }
            assert.fail(`Page did not reach expected state: ${expression}`);
        };
        const navigate = async (path, expression) => {
            await browser.call('Page.navigate', {url: origin + path});
            await waitFor(expression);
        };
        const setQuery = value => browser.evaluate(`(() => { const input = document.getElementById('docs-index-search'); input.value = ${JSON.stringify(value)}; input.dispatchEvent(new Event('input', {bubbles: true})); })()`);
        const screenshot = async name => {
            if (!process.env.RENOP_TEST_WEB_SCREENSHOT_DIR) return;
            await delay(350);
            const result = await browser.call('Page.captureScreenshot', {format: 'png'});
            writeFileSync(join(process.env.RENOP_TEST_WEB_SCREENSHOT_DIR, name + '.png'), Buffer.from(result.data, 'base64'));
        };
        await browser.call('Emulation.setDeviceMetricsOverride', {
            width: 1440,
            height: 1000,
            deviceScaleFactor: 1,
            mobile: false
        });
        await browser.call('Emulation.setEmulatedMedia', {
            features: [{
                name: 'prefers-reduced-motion',
                value: 'reduce'
            }]
        });
        const locales = readdirSync(new URL('../js/i18n/', import.meta.url)).filter(name => name.endsWith('.js') && name !== 'catalog.generated.js');
        for (const name of locales) {
            const locale = name.slice(0, -3);
            const {default: messages} = await import(`../js/i18n/${name}`);
            const script = await browser.call('Page.addScriptToEvaluateOnNewDocument', {source: `localStorage.setItem('renop_web_language', ${JSON.stringify(locale)});`});
            await navigate('/api', "document.querySelectorAll('.docs-index-cat').length === 5");
            assert.equal(await browser.evaluate("document.querySelector('#page-root h1').textContent"), messages['api.title']);
            assert.ok((await browser.evaluate('document.title')).includes(messages['api.title']));
            assert.equal(await browser.evaluate("document.querySelectorAll('.docs-index-results a').length"), 23);
            assert.equal(await browser.evaluate("document.querySelector('label[for=docs-index-search]').textContent"), messages['docs.search']);
            await setQuery('oauth-server');
            assert.deepEqual(await browser.evaluate("Array.from(document.querySelectorAll('.docs-index-results a'), link => link.getAttribute('href'))"), ['/api/oauth-server']);
            await setQuery('<img src=x onerror=alert(1)>');
            assert.equal(await browser.evaluate("document.querySelector('[role=status]').hidden"), false);
            assert.equal(await browser.evaluate("document.querySelector('.docs-index-list img')"), null);
            await setQuery('');
            if (locale === 'en-US') await screenshot('api-desktop');
            await browser.evaluate("document.querySelector('.docs-index-results a[href=\"/api/tokens\"]').click()");
            await waitFor("location.pathname === '/api/tokens' && Boolean(document.querySelector('.docs-article'))");
            assert.ok((await browser.evaluate("document.querySelector('.docs-article').textContent")).includes('application/x-protobuf'));
            await navigate('/docs/api/oauth-server?source=bookmark', "location.pathname === '/api/oauth-server' && Boolean(document.querySelector('.docs-article'))");
            assert.equal(await browser.evaluate('location.search'), '?source=bookmark');
            await navigate('/docs', "Boolean(document.getElementById('docs-index-search'))");
            assert.equal(await browser.evaluate("document.querySelectorAll('.docs-index-results a[href^=\"/api\"]').length"), 0);
            assert.equal(await browser.evaluate("document.querySelector('#page-root h1').textContent"), messages['docs.title']);
            await navigate('/', "Boolean(document.querySelector('.home-screenshot'))");
            assert.equal(await browser.evaluate("document.querySelector('.home-screenshot').alt"), messages['home.screenshotAlt']);
            if (locale === 'en-US') await screenshot('home-desktop');
            await browser.call('Page.removeScriptToEvaluateOnNewDocument', {identifier: script.identifier});
        }
        await browser.call('Emulation.setDeviceMetricsOverride', {
            width: 390,
            height: 844,
            deviceScaleFactor: 1,
            mobile: true
        });
        await navigate('/api', "Boolean(document.querySelector('.docs-sidebar-toggle'))");
        assert.equal(await browser.evaluate("document.querySelector('.docs-sidebar-toggle').getAttribute('aria-expanded')"), 'false');
        assert.equal(await browser.evaluate("document.querySelector('.docs-sidebar-toggle').focus(); document.activeElement.className"), 'docs-sidebar-toggle');
        await browser.key('Enter');
        await waitFor("document.querySelector('.docs-sidebar-toggle').getAttribute('aria-expanded') === 'true'");
        await browser.key('Enter');
        await waitFor("document.querySelector('.docs-sidebar-toggle').getAttribute('aria-expanded') === 'false'");
        await browser.evaluate("document.getElementById('docs-index-search').focus()");
        await browser.key('Tab');
        assert.ok((await browser.evaluate('document.activeElement.pathname')).startsWith('/api/'));
        assert.equal(await browser.evaluate('document.documentElement.scrollWidth <= innerWidth'), true);
        await screenshot('api-mobile');
        assert.deepEqual(exceptions, [], 'No uncaught browser errors.');
    } finally {
        browser?.close();
        if (contextId) await control.call('Target.disposeBrowserContext', {browserContextId: contextId});
        control?.close();
        server.closeAllConnections();
        await new Promise(resolve => server.close(resolve));
    }
});
