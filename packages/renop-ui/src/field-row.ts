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
import {createToggle} from './toggle.ts';

let fieldLabelSequence = 0;

/**
 * Settings form field row with label, hint, and control slot.
 */
export class RenopFieldRow extends HTMLElement {
    private _labelID?: string;

    static get observedAttributes(): string[] {
        return ['label', 'hint', 'modifier'];
    }

    connectedCallback(): void {
        this.render();
        queueMicrotask(() => {
            if (this.isConnected) this.render();
        });
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const labelText = this.getAttribute('label') || '';
        const hintText = this.getAttribute('hint') || '';
        const modifier = this.getAttribute('modifier') || '';
        const labelID = this._labelID ||= `cfg-field-label-${++fieldLabelSequence}`;

        this.className = `cfg-field-row ${modifier}`.trim();
        let labelWrap = this.querySelector('.cfg-field-label');
        let controlWrap = this.querySelector('.cfg-field-control');

        if (!labelWrap) {
            labelWrap = el('div', {class: 'cfg-field-label'});
            this.prepend(labelWrap);
        }
        labelWrap.innerHTML = '';
        labelWrap.appendChild(el('span', {class: 'cfg-label-text', id: labelID}, labelText));
        if (hintText) labelWrap.appendChild(el('span', {class: 'cfg-label-hint', id: `${labelID}-hint`}, hintText));

        if (!controlWrap) {
            controlWrap = el('div', {class: 'cfg-field-control'});
            this.appendChild(controlWrap);
        }
        for (const control of controlWrap.querySelectorAll<HTMLElement>('input, textarea, select, button[aria-haspopup="listbox"]')) {
            if (control.closest('renop-field-row') !== this) continue;
            const labels = (control as HTMLInputElement).labels;
            if (labelText && !control.hasAttribute('aria-label') && !control.hasAttribute('aria-labelledby') &&
                !(labels && Array.from(labels).some(label => label.textContent?.trim()))) {
                control.setAttribute('aria-labelledby', labelID);
            }
            if (hintText && !control.hasAttribute('aria-describedby')) {
                control.setAttribute('aria-describedby', `${labelID}-hint`);
            }
        }
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-field-row')) {
    customElements.define('renop-field-row', RenopFieldRow);
}

/**
 * Create a labeled field row with an optional control element.
 */
export function createFieldRow(label: string, hint: string, control: HTMLElement | null, modifierClass = ''): HTMLElement {
    const row = document.createElement('renop-field-row');
    if (label) row.setAttribute('label', label);
    if (hint) row.setAttribute('hint', hint);
    if (modifierClass) row.setAttribute('modifier', modifierClass);
    if (control) {
        let controlWrap = row.querySelector('.cfg-field-control');
        if (!controlWrap) {
            controlWrap = el('div', {class: 'cfg-field-control'});
            row.appendChild(controlWrap);
        }
        controlWrap.appendChild(control);
    }
    return row;
}

/**
 * Create a field row containing a toggle control.
 */
export function createToggleRow(label: string, hint: string, checked: boolean, onChange: (checked: boolean) => void): HTMLElement {
    const toggle = createToggle(checked, onChange);
    return createFieldRow(label, hint, toggle, 'cfg-field-row--toggle');
}
