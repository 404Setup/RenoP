/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {defineRepositoryPlugin, extendRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin, RepositoryPluginOverride} from './types.ts';

/**
 * Shared base plugin for managed native package repository formats (APK, APT, Conda, RPM, Conan).
 */
export const MANAGED_NATIVE_BASE: RepositoryPlugin = defineRepositoryPlugin({
    id: 'native-base',
    protocol: 'native-base',
    offered: false,
    icon: 'repositoryFiles',
    labelKey: 'repos.formatFiles',
    descriptionKey: 'repos.formatFilesDesc',
    features: {
        browserUpload: true,
        managedNative: true,
        redeployment: true,
        mirrors: true,
        publicationReview: true,
        downloadStatistics: true,
        uploadHelpers: true,
    },
    disabledTags: {
        gpg: 'managed-native-metadata-signing',
        pnpr: 'npm-only',
        signature: 'npm-only',
        artifactTemplate: 'cargo-only',
        snapshots: 'maven-only',
        releaseRetention: 'maven-only',
        versionLocks: 'maven-only',
        layoutSwitching: 'maven-only',
        gitMirror: 'git-mirror-only',
    },
    snippetTabs: Object.freeze(['native-client']),
});

/**
 * Defines a managed native package protocol plugin inheriting MANAGED_NATIVE_BASE capabilities and disabled tags.
 */
export function defineNativeRepositoryPlugin(overrides: RepositoryPluginOverride): RepositoryPlugin {
    return extendRepositoryPlugin(MANAGED_NATIVE_BASE, {
        offered: true,
        protocol: overrides.protocol || overrides.id,
        ...overrides,
    });
}
