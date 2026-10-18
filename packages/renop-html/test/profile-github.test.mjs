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
import {existsSync, readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';
import {dirname, join, resolve} from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import {fileURLToPath} from 'node:url';

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const repositoryRoot = resolve(frontendRoot, '..', '..');

function readFrontend(file) {
    let p = join(frontendRoot, file);
    let isTs = false;
    if (!existsSync(p) && p.endsWith('.js')) {
        const ts = p.replace(/\.js$/, '.ts');
        if (existsSync(ts)) { p = ts; isTs = true; }
    } else if (p.endsWith('.ts')) {
        isTs = true;
    }
    const raw = readFileSync(p, 'utf8');
    return isTs ? stripTypeScriptTypes(raw) : raw;
}

test('GitHub shares the provider connection list while legacy private profile fields remain available', () => {
    const profile = readFrontend('js/profile.js');
    const page = renderHTML(join(frontendRoot, 'index.html'));
    const backend = readFileSync(join(repositoryRoot, 'internal/service/auth/user_profile.go'), 'utf8');
    assert.match(backend, /GitHub\s+\*githubProfileStatus\s+`json:"github,omitempty"`/);
    assert.match(profile, /refreshOAuthProfile\(profile\.username\)/);
    assert.match(page, /id="profile-oauth-providers"/);
    assert.doesNotMatch(page, /id="profile-github-section"|id="btn-github-login"|id="registration-github"/);
});

test('profile edit cards use a full-width responsive stack', () => {
    const styles = readFileSync(join(frontendRoot, 'css/manager/profile.css'), 'utf8');
    assert.match(styles, /\.profile-settings-card\s*\{[^}]*display: flex;[^}]*flex-direction: column;/s);
    assert.match(styles, /\.profile-gh-settings-shell\s*\{[^}]*display: grid;[^}]*grid-template-columns:/s);
    assert.match(styles, /@media \(max-width: 900px\)[\s\S]*?\.profile-gh-settings-shell\s*\{[^}]*grid-template-columns: 1fr;/);
    assert.match(styles, /#profile-edit-view \.profile-hero\s*\{[^}]*margin-bottom: 1\.25rem;/s);
});

test('mobile public profiles keep identity copy above the edit action', () => {
    const profile = readFrontend('js/profile.js');
    const styles = readFileSync(join(frontendRoot, 'css/manager/profile.css'), 'utf8');
    const heading = profile.slice(profile.indexOf("class: 'profile-public-heading'"),
        profile.indexOf("class: 'profile-public-meta'"));
    assert.ok(heading.indexOf("class: 'profile-public-username'") < heading.lastIndexOf('actions'));
    assert.ok(heading.indexOf("class: 'profile-public-description'") < heading.lastIndexOf('actions'));
    assert.ok(heading.indexOf('createPublicProfileLinks(profile.links)') < heading.lastIndexOf('actions'));
    assert.match(styles, /\.profile-public-heading\s*\{[^}]*display: grid;[^}]*grid-template-columns:/s);
    assert.match(styles, /@media \(max-width: 640px\)[\s\S]*?\.profile-public-actions\s*\{[^}]*grid-row: auto;/);
});

test('password controls live inside the account security card', () => {
    const page = renderHTML(join(frontendRoot, 'index.html'));
    const security = readFrontend('js/account-security.js');
    const securityStart = page.indexOf('id="profile-account-security-section"');
    const securityEnd = page.indexOf('id="profile-api-token-section"');
    assert.ok(securityStart >= 0 && securityEnd > securityStart);
    assert.match(page.slice(securityStart, securityEnd), /id="profile-password-form"/);
    assert.equal(page.indexOf('id="profile-password-form"'), page.lastIndexOf('id="profile-password-form"'));
    // Account settings subpage panel wraps the security card with hidden when inactive,
    // while the security card details element itself carries no hidden attribute.
    const detailsStart = page.lastIndexOf('<details ', securityStart);
    assert.ok(detailsStart >= 0);
    assert.doesNotMatch(page.slice(detailsStart, securityStart), /hidden/);
    assert.match(security, /section\.hidden = false;/);
    assert.doesNotMatch(security, /catch[\s\S]*?section\.hidden = true/);
});

