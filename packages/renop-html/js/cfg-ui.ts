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
import {collapseElement, expandElement} from '@renop/ui/height-anim';
import {t} from './i18n.js';
import {createIcon, createToggle} from './components.js';

let configSectionSequence = 0;

export interface TagListInputOptions {
    items?: string[];
    type?: 'allow' | 'deny' | string;
    placeholder?: string;
    emptyText?: string;
    onChange: (items: string[]) => void;
}

export interface CreateSectionOptions {
    collapsible?: boolean;
    defaultCollapsed?: boolean;
}

/**
 * Creates a config-styled text/password input that fires onChange with the string value on change.
 */
export function makeCfgInput(
    value: string | null | undefined,
    placeholder: string | null | undefined,
    type: string = 'text',
    onChange: (val: string) => void,
    extraAttrs: Record<string, string | number | boolean> = {}
): HTMLInputElement {
    const defaultAutocomplete = type === 'password' ? 'new-password' : 'off';
    const attrs: Record<string, string | number | boolean> = {
        class: 'cfg-input',
        type,
        value: value ?? '',
        placeholder: placeholder ?? '',
        autocomplete: defaultAutocomplete,
        ...extraAttrs,
    };
    const input = el('input', attrs) as HTMLInputElement;
    input.addEventListener('change', (e: Event) => {
        const target = e.target as HTMLInputElement;
        onChange(target.value);
    });
    return input;
}

/**
 * Creates a config-styled input that forwards the native `input` event to onChange.
 */
export function buildInput(
    type: string,
    value: string | number | null | undefined,
    placeholder: string | null | undefined,
    onChange: (e: Event & { target: HTMLInputElement; currentTarget: HTMLInputElement }) => void
): HTMLInputElement {
    const defaultAutocomplete = type === 'password' ? 'new-password' : 'off';
    const input = el('input', {
        class: 'cfg-input',
        type,
        value: value ?? '',
        placeholder: placeholder ?? '',
        autocomplete: defaultAutocomplete,
    }) as HTMLInputElement;
    input.addEventListener('input', (e: Event) => onChange(e as Event & {
        target: HTMLInputElement;
        currentTarget: HTMLInputElement
    }));
    return input;
}

/**
 * Creates a compact labeled toggle for inline option rows.
 */
export function makeInlineToggle(labelText: string, checked: boolean, onChange: (val: boolean) => void): HTMLLabelElement {
    const wrap = el('label', {
        style: {
            display: 'flex',
            alignItems: 'center',
            gap: '0.4rem',
            cursor: 'pointer',
            fontSize: '0.82rem',
            whiteSpace: 'nowrap',
        }
    }) as HTMLLabelElement;
    wrap.appendChild(el('span', {}, labelText));
    wrap.appendChild(createToggle(checked, onChange));
    return wrap;
}

/**
 * Creates a compact labeled number input for inline option rows.
 */
export function makeInlineNumber(labelText: string, value: number | null | undefined, onChange: (val: number) => void): HTMLDivElement {
    const wrap = el('div', {style: {display: 'flex', alignItems: 'center', gap: '0.4rem'}}) as HTMLDivElement;
    wrap.appendChild(el('span', {style: {fontSize: '0.82rem', whiteSpace: 'nowrap', opacity: '0.75'}}, labelText));
    const inp = el('input', {
        type: 'number',
        class: 'cfg-input',
        value: value ?? 0,
        autocomplete: 'off',
        style: {maxWidth: '80px', padding: '0.35rem 0.5rem', fontSize: '0.82rem'}
    }) as HTMLInputElement;
    inp.addEventListener('change', (e: Event) => {
        const target = e.target as HTMLInputElement;
        onChange(parseInt(target.value, 10));
    });
    wrap.appendChild(inp);
    return wrap;
}

/**
 * Creates an editable chip/tag list for allow or deny artifact rules.
 */
