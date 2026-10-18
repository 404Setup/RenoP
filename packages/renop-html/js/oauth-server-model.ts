/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface ApplicationInputValues {
    name?: string;
    description?: string;
    websiteUrl?: string;
    privacyUrl?: string;
    redirectUris?: string;
    scopes?: string[];
    publicClient?: boolean;
}

export interface ApplicationMetadataResult {
    name: string;
    description: string;
    website_url: string;
    privacy_url: string;
    redirect_uris: string[];
    scopes: string[];
    public_client: boolean;
}

export function oauthRouteFromPath(pathname?: string | null): boolean {
    const path = String(pathname || '').replace(/\/+$/, '');
    return path === '/account/applications' || path === '/oauth/consent';
}

export function applicationMetadata(values: ApplicationInputValues): ApplicationMetadataResult {
    return {
        name: (values.name || '').trim(),
        description: (values.description || '').trim(),
        website_url: (values.websiteUrl || '').trim(),
        privacy_url: (values.privacyUrl || '').trim(),
        redirect_uris: (values.redirectUris || '').split(/\r?\n/).map(value => value.trim()).filter(Boolean),
        scopes: values.scopes || [],
        public_client: Boolean(values.publicClient),
    };
}

export function rememberOAuthAuthorization(
    location: { pathname: string; search: string },
    storage?: Storage | { setItem(key: string, value: string): void } | null
): void {
    if (location.pathname !== '/oauth/consent' || !location.search) return;
    if (location.search.length > 8192) return;
    const parameters = new URLSearchParams(location.search);
    const publicParameters = new URLSearchParams();
    for (const name of ['response_type', 'client_id', 'redirect_uri', 'scope', 'state', 'code_challenge', 'code_challenge_method']) {
        for (const value of parameters.getAll(name)) publicParameters.append(name, value);
    }
    try {
        storage?.setItem('renop.oauth.authorization', publicParameters.size ? `?${publicParameters}` : '');
    } catch {
    }
}

export function pendingOAuthAuthorization(
    location: { search: string },
    storage?: Storage | { getItem(key: string): string | null } | null
): string {
    if (location.search) return location.search;
    try {
        return storage?.getItem('renop.oauth.authorization') || '';
    } catch {
        return '';
    }
}
