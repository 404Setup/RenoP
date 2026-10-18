/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface MessageRecord {
    id: string;
    kind: string;
    title?: string;
    body?: string;
    payload?: string | Record<string, string | number | boolean | null | undefined>;
    read?: boolean;
    created_at?: number | string;
    action_kind?: string;
    action_state?: string;
    action_status?: string;
}

export interface RenderedMessage {
    title?: string;
    body?: string;
}

export type MessageRenderer = (message: MessageRecord) => RenderedMessage;
export type MessageActionHandler = (message: MessageRecord, decision: string) => Promise<boolean>;
