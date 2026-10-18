/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {collapseElement, expandElement} from './height-anim.ts';

const animatedDisclosures = new WeakSet<HTMLDetailsElement>();

export interface AnimatedDetailsOptions {
    content: HTMLElement;
    expandDuration?: number;
    collapseDuration?: number;
    marginTop?: string;
}

export interface AnimatedDetailsController {
    destroy: () => void;
}

/**
 * Bind a details/summary disclosure to reversible height and opacity transitions.
 */
export function bindAnimatedDetails(
    details: HTMLDetailsElement,
    {
        content,
        expandDuration = 240,
        collapseDuration = 210,
        marginTop = '',
    }: AnimatedDetailsOptions,
): AnimatedDetailsController | null {
    if (!(details instanceof HTMLDetailsElement) || !(content instanceof HTMLElement) ||
        animatedDisclosures.has(details)) {
        return null;
    }
    const summary = Array.from(details.children).find((child): child is HTMLElement => child.localName === 'summary');
    if (!(summary instanceof HTMLElement)) return null;
    animatedDisclosures.add(details);
    let desiredOpen = details.open;
    let operation = 0;
    summary.setAttribute('aria-expanded', String(desiredOpen));
    if (desiredOpen) {
        content.hidden = false;
        content.classList.add('is-visible');
    } else {
        content.hidden = true;
    }

    const handleToggle = (event: MouseEvent): void => {
        event.preventDefault();
        desiredOpen = !desiredOpen;
        const currentOperation = ++operation;
        summary.setAttribute('aria-expanded', String(desiredOpen));
        if (desiredOpen) {
            details.open = true;
            void expandElement(content, {
                duration: expandDuration,
                marginTop,
            });
            return;
        }
        void collapseElement(content, {
            duration: collapseDuration,
            marginTop: Boolean(marginTop),
        }).then(() => {
            if (currentOperation === operation && !desiredOpen) details.open = false;
        });
    };
    summary.addEventListener('click', handleToggle);
    return {
        destroy(): void {
            operation += 1;
            summary.removeEventListener('click', handleToggle);
            animatedDisclosures.delete(details);
        },
    };
}
