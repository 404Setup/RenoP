/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createRenopSDK, RenopSDK} from 'renop-ts-sdk';

let sharedSDK: RenopSDK | null = null;

/**
 * Returns a singleton instance of the RenoP TypeScript SDK configured for the active origin.
 */
export function getSharedSDK(): RenopSDK {
    if (!sharedSDK) {
        const origin = typeof window !== 'undefined' ? window.location.origin : '';
        sharedSDK = createRenopSDK({
            baseURL: origin || 'http://localhost:8080',
        });
    }
    return sharedSDK;
}

export {RenopSDK, createRenopSDK};
export default getSharedSDK;
