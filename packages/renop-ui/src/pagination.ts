/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from './dom.ts';
import {morphElementHeight} from './height-anim.ts';

/**
 * Clamp a zero-based page to a bounded collection.
 */
export function clampCollectionPage(page: number, totalItems: number, pageSize: number): number {
    const pages = Math.max(1, Math.ceil(Math.max(0, totalItems) / Math.max(1, pageSize)));
    return Math.max(0, Math.min(Math.trunc(Number(page) || 0), pages - 1));
}

export interface PaginationSummaryState {
    page: number;
    pages: number;
    total: number;
}

export interface CollectionPagerOptions {
    page: number;
    totalItems: number;
    pageSize: number;
    previousLabel: string;
    nextLabel: string;
    summary: (state: PaginationSummaryState) => string;
    onPageChange: (page: number) => void;
}

/**
 * Create a responsive previous/summary/next pager without dense numbered buttons.
 */
function createCollectionPager({
                                   page,
                                   totalItems,
                                   pageSize,
                                   previousLabel,
                                   nextLabel,
                                   summary,
                                   onPageChange,
                               }: CollectionPagerOptions): HTMLElement | null {
    const pages = Math.max(1, Math.ceil(totalItems / pageSize));
    if (pages <= 1) return null;
    const previous = el('button', {
        type: 'button',
        class: 'renop-pagination-btn',
        disabled: page === 0,
        'aria-label': previousLabel,
    }, previousLabel);
    const next = el('button', {
        type: 'button',
        class: 'renop-pagination-btn',
        disabled: page >= pages - 1,
        'aria-label': nextLabel,
    }, nextLabel);
    previous.addEventListener('click', () => onPageChange(page - 1));
    next.addEventListener('click', () => onPageChange(page + 1));
    const status = summary({page: page + 1, pages, total: totalItems});
    return el('nav', {class: 'renop-pagination', 'aria-label': status},
        previous,
        el('span', {class: 'renop-pagination-summary', 'aria-live': 'polite'}, status),
        next,
    );
}

export interface PaginatedCollectionOptions<T> {
    list: HTMLElement;
    pager: HTMLElement;
    items: readonly T[];
    pageSize?: number;
    initialPage?: number;
    renderItem: (item: T, index: number) => Node | null;
    renderEmpty?: () => Node | null;
    previousLabel: string;
    nextLabel: string;
    summary: (state: PaginationSummaryState) => string;
    onPageChanged?: (page: number) => void;
}

export interface PaginatedCollectionController<T> {
    page: () => number;
    setPage: (page: number) => Promise<void>;
    setItems: (nextItems: readonly T[], preservePage?: boolean) => Promise<void>;
}

/**
 * Render an in-memory collection in bounded animated pages.
 */
export function createPaginatedCollection<T>({
                                                 list,
                                                 pager,
                                                 items,
                                                 pageSize = 8,
                                                 initialPage = 0,
                                                 renderItem,
                                                 renderEmpty,
                                                 previousLabel,
                                                 nextLabel,
                                                 summary,
                                                 onPageChanged,
                                             }: PaginatedCollectionOptions<T>): PaginatedCollectionController<T> {
    let collection: T[] = Array.isArray(items) ? items.slice() : [];
    const boundedPageSize = Math.max(1, Math.min(100, Math.trunc(Number(pageSize) || 8)));
    let currentPage = clampCollectionPage(initialPage, collection.length, boundedPageSize);

    const replacePage = (): void => {
        const start = currentPage * boundedPageSize;
        const pageItems = collection.slice(start, start + boundedPageSize);
        const nodes: Node[] = pageItems
            .map((item, index) => renderItem(item, start + index))
            .filter((node): node is Node => node !== null);
        if (nodes.length === 0 && typeof renderEmpty === 'function') {
            const empty = renderEmpty();
            if (empty) nodes.push(empty);
        }
        list.replaceChildren(...nodes);
        list.classList.remove('renop-page-enter');
        void list.offsetWidth;
        list.classList.add('renop-page-enter');
        pager.replaceChildren();
        const control = createCollectionPager({
            page: currentPage,
            totalItems: collection.length,
            pageSize: boundedPageSize,
            previousLabel,
            nextLabel,
            summary,
            onPageChange: (p) => void setPage(p),
        });
        if (control) pager.append(control);
    };

    const render = (animate: boolean): Promise<void> => animate
        ? morphElementHeight(list, replacePage, {duration: 260})
        : (replacePage(), Promise.resolve());

    function setPage(page: number): Promise<void> {
        const nextPage = clampCollectionPage(page, collection.length, boundedPageSize);
        if (nextPage === currentPage) return Promise.resolve();
        currentPage = nextPage;
        if (typeof onPageChanged === 'function') onPageChanged(currentPage);
        return render(true);
    }

    if (typeof onPageChanged === 'function') onPageChanged(currentPage);
    replacePage();
    return {
        page: () => currentPage,
        setPage,
        setItems(nextItems: readonly T[], preservePage = true): Promise<void> {
            collection = Array.isArray(nextItems) ? nextItems.slice() : [];
            currentPage = clampCollectionPage(preservePage ? currentPage : 0,
                collection.length, boundedPageSize);
            if (typeof onPageChanged === 'function') onPageChanged(currentPage);
            return render(true);
        },
    };
}
