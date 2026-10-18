/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

const officialPackagePrefix = '/update/renop/';
const officialReleasePrefix = '/404Setup/RenoP/releases/download/';
const releaseAssetHosts = new Set<string>(['release-assets.githubusercontent.com', 'objects.githubusercontent.com']);

export function assertOfficialUpdateURL(address: string, originalAddress: string = ''): string {
    if (typeof address !== 'string' || address.includes('\\') || /\s/.test(address)) {
        throw new Error('untrusted_update_source');
    }
    const parts = address.match(/^https:\/\/([^/?#]+)(\/[^?#]*)?(?:\?[^#]*)?$/);
    if (!parts || !parts[2] || parts[2].includes('%') || parts[2].split('/').some(part => part === '.' || part === '..')) {
        throw new Error('untrusted_update_source');
    }
    const authority = parts[1];
    const pathname = parts[2];
    const officialPackage = authority === 'mvnc.pkg.one' && pathname.startsWith(officialPackagePrefix);
    const officialRelease = authority === 'github.com' && pathname.startsWith(officialReleasePrefix);
    if (!originalAddress) {
        if (!officialPackage && !officialRelease) throw new Error('untrusted_update_source');
    } else {
        const original = new URL(assertOfficialUpdateURL(originalAddress));
        if (original.hostname === 'mvnc.pkg.one' ? !officialPackage : !officialRelease && !releaseAssetHosts.has(authority)) {
            throw new Error('untrusted_update_source');
        }
    }
    return address;
}

export async function fetchOfficialUpdate(address: string, options: RequestInit = {}): Promise<Response> {
    assertOfficialUpdateURL(address);
    const response = await fetch(address, {
        ...options,
        credentials: 'omit',
        redirect: new URL(address).hostname === 'mvnc.pkg.one' ? 'error' : 'follow',
    });
    if (response.url) assertOfficialUpdateURL(response.url, address);
    else if (response.redirected) throw new Error('untrusted_update_source');
    return response;
}
