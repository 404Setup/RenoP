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
 * Single vertical bar for simple charts.
 */
export class RenopChartBar extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['height-pct', 'title'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const heightPct = this.getAttribute('height-pct') || '0';
        const title = this.getAttribute('title') || '';

        this.className = 'chart-bar';
        this.title = title;
        this.innerHTML = '';

        const fill = el('div', {
            class: 'chart-bar-fill',
            style: `height: ${heightPct}%`
        });
        this.appendChild(fill);
    }
}

if (!customElements.get('renop-chart-bar')) {
    customElements.define('renop-chart-bar', RenopChartBar);
}

/**
 * Create a chart bar element.
 * @param heightPct - Bar fill height percentage (0-100).
 * @param title - Hover tooltip text.
 */
export function createChartBar(heightPct: number | string, title: string): HTMLElement {
    return el('renop-chart-bar', {
        'height-pct': String(heightPct),
        title
    });
}
