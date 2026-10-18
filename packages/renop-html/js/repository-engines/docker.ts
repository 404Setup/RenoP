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
 * OCI/Docker registry plugin descriptor, mirror extensions, and snippet builders.
 */

import {buildSnippets} from './docker-snippets.ts';
import {defineRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = defineRepositoryPlugin({
    id: 'docker',
    protocol: 'docker',
    icon: 'repositoryDocker',
    labelKey: 'repos.formatDocker',
    descriptionKey: 'repos.formatDockerDesc',
    features: {
        browserUpload: false,
        uploadHelpers: false,
        redeployment: true,
        publicationReview: true,
    },
    disabledTags: {
        browserUpload: 'client-push-only',
        uploadHelpers: 'docker-registry',
        gpg: 'docker-registry',
        pnpr: 'npm-only',
        signature: 'npm-only',
        artifactTemplate: 'cargo-only',
        snapshots: 'maven-only',
        releaseRetention: 'maven-only',
        versionLocks: 'maven-only',
        layoutSwitching: 'maven-only',
        managedNative: 'docker-registry',
        gitMirror: 'docker-registry',
    },
    mirror: {
        namePlaceholder: 'Docker Hub',
        urlLabelKey: 'repos.dockerMirrorUrl',
        urlHintKey: 'repos.dockerMirrorUrlHint',
        urlPlaceholder: 'https://registry-1.docker.io',
        addRulePlaceholderKey: 'repos.dockerAddRulePlaceholder',
        emptyAllowListKey: 'repos.dockerEmptyAllowList',
        emptyDenyListKey: 'repos.dockerEmptyDenyList',
        allowListHintKey: 'repos.dockerMirrorAllowListHint',
        denyListHintKey: 'repos.dockerMirrorDenyListHint',
    },
    snippetTabs: Object.freeze(['docker-pull', 'docker-tag', 'docker-push', 'docker-login']),
    buildSnippets,
});

export default engine;
