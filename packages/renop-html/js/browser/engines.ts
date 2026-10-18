/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {getRepositoryFormat} from '../repository-formats.ts';
import {hideCargoRepositoryView, renderCargoRepository} from './cargo.js';
import {hideDockerRepositoryView, renderDockerRepository} from './docker.js';
import {hideMavenRepositoryView, renderMavenRepository} from './maven.js';
import {hideNPMRepositoryView, renderNPMRepository} from './npm.js';
import {hideNativeRepositoryView, renderNativeRepository} from './native.js';
import {hideGitRepoRepositoryView, renderGitRepoRepository} from './git-repo.js';

export interface RepositoryBrowserEngine {
    render: (path: string, ...args: any[]) => Promise<any> | void;
    hide: () => void;
    rootOnly?: boolean;
}

const nativeView: RepositoryBrowserEngine = Object.freeze({
    render: renderNativeRepository,
    hide: hideNativeRepositoryView,
    rootOnly: true,
});

const gitRepoView: RepositoryBrowserEngine = Object.freeze({
    render: renderGitRepoRepository,
    hide: hideGitRepoRepositoryView,
});

// View lifecycle is separate from the pure format catalog so settings and icons
// do not load page controllers or create DOM listeners.
const views: Record<string, RepositoryBrowserEngine> = Object.create(null);

/** Registers a custom browser view controller for one or more repository formats. */
export function registerRepositoryBrowserEngine(formats: string | readonly string[], view: RepositoryBrowserEngine): void {
    const keys = Array.isArray(formats) ? formats : [formats];
    for (const format of keys) {
        const key = String(format || '').trim().toLowerCase();
        if (key) views[key] = view;
    }
}

registerRepositoryBrowserEngine('maven', Object.freeze({render: renderMavenRepository, hide: hideMavenRepositoryView}));
registerRepositoryBrowserEngine('cargo', Object.freeze({render: renderCargoRepository, hide: hideCargoRepositoryView}));
registerRepositoryBrowserEngine('docker', Object.freeze({render: renderDockerRepository, hide: hideDockerRepositoryView}));
registerRepositoryBrowserEngine('npm', Object.freeze({render: renderNPMRepository, hide: hideNPMRepositoryView}));
registerRepositoryBrowserEngine(['github', 'gitlab'], gitRepoView);
registerRepositoryBrowserEngine(['conan', 'conda', 'conda-native', 'apk', 'apt', 'rpm', 'yum'], nativeView);

function resolveBrowserView(format: string): RepositoryBrowserEngine | null {
    const normalized = String(format || '').trim().toLowerCase();
    if (!normalized) return null;
    if (views[normalized]) return views[normalized];
    const plugin = getRepositoryFormat(normalized);
    if (plugin?.id && views[plugin.id]) return views[plugin.id];
    if (plugin?.protocol && views[plugin.protocol]) return views[plugin.protocol];
    return null;
}

/** Return the optional custom view for a configured engine. */
export function getRepositoryBrowserEngine(format: string, path?: string): RepositoryBrowserEngine | null {
    const view = resolveBrowserView(format);
    if (view?.rootOnly && path !== undefined) {
        const parts = path.split('/').filter(Boolean);
        if (parts.length > 1 && parts[1] !== '~') return null;
    }
    return view;
}

/** Detach inactive views and invalidate their pending requests. */
export function hideOtherRepositoryEngines(format: string): void {
    const active = resolveBrowserView(format);
    for (const view of new Set(Object.values(views))) {
        if (view !== active) view.hide();
    }
}
