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
 * Maven repository plugin descriptor, layout switcher, and snippet builders.
 */

import {buildSnippets} from './maven-snippets.ts';
import {buildBaseRepositoryDraft, defineRepositoryPlugin, hasRepositoryFeature} from './plugin.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = defineRepositoryPlugin({
    id: 'maven',
    protocol: 'maven',
    layout: 'modern',
    icon: 'repositoryMaven',
    labelKey: 'repos.formatMaven',
    descriptionKey: 'repos.formatMavenDesc',
    features: {
        browserUpload: false,
        redeployment: true,
        gpg: true,
        publicationReview: true,
        snapshots: true,
        releaseRetention: true,
        versionLocks: true,
        layoutSwitching: true,
    },
    disabledTags: {
        browserUpload: 'client-deploy-only',
        pnpr: 'npm-only',
        signature: 'npm-only',
        artifactTemplate: 'cargo-only',
        managedNative: 'maven-protocol',
        gitMirror: 'maven-protocol',
    },
    migration: {
        targetFormat: 'files',
        buttonKey: 'repos.migrationToFiles',
        hintKey: 'repos.migrationToFilesHint',
        confirmKey: 'repos.migrationToFilesConfirm',
    },
    createDraft(name, plugin) {
        return {
            ...buildBaseRepositoryDraft(name, plugin),
            allow_redeployment: false,
            require_gpg_signature: false,
        };
    },
    renderSettingsFields(ctx) {
        if (!hasRepositoryFeature(ctx.format, 'layoutSwitching')) return;
        const layoutSelect = ctx.buildSelect(
            [
                { value: 'modern', label: ctx.t('repos.mavenLayoutModern') },
                { value: 'classic', label: ctx.t('repos.mavenLayoutClassic') },
            ],
            ctx.format.layout || 'modern',
            (value) => {
                ctx.repo.format = value === 'classic' ? 'maven-classic' : 'maven';
                ctx.notifyChange();
            },
        );
        ctx.grid.appendChild(ctx.buildField(ctx.t('repos.mavenLayout'), ctx.t('repos.mavenLayoutDesc'), layoutSelect));
    },
    snippetTabs: Object.freeze(['maven', 'gradle-kotlin', 'gradle-groovy', 'sbt']),
    buildSnippets,
});

export default engine;
