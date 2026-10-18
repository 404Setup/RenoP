/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {decodeProtoResponse, fetchProto, postProto, putProto, sendProto} from './api.js';
import {
    AccountSecurityResponse,
    AccountSecurityResponseData,
    GenerateRecoveryCodesResponse,
    GenerateRecoveryCodesResponseData,
    MailReceipt,
    MailReceiptData,
    TOTPConfirmRequest,
    TOTPConfirmRequestData,
    TOTPSetupResponse,
    TOTPSetupResponseData,
    UpdateMFASettingsRequest,
    UpdateMFASettingsRequestData,
    UpdatePasswordLoginRequest,
    UpdatePasswordLoginRequestData,
    UpdatePrivateEmailRequest,
    UpdatePrivateEmailRequestData
} from '@renop/proto';
import {showAlert, showConfirm} from './alert.js';
import {RenopDialog, runButtonAction} from './components.js';
import {responseErrorMessage} from './response-errors.js';
import {navigateToLogin} from './login-route.js';
import {verifyProfileEmail} from './profile-email-verification.js';
import {renderAccountEmailAliases} from './account-emails.js';
import {writeClipboardText} from './clipboard.js';
import {t} from './i18n.js';
import {formatTimestamp} from './time.js';
import {byId, el, on, setText} from '@renop/ui/dom';

let accountSecuritySequence: number = 0;
let currentSecurity: AccountSecurityResponseData | null = null;
let securityHoldTimer: ReturnType<typeof setTimeout> | undefined;

/** Whether the server currently protects this account's existing security credentials. */
export function securityChangesLocked(): boolean {
    return Number(currentSecurity?.security_hold_until) > Date.now();
}

/** Apply the hold to credential mutations while keeping existing credentials visible. */
function applySecurityHold(): void {
    const locked = securityChangesLocked();
    const controls = document.querySelectorAll<HTMLButtonElement | HTMLInputElement>(
        '#btn-profile-recovery-codes, #profile-mfa-totp, #btn-add-fido-device, [data-security-mutation]'
    );
    for (const control of controls) {
        const restricted = locked && (control.id !== 'btn-profile-recovery-codes' || Number(currentSecurity?.recovery_code_count) > 0);
        control.disabled = restricted;
        control.title = restricted ? t('profile.securityHold') : '';
    }
}

/**
 * Render the current private account-security state.
 * @param security - Private security response.
 */
function renderAccountSecurity(security: AccountSecurityResponseData): void {
    currentSecurity = security;
    if (securityHoldTimer) clearTimeout(securityHoldTimer);
    const locked = securityChangesLocked();
    applySecurityHold();
    const hold = document.getElementById('profile-security-hold');
    if (hold) {
        hold.hidden = !locked;
        hold.textContent = locked ? t('profile.securityHoldUntil', {date: formatTimestamp(Number(security.security_hold_until))}) : '';
    }
    const previous = document.getElementById('profile-previous-primary-emails');
    if (previous) {
        previous.replaceChildren(...(security.previous_primary_emails || []).map(entry =>
            el('p', {class: 'profile-security-hint'}, t('profile.previousPrimaryRecovery', {
                email: entry.email || '',
                date: formatTimestamp(Number(entry.expires_at))
            }))));
    }
    if (locked) {
        securityHoldTimer = setTimeout(() => void refreshAccountSecurity(), Math.min(Number(security.security_hold_until) - Date.now() + 1, 2147483647));
    }
    const passkeyMFA = document.getElementById('profile-mfa-passkey') as HTMLInputElement | null;
    if (passkeyMFA) {
        passkeyMFA.checked = security.passkey_second_factor === true;
        passkeyMFA.disabled = locked || !passkeyMFA.checked && (!(Number(security.fido_device_count) > 0) ||
            !(security.github_linked || Number(security.oauth_identity_count) > 0 || (security.password_configured && security.password_login_enabled)));
    }
    setText(byId('profile-mfa-totp-status'), t(security.totp_enabled ? 'mfa.enabled' : 'mfa.disabled'));
    setText(byId('profile-mfa-totp'), t(security.totp_enabled ? 'mfa.remove' : 'mfa.setup'));
    const section = byId('profile-account-security-section');
    const emailInput = byId('profile-private-email') as HTMLInputElement | null;
    const toggle = byId('profile-password-login-toggle') as HTMLInputElement | null;
    const passwordHint = byId('profile-password-login-hint');
    const recoveryStatus = byId('profile-recovery-code-status');
    const recoveryButton = byId('btn-profile-recovery-codes');
    if (!section || !emailInput || !toggle || !passwordHint || !recoveryStatus || !recoveryButton) return;
    section.hidden = false;
    emailInput.value = security.email || '';
    renderAccountEmailAliases(security, renderAccountSecurity, showMFASettingsError);
    setText(byId('profile-private-email-hint'), t(security.email_verification_required
        ? 'profile.privateEmailVerificationHint' : 'profile.privateEmailHint'));
    toggle.checked = security.password_login_enabled === true;
    toggle.disabled = toggle.checked
        ? security.can_disable_password_login !== true
        : security.password_configured !== true;
    if (!security.password_configured) {
        passwordHint.textContent = t('profile.passwordLoginNotConfigured');
    } else if (toggle.checked && !security.can_disable_password_login) {
        passwordHint.textContent = t(security.passkey_second_factor ? 'mfa.primaryMethodHint' : 'profile.passwordLoginNeedsAlternative');
    } else if (toggle.checked) {
        passwordHint.textContent = t('profile.passwordLoginEnabled');
    } else {
        passwordHint.textContent = t('profile.passwordLoginDisabled');
    }
    const remaining = Number(security.recovery_codes_remaining) || 0;
    const total = Number(security.recovery_code_count) || 0;
    if (total > 0) {
        recoveryStatus.textContent = t('profile.recoveryCodesStatus', {
            remaining,
            date: formatTimestamp(Number(security.recovery_generated_at), {fallback: t('common.unknown')}),
        });
        recoveryButton.textContent = t('profile.regenerateRecoveryCodes');
    } else {
        recoveryStatus.textContent = t('profile.recoveryCodesNone');
        recoveryButton.textContent = t('profile.generateRecoveryCodes');
    }
    window.dispatchEvent(new CustomEvent('accountSecurityUpdated', {detail: {...security}}));
}

