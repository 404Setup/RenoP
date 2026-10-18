/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

/**
 * Map a locale-relative source slug to its public page.
 */
export function docURL(slug: string): string {
    return slug.startsWith('api/') ? `/${slug}` : `/docs/${slug}`;
}

/**
 * Preserve old API bookmarks, including their query and fragment.
 */
export function canonicalPageURL(url: URL): string {
    const path = url.pathname.replace(/^\/docs\/api(?=\/|$)/, '/api');
    return path + url.search + url.hash;
}
