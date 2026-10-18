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

export type CalloutType = 'info' | 'danger' | 'warning' | 'neutral' | 'success';

/**
 * Inline callout banner custom element with icon and message.
 */
export class Callout extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['type', 'icon', 'message'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const type = this.getAttribute('type') || 'info';
        const iconContent = this.getAttribute('icon');
        const message = this.getAttribute('message') || '';

        this.className = `renop-callout renop-callout--${type}`;
        this.innerHTML = '';

        if (iconContent) {
            const iconEl = el('div', {class: 'renop-callout-icon'});
            if (iconContent.startsWith('<')) {
                iconEl.innerHTML = iconContent;
            } else {
                iconEl.textContent = iconContent;
            }
            this.appendChild(iconEl);
        }

        const textDiv = el('div', {class: 'renop-callout-text'});
        if (message) {
            textDiv.textContent = message;
        }
        this.appendChild(textDiv);
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-callout')) {
    customElements.define('renop-callout', Callout);
}

/**
 * Create a callout element for notices and warnings.
 */
export function createCallout(
    type: CalloutType | string = 'info',
    message: string | Node = '',
    iconContent: string | Node | null = null
): HTMLElement {
    const callout = document.createElement('renop-callout');
    callout.setAttribute('type', type);

    if (iconContent) {
        if (typeof iconContent === 'string') {
            callout.setAttribute('icon', iconContent);
        } else if (iconContent instanceof Node) {
            const iconSlot = el('div', {class: 'renop-callout-icon'});
            iconSlot.appendChild(iconContent);
            callout.appendChild(iconSlot);
        }
    }

    if (typeof message === 'string') {
        callout.setAttribute('message', message);
    } else if (message instanceof Node) {
        const textDiv = el('div', {class: 'renop-callout-text'});
        textDiv.appendChild(message);
        callout.appendChild(textDiv);
    }

    return callout;
}
