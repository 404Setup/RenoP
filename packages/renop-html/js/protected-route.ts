/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface ProtectedRouteDeniedDetail {
    status: number;
}

/** Event emitted when the active routed page can no longer be accessed. */
export const protectedRouteDeniedEvent = 'renop:protected-route-denied';

/**
 * Ask the shell to replace the denied route with sign-in (401) or home (403).
 * @param status - HTTP status that caused the route to be abandoned.
 */
export function requestProtectedRouteExit(status = 0): void {
    window.dispatchEvent(new CustomEvent<ProtectedRouteDeniedDetail>(protectedRouteDeniedEvent, {
        detail: {status: Number(status) || 0}
    }));
}

/**
 * Leave a protected route when an API response proves that it cannot be viewed.
 * Authentication failures are normally intercepted by the shared API client;
 * this helper also accepts them for callers that use a non-throwing request.
 * @param response - Protected page response.
 * @returns Whether a route exit was requested.
 */
export function exitProtectedRouteOnDenial(response: Response | null | undefined): boolean {
    const status = Number(response?.status) || 0;
    if (status !== 401 && status !== 403) return false;
    requestProtectedRouteExit(status);
    return true;
}
