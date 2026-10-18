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
import test from 'node:test';
import vm from 'node:vm';

function gesture() {
    const timers = new Map();
    const listeners = new Map();
    let timerSequence = 0, opened = 0;
    const context = vm.createContext({
        WeakMap, setTimeout: callback => {
            timers.set(++timerSequence, callback);
            return timerSequence;
        },
        clearTimeout: timer => timers.delete(timer), showOfflineUpdateModal: () => {
            opened++;
        }
    });
    const source = readSource('../js/offline-update-button.js')
        .replace(/^import .*;\r?\n/gm, '').replaceAll('export ', '');
    vm.runInContext(source, context);
    const button = {
        isConnected: true, disabled: false, classList: {
            add() {
            }, remove() {
            }
        },
        addEventListener: (name, callback) => listeners.set(name, callback)
    };
    context.bindOfflineUpdateButton(button);
    return {button, listeners, timers, opened: () => opened};
}

test('long press opens offline update and consumes only its synthetic click', () => {
    const state = gesture();
    state.listeners.get('pointerdown')({button: 0, isPrimary: true});
    assert.equal(state.timers.size, 1);
    state.timers.values().next().value();
    assert.equal(state.opened(), 1);
    let prevented = 0, stopped = 0;
    state.listeners.get('click')({preventDefault: () => prevented++, stopImmediatePropagation: () => stopped++});
    assert.equal(prevented, 1);
    assert.equal(stopped, 1);
    state.listeners.get('click')({preventDefault: () => prevented++, stopImmediatePropagation: () => stopped++});
    assert.equal(prevented, 1);
});

test('short presses, cancellation, disabled buttons and detached views never open offline update', () => {
    for (const cancellation of ['pointerup', 'pointerleave', 'pointercancel', 'blur']) {
        const state = gesture();
        state.listeners.get('pointerdown')({button: 0});
        state.listeners.get(cancellation)();
        assert.equal(state.timers.size, 0);
        assert.equal(state.opened(), 0);
    }
    const state = gesture();
    state.button.disabled = true;
    state.listeners.get('pointerdown')({button: 0});
    assert.equal(state.timers.size, 0);
    state.button.disabled = false;
    state.listeners.get('pointerdown')({button: 0});
    state.button.isConnected = false;
    state.timers.values().next().value();
    assert.equal(state.opened(), 0);
});
