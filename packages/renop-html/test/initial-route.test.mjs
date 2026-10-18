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
import vm from 'node:vm';
import {
    statisticsRouteFromPath,
    trafficRouteForTab,
    trafficSubpageFromPath,
} from '../js/subpage-routes.ts';

function readMainSource() {
    let url = new URL('../js/main.js', import.meta.url);
    if (!existsSync(url)) url = new URL('../js/main.ts', import.meta.url);
    const raw = readFileSync(url, 'utf8');
    return url.pathname.endsWith('.ts') ? stripTypeScriptTypes(raw) : raw;
}

test('the pathname is authoritative even when obsolete saved tabs exist', () => {
    const source = readMainSource();
    const start = source.indexOf('        const statisticsTab =');
    const block = source.slice(start, source.indexOf('        await switchTab(savedTab);', start));
    for (const [pathname, profileRoute, accountTab, expected] of [
        ['/', null, '', 'overview'],
        ['/files/deep/path/', null, '', 'overview'],
        ['/team/demo', null, '', 'overview'],
        ['/user/alice', {}, '', 'profile'],
        ['/account/tickets', null, 'tickets', 'tickets'],
        ['/statistics', null, '', 'statistics'],
        ['/dashboard/network', null, '', 'network-traffic'],
        ['/dashboard/traffic-cards', null, '', 'traffic-cards'],
        ['/dashboard/traffic-cards/create', null, '', 'traffic-card-create'],
        ['/dashboard/traffic-cards/status/card-1', null, '', 'traffic-card-status'],
        ['/dashboard/traffic-logs', null, '', 'traffic-logs'],
    ]) {
        let loadingRemoved = false;
        const context = {
            window: {location: {pathname}}, profileRoute, accountTab, accountPage: '',
            document: {
                getElementById: () => ({
                    remove() {
                        loadingRemoved = true;
                    }
                })
            },
            localStorage: {
                getItem: () => 'settings', setItem() {
                }
            }, cachedIsLoggedIn: true, cachedIsManager: true,
            isAccountTab: tab => tab === 'tickets',
            isManagerTab: tab => ['settings', 'dashboard', 'network-traffic', 'traffic-cards', 'traffic-card-create', 'traffic-card-status', 'traffic-logs'].includes(tab),
            statisticsRouteFromPath,
            trafficSubpageFromPath,
            managerTabFromPath: p => p === '/dashboard/network' ? 'network-traffic' : '',
        };
        assert.equal(vm.runInNewContext(block + '\nsavedTab', context), expected, pathname);
        assert.equal(loadingRemoved, true);
    }
});

test('Back ignores obsolete virtual tabs recorded in history', () => {
    const source = readMainSource();
    const start = source.indexOf("window.addEventListener('popstate',");
    const handler = source.slice(start, source.indexOf('\n});', start) + 4);
    for (const [pathname, renopTab, expected] of [
        ['/', 'settings', 'overview'], ['/', 'dashboard', 'overview'],
        ['/', 'unknown', 'overview'], ['/', undefined, 'overview'],
        ['/files/package', 'settings', 'overview'],
        ['/statistics', undefined, 'statistics'],
        ['/dashboard/traffic-cards/status/card-1', undefined, 'traffic-card-status'],
        ['/dashboard/network', undefined, 'network-traffic'],
    ]) {
        let selected;
        vm.runInNewContext(handler, {
            window: {
                location: {pathname},
                history: {state: {renopTab}},
                addEventListener: (_name, callback) => callback()
            },
            profileRouteFromPath: () => null, publicMavenDomainRouteFromPath: () => false,
            publicSuperTeamRouteFromPath: () => false, accountTabFromPath: () => '',
            accountPageFromPath: () => '', legalPageFromPath: () => '',
            statisticsRouteFromPath,
            trafficSubpageFromPath,
            managerTabFromPath: p => p === '/dashboard/network' ? 'network-traffic' : '',
            isManagerTab: value => ['settings', 'dashboard', 'users', 'repositories'].includes(value),
            switchTab: tab => {
                selected = tab;
            },
        });
        assert.equal(selected, expected);
    }
});

