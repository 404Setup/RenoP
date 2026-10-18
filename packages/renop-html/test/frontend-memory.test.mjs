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
import {dirname, join} from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import {stripTypeScriptTypes} from 'node:module';
import {fileURLToPath} from 'node:url';

const frontendRoot = join(dirname(fileURLToPath(import.meta.url)), '..');

function readFrontend(rel) {
    const ts = join(frontendRoot, rel.replace(/\.js$/, '.ts'));
    if (existsSync(ts)) return readFileSync(ts, 'utf8');
    return readFileSync(join(frontendRoot, rel), 'utf8');
}

test('profile invalidation rejects stale cache fills without stranding a queued lookup', async () => {
    const queued = [];
    let release, requests = 0;
    const context = vm.createContext({
        t: key => key, window: {
            dispatchEvent() {
            }
        }, CustomEvent: class {
        },
        queueMicrotask: task => queued.push(task),
        UserProfileDto: class {
        },
        UserProfilesResponse: class {
        },
        fetchProto: async url => {
            const attempt = ++requests;
            if (String(url).endsWith('/profile')) {
                if (attempt === 1) await new Promise(resolve => {
                    release = resolve;
                });
                return {
                    response: {ok: true},
                    data: {username: 'alice', nickname: attempt === 1 ? 'Old' : 'Current'}
                };
            }
            return {
                response: {ok: true},
                data: {profiles: [{username: 'bobby', nickname: 'Current'}]}
            };
        },
    });
    const rawSource = readFrontend('js/user-profiles.js');
    const stripped = stripTypeScriptTypes ? stripTypeScriptTypes(rawSource) : rawSource;
    const source = stripped.replace(/^import .*;\r?\n/gm, '').replaceAll('export ', '');
    vm.runInContext(source, context);
    const old = context.getUserProfile('alice', {refresh: true});
    context.invalidateUserProfiles('alice');
    await context.getUserProfile('alice', {refresh: true});
    context.syncUserProfile({username: 'alice', nickname: 'Saved'});
    release();
    await old;
    assert.equal((await context.getUserProfile('alice')).nickname, 'Saved');
    const first = context.getUserProfile('bobby');
    context.invalidateUserProfiles('bobby');
    const second = context.getUserProfile('bobby');
    queued.shift()();
    const profiles = await Promise.all([first, second]);
    assert.equal(profiles[0].nickname, 'Current');
    assert.equal(profiles[1].nickname, 'Current');
    assert.equal(requests, 3);
});

test('profile and prefetch caches have explicit lifecycle and capacity bounds', () => {
    const profiles = readFrontend('js/user-profiles.js');
    const auth = readFrontend('js/auth.js');
    const browser = readFrontend('js/browser.js');
    const alert = readFrontend('js/alert.js');

    assert.match(profiles, /PROFILE_CACHE_MAX_ENTRIES = 256/);
    assert.match(profiles, /cached\.expiresAt <= now/);
    assert.match(profiles, /profileCache\.delete\(profileCache\.keys\(\)\.next\(\)\.value!?\)/);
    assert.match(profiles, /generation === profileCacheGeneration/);
    assert.match(profiles, /profileRequests\.get\(normalized\) === request/);
    assert.match(profiles, /export function clearUserProfileCache\(\)/);
    assert.match(profiles, /profileRequests\.clear\(\)/);
    assert.match(auth, /clearUserProfileCache\(\)/);
    assert.match(auth, /navProfileLoadSequence\+\+/);

    assert.match(browser, /MAX_PREFETCH_CACHE_ENTRIES = 128/);
    assert.match(browser, /prefetchCache\.get\(oldest\)\?\.remove\(\)/);
    assert.match(browser, /link\.addEventListener\('load',[\s\S]*?link\.remove\(\)/);
    assert.match(browser, /link\.addEventListener\('error',[\s\S]*?prefetchCache\.delete\(url\)/);
    assert.match(alert, /import \{formatBytes} from '\.\/browser\/utils\.js'/);
    assert.doesNotMatch(alert, /export function formatBytes/);
});

test('all mounted user identities share profile updates without language refetch flicker', () => {
    const profiles = readFrontend('js/user-profiles.js');
    const profile = readFrontend('js/profile.js');
    const auth = readFrontend('js/auth.js');
    const identity = readFrontend('js/components/user-identity.js');
    const userRow = readFrontend('js/components/user-row.js');
    const users = readFrontend('js/users.js');

    assert.match(profiles, /export function syncUserProfile/);
    assert.match(profiles, /new CustomEvent\('userProfileChanged'/);
    assert.match(profiles, /new CustomEvent\('userProfilesInvalidated'/);
    assert.match(profile, /syncUserProfile\(profile, \{oldUsername\}\)/);
    assert.doesNotMatch(profile, /new CustomEvent\('profileUpdated'/);
    assert.match(identity, /identity\.applyProfile\(detail\.profile\)/);
    assert.match(identity, /if \(identity\._profile\) identity\.applyProfile\(identity\._profile\)/);
    assert.match(userRow, /createUserIdentity\(token\.name, \{avatar: true\}\)/);
    assert.match(users, /if \(response\.ok\) \{\s*invalidateUserProfiles\(name\)/);
    const languageListenerStart = auth.indexOf("window.addEventListener('languageChanged'");
    const languageListener = auth.slice(languageListenerStart, auth.indexOf('});', languageListenerStart) + 3);
    assert.match(languageListener, /applyNavProfile\(navProfile\)/);
    assert.doesNotMatch(languageListener, /refreshNavProfile/);
    assert.match(auth, /profileTrigger\.animate\(\[/);
    assert.doesNotMatch(auth, /applyNavProfile\(null\);[\s\S]*?getUserProfile/);
});