/**
 * Display newly generated recovery codes exactly once.
 * @param codes - Plaintext recovery codes returned once by the server.
 */
function showRecoveryCodes(codes: string[]): void {
    const codeList = el('div', {class: 'profile-recovery-code-list'});
    codes.forEach((code: string, index: number) => {
        codeList.appendChild(el('code', {class: 'profile-recovery-code'},
            el('span', {class: 'profile-recovery-code-index'}, String(index + 1)),
            el('span', {}, code)
        ));
    });
    const body = el('div', {class: 'profile-recovery-dialog'},
        el('div', {class: 'profile-recovery-warning'}, t('profile.recoveryCodesOneTimeWarning')),
        codeList
    );
    void RenopDialog.show({
        id: 'profile-recovery-codes-dialog',
        maxWidth: '720px',
        icon: 'fileKey',
        title: t('profile.recoveryCodesTitle'),
        subtitle: t('profile.recoveryCodesDialogDesc'),
        body,
        footer: [
            {
                text: t('profile.copyAllRecoveryCodes'),
                className: 'action-btn',
                onClick: async (): Promise<void> => {
                    try {
                        await writeClipboardText(codes.join('\n'));
                        showAlert(t('prompt.copied'), 'success');
                    } catch (error: unknown) {
                        console.error('Failed to copy recovery codes', error);
                        showAlert(t('profile.recoveryCodesCopyFailed'), 'error');
                    }
                }
            },
            {
                text: t('common.close'),
                className: 'action-btn primary-btn',
                onClick: (_event: Event, dialog: {
                    close: (result?: string | boolean | null) => void
                }) => dialog.close(true)
            }
        ]
    });
}

/**
 * Reload private account-security state for the profile edit page.
 */
export async function refreshAccountSecurity(): Promise<void> {
    const sequence = ++accountSecuritySequence;
    const section = byId('profile-account-security-section');
    if (!section) return;
    section.hidden = false;
    try {
        const {
            response,
            data: security
        } = await fetchProto<AccountSecurityResponseData>('/api/auth/profile/security', AccountSecurityResponse);
        if (!response.ok || !security) throw new Error('Account security request failed');
        if (sequence !== accountSecuritySequence) return;
        renderAccountSecurity(security);
    } catch (error: unknown) {
        if (sequence !== accountSecuritySequence) return;
        console.error('Failed to load account security', error);
    }
}

window.addEventListener('languageChanged', () => {
    if (currentSecurity) renderAccountSecurity(currentSecurity);
});

/** Explain security failures and offer a fresh sign-in when the session is too old. */
async function showMFASettingsError(response: Response): Promise<void> {
    const message = await responseErrorMessage(response, 'mfa.unavailable');
    if (response.headers.get('X-Renop-Error-Code') === 'MFA_REAUTH_REQUIRED') {
        if (await showConfirm(message)) navigateToLogin(window.location.pathname, {reauth: true});
    } else showAlert(message, 'error');
}

