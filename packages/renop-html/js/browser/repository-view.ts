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
import {morphElementHeight} from '@renop/ui/height-anim';

const entranceTimers = new WeakMap<HTMLElement, ReturnType<typeof setTimeout>>();

/**
 * Cancel the pending entrance-class cleanup for a persistent repository view.
 * @param container - Repository view container.
 */
function clearEntranceTimer(container: HTMLElement | null | undefined): void {
    if (!container) return;
    const timer = entranceTimers.get(container);
    if (timer) clearTimeout(timer);
    entranceTimers.delete(container);
}

export interface EnsureRepositoryViewOptions {
    id: string;
    className?: string;
    create?: boolean;
    mountSelectors?: string[];
    mountResolver?: (() => HTMLElement | null) | null;
}

/**
 * Locate a persistent repository view and optionally create it at a standard mount point.
 * Every view carries the shared `protocol-repository-view` class so one stylesheet owns its shell.
 * @param current - Previously resolved container.
 * @param options - View configuration.
 * @returns Resolved view container.
 */
export function ensureRepositoryView(
    current: HTMLElement | null | undefined,
    {
        id,
        className = '',
        create = false,
        mountSelectors = [],
        mountResolver = null
    }: EnsureRepositoryViewOptions
): HTMLElement | null {
    if (current?.isConnected) return current;
    let container = document.getElementById(id);
    if (container || !create) return container;
    container = el('section', {
        id, class: `protocol-repository-view${className ? ` ${className}` : ''}`, hidden: true
    }) as HTMLElement;
    const mount = (typeof mountResolver === 'function' ? mountResolver() : null) ||
        mountSelectors.map((selector) => document.querySelector(selector) as HTMLElement | null).find(Boolean) || document.body;
    mount.appendChild(container);
    return container;
}

/**
 * Hide and clear a persistent repository view without leaving animation state behind.
 * @param container - Repository view container.
 * @param extraClasses - Additional state classes to remove.
 */
export function hideRepositoryView(container: HTMLElement | null | undefined, extraClasses: string[] = []): void {
    if (!container) return;
    clearEntranceTimer(container);
    container.hidden = true;
    container.classList.remove('is-visible', 'is-updating', 'is-entering', ...extraClasses);
    container.removeAttribute('aria-busy');
    container.replaceChildren();
}

/**
 * Synchronize repository loading state and accessibility metadata.
 * @param container - Repository view container.
 * @param busy - Whether a route request is in flight.
 */
export function setRepositoryViewBusy(container: HTMLElement | null | undefined, busy: boolean): void {
    if (!container) return;
    container.classList.toggle('is-updating', busy);
    if (busy) container.setAttribute('aria-busy', 'true');
    else container.removeAttribute('aria-busy');
}

export interface ReplaceRepositoryViewOptions {
    duration?: number;
    enter?: boolean;
    enterDuration?: number;
}

/**
 * Replace repository content with shared height and entrance animation handling.
 * @param container - Repository view container.
 * @param content - Replacement nodes or DOM mutation callback.
 * @param options - Animation options.
 */
export async function replaceRepositoryView(
    container: HTMLElement | null | undefined,
    content: (Node | null | undefined)[] | Node | (() => void),
    {
        duration = 280,
        enter = true,
        enterDuration = 380
    }: ReplaceRepositoryViewOptions = {}
): Promise<void> {
    if (!container) return;
    const nodes = Array.isArray(content)
        ? content.filter((node): node is Node => Boolean(node))
        : (typeof content === 'function' ? [] : (content ? [content] : []));
    const replaceContent = typeof content === 'function'
        ? content
        : () => container.replaceChildren(...nodes);
    clearEntranceTimer(container);
    container.classList.remove('is-entering');
    const mutate = () => {
        if (enter) {
            container.classList.add('is-entering');
            const timer = setTimeout(() => {
                entranceTimers.delete(container);
                if (container.isConnected) container.classList.remove('is-entering');
            }, enterDuration);
            entranceTimers.set(container, timer);
        }
        replaceContent();
    };
    await morphElementHeight(container, mutate, {duration});
    setRepositoryViewBusy(container, false);
}

export {
    createRepositoryBackButton,
    createRepositoryFactsSection,
    createRepositoryMirrorBadge,
    formatRepositoryTimestamp,
    createProtocolHero,
    createProtocolSection,
    createProtocolKicker,
    createProtocolVersionBadge,
    createProtocolMetaItem,
    type ProtocolHeroOptions,
    type ProtocolSectionOptions,
    type RepositoryBackButtonOptions,
    type ProtocolFact,
    type ProtocolFact as RepositoryFact,
    type ProtocolMetaItem
} from './protocol-ui.ts';
