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

export type UpdateEventType =
    | 'available'
    | 'current'
    | 'check_failed'
    | 'downloading'
    | 'ready'
    | 'install_failed'
    | 'insufficient_space'
    | 'restart_failed';

const updateEvents = new Set<string>([
    'available', 'current', 'check_failed', 'downloading', 'ready',
    'install_failed', 'insufficient_space', 'restart_failed'
]);

export interface SystemUpdatePayload {
    event: UpdateEventType;
    version: string;
}

/**
 * Return a trusted, bounded system-update payload.
 * @param message - Message-center record.
 * @returns Valid update payload or null.
 */
function systemUpdatePayload(message: MessageRecord | null | undefined): SystemUpdatePayload | null {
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
    const event = String(raw.event || '').toLowerCase();
    const version = String(raw.version || '').trim();
    if (!updateEvents.has(event) || version.length > 128 || /[\0\r\n]/.test(version)) return null;
    return {event: event as UpdateEventType, version};
}

/**
 * Render one localized system-update notification without exposing backend errors.
 * @param message - Message-center record.
 * @returns Localized message presentation.
 */
function renderSystemUpdate(message: MessageRecord): RenderedMessage {
    const payload = systemUpdatePayload(message);
    if (!payload) return {};
    const values = {version: payload.version || t('common.unknown')};
    const keyMap: Record<UpdateEventType, readonly [string, string]> = {
        available: ['updaterNotice.availableTitle', 'updaterNotice.availableBody'],
        current: ['updaterNotice.currentTitle', 'updaterNotice.currentBody'],
        check_failed: ['updaterNotice.checkFailedTitle', 'updaterNotice.checkFailedBody'],
        downloading: ['updaterNotice.downloadingTitle', 'updaterNotice.downloadingBody'],
        ready: ['updaterNotice.readyTitle', 'updaterNotice.readyBody'],
        install_failed: ['updaterNotice.installFailedTitle', 'updaterNotice.installFailedBody'],
        insufficient_space: ['updaterNotice.spaceTitle', 'updaterNotice.spaceBody'],
        restart_failed: ['updaterNotice.restartFailedTitle', 'updaterNotice.restartFailedBody']
    };
    const keys = keyMap[payload.event];
    if (!keys) return {};
    return {title: t(keys[0], values), body: t(keys[1], values)};
}

registerMessageRenderer('system_update', renderSystemUpdate);
