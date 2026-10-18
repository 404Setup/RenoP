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

export interface SectionProps {
    icon?: string | Node;
    title?: string;
    subtitle?: string;
}

/**
 * Settings section with icon header and a fields container.
 */
export class Section extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['icon', 'title', 'subtitle'];
    }

    get fields(): HTMLElement {
        return (this.querySelector('.renop-section-fields') as HTMLElement) || this;
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const iconContent = this.getAttribute('icon');
        const title = this.getAttribute('title') || '';
        const subtitle = this.getAttribute('subtitle') || '';

        this.className = 'renop-section';
        this.innerHTML = '';

        const header = el('div', {class: 'renop-section-header'});
        const iconDiv = el('div', {class: 'renop-section-icon'});
        if (iconContent) {
            if (iconContent.startsWith('<')) {
                iconDiv.innerHTML = iconContent;
            } else {
                const iconSlot = this.querySelector('[slot="icon"]');
                if (iconSlot) {
                    iconDiv.appendChild(iconSlot.cloneNode(true));
                }
            }
        }
        header.appendChild(iconDiv);

        const metaDiv = el('div', {class: 'renop-section-meta'});
        metaDiv.appendChild(el('h3', {class: 'renop-section-title'}, title));
        if (subtitle) {
            metaDiv.appendChild(el('p', {class: 'renop-section-subtitle'}, subtitle));
        }
        header.appendChild(metaDiv);

        const fieldsDiv = el('div', {class: 'renop-section-fields'});
        this.appendChild(header);
        this.appendChild(fieldsDiv);
    }
}

if (typeof customElements !== 'undefined' && !customElements.get('renop-section')) {
    customElements.define('renop-section', Section);
}

/**
 * Create a section element.
 */
export function createSection(props: SectionProps = {}): HTMLElement {
    const section = document.createElement('renop-section');
    if (props.title) section.setAttribute('title', props.title);
    if (props.subtitle) section.setAttribute('subtitle', props.subtitle);

    if (props.icon) {
        if (typeof props.icon === 'string') {
            section.setAttribute('icon', props.icon);
        } else if (props.icon instanceof Node) {
            const iconSlot = el('span', {slot: 'icon'});
            iconSlot.appendChild(props.icon);
            section.appendChild(iconSlot);
        }
    }

    return section;
}
