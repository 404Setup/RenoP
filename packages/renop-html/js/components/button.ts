/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createButton as createButtonBase, runButtonAction} from '@renop/ui/button';
import {createIcon} from './icon.js';
import {showAlert} from '../alert.js';
import {caughtErrorMessage} from '../response-errors.js';
import {t} from '../i18n.js';

export {runButtonAction};

export interface UIFeedbackOptions {
    errorKey?: string;
    successKey?: string;
}

export interface ButtonProps {
    class?: string;
    type?: 'button' | 'submit' | 'reset';
    icon?: string;
    onClick?: (e: MouseEvent) => void;
    [key: string]: unknown;
}

export interface ActionButtonProps extends ButtonProps, UIFeedbackOptions {
}

/**
 * Create a styled button element with optional icon and click handler.
 */
export function createButton(text: string, props: ButtonProps = {}): HTMLButtonElement {
    return createButtonBase(text, {createIcon, ...props}) as HTMLButtonElement;
}

/**
 * Run one UI action with duplicate-click protection and localized feedback.
 * Return false from the callback when validation or cancellation should suppress success feedback.
 */
export function runUIAction<T = boolean>(
    button: HTMLButtonElement,
    action: (btn: HTMLButtonElement) => Promise<T | boolean | void> | T | boolean | void,
    {errorKey = 'common.error', successKey}: UIFeedbackOptions = {},
): Promise<T | boolean | void | undefined> {
    return runButtonAction(button, async () => {
        try {
            const result = await action(button);
            if (result !== false && successKey) showAlert(t(successKey), 'success');
            return result;
        } catch (error: unknown) {
            if (!(error instanceof Error && error.message === 'Unauthorized')) showAlert(caughtErrorMessage(error, errorKey), 'error');
            return false;
        }
    });
}

/** Create a button that owns its asynchronous state and localized feedback. */
export function createActionButton<T = boolean>(
    text: string,
    action: (btn: HTMLButtonElement) => Promise<T | boolean | void> | T | boolean | void,
    props: ActionButtonProps = {},
): HTMLButtonElement {
    const {errorKey = 'common.error', successKey, ...rest} = props;
    const button = createButton(text, rest);
    button.addEventListener('click', () => {
        void runUIAction(button, action, {errorKey, successKey});
    });
    return button;
}
