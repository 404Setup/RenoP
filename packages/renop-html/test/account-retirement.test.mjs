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
import test from 'node:test';
import {runButtonAction} from '@renop/ui/button';

/** Load a browser module with explicit DOM and network substitutes for its interaction test. */
function loadModule(relativePath, exportName, dependencies = {}) {
    let url = new URL(relativePath, import.meta.url);
    if (!existsSync(url)) url = new URL(relativePath.replace(/\.js$/, '.ts'), import.meta.url);
    let code = readFileSync(url, 'utf8');
    if (url.pathname.endsWith('.ts')) code = stripTypeScriptTypes(code);
    const source = code
        .replace(/^import .*;\r?\n/gm, '')
        .replace(/^export /gm, '');
    return new Function(...Object.keys(dependencies), `${source}\nreturn ${exportName};`)(
        ...Object.values(dependencies));
}

test('retention actions survive asynchronous confirmation and do not run when cancelled', async () => {
    const requests = [];
    const alerts = [];
    const closed = [];
    let options;
    let confirmed = true;
    let failed = false;
    const openDialog = loadModule('../js/users/retention.js', 'openAccountRetentionDialog', {
        apiRequest: async (url, request = {}) => {
            requests.push({url, method: request.method || 'GET'});
            if (failed) throw new Error('network failure');
            return {ok: true, json: async () => ({deleted_at: 1, email_release_at: 2, audit_purge_at: 3})};
        },
        fetchProto: async (url) => {
            requests.push({url, method: 'GET'});
            if (failed) throw new Error('network failure');
            return {response: {ok: true}, data: {deleted_at: 1, email_release_at: 2, audit_purge_at: 3}};
        },
        AccountRetirementStatus: {},
        showAlert: message => alerts.push(message),
        showConfirm: async () => confirmed,
        RenopDialog: {
            show: value => {
                options = value;
            }
        },
        runButtonAction,
        t: key => key,
        responseErrorMessage: async (_response, key) => key,
        formatTimestamp: value => String(value),
        el: (tag, props, ...children) => ({tag, props, children}),
        caughtErrorMessage: (err, fallback) => fallback || String(err),
        getSharedSDK: () => ({
            users: {
                getAccountRetention: async (_name) => {
                    requests.push({url: '/api/users/alice/retention', method: 'GET'});
                    if (failed) throw new Error('network failure');
                    return {deleted_at: 1, email_release_at: 2, audit_purge_at: 3};
                },
                releaseAccountEmail: async (_name) => {
                    requests.push({url: '/api/users/alice/retention/email', method: 'DELETE'});
                    if (failed) throw new Error('network failure');
                },
                purgeAccountAudit: async (_name) => {
                    requests.push({url: '/api/users/alice/retention/audit', method: 'DELETE'});
                    if (failed) throw new Error('network failure');
                }
            }
        }),
    });
    await openDialog({name: 'alice'});
    const button = {disabled: false};
    const dialog = {close: result => closed.push(result)};
    for (const [index, resource] of [[0, 'email'], [1, 'audit']]) {
        const event = {currentTarget: button};
        const pending = options.footer[index].onClick(event, dialog);
        assert.equal(button.disabled, true);
        event.currentTarget = null;
        await pending;
        assert.equal(button.disabled, false);
        assert.deepEqual(requests.at(-1), {url: `/api/users/alice/retention/${resource}`, method: 'DELETE'});
    }
    assert.deepEqual(closed, [true, true]);
    confirmed = false;
    const previous = requests.length;
    await options.footer[0].onClick({currentTarget: button}, dialog);
    assert.equal(requests.length, previous);
    confirmed = true;
    failed = true;
    await options.footer[0].onClick({currentTarget: button}, dialog);
    assert.equal(alerts.at(-1), 'users.releaseEmailFailed');
    assert.equal(button.disabled, false);
});
