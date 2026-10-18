/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {getRepositoryFormat} from './repository-formats.ts';

const repositoryNameCollator = new Intl.Collator(undefined, {numeric: true, sensitivity: 'base'});

export interface RepositoryEntryLike {
    format?: string;

    [key: string]: string | number | boolean | object | undefined;
}

export interface PaginatedRepositories {
    names: string[];
    page: number;
    pages: number;
    total: number;
    start: number;
    end: number;
}

/**
 * Return repository names in stable natural-name order, optionally limited to selected engines.
 */
export function sortedRepositoryNames(
    repositories: Record<string, RepositoryEntryLike | null | undefined> | null | undefined,
    selectedEngines: Iterable<string> = []
): string[] {
    const selected = new Set(selectedEngines);
    return Object.keys(repositories || {})
        .filter(name => selected.size === 0 || selected.has(getRepositoryFormat(repositories?.[name]?.format || '').protocol || ''))
        .sort(repositoryNameCollator.compare);
}

/**
 * Clamp and slice a repository-name list into one bounded page.
 */
export function paginateRepositoryNames(
    names: string[] | null | undefined,
    requestedPage: number,
    pageSize: number = 10
): PaginatedRepositories {
    const safeNames = Array.isArray(names) ? names : [];
    const safePageSize = Number.isInteger(pageSize) && pageSize > 0 ? pageSize : 10;
    const pages = Math.max(1, Math.ceil(safeNames.length / safePageSize));
    const requested = Number.isInteger(requestedPage) && requestedPage >= 0 ? requestedPage : 0;
    const page = Math.min(requested, pages - 1);
    const offset = page * safePageSize;
    const pageNames = safeNames.slice(offset, offset + safePageSize);
    return {
        names: pageNames,
        page,
        pages,
        total: safeNames.length,
        start: pageNames.length > 0 ? offset + 1 : 0,
        end: offset + pageNames.length,
    };
}
