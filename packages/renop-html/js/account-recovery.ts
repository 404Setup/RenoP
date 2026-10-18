/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {showAlert} from './alert.js';
import {logout} from './auth.js';
import {loginReturnTo, navigateToLogin} from './login-route.js';
import {runButtonAction} from './components/button.js';
import {postProto} from './api.js';
import {AccountRecoveryRequest, AccountRecoveryResponse} from '@renop/proto';
import {t} from './i18n.js';
import {attachPasswordStrength, confirmWeakPasswordIfNeeded, getPasswordLengthError} from './password-strength.js';

interface PasswordStrengthController {
    update: Function;
    reset: Function;
    getLevel: Function;
    meter: HTMLElement;
}

interface AccountRecoveryPayload {
    identifier: string;
    codes: string[];
    new_password: string;
}

interface AccountRecoveryResult {
    status?: string;
    username?: string;
}

const form = document.getElementById('account-recovery-form') as HTMLFormElement | null;
const identifier = document.getElementById('recovery-identifier') as HTMLInputElement | null;
const codeInputs: HTMLInputElement[] = form ? Array.from(form.querySelectorAll<HTMLInputElement>('[name="recovery-code"]')) : [];
const password = document.getElementById('recovery-password') as HTMLInputElement | null;
const confirmation = document.getElementById('recovery-password-confirmation') as HTMLInputElement | null;
const error = document.getElementById('recovery-error') as HTMLElement | null;
let strength: PasswordStrengthController | undefined;

/** Refresh labels and focus on entry; clear secrets whenever the page is left. */
export function updateAccountRecoveryPage(active: boolean, entering: boolean = false): void {
    if (!form || !identifier || !password || !error) return;
    if (!active) {
        form.reset();
        strength?.reset();
        error.textContent = '';
        return;
    }
    const attached = attachPasswordStrength(password);
    strength = attached ? (attached as PasswordStrengthController) : undefined;
    codeInputs.forEach((input: HTMLInputElement, index: number) => {
        const label = input.labels?.[0];
        if (label) {
            label.textContent = t('login.recoveryCodePlaceholder', {index: index + 1});
        }
    });
    if (entering) identifier.focus({preventScroll: true});
}

window.addEventListener('pagehide', () => updateAccountRecoveryPage(false));

if (form && identifier && password && confirmation && error) {
    const submitBtn = form.querySelector<HTMLButtonElement>('[type="submit"]');
    form.addEventListener('submit', (event: SubmitEvent) => {
        event.preventDefault();
        if (!submitBtn) return;
        void runButtonAction(submitBtn, async (): Promise<void> => {
            if (!error || !password || !confirmation || !identifier) return;
            error.textContent = '';
            const passwordError = getPasswordLengthError(password.value);
            if (passwordError) {
                error.textContent = passwordError;
                password.focus();
                return;
            }
            if (password.value !== confirmation.value) {
                error.textContent = t('login.passwordsDoNotMatch');
                confirmation.focus();
                return;
            }
            const codes = codeInputs.map((input: HTMLInputElement) => input.value.trim());
            if (codes.some((code: string) => !code) || new Set(codes.map((code: string) => code.toUpperCase())).size !== 4) {
                error.textContent = t('login.fourDistinctCodesRequired');
                codeInputs[0]?.focus();
                return;
            }
            const request: AccountRecoveryPayload = {
                identifier: identifier.value.trim(),
                codes,
                new_password: password.value
            };
            const returnTo = loginReturnTo();
            if (!(await confirmWeakPasswordIfNeeded(request.new_password))) return;
            try {
                const {response, data: result} = await postProto<AccountRecoveryPayload, AccountRecoveryResult>(
                    '/api/auth/recovery/password',
                    AccountRecoveryRequest,
                    request,
                    AccountRecoveryResponse,
                    {cache: 'no-store'}
                );
                if (!response.ok || !result) {
                    error.textContent = response.status === 429 || response.status === 403
                        ? t('login.recoveryRateLimited')
                        : t(response.status === 400 || response.status === 401 ? 'login.recoveryInvalid' : 'login.recoveryFailed');
                    return;
                }
                await logout('silent');
                updateAccountRecoveryPage(false);
                navigateToLogin(returnTo, {replace: true});
                const usernameInput = document.getElementById('username') as HTMLInputElement | null;
                if (usernameInput) {
                    usernameInput.value = String(result.username || request.identifier);
                }
                const passwordInput = document.getElementById('password') as HTMLInputElement | null;
                passwordInput?.focus();
                showAlert(t('login.recoverySuccess'), 'success');
            } catch (requestError: unknown) {
                console.error('Account recovery failed', requestError);
                error.textContent = t('login.recoveryFailed');
            }
        });
    });
}
