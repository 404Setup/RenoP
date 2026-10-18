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
import test from 'node:test';

const {
    createRepositoryDraft,
    extendRepositoryPlugin,
    getDisabledFeatureTags,
    getRepositoryFormat,
    hasRepositoryFeature,
    isRepositoryFeatureDisabled,
    registerRepositoryPlugin,
} = await import('../js/repository-formats.ts');

test('maven-classic inherits maven capabilities, disabled tags, and UI extensions', () => {
    const maven = getRepositoryFormat('maven');
    const classic = getRepositoryFormat('maven-classic');

    assert.equal(classic.parentId, 'maven');
    assert.equal(classic.protocol, 'maven');
    assert.equal(classic.layout, 'classic');
    assert.equal(classic.offered, false);
    assert.equal(hasRepositoryFeature(classic, 'redeployment'), true);
    assert.equal(hasRepositoryFeature(classic, 'gpg'), true);
    assert.equal(hasRepositoryFeature(classic, 'layoutSwitching'), true);
    assert.equal(isRepositoryFeatureDisabled(classic, 'browserUpload'), true);
    assert.equal(classic.disabledTags.browserUpload?.reason, maven.disabledTags.browserUpload?.reason);
    assert.deepEqual(classic.migration, maven.migration);
    assert.deepEqual(classic.snippetTabs, maven.snippetTabs);

    const renderedFields = [];
    const repo = {format: 'maven-classic'};
    classic.renderSettingsFields?.({
        repo,
        grid: {appendChild: node => renderedFields.push(node)},
        format: classic,
        controlsDisabled: false,
        notifyChange: () => {},
        buildSelect: (_options, current, onChange) => ({current, onChange}),
        buildField: (label, desc, control) => ({label, desc, control}),
        t: key => key,
    });
    assert.equal(renderedFields.length, 1);
    assert.equal(renderedFields[0].control.current, 'classic');
    renderedFields[0].control.onChange('modern');
    assert.equal(repo.format, 'maven');
});

test('native plugins inherit MANAGED_NATIVE_BASE and allow per-plugin disabled tags', () => {
    const conda = getRepositoryFormat('conda');
    const condaNative = getRepositoryFormat('conda-native');
    const conan = getRepositoryFormat('conan');

    assert.equal(condaNative.parentId, 'conda');
    assert.equal(hasRepositoryFeature(conda, 'managedNative'), true);
    assert.equal(hasRepositoryFeature(condaNative, 'managedNative'), true);
    assert.equal(hasRepositoryFeature(condaNative, 'publicationReview'), true);
    assert.equal(isRepositoryFeatureDisabled(condaNative, 'gpg'), true);
    assert.equal(isRepositoryFeatureDisabled(condaNative, 'layoutSwitching'), true);

    assert.equal(hasRepositoryFeature(conda, 'uploadHelpers'), true);
    assert.equal(isRepositoryFeatureDisabled(conan, 'browserUpload'), true);
    assert.equal(conan.disabledTags.browserUpload?.reason, 'native-client-only');
    assert.equal(isRepositoryFeatureDisabled(conan, 'uploadHelpers'), true);
    assert.equal(conan.disabledTags.uploadHelpers?.reason, 'native-client-only');
});

test('git mirror plugins inherit GIT_MIRROR_BASE draft, disabled tags, and section extensions', () => {
    const github = getRepositoryFormat('github');
    const gitlab = getRepositoryFormat('gitlab');

    for (const plugin of [github, gitlab]) {
        assert.equal(hasRepositoryFeature(plugin, 'gitMirror'), true);
        assert.equal(isRepositoryFeatureDisabled(plugin, 'mirrors'), true);
        assert.equal(isRepositoryFeatureDisabled(plugin, 'publicationReview'), true);
        assert.ok(getDisabledFeatureTags(plugin).includes('mirrors'));

        const draft = createRepositoryDraft('upstream-mirror', plugin.id);
        assert.equal(draft.format, plugin.id);
        assert.equal(draft.visibility, 'PUBLIC');
        assert.equal(draft.mirrors, undefined);
        assert.equal(draft.git_repo?.mode, 'lax');

        const appended = [];
        plugin.renderSettingsSections?.({
            repo: draft,
            body: {appendChild: node => appended.push(node)},
            format: plugin,
            controlsDisabled: true,
            notifyChange: () => {},
            buildGitRepoSection: (repo, _onChange, options) => ({repo, options}),
        });
        assert.equal(appended.length, 1);
        assert.equal(appended[0].options?.disabled, true);
    }
});

test('files tags unsupported capabilities disabled while keeping redeployment and mirrors', () => {
    const files = getRepositoryFormat('files');
    assert.equal(files.alwaysAllowRedeployment, true);
    assert.equal(files.disableDownloadStatistics, true);
    assert.equal(hasRepositoryFeature(files, 'browserUpload'), true);
    assert.equal(hasRepositoryFeature(files, 'mirrors'), true);
    assert.equal(isRepositoryFeatureDisabled(files, 'redeployment'), true);
    assert.equal(isRepositoryFeatureDisabled(files, 'gpg'), true);
    assert.equal(isRepositoryFeatureDisabled(files, 'publicationReview'), true);

    const draft = createRepositoryDraft('raw-assets', 'files');
    assert.equal(draft.allow_redeployment, true);
    assert.deepEqual(draft.mirrors, []);
});

test('extendRepositoryPlugin and registerRepositoryPlugin allow composable plugin extensions', () => {
    const cargo = getRepositoryFormat('cargo');
    const customCargo = extendRepositoryPlugin(cargo, {
        id: 'cargo-internal',
        offered: false,
        features: {
            artifactTemplate: false,
            redeployment: true,
        },
        disabledTags: {
            artifactTemplate: 'disabled-by-variant',
        },
    });
    registerRepositoryPlugin(customCargo);

    const resolved = getRepositoryFormat('cargo-internal');
    assert.equal(resolved.parentId, 'cargo');
    assert.equal(resolved.protocol, 'cargo');
    assert.equal(hasRepositoryFeature(resolved, 'redeployment'), true);
    assert.equal(resolved.disabledTags.redeployment, undefined);
    assert.equal(isRepositoryFeatureDisabled(resolved, 'artifactTemplate'), true);
    assert.equal(resolved.disabledTags.artifactTemplate?.reason, 'disabled-by-variant');
    assert.equal(resolved.mirror?.urlPlaceholder, 'https://index.crates.io/');
});

test('browser upload zone stays hidden on custom protocol engine views across transitions', () => {
    const uploadSrc = readFileSync(new URL('../js/browser/upload.ts', import.meta.url), 'utf8');
    const browserSrc = readFileSync(new URL('../js/browser.ts', import.meta.url), 'utf8');

    assert.match(uploadSrc, /getRepositoryBrowserEngine\(format\.id,\s*path\)/);
    assert.match(uploadSrc, /!\s*hasCustomBrowserEngine/);
    assert.match(browserSrc, /void updateSnippets\(path,\s*repoDetailsPromise\);\r?\n\s*void updateUploadZone\(path,\s*repoDetailsPromise \|\| undefined\);/);
});
