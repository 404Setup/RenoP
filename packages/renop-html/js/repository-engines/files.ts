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
 * Raw files repository plugin descriptor.
 */

import {buildBaseRepositoryDraft, defineRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = defineRepositoryPlugin({
    id: 'files',
    protocol: 'files',
    icon: 'repositoryFiles',
    labelKey: 'repos.formatFiles',
    descriptionKey: 'repos.formatFilesDesc',
    alwaysAllowRedeployment: true,
    disableDownloadStatistics: true,
    features: {
        browserUpload: true,
        redeployment: false,
        gpg: false,
        uploadHelpers: false,
        mirrors: true,
        publicationReview: false,
        downloadStatistics: true,
    },
    disabledTags: {
        redeployment: 'always-allowed',
        gpg: 'raw-files',
        pnpr: 'npm-only',
        signature: 'npm-only',
        artifactTemplate: 'cargo-only',
        uploadHelpers: 'raw-files',
        publicationReview: 'raw-files',
        snapshots: 'maven-only',
        releaseRetention: 'maven-only',
        versionLocks: 'maven-only',
        layoutSwitching: 'maven-only',
        managedNative: 'raw-files',
        gitMirror: 'raw-files',
    },
    migration: {
        targetFormat: 'maven',
        buttonKey: 'repos.migrationToMaven',
        hintKey: 'repos.migrationToMavenHint',
        confirmKey: 'repos.migrationToMavenConfirm',
    },
    createDraft(name, plugin) {
        return {
            ...buildBaseRepositoryDraft(name, plugin),
            allow_redeployment: true,
        };
    },
    snippetTabs: Object.freeze([]),
});

export default engine;
