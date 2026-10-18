/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from '../i18n.ts';
import {el} from '@renop/ui/dom';
import {createIcon} from '../components.ts';
import {listRepositoryFormats} from '../repository-formats.ts';
import type {PaginatedRepositories} from '../repository-list.ts';

/**
 * Build an engine filter toolbar supporting multi-protocol filtering across registered plugins.
 */
export function buildRepositoryListToolbar(
    selectedEngines: Set<string>,
    onFilterChange: () => void,
): HTMLElement {
    const filters = el('div', {
        class: 'repository-engine-filters',
        role: 'group',
        'aria-label': t('repos.filterByEngine'),
    });
    const allSelected = selectedEngines.size === 0;
    filters.appendChild(el('button', {
        type: 'button',
        class: `repository-engine-filter${allSelected ? ' is-active' : ''}`,
        'aria-pressed': String(allSelected),
        onclick: () => {
            selectedEngines.clear();
            onFilterChange();
        },
    }, t('repos.filterAll')));
    for (const format of listRepositoryFormats()) {
        const protocol = format.protocol || '';
        const selected = selectedEngines.has(protocol);
        filters.appendChild(el('button', {
            type: 'button',
            class: `repository-engine-filter${selected ? ' is-active' : ''}`,
            'aria-pressed': String(selected),
            onclick: () => {
                if (selected) selectedEngines.delete(protocol);
                else selectedEngines.add(protocol);
                onFilterChange();
            },
        }, createIcon(format.icon || 'repositoryFiles'), el('span', {}, t(format.labelKey || ''))));
    }
    return el('div', {class: 'repository-list-toolbar'},
        el('span', {class: 'repository-list-toolbar-label'}, t('repos.filterByEngine')),
        filters,
    );
}

/**
 * Build bounded repository-list pagination controls.
 */
export function buildRepositoryPagination(
    page: PaginatedRepositories,
    onPageChange: (nextPage: number) => void,
): HTMLElement | null {
    if (page.pages <= 1) return null;
    const previous = el('button', {
        type: 'button',
        class: 'repository-pagination-btn',
        disabled: page.page === 0,
        'aria-label': t('common.prev'),
        onclick: () => onPageChange(Math.max(0, page.page - 1)),
    }, createIcon('chevronLeft'), el('span', {}, t('common.prev')));
    const next = el('button', {
        type: 'button',
        class: 'repository-pagination-btn',
        disabled: page.page + 1 >= page.pages,
        'aria-label': t('common.next'),
        onclick: () => onPageChange(Math.min(page.pages - 1, page.page + 1)),
    }, el('span', {}, t('common.next')), createIcon('chevronRight'));
    return el('nav', {class: 'repository-list-pagination', 'aria-label': t('repos.paginationLabel')},
        el('span', {class: 'repository-pagination-info', 'aria-live': 'polite'},
            t('repos.paginationShowing', {start: page.start, end: page.end, total: page.total})),
        el('div', {class: 'repository-pagination-controls'}, previous,
            el('span', {}, `${page.page + 1} / ${page.pages}`), next),
    );
}
