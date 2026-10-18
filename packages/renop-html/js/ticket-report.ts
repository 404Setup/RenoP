/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';
import {cachedIsLoggedIn} from './auth.js';
import {runButtonAction} from './components.js';
import {t} from './i18n.js';
import {openTicketComposer} from './tickets.js';

export interface TicketReportTarget {
    format?: string;
    name?: string;
    version?: string;
    repository?: string;

    [key: string]: string | number | boolean | undefined;
}

export function createTicketReportButton(target: TicketReportTarget, unavailable: boolean = false): HTMLButtonElement {
    return el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        hidden: unavailable || !cachedIsLoggedIn,
        onclick: (event: MouseEvent) => {
            const currentTarget = event.currentTarget as HTMLElement | null;
            if (!unavailable && cachedIsLoggedIn && currentTarget) {
                return runButtonAction(currentTarget, () => openTicketComposer(target));
            }
        }
    }, t(target.version ? 'ticket.reportVersion' : 'ticket.report')) as HTMLButtonElement;
}
