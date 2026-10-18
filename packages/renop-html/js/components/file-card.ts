/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from '../i18n.js';
import {el} from '@renop/ui/dom';
import {createIcon} from './icon.js';

/**
 * Compact selected-file summary card with optional remove action.
 */
export class RenopFileCard extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['filename', 'filesize', 'icon', 'removable'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const filename = this.getAttribute('filename') || '';
        const filesize = this.getAttribute('filesize') || '';
        const iconName = this.getAttribute('icon') || 'box';
        const removable = this.getAttribute('removable') !== 'false';

        this.className = 'file-card-item';
        this.style.display = 'flex';
        this.style.alignItems = 'center';
        this.style.justifyContent = 'space-between';
        this.style.width = '100%';
        this.innerHTML = '';

        const main = el('div', {class: 'file-info-main'},
            createIcon(iconName, {class: 'file-info-icon'}),
            el('div', {class: 'file-info-details'},
                el('span', {class: 'file-info-name'}, filename),
                el('span', {class: 'file-info-size'}, filesize)
            )
        );
        this.appendChild(main);

        if (removable) {
            const removeBtn = el('button', {
                type: 'button',
                class: 'file-info-remove',
                ariaLabel: t('common.remove') || 'Remove'
            }, '×');
            removeBtn.onclick = (e: MouseEvent) => {
                e.stopPropagation();
                this.dispatchEvent(new CustomEvent('remove', {bubbles: true}));
            };
            this.appendChild(removeBtn);
        }
    }
}

if (!customElements.get('renop-file-card')) {
    customElements.define('renop-file-card', RenopFileCard);
}

export interface FileCardOptions {
    icon?: string;
    onRemove?: (event: Event) => void;
}

/**
 * Create a file summary card element.
 */
export function createFileCard(filename: string, filesize: string, {
    icon = 'box',
    onRemove
}: FileCardOptions = {}): HTMLElement {
    const card = el('renop-file-card', {filename, filesize, icon});
    if (onRemove) card.addEventListener('remove', onRemove);
    return card;
}