test('public profile uses GitHub-style tabs while quotas, GPG, and OAuth live in Account Settings subpages', () => {
    const page = renderHTML(join(frontendRoot, 'index.html'));
    const profile = readFrontend('js/profile.js');
    const styles = readFileSync(join(frontendRoot, 'css/manager/profile.css'), 'utf8');
    const backend = readFileSync(join(repositoryRoot, 'internal/service/auth/user_profile.go'), 'utf8');
    assert.match(backend, /PrivateDetails\s+bool\s+`json:"private_details,omitempty"`/);
    assert.match(backend, /own \|\| administrator/);
    // View Profile renders GitHub-style layout without inline quota or GPG cards.
    assert.match(profile, /class: 'profile-gh-layout'/);
    assert.match(profile, /class: 'profile-gh-nav-bar'/);
    assert.match(profile, /class: 'profile-gh-sidebar'/);
    assert.match(profile, /class: 'profile-gh-main'/);
    assert.doesNotMatch(profile, /class: 'profile-private-grid'/);
    // Account Settings subpages host quotas, traffic quota, super-team limits, GPG, and OAuth applications.
    assert.match(page, /data-settings-panel="profile"/);
    assert.match(page, /data-settings-panel="account"/);
    assert.match(page, /data-settings-panel="tokens"/);
    assert.match(page, /data-settings-panel="gpg"/);
    assert.match(page, /data-settings-panel="quotas"/);
    assert.match(page, /data-settings-panel="applications"/);
    assert.match(page, /id="profile-quotas-host"/);
    assert.match(page, /id="profile-gpg-host"/);
    assert.match(page, /id="profile-settings-applications-host"/);
    assert.match(profile, /createPublicationQuotaPanel\(profile\.publication_quota/);
    assert.match(profile, /createProfileSuperTeamLimits\(profile\.super_team_limits/);
    assert.match(profile, /loadOAuthPage\(true, false, appsHost\)/);
    assert.match(profile, /query\.set\('username', view\.username\)/);
    assert.match(styles, /\.profile-gh-layout\s*\{/);
    assert.match(styles, /\.profile-gh-settings-shell\s*\{/);
    assert.doesNotMatch(page, /id="btn-profile-gpg(?:-releases)?"/);
});

test('account menu closes visibly and reopening cancels stale close callbacks', () => {
    const animations = [];
    let expanded = 'false', reduced = false;
    const menu = {
        hidden: true, animate() {
            const animation = {
                cancel() {
                }
            };
            animations.push(animation);
            return animation;
        }
    };
    const main = readFrontend('js/main.js');
    const declaration = main.match(/^function setProfileMenuOpen\([\s\S]*?^}/m)[0];
    const toggle = vm.runInNewContext('let profileMenuAnimation; ' + declaration + '; setProfileMenuOpen', {
        profileMenu: menu,
        profileTrigger: {
            getAttribute: () => expanded, setAttribute: (_key, value) => {
                expanded = value;
            }
        },
        closeAllProfileSubmenus() {
        },
        syncProfileMenuGroups() {
        },
        syncProfileMenuSplitWidth() {
        },
        requestAnimationFrame(cb) {
            cb();
        },
        getComputedStyle: () => ({opacity: '1', transform: 'none'}),
        window: {matchMedia: () => ({matches: reduced})},
    });
    toggle(false);
    assert.equal(animations.length, 0);
    toggle(true);
    assert.equal(menu.hidden, false);
    toggle(false);
    const closing = animations.at(-1);
    assert.equal(menu.hidden, false);
    assert.equal(menu.inert, true);
    toggle(true);
    closing.onfinish();
    assert.equal(menu.hidden, false);
    assert.equal(menu.inert, false);
    toggle(false);
    animations.at(-1).onfinish();
    assert.equal(menu.hidden, true);
    reduced = true;
    toggle(true);
    assert.equal(menu.hidden, false);
    toggle(false);
    assert.equal(menu.hidden, true);
});

test('account dropdown uses 2-level submenus, removes top-level OAuth, and splits super-admin notifications', () => {
    const page = renderHTML(join(frontendRoot, 'index.html'));
    const navStyles = readFileSync(join(frontendRoot, 'css/layout/navigation.css'), 'utf8');
    const main = readFrontend('js/main.js');

    // Verify 2-level submenu structure inside the profile dropdown.
    assert.match(page, /data-submenu-trigger="profile"/);
    assert.match(page, /data-submenu="profile"/);
    assert.match(page, /data-submenu-trigger="resources"/);
    assert.match(page, /data-submenu="resources"/);
    assert.match(page, /data-submenu-trigger="services"/);
    assert.match(page, /data-submenu="services"/);
    assert.match(page, /data-profile-tab="statistics"[^>]*statistics-only|class="nav-profile-menu-item statistics-only"[^>]*data-profile-tab="statistics"/);

    // OAuth applications entry removed from top-right dropdown.
    const menuStart = page.indexOf('id="profile-menu"');
    const menuEnd = page.indexOf('id="logout-btn"', menuStart);
    assert.ok(menuStart >= 0 && menuEnd > menuStart);
    const dropdownHtml = page.slice(menuStart, menuEnd);
    assert.doesNotMatch(dropdownHtml, /data-account-tab="oauth-server"|nav-oauth-server/);

    // Merged super-admin Messages + Send Notification split row & responsive CSS.
    assert.match(dropdownHtml, /id="message-center-split-row"/);
    assert.match(dropdownHtml, /id="message-center-btn"/);
    assert.match(dropdownHtml, /id="message-compose-menu-btn"[^>]*data-account-action="compose-notification"|data-account-action="compose-notification"[^>]*id="message-compose-menu-btn"/);
    assert.match(navStyles, /--nav-split-action-width/);

    // Exercise real syncProfileMenuGroups & syncProfileMenuSplitWidth logic.
    const helpers = [
        'const submenuAnimations = new WeakMap();',
        main.match(/^function isMenuItemVisible\([\s\S]*?^}/m)[0],
        main.match(/^function setSubmenuOpen\([\s\S]*?^}/m)[0],
        main.match(/^function syncProfileMenuSplitWidth\([\s\S]*?^}/m)[0],
        main.match(/^function syncProfileMenuGroups\([\s\S]*?^}/m)[0],
    ].join('\n');

    let propWidth = '';
    const splitClasses = new Set();
    const makeItem = (hidden = false) => ({
        hidden,
        style: {},
        classList: {contains: () => false},
        setAttribute() {
        },
        querySelector: () => null,
    });
    const servicesGroup = {
        hidden: false,
        dataset: {submenuOpen: 'false'},
        classList: {contains: cls => cls === 'nav-profile-menu-group'},
        querySelector: sel => sel === '.nav-profile-menu-group-trigger'
            ? {setAttribute() {}}
            : sel === '.nav-profile-submenu' ? {hidden: false, style: {}, querySelectorAll: () => []} : null,
        querySelectorAll: () => [makeItem(true), makeItem(true)],
    };
    const sep1 = {classList: {contains: cls => cls === 'nav-profile-menu-separator'}, hidden: false};
    const composeBtn = makeItem(false);
    const splitRow = {
        clientWidth: 260,
        classList: {toggle: (cls, force) => force ? splitClasses.add(cls) : splitClasses.delete(cls)},
        style: {setProperty: (_k, val) => { propWidth = val; }},
    };
    const messageBtn = {
        querySelector: sel => sel.includes('messages.title') ? {scrollWidth: 68}
            : sel === 'renop-icon' ? {offsetWidth: 16} : null,
    };
    const menuEl = {
        hidden: false,
        children: [servicesGroup, sep1],
        querySelectorAll: sel => sel === '.nav-profile-menu-group' ? [servicesGroup] : [],
    };
    const ctx = vm.createContext({
        cachedIsManager: true,
        profileMenu: menuEl,
        document: {
            getElementById: id => id === 'message-center-split-row' ? splitRow
                : id === 'message-center-btn' ? messageBtn
                : id === 'message-compose-menu-btn' ? composeBtn
                : id === 'message-unread-badge' ? {hidden: false, offsetWidth: 20} : null,
        },
    });
    vm.runInContext(helpers + '; syncProfileMenuGroups();', ctx);
    assert.equal(servicesGroup.hidden, true, 'empty submenu group should collapse');
    assert.equal(sep1.hidden, true, 'leading separator after hidden group should collapse');
    assert.equal(splitClasses.has('is-single-action'), false, 'manager sees compose action');
    assert.match(propWidth, /^(2[5-9]|3[0-3])%$/, `split width ${propWidth} should stay within 25%-33%`);

    ctx.cachedIsManager = false;
    composeBtn.hidden = true;
    vm.runInContext('syncProfileMenuSplitWidth();', ctx);
    assert.equal(splitClasses.has('is-single-action'), true, 'non-manager hides compose action cleanly');
});

test('account settings uses a mobile dropdown picker instead of horizontal tabs', () => {
    const viewSrc = readFileSync(new URL('../js/views/profile.ts', import.meta.url), 'utf8');
    const profileSrc = readFileSync(new URL('../js/profile.ts', import.meta.url), 'utf8');
    const profileCss = readFileSync(new URL('../css/manager/profile.css', import.meta.url), 'utf8');

    assert.match(viewSrc, /"id":\s*"profile-settings-picker"/);
    assert.match(profileSrc, /makeCustomSelect/);
    assert.match(profileSrc, /byId\('profile-settings-picker'\)/);
    assert.match(profileSrc, /group:\s*t\(item\.groupKey\)/);

    const mobileBlock = profileCss.match(/@media\s*\(max-width:\s*900px\)\s*\{[\s\S]*?\n\}/)?.[0] || '';
    assert.match(mobileBlock, /\.profile-gh-settings-nav\s*\{\s*display:\s*none;/);
    assert.match(mobileBlock, /#profile-settings-picker\s*\{\s*display:\s*block;/);
    assert.doesNotMatch(mobileBlock, /\.profile-gh-settings-nav\s*\{[^}]*overflow-x:\s*auto/);
});