test('manager entity routes map directly to their application tabs', () => {
    const source = readMainSource();
    const parseStart = source.indexOf('export function managerTabFromPath');
    const routeStart = source.indexOf('export function managerRouteForTab');
    const block = source.slice(parseStart, source.indexOf("window.addEventListener('languageChanged'", routeStart))
        .replace(/^export /gm, '');
    const context = vm.createContext({});
    vm.runInContext(block + '\nthis.managerTabFromPath = managerTabFromPath; this.managerRouteForTab = managerRouteForTab;', context);
    for (const [pathname, expectedTab] of [
        ['/dashboard', 'dashboard'],
        ['/dashboard/', 'dashboard'],
        ['/dashboard/network', 'network-traffic'],
        ['/users', 'users'],
        ['/users/', 'users'],
        ['/repositories', 'repositories'],
        ['/repositories/', 'repositories'],
        ['/settings', 'settings'],
        ['/settings/', 'settings'],
        ['/settings/server', 'settings'],
        ['/', ''],
        ['/files/demo', ''],
        ['/other', '']
    ]) {
        assert.equal(context.managerTabFromPath(pathname), expectedTab, pathname);
    }
    assert.equal(context.managerRouteForTab('dashboard'), '/dashboard');
    assert.equal(context.managerRouteForTab('network-traffic'), '/dashboard/network');
    assert.equal(context.managerRouteForTab('users'), '/users');
    assert.equal(context.managerRouteForTab('repositories'), '/repositories');
    assert.equal(context.managerRouteForTab('settings'), '/settings');
    assert.equal(context.managerRouteForTab('overview'), '');
});

test('statistics, traffic subpage, and GitHub-style profile routes parse consistently', () => {
    assert.equal(statisticsRouteFromPath('/statistics'), 'statistics');
    assert.equal(statisticsRouteFromPath('/dashboard/statistics/'), 'statistics');
    assert.equal(statisticsRouteFromPath('/dashboard'), '');

    assert.deepEqual(trafficSubpageFromPath('/dashboard/traffic-cards'), {tabId: 'traffic-cards'});
    assert.deepEqual(trafficSubpageFromPath('/dashboard/traffic-cards/create'), {tabId: 'traffic-card-create'});
    assert.deepEqual(trafficSubpageFromPath('/dashboard/traffic-cards/status'), {tabId: 'traffic-card-status'});
    assert.deepEqual(trafficSubpageFromPath('/dashboard/traffic-cards/status/rc%2D42'), {tabId: 'traffic-card-status', cardId: 'rc-42'});
    assert.deepEqual(trafficSubpageFromPath('/dashboard/traffic-logs'), {tabId: 'traffic-logs'});
    assert.equal(trafficSubpageFromPath('/dashboard/traffic-cards/status/rc/extra'), null);

    assert.equal(trafficRouteForTab('traffic-card-status', 'rc-42'), '/dashboard/traffic-cards/status/rc-42');
    assert.equal(trafficRouteForTab('traffic-logs'), '/dashboard/traffic-logs');

    const upRaw = stripTypeScriptTypes(readFileSync(new URL('../js/user-profiles.ts', import.meta.url), 'utf8'));
    const start = upRaw.indexOf('const VALID_SETTINGS_SECTIONS');
    const end = upRaw.indexOf('\n/**\r\n * Navigate', start) > 0
        ? upRaw.indexOf('\n/**\r\n * Navigate', start)
        : upRaw.indexOf('\n/**\n * Navigate', start);
    const upSlice = upRaw.slice(start, end).replaceAll('export ', '');
    const ctx = vm.createContext({});
    vm.runInContext(upSlice + '\nthis.profileRouteFromPath = profileRouteFromPath;', ctx);
    const parseProfile = path => {
        const res = ctx.profileRouteFromPath(path);
        return res ? JSON.parse(JSON.stringify(res)) : null;
    };
    assert.deepEqual(parseProfile('/user/Alice'), {username: 'alice', section: ''});
    assert.deepEqual(parseProfile('/user/Alice/packages'), {username: 'alice', section: 'packages'});
    assert.deepEqual(parseProfile('/user/Alice/teams'), {username: 'alice', section: 'teams'});
    assert.deepEqual(parseProfile('/user/Alice/edit'), {username: 'alice', section: 'edit', settingsSection: 'profile'});
    for (const sec of ['profile', 'account', 'tokens', 'gpg', 'quotas', 'applications']) {
        assert.deepEqual(parseProfile(`/user/Alice/settings/${sec}`), {
            username: 'alice',
            section: 'settings',
            settingsSection: sec,
        });
    }
    assert.equal(parseProfile('/user/Alice/settings/unknown'), null);
});
