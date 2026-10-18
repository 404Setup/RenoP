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
import {localizedResponseError} from './response-errors.js';

export interface MavenInvitationPayload {
    domain: string;
    inviter: string;
    level: number;
}

/**
 * Return a trusted, bounded Maven invitation payload from a server message.
 * @param message - Message-center record.
 * @returns Valid invitation payload.
 */
function mavenInvitationPayload(message: MessageRecord | null | undefined): MavenInvitationPayload | null {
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
    const domain = String(raw.domain || '');
    const inviter = String(raw.inviter || '');
    const level = Number(raw.level);
    if (!domain || domain.length > 255 || !inviter || inviter.length > 255) return null;
    if (!Number.isInteger(level) || level < 0 || level > 4) return null;
    return {domain, inviter, level};
}

/**
 * Render localized Maven domain invitation text.
 * @param message - Message-center record.
 * @returns Localized message presentation.
 */
function renderMavenInvitation(message: MessageRecord): RenderedMessage {
    const payload = mavenInvitationPayload(message);
    if (!payload) return {};
    return {
        title: t('maven.inviteTitle'),
        body: t('maven.inviteBody', {
            inviter: payload.inviter,
            domain: payload.domain,
            level: payload.level
        })
    };
}

/**
 * Accept or reject a Maven domain invitation.
 * @param message - Actionable invitation message.
 * @param decision - `accept` or `reject`.
 * @returns Whether the message center should commit the local action state.
 */
async function handleMavenInvitation(message: MessageRecord, decision: string): Promise<boolean> {
    const payload = mavenInvitationPayload(message);
    if (!payload || (decision !== 'accept' && decision !== 'reject')) {
        throw new Error('Invalid Maven domain invitation');
    }
    const endpoint = `/api/maven/invitations/${encodeURIComponent(message.id)}/${decision}`;
    const response = await apiRequest(endpoint, {method: 'POST'});
    if (!response.ok) throw await localizedResponseError(response, 'messages.actionFailed');
    showAlert(t(decision === 'accept' ? 'maven.inviteAccepted' : 'maven.inviteRejected'), 'success');
    window.dispatchEvent(new CustomEvent('mavenMembershipChanged', {
        detail: {domain: payload.domain}
    }));
    return true;
}

registerMessageRenderer('maven_domain_invite', renderMavenInvitation);
registerMessageActionHandler('maven_domain_invite', handleMavenInvitation);
