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
import {dirname, join, resolve} from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import {fileURLToPath} from 'node:url';
import {stripTypeScriptTypes} from 'node:module';

const frontendRoot = join(dirname(fileURLToPath(import.meta.url)), '..');
const repositoryRoot = resolve(frontendRoot, '..', '..');

function frontendSource(relativePath) {
    const full = join(frontendRoot, relativePath);
    if (!existsSync(full)) {
        const ts = full.replace(/\.js$/, '.ts');
        if (existsSync(ts)) return stripTypeScriptTypes(readFileSync(ts, 'utf8'));
    }
    return readFileSync(full, 'utf8');
}

test('traffic quota UI components and integration', () => {
    const quota = frontendSource('js/traffic-quota.js');
    const profile = frontendSource('js/profile.js');
    const profileView = frontendSource('js/views/profile.js');
    const users = frontendSource('js/users.js');
    const userRow = frontendSource('js/components/user-row.js');
    const css = frontendSource('css/manager/traffic-quota.css');
    const managerCSS = frontendSource('css/manager.css');

    // traffic-quota.js checks
    assert.match(quota, /createTrafficQuotaPanel/);
    assert.match(quota, /openTrafficQuotaDialog/);
    assert.match(quota, /refreshProfileTrafficQuota/);
    assert.match(quota, /formatMB/);
    assert.match(quota, /formatInterval/);
    assert.match(quota, /\/api\/traffic-quota\/users\//);
    assert.match(quota, /putProto/);
    assert.doesNotMatch(quota, /innerHTML|\.text\(\)/);

    // Profile view integration
    assert.match(profile, /profile-traffic-quota-container/);
    assert.match(profile, /refreshProfileTrafficQuota/);
    assert.match(profile, /import \{[^}]*openTrafficQuotaDialog[^}]*refreshProfileTrafficQuota[^}]*\} from '\.\/traffic-quota\.js'/);
    assert.match(profile, /onSaved: \(\) => void refreshTrafficQuota\(\)/);

    // User management integration
    assert.match(userRow, /id: 'traffic-quota'/);
    assert.match(userRow, /options\.onTrafficQuota/);
    assert.match(users, /onTrafficQuota: \(tok\) => openTrafficQuotaDialog/);

    // CSS integration
    assert.match(managerCSS, /@import "\.\/manager\/traffic-quota\.css";/);
    assert.match(css, /\.traffic-quota-panel/);
    assert.match(css, /\.traffic-quota-grid/);
    assert.match(css, /\.traffic-quota-metric/);
});

test('traffic quota backend database schema and model', () => {
    const dialect = readFileSync(join(repositoryRoot, 'internal/database/dialect.go'), 'utf8');
    const dbQuota = readFileSync(join(repositoryRoot, 'internal/database/traffic_quota.go'), 'utf8');
    const coreModel = readFileSync(join(repositoryRoot, 'internal/core/traffic_models.go'), 'utf8');

    assert.match(dialect, /traffic_quota_user_overrides/);
    assert.match(dialect, /initTrafficQuotaTables/);
    assert.match(dbQuota, /GetTrafficQuotaUserOverride/);
    assert.match(dbQuota, /SetTrafficQuotaUserOverride/);
    assert.match(coreModel, /TrafficQuotaUserOverride/);
});

