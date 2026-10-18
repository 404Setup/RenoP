/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createSubHeader as createSubHeaderBase, SubHeader} from '@renop/ui/sub-header';
import {createIcon} from './icon.js';
import {el} from '@renop/ui/dom';

/**
 * Subsection header with icon, title, and optional action slot.
 */
export class RenopSubHeader extends SubHeader {
    /**
     * Rebuild header left content with cfg-prefixed classes.
     */
    override render(): void {
        const icon = this.getAttribute('icon');
        const titleText = this.getAttribute('title') || '';

        const extraChildren = Array.from(this.childNodes).filter(node =>
            !(node.nodeType === 1 && (node as HTMLElement).classList.contains('cfg-sub-header-left'))
        );

        this.className = 'cfg-sub-header';
        this.innerHTML = '';

        const left = el('div', {class: 'cfg-sub-header-left'});
        if (icon) {
            const iconDiv = el('div', {class: 'cfg-sub-header-icon'}, createIcon(icon, {width: '16', height: '16'}));
            left.appendChild(iconDiv);
        }
        if (titleText) {
            left.appendChild(el('span', {class: 'cfg-sub-header-title'}, titleText));
        }

        this.appendChild(left);
        extraChildren.forEach(child => this.appendChild(child));
    }
}

if (!customElements.get('renop-sub-header')) {
    customElements.define('renop-sub-header', RenopSubHeader);
}

/**
 * Create a subsection header element with icon rendering.
 * @param icon - Icon name.
 * @param titleText - Header title text.
 * @param actionEl - Optional action element appended as a child.
 */
export function createSubHeader(icon: string, titleText: string, actionEl: HTMLElement | null = null): HTMLElement {
    const iconNode = icon ? createIcon(icon, {width: '16', height: '16'}) : null;
    return createSubHeaderBase(iconNode, titleText, actionEl);
}
