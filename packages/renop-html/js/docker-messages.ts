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
import {dockerResponseError} from './docker-errors.js';
import {t} from './i18n.js';
import {registerMessageActionHandler, registerMessageRenderer} from './messages.js';
import type {MessageRecord, RenderedMessage} from './message-types.js';

export interface DockerInvitationPayload {
    repository: string;
    image: string;
    inviter: string;
    level: number;
}

/**
 * Return a trusted, bounded Docker invitation payload from a server message.
 * @param message - Message-center record.
 * @returns Valid invitation payload.
 */
function dockerInvitationPayload(message: MessageRecord | null | undefined): DockerInvitationPayload | null {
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
    const image = String(raw.image || '');
    const inviter = String(raw.inviter || '');
    const level = Number(raw.level);
    if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(repository) || repository.length > 64) return null;
    if (!image || image.length > 255 || !inviter || inviter.length > 255) return null;
    if (!Number.isInteger(level) || level < 0 || level > 4) return null;
    return {repository, image, inviter, level};
}

/**
 * Render localized Docker invitation text.
 * @param message - Message-center record.
 * @returns Localized message presentation.
 */
function renderDockerInvitation(message: MessageRecord): RenderedMessage {
    const payload = dockerInvitationPayload(message);
    if (!payload) {
        return {title: t('docker.inviteTitle'), body: t('docker.invitationInvalid')};
    }
    return {
        title: t('docker.inviteTitle'),
        body: t('docker.inviteBody', {
            inviter: payload.inviter,
            image: payload.image,
            level: payload.level
        })
    };
}

/**
 * Accept or reject a Docker image invitation.
 * @param message - Actionable invitation message.
 * @param decision - `accept` or `reject`.
 * @returns Whether the message center should commit the local action state.
 */
async function handleDockerInvitation(message: MessageRecord, decision: string): Promise<boolean> {
    const payload = dockerInvitationPayload(message);
    if (!payload || (decision !== 'accept' && decision !== 'reject')) {
        throw new Error(t('docker.invitationInvalid'));
    }
    const endpoint = `/api/docker/repositories/${encodeURIComponent(payload.repository)}/invitations/${encodeURIComponent(message.id)}/${decision}`;
    const response = await apiRequest(endpoint, {method: 'POST'});
    if (!response.ok) {
        throw new Error(dockerResponseError(response, 'docker.inviteActionFailed'));
    }
    showAlert(t(decision === 'accept' ? 'docker.inviteAccepted' : 'docker.inviteRejected'), 'success');
    window.dispatchEvent(new CustomEvent('dockerMembershipChanged', {
        detail: {repository: payload.repository, image: payload.image}
    }));
    return true;
}

registerMessageRenderer('docker_image_invite', renderDockerInvitation);
registerMessageActionHandler('docker_image_invite', handleDockerInvitation);