export function makeTagListInput({
                                     items = [],
                                     type = 'allow',
                                     placeholder = '',
                                     emptyText = '',
                                     onChange,
                                 }: TagListInputOptions): HTMLDivElement {
    const list = Array.isArray(items) ? [...items] : [];

    const container = el('div', {class: 'tag-list-editor'}) as HTMLDivElement;

    const chipsWrap = el('div', {class: 'tag-list-chips'});
    const inputRow = el('div', {class: 'tag-list-input-row'});
    const input = el('input', {
        type: 'text',
        class: 'cfg-input tag-list-input',
        placeholder: placeholder || t('repos.addRulePlaceholder'),
        autocomplete: 'off',
    }) as HTMLInputElement;
    const addBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm tag-list-add-btn',
    }, createIcon('plus'), el('span', {}, t('repos.addRuleBtn')));

    const clearBtn = el('button', {
        type: 'button',
        class: 'tag-list-clear-btn',
        title: t('repos.clearAllRules'),
    }, t('repos.clearAllRules'));

    const errorBox = el('div', {class: 'tag-list-error', style: {display: 'none'}});

    function showError(msg: string): void {
        errorBox.textContent = msg;
        errorBox.style.display = 'flex';
        input.classList.add('is-invalid');
    }

    function clearError(): void {
        errorBox.textContent = '';
        errorBox.style.display = 'none';
        input.classList.remove('is-invalid');
    }

    function captureChipRects(): Map<string, DOMRect> {
        const rects = new Map<string, DOMRect>();
        chipsWrap.querySelectorAll('.tag-chip').forEach((c) => {
            const elChip = c as HTMLElement;
            if (elChip.dataset.itemKey) {
                rects.set(elChip.dataset.itemKey, elChip.getBoundingClientRect());
            }
        });
        return rects;
    }

    function animateFLIP(firstRects: Map<string, DOMRect> | null): void {
        if (!firstRects || firstRects.size === 0) return;

        const currentChips = Array.from(chipsWrap.querySelectorAll('.tag-chip')) as HTMLElement[];

        currentChips.forEach((chip) => {
            const key = chip.dataset.itemKey;
            if (!key) return;
            const firstRect = firstRects.get(key);
            if (!firstRect) return;

            const lastRect = chip.getBoundingClientRect();
            const dx = firstRect.left - lastRect.left;
            const dy = firstRect.top - lastRect.top;

            if (dx !== 0 || dy !== 0) {
                chip.style.transition = 'none';
                chip.style.transform = `translate3d(${dx}px, ${dy}px, 0)`;

                requestAnimationFrame(() => {
                    requestAnimationFrame(() => {
                        chip.style.transition = 'transform 0.28s cubic-bezier(0.16, 1, 0.3, 1)';
                        chip.style.transform = 'translate3d(0, 0, 0)';

                        setTimeout(() => {
                            chip.style.transition = '';
                            chip.style.transform = '';
                        }, 290);
                    });
                });
            }
        });
    }

    function renderChips(animateHeight: boolean = true, firstRects: Map<string, DOMRect> | null = null): void {
        const oldHeight = chipsWrap.offsetHeight;

        chipsWrap.innerHTML = '';
        if (list.length === 0) {
            clearBtn.style.display = 'none';
            const emptyEl = el('span', {class: 'tag-list-empty'}, emptyText);
            chipsWrap.appendChild(emptyEl);
        } else {
            clearBtn.style.display = 'inline-block';
            list.forEach((item, idx) => {
                const isNew = !firstRects || !firstRects.has(item);
                const chip = el('span', {
                    class: `tag-chip tag-chip--${type}${isNew ? ' tag-chip--new' : ''}`,
                });
                chip.dataset.itemKey = item;

                const textSpan = el('span', {class: 'tag-chip-text'}, item);
                const removeBtn = el('button', {
                    type: 'button',
                    class: 'tag-chip-remove',
                    ariaLabel: 'Remove rule',
                    title: t('common.delete') || 'Remove',
                }, createIcon('close', {width: '12', height: '12'}));
                removeBtn.addEventListener('click', (e: MouseEvent) => {
                    e.stopPropagation();
                    const rects = captureChipRects();

                    chip.style.transition = 'opacity 0.14s ease, transform 0.14s ease';
                    chip.style.opacity = '0';
                    chip.style.transform = 'scale(0.6)';

                    setTimeout(() => {
                        list.splice(idx, 1);
                        clearError();
                        renderChips(true, rects);
                        onChange(list);
                    }, 140);
                });

                chip.appendChild(textSpan);
                chip.appendChild(removeBtn);
                chipsWrap.appendChild(chip);
            });
        }

        if (firstRects) {
            animateFLIP(firstRects);
        }

        chipsWrap.scrollTop = chipsWrap.scrollHeight;

        if (animateHeight && oldHeight > 0) {
            const targetHeight = Math.min(chipsWrap.scrollHeight, 108);
            if (Math.abs(oldHeight - targetHeight) > 2) {
                chipsWrap.style.height = oldHeight + 'px';
                chipsWrap.style.transition = 'height 0.3s cubic-bezier(0.16, 1, 0.3, 1)';
                void chipsWrap.offsetHeight;
                chipsWrap.style.height = targetHeight + 'px';

                setTimeout(() => {
                    chipsWrap.style.height = '';
                    chipsWrap.style.transition = '';
                }, 310);
            }
        }
    }

    function addItemsFromRaw(rawText: string): void {
        clearError();
        if (!rawText) return;

        const firstRects = captureChipRects();
        const parts = rawText.split(/[,;\n\r\t]+/).map((s) => s.trim()).filter(Boolean);
        let addedCount = 0;
        let hasDuplicate = false;

        parts.forEach((part) => {
            if (list.includes(part)) {
                hasDuplicate = true;
            } else {
                list.push(part);
                addedCount++;
            }
        });

        if (hasDuplicate && addedCount === 0) {
            showError(t('repos.ruleExists'));
        }

        if (addedCount > 0) {
            input.value = '';
            renderChips(true, firstRects);
            onChange(list);
        }
    }

    input.addEventListener('keydown', (e: KeyboardEvent) => {
        if (e.key === 'Enter') {
            e.preventDefault();
            addItemsFromRaw(input.value);
        } else if (e.key === ',' || e.key === ';') {
            e.preventDefault();
            addItemsFromRaw(input.value);
        } else if (e.key === 'Backspace' && input.value === '' && list.length > 0) {
            const firstRects = captureChipRects();
            list.pop();
            clearError();
            renderChips(true, firstRects);
            onChange(list);
        } else {
            clearError();
        }
    });

    input.addEventListener('paste', () => {
        setTimeout(() => {
            if (input.value.includes(',') || input.value.includes(';') || input.value.includes('\n')) {
                addItemsFromRaw(input.value);
            }
        }, 10);
    });

    addBtn.addEventListener('click', () => {
        addItemsFromRaw(input.value);
    });

    clearBtn.addEventListener('click', () => {
        if (list.length > 0) {
            const firstRects = captureChipRects();
            list.length = 0;
            clearError();
            renderChips(true, firstRects);
            onChange(list);
        }
    });

    const header = el('div', {class: 'tag-list-header'});
    header.appendChild(clearBtn);

    inputRow.appendChild(input);
    inputRow.appendChild(addBtn);

    container.appendChild(chipsWrap);
    container.appendChild(inputRow);
    container.appendChild(errorBox);
    container.appendChild(header);

    renderChips();
    return container;
}

