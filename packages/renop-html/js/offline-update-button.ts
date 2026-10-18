/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {showOfflineUpdateModal} from './alert.js';

interface PressState {
    timer: ReturnType<typeof setTimeout> | null;
    triggered: boolean;
}

const presses = new WeakMap<HTMLButtonElement, PressState>();

/** Cancel a pending offline-update gesture without invoking an update. */
export function cancelOfflineUpdatePress(button: HTMLButtonElement | null | undefined): void {
    if (!button) return;
    const press = presses.get(button);
    if (press?.timer) clearTimeout(press.timer);
    if (press) press.timer = null;
    button.classList.remove('is-pressing');
}

/** Bind a pointer long press, suppressing its click and preserving keyboard activation. */
export function bindOfflineUpdateButton(button: HTMLButtonElement | null | undefined, allowed: () => boolean = () => true): void {
    if (!button || presses.has(button)) return;
    const press: PressState = {timer: null, triggered: false};
    presses.set(button, press);
    button.addEventListener('pointerdown', (event: PointerEvent) => {
        if (event.button !== 0 || event.isPrimary === false || button.disabled || !allowed()) return;
        cancelOfflineUpdatePress(button);
        press.triggered = false;
        button.classList.add('is-pressing');
        press.timer = setTimeout(() => {
            cancelOfflineUpdatePress(button);
            if (!button.isConnected || button.disabled || !allowed()) return;
            press.triggered = true;
            void showOfflineUpdateModal();
        }, 1500);
    });
    for (const event of ['pointerup', 'pointerleave', 'pointercancel', 'blur']) {
        button.addEventListener(event, () => cancelOfflineUpdatePress(button));
    }
    button.addEventListener('click', (event: MouseEvent) => {
        if (!press.triggered) return;
        event.preventDefault();
        event.stopImmediatePropagation();
        press.triggered = false;
    }, true);
    button.addEventListener('contextmenu', (event: MouseEvent) => {
        if (press.timer || press.triggered) event.preventDefault();
    });
}
