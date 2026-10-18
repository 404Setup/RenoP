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

export interface MetaGridItem {
    label: string;
    value: string | number | Node;
    isCode?: boolean;
    colon?: boolean;
}

/**
 * Key/value meta grid host custom element for modals.
 */
export class RenopMetaGrid extends HTMLElement {
    connectedCallback(): void {
        if (!this.classList.contains('modal-meta-grid')) {
            this.classList.add('modal-meta-grid');
        }
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-meta-grid')) {
    customElements.define('renop-meta-grid', RenopMetaGrid);
}

/**
 * Create a meta grid of labeled rows.
 */
export function createMetaGrid(items: (MetaGridItem | null | undefined)[] = []): HTMLElement {
    const grid = document.createElement('renop-meta-grid');
    items.forEach(item => {
        if (!item) return;
        const row = el('div');
        const strong = el('strong', {class: 'modal-meta-label'}, item.label + (item.colon !== false ? '：' : ''));
        row.appendChild(strong);
        if (item.isCode) {
            row.appendChild(el('code', {class: 'code-badge'}, item.value as string));
        } else {
            const value = el('span', {class: 'modal-meta-value'});
            value.append(item.value instanceof Node ? item.value : document.createTextNode(String(item.value ?? '')));
            row.appendChild(value);
        }
        grid.appendChild(row);
    });
    return grid;
}
