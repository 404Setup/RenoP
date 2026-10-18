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

export function renderOAuthServer(): HTMLElement {
    return el('section', {
            id: 'tab-content-oauth-server',
            class: 'tab-content',
            style: 'display: none;',
            'aria-labelledby': 'oauth-server-title'
        },
        el('div', {class: 'dashboard-hero'},
            el('div', {class: 'dashboard-hero-text'},
                el('h2', {
                    id: 'oauth-server-title',
                    class: 'dashboard-title',
                    'data-i18n': 'oauthServer.title'
                }, 'OAuth applications'),
                el('p', {
                    class: 'dashboard-subtitle',
                    'data-i18n': 'oauthServer.subtitle'
                }, 'Register and manage OAuth 2.0 applications and authorizations.')
            )
        ),
        el('div', {id: 'oauth-server-content', class: 'oauth-server-content', 'aria-live': 'polite'})
    ) as HTMLElement;
}
