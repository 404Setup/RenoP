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

function readFrontend(rel) {
    const full = join(frontendRoot, rel);
    if (!existsSync(full) && full.endsWith('.js')) {
        const ts = full.replace(/\.js$/, '.ts');
        if (existsSync(ts)) return readFileSync(ts, 'utf8');
    }
    return readFileSync(full, 'utf8');
}
import {dirname, join, resolve} from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const repositoryRoot = resolve(frontendRoot, '..', '..');

test('API token target editing uses compact cards and a separate dialog', () => {
    const source = readFrontend('js/api-tokens.js');
    const styles = readFileSync(join(frontendRoot, 'css/manager/profile.css'), 'utf8');
    const createModalBlock = styles.match(/\.profile-api-token-create-modal\s*\{[^}]*\}/s)?.[0] || '';

    assert.match(source, /openAPITokenTargets\(/);
    assert.match(source, /targetSelections\.set\(scope, values\)/);
    assert.doesNotMatch(source, /el\('textarea'/);
    assert.match(source, /morphElementHeight\(container, \(\) => setInlineError/);
    assert.match(source, /data-api-token-error-key/);
    assert.match(createModalBlock, /height: auto;[\s\S]*max-height:/);
    assert.doesNotMatch(createModalBlock, /(?:^|\n)\s*height:\s*min\(/);
    assert.match(styles, /\.profile-api-token-target-cards\s*\{[^}]*max-height: 35dvh;/s);
});

test('deferred security schemas preserve target arrays, optional state, and initial bindings', async () => {
    const initial = await import('@renop/proto');
    const initialStatus = initial.StatusOk;
    const security = await import('@renop/proto/security');
    const request = {
        name: 'publishing', scopes: ['repository:publish'],
        targets: {'repository:publish': {values: ['releases']}}, expires_at: 1798761600000
    };
    const decoded = security.APITokenRequest.toObject(security.APITokenRequest.decode(
        security.APITokenRequest.encode(request).finish()), initial.protoObjectOptions);
    assert.deepEqual(decoded.targets, request.targets);
    assert.equal(decoded.expires_at, request.expires_at);
    const disabled = security.APITokenState.decode(security.APITokenState.encode({disabled: false}).finish());
    assert.equal(disabled.disabled, false);
    assert.equal(Object.hasOwn(disabled, 'disabled'), true);
    assert.equal(Object.hasOwn(security.APITokenState.decode(new Uint8Array()), 'disabled'), false);
    assert.equal(initial.StatusOk, initialStatus);
    assert.equal(initialStatus.decode(initialStatus.encode({status: 'ok'}).finish()).status, 'ok');
});

test('API token cards expose reversible suspension without replacing the credential', () => {
    const source = readFrontend('js/api-tokens.js');
    const styles = readFileSync(join(frontendRoot, 'css/manager/profile.css'), 'utf8');
    const routes = readFileSync(join(repositoryRoot, 'internal/service/auth/api_token_routes.go'), 'utf8');
    const database = readFileSync(join(repositoryRoot, 'internal/database/api_tokens.go'), 'utf8');

    assert.match(source, /api-tokens\/\$\{encodeURIComponent\(token\.id\)\}\/state/);
    assert.match(source, /APITokenState, \{disabled: nextDisabled\}, APITokenState/);
    assert.match(styles, /\.profile-api-token-card\.is-disabled\s*\{/);
    assert.match(routes, /SetAPITokenDisabled\(user\.Username, tokenID, \*request\.Disabled\)/);
    assert.match(routes, /InvalidateAPITokenAuthCache\(tokenID\)/);
    assert.match(database, /WHERE api\.secret_hash = \? AND api\.disabled = 0/);
});

test('server-approved API token scopes retain exact repository, package, team, and domain targets', () => {
    const backend = readFileSync(join(repositoryRoot, 'internal/service/auth/api_token.go'), 'utf8');
    const definitions = backend.match(/var apiTokenScopeDefinitions = \[\]apiTokenScopeDefinition\{([\s\S]*?)\n\}/)?.[1] || '';
    const expected = new Map([
        ['APITokenScopeRepositoryRead', 'repository'],
        ['APITokenScopeRepositoryPublish', 'repository'],
        ['APITokenScopeRepositoryDelete', 'repository'],
        ['APITokenScopePackageCreate', 'repository'],
        ['APITokenScopePackageMetadata', 'package'],
        ['APITokenScopePackageLifecycle', 'package'],
        ['APITokenScopeTeamManage', 'team'],
        ['APITokenScopeDomainRead', 'domain'],
        ['APITokenScopeDomainCreate', 'domain'],
        ['APITokenScopeDomainVerify', 'domain'],
        ['APITokenScopeDomainLifecycle', 'domain'],
    ]);
    for (const [scope, targetKind] of expected) {
        assert.match(definitions, new RegExp(`Scope: ${scope}, TargetKind: "${targetKind}"`), scope);
    }
    assert.doesNotMatch(definitions, /APITokenScope(?:Package|Domain)Manage/);
    assert.doesNotMatch(definitions, /APITokenScopeDomainDelete/);
    assert.match(backend, /return target != "" && slices\.Contains\(restricted, target\)/);
});
