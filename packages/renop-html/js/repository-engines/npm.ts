/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

/**
 * npm registry plugin descriptor, mirror extensions, and snippet builders.
 */

import {buildSnippets} from './npm-snippets.ts';
import {buildBaseRepositoryDraft, defineRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = defineRepositoryPlugin({
    id: 'npm',
    protocol: 'npm',
    icon: 'repositoryNpm',
    labelKey: 'repos.formatNpm',
    descriptionKey: 'repos.formatNpmDesc',
    features: {
        browserUpload: false,
        uploadHelpers: false,
        pnpr: true,
        signature: true,
        publicationReview: true,
    },
    disabledTags: {
        browserUpload: 'client-publish-only',
        uploadHelpers: 'npm-protocol',
        redeployment: 'immutable-npm-versions',
        gpg: 'uses-npm-signature-policy',
        artifactTemplate: 'cargo-only',
        snapshots: 'maven-only',
        releaseRetention: 'maven-only',
        versionLocks: 'maven-only',
        layoutSwitching: 'maven-only',
        managedNative: 'npm-protocol',
        gitMirror: 'npm-protocol',
    },
    mirror: {
        namePlaceholder: 'npmjs',
        urlLabelKey: 'repos.npmMirrorUrl',
        urlHintKey: 'repos.npmMirrorUrlHint',
        urlPlaceholder: 'https://registry.npmjs.org/',
        addRulePlaceholderKey: 'repos.npmAddRulePlaceholder',
        emptyAllowListKey: 'repos.npmEmptyAllowList',
        emptyDenyListKey: 'repos.npmEmptyDenyList',
        allowListHintKey: 'repos.npmMirrorAllowListHint',
        denyListHintKey: 'repos.npmMirrorDenyListHint',
    },
    createDraft(name, plugin) {
        return {
            ...buildBaseRepositoryDraft(name, plugin),
            pnpr_enabled: false,
            require_signature: false,
        };
    },
    snippetTabs: Object.freeze(['npm-config', 'npm-install', 'npm-publish']),
    buildSnippets,
});

export default engine;
