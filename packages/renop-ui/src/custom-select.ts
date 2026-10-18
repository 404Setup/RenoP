/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {css, el} from './dom.ts';

let customSelectSequence = 0;
let closeActiveSelect: ((immediate?: boolean) => void) | undefined;

function chevronSvg(): SVGSVGElement {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'custom-select-arrow');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('width', '14');
    svg.setAttribute('height', '14');
    svg.setAttribute('fill', 'none');
    svg.setAttribute('stroke', 'currentColor');
    svg.setAttribute('stroke-width', '2.2');
    svg.setAttribute('stroke-linecap', 'round');
    svg.setAttribute('stroke-linejoin', 'round');
    svg.setAttribute('aria-hidden', 'true');
    const p = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
    p.setAttribute('points', '6 9 12 15 18 9');
    svg.appendChild(p);
    return svg;
}

function checkSvg(): SVGSVGElement {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'custom-select-checkmark');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('width', '14');
    svg.setAttribute('height', '14');
    svg.setAttribute('fill', 'none');
    svg.setAttribute('stroke', 'currentColor');
    svg.setAttribute('stroke-width', '2.5');
    svg.setAttribute('stroke-linecap', 'round');
    svg.setAttribute('stroke-linejoin', 'round');
    svg.setAttribute('aria-hidden', 'true');
    const p = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
    p.setAttribute('points', '20 6 9 17 4 12');
    svg.appendChild(p);
    return svg;
}

export interface CustomSelectOptionObject {
    value: string;
    label?: string;
    group?: string;
    keywords?: string;
    pinned?: boolean;
}

export type CustomSelectOption = CustomSelectOptionObject | string;

export interface NormalizedCustomSelectOption {
    value: string;
    label: string;
    group?: string;
    keywords?: string;
    pinned?: boolean;
}

export interface MakeCustomSelectOptions {
    searchable?: boolean;
    searchPlaceholder?: string;
    allowCustom?: boolean;
    customOptionLabel?: (query: string) => string;
    placeholder?: string;
    minDropdownWidth?: number;
}

export interface CustomSelectController extends HTMLDivElement {
    wrap: HTMLDivElement;
    getValue: () => string;
    setValue: (v: string) => void;
    setOptions: (options: readonly CustomSelectOption[], preferredValue?: string) => string;
    setDisabled: (disabled: boolean) => void;
    destroy: () => void;
}

/**
 * Build a custom dropdown select (button + body-attached menu).
 */
