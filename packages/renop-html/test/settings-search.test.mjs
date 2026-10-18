/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

if (typeof globalThis.HTMLElement === 'undefined') {
    globalThis.HTMLElement = class {
    };
}
if (typeof globalThis.customElements === 'undefined') {
    globalThis.customElements = {
        define() {
        }, get() {
        }
    };
}
if (typeof globalThis.document === 'undefined') {
    globalThis.document = {
        createElement: () => ({
            setAttribute() {
            }, appendChild() {
            }, addEventListener() {
            }
        }),
        getElementById: () => null,
    };
}
if (typeof globalThis.window === 'undefined') {
    globalThis.window = {
        addEventListener() {
        }
    };
}

import test from 'node:test';
import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';

const {searchSettings, SETTINGS_SEARCH_ENTRIES} = await import('../js/settings/search.ts');

test('settings search finds matching categories, subcategories, sections, and items', () => {
    const allowed = ['server', 'proxy', 'traffic_limit', 'updater', 'frontend', 'legal', 'about'];

    // 1. Search category/group
    const groupMatches = searchSettings('service', allowed);
    assert.ok(groupMatches.length > 0);
    assert.ok(groupMatches.some(m => m.entry.group === 'service'));

    // 2. Search subcategory/domain
    const domainMatches = searchSettings('traffic', allowed);
    assert.ok(domainMatches.length > 0);
    assert.ok(domainMatches.some(m => m.entry.domain === 'traffic_limit'));

    // 3. Search section in Chinese
    const zhMatches = searchSettings('流量', allowed);
    assert.ok(zhMatches.length > 0);
    assert.ok(zhMatches.some(m => m.entry.domain === 'traffic_limit'));

    // 4. Search specific setting field
    const hostMatches = searchSettings('Host', allowed);
    assert.ok(hostMatches.length > 0);
    assert.ok(hostMatches.some(m => m.entry.title === 'settings.serverHost'));

    // 5. Search version in About
    const versionMatches = searchSettings('version', allowed);
    assert.ok(versionMatches.length > 0);
    assert.ok(versionMatches.some(m => m.entry.domain === 'about'));

    // 6. Non-allowed domains are omitted
    const mailMatches = searchSettings('smtp', allowed);
    assert.equal(mailMatches.length, 0);

    // 7. Empty query returns empty array
    assert.deepEqual(searchSettings('', allowed), []);
    assert.deepEqual(searchSettings('   ', allowed), []);
});

test('all settings search entries reference existing i18n keys', async () => {
    const {scanI18nCatalog} = await import('../scripts/i18n-catalog.mjs');
    const i18nDir = fileURLToPath(new URL('../../renop-i18n/js/i18n', import.meta.url));
    const scan = await scanI18nCatalog({i18nDir});
    const enKeys = new Set();
    for (const desc of scan.fragmentsByLocale.get('en-US').values()) {
        for (const k of desc.keys) enKeys.add(k);
    }
    const missing = [];
    for (const entry of SETTINGS_SEARCH_ENTRIES) {
        for (const prop of ['groupLabel', 'domainLabel', 'section', 'sectionDesc', 'title', 'desc']) {
            const key = entry[prop];
            if (key && !enKeys.has(key)) {
                missing.push({domain: entry.domain, prop, key});
            }
        }
    }
    assert.deepEqual(missing, [], `Missing i18n keys in SETTINGS_SEARCH_ENTRIES: ${JSON.stringify(missing)}`);
});

