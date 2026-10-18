/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from './i18n.js';
import {registerMessageRenderer} from './messages.js';
import type {MessageRecord, RenderedMessage} from './message-types.js';

export interface TeamRemovalPayload {
    format: string;
    repository: string;
    package: string;
}

/**
 * Return a trusted package-team removal payload without accepting operator metadata.
 * @param message - Message-center record.
 * @returns Valid removal payload or null.
 */
function teamRemovalPayload(message: MessageRecord | null | undefined): TeamRemovalPayload | null {
    let payload = message?.payload;
    if (typeof payload === 'string' && payload) {
        try {
            payload = JSON.parse(payload);
        } catch {
            return null;
        }
    }
    if (!payload || typeof payload !== 'object') return null;
    const raw = payload as Record<string, string | number | boolean | null | undefined>;
    const format = String(raw.format || '').toLowerCase();
    const repository = String(raw.repository || '');
    const packageName = String(raw.package || '');
    if (!['cargo', 'docker', 'maven', 'npm'].includes(format)) return null;
    if (!packageName || packageName.length > 255 || /[\0\r\n]/.test(packageName)) return null;
    if (format !== 'maven' && (!repository || repository.length > 64 || /[\0\r\n]/.test(repository))) return null;
    return {format, repository, package: packageName};
}

/**
 * Render a localized removal notice that intentionally omits the operator.
 * @param message - Message-center record.
 * @returns Localized message presentation.
 */
function renderTeamRemoval(message: MessageRecord): RenderedMessage {
    const payload = teamRemovalPayload(message);
    if (!payload) return {};
    return {
        title: t('team.removedTitle'),
        body: payload.format === 'maven'
            ? t('team.removedMavenBody', {domain: payload.package})
            : t('team.removedRepositoryBody', {repository: payload.repository, package: payload.package})
    };
}

registerMessageRenderer('package_team_removed', renderTeamRemoval);
