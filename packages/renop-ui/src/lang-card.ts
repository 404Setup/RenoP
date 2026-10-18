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
 * Short badge label from a locale code (e.g. `zh-Hans` → `ZH`).
 */
export function langShortCode(code: string): string {
    return (String(code || '').split('-')[0] || String(code || '')).slice(0, 3).toUpperCase();
}

/**
 * Inline checkmark SVG used on language cards.
 */
function createLangCardCheckSvg(): SVGSVGElement {
    const checkSvg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    checkSvg.setAttribute('class', 'lang-card-check');
    checkSvg.setAttribute('viewBox', '0 0 24 24');
    checkSvg.setAttribute('fill', 'none');
    checkSvg.setAttribute('stroke', 'currentColor');
    checkSvg.setAttribute('stroke-width', '2.5');
    checkSvg.setAttribute('stroke-linecap', 'round');
    checkSvg.setAttribute('stroke-linejoin', 'round');
    checkSvg.setAttribute('aria-hidden', 'true');
    const polyline = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
    polyline.setAttribute('points', '20 6 9 17 4 12');
    checkSvg.appendChild(polyline);
    return checkSvg;
}

export interface LangCardBodyOptions {
    code: string;
    name?: string;
    sub?: string;
}

/**
 * Build left cluster + check icon for a language card host.
 */
export function fillLangCardBody(host: HTMLElement, {code, name, sub}: LangCardBodyOptions): void {
    host.replaceChildren();

    const shortCode = langShortCode(code);
    const left = el('div', {class: 'lang-card-left'},
        el('span', {class: 'lang-code-badge'}, shortCode),
        el('div', {class: 'lang-card-info'},
            el('span', {class: 'lang-card-name'}, name || code),
            el('span', {class: 'lang-card-sub'}, sub || ''),
        ),
    );

    host.append(left, createLangCardCheckSvg());
}

/**
 * Wire click + keyboard activation (for non-button hosts).
 */
function bindLangCardActivate(card: HTMLElement, onClick?: ((ev: Event) => void) | null): void {
    if (!onClick) return;
    card.addEventListener('click', onClick);
    if (card.tagName !== 'BUTTON') {
        card.addEventListener('keydown', (e: KeyboardEvent) => {
            if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                onClick(e);
            }
        });
    }
}

export interface CreateLangCardOptions {
    code?: string;
    name?: string;
    sub?: string;
    active?: boolean;
    onClick?: (ev: Event) => void;
}

/**
 * Create a language picker card (`<button class="lang-card">`).
 * Preferred factory for both web and frontend.
 */
export function createLangCard({
                                   code = '',
                                   name,
                                   sub,
                                   active = false,
                                   onClick,
                               }: CreateLangCardOptions = {}): HTMLButtonElement {
    const card = el('button', {
        type: 'button',
        class: `lang-card${active ? ' active' : ''}`,
        'data-lang': code || '',
    }) as HTMLButtonElement;
    fillLangCardBody(card, {code, name, sub});
    bindLangCardActivate(card, onClick);
    return card;
}

/**
 * Language picker card custom element (attribute-driven).
 * Registered as `renop-lang-card`. Prefer {@link createLangCard} for new code.
 */
export class RenopLangCard extends HTMLElement {
    static get observedAttributes(): string[] {
        return ['code', 'name', 'sub', 'active'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        if (this.isConnected) this.render();
    }

    render(): void {
        const code = this.getAttribute('code') || '';
        const name = this.getAttribute('name') || '';
        const sub = this.getAttribute('sub') || '';
        const isActive = this.hasAttribute('active');

        this.className = `lang-card${isActive ? ' active' : ''}`;
        this.setAttribute('data-lang', code);
        this.setAttribute('role', 'button');
        this.setAttribute('tabindex', '0');
        fillLangCardBody(this, {code, name, sub});
    }
}

/**
 * Register `renop-lang-card` if not already defined.
 */
export function defineLangCard(): void {
    if (typeof customElements === 'undefined') return;
    if (!customElements.get('renop-lang-card')) {
        customElements.define('renop-lang-card', RenopLangCard);
    }
}

defineLangCard();
