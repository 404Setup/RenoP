/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {makeCustomSelect} from '@renop/ui/custom-select';
import {initI18n} from '../../js/i18n.js';

try {
    await import('../../js/shell.js');
    await initI18n();
    if (new URL(location.href).searchParams.get('kind') === 'select') {
        const container = document.createElement('div');
        container.dataset.browserFixtureSelect = '';
        container.append(makeCustomSelect([
            {value: 'plain', label: 'Plain'},
            {value: 'modern', label: 'Modern'},
            {value: 'compact', label: 'Compact'},
        ], 'plain', () => {
        }));
        document.body.append(container);
    } else {
        await import('../../js/main.js');
        const {mountInlineAPITokenManager} = await import('../../js/api-tokens.js');
        mountInlineAPITokenManager();
        const deadline = Date.now() + 5000;
        let create;
        do {
            create = document.querySelector('#profile-api-token-inline-host button.pill-btn--primary');
            if (create && !create.disabled) break;
            await new Promise(resolve => setTimeout(resolve, 25));
        } while (Date.now() < deadline);
        if (!create || create.disabled) throw new Error('The API-token catalog did not load.');
        create.click();
        await new Promise(resolve => setTimeout(resolve, 350));
        if (!document.getElementById('profile-api-token-create-dialog')) throw new Error('The token draft did not open.');
    }
    window.fixtureReady = true;
} catch (error) {
    window.fixtureError = String(error);
}
