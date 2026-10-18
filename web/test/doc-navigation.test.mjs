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
import {readdirSync, readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';
import test from 'node:test';
import vm from 'node:vm';
import {documentationCategories, filterDocumentation} from '../js/lib/doc-navigation.ts';

test('API topics include every reference exactly once in every locale', async () => {
    const root = new URL('../content/docs/', import.meta.url);
    for (const locale of readdirSync(root)) {
        const {default: messages} = await import(`../js/i18n/${locale}.js`);
        const docs = readdirSync(new URL(`${locale}/api/`, root)).filter(name => name.endsWith('.md'))
            .map(name => ({slug: `api/${name.slice(0, -3)}`, title: name}));
        const categories = documentationCategories({docs}, 'api', key => {
            assert.ok(messages[key], `${locale}: ${key}`);
            return messages[key];
        });
        assert.equal(categories.length, 5, locale);
        assert.deepEqual(categories.flatMap(category => category.docs).map(doc => doc.slug).sort(), docs.map(doc => doc.slug).sort());
        assert.equal(new Set(categories.flatMap(category => category.docs)).size, docs.length);
        assert.equal(categories[0].docs[0].slug, 'api/README');
    }
});

test('unknown references remain visible and general documentation keeps its categories', () => {
    const doc = {slug: 'api/future'};
    assert.deepEqual(documentationCategories({docs: [doc]}, 'api', key => key), [
        {slug: 'other', name: 'docs.categories', docs: [doc]},
    ]);
    const categories = [{slug: 'getting-started', docs: [{slug: 'getting-started/install'}]}];
    assert.equal(documentationCategories({categories}, 'docs', key => key), categories);
});

test('search matches all words in titles, descriptions and routes without changing the index', () => {
    const categories = [{
        name: 'Identity', docs: [
            {title: 'API tokens', description: 'Create or revoke credentials', slug: 'api/tokens'},
            {title: 'OAuth', description: '授权与撤销', slug: 'api/oauth-server'},
        ]
    }];
    const original = structuredClone(categories);
    assert.equal(filterDocumentation(categories, ' \t '), categories);
    assert.deepEqual(filterDocumentation(categories, 'identity')[0].docs, categories[0].docs);
    assert.deepEqual(filterDocumentation(categories, '  ＡＰＩ   REVOKE  ')[0].docs, [categories[0].docs[0]]);
    assert.deepEqual(filterDocumentation(categories, 'oauth-server 撤销')[0].docs, [categories[0].docs[1]]);
    assert.deepEqual(filterDocumentation(categories, '<script>'), []);
    assert.deepEqual(filterDocumentation(categories, 'tokens missing'), []);
    assert.deepEqual(categories, original);
});

test('API landing shows the topic index and article routes retain their slugs', async () => {
    const sourceUrl = new URL('../js/pages/api.ts', import.meta.url);
    let source = readFileSync(sourceUrl, 'utf8');
    const match = source.match(/export\s+\*\s+from\s+['"]\.\/([^'"]+)['"]/);
    if (match) {
        source = readFileSync(new URL(match[1], sourceUrl), 'utf8');
        if (match[1].endsWith('.ts')) source = stripTypeScriptTypes(source);
    }
    if (sourceUrl.pathname.endsWith('.ts')) source = stripTypeScriptTypes(source);
    source = source.replace(/^import .*;\r?\n/gm, '').replace(/^export /gm, '');
    const calls = [];
    const root = {
        querySelector: () => ({}), replaceChildren() {
        }, append() {
        }
    };
    const context = vm.createContext({
        t: key => key,
        document: {},
        el: () => ({}),
        renderDocs: async options => calls.push(options)
    });
    vm.runInContext(source, context);
    await context.renderAPI({root, params: {}, soft: true});
    await context.renderAPI({root, params: {splat: '/tokens/'}, soft: true});
    assert.deepEqual(calls.map(call => call.params.splat), ['', 'api/tokens']);
    assert.ok(calls.every(call => call.section === 'api' && call.soft));
});
