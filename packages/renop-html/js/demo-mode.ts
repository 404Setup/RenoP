/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {fetchProto} from './api.js';
import {DemoInfo, type DemoInfoData} from '@renop/proto';
import {t} from './i18n.js';

export interface DemoModeState {
    enabled: boolean;
    temporary: boolean;
}

export interface DemoCredentials {
    username?: string;
    password?: string;
}

export const demoMode: DemoModeState = {enabled: false, temporary: false};
let credentials: DemoCredentials | null = null;
let loadSequence = 0;

/** Prefill only empty fields, preserving typed or browser-filled credentials. */
export function fillDemoCredentials(): void {
    if (!demoMode.enabled || !credentials) return;
    const username = document.getElementById('username') as HTMLInputElement | null;
    const password = document.getElementById('password') as HTMLInputElement | null;
    if (!username || !password || username.value || password.value) return;
    username.value = credentials.username || '';
    password.value = credentials.password || '';
}

function renderDemoMode(): void {
    const banner = document.getElementById('demo-banner');
    if (!banner) return;
    banner.hidden = !demoMode.enabled;
    banner.textContent = demoMode.enabled
        ? `${t(demoMode.temporary ? 'demo.temporary' : 'demo.readOnly')} ${t('demo.credentials')}` : '';
}

/** Load process mode before account-language synchronization and the first login screen. */
export async function initializeDemoMode(): Promise<void> {
    const sequence = ++loadSequence;
    try {
        const {response, data} = await fetchProto('/api/demo', DemoInfo);
        if (sequence !== loadSequence || !response.ok || !data) return;
        const demoData = data as DemoInfoData;
        demoMode.enabled = demoData.enabled === true;
        demoMode.temporary = demoMode.enabled && demoData.temporary === true;
        credentials = demoMode.enabled ? {username: demoData.username || '', password: demoData.password || ''} : null;
        renderDemoMode();
        fillDemoCredentials();
    } catch {
        // The existing offline screen owns startup connection failures.
    }
}
