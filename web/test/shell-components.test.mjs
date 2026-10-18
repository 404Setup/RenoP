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
import {renderHTML} from '../../scripts/render-shell-test.mjs';

test('JS shell components retain unique mount points and native SVG attributes', () => {
    const html = renderHTML(new URL('../index.html', import.meta.url));
    const ids = [...html.matchAll(/\bid="([^"]+)"/g)].map(match => match[1]);
    assert.equal(new Set(ids).size, ids.length);
    for (const id of ['app', 'page-root', 'language-modal', 'footer-copyright']) assert.ok(ids.includes(id), id);
    const raw = readFileSync(new URL('../../packages/renop-ui/src/dom.ts', import.meta.url), 'utf8');
    const source = stripTypeScriptTypes(raw)
        .replace(/^import .*;\r?\n/gm, '').replace(/^export /gm, '');
    const context = vm.createContext({
        document: {
            createElementNS(namespace, tag) {
                return {
                    namespace, tag, attrs: {}, children: [],
                    setAttribute(name, value) {
                        this.attrs[name] = value;
                    },
                    append(...children) {
                        this.children.push(...children);
                    }
                };
            },
        }
    });
    vm.runInContext(source, context);
    const child = context.svg('path', {d: 'M0 0L1 1'});
    const icon = context.svg('svg', {viewBox: '0 0 24 24', width: 16}, child);
    assert.equal(icon.namespace, 'http://www.w3.org/2000/svg');
    assert.equal(icon.attrs.viewBox, '0 0 24 24');
    assert.equal(icon.attrs.width, '16');
    assert.equal(icon.children[0], child);
});
