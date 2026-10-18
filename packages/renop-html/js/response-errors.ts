/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t, translateError, translateKnownError} from './i18n.js';

export {translateKnownError};

export const RESPONSE_ERROR_CODE_HEADER = 'X-Renop-Error-Code';

const MAX_ERROR_BODY_BYTES = 2048;

export type TranslationParams = Record<string, string | number | boolean>;

const commonErrorCodeKeys: Readonly<Record<string, string>> = Object.freeze({
    REQUEST_ORIGIN_DENIED: 'error.forbidden',
    traffic_card_unavailable: 'trafficCards.failed',
    captcha_required: 'captcha.complete',
    captcha_invalid: 'captcha.failed',
    captcha_unavailable: 'captcha.unavailable',
    captcha_changed: 'captcha.changed',
    captcha_cookies_required: 'captcha.cookiesRequired',
    captcha_settings_invalid: 'captcha.settingsInvalid',
    captcha_settings_save_failed: 'captcha.settingsSaveFailed',
    legal_consent_required: 'legal.consentRequired',
    legal_settings_invalid: 'legal.invalid',
    legal_settings_save_failed: 'legal.saveFailed',
    oauth_invalid: 'oauth.failed',
    oauth_unavailable: 'oauth.failed',
    oauth_last_login_method: 'oauth.onlyLogin',
    oauth_settings_invalid: 'oauth.settingsInvalid',
    oauth_settings_save_failed: 'oauth.failed',
    registration_disabled: 'registration.disabled',
    registration_ip_limited: 'registration.ipLimited',
    registration_cooldown: 'registration.cooldown',
    registration_pending: 'registration.pending',
    registration_invalid: 'registration.invalid',
    registration_unavailable: 'registration.unavailable',
    registration_username_conflict: 'registration.usernameConflict',
    registration_identity_linked: 'registration.identityLinked',
    registration_settings_invalid: 'registration.settingsInvalid',
    registration_settings_save_failed: 'registration.unavailable',
    MFA_REQUIRED: 'mfa.loginHint',
    MFA_PRIMARY_REQUIRED: 'mfa.primaryRequired',
    MFA_DEVICE_RATE_LIMITED: 'mfa.deviceRateLimited',
    MFA_INVALID: 'mfa.invalid',
    MFA_UNAVAILABLE: 'mfa.unavailable',
    MFA_REAUTH_REQUIRED: 'mfa.reauth',
    SECURITY_VERIFICATION_REQUIRED: 'mfa.verify',
    cache_settings_invalid: 'cache.invalid',
    cache_settings_save_failed: 'cache.saveFailed',
    cache_connection_failed: 'cache.testFailed',
    mail_settings_invalid: 'mail.invalid',
    mail_settings_save_failed: 'mail.requestFailed',
    mail_request_invalid: 'mail.invalid',
    mail_unavailable: 'mail.requestFailed',
    mail_status_unavailable: 'mail.requestFailed',
    mail_disabled: 'mail.disabled',
    mail_manual_rate_limited: 'mail.rateLimited',
    mail_queue_full: 'mail.queueFull',
    mail_no_account: 'mail.noAccount',
    mail_recipient_blocked: 'mail.recipientBlocked',
    ACCOUNT_BANNED: 'login.accountBanned',
    LOG_FILTER_INVALID: 'audit.invalidFilter',
    ACCOUNT_DELETED: 'login.accountDeleted',
    ACCOUNT_RETIREMENT_BLOCKED: 'profile.retireBlockedHint',
    ACCOUNT_RETIREMENT_CONFIRMATION: 'profile.retireConfirmationMismatch',
    ACCOUNT_BAN_INVALID: 'users.banInvalid',
    ACCOUNT_BAN_SELF: 'users.banSelf',
    ACCOUNT_BAN_LAST_ADMIN: 'users.banLastAdmin',
    ACCOUNT_BAN_REDUNDANT: 'users.banRedundant',
    ACCOUNT_ROLE_INVALID: 'users.roleInvalid',
    ACCOUNT_ROLE_SELF: 'users.roleSelf',
    ACCOUNT_ROLE_LAST_ADMIN: 'users.roleLastAdmin',
    ACCOUNT_ROLE_REDUNDANT: 'users.roleRedundant',
    account_role_not_authorized: 'users.roleNotAuthorized',
    ACCOUNT_PROFILES_REQUIRED: 'profile.fetchFailed',
    ACCOUNT_PROFILE_NAME_COLLISION: 'profile.saveNameCollision',
    ACCOUNT_PROFILE_EMAIL_COLLISION: 'profile.saveEmailCollision',
    ACCOUNT_PROFILE_PENDING_COLLISION: 'profile.savePendingCollision',
    ACCOUNT_PROFILE_COOLDOWN: 'profile.saveCooldown',
    ACCOUNT_PROFILE_NAME_DISPOSABLE: 'profile.saveNameDisposable',
    ACCOUNT_PROFILE_NAME_FORMAT: 'profile.saveNameFormat',
    ACCOUNT_PROFILE_UPDATE_FAILED: 'profile.saveGenericFailed',
    ACCOUNT_PROFILE_LOCALES_REQUIRED: 'profile.localesRequired',
    ACCOUNT_PROFILE_LOCALE_UNSUPPORTED: 'profile.localeUnsupported',
    ACCOUNT_PROFILE_PRIVACY_FAILED: 'profile.savePrivacyFailed',
    EMAIL_VERIFICATION_EXPIRED: 'profile.emailVerificationExpired',
    EMAIL_VERIFICATION_INVALID: 'profile.emailVerificationInvalid',
    EMAIL_VERIFICATION_COOLDOWN: 'profile.emailVerificationCooldown',
    EMAIL_VERIFICATION_TAKEN: 'profile.saveEmailCollision',
    PASSWORD_CHANGE_INVALID: 'profile.passwordChangeInvalid',
    PASSWORD_CHANGE_FAILED: 'profile.passwordChangeFailed',
    SUPER_TEAM_MEMBERSHIP_REQUIRED: 'teams.superTeamMembershipRequired',
    super_team_invalid: 'teams.saveInvalid',
    super_team_unavailable: 'teams.saveGenericFailed',
    super_team_name_conflict: 'teams.saveNameConflict',
    super_team_resource_conflict: 'teams.resourceConflict',
    super_team_quota_exceeded: 'teams.resourceQuotaExceeded',
    super_team_last_owner: 'teams.membershipLastOwner',
    super_team_membership_limit: 'teams.membershipLimitReached',
    package_team_invalid: 'teams.packageTeamInvalid',
    package_team_unavailable: 'teams.packageTeamGenericFailed',
    package_team_name_conflict: 'teams.packageTeamNameConflict',
    package_team_resource_conflict: 'teams.packageTeamResourceConflict',
    package_team_resource_limit: 'teams.packageTeamResourceLimit',
    package_team_last_owner: 'teams.packageTeamLastOwner',
    package_team_membership_limit: 'teams.packageTeamMembershipLimit',
    package_team_external_reference: 'teams.packageTeamExternalReference',
    git_repo_invalid: 'repos.saveGitInvalid',
    git_repo_unavailable: 'repos.saveGitGenericFailed',
    git_repo_name_conflict: 'repos.saveGitNameConflict',
    git_mirror_credentials_invalid: 'repos.gitMirrorCredentialsInvalid',
    git_mirror_sync_failed: 'repos.gitMirrorSyncFailed',
    git_mirror_url_invalid: 'repos.gitMirrorUrlInvalid',
    git_mirror_sync_active: 'repos.gitMirrorSyncActive',
    git_quota_request_cooldown: 'repos.gitQuotaCooldownError',
    git_quota_request_pending: 'repos.gitQuotaPendingError',
    git_quota_not_authorized: 'repos.gitQuotaNotAuthorized',
    git_target_required: 'repos.gitTargetRequired',
});

