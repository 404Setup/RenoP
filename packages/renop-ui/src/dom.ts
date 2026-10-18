/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export type DOMChild = Node | string | number | boolean | null | undefined | DOMChild[];

export type StyleMap = Record<string, string | number | null | undefined>;

export type ClassStateMap = Record<string, boolean | null | undefined>;

export interface ElementProps {
    class?: string;
    className?: string;
    text?: string;
    html?: string;
    style?: string | StyleMap;
    dataset?: Record<string, string | number | boolean | null | undefined>;
    role?: string;
    id?: string;
    title?: string;
    tabIndex?: number;
    disabled?: boolean;
    hidden?: boolean;
    checked?: boolean;
    selected?: boolean;
    value?: string | number;
    type?: string;
    ariaLabel?: string;
    ariaHidden?: string;
    ariaLive?: 'polite' | 'assertive' | 'off';
    ariaModal?: 'true' | 'false';
    ariaDescribedBy?: string;
    ariaLabelledBy?: string;

    [prop: string]: unknown;
}

/**
 * Find the first element matching a selector.
 */
export function qs<E extends Element = HTMLElement>(selector: string, root: ParentNode = document): E | null {
    return root.querySelector<E>(selector);
}

/**
 * Find every element matching a selector as a real array.
 */
export function qsa<E extends Element = HTMLElement>(selector: string, root: ParentNode = document): E[] {
    return Array.from(root.querySelectorAll<E>(selector));
}

/**
 * Bind an event listener and return its unbind function.
 */
export function on(
    target: EventTarget | null | undefined,
    type: string,
    handler: EventListenerOrEventListenerObject,
    options?: boolean | AddEventListenerOptions
): () => void {
    if (!target) return () => {
    };
    target.addEventListener(type, handler, options);
    return () => target.removeEventListener(type, handler, options);
}

/**
 * Bind one delegated listener on a root; the matched descendant is passed as the second argument.
 */
export function delegate<E extends Element = Element, Ev extends Event = Event>(
    root: Element | Document,
    type: string,
    selector: string,
    handler: (event: Ev, matched: E) => void
): () => void {
    return on(root, type, (event: Event) => {
        const target = event.target as Node | null;
        const origin = target instanceof Element ? target : target?.parentElement;
        const matched = origin?.closest(selector) as E | null;
        if (matched && matched !== root && (root as Element).contains?.(matched)) {
            handler(event as Ev, matched);
        }
    });
}

/**
 * Assign inline styles. Names containing `-` (including custom properties) use `setProperty`.
 */
export function css<T extends HTMLElement>(node: T | null | undefined, styles: StyleMap): T | null | undefined {
    if (!node) return node;
    for (const [name, value] of Object.entries(styles)) {
        if (name.includes('-')) {
            node.style.setProperty(name, value == null ? '' : String(value));
        } else {
            (node.style as unknown as Record<string, string | null | undefined>)[name] = value == null ? '' : String(value);
        }
    }
    return node;
}

/**
 * Find an element by id.
 */
export function byId<E extends HTMLElement = HTMLElement>(id: string): E | null {
    return document.getElementById(id) as E | null;
}

/**
 * Set an element's text; a missing element is ignored.
 */
export function setText(node: Node | null | undefined, text: string): void {
    if (node) node.textContent = text;
}

/**
 * Run a callback once the document is parsed; callbacks are always asynchronous.
 */
export function onReady(callback: () => void): void {
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', callback, {once: true});
    } else {
        setTimeout(callback, 0);
    }
}

/**
 * Toggle a set of classes from a state map in one pass.
 */
export function toggleClasses<T extends Element>(node: T | null | undefined, states: ClassStateMap): T | null | undefined {
    if (!node) return node;
    for (const [name, enabled] of Object.entries(states)) {
        node.classList.toggle(name, !!enabled);
    }
    return node;
}

/**
 * Restart a CSS animation by removing a class, forcing a reflow, and re-adding it.
 */
export function retriggerClass<T extends Element>(node: T | null | undefined, className: string): T | null | undefined {
    if (!node) return node;
    node.classList.remove(className);
    if (node instanceof HTMLElement) {
        void node.offsetWidth;
    }
    node.classList.add(className);
    return node;
}

/**
 * Set an element's visibility through the `hidden` property.
 */
export function show<T extends HTMLElement>(node: T | null | undefined, visible = true): T | null | undefined {
    if (node) node.hidden = !visible;
    return node;
}

/**
 * Enable or disable several controls at once.
 */
export function setDisabled(
    nodes: Iterable<HTMLElement | null | undefined> | HTMLElement | null | undefined,
    disabled: boolean
): void {
    const list = nodes instanceof Element || nodes == null ? [nodes] : nodes;
    for (const node of list) {
        if (node && 'disabled' in node) {
            (node as HTMLButtonElement | HTMLInputElement).disabled = !!disabled;
        }
    }
}

/**
 * Mark an element busy, pairing the `is-busy` class with `aria-busy`.
 */
export function setBusy<T extends Element>(node: T | null | undefined, busy = true): T | null | undefined {
    if (!node) return node;
    node.classList.toggle('is-busy', !!busy);
    node.setAttribute('aria-busy', busy ? 'true' : 'false');
    return node;
}

/**
 * Escape text for safe insertion into an HTML string.
 */
