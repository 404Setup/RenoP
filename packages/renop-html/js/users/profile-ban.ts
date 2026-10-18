/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {cachedIsManager} from '../auth.js';
import {fetchProto} from '../api.js';
import {AccountBanStatus} from '@renop/proto';
import {createIcon, runButtonAction} from '../components.js';
import {openUserBanDialog} from './ban.js';
import {t} from '../i18n.js';
import {el} from '@renop/ui/dom';

export interface UserProfileLike {
    username: string;
    own_profile?: boolean;
    deleted_at?: number | string | null;
}

/** Add the existing suspension editor directly to another user's public profile for administrators. */
export function createProfileBanAction(profile: UserProfileLike): HTMLElement | null {
    if (!cachedIsManager || profile.own_profile || Number(profile.deleted_at) > 0) return null;
    const button = el('button', {type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm manager-only'},
        createIcon('warning'), el('span', {}, t('users.manageBan'))) as HTMLButtonElement;
    const refresh = async () => {
        try {
            const {
                response,
                data: status
            } = await fetchProto(`/api/users/${encodeURIComponent(profile.username)}/ban`, AccountBanStatus);
            if (!response.ok || !status) return;
            if (!button.isConnected || !cachedIsManager) return;
            button.disabled = Boolean(!status.ban && status.protected_role);
            button.title = button.disabled ? t('users.banProtected') : '';
            button.replaceChildren(createIcon('warning'), el('span', {}, t(status.ban ? 'users.unban' : 'users.ban')));
        } catch {
            // Opening the editor retries a failed status load through the normal error UI.
        }
    };
    button.addEventListener('click', () => {
        if (cachedIsManager) void runButtonAction(button, () => openUserBanDialog({name: profile.username}, refresh));
    });
    void refresh();
    return button;
}