test('administrator profile quota remains editable after saving', () => {
    const profileSource = frontendSource('js/profile.js');
    const integration = profileSource.match(/const refreshTrafficQuota = \(\) => refreshProfileTrafficQuota\([\s\S]*?void refreshTrafficQuota\(\);/);
    assert.ok(integration);
    const renders = [];
    const dialogs = [];
    const context = vm.createContext({
        profile: {username: 'alice'}, administrator: true,
        refreshProfileTrafficQuota(username, options) {
            renders.push({username, options});
        },
        openTrafficQuotaDialog(options) {
            dialogs.push(options);
        },
    });
    vm.runInContext(integration[0], context);
    assert.equal(renders[0].username, 'alice');
    renders[0].options.onEdit();
    assert.equal(dialogs[0].username, 'alice');
    dialogs[0].onSaved();
    assert.equal(renders.length, 2);
    assert.equal(renders[1].options.editable, true);
    renders[1].options.onEdit();
    assert.equal(dialogs.length, 2);
});

test('traffic settings disable enhanced limiting when both client tiers become unlimited', () => {
    const sections = [];
    const toggles = [];
    const context = vm.createContext({
        t: key => key,
        createIcon: name => ({name}),
        el: () => ({
            children: [], append(...children) {
                this.children.push(...children);
            }, appendChild(child) {
                this.children.push(child);
            }, addEventListener() {
            }
        }),
        createSection: (icon, title) => {
            const fields = {
                children: [], append(...children) {
                    this.children.push(...children);
                }, appendChild(child) {
                    this.children.push(child);
                }
            };
            const section = {icon, title, querySelector: () => fields};
            sections.push(section);
            return section;
        },
        buildInput: (_type, value, _placeholder, callback) => ({value, callback}),
        createFieldRow: (label, description, input) => ({label, description, input}),
        createToggleRow: (label, description, checked, callback) => {
            const toggle = {label, checked, callback};
            toggles.push(toggle);
            return {querySelector: () => toggle};
        },
        openCreateResetCards() {
        }, openTrafficLogs() {
        }, runUIAction() {
        },
    });
    const source = stripTypeScriptTypes(frontendSource('js/settings/traffic-limit.js')).replace(/^import .*;\r?\n/gm, '').replaceAll('export ', '');
    vm.runInContext(source, context);
    const tier = () => ({hourly_enabled: true, daily_enabled: true, monthly_enabled: true});
    const data = {authenticated: tier(), unauthenticated: tier(), enhanced: {enabled: true}};
    const container = {
        replaceChildren() {
        }
    };
    let changed = 0;
    context.renderTrafficLimitSettings(container, data, () => {
        changed++;
    });
    assert.equal(sections[1].icon.name, 'network');
    const enhanced = toggles.find(toggle => toggle.label === 'trafficLimit.enhancedEnabled');
    assert.equal(enhanced.disabled, false);
    for (const toggle of toggles.filter(toggle => toggle !== enhanced)) toggle.callback(false);
    assert.equal(changed, 6);
    assert.equal(enhanced.disabled, true);
    assert.equal(enhanced.checked, false);
    assert.equal(data.enhanced.enabled, false);
    toggles[0].callback(true);
    assert.equal(enhanced.disabled, false);
    enhanced.callback(true);
    assert.equal(data.enhanced.enabled, true);
});

test('initial and deferred protobuf bindings coexist and round-trip traffic controls', async () => {
    const initial = await import('@renop/proto');
    const deferred = await import('@renop/proto/traffic');
    const configuration = {
        authenticated: {monthly_limit_mb: 0, monthly_enabled: true},
        enhanced: {enabled: true, anonymous_percent: 20, ipv4_slash16: 1200}
    };
    const decoded = initial.TrafficLimitConfig.decode(initial.TrafficLimitConfig.encode(configuration).finish());
    assert.equal(decoded.authenticated.monthly_limit_mb, 0);
    assert.equal(decoded.authenticated.monthly_enabled, true);
    assert.equal(decoded.enhanced.anonymous_percent, 20);
    const card = {card: {kind: 'traffic_credit', monthly_bytes: 1000000000, extra_validity_seconds: 0}, cdkey: true};
    const restored = deferred.TrafficResetCardRequest.decode(deferred.TrafficResetCardRequest.encode(card).finish());
    assert.equal(restored.card.kind, card.card.kind);
    assert.equal(Number(restored.card.monthly_bytes), 1000000000);
    assert.equal(restored.cdkey, true);
    assert.ok(initial.IPDatabaseConfig);
    assert.ok(initial.TrafficQuotaStatus);
});
