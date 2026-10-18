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

export interface EmptyStateOptions {
    message?: string;
    icon?: string | Node;
    subtext?: string;
}

/**
 * Empty list / no-data placeholder custom element.
 */
export class EmptyState extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['message', 'icon', 'subtext'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const message = this.getAttribute('message') || '';
        const iconContent = this.getAttribute('icon');
        const subtext = this.getAttribute('subtext');

        this.className = 'renop-empty-state';
        this.innerHTML = '';

        if (iconContent) {
            const iconWrap = el('div', {class: 'empty-state-icon'},
                iconContent.startsWith('<')
                    ? el('span', {html: iconContent})
                    : iconContent
            );
            this.appendChild(iconWrap);
        }
        if (message) {
            this.appendChild(el('div', {class: 'empty-state-message'}, message));
        }
        if (subtext) {
            this.appendChild(el('div', {class: 'empty-state-subtext'}, subtext));
        }
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-empty-state')) {
    customElements.define('renop-empty-state', EmptyState);
}

/**
 * Create an empty-state placeholder element.
 */
export function createEmptyState(props: string | EmptyStateOptions = {}): HTMLElement {
    const emptyState = document.createElement('renop-empty-state');
    if (typeof props === 'string') {
        emptyState.setAttribute('message', props);
    } else {
        if (props.message) emptyState.setAttribute('message', props.message);
        if (props.icon) {
            if (typeof props.icon === 'string') {
                emptyState.setAttribute('icon', props.icon);
            } else {
                emptyState.appendChild(props.icon);
            }
        }
        if (props.subtext) emptyState.setAttribute('subtext', props.subtext);
    }
    return emptyState;
}
