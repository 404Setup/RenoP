/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el, type ElementProps} from './dom.ts';

export interface ButtonProps {
    type?: 'button' | 'submit' | 'reset';
    class?: string;
    id?: string;
    title?: string;
    disabled?: boolean;
    style?: string | Record<string, string | number | null | undefined>;
    iconNode?: Node;
    createIcon?: (name: string, props?: Record<string, string | number | boolean>) => Node;
    icon?: string;
    iconProps?: Record<string, string | number | boolean>;
    onClick?: (event: MouseEvent) => void | Promise<void>;
}

export async function runButtonAction<T>(
    button: HTMLButtonElement | (HTMLElement & { disabled?: boolean }) | null | undefined,
    action: (button: HTMLElement) => Promise<T> | T
): Promise<T | undefined> {
    if (!button || typeof action !== 'function' || button.disabled) return undefined;
    button.disabled = true;
    try {
        return await action(button);
    } finally {
        button.disabled = false;
    }
}

/**
 * Create a styled button element with optional icon and click handler.
 */
export function createButton(text: string | Node, props: ButtonProps = {}): HTMLButtonElement {
    const btnProps: ElementProps = {
        type: props.type || 'button',
        class: props.class || 'pill-btn pill-btn--primary',
    };
    if (props.id) btnProps.id = props.id;
    if (props.title) btnProps.title = props.title;
    if (props.disabled) btnProps.disabled = true;
    if (props.style) btnProps.style = props.style;

    const children: (Node | string)[] = [];
    let hasIcon = false;
    if (props.iconNode) {
        children.push(props.iconNode);
        hasIcon = true;
    } else if (props.icon && typeof props.createIcon === 'function') {
        children.push(props.createIcon(props.icon, props.iconProps || {}));
        hasIcon = true;
    }

    if (text) {
        if (typeof text === 'object' && text instanceof Node) {
            children.push(text);
        } else {
            children.push(document.createTextNode((hasIcon ? ' ' : '') + String(text)));
        }
    }

    const btn = el('button', btnProps, ...children) as HTMLButtonElement;
    if (props.onClick) {
        btn.addEventListener('click', props.onClick as EventListener);
    }
    return btn;
}
