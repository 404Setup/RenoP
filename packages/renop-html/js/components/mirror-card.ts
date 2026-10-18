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
import {createMetaChip} from './meta-chip.js';

/**
 * Upstream mirror summary card custom element.
 */
export class RenopMirrorCard extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['name', 'url', 'persist', 'enabled-date', 'cache-ttl', 'negative-cache', 'detailed'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        this.render();
    }

    render(): void {
        const nameText = this.getAttribute('name') || (t('details.unnamedMirror') || 'Unnamed Mirror');
        const urlText = this.getAttribute('url') || 'N/A';
        const persist = this.getAttribute('persist') === 'true';
        const enabledDate = this.getAttribute('enabled-date') || 'N/A';
        const isDetailed = this.hasAttribute('detailed');

        this.className = 'mirror-card' + (isDetailed ? ' mirror-card--detailed' : '');
        this.innerHTML = '';

        const header = el('div', {class: 'mirror-card-header'});
        const icon = el('div', {class: 'mirror-card-icon', 'aria-hidden': 'true'});
        icon.appendChild(createIcon('network'));

        const titleWrap = el('div', {class: 'mirror-card-title-wrap'},
            el('div', {class: 'mirror-card-name'}, nameText),
            el('div', {class: 'mirror-card-url', title: urlText}, urlText)
        );

        header.appendChild(icon);
        header.appendChild(titleWrap);
        this.appendChild(header);

        const meta = el('div', {class: 'mirror-card-meta'});
        meta.appendChild(createMetaChip(t('stats.persist') || 'Persist', persist ? (t('common.yes') || 'Yes') : (t('common.no') || 'No'), persist ? 'yes' : 'no'));
        meta.appendChild(createMetaChip(t('stats.enabledDate') || 'Enabled Date', enabledDate));
        this.appendChild(meta);

        if (isDetailed) {
            const cacheTtl = this.getAttribute('cache-ttl') ?? 'N/A';
            const negCache = this.getAttribute('negative-cache') === 'true';
            const cacheMeta = el('div', {class: 'mirror-card-meta mirror-card-meta--secondary'});
            cacheMeta.appendChild(createMetaChip(t('stats.cacheTtl') || 'Cache TTL', `${cacheTtl}s`));
            cacheMeta.appendChild(createMetaChip(t('stats.negativeCache') || 'Negative Cache', negCache ? (t('common.yes') || 'Yes') : (t('common.no') || 'No'), negCache ? 'yes' : 'no'));
            this.appendChild(cacheMeta);
        }
    }
}

if (!customElements.get('renop-mirror-card')) {
    customElements.define('renop-mirror-card', RenopMirrorCard);
}

export interface MirrorConfig {
    name?: string;
    url?: string;
    persist?: boolean;
    enabled_date?: string;
    cache_ttl?: number | string;
    negative_cache?: boolean;
}

/**
 * Create a mirror card from a mirror config object.
 */
export function createMirrorCard(mirror: MirrorConfig, includeCacheDetails: boolean = false): HTMLElement {
    const attrs: Record<string, string> = {};
    if (mirror.name) attrs.name = mirror.name;
    if (mirror.url) attrs.url = mirror.url;
    attrs.persist = mirror.persist ? 'true' : 'false';
    if (mirror.enabled_date) attrs['enabled-date'] = mirror.enabled_date;
    if (includeCacheDetails) {
        attrs.detailed = '';
        if (mirror.cache_ttl !== undefined) attrs['cache-ttl'] = String(mirror.cache_ttl);
        attrs['negative-cache'] = mirror.negative_cache ? 'true' : 'false';
    }
    return el('renop-mirror-card', attrs);
}
