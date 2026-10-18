/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {apiRequest} from '../api.ts';
import {createResourceLockButton} from '../resource-locks.ts';
import type {TicketTask} from './types.ts';

/**
 * Build a moderation resource lock button for a ticket if applicable.
 * @param task - Review/Ticket task.
 * @param onRefresh - Callback on lock change.
 * @returns Lock button or null.
 */
export function buildTaskResourceLockButton(task: TicketTask, onRefresh: () => void | Promise<void>): HTMLElement | null {
    const type = task.target?.format || task.resource_type || '';
    const name = task.target?.name || task.resource_name || '';
    const repo = task.target?.repository || task.repository || '';
    const version = task.target?.version || task.resource_version || '';

    if (!name) return null;

    let lockReq: ((mode: string, reason: string, reasonText: string) => Promise<Response>) | null = null;
    let resourceTitle = name;

    if (type === 'npm' || type === 'npm_package') {
        if (!repo) return null;
        resourceTitle = version ? `${name}@${version}` : name;
        lockReq = (mode: string, reason: string, reasonText: string) => apiRequest(
            `/api/npm/repositories/${encodeURIComponent(repo)}/locks?package=${encodeURIComponent(name)}`, {
                method: mode ? 'PUT' : 'DELETE',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({version: version || '', mode, reason, reason_text: reasonText})
            }
        );
    } else if (type === 'cargo' || type === 'cargo_package') {
        if (!repo) return null;
        resourceTitle = version ? `${name} ${version}` : name;
        lockReq = (mode: string, reason: string, reasonText: string) => apiRequest(
            `/api/cargo/repositories/${encodeURIComponent(repo)}/crates/${encodeURIComponent(name)}/locks`, {
                method: mode ? 'PUT' : 'DELETE',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({version: version || '', mode, reason, reason_text: reasonText})
            }
        );
    } else if (type === 'docker' || type === 'docker_image') {
        if (!repo) return null;
        resourceTitle = version ? `${name}:${version}` : name;
        lockReq = (mode: string, reason: string, reasonText: string) => apiRequest(
            `/api/docker/repositories/${encodeURIComponent(repo)}/locks?image=${encodeURIComponent(name)}`, {
                method: mode ? 'PUT' : 'DELETE',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({version: version || '', mode, reason, reason_text: reasonText})
            }
        );
    } else if (type === 'maven' || type === 'maven_artifact') {
        if (!repo) return null;
        let group = '', artifact: string;
        if (name.includes(':')) {
            [group, artifact] = name.split(':');
        } else if (name.includes('/')) {
            [group, artifact] = name.split('/');
        } else {
            artifact = name;
        }
        resourceTitle = version ? `${name} ${version}` : name;
        const q = new URLSearchParams({group, artifact});
        lockReq = (mode: string, reason: string, reasonText: string) => apiRequest(
            `/api/maven/repositories/${encodeURIComponent(repo)}/package/locks?${q}`, {
                method: mode ? 'PUT' : 'DELETE',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({version: version || '', mode, reason, reason_text: reasonText})
            }
        );
    } else if (type === 'maven_domain' || type === 'maven-domain') {
        resourceTitle = name;
        lockReq = (mode: string, reason: string, reasonText: string) => apiRequest(
            `/api/maven/domains/${encodeURIComponent(name)}/locks`, {
                method: mode ? 'PUT' : 'DELETE',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({mode, reason, reason_text: reasonText})
            }
        );
    } else if (type === 'superteam') {
        const prefix = name || task.target_team_prefix || task.source_team_prefix || '';
        if (!prefix) return null;
        resourceTitle = prefix;
        lockReq = (mode: string, reason: string, reasonText: string) => apiRequest(
            `/api/super-teams/${encodeURIComponent(prefix)}/locks`, {
                method: mode ? 'PUT' : 'DELETE',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({mode, reason, reason_text: reasonText})
            }
        );
    }

    if (!lockReq) return null;

    return createResourceLockButton({
        locks: [],
        name: resourceTitle,
        request: lockReq,
        onSuccess: onRefresh
    });
}
