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
import {readdirSync, readFileSync} from 'node:fs';
import {join} from 'node:path';
import {fileURLToPath} from 'node:url';
import test from 'node:test';

const repository = new URL('../../../', import.meta.url);

test('protobuf exports belong to a standalone package and consumers never import the old UI export', () => {
    const ui = JSON.parse(readFileSync(new URL('packages/renop-ui/package.json', repository), 'utf8'));
    const proto = JSON.parse(readFileSync(new URL('packages/renop-proto/package.json', repository), 'utf8'));
    assert.equal(ui.exports['./proto'], undefined);
    assert.equal(proto.name, '@renop/proto');
    assert.ok(proto.exports['.']);
    assert.ok(proto.exports['./traffic']);
    assert.ok(proto.exports['./i18n']);
    const visit = directory => {
        for (const entry of readdirSync(directory, {withFileTypes: true})) {
            if (['dist', 'node_modules', 'proto'].includes(entry.name)) continue;
            const path = join(directory, entry.name);
            if (entry.isDirectory()) visit(path);
            else if (/\.(js|mjs)$/.test(entry.name) && entry.name !== 'proto-package.test.mjs') {
                const source = readFileSync(path, 'utf8');
                assert.doesNotMatch(source, /['"]@renop\/ui\/proto['"]/, path);
                assert.doesNotMatch(source, /from ['"]\.\.?\/proto\//, path);
            }
        }
    };
    visit(fileURLToPath(new URL('packages/renop-html/js/', repository)));
    visit(fileURLToPath(new URL('web/js/', repository)));
});
