/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {apiRequest} from './api.js';
import {showAlert} from './alert.js';
import {t} from './i18n.js';
import {registerMessageActionHandler, registerMessageRenderer} from './messages.js';
import type {MessageRecord, RenderedMessage} from './message-types.js';
import {npmResponseError} from './npm-errors.js';

export interface NPMInvitationPayload {
    repository: string;
    package: string;
    inviter: string;
    level: number;
}

/**
 * Validate a bounded npm invitation message payload.
 * @param message - Message-center record.
 * @returns Trusted payload.
 */
function npmInvitationPayload(message: MessageRecord | null | undefined): NPMInvitationPayload | null {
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
    const repository = String(raw.repository || '');
    const packageName = String(raw.package || '');
    const inviter = String(raw.inviter || '');
    const level = Number(raw.level);
    if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(repository) || repository.length > 64) return null;
    if (!packageName || packageName.length > 214 || /[\0\r\n]/.test(packageName)) return null;
    if (!inviter || inviter.length > 255 || /[\0\r\n]/.test(inviter)) return null;
    if (!Number.isInteger(level) || level < 0 || level > 4) return null;
    return {repository, package: packageName, inviter, level};
}

/**
 * Render localized npm invitation copy.
 * @param message - Message-center record.
 * @returns Localized presentation.
 */
function renderNPMInvitation(message: MessageRecord): RenderedMessage {
    const payload = npmInvitationPayload(message);
    if (!payload) return {};
    return {
        title: t('npm.inviteTitle'),
        body: t('npm.inviteBody', {
            repository: payload.repository,
            package: payload.package,
            inviter: payload.inviter,
            level: payload.level
        })
    };
}

/**
 * Accept or reject an npm package invitation.
 * @param message - Actionable message.
 * @param decision - `accept` or `reject`.
 * @returns Whether the local message action should commit.
 */
async function handleNPMInvitation(message: MessageRecord, decision: string): Promise<boolean> {
    const payload = npmInvitationPayload(message);
    if (!payload || (decision !== 'accept' && decision !== 'reject')) {
        throw new Error('Invalid npm package invitation');
    }
    const response = await apiRequest(
        `/api/npm/repositories/${encodeURIComponent(payload.repository)}/invitations/${encodeURIComponent(message.id)}/${decision}`,
        {method: 'POST'}, {logoutOnForbidden: false}
    );
    if (!response.ok) throw new Error(npmResponseError(response, 'messages.actionFailed'));
    showAlert(t(decision === 'accept' ? 'npm.inviteAccepted' : 'npm.inviteRejected'), 'success');
    window.dispatchEvent(new CustomEvent('npmMembershipChanged', {
        detail: {repository: payload.repository, package: payload.package}
    }));
    return true;
}

registerMessageRenderer('npm_package_invite', renderNPMInvitation);
registerMessageActionHandler('npm_package_invite', handleNPMInvitation);
