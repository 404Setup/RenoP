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
import {readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';
import test from 'node:test';
import vm from 'node:vm';
import {canonicalPageURL, docURL} from '../js/lib/doc-routes.ts';

test('API links leave general docs and preserve old bookmarks', () => {
    assert.equal(docURL('api/authentication'), '/api/authentication');
    assert.equal(docURL('security/oauth-login'), '/docs/security/oauth-login');
    assert.equal(canonicalPageURL(new URL('https://example.test/docs/api/settings?view=openapi#legal')),
        '/api/settings?view=openapi#legal');
    assert.equal(canonicalPageURL(new URL('https://example.test/docs/api-guide')), '/docs/api-guide');
});

test('navigation during an API render renders the latest URL and cleans up the previous page', async () => {
    const sourceUrl = new URL('../js/router.ts', import.meta.url);
    let source = readFileSync(sourceUrl, 'utf8');
    const match = source.match(/export\s+\*\s+from\s+['"]\.\/([^'"]+)['"]/);
    if (match) {
        source = readFileSync(new URL(match[1], sourceUrl), 'utf8');
        if (match[1].endsWith('.ts')) source = stripTypeScriptTypes(source);
    }
    if (sourceUrl.pathname.endsWith('.ts')) source = stripTypeScriptTypes(source);
    source = source.replace(/^import .*;\r?\n/gm, '').replace(/^export /gm, '');
    const classes = new Set();
    const root = {
        childNodes: [], offsetWidth: 1,
        classList: {
            add: name => classes.add(name),
            remove: name => classes.delete(name),
            toggle: (name, on) => on ? classes.add(name) : classes.delete(name),
        },
        replaceChildren() {
            this.childNodes = [];
        },
        querySelector: () => null,
    };
    let onClick;
    const historyObj = {
        pushState: (_state, _title, path) => {
            context.location = new URL(path, context.location);
        },
        replaceState: (_state, _title, path) => {
            context.location = new URL(path, context.location);
        },
    };
    const context = vm.createContext({
        URL, URLSearchParams, canonicalPageURL, location: new URL('https://example.test/api'),
        history: historyObj,
        document: {
            documentElement: {scrollTop: 0},
            getElementById: id => id === 'page-root' ? root : null,
            querySelectorAll: () => [],
        },
        window: {
            scrollY: 0, addEventListener() {
            }, scrollTo() {
            }, history: historyObj,
        },
        renderNavigation: () => ({tag: 'nav'}),
        renderFooter: () => ({tag: 'footer'}),
        mountApiExamples: () => {
        },
        mountAPIExamples: () => {
        },
        initI18n: async () => {
        },
        t: key => key,
        wait: async () => {
        },
        smoothScrollToTop: () => {
        },
        retriggerClass: () => {
        },
        el: (tag, attrs) => {
            const node = {
                tag, attrs, querySelector: () => null,
                addEventListener: (event, handler) => {
                    if (event === 'click') onClick = handler;
                },
                remove: () => {
                },
            };
            return node;
        },
    });
    vm.runInContext(source, context);
    context.registerRoute('/api', async ({root}) => {
        await new Promise(resolve => setTimeout(resolve, 30));
        root.childNodes.push({tag: 'div', attrs: {id: 'api-content'}});
    });
    context.registerRoute('/docs', async ({root}) => {
        root.childNodes.push({tag: 'div', attrs: {id: 'docs-content'}});
    });
    const initialNav = context.navigate(new URL('https://example.test/api'));
    await new Promise(resolve => setTimeout(resolve, 5));
    const interruptedNav = context.navigate(new URL('https://example.test/docs'));
    await Promise.all([initialNav, interruptedNav]);
    assert.equal(root.childNodes.length, 1);
    assert.equal(root.childNodes[0].attrs.id, 'docs-content');
});