const statusErrorKeys: Readonly<Record<number, string>> = Object.freeze({
    401: 'error.unauthorized',
    403: 'error.forbidden',
    404: 'error.notFound',
    409: 'error.conflict',
    413: 'error.requestEntityTooLarge',
    429: 'error.tooManyRequests',
    503: 'error.serviceUnavailable',
    507: 'error.insufficientStorage',
});

/**
 * Read at most the configured number of bytes from an error response.
 */
async function readBoundedErrorText(response: Response | null | undefined): Promise<string> {
    if (!response || response.bodyUsed) return '';
    if (!response.body?.getReader) return '';

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let output = '';
    let consumed = 0;
    let complete = false;
    try {
        while (consumed < MAX_ERROR_BODY_BYTES) {
            const {done, value} = await reader.read();
            if (done) {
                complete = true;
                break;
            }
            if (value) {
                const remaining = MAX_ERROR_BODY_BYTES - consumed;
                const chunk = value.byteLength > remaining ? value.subarray(0, remaining) : value;
                consumed += chunk.byteLength;
                output += decoder.decode(chunk, {stream: true});
                if (chunk.byteLength !== value.byteLength) break;
            }
        }
        output += decoder.decode();
        if (!complete) {
            try {
                await reader.cancel();
            } catch (error) {
                console.debug('Unable to cancel the bounded error response reader', error);
            }
        }
        return output;
    } finally {
        reader.releaseLock();
    }
}

