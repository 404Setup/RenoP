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

function loadDockerHelpers() {
    const raw = readFileSync(new URL('../js/browser/docker/helpers.ts', import.meta.url), 'utf8');
    const source = stripTypeScriptTypes(raw)
        .replace(/^import .*;\r?\n/gm, '')
        .replace(/^export\s+/gm, '');

    const ctx = vm.createContext({
        formatRepositoryTimestamp: () => '2026-01-01',
        TextEncoder,
        JSON,
    });
    vm.runInContext(source, ctx);
    return ctx;
}

test('Docker helpers filter catalog images, build CLI commands, and parse OCI manifests safely', () => {
    const helpers = loadDockerHelpers();

    const filtered = helpers.filterDockerCatalogImages([
        {image_name: 'team/api', description: 'REST gateway', publisher: 'alice', latest_tag: 'v1.2.0'},
        {image_name: 'team/worker', description: 'Background queue', publisher: 'bob', latest_tag: 'v2.0.0'},
    ], 'gateway');
    assert.equal(filtered.length, 1);
    assert.equal(filtered[0].image_name, 'team/api');

    const tabsViewer = helpers.buildDockerCommandTabs('reg.example.com', 'docker-hub', 'team/api', 'v1.2.0', false);
    assert.deepEqual(Array.from(tabsViewer, t => t.id), ['docker-pull', 'docker-run']);
    const tabsPusher = helpers.buildDockerCommandTabs('reg.example.com', 'docker-hub', 'team/api', 'v1.2.0', true);
    assert.deepEqual(Array.from(tabsPusher, t => t.id), ['docker-pull', 'docker-run', 'docker-push']);

    const parsedIndex = helpers.parseOciManifestJson(JSON.stringify({
        schemaVersion: 2,
        mediaType: 'application/vnd.oci.image.index.v1+json',
        manifests: [
            {
                mediaType: 'application/vnd.oci.image.manifest.v1+json',
                digest: 'sha256:aaaa',
                size: 1024,
                platform: {os: 'linux', architecture: 'arm64', variant: 'v8'},
            },
        ],
    }));
    assert.equal(parsedIndex.manifests.length, 1);
    assert.equal(helpers.formatOciPlatform(parsedIndex.manifests[0].platform), 'linux/arm64/v8');
    assert.equal(helpers.shortOciMediaType(parsedIndex.mediaType), 'oci.index.v1+json');
    assert.equal(helpers.parseOciManifestJson('{bad json'), null);
});

test('Refactored Docker module localizes tags, supports languageChanged, team leave, and rollback', () => {
    const dockerSrc = readFileSync(new URL('../js/browser/docker.ts', import.meta.url), 'utf8');

    assert.match(dockerSrc, /addEventListener\('languageChanged'/);
    assert.match(dockerSrc, /t\('docker\.tag'\)/);
    assert.match(dockerSrc, /t\('docker\.tagCount',\s*\{\s*count:\s*img\.tag_count\s*\}\)/);
    assert.doesNotMatch(dockerSrc, /\$\{img\.tag_count\}\s+tags/);
    assert.match(dockerSrc, /canLeave:\s*\(member\)\s*=>\s*Number\(member\.level\s*\?\?\s*0\)\s*!==\s*4/);
    assert.match(dockerSrc, /member\.level\s*=\s*previousLevel/);
    assert.match(dockerSrc, /openDockerManifestDialog/);
    assert.match(dockerSrc, /docker\.awaitingFirstPush/);
});
