/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {postProto} from './api.js';
import {showAlert} from './alert.js';
import {t} from './i18n.js';
import {registerMessageActionHandler, registerMessageRenderer} from './messages.js';
import type {MessageRecord, RenderedMessage} from './message-types.js';
import {localizedResponseError} from './response-errors.js';
import {SUPER_TEAM_ERROR_KEYS} from './super-team-errors.js';

export interface SuperTeamInvitationPayload {
    prefix: string;
    inviter: string;
    level: number;
}

/**
 * Parse a bounded server-owned global-team invitation payload.
 * @param message - Message-center record.
 * @returns Valid payload.
 */
function invitationPayload(message: MessageRecord | null | undefined): SuperTeamInvitationPayload | null {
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
    const prefix = String(raw.prefix || '').toLowerCase();
    const inviter = String(raw.inviter || '');
    const level = Number(raw.level);
    if (prefix.length < 2 || prefix.length > 64 || !/^[a-z0-9](?:[a-z0-9_-]*[a-z0-9])$/.test(prefix) || inviter.length > 255 ||
        !Number.isInteger(level) || level < 1 || level > 4) return null;
    return {prefix, inviter, level};
}

/**
 * Render a localized global-team invitation or completed membership addition.
 * @param message - Message-center record.
 * @returns Localized presentation.
 */
function renderInvitation(message: MessageRecord): RenderedMessage {
    const payload = invitationPayload(message);
    if (!payload) return {};
    const accepted = message.action_state === 'accepted' || (message as {
        action_status?: string
    }).action_status === 'accepted';
    return accepted ? {
        title: t('superTeam.membershipAddedTitle'),
        body: t('superTeam.membershipAddedBody', {
            prefix: payload.prefix,
            inviter: payload.inviter,
            level: payload.level
        })
    } : {
        title: t('superTeam.invitationTitle'),
        body: t('superTeam.invitationBody', {
            prefix: payload.prefix,
            inviter: payload.inviter,
            level: payload.level
        })
    };
}

/**
 * Accept or reject one global-team invitation.
 * @param message - Actionable message.
 * @param decision - `accept` or `reject`.
 * @returns Whether the message center should commit the action state.
 */
async function handleInvitation(message: MessageRecord, decision: string): Promise<boolean> {
    const payload = invitationPayload(message);
    if (!payload || (decision !== 'accept' && decision !== 'reject')) {
        throw new Error('Invalid global team invitation');
    }
    const {response} = await postProto(
        `/api/super-teams/invitations/${encodeURIComponent(message.id)}/${decision}`
    );
    if (!response.ok) {
        throw await localizedResponseError(response, 'messages.actionFailed', {}, SUPER_TEAM_ERROR_KEYS);
    }
    showAlert(t(`messages.action.${decision === 'accept' ? 'accepted' : 'rejected'}`), 'success');
    window.dispatchEvent(new CustomEvent('superTeamMembershipChanged', {detail: {prefix: payload.prefix}}));
    return true;
}

registerMessageRenderer('super_team_invite', renderInvitation);
registerMessageActionHandler('super_team_invite', handleInvitation);
