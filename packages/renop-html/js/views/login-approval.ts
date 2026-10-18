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

/** Create the login approval page. */
export function renderLoginApproval(): HTMLElement {
    return el('section', {
            'aria-labelledby': 'login-approval-title',
            class: 'tab-content',
            id: 'tab-content-login-approval',
            style: 'display: none;'
        },
        el('div', {class: 'account-page'},
            el('header', {class: 'account-page-heading'},
                el('renop-icon', {name: 'shieldCheck', class: 'account-page-symbol', 'aria-hidden': 'true'}),
                el('h1', {'data-i18n': 'loginApproval.title', id: 'login-approval-title'}, 'Confirm this sign-in'),
                el('p', {'data-i18n': 'loginApproval.description'}, 'A sign-in from an unfamiliar location or device was blocked. Choose whether you recognize this attempt.'),
                el('a', {class: 'account-page-back', href: '/', 'data-back': ''},
                    el('renop-icon', {name: 'chevronLeft', 'aria-hidden': 'true'}),
                    el('span', {'data-i18n': 'nav.backHome'}, 'Back to home'))
            ),
            el('form', {class: 'account-page-form', id: 'login-approval-form'},
                el('p', {class: 'account-form-error', id: 'login-approval-error', role: 'alert', hidden: true}),
                el('p', {class: 'account-form-error', id: 'login-approval-result', role: 'status', hidden: true}),
                el('div', {class: 'account-form-actions'},
                    el('button', {
                        class: 'account-submit',
                        id: 'login-approval-allow',
                        type: 'button',
                        'data-i18n': 'loginApproval.allow'
                    }, 'Allow this device'),
                    el('button', {
                        class: 'account-provider',
                        id: 'login-approval-deny',
                        type: 'button',
                        'data-i18n': 'loginApproval.deny'
                    }, 'Deny sign-in'))
            )
        )
    );
}
