/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {renderHTML} from '../../../scripts/render-shell-test.mjs';
import assert from 'node:assert/strict';
import {existsSync, readdirSync, readFileSync} from 'node:fs';
import {dirname, join, resolve} from 'node:path';
import test from 'node:test';
import {fileURLToPath, pathToFileURL} from 'node:url';
import vm from 'node:vm';
import {stripTypeScriptTypes} from 'node:module';

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');

test('user editor uses semantic account fields and a responsive permission layout', () => {
    const index = renderHTML(join(frontendRoot, 'index.html'));
    const modalPath = existsSync(join(frontendRoot, 'js/users/modal.ts')) ? 'js/users/modal.ts' : 'js/users/modal.js';
    const modal = readFileSync(join(frontendRoot, modalPath), 'utf8');
    const pePath = existsSync(join(frontendRoot, 'js/permission-editor.ts')) ? 'js/permission-editor.ts' : 'js/permission-editor.js';
    const permissions = readFileSync(join(frontendRoot, pePath), 'utf8');
    const styles = readFileSync(join(frontendRoot, 'css/manager/users.css'), 'utf8');
    const appUIPath = existsSync(join(frontendRoot, 'js/app-ui.ts')) ? 'js/app-ui.ts' : 'js/app-ui.js';
    const appUI = readFileSync(join(frontendRoot, appUIPath), 'utf8');

    assert.match(index, /id="btn-create-user"/);
    assert.doesNotMatch(index, /id="btn-show-create-token"/);
    for (const id of ['user-editor-modal', 'user-editor-form', 'user-name', 'user-nickname', 'user-password']) {
        assert.ok(modal.includes(`'${id}'`), `missing semantic editor id ${id}`);
    }
    assert.match(modal, /payload\.secret = password/);
    assert.match(modal, /autocomplete: 'new-password'/);
    assert.match(modal, /aria-describedby/);
    assert.doesNotMatch(modal, /token-form|token-secret|create-token-modal|editToken/);
    assert.ok(appUI.includes("'user-editor-modal'"));
    assert.ok(appUI.includes("'user-password-result-modal'"));

    assert.match(permissions, /Object\.keys\(data\.repositories \|\| \{\}\)/);
    assert.match(permissions, /\[\.\.\.names\]\.sort/);
    assert.match(permissions, /if \(disposed\) return/);
    assert.match(permissions, /'canmoderate:\*'/);
    const repoRow = readFileSync(join(frontendRoot, existsSync(join(frontendRoot, 'js/components/repo-row.ts')) ? 'js/components/repo-row.ts' : 'js/components/repo-row.js'), 'utf8');
    assert.match(repoRow, /canmoderate:\$\{repoName\}/);
    assert.match(repoRow, /users\.roleModerate/);
    assert.match(styles, /\.role-chip--moderator\.is-checked/);
    assert.match(styles, /\.permission-badge\.badge-moderator/);
    assert.match(styles, /\.user-editor-body\s*\{[^}]*grid-template-columns:/s);
    assert.match(styles, /@media \(max-width: 780px\)[\s\S]*?\.user-editor-body\s*\{[^}]*grid-template-columns: minmax\(0, 1fr\)/);
    assert.match(styles, /max-height: calc\(100dvh/);
});

test('moderator permission labels are complete in every locale', async () => {
    const localeRoot = join(frontendRoot, '../renop-i18n/js/i18n');
    const keys = [
        'users.roleModeratorAllTitle',
        'users.roleModeratorAllDesc',
        'users.roleModerate',
        'users.tagModeratorAll',
        'users.tagModeratorRepo',
    ];
    for (const locale of readdirSync(localeRoot, {withFileTypes: true}).filter(entry => entry.isDirectory())) {
        const module = await import(pathToFileURL(join(localeRoot, locale.name, 'management.js')).href);
        for (const key of keys) assert.equal(typeof module.default[key], 'string', `${locale.name} ${key}`);
        assert.ok(module.default['users.tagModeratorRepo'].includes('{repo}'), `${locale.name} moderator placeholder`);
    }
});

test('user management locales describe account passwords rather than security tokens', async () => {
    const localeRoot = join(frontendRoot, '../renop-i18n/js/i18n');
    const keys = [
        'users.subtitle',
        'users.passwordPlaceholder',
        'users.passwordCreateHint',
        'users.copySecretWarning',
        'users.confirmDeleteToken',
        'users.failedDeleteToken',
    ];
    const legacyCredentialTerms = /\btoken\b|secret|密钥|金鑰|シークレット|토큰|비밀\s*키|секрет/i;

    for (const locale of readdirSync(localeRoot, {withFileTypes: true}).filter(entry => entry.isDirectory())) {
        const module = await import(pathToFileURL(join(localeRoot, locale.name, 'management.js')).href);
        for (const key of keys) {
            assert.equal(typeof module.default[key], 'string', `${locale.name} ${key}`);
            assert.doesNotMatch(module.default[key], legacyCredentialTerms, `${locale.name} ${key}`);
        }
    }
});

test('role chips initialize and reflect checked and value attributes correctly', () => {
    const roleChipSource = readFileSync(join(frontendRoot, existsSync(join(frontendRoot, 'js/components/role-chip.ts')) ? 'js/components/role-chip.ts' : 'js/components/role-chip.js'), 'utf8')
        .replace(/^import .*;\r?\n/gm, '')
        .replaceAll('export ', '');

    class FakeHTMLElement {
        constructor() {
            this._attrs = {};
            this.className = '';
            this.classList = {
                toggle: (cls, force) => {
                    const classes = new Set(this.className.split(' ').filter(Boolean));
                    if (force === undefined ? !classes.has(cls) : force) classes.add(cls);
                    else classes.delete(cls);
                    this.className = [...classes].join(' ');
                },
                contains: cls => this.className.split(' ').includes(cls),
            };
            this.children = [];
        }

        getAttribute(k) {
            return Object.hasOwn(this._attrs, k) ? this._attrs[k] : null;
        }

        setAttribute(k, v) {
            this._attrs[k] = String(v);
        }

        removeAttribute(k) {
            delete this._attrs[k];
        }

        hasAttribute(k) {
            return Object.hasOwn(this._attrs, k);
        }

        querySelector(sel) {
            if (sel === 'input[type="checkbox"]') {
                return this.children.find(c => c.tag === 'input');
            }
            return null;
        }

        appendChild(child) {
            this.children.push(child);
            return child;
        }

        dispatchEvent() {
        }
    }

    const customRegistry = new Map();
    const dom = {
        HTMLElement: FakeHTMLElement,
        customElements: {
            get: name => customRegistry.get(name),
            define: (name, cls) => customRegistry.set(name, cls),
        },
        createIcon: () => ({tag: 'svg'}),
        el: (tag, attrs = {}, ...children) => {
            const cls = customRegistry.get(tag);
            const node = cls ? new cls() : new FakeHTMLElement();
            node.tag = tag;
            for (const [k, v] of Object.entries(attrs || {})) {
                if (v == null || v === false) continue;
                if (k in node || k === 'value' || k === 'checked') {
                    node[k] = v;
                } else {
                    node.setAttribute(k, v === true ? '' : String(v));
                }
            }
            for (const child of children.flat(Infinity)) {
                if (child) node.appendChild(child);
            }
            return node;
        },
    };

    const context = vm.createContext(dom);
    const strippedRoleChipSource = stripTypeScriptTypes ? stripTypeScriptTypes(roleChipSource) : roleChipSource;
    vm.runInContext(strippedRoleChipSource, context);

    const checkedChip = context.createRoleChip('admin', {
        title: 'Administrator',
        desc: 'Full administrative access',
        tone: 'admin',
        checked: true,
    });
    assert.equal(checkedChip.value, 'admin');
    assert.equal(checkedChip.getAttribute('value'), 'admin');
    assert.equal(checkedChip.checked, true);
    assert.equal(checkedChip.hasAttribute('checked'), true);

    const uncheckedChip = context.createRoleChip('showing', {
        title: 'Showing',
        checked: false,
    });
    assert.equal(uncheckedChip.value, 'showing');
    assert.equal(uncheckedChip.getAttribute('value'), 'showing');
    assert.equal(uncheckedChip.checked, false);
    assert.equal(uncheckedChip.hasAttribute('checked'), false);

    // Toggling dynamically
    uncheckedChip.checked = true;
    assert.equal(uncheckedChip.checked, true);
    assert.equal(uncheckedChip.hasAttribute('checked'), true);

    checkedChip.checked = false;
    assert.equal(checkedChip.checked, false);
    assert.equal(checkedChip.hasAttribute('checked'), false);
});

