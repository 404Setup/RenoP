/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import apk from './apk.ts';
import apt from './apt.ts';
import cargo from './cargo.ts';
import conan from './conan.ts';
import condaNative from './conda-native.ts';
import conda from './conda.ts';
import docker from './docker.ts';
import files from './files.ts';
import github from './github.ts';
import gitlab from './gitlab.ts';
import mavenClassic from './maven-classic.ts';
import maven from './maven.ts';
import npm from './npm.ts';
import rpm from './rpm.ts';
import type {RepositoryPlugin} from './types.ts';

const pluginCatalog: Record<string, RepositoryPlugin> = Object.create(null);

function normalizePluginKey(format?: string): string {
    return String(format || '').trim().toLowerCase();
}

/**
 * Registers a repository protocol plugin and any declared aliases in the frontend catalog.
 */
export function registerRepositoryPlugin(plugin: RepositoryPlugin): RepositoryPlugin {
    const id = normalizePluginKey(plugin.id);
    if (!id) {
        throw new Error('Repository plugin id is required');
    }
    pluginCatalog[id] = plugin;
    for (const alias of plugin.aliases || []) {
        const aliasKey = normalizePluginKey(alias);
        if (aliasKey) {
            pluginCatalog[aliasKey] = plugin;
        }
    }
    return plugin;
}

const BUILTIN_PLUGINS: readonly RepositoryPlugin[] = [
    maven,
    mavenClassic,
    files,
    cargo,
    docker,
    npm,
    apk,
    apt,
    conda,
    condaNative,
    rpm,
    conan,
    github,
    gitlab,
];

for (const builtin of BUILTIN_PLUGINS) {
    registerRepositoryPlugin(builtin);
}

/**
 * Resolves a registered repository plugin by format id or alias, defaulting to Maven.
 */
export function getRepositoryPlugin(format?: string): RepositoryPlugin {
    const key = normalizePluginKey(format);
    return pluginCatalog[key] || maven;
}

/**
 * Lists distinct offered repository plugins registered in the catalog.
 */
export function listRepositoryPlugins(): RepositoryPlugin[] {
    return [...new Set(Object.values(pluginCatalog))].filter(plugin => plugin.offered !== false);
}

/**
 * Returns the full catalog map (including aliases and hidden variants such as maven-classic).
 */
export function getRepositoryPluginCatalog(): Readonly<Record<string, RepositoryPlugin>> {
    return pluginCatalog;
}
