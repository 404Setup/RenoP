/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';

/**
 * Grouped roles section with title and subtitle header.
 */
export class RenopRolesGroup extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['title', 'subtitle'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const titleText = this.getAttribute('title') || '';
        const subtitleText = this.getAttribute('subtitle') || '';

        this.className = 'roles-group';
        let header = this.querySelector('.roles-group-header');
        if (!header) {
            header = el('div', {class: 'roles-group-header'});
            this.prepend(header);
        }
        header.innerHTML = '';
        header.appendChild(el('h4', {class: 'roles-group-title'}, titleText));
        if (subtitleText) {
            header.appendChild(el('p', {class: 'roles-group-subtitle'}, subtitleText));
        }
    }
}

if (!customElements.get('renop-roles-group')) {
    customElements.define('renop-roles-group', RenopRolesGroup);
}

/**
 * Create a roles group container with header text.
 * @param title - Group title.
 * @param subtitle - Optional group subtitle.
 */
export function createRolesGroup(title?: string, subtitle?: string): HTMLElement {
    const attrs: Record<string, string> = {};
    if (title) attrs.title = title;
    if (subtitle) attrs.subtitle = subtitle;
    return el('renop-roles-group', attrs);
}