export function escapeHtml(value: string | number | boolean | null | undefined): string {
    if (value == null) return '';
    return String(value)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

/**
 * Wrap a function so it runs only after calls have stopped for `ms`.
 */
export function debounce<TArgs extends any[]>(
    fn: (...args: TArgs) => void,
    ms = 150
): ((...args: TArgs) => void) & { cancel: () => void } {
    let timer: ReturnType<typeof setTimeout> | null = null;
    const wrapped = (...args: TArgs) => {
        if (timer !== null) clearTimeout(timer);
        timer = setTimeout(() => {
            timer = null;
            fn(...args);
        }, ms);
    };
    wrapped.cancel = () => {
        if (timer !== null) clearTimeout(timer);
        timer = null;
    };
    return wrapped;
}

/**
 * Wrap a function so it runs at most once per `ms`.
 */
export function throttle<TArgs extends any[]>(
    fn: (...args: TArgs) => void,
    ms = 150
): ((...args: TArgs) => void) & { cancel: () => void } {
    let timer: ReturnType<typeof setTimeout> | null = null;
    let pending: TArgs | null = null;
    const wrapped = (...args: TArgs) => {
        if (timer !== null) {
            pending = args;
            return;
        }
        fn(...args);
        timer = setTimeout(() => {
            timer = null;
            if (pending) {
                const next = pending;
                pending = null;
                wrapped(...next);
            }
        }, ms);
    };
    wrapped.cancel = () => {
        if (timer !== null) clearTimeout(timer);
        timer = null;
        pending = null;
    };
    return wrapped;
}

function appendFlattened(parent: Node, child: DOMChild): void {
    if (child == null || child === false) return;
    if (Array.isArray(child)) {
        for (const c of child) appendFlattened(parent, c);
    } else if (child instanceof Node) {
        parent.appendChild(child);
    } else {
        parent.appendChild(document.createTextNode(String(child)));
    }
}

/**
 * Create a DOM element with attributes and children.
 */
export function el<K extends keyof HTMLElementTagNameMap>(
    tag: K,
    attrs?: ElementProps,
    ...children: DOMChild[]
): HTMLElementTagNameMap[K];
export function el(
    tag: string,
    attrs?: ElementProps,
    ...children: DOMChild[]
): HTMLElement;
export function el(
    tag: string,
    attrs: ElementProps = {},
    ...children: DOMChild[]
): HTMLElement {
    const node = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
        if (v == null || v === false) continue;
        if (k === 'class' || k === 'className') {
            node.className = String(v);
        } else if (k === 'text') {
            node.textContent = String(v);
        } else if (k === 'html') {
            node.innerHTML = String(v);
        } else if (k === 'style' && typeof v === 'object') {
            Object.assign(node.style, v);
        } else if (k === 'style' && typeof v === 'string') {
            node.setAttribute('style', v);
        } else if (k.startsWith('on') && typeof v === 'function') {
            node.addEventListener(k.slice(2).toLowerCase(), v as EventListener);
        } else if (k === 'dataset' && typeof v === 'object') {
            Object.assign(node.dataset, v);
        } else if (k.startsWith('data-') || k.startsWith('aria-') || k === 'role' || k === 'for') {
            node.setAttribute(k, v === true ? '' : String(v));
        } else {
            try {
                if (k in node || k === 'value' || k === 'checked' || k === 'disabled' || k === 'selected') {
                    (node as unknown as Record<string, unknown>)[k] = v;
                } else {
                    node.setAttribute(k, v === true ? '' : String(v));
                }
            } catch {
                node.setAttribute(k, v === true ? '' : String(v));
            }
        }
    }
    for (const child of children) {
        appendFlattened(node, child);
    }
    return node;
}

/**
 * Create an SVG element in its native namespace.
 */
export function svg<K extends keyof SVGElementTagNameMap>(
    tag: K,
    attrs?: Record<string, string | number | boolean>,
    ...children: (Node | string | number)[]
): SVGElementTagNameMap[K];
export function svg(
    tag: string,
    attrs?: Record<string, string | number | boolean>,
    ...children: (Node | string | number)[]
): SVGElement;
export function svg(
    tag: string,
    attrs: Record<string, string | number | boolean> = {},
    ...children: (Node | string | number)[]
): SVGElement {
    const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
    for (const [name, value] of Object.entries(attrs)) {
        node.setAttribute(name, String(value));
    }
    const flat = children.flat(Infinity as 1) as (Node | string | number)[];
    if (typeof (node as unknown as Element).append === 'function') {
        (node as unknown as Element).append(...flat as (Node | string)[]);
    } else {
        for (const child of flat) {
            if (typeof child === 'object' && child !== null && 'nodeType' in child) {
                node.appendChild(child as Node);
            } else if (child != null) {
                node.appendChild(document.createTextNode(String(child)));
            }
        }
    }
    return node;
}

/**
 * Remove all child nodes from an element.
 */
export function clear<T extends Node>(node: T | null | undefined): T | null | undefined {
    if (node && 'replaceChildren' in node && typeof (node as unknown as Element).replaceChildren === 'function') {
        (node as unknown as Element).replaceChildren();
    }
    return node;
}

/**
 * Build a small inline SVG checkmark icon (stroke, currentColor).
 */
export function iconCheck(): SVGSVGElement {
    const icon = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    icon.setAttribute('viewBox', '0 0 24 24');
    icon.setAttribute('width', '16');
    icon.setAttribute('height', '16');
    icon.setAttribute('fill', 'none');
    icon.setAttribute('stroke', 'currentColor');
    icon.setAttribute('stroke-width', '2.5');
    icon.setAttribute('stroke-linecap', 'round');
    icon.setAttribute('stroke-linejoin', 'round');
    icon.setAttribute('aria-hidden', 'true');
    const p = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
    p.setAttribute('points', '20 6 9 17 4 12');
    icon.appendChild(p);
    return icon;
}
