/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface ParsedTicketRoute {
    id: string;
    root: string;
}

export interface SuperTeamTransferOptions {
    resourceType: string;
    repository?: string;
    resourceKey: string;
    resourceName: string;
    currentTeamPrefix?: string;
}

export interface TicketTarget {
    format?: string;
    repository?: string;
    name?: string;
    version?: string;
}

export interface TicketTask {
    id: string;
    kind?: string;
    resource_type?: string;
    resource_name?: string;
    resource_version?: string;
    repository?: string;
    target_team_prefix?: string;
    source_team_prefix?: string;
    review_team_prefix?: string;
    status?: string;
    ticket_status?: string;
    outcome?: string;
    title?: string;
    body?: string;
    response?: string;
    requested_by?: string;
    created_at?: number | string;
    decided_by?: string;
    decision_reason?: string;
    assignee?: string;
    escalated_by?: string;
    escalations?: number;
    admin_only?: boolean;
    actions?: string[];
    target?: TicketTarget | null;

    [key: string]: unknown;
}

export interface TicketMessage {
    id?: string;
    event_type?: string;
    author_id?: string;
    author_name?: string;
    author_role?: string;
    body?: string;
    created_at?: number | string;

    [key: string]: unknown;
}

export interface TicketMessagePage {
    messages: TicketMessage[];
    before: string;
}

export interface ReviewFile {
    id: string;
    name?: string;
    path: string;
    size?: number | string;
    critical?: boolean;

    [key: string]: unknown;
}

export interface ReviewRequestOptions extends Omit<RequestInit, 'body'> {
    body?: BodyInit | Uint8Array | null;
}
