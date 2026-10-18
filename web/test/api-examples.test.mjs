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

function exampleHarness(writeText) {
    const controls = [];
    const caption = {
        append(...children) {
            controls.push(...children);
        }
    };
    const example = {
        dataset: {}, querySelector(selector) {
            return selector === 'figcaption' ? caption : {textContent: 'POST /api/auth/login\n\n<literal-body>\n'};
        }
    };
    const context = vm.createContext({
        navigator: {clipboard: {writeText}},
        createButton(text, options) {
            return {textContent: text, ...options};
        },
        el(tag, attributes, ...children) {
            return {tag, attributes, children, textContent: ''};
        },
    });
    const sourceUrl = new URL('../js/lib/api-examples.ts', import.meta.url);
    let source = readFileSync(sourceUrl, 'utf8');
    const match = source.match(/export\s+\*\s+from\s+['"]\.\/([^'"]+)['"]/);
    if (match) {
        source = readFileSync(new URL(match[1], sourceUrl), 'utf8');
        if (match[1].endsWith('.ts')) source = stripTypeScriptTypes(source);
    }
    if (sourceUrl.pathname.endsWith('.ts')) source = stripTypeScriptTypes(source);
    source = source.replace(/^import .*;\r?\n/gm, '').replace(/^export /gm, '');
    vm.runInContext(source, context);
    return {
        context, controls, example, root: {
            querySelectorAll() {
                return [example];
            }
        }
    };
}

test('API examples copy exact code only on user action and mount once', async () => {
    const copied = [];
    const harness = exampleHarness(async value => copied.push(value));
    const labels = {copy: 'Copy', copied: 'Copied', failed: 'Failed'};
    harness.context.mountAPIExamples(harness.root, labels);
    harness.context.mountAPIExamples(harness.root, labels);
    assert.equal(harness.controls.length, 1);
    assert.deepEqual(copied, []);
    const [button, status] = harness.controls[0].children;
    await button.onClick();
    assert.deepEqual(copied, ['POST /api/auth/login\n\n<literal-body>\n']);
    assert.equal(status.textContent, 'Copied');
    assert.equal(button.disabled, false);
    assert.equal(status.attributes.role, 'status');
});

test('clipboard rejection provides accessible feedback and restores the control', async () => {
    const harness = exampleHarness(async () => {
        throw new Error('Denied');
    });
    harness.context.mountAPIExamples(harness.root, {copy: 'Copy', copied: 'Copied', failed: 'Select manually'});
    const [button, status] = harness.controls[0].children;
    await button.onClick();
    assert.equal(status.textContent, 'Select manually');
    assert.equal(button.disabled, false);
});