/**
 * Resolve an HTTP failure without exposing unregistered backend text.
 */
export async function responseErrorMessage(
    response: Response | null | undefined,
    fallbackKey: string,
    params: TranslationParams = {},
    errorCodeKeys: Record<string, string> = {},
): Promise<string> {
    const code = response?.headers?.get?.(RESPONSE_ERROR_CODE_HEADER) || '';
    if (code === 'MFA_DEVICE_RATE_LIMITED') {
        const time = response?.headers?.get?.('X-Renop-Rate-Limit-Time') || (params.time != null ? String(params.time) : '');
        return t('mfa.deviceRateLimited', {time});
    }
    const codeKey = errorCodeKeys[code] || commonErrorCodeKeys[code];
    if (codeKey) return t(codeKey, params);

    const bodyText = await readBoundedErrorText(response);
    const translatedBody = translateError(bodyText);
    if (translatedBody && translatedBody !== bodyText) return translatedBody;

    const trimmedBody = bodyText.trim();
    if (trimmedBody && !trimmedBody.startsWith('<') && !trimmedBody.startsWith('<!DOCTYPE') && !trimmedBody.startsWith('<html')) {
        return trimmedBody;
    }

    const statusKey = statusErrorKeys[Number(response?.status) || 0];
    return t(statusKey || fallbackKey, params);
}

/** Error whose message has already been resolved through the active locale. */
export class LocalizedResponseError extends Error {
    public readonly status: number;
    public readonly code?: string;

    constructor(message: string, status: number = 0, code?: string) {
        super(message);
        this.name = 'LocalizedResponseError';
        this.status = Number(status) || 0;
        this.code = code;
    }
}

/**
 * Create an error from a failed response without retaining raw response text.
 */
export async function localizedResponseError(
    response: Response | null | undefined,
    fallbackKey: string,
    params: TranslationParams = {},
    errorCodeKeys: Record<string, string> = {},
): Promise<LocalizedResponseError> {
    const code = response?.headers?.get?.(RESPONSE_ERROR_CODE_HEADER) || undefined;
    return new LocalizedResponseError(
        await responseErrorMessage(response, fallbackKey, params, errorCodeKeys),
        response?.status,
        code,
    );
}

/**
 * Return a localized request error or a safe fallback for runtime failures.
 */
export function caughtErrorMessage(
    error: unknown,
    fallbackKey: string,
    params: TranslationParams = {},
): string {
    if (error instanceof LocalizedResponseError) {
        return error.message;
    }
    if (error && typeof error === 'object') {
        const err = error as { code?: string; status?: number; rawMessage?: string; message?: string };
        const code = err.code || '';
        const codeKey = code ? commonErrorCodeKeys[code] : '';
        if (codeKey) return t(codeKey, params);

        const raw = err.rawMessage || err.message || '';
        if (raw) {
            const trimmed = raw.trim();
            const cleaned = trimmed.replace(/^\[\d+\]\s*(?:\([^)]*\)\s*)?/, '').trim();
            const translatedCleaned = translateError(cleaned);
            if (translatedCleaned && translatedCleaned !== cleaned) return translatedCleaned;

            if (cleaned && !cleaned.startsWith('<') && !cleaned.startsWith('<!DOCTYPE') && !cleaned.startsWith('<html')) {
                return cleaned;
            }
        }
        const statusKey = statusErrorKeys[Number(err.status) || 0];
        if (statusKey) return t(statusKey, params);
    }
    return t(fallbackKey, params);
}