/**
 * Creates a config section with header (icon, title, subtitle) and a `.cfg-fields` body.
 */
export function createSection(
    iconSvg: string | Node | null | undefined,
    title: string,
    subtitle?: string | null,
    options: CreateSectionOptions = {}
): HTMLDivElement {
    const collapsible = options.collapsible !== false;
    const defaultCollapsed = options.defaultCollapsed !== false;

    const sectionClasses = ['cfg-section'];
    if (collapsible && defaultCollapsed) {
        sectionClasses.push('is-collapsed');
    }

    const section = el('div', {class: sectionClasses.join(' ')}) as HTMLDivElement;
    const header = el('div', {class: 'cfg-section-header'});

    const iconDiv = el('div', {class: 'cfg-section-icon'});
    if (typeof iconSvg === 'string') {
        iconDiv.innerHTML = iconSvg;
    } else if (iconSvg instanceof Node) {
        iconDiv.appendChild(iconSvg);
    }
    header.appendChild(iconDiv);

    const meta = el('div', {class: 'cfg-section-meta'},
        el('h3', {class: 'cfg-section-title'}, title),
        subtitle ? el('p', {class: 'cfg-section-subtitle'}, subtitle) : null
    );
    header.appendChild(meta);

    const fields = el('div', {class: 'cfg-fields'});
    const bodyInner = el('div', {class: 'cfg-section-body-inner'}, fields);
    const body = el('div', {class: 'cfg-section-body'}, bodyInner);
    body.id = `cfg-section-${++configSectionSequence}`;
    body.inert = collapsible && defaultCollapsed;

    if (collapsible) {
        header.tabIndex = 0;
        header.setAttribute('role', 'button');
        header.setAttribute('aria-expanded', String(!defaultCollapsed));
        const chevronBox = el('div', {class: 'cfg-section-chevron'}, createIcon('chevronDown'));
        header.appendChild(chevronBox);
        header.addEventListener('click', (e: MouseEvent) => {
            const target = e.target as HTMLElement | null;
            if (target?.closest('button, a, input, select')) return;
            const collapsed = section.classList.toggle('is-collapsed');
            header.setAttribute('aria-expanded', String(!collapsed));
            body.inert = collapsed;
        });
        header.addEventListener('keydown', (e: KeyboardEvent) => {
            if (e.target === header && !e.repeat && (e.key === 'Enter' || e.key === ' ')) {
                e.preventDefault();
                header.click();
            }
        });
        header.setAttribute('aria-controls', body.id);
    }

    section.appendChild(header);
    section.appendChild(body);

    const originalAppendChild = section.appendChild.bind(section);
    section.appendChild = function <T extends Node>(child: T): T {
        if ((child as Node) === header || (child as Node) === body) {
            return originalAppendChild(child);
        }
        return bodyInner.appendChild(child);
    };

    return section;
}

/** Toggle dependent settings with the shared cancellable height animation. */
export function animateFieldsToggle(
    container: (HTMLElement & { _fieldsVisible?: boolean }) | null | undefined,
    show: boolean
): void {
    if (!container) return;
    const visible = typeof container._fieldsVisible === 'boolean'
        ? container._fieldsVisible
        : !container.hidden && container.style.display !== 'none';
    container.inert = !show;
    container._fieldsVisible = show;
    if (visible === show) return;
    if (show) void expandElement(container, {duration: 280});
    else void collapseElement(container, {duration: 240, marginTop: false});
}