/** Save a confirmed second-factor preference and refresh dependent login controls. */
async function saveMFASettings(body: UpdateMFASettingsRequestData): Promise<void> {
    const {response, data: security} = await putProto<UpdateMFASettingsRequestData, AccountSecurityResponseData>(
        '/api/auth/profile/mfa',
        UpdateMFASettingsRequest,
        body,
        AccountSecurityResponse
    );
    if (!response.ok || !security) {
        await showMFASettingsError(response);
        return;
    }
    renderAccountSecurity(security);
    showAlert(t('mfa.saved'), 'success');
}

on(byId('profile-mfa-passkey'), 'change', async (event: Event) => {
    const toggle = event.currentTarget as HTMLInputElement;
    toggle.disabled = true;
    try {
        await saveMFASettings({passkey_second_factor: toggle.checked});
    } catch {
        showAlert(t('mfa.unavailable'), 'error');
    } finally {
        if (currentSecurity) renderAccountSecurity(currentSecurity);
    }
});

/** Show the setup key once, with a local QR image and a code confirmation form. */
async function showTOTPSetup(setup: TOTPSetupResponseData): Promise<void> {
    const code = el('input', {
        id: 'totp-setup-code', type: 'text', inputmode: 'numeric',
        autocomplete: 'one-time-code', pattern: '[0-9]{6}', minlength: '6', maxlength: '6', required: true
    }) as HTMLInputElement;
    const secret = el('code', {class: 'mfa-setup-secret'}, setup.secret || '');
    const qrUrl = (setup as TOTPSetupResponseData & { qr?: string }).qr || setup.qr_data_url || '';
    const image = el('img', {src: qrUrl, alt: t('mfa.qrAlt'), width: '320', height: '320'}) as HTMLImageElement;
    const errorBox = el('p', {class: 'account-form-error', role: 'alert', hidden: true});
    const form = el('form', {class: 'account-verification'}, image,
        el('p', {}, t('mfa.manualHint')), secret,
        el('div', {class: 'account-field'}, el('label', {for: 'totp-setup-code'}, t('mfa.code')), code), errorBox) as HTMLFormElement;
    form.addEventListener('submit', (event: SubmitEvent) => {
        event.preventDefault();
        const submitBtn = document.getElementById('totp-setup-verify');
        if (!submitBtn) return;
        void runButtonAction(submitBtn, async (): Promise<void> => {
            errorBox.hidden = true;
            try {
                const {response, data: security} = await postProto<TOTPConfirmRequestData, AccountSecurityResponseData>(
                    '/api/auth/profile/mfa/totp/confirm',
                    TOTPConfirmRequest,
                    {id: setup.id, code: code.value},
                    AccountSecurityResponse
                );
                code.value = '';
                if (!response.ok || !security) {
                    errorBox.textContent = await responseErrorMessage(response, 'mfa.invalid');
                    errorBox.hidden = false;
                    return;
                }
                renderAccountSecurity(security);
                (document.getElementById('totp-setup-dialog') as RenopDialog | null)?.close(true);
                showAlert(t('mfa.saved'), 'success');
            } catch {
                errorBox.textContent = t('mfa.unavailable');
                errorBox.hidden = false;
            }
        });
    });
    await RenopDialog.show({
        id: 'totp-setup-dialog', title: t('mfa.authenticator'), subtitle: t('mfa.setupHint'),
        icon: 'fileKey', maxWidth: '520px', body: form,
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: {
                    close: (result?: string | boolean | null) => void
                }) => dialog.close(false)
            },
            {
                id: 'totp-setup-verify',
                text: t('mfa.verify'),
                className: 'action-btn primary-btn',
                onClick: () => form.requestSubmit()
            },
        ],
        onClose: () => {
            code.value = '';
            secret.textContent = '';
            image.removeAttribute('src');
            setup.secret = setup.uri = setup.qr_data_url = '';
            (setup as TOTPSetupResponseData & { qr?: string }).qr = '';
        },
    });
}

on(byId('profile-mfa-totp'), 'click', (event: Event) => void runButtonAction(event.currentTarget as HTMLElement, async (): Promise<void> => {
    try {
        if (currentSecurity?.totp_enabled) {
            if (await showConfirm(t('mfa.removeConfirm'))) await saveMFASettings({totp_enabled: false});
            return;
        }
        const {response, data: setup} = await postProto<Record<string, never>, TOTPSetupResponseData>(
            '/api/auth/profile/mfa/totp/begin',
            null,
            {},
            TOTPSetupResponse
        );
        if (!response.ok || !setup) {
            await showMFASettingsError(response);
            return;
        }
        await showTOTPSetup(setup);
    } catch {
        showAlert(t('mfa.unavailable'), 'error');
    }
}).finally(applySecurityHold));

