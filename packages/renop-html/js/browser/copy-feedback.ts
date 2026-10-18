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
import {createIcon} from '../components/icon.ts';
import {writeClipboardText} from '../clipboard.ts';

interface CopyFeedbackState {
    originalChildren: Node[];
    originalTitle: string;
    timer: ReturnType<typeof setTimeout>;
    toast: HTMLElement;
}

export interface CopyWithFeedbackOptions {
    copiedLabel: string;
    duration?: number;
    preserveContent?: boolean;
}

const activeCopyFeedback = new WeakMap<HTMLButtonElement, CopyFeedbackState>();

/**
 * Copy text and apply the shared repository copy-button success feedback.
 * @param button - Copy button receiving the temporary state.
 * @param text - Non-empty clipboard value.
 * @param options - Feedback options.
 */
export async function copyWithFeedback(
    button: HTMLButtonElement | null | undefined,
    text: string,
    {copiedLabel, duration = 2000, preserveContent = false}: CopyWithFeedbackOptions
): Promise<void> {
    if (!(button instanceof HTMLButtonElement) || !text) return;
    await writeClipboardText(text);
    const current = activeCopyFeedback.get(button);
    if (current) clearTimeout(current.timer);
    const originalTitle = current?.originalTitle ?? button.title;
    const originalChildren = current?.originalChildren ?? Array.from(button.childNodes);
    current?.toast?.remove();
    button.classList.add('copied');
    button.title = copiedLabel;
    const toast = el('span', {class: 'copy-toast'}, copiedLabel) as HTMLElement;
    if (preserveContent) button.appendChild(toast);
    else button.replaceChildren(createIcon('check', {class: 'icon-svg'}), toast);
    const timer = setTimeout(() => {
        activeCopyFeedback.delete(button);
        if (!button.isConnected) return;
        button.classList.remove('copied');
        button.title = originalTitle;
        if (preserveContent) toast.remove();
        else button.replaceChildren(...originalChildren);
    }, duration);
    activeCopyFeedback.set(button, {originalChildren, originalTitle, timer, toast});
}
