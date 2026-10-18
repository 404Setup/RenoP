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
import {readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';
import test from 'node:test';
import vm from 'node:vm';

function loadThemeModule({systemDark = false, storedMode = null} = {}) {
    const raw = readFileSync(new URL('../../renop-ui/src/theme.ts', import.meta.url), 'utf8');
    const source = stripTypeScriptTypes(raw)
        .replace(/^import .*;\r?\n/gm, '')
        .replace(/^export\s+/gm, '');

    const listeners = new Map();
    const rootClasses = new Set();
    const rootDataset = {};
    const buttonListeners = new Map();
    const buttonClasses = new Set();
    const buttonAttrs = new Map();
    const storage = new Map();
    if (storedMode !== null) storage.set('theme-mode', storedMode);

    let prefersDark = systemDark;
    const mediaListeners = new Set();
    const scheduled = [];
    const appended = [];

    const buttonEl = {
        id: 'theme-toggle',
        dataset: {},
        title: '',
        classList: {
            add: c => buttonClasses.add(c),
            remove: c => buttonClasses.delete(c),
            contains: c => buttonClasses.has(c),
        },
        setAttribute: (k, v) => buttonAttrs.set(k, v),
        getAttribute: k => buttonAttrs.get(k) || null,
        addEventListener: (ev, fn) => {
            if (!buttonListeners.has(ev)) buttonListeners.set(ev, []);
            buttonListeners.get(ev).push(fn);
        },
        getBoundingClientRect: () => ({left: 100, top: 20, width: 32, height: 32}),
        offsetWidth: 32,
    };

    const metaAttrs = new Map();
    const metaEl = {setAttribute: (k, v) => metaAttrs.set(k, v)};

    const ctx = vm.createContext({
        localStorage: {
            getItem: k => (storage.has(k) ? storage.get(k) : null),
            setItem: (k, v) => storage.set(k, String(v)),
        },
        document: {
            documentElement: {
                dataset: rootDataset,
                classList: {
                    toggle: (c, force) => (force ? rootClasses.add(c) : rootClasses.delete(c)),
                    contains: c => rootClasses.has(c),
                },
            },
            head: {
                querySelector: () => metaEl,
                prepend: () => {},
            },
            body: {
                append: node => appended.push(node),
            },
            getElementById: id => (id === 'theme-toggle' ? buttonEl : null),
            querySelector: sel => (sel === '#theme-toggle' ? buttonEl : null),
        },
        window: {
            matchMedia: () => ({
                get matches() {
                    return prefersDark;
                },
                addEventListener: (_ev, fn) => mediaListeners.add(fn),
            }),
            dispatchEvent: ev => {
                for (const fn of listeners.get(ev.type) || []) fn(ev);
            },
            addEventListener: (type, fn) => {
                if (!listeners.has(type)) listeners.set(type, []);
                listeners.get(type).push(fn);
            },
        },
        CustomEvent: class CustomEvent {
            constructor(type, init = {}) {
                this.type = type;
                this.detail = init.detail;
            }
        },
        getComputedStyle: () => ({backgroundColor: ''}),
        el: (tag, attrs = {}) => ({tag, attrs, style: {}, remove() {}}),
        css: (node, styles) => {
            Object.assign(node.style, styles);
            return node;
        },
        setTimeout: (fn, ms) => {
            scheduled.push({fn, ms});
            return scheduled.length;
        },
    });

    vm.runInContext(source, ctx);
    return {
        ctx,
        rootClasses,
        rootDataset,
        buttonClasses,
        buttonAttrs,
        storage,
        appended,
        scheduled,
        clickButton: () => {
            for (const fn of buttonListeners.get('click') || []) fn();
        },
        setSystemDark: next => {
            prefersDark = next;
            for (const fn of mediaListeners) fn({matches: next});
        },
        flushTimers: () => {
            while (scheduled.length > 0) {
                const job = scheduled.shift();
                job.fn();
            }
        },
    };
}

test('theme toggle cycles Auto -> Light -> Night -> Auto and auto-detects OS color scheme with transition animation', () => {
    const env = loadThemeModule({systemDark: false, storedMode: null});
    env.ctx.initTheme();

    assert.equal(env.rootDataset.themeMode, 'auto');
    assert.equal(env.rootClasses.has('light'), true);
    assert.equal(env.rootClasses.has('dark'), false);

    // OS switches to dark while in Auto mode -> plays ripple + icon spin animation and switches theme.
    env.setSystemDark(true);
    assert.equal(env.buttonClasses.has('theme-btn--switching'), true);
    assert.equal(env.appended.length, 1, 'system theme change triggers ripple overlay');
    env.flushTimers();
    assert.equal(env.rootDataset.themeMode, 'auto');
    assert.equal(env.rootClasses.has('dark'), true);

    // Click cycles Auto -> Light.
    env.clickButton();
    env.flushTimers();
    assert.equal(env.storage.get('theme-mode'), 'light');
    assert.equal(env.rootDataset.themeMode, 'light');
    assert.equal(env.rootClasses.has('light'), true);
    assert.equal(env.appended.length, 2, 'switching dark -> light triggers ripple overlay');

    // OS changes while in manual Light mode are ignored.
    env.setSystemDark(true);
    env.flushTimers();
    assert.equal(env.rootDataset.themeMode, 'light');
    assert.equal(env.appended.length, 2);

    // Click cycles Light -> Night (dark).
    env.clickButton();
    env.flushTimers();
    assert.equal(env.storage.get('theme-mode'), 'dark');
    assert.equal(env.rootDataset.themeMode, 'dark');
    assert.equal(env.rootClasses.has('dark'), true);
    assert.equal(env.appended.length, 3);

    // Click cycles Night -> Auto.
    env.clickButton();
    env.flushTimers();
    assert.equal(env.storage.get('theme-mode'), 'auto');
    assert.equal(env.rootDataset.themeMode, 'auto');
    assert.equal(env.buttonClasses.has('theme-btn--switching'), true);
});

test('nav theme control includes Auto, Sun, and Moon icons synced via data-theme-mode', () => {
    const navSrc = readFileSync(new URL('../../renop-ui/src/nav-controls.ts', import.meta.url), 'utf8');
    const themeCss = readFileSync(new URL('../../renop-ui/css/theme.css', import.meta.url), 'utf8');
    assert.match(navSrc, /class:\s*'theme-icon auto-icon'/);
    assert.match(navSrc, /class:\s*'theme-icon sun-icon'/);
    assert.match(navSrc, /class:\s*'theme-icon moon-icon'/);
    assert.match(themeCss, /html\[data-theme-mode="auto"\]\s+\.theme-btn\s+\.auto-icon/);
    assert.match(themeCss, /html\[data-theme-mode="light"\]\s+\.theme-btn\s+\.sun-icon/);
    assert.match(themeCss, /html\[data-theme-mode="dark"\]\s+\.theme-btn\s+\.moon-icon/);
});
