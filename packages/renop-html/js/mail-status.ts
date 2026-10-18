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

export const MAIL_STATUSES = [
    'queued', 'paused', 'sending', 'checking', 'accepted', 'sent',
    'delivered', 'failed', 'unknown', 'expired', 'cancelled'
] as const;

export type MailStatus = (typeof MAIL_STATUSES)[number] | 'queued_provider';

/** Localize a delivery state without rendering provider text. */
export function mailStatusLabel(status: string): string {
    let resolvedStatus: string = status;
    if (resolvedStatus === 'queued_provider') resolvedStatus = 'accepted';
    const isKnown = (MAIL_STATUSES as readonly string[]).includes(resolvedStatus);
    return t(`mail.status.${isKnown ? resolvedStatus : 'unknown'}`);
}
