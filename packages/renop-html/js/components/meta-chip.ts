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
 * Metadata chip custom element for mirror/repo facts.
 */
export class RenopMetaChip extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['label', 'value', 'tone'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const label = this.getAttribute('label') || '';
        const value = this.getAttribute('value') || '';
        const tone = this.getAttribute('tone') || '';

        this.className = 'mirror-chip' + (tone ? ` mirror-chip--${tone}` : '');
        this.innerHTML = '';

        const labelEl = el('span', {class: 'mirror-chip-label'}, label);
        const valueEl = el('span', {class: 'mirror-chip-value'}, value);
        this.appendChild(labelEl);
        this.appendChild(valueEl);
    }
}

if (!customElements.get('renop-meta-chip')) {
    customElements.define('renop-meta-chip', RenopMetaChip);
}

/**
 * Create a label/value meta chip element.
 * @param label - Chip label text.
 * @param value - Chip value text.
 * @param tone - Optional tone modifier (e.g. yes, no).
 */
export function createMetaChip(label: string, value: string, tone: string = ''): HTMLElement {
    const attrs: Record<string, string> = {label, value};
    if (tone) attrs.tone = tone;
    return el('renop-meta-chip', attrs);
}