on(byId('profile-private-email-form'), 'submit', async (event: Event) => {
    event.preventDefault();
    const form = event.currentTarget as HTMLFormElement;
    const input = byId('profile-private-email') as HTMLInputElement | null;
    const button = form.querySelector<HTMLButtonElement>('button[type="submit"]');
    if (!input || !button) return;
    const email = input.value.trim();
    if (!email || !input.checkValidity()) {
        showAlert(t('profile.privateEmailInvalid'), 'error');
        input.focus();
        input.reportValidity();
        return;
    }
    button.disabled = true;
    const route = window.location.pathname;
    try {
        const {response} = await sendProto<UpdatePrivateEmailRequestData, any>(
            '/api/auth/profile/email',
            'PUT',
            UpdatePrivateEmailRequest,
            {email, alias: false},
            null
        );
        if (window.location.pathname !== route) return;
        if (!response.ok) {
            showAlert(await responseErrorMessage(response, 'profile.privateEmailSaveFailed'), 'error');
            return;
        }
        const result: AccountSecurityResponseData | MailReceiptData = response.status === 202
            ? await decodeProtoResponse<MailReceiptData>(response, MailReceipt)
            : await decodeProtoResponse<AccountSecurityResponseData>(response, AccountSecurityResponse);
        const security = response.status === 202 ? await verifyProfileEmail(email, result as MailReceiptData) as AccountSecurityResponseData | null : (result as AccountSecurityResponseData);
        if (!security || window.location.pathname !== route) return;
        renderAccountSecurity(security);
        showAlert(t('profile.privateEmailSaved'), 'success');
    } catch (error: unknown) {
        console.error('Failed to save private email', error);
        showAlert(t('profile.privateEmailSaveFailed'), 'error');
    } finally {
        button.disabled = false;
    }
});

on(byId('profile-password-login-toggle'), 'change', async (event: Event) => {
    const toggle = event.currentTarget as HTMLInputElement;
    const previous = !toggle.checked;
    toggle.disabled = true;
    try {
        const {response, data: security} = await putProto<UpdatePasswordLoginRequestData, AccountSecurityResponseData>(
            '/api/auth/profile/password-login',
            UpdatePasswordLoginRequest,
            {enabled: toggle.checked},
            AccountSecurityResponse
        );
        if (!response.ok || !security) {
            toggle.checked = previous;
            const code = response.headers.get('X-Renop-Error-Code');
            showAlert(t(code === 'ACCOUNT_PASSWORD_NOT_CONFIGURED'
                ? 'profile.passwordLoginNotConfigured'
                : 'profile.passwordLoginNeedsAlternative'), 'error');
            return;
        }
        renderAccountSecurity(security);
        showAlert(t(toggle.checked
            ? 'profile.passwordLoginEnabledNotice'
            : 'profile.passwordLoginDisabledNotice'), 'success');
    } catch (error: unknown) {
        toggle.checked = previous;
        console.error('Failed to update password login', error);
        showAlert(t('profile.passwordLoginUpdateFailed'), 'error');
    } finally {
        if (currentSecurity) renderAccountSecurity(currentSecurity);
    }
});

on(byId('btn-profile-recovery-codes'), 'click', async (event: Event) => {
    const button = event.currentTarget as HTMLButtonElement;
    if ((Number(currentSecurity?.recovery_code_count) || 0) > 0 &&
        !(await showConfirm(t('profile.recoveryCodesRegenerateConfirm')))) {
        return;
    }
    button.disabled = true;
    try {
        const {response, data: result} = await postProto<Record<string, never>, GenerateRecoveryCodesResponseData>(
            '/api/auth/profile/recovery-codes',
            null,
            null,
            GenerateRecoveryCodesResponse
        );
        if (!response.ok || !result) {
            await showMFASettingsError(response);
            return;
        }
        if (!Array.isArray(result.codes) || result.codes.length !== 12) {
            throw new Error('Recovery-code response is incomplete');
        }
        renderAccountSecurity(result.security || currentSecurity || {});
        showRecoveryCodes(result.codes);
    } catch (error: unknown) {
        console.error('Failed to generate recovery codes', error);
        showAlert(t('profile.recoveryCodesGenerateFailed'), 'error');
    } finally {
        button.disabled = securityChangesLocked() && Number(currentSecurity?.recovery_code_count) > 0;
    }
});

window.addEventListener('authChanged', () => {
    accountSecuritySequence++;
    currentSecurity = null;
    if (securityHoldTimer) clearTimeout(securityHoldTimer);
});
