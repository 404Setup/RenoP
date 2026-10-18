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
import {fileURLToPath} from 'node:url';

function readSource(rel) {
    let p = join(frontendRoot, rel);
    if (!existsSync(p) && p.endsWith('.js')) {
        const ts = p.replace(/\.js$/, '.ts');
        if (existsSync(ts)) return readFileSync(ts, 'utf8');
    }
    return readFileSync(p, 'utf8');
}

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');

test('repository settings expose localized download-statistics controls', () => {
    const combined = [
        readSource('js/repositories.ts'),
        readSource('js/repositories/repo-section.ts'),
        readSource('js/repositories/policy-controls.ts'),
    ].join('\n');
    for (const required of [
        "fetchProto('/api/settings/repositories/download-statistics', RepositoryDownloadStatisticsResponse)",
        'buildDownloadStatisticsControls(repoKey, repo)',
        '/download-statistics',
        'UpdateRepositoryDownloadStatisticsRequest',
        "{method: 'DELETE'}",
        'repos.resetDownloadStatisticsConfirm',
        'responseErrorMessage',
    ]) {
        assert.ok(combined.includes(required), `repository statistics UI is missing ${required}`);
    }
});

test('Maven, npm, Cargo, and Docker settings expose publication review with dedicated protobuf messages', async () => {
    const combined = [
        readSource('js/repositories.ts'),
        readSource('js/repositories/repo-section.ts'),
        readSource('js/repositories/policy-controls.ts'),
        readSource('js/repository-engines/maven.ts'),
    ].join('\n');
    for (const required of [
        "fetchProto('/api/settings/repositories/publication-reviews', RepositoryPublicationReviewsResponse)",
        '/publication-review',
        'UpdateRepositoryPublicationReviewRequest',
        "value: 'new_packages'",
        "value: 'every_version'",
        "hasRepositoryFeature(format, 'publicationReview')",
        'repo.allow_redeployment = false',
        "redeploymentToggle.setAttribute('disabled', '')",
    ]) {
        assert.ok(combined.includes(required), `publication review UI is missing ${required}`);
    }
    const {getRepositoryFormat, hasRepositoryFeature, isRepositoryFeatureDisabled} = await import('../js/repository-formats.ts');
    for (const id of ['maven', 'npm', 'cargo', 'docker']) {
        assert.equal(hasRepositoryFeature(getRepositoryFormat(id), 'publicationReview'), true, `${id} should support publication review`);
    }
    assert.equal(hasRepositoryFeature(getRepositoryFormat('maven'), 'layoutSwitching'), true);
    assert.equal(isRepositoryFeatureDisabled(getRepositoryFormat('npm'), 'layoutSwitching'), true);
    assert.equal(isRepositoryFeatureDisabled(getRepositoryFormat('cargo'), 'layoutSwitching'), true);
    assert.match(combined, /if \(!hasRepositoryFeature\(ctx\.format, 'layoutSwitching'\)\) return;/,
        'Maven layout controls must be gated by layoutSwitching capability');
});
