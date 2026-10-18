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

export function renderTrafficResetCard(message: MessageRecord): RenderedMessage {
    const payload = message?.payload;
    let parsed: Record<string, unknown> | null = null;
    if (typeof payload === 'string' && payload) {
        try {
            parsed = JSON.parse(payload);
        } catch {
            parsed = null;
        }
    } else if (payload && typeof payload === 'object') {
        parsed = payload as Record<string, unknown>;
    }
    const rawKind = (parsed && typeof parsed.kind === 'string' && parsed.kind) || '';
    const kindLabel = rawKind ? (t(`trafficCards.kind.${rawKind}`) || rawKind) : '';
    const title = t('trafficCards.messageTitle') || 'Traffic reset card received';
    const body = kindLabel
        ? (t('trafficCards.messageBody', {kind: kindLabel}) || `You received a ${kindLabel} card.`)
        : (message?.body || title);
    return {title, body};
}

registerMessageRenderer('traffic_reset_card', renderTrafficResetCard);
