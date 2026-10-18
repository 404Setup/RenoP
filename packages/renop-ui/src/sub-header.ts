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

/**
 * Subsection header with icon, title, and optional action slot.
 */
export class SubHeader extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['icon', 'title'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const iconContent = this.getAttribute('icon');
        const titleText = this.getAttribute('title') || '';

        const extraChildren = Array.from(this.childNodes).filter((node) =>
            !(node instanceof HTMLElement && node.classList.contains('renop-sub-header-left'))
        );

        this.className = 'renop-sub-header';
        this.innerHTML = '';

        const left = el('div', {class: 'renop-sub-header-left'});
        if (iconContent) {
            const iconDiv = el('div', {class: 'renop-sub-header-icon'});
            if (typeof iconContent === 'string' && iconContent.startsWith('<')) {
                iconDiv.innerHTML = iconContent;
            } else {
                const iconSlot = this.querySelector('[slot="icon"]');
                if (iconSlot) {
                    iconDiv.appendChild(iconSlot.cloneNode(true));
                }
            }
            left.appendChild(iconDiv);
        }
        if (titleText) {
            left.appendChild(el('span', {class: 'renop-sub-header-title'}, titleText));
        }

        this.appendChild(left);
        extraChildren.forEach((child) => this.appendChild(child));
    }
}

if (!customElements.get('renop-sub-header')) {
    customElements.define('renop-sub-header', SubHeader);
}

/**
 * Create a subsection header element.
 */
export function createSubHeader(
    iconContent: string | Node | null | undefined,
    titleText: string,
    actionEl: HTMLElement | null = null,
): HTMLElement {
    const subHeader = document.createElement('renop-sub-header');
    if (titleText) subHeader.setAttribute('title', titleText);

    if (iconContent) {
        if (typeof iconContent === 'string') {
            subHeader.setAttribute('icon', iconContent);
        } else if (iconContent instanceof Node) {
            const iconSlot = el('span', {slot: 'icon'});
            iconSlot.appendChild(iconContent);
            subHeader.appendChild(iconSlot);
        }
    }

    if (actionEl) subHeader.appendChild(actionEl);
    return subHeader;
}