export function makeCustomSelect(
    options: readonly CustomSelectOption[],
    current: string,
    onChange?: (value: string) => void,
    config?: MakeCustomSelectOptions,
): CustomSelectController {
    const wrap = el('div', {class: 'custom-select-wrapper'}) as HTMLDivElement;
    const btn = el('button', {
        type: 'button',
        class: 'custom-select-btn cfg-input',
    }) as HTMLButtonElement;

    function normalizeOptions(opts: readonly CustomSelectOption[]): NormalizedCustomSelectOption[] {
        return (opts || []).map((opt) => {
            if (typeof opt === 'object' && opt !== null) {
                return {value: opt.value, label: opt.label ?? opt.value, group: opt.group, keywords: opt.keywords, pinned: opt.pinned};
            }
            return {value: String(opt), label: String(opt)};
        });
    }

    let normalized = normalizeOptions(options);
    const searchable = Boolean(config?.searchable);
    const allowCustom = Boolean(config?.allowCustom);
    const placeholder = config?.placeholder ?? '';

    let currentVal = current;
    let selectedOpt: NormalizedCustomSelectOption | undefined =
        normalized.find((o) => o.value === currentVal || o.label === currentVal);
    if (!selectedOpt && currentVal && allowCustom) {
        selectedOpt = {value: currentVal, label: currentVal};
    } else if (!selectedOpt && !placeholder) {
        selectedOpt = normalized[0];
    }
    currentVal = selectedOpt ? selectedOpt.value : '';

    const textSpan = el('span', {class: 'custom-select-label'}, selectedOpt ? selectedOpt.label : placeholder);
    btn.classList.toggle('is-placeholder', !selectedOpt && Boolean(placeholder));
    const arrow = el('span', {class: 'custom-select-arrow-wrap'});
    arrow.appendChild(chevronSvg());

    btn.appendChild(textSpan);
    btn.appendChild(arrow);

    const dropdown = el('div', {class: 'custom-select-dropdown'}) as HTMLDivElement;
    customSelectSequence += 1;
    const listeners = new AbortController();
    const {signal} = listeners;
    btn.id = `renop-select-${customSelectSequence}`;
    dropdown.id = `${btn.id}-options`;
    btn.setAttribute('aria-haspopup', 'listbox');
    btn.setAttribute('aria-controls', dropdown.id);
    btn.setAttribute('aria-expanded', 'false');
    dropdown.setAttribute('role', 'listbox');
    dropdown.setAttribute('aria-labelledby', btn.id);

    let searchQuery = '';
    const searchInput = searchable
        ? el('input', {
            type: 'search',
            class: 'custom-select-search-input',
            placeholder: config?.searchPlaceholder || 'Search...',
            'aria-label': config?.searchPlaceholder || 'Search',
            autocomplete: 'off',
            spellcheck: false,
        }) as HTMLInputElement
        : null;
    const searchWrap = searchInput
        ? el('div', {class: 'custom-select-search-wrap', role: 'presentation'}, searchInput)
        : null;
    const itemsHost: HTMLElement = searchable ? el('div', {class: 'custom-select-options-list', role: 'presentation'}) : dropdown;

    function getOptionElements(): HTMLElement[] {
        return Array.from(itemsHost.querySelectorAll<HTMLElement>('[role="option"]'));
    }

    function selectOption(opt: NormalizedCustomSelectOption): void {
        selectedOpt = opt;
        currentVal = opt.value;
        textSpan.textContent = opt.label;
        btn.classList.remove('is-placeholder');
        closeDropdown();
        btn.focus({preventScroll: true});
        if (typeof onChange === 'function') onChange(opt.value);
    }

    function renderItems(): void {
        if (!dropdown.isConnected) return;
        if (searchable && searchWrap) {
            if (!searchWrap.isConnected) {
                dropdown.replaceChildren(searchWrap, itemsHost);
            }
            itemsHost.replaceChildren();
        } else {
            dropdown.replaceChildren();
        }

        const q = searchQuery.trim().toLowerCase();
        const filtered = q
            ? normalized.filter((opt) =>
                opt.pinned
                || opt.label.toLowerCase().includes(q)
                || opt.value.toLowerCase().includes(q)
                || Boolean(opt.keywords && opt.keywords.toLowerCase().includes(q)))
            : normalized;

        let lastGroup: string | undefined;
        filtered.forEach((opt) => {
            if (opt.group && opt.group !== lastGroup) {
                lastGroup = opt.group;
                itemsHost.append(el('div', {class: 'custom-select-dropdown-group', role: 'presentation'}, opt.group));
            }
            const isSelected = selectedOpt && opt.value === selectedOpt.value;
            const item = el('div', {
                class: `custom-select-dropdown-item${isSelected ? ' is-selected' : ''}`,
                role: 'option',
                tabindex: '-1',
                'aria-selected': String(Boolean(isSelected)),
            });
            item.appendChild(el('span', {class: 'custom-select-item-text'}, opt.label));
            if (isSelected) {
                const check = el('span', {class: 'custom-select-checkmark-wrap'});
                check.appendChild(checkSvg());
                item.appendChild(check);
            }
            item.addEventListener('click', (e) => {
                e.stopPropagation();
                selectOption(opt);
            });
            itemsHost.append(item);
        });

        const rawQuery = searchQuery.trim();
        if (allowCustom && rawQuery) {
            const exact = normalized.some(
                (opt) => opt.value.toLowerCase() === q || opt.label.toLowerCase() === q,
            );
            if (!exact) {
                const customOpt: NormalizedCustomSelectOption = {value: rawQuery, label: rawQuery};
                const labelText = config?.customOptionLabel ? config.customOptionLabel(rawQuery) : rawQuery;
                const isSelected = selectedOpt?.value === rawQuery;
                const customItem = el('div', {
                    class: `custom-select-dropdown-item custom-select-dropdown-item--custom${isSelected ? ' is-selected' : ''}`,
                    role: 'option',
                    tabindex: '-1',
                    'aria-selected': String(Boolean(isSelected)),
                });
                customItem.appendChild(el('span', {class: 'custom-select-item-text'}, labelText));
                customItem.addEventListener('click', (e) => {
                    e.stopPropagation();
                    selectOption(customOpt);
                });
                itemsHost.append(customItem);
            }
        }
    }

    function applySelection(opt: NormalizedCustomSelectOption | undefined): void {
        selectedOpt = opt;
        currentVal = opt ? opt.value : '';
        textSpan.textContent = opt ? opt.label : placeholder;
        btn.classList.toggle('is-placeholder', !opt && Boolean(placeholder));
    }

    function positionDropdown(): void {
        const rect = btn.getBoundingClientRect();
        const minW = config?.minDropdownWidth ?? (searchable ? 220 : 160);
        const dropW = Math.min(Math.max(rect.width, minW), Math.max(160, window.innerWidth - 12));
        const maxLeft = Math.max(0, window.innerWidth - dropW - 6);
        const left = Math.min(rect.left, maxLeft);
        css(dropdown, {
            left: `${left}px`,
            width: `${dropW}px`,
            display: 'block',
            visibility: 'hidden',
        });
        const dropH = dropdown.offsetHeight;
        dropdown.style.visibility = 'visible';

        if (rect.bottom + dropH + 6 > window.innerHeight && rect.top - dropH - 6 > 0) {
            dropdown.style.top = `${rect.top - dropH - 6}px`;
        } else {
            dropdown.style.top = `${rect.bottom + 6}px`;
        }
    }

    let closeTimeout: ReturnType<typeof setTimeout> | null = null;

    function closeDropdown(immediate = false): void {
        btn.setAttribute('aria-expanded', 'false');
        btn.classList.remove('is-open');
        wrap.classList.remove('is-open');
        dropdown.inert = true;
        if (closeActiveSelect === closeDropdown) closeActiveSelect = undefined;
        document.removeEventListener('click', onDocClick);
        window.removeEventListener('scroll', onScroll, true);
        window.removeEventListener('resize', onResize);
        observer?.disconnect();
        if (closeTimeout) clearTimeout(closeTimeout);
        const finish = (): void => {
            searchQuery = '';
            if (searchInput) searchInput.value = '';
            dropdown.remove();
            dropdown.replaceChildren();
            itemsHost.replaceChildren();
            dropdown.style.display = 'none';
            dropdown.classList.remove('is-leaving');
            closeTimeout = null;
        };
        if (immediate || !dropdown.isConnected || (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches)) {
            finish();
        } else {
            dropdown.classList.add('is-leaving');
            closeTimeout = setTimeout(finish, 150);
        }
    }

    function openDropdown(): void {
        if (destroyed || !wrap.isConnected || btn.disabled || btn.closest('[inert]')) return;
        if (closeActiveSelect && closeActiveSelect !== closeDropdown) closeActiveSelect(true);
        closeActiveSelect = closeDropdown;
        if (closeTimeout) clearTimeout(closeTimeout);
        closeTimeout = null;
        searchQuery = '';
        if (searchInput) searchInput.value = '';
        document.body.appendChild(dropdown);
        dropdown.inert = false;
        renderItems();
        dropdown.classList.remove('is-leaving');
        dropdown.style.display = 'block';
        btn.classList.add('is-open');
        wrap.classList.add('is-open');
        positionDropdown();
        btn.setAttribute('aria-expanded', 'true');
        document.addEventListener('click', onDocClick);
        window.addEventListener('scroll', onScroll, {passive: true, capture: true});
        window.addEventListener('resize', onResize);
        observer ||= new MutationObserver(() => {
            if (!wrap.isConnected || btn.closest('[inert]')) closeDropdown(true);
        });
        observer.observe(document.body, {childList: true, subtree: true, attributes: true, attributeFilter: ['inert']});
        if (searchInput) {
            searchInput.focus({preventScroll: true});
        } else {
            dropdown.querySelector<HTMLElement>('.is-selected, .custom-select-dropdown-item')?.focus({preventScroll: true});
        }
    }

    if (searchInput) {
        searchInput.addEventListener('click', (e: MouseEvent) => e.stopPropagation(), {signal});
        searchInput.addEventListener('input', () => {
            searchQuery = searchInput.value;
            renderItems();
            positionDropdown();
        }, {signal});
        searchInput.addEventListener('keydown', (e: KeyboardEvent) => {
            if (e.key === 'Escape' || e.key === 'Tab') {
                if (e.key === 'Escape') e.preventDefault();
                e.stopPropagation();
                closeDropdown(true);
                btn.focus({preventScroll: true});
                return;
            }
            if (e.key === 'ArrowDown') {
                e.preventDefault();
                e.stopPropagation();
                const firstOpt = getOptionElements()[0];
                firstOpt?.focus({preventScroll: true});
                firstOpt?.scrollIntoView({block: 'nearest'});
                return;
            }
            if (e.key === 'Enter') {
                e.preventDefault();
                e.stopPropagation();
                getOptionElements()[0]?.click();
            }
        }, {signal});
    }

    btn.addEventListener('keydown', (e: KeyboardEvent) => {
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault();
            openDropdown();
        }
    }, {signal});

    dropdown.addEventListener('keydown', (e: KeyboardEvent) => {
        if (searchInput && document.activeElement === searchInput) return;
        if (e.key === 'Escape' || e.key === 'Tab') {
            if (e.key === 'Escape') e.preventDefault();
            e.stopPropagation();
            closeDropdown(true);
            btn.focus({preventScroll: true});
            return;
        }
        const items = getOptionElements();
        const index = items.indexOf(document.activeElement as HTMLElement);
        if (index < 0) return;
        if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            e.stopPropagation();
            items[index].click();
        } else if (e.key === 'ArrowUp' && index === 0 && searchInput) {
            e.preventDefault();
            searchInput.focus({preventScroll: true});
        } else if (['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(e.key)) {
            e.preventDefault();
            const next = e.key === 'Home' ? 0 : e.key === 'End' ? items.length - 1 : (index + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
            items[next].focus({preventScroll: true});
            items[next].scrollIntoView({block: 'nearest'});
        }
    }, {signal});

    btn.addEventListener('click', (e: MouseEvent) => {
        e.stopPropagation();
        const isOpen = dropdown.style.display === 'block' && !dropdown.classList.contains('is-leaving');
        if (isOpen) closeDropdown();
        else openDropdown();
    }, {signal});

    const onDocClick = (e: MouseEvent): void => {
        const target = e.target as Node | null;
        if (target && !wrap.contains(target) && !dropdown.contains(target)) {
            closeDropdown();
        }
    };

    const onScroll = (event: Event): void => {
        if (!(event.target instanceof Node) || !dropdown.contains(event.target)) positionDropdown();
    };

    const onResize = (): void => closeDropdown();

    let observer: MutationObserver | undefined;
    let destroyed = false;

    function destroy(): void {
        destroyed = true;
        closeDropdown(true);
        listeners.abort();
    }

    wrap.appendChild(btn);

    const controller = wrap as CustomSelectController;
    controller.wrap = wrap;
    controller.getValue = () => currentVal;
    controller.setValue = (v: string) => {
        let opt = normalized.find((o) => o.value === v);
        if (!opt && v && allowCustom) {
            opt = {value: v, label: v};
        } else if (!opt && !v && placeholder) {
            applySelection(undefined);
            renderItems();
            return;
        }
        if (!opt) return;
        applySelection(opt);
        renderItems();
    };
    controller.setOptions = (nextOptions: readonly CustomSelectOption[], preferredValue?: string) => {
        normalized = normalizeOptions(nextOptions);
        const targetVal = preferredValue !== undefined ? preferredValue : currentVal;
        let keep = targetVal ? normalized.find((o) => o.value === targetVal) : undefined;
        if (!keep && targetVal && allowCustom) {
            keep = {value: targetVal, label: targetVal};
        } else if (!keep && !placeholder) {
            keep = normalized[0];
        }
        applySelection(keep);
        closeDropdown(true);
        renderItems();
        return currentVal;
    };
    controller.setDisabled = (disabled: boolean) => {
        btn.disabled = disabled;
        wrap.classList.toggle('is-disabled', disabled);
        if (disabled) closeDropdown(true);
    };
    controller.destroy = destroy;

    return controller;
}
