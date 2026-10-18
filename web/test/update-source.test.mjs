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
import test from 'node:test';
import {assertOfficialUpdateURL, fetchOfficialUpdate} from '../js/lib/update-source.ts';
import {convertBrotliUpdateToZip} from '../js/lib/update-package.ts';

const official = 'https://mvnc.pkg.one/update/renop/stable/v1/renop.br';
const github = 'https://github.com/404Setup/RenoP/releases/download/v1/renop.br';
const asset = 'https://release-assets.githubusercontent.com/asset/renop.br?token=signed%2Fquery';

test('official update sources reject noncanonical URLs and untrusted namespaces', () => {
    assert.equal(assertOfficialUpdateURL(official), official);
    assert.equal(assertOfficialUpdateURL(github), github);
    for (const address of [
        '/update/renop/renop.br', 'http://mvnc.pkg.one/update/renop/renop.br',
        'https://mvnc.pkg.one:443/update/renop/renop.br', 'https://mvnc.pkg.one:8443/update/renop/renop.br',
        'https://user@mvnc.pkg.one/update/renop/renop.br', 'https://mvnc.pkg.one.evil.test/update/renop/renop.br',
        'https://mvnc.pkg.one/update/renop/../renop.br', 'https://mvnc.pkg.one/update/renop/%2e%2e/renop.br',
        'https://mvnc.pkg.one/update/renop/renop.br#fragment', 'https://mvnc.pkg.one/update/other/renop.br',
        'https://github.com/other/RenoP/releases/download/v1/renop.br', asset,
        'https://mvnc.pkg.one\\evil.test/update/renop/renop.br', official + '\n',
    ]) assert.throws(() => assertOfficialUpdateURL(address), /untrusted_update_source/, address);
});

test('GitHub release CDN URLs are accepted only after an official GitHub origin', () => {
    assert.equal(assertOfficialUpdateURL(asset, github), asset);
    assert.equal(assertOfficialUpdateURL(official, official), official);
    assert.throws(() => assertOfficialUpdateURL(asset, official), /untrusted_update_source/);
    assert.throws(() => assertOfficialUpdateURL(github, official), /untrusted_update_source/);
    assert.throws(() => assertOfficialUpdateURL(official, github), /untrusted_update_source/);
    assert.throws(() => assertOfficialUpdateURL('https://evil.test/renop.br', github), /untrusted_update_source/);
});

test('metadata and package fetches enforce redirect policy independently of caller options', async context => {
    const originalFetch = globalThis.fetch;
    context.after(() => {
        globalThis.fetch = originalFetch;
    });
    let responseURL = official;
    let options;
    globalThis.fetch = async (address, requestOptions) => {
        options = requestOptions;
        return {ok: true, url: responseURL, redirected: responseURL !== address};
    };
    await fetchOfficialUpdate(official, {credentials: 'include', redirect: 'follow'});
    assert.equal(options.credentials, 'omit');
    assert.equal(options.redirect, 'error');
    responseURL = asset;
    await fetchOfficialUpdate(github);
    assert.equal(options.redirect, 'follow');
    await assert.rejects(fetchOfficialUpdate(official), /untrusted_update_source/);
    responseURL = 'https://evil.test/renop.br';
    await assert.rejects(fetchOfficialUpdate(github), /untrusted_update_source/);
});

test('conversion rejects untrusted sources before workers start', async () => {
    await assert.rejects(convertBrotliUpdateToZip({
        url: 'https://evil.test/renop.br', size: 1, uncompressedSize: 1,
        executableName: 'renop', filename: 'renop.br', sha256: 'a'.repeat(64),
    }), /untrusted_update_source/);
});
