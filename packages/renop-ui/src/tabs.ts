/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {enableDragToScroll} from './scroll.ts';
import {css, delegate, el} from './dom.ts';

const tabClickContainers = new WeakSet<Element>();

const tabResizeObserver = new ResizeObserver((entries) => {
    const containersToUpdate = new Set<Element>();
    for (const entry of entries) {
        const target = entry.target as HTMLElement;
        if (target.classList.contains('tabs')) {
            containersToUpdate.add(target);
        } else {
            const container = target.closest('.tabs');
            if (container) containersToUpdate.add(container);
        }
    }
    for (const container of containersToUpdate) {
        updateTabIndicator(container);
    }
});

export interface ScrollTabIntoViewOptions {
    behavior?: ScrollBehavior;
    padding?: number;
}

/**
 * Smoothly reveal a tab inside its horizontal tabs viewport without moving the page vertically.
 */
export function scrollTabIntoView(
    tab: Element | null | undefined,
    {behavior = 'smooth', padding = 8}: ScrollTabIntoViewOptions = {},
): void {
    if (!tab) return;
    const scrollContainer = tab.closest<HTMLElement>('.tabs-container');
    if (!scrollContainer || scrollContainer.scrollWidth <= scrollContainer.clientWidth + 1) return;

    const containerRect = scrollContainer.getBoundingClientRect();
    const tabRect = tab.getBoundingClientRect();
    const leftEdge = containerRect.left + padding;
    const rightEdge = containerRect.right - padding;
    let targetScrollLeft = scrollContainer.scrollLeft;

    if (tabRect.left < leftEdge) {
        targetScrollLeft -= leftEdge - tabRect.left;
    } else if (tabRect.right > rightEdge) {
        targetScrollLeft += tabRect.right - rightEdge;
    } else {
        return;
    }

    const maxScrollLeft = Math.max(0, scrollContainer.scrollWidth - scrollContainer.clientWidth);
    targetScrollLeft = Math.max(0, Math.min(maxScrollLeft, targetScrollLeft));
    scrollContainer.scrollTo({left: targetScrollLeft, behavior});
}

/**
 * Position the sliding tab indicator under the active tab in a tabs container.
 */
export function updateTabIndicator(tabsContainer: Element | null | undefined): void {
    if (!tabsContainer || !(tabsContainer instanceof HTMLElement)) return;
    const activeTab = tabsContainer.querySelector<HTMLElement>('.tab.active');
    let indicator = tabsContainer.querySelector<HTMLElement>('.tab-indicator');
    if (!activeTab) return;

    let isNew = false;
    if (!indicator) {
        indicator = el('div', {class: 'tab-indicator'});
        tabsContainer.append(indicator);
        isNew = true;
    }

    if (activeTab.style.display !== 'none' && activeTab.offsetWidth > 0) {
        indicator.style.display = 'block';
        if (isNew) {
            css(indicator, {
                transition: 'none',
                width: `${activeTab.offsetWidth}px`,
                transform: `translateX(${activeTab.offsetLeft}px)`,
            });
            void indicator.offsetHeight;
            indicator.style.transition = '';
        } else {
            css(indicator, {
                width: `${activeTab.offsetWidth}px`,
                transform: `translateX(${activeTab.offsetLeft}px)`,
            });
        }
    } else {
        indicator.style.display = 'none';
    }
}

/**
 * Observe a tabs container (and its tabs) so the indicator updates on resize.
 */
export function registerTabContainer(container: Element | null | undefined): void {
    if (!container || !(container instanceof HTMLElement)) return;
    enableDragToScroll(container);
    if (!tabClickContainers.has(container)) {
        tabClickContainers.add(container);
        delegate(container, 'click', '.tab', (_event, tab) => {
            if (container.contains(tab)) scrollTabIntoView(tab);
        });
    }
    tabResizeObserver.observe(container);
    container.querySelectorAll('.tab').forEach((tab) => {
        tabResizeObserver.observe(tab);
    });
}
