/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el, retriggerClass} from '@renop/ui/dom';
import {RenopDialog} from './components/dialog.js';
import {translateError} from './i18n.js';

export const MIN_PASSWORD_LENGTH = 6;
export const MAX_PASSWORD_LENGTH = 72;

export interface PasswordStrengthResult {
    level: number;
    label: string;
    hint: string;
}

export interface PasswordStrengthController {
    update: () => void;
    reset: () => void;
    getLevel: () => number;
    meter: HTMLElement;
}

type StrengthInput = HTMLInputElement & { _passwordStrengthController?: PasswordStrengthController };

/**
 * Validate password length is within [6, 72].
 * @param password - Password to validate.
 * @returns Error message, or null when valid.
 */
export function getPasswordLengthError(password: string): string | null {
    const t = window.i18n?.t || ((k: string) => k);
    if (!password) {
        return t('strength.enterPassword');
    }
    if (password.length < MIN_PASSWORD_LENGTH) {
        return t('strength.minCharError', {min: MIN_PASSWORD_LENGTH});
    }
    if (password.length > MAX_PASSWORD_LENGTH) {
        return t('strength.maxCharError', {max: MAX_PASSWORD_LENGTH});
    }
    return null;
}

/**
 * Evaluate password strength on a 0–4 scale (0 = empty).
 * All scoring is client-side only.
 * @param password - Password to evaluate.
 * @returns Strength level (0–4), label, and hint.
 */
export function evaluatePasswordStrength(password: string): PasswordStrengthResult {
    if (!password) {
        return {level: 0, label: '', hint: ''};
    }

    const len = password.length;
    let score = 0;

    if (len >= 6) score += 1;
    if (len >= 8) score += 1;
    if (len >= 12) score += 1;
    if (len >= 16) score += 1;

    if (/[a-z]/.test(password)) score += 1;
    if (/[A-Z]/.test(password)) score += 1;
    if (/[0-9]/.test(password)) score += 1;
    if (/[^A-Za-z0-9]/.test(password)) score += 1;

    if (/^(.)\1+$/.test(password)) {
        score = Math.min(score, 1);
    }
    if (/^(0123|1234|2345|3456|4567|5678|6789|7890|abcd|qwer|asdf|password|admin|letmein)/i.test(password)) {
        score = Math.max(0, score - 2);
    }
    if (/^[a-zA-Z]+$/.test(password) && len < 12) {
        score = Math.max(0, score - 1);
    }
    if (/^[0-9]+$/.test(password)) {
        score = Math.min(score, 2);
    }

    let level: number;
    if (score <= 2) level = 1;
    else if (score <= 4) level = 2;
    else if (score <= 6) level = 3;
    else level = 4;

    if (len < MIN_PASSWORD_LENGTH) level = 1;
    else if (len < 8 && level > 2) level = 2;

    const t = window.i18n?.t || ((k: string) => k);
    const label = t(`strength.level${level}`);
    let hint = t(`strength.hint${level}`);
    if (len > 0 && len < MIN_PASSWORD_LENGTH) {
        hint = t('strength.minChars', {min: MIN_PASSWORD_LENGTH});
    } else if (len > MAX_PASSWORD_LENGTH) {
        hint = t('strength.maxChars', {max: MAX_PASSWORD_LENGTH});
    }

    return {
        level,
        label,
        hint
    };
}

/**
 * If password strength is below 2, show three sequential warning dialogs.
 * Returns true when the user may proceed (strong enough, or confirmed all warnings).
 * Returns false if the user cancels any warning.
 * @param password - Password to check.
 * @returns Whether the user may proceed.
 */
export function confirmWeakPasswordIfNeeded(password: string): Promise<boolean> {
    const {level} = evaluatePasswordStrength(password);
    if (level >= 2) return Promise.resolve(true);

    const t = window.i18n?.t || ((k: string) => k);
    const warnings = [
        {title: t('strength.warnTitle1'), message: t('strength.warnMsg1')},
        {title: t('strength.warnTitle2'), message: t('strength.warnMsg2')},
        {title: t('strength.warnTitle3'), message: t('strength.warnMsg3')}
    ];

    return new Promise<boolean>((resolve) => {
        let step = 0;
        const msgSpan = el('p', {class: 'modal-message'}, translateError(warnings[0].message));

        void RenopDialog.show<boolean>({
            id: 'renop-weak-password-dialog',
            size: 'sm',
            title: warnings[0].title,
            body: msgSpan,
            footer: [
                {
                    text: t('confirm.cancelBtn') || 'Cancel',
                    className: 'action-btn',
                    onClick: (_e: Event, d: RenopDialog<boolean>) => d.close(false)
                },
                {
                    text: t('strength.understandBtn') || 'I Understand',
                    className: 'action-btn primary-btn btn-danger',
                    onClick: (_e: Event, d: RenopDialog<boolean>) => {
                        step++;
                        if (step < warnings.length) {
                            const next = warnings[step];
                            msgSpan.textContent = translateError(next.message);
                            const titleEl = d.querySelector('.modal-title');
                            if (titleEl) {
                                titleEl.textContent = next.title;
                            }
                        } else {
                            d.close(true);
                        }
                    }
                }
            ],
            onClose: (result) => {
                resolve(Boolean(result));
            }
        });
    });
}

