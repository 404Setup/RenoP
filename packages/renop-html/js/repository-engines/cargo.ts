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
 * Cargo sparse crate registry plugin descriptor, mirror extensions, and snippet builders.
 */

import {buildSnippets} from './cargo-snippets.ts';
import {defineRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = defineRepositoryPlugin({
    id: 'cargo',
    protocol: 'cargo',
    icon: 'repositoryCargo',
    labelKey: 'repos.formatCargo',
    descriptionKey: 'repos.formatCargoDesc',
    features: {
        browserUpload: false,
        uploadHelpers: false,
        artifactTemplate: true,
        publicationReview: true,
    },
    disabledTags: {
        browserUpload: 'client-publish-only',
        uploadHelpers: 'cargo-protocol',
        redeployment: 'immutable-crate-versions',
        gpg: 'cargo-protocol',
        pnpr: 'npm-only',
        signature: 'npm-only',
        snapshots: 'maven-only',
        releaseRetention: 'maven-only',
        versionLocks: 'maven-only',
        layoutSwitching: 'maven-only',
        managedNative: 'cargo-protocol',
        gitMirror: 'cargo-protocol',
    },
    mirror: {
        namePlaceholder: 'crates.io',
        urlLabelKey: 'repos.cargoMirrorUrl',
        urlHintKey: 'repos.cargoMirrorUrlHint',
        urlPlaceholder: 'https://index.crates.io/',
        addRulePlaceholderKey: 'repos.cargoAddRulePlaceholder',
        emptyAllowListKey: 'repos.cargoEmptyAllowList',
        emptyDenyListKey: 'repos.cargoEmptyDenyList',
        allowListHintKey: 'repos.cargoMirrorAllowListHint',
        denyListHintKey: 'repos.cargoMirrorDenyListHint',
        artifactPlaceholder: 'https://static.crates.io/crates/{crate}/{crate}-{version}.crate',
    },
    snippetTabs: Object.freeze(['cargo-registry', 'cargo-source', 'cargo-login', 'cargo-publish']),
    buildSnippets,
});

export default engine;
