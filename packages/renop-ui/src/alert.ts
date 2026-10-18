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

export type AlertType = 'info' | 'success' | 'warning' | 'danger' | 'error';

export interface AlertOptions {
    icon?: Node;
    closeIcon?: Node;
}

/**
 * Dismissible alert banner custom element.
 */
export class Alert extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['type', 'message'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(name: string, oldValue: string | null, newValue: string | null): void {
        if (oldValue !== newValue) {
            this.render();
        }
    }

    render(): void {
        const type = this.getAttribute('type') || 'info';
        const message = this.getAttribute('message') || '';

        const iconSlot = this.querySelector('[slot="icon"]');
        const closeSlot = this.querySelector('[slot="close-icon"]');

        this.className = `alert alert-${type}`;
        this.innerHTML = '';

        const iconWrap = el('div', {class: 'alert-icon'});
        if (iconSlot) {
            while (iconSlot.firstChild) {
                iconWrap.appendChild(iconSlot.firstChild);
            }
        }

        const contentWrap = el('div', {class: 'alert-content'});
        const textSpan = el('span', {class: 'alert-message'}, message);
        contentWrap.appendChild(textSpan);

        const closeBtn = el('button', {
            class: 'alert-close',
            type: 'button',
            ariaLabel: 'Close'
        }) as HTMLButtonElement;
        if (closeSlot && closeSlot.firstChild) {
            while (closeSlot.firstChild) {
                closeBtn.appendChild(closeSlot.firstChild);
            }
        } else {
            closeBtn.textContent = '×';
        }
        closeBtn.onclick = (e: MouseEvent) => {
            e.stopPropagation();
            this.dismiss();
        };

        const progressWrap = el('div', {class: 'alert-progress'});
        const progressBar = el('div', {class: 'alert-progress-bar'});
        progressWrap.appendChild(progressBar);

        this.appendChild(iconWrap);
        this.appendChild(contentWrap);
        this.appendChild(closeBtn);
        this.appendChild(progressWrap);
    }

    dismiss(): void {
        if (this.classList.contains('alert-leaving')) return;
        this.classList.add('alert-leaving');
        setTimeout(() => {
            if (this.parentNode) {
                this.parentNode.removeChild(this);
            }
        }, 350);
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-alert')) {
    customElements.define('renop-alert', Alert);
}

/**
 * Create a dismissible alert element.
 */
export function createAlert(message: string, type: AlertType | string = 'info', options: AlertOptions = {}): HTMLElement {
    const alertEl = document.createElement('renop-alert');
    alertEl.setAttribute('type', type);
    alertEl.setAttribute('message', message);

    if (options.icon) {
        const iconSlot = el('span', {slot: 'icon'});
        iconSlot.appendChild(options.icon);
        alertEl.appendChild(iconSlot);
    }

    if (options.closeIcon) {
        const closeSlot = el('span', {slot: 'close-icon'});
        closeSlot.appendChild(options.closeIcon);
        alertEl.appendChild(closeSlot);
    }

    return alertEl;
}
