/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createIcon} from './icon.js';
import {el} from '@renop/ui/dom';

/**
 * Selectable role/permission chip with checkbox semantics.
 */
export class RenopRoleChip extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['value', 'tone', 'title-text', 'code-text', 'desc-text', 'checked', 'compact', 'for-id'];
    }

    get value(): string {
        return this.getAttribute('value') || '';
    }

    set value(val: string | null) {
        if (val != null) this.setAttribute('value', String(val));
        else this.removeAttribute('value');
    }

    get checked(): boolean {
        const input = this.querySelector('input[type="checkbox"]') as HTMLInputElement | null;
        return input ? input.checked : this.hasAttribute('checked');
    }

    set checked(val: boolean | string) {
        const isChecked = val === '' || Boolean(val);
        if (isChecked) this.setAttribute('checked', '');
        else this.removeAttribute('checked');
        this.syncCheckedState(isChecked);
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(name: string, oldValue: string | null, newValue: string | null): void {
        if (oldValue === newValue) return;
        if (name === 'checked' && this.querySelector('input[type="checkbox"]')) {
            this.syncCheckedState(this.hasAttribute('checked'));
            return;
        }
        this.render();
    }

    syncCheckedState(isChecked: boolean): void {
        const input = this.querySelector('input[type="checkbox"]') as HTMLInputElement | null;
        if (input && input.checked !== isChecked) {
            input.checked = isChecked;
        }
        this.classList.toggle('is-checked', isChecked);
    }

    render(): void {
        const value = this.getAttribute('value') || '';
        const tone = this.getAttribute('tone') || 'system';
        const titleText = this.getAttribute('title-text') || value;
        const codeText = this.getAttribute('code-text') || value;
        const descText = this.getAttribute('desc-text') || '';
        const isChecked = this.hasAttribute('checked');
        const isCompact = this.hasAttribute('compact');
        const forId = this.getAttribute('for-id') || ('role-' + value.replace(/[^a-zA-Z0-9_-]/g, '_'));

        this.className = `role-chip role-chip--${tone}${isCompact ? ' role-chip--compact' : ''}${isChecked ? ' is-checked' : ''}`;
        this.innerHTML = '';

        const label = el('label', {class: 'role-chip-label'});

        const input = el('input', {
            type: 'checkbox',
            id: forId,
            value,
            class: 'role-chip-input',
            checked: isChecked
        }) as HTMLInputElement;

        input.addEventListener('change', () => {
            if (input.checked) {
                this.setAttribute('checked', '');
            } else {
                this.removeAttribute('checked');
            }
            this.classList.toggle('is-checked', input.checked);
            this.dispatchEvent(new CustomEvent('change', {
                bubbles: true,
                detail: {checked: input.checked, value: this.value || value}
            }));
        });

        const check = el('span', {class: 'role-chip-check', 'aria-hidden': 'true'}, createIcon('check', {
            width: '12',
            height: '12'
        }));
        const body = el('span', {class: 'role-chip-body'},
            el('span', {class: 'role-chip-title'}, titleText),
            el('span', {class: 'role-chip-code'}, codeText)
        );

        if (descText) {
            body.appendChild(el('span', {class: 'role-chip-desc'}, descText));
        }

        label.appendChild(input);
        label.appendChild(check);
        label.appendChild(body);
        this.appendChild(label);
    }
}

if (!customElements.get('renop-role-chip')) {
    customElements.define('renop-role-chip', RenopRoleChip);
}

export interface RoleChipOptions {
    title?: string;
    desc?: string;
    tone?: string;
    code?: string;
    checked?: boolean;
    compact?: boolean;
    forId?: string;
    onChange?: (checked: boolean, value: string) => void;
}

/**
 * Create a role/permission selection chip.
 */
export function createRoleChip(value: string, {
    title,
    desc,
    tone = 'system',
    code,
    checked = false,
    compact = false,
    forId,
    onChange
}: RoleChipOptions = {}): HTMLElement {
    const attrs: Record<string, string | boolean> = {value};
    if (tone) attrs.tone = tone;
    if (title) attrs['title-text'] = title;
    if (code) attrs['code-text'] = code;
    if (desc) attrs['desc-text'] = desc;
    if (checked) attrs.checked = true;
    if (compact) attrs.compact = '';
    if (forId) attrs['for-id'] = forId;

    const chip = el('renop-role-chip', attrs);
    if (onChange) {
        chip.addEventListener('change', (e: Event) => {
            const customEvent = e as CustomEvent<{ checked: boolean; value: string }>;
            onChange(customEvent.detail.checked, customEvent.detail.value);
        });
    }
    return chip;
}