/**
 * Insert a live password-strength meter after the given input element.
 * Returns a small controller with update/reset helpers.
 * @param input - Password input to attach the meter to.
 * @returns Controller for the meter, or null if input is missing.
 */
export function attachPasswordStrength(input: HTMLInputElement | null): PasswordStrengthController | null {
    const target = input as StrengthInput | null;
    if (!target || target.dataset.strengthAttached === 'true') {
        return target?._passwordStrengthController || null;
    }

    target.maxLength = MAX_PASSWORD_LENGTH;

    const segments = el('div', {class: 'password-strength-segments', 'aria-hidden': 'true'},
        ...Array.from({length: 4}, (_, i) =>
            el('span', {class: 'password-strength-seg', style: `--seg-i: ${i}`})
        )
    );

    const label = el('span', {class: 'password-strength-label'});
    const hint = el('span', {class: 'password-strength-hint'});
    const meta = el('div', {class: 'password-strength-meta'}, label, hint);

    const meter = el('div', {
        class: 'password-strength',
        'data-level': '0',
        hidden: true,
        'aria-live': 'polite'
    }, segments, meta);

    target.insertAdjacentElement('afterend', meter);

    let prevLevel = 0;
    let hideTimer: number | null = null;
    let isLeaving = false;
    const EXIT_MS = 280;
    const prefersReducedMotion = (): boolean =>
        typeof window !== 'undefined' &&
        !!window.matchMedia &&
        window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    const clearHideTimer = (): void => {
        if (hideTimer !== null) {
            clearTimeout(hideTimer);
            hideTimer = null;
        }
    };

    const finishHide = (): void => {
        clearHideTimer();
        meter.hidden = true;
        meter.setAttribute('data-level', '0');
        meter.classList.remove(
            'password-strength--leaving',
            'password-strength--animate',
            'password-strength--level-change'
        );
        isLeaving = false;
        label.textContent = '';
        hint.textContent = '';
    };

    const showMeter = (): void => {
        clearHideTimer();
        const wasHidden = meter.hidden;
        const wasLeaving = isLeaving;
        isLeaving = false;
        meter.classList.remove('password-strength--leaving');
        meter.hidden = false;

        if (wasHidden || wasLeaving) {
            retriggerClass(meter, 'password-strength--animate');
        }
    };

    const hideMeter = (animated = true): void => {
        if (meter.hidden && !isLeaving) return;

        if (!animated || prefersReducedMotion()) {
            finishHide();
            return;
        }

        if (isLeaving) return;

        isLeaving = true;
        meter.classList.remove('password-strength--animate', 'password-strength--level-change');
        meter.classList.add('password-strength--leaving');
        clearHideTimer();
        hideTimer = window.setTimeout(finishHide, EXIT_MS);
    };

    const update = (): void => {
        const result = evaluatePasswordStrength(target.value);

        if (result.level > 0) {
            meter.setAttribute('data-level', String(result.level));
            label.textContent = result.label;
            hint.textContent = result.hint;
            showMeter();

            if (result.level !== prevLevel) {
                retriggerClass(meter, 'password-strength--level-change');
            }
        } else {
            hideMeter(true);
        }

        prevLevel = result.level;
    };

    const reset = (): void => {
        prevLevel = 0;
        hideMeter(true);
    };

    target.addEventListener('input', update);
    target.addEventListener('change', update);
    target.dataset.strengthAttached = 'true';

    const controller: PasswordStrengthController = {
        update,
        reset,
        getLevel: () => evaluatePasswordStrength(target.value).level,
        meter
    };
    target._passwordStrengthController = controller;
    return controller;
}

if (typeof window !== 'undefined') {
    window.addEventListener('languageChanged', () => {
        document.querySelectorAll('[data-strength-attached="true"]').forEach(el => {
            const input = el as StrengthInput;
            if (input._passwordStrengthController) {
                input._passwordStrengthController.update();
            }
        });
    });
}
