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
import type {TrafficToolsUI} from './traffic-tools.js';

export async function openTrafficLogs(ui: TrafficToolsUI): Promise<void> {
    const {fetchProto, RenopDialog, runUIAction, t, localizedResponseError, formatTimestamp, getTrafficLogs} = ui;
    const body = el('div', {class: 'cfg-fields'});
    const list = el('div', {class: 'cfg-fields'});
    const more = el('button', {type: 'button', class: 'pill-btn'}, t('trafficLogs.more')) as HTMLButtonElement;
    let cursor = '';
    const load = async (): Promise<void> => {
        const data = await getTrafficLogs(cursor || undefined);
        if (!data) throw new Error('Traffic logs request failed');
        for (const log of data.logs || []) {
            const row = el('dl', {class: 'traffic-log-entry'});
            const keys: Array<keyof typeof log> = ['created_at', 'username', 'ip', 'file', 'repository', 'path', 'deducted_bytes', 'threads', 'resumed'];
            for (const key of keys) {
                const rawVal = log[key];
                const value = key === 'created_at' ? formatTimestamp(Number(rawVal)) : key === 'resumed' ? t(rawVal ? 'common.yes' : 'common.no') : String(rawVal ?? '');
                row.append(el('dt', {}, t(`trafficLogs.${key}`)), el('dd', {}, value));
            }
            list.append(row);
        }
        cursor = data.next_cursor || '';
        more.hidden = !cursor;
        if (!list.childElementCount) list.append(el('p', {}, t('trafficLogs.empty')));
    };
    more.addEventListener('click', () => {
        void runUIAction(more, load, {errorKey: 'trafficCards.failed'});
    });
    body.append(el('p', {}, t('trafficLogs.retention')), list, more);
    await load();
    await RenopDialog.show({title: t('trafficLogs.title'), body, maxWidth: '1000px'});
}
