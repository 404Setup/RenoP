/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {
    buildBaseRepositoryDraft,
    extendRepositoryPlugin,
    getDisabledFeatureTags,
    hasRepositoryFeature,
    isRepositoryFeatureDisabled,
} from './repository-engines/plugin.ts';
import {getRepositoryPlugin, listRepositoryPlugins, registerRepositoryPlugin,} from './repository-engines/registry.ts';
import type {RepositoryPlugin} from './repository-engines/types.ts';

export interface RepositoryEngineDescriptor extends RepositoryPlugin {
    name?: string;
    label?: string;
}

export interface RepositoryDraftPayload {
    name: string;
    format: string;
    visibility: 'PUBLIC' | 'PRIVATE';
    mirrors?: string[];
    allow_redeployment?: boolean;
    require_gpg_signature?: boolean;
    pnpr_enabled?: boolean;
    require_signature?: boolean;
    git_repo?: Record<string, any>;

    [key: string]: any;
}

const RESERVED_REPOSITORY_NAMES = new Set<string>([
    'api', 'assets', 'css', 'js', 'svg', 'javadoc', 'javadocs', 'cargodoc', 'cargodocs', 'cratedoc', 'cratedocs', 'v2',
    'dashboard', 'users', 'repositories', 'settings', 'account', 'user', 'domain', 'team',
]);

export {
    extendRepositoryPlugin,
    getDisabledFeatureTags,
    hasRepositoryFeature,
    isRepositoryFeatureDisabled,
    registerRepositoryPlugin,
};

/**
 * Return the canonical plugin descriptor for a repository format.
 */
export function getRepositoryFormat(format?: string): RepositoryEngineDescriptor {
    return getRepositoryPlugin(format);
}

/**
 * Return every repository format offered during creation.
 */
export function listRepositoryFormats(): RepositoryEngineDescriptor[] {
    return listRepositoryPlugins();
}

/**
 * Build a new repository payload with only fields supported by its format plugin.
 */
export function createRepositoryDraft(name: string, format?: string): RepositoryDraftPayload {
    const descriptor = getRepositoryFormat(format);
    if (typeof descriptor.createDraft === 'function') {
        return descriptor.createDraft(name, descriptor) as RepositoryDraftPayload;
    }
    return buildBaseRepositoryDraft(name, descriptor) as RepositoryDraftPayload;
}

/**
 * Validate the strict top-level slug required for newly created repositories.
 */
export function isValidRepositorySlug(name: string): boolean {
    const value = String(name || '');
    return value.length <= 64
        && /^[a-z]+(?:-[a-z]+)*$/.test(value)
        && !RESERVED_REPOSITORY_NAMES.has(value);
}
