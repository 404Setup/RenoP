/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el, type ElementProps} from '@renop/ui/dom';

/**
 * Navigation tab custom element.
 */
export class RenopTab extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['text', 'active', 'loading'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const text = this.getAttribute('text') || '';
        const active = this.hasAttribute('active');
        const loading = this.hasAttribute('loading');

        this.className = 'tab' + (active ? ' active' : '') + (loading ? ' is-loading' : '');
        this.textContent = text;
    }
}

if (!customElements.get('renop-tab')) {
    customElements.define('renop-tab', RenopTab);
}

export interface TabOptions {
    href?: string;
    active?: boolean;
    loading?: boolean;
    onClick?: (event: MouseEvent) => void;
}

/**
 * Create a navigation tab link.
 */
export function createTab(text: string, {
    href = '#',
    active = false,
    loading = false,
    onClick
}: TabOptions = {}): HTMLElement {
    const tab = el('a', {
        href,
        class: 'tab' + (active ? ' active' : '') + (loading ? ' is-loading' : '')
    }, text);
    if (onClick) tab.onclick = onClick;
    return tab;
}

/**
 * Create a breadcrumb path separator element.
 */
export function createBreadcrumbSep(index: number = 0): HTMLElement {
    return el('span', {
        class: 'breadcrumb-sep',
        'aria-hidden': 'true',
        style: `--seg-index: ${index}`
    }, '/');
}

export interface BreadcrumbLinkOptions {
    href: string;
    text: string;
    isCurrent?: boolean;
    i18nKey?: string;
    index?: number;
    onClick?: (event: MouseEvent) => void;
}

/**
 * Create a breadcrumb segment link.
 */
export function createBreadcrumbLink({
                                         href,
                                         text,
                                         isCurrent,
                                         i18nKey,
                                         index = 0,
                                         onClick
                                     }: BreadcrumbLinkOptions): HTMLElement {
    const linkProps: ElementProps = {
        href,
        class: 'breadcrumb-seg' + (isCurrent ? ' is-current' : ''),
        title: href,
        style: `--seg-index: ${index}`
    };

    if (i18nKey) linkProps['data-i18n'] = i18nKey;
    if (isCurrent) linkProps['aria-current'] = 'page';
    if (onClick) linkProps.onClick = onClick;

    return el('a', linkProps, text);
}
