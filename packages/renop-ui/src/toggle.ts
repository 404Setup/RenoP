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
 * Boolean toggle switch custom element.
 */
export class RenopToggle extends HTMLElement {
    private _rendered = false;

    static get observedAttributes(): string[] {
        return ['checked', 'disabled'];
    }

    get checked(): boolean {
        const input = this.querySelector<HTMLInputElement>('input[type="checkbox"]');
        return input ? input.checked : this.hasAttribute('checked');
    }

    set checked(val: boolean) {
        if (val) this.setAttribute('checked', '');
        else this.removeAttribute('checked');
        const input = this.querySelector<HTMLInputElement>('input[type="checkbox"]');
        if (input) input.checked = !!val;
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        if (this._rendered) {
            const input = this.querySelector<HTMLInputElement>('input[type="checkbox"]');
            if (input) {
                input.checked = this.hasAttribute('checked');
                input.disabled = this.hasAttribute('disabled');
            }
            return;
        }
        this._rendered = true;
        this.replaceChildren();
        const label = el('label', {class: 'cfg-toggle'});
        const input = el('input', {
            type: 'checkbox',
            checked: this.hasAttribute('checked'),
            disabled: this.hasAttribute('disabled'),
        }) as HTMLInputElement;
        input.addEventListener('change', (e: Event) => {
            e.stopPropagation();
            if (input.checked) this.setAttribute('checked', '');
            else this.removeAttribute('checked');
            this.dispatchEvent(new CustomEvent('change', {bubbles: true, detail: {checked: input.checked}}));
        });
        const track = el('span', {class: 'cfg-toggle-track'}, el('span', {class: 'cfg-toggle-thumb'}));
        label.append(input, track);
        this.append(label);
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-toggle')) {
    customElements.define('renop-toggle', RenopToggle);
}

/**
 * Create a toggle switch element.
 */
export function createToggle(checked = false, onChange: ((checked: boolean) => void) | null = null): HTMLElement {
    const toggle = document.createElement('renop-toggle');
    if (checked) toggle.setAttribute('checked', '');
    if (onChange) {
        toggle.addEventListener('change', (e: Event) => {
            const custom = e as CustomEvent<{ checked: boolean }>;
            const detail = custom.detail;
            if (detail && typeof detail.checked === 'boolean') {
                onChange(detail.checked);
            }
        });
    }
    return toggle;
}
