/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {availableLocales, loadLocale} from './i18n/catalog.generated.js';
import {loadInitialLocales} from '@renop/ui/i18n-startup';
import {createLangCard} from '@renop/ui/lang-card';
import {bindModalChrome} from '@renop/ui/modal';
import {
    animateLangButtonLabel,
    detectLanguage as detectLanguageShared,
    matchLocaleKey,
    syncLangCardsActive,
    translateKey,
} from '@renop/ui/i18n-util';

const STORAGE_KEY = 'renop_language';
const DEFAULT_LANG = 'en-US';
const languages: Record<string, Readonly<Record<string, string>>> = {};

const languageAliases: Record<string, string> = Object.fromEntries(availableLocales.map((code: string) => [code, code]));

export interface LanguageDetail {
    name: string;
    sub: string;
    code: string;
}

export interface LanguageStatus {
    current: string;
    source: string;
    revision: number;
    available: string[];
}

export interface TranslationBinding {
    attribute: string;
    target: 'text' | 'placeholder' | 'title' | 'aria-label';
}

export interface I18nGlobalApi {
    t: (key: string, params?: Record<string, string | number | boolean>) => string;
    translateError: (errorText: string) => string;
    setLanguage: (lang: string, source?: string, signal?: AbortSignal) => Promise<string>;
    getLanguage: () => LanguageStatus;
    getAvailableLanguages: () => string[];
    getLanguageNames: () => Record<string, string>;
    getLanguageDetails: () => Record<string, LanguageDetail>;
    currentLanguage: () => string;
}

declare global {
    interface Window {
        setLanguage?: (lang: string, source?: string, signal?: AbortSignal) => Promise<string>;
        getLanguage?: () => LanguageStatus;
        getAvailableLanguages?: () => string[];
        getLanguageNames?: () => Record<string, string>;
        getLanguageDetails?: () => Record<string, LanguageDetail>;
        translateError?: (errorText: string) => string;
        i18n?: I18nGlobalApi;
    }
}

const languageDetails: Record<string, LanguageDetail> = {
    'zh-Hans': {name: '简体中文', sub: 'Simplified Chinese', code: 'ZH'},
    'zh-Hant': {name: '繁體中文', sub: 'Traditional Chinese', code: 'ZH'},
    'ko-KR': {name: '한국어', sub: 'Korean', code: 'KO'},
    'en-US': {name: 'English', sub: 'English (US)', code: 'EN'},
    'ja-JP': {name: '日本語', sub: 'Japanese', code: 'JA'},
    'de-DE': {name: 'Deutsch', sub: 'German', code: 'DE'},
    'fr-FR': {name: 'Français', sub: 'French', code: 'FR'},
    'ru-RU': {name: 'Русский', sub: 'Russian', code: 'RU'},
    'es-ES': {name: 'Español', sub: 'Spanish', code: 'ES'},
    'pt-PT': {name: 'Português', sub: 'Portuguese', code: 'PT'},
};

let currentLang = DEFAULT_LANG;
let currentSource = 'default';
let translationObserver: MutationObserver | null = null;
let translationFlushScheduled = false;
let languageRequestID = 0;
const pendingTranslationRoots = new Set<Element>();
const translationBindings: readonly TranslationBinding[] = Object.freeze([
    {attribute: 'data-i18n', target: 'text'},
    {attribute: 'data-i18n-placeholder', target: 'placeholder'},
    {attribute: 'data-i18n-title', target: 'title'},
    {attribute: 'data-i18n-aria-label', target: 'aria-label'},
]);
const translationSelector = translationBindings.map((binding) => `[${binding.attribute}]`).join(',');

/**
 * Return the list of primary (canonical) language codes shown in the UI.
 */
export function getAvailableLanguages(): string[] {
    return ['zh-Hans', 'zh-Hant', 'ko-KR', 'en-US', 'ja-JP', 'de-DE', 'fr-FR', 'ru-RU', 'es-ES', 'pt-PT'];
}

/**
 * Return a map of language code → native display name for UI labels.
 */
export function getLanguageNames(): Record<string, string> {
    return {
        'zh-Hans': '简体中文',
        'zh-Hant': '繁體中文',
        'ko-KR': '한국어',
        'en-US': 'English',
        'ja-JP': '日本語',
        'de-DE': 'Deutsch',
        'fr-FR': 'Français',
        'ru-RU': 'Русский',
        'es-ES': 'Español',
        'pt-PT': 'Português',
    };
}

/**
 * Return detailed language metadata (native name, English sublabel, short code).
 */
export function getLanguageDetails(): Record<string, LanguageDetail> {
    return languageDetails;
}

/**
 * Synchronize UI indicators for the active language (button label and modal cards).
 */
function updateLanguageUI(): void {
    const details = languageDetails[currentLang] || languageDetails[DEFAULT_LANG];
    const newName = details ? details.name : currentLang;
    animateLangButtonLabel({
        nameEl: document.getElementById('current-lang-name'),
        btn: document.getElementById('lang-btn'),
        newName,
    });
    syncLangCardsActive(document.getElementById('language-grid'), currentLang);
}

/**
 * Expose language-catalog loading state in the picker and prevent duplicate selections.
 */
function setLanguageLoading(loading: boolean): void {
    const modal = document.getElementById('language-modal');
    const progress = document.getElementById('language-load-progress');
    if (modal) modal.toggleAttribute('aria-busy', loading);
    if (progress) progress.hidden = !loading;
    document.querySelectorAll<HTMLButtonElement>('#language-grid .lang-card').forEach((card) => {
        card.disabled = loading;
    });
}

/**
 * Normalize and match a language code to a supported entry in the registry.
 */
function resolveLanguage(lang: string): string | null {
    const matched = matchLocaleKey(lang, languageAliases);
    return matched ? languageAliases[matched] : null;
}

/**
 * Ensure one canonical language dictionary is available.
 */
async function ensureLanguage(lang: string): Promise<void> {
    if (languages[lang]) return;
    languages[lang] = await loadLocale(lang);
}

/**
 * Detect preferred language from localStorage, then browser preferences, then default.
 */
function detectLanguage(): { lang: string; source: 'localStorage' | 'browser' | 'fallback' } {
    return detectLanguageShared({
        storageKey: STORAGE_KEY,
        defaultLang: DEFAULT_LANG,
        resolve: resolveLanguage,
    });
}

/**
 * Translate a key into the active language, with optional `{param}` interpolation.
 */
export function t(key: string, params: Record<string, string | number | boolean> = {}): string {
    return translateKey(key, params, {
        current: languages[currentLang] || {},
        fallback: languages[DEFAULT_LANG] || {},
    });
}

/**
 * Apply every declarative translation binding present on one element.
 */
function translateBoundElement(element: Element): void {
    for (const binding of translationBindings) {
        const key = element.getAttribute(binding.attribute);
        if (!key) continue;
        const translation = t(key);
        if (translation === key) continue;
        if (binding.target === 'text') {
            if (element.textContent !== translation) element.textContent = translation;
        } else if (binding.target === 'placeholder') {
            if (element.getAttribute('placeholder') !== translation) element.setAttribute('placeholder', translation);
        } else if (binding.target === 'title') {
            if (element.getAttribute('title') !== translation) element.setAttribute('title', translation);
        } else if (binding.target === 'aria-label') {
            if (element.getAttribute('aria-label') !== translation) element.setAttribute('aria-label', translation);
        }
    }
}

/**
 * Translate one newly rendered subtree without rescanning unrelated page content.
 */
function translateSubtree(root: Document | DocumentFragment | Element): void {
    if (!root || typeof root.querySelectorAll !== 'function') return;
    if (root instanceof Element && root.matches(translationSelector)) {
        translateBoundElement(root);
    }
    root.querySelectorAll(translationSelector).forEach(translateBoundElement);
}

/**
 * Queue a minimal translation root and coalesce nested asynchronous DOM insertions.
 */
function queueTranslationRoot(node: Node): void {
    if (!(node instanceof Element)) return;
    for (const root of pendingTranslationRoots) {
        if (root.contains(node)) return;
        if (node.contains(root)) pendingTranslationRoots.delete(root);
    }
    pendingTranslationRoots.add(node);
    if (translationFlushScheduled) return;
    translationFlushScheduled = true;
    queueMicrotask(() => {
        translationFlushScheduled = false;
        const roots = Array.from(pendingTranslationRoots);
        pendingTranslationRoots.clear();
        roots.forEach(translateSubtree);
    });
}

/**
 * Observe asynchronous UI rendering so declarative translations never wait for a page refresh.
 */
function startTranslationObserver(): void {
    if (translationObserver || !document.body || typeof MutationObserver === 'undefined') return;
    translationObserver = new MutationObserver((records) => {
        for (const record of records) {
            if (record.type === 'attributes') {
                if (record.target instanceof Element) {
                    queueTranslationRoot(record.target);
                }
                continue;
            }
            record.addedNodes.forEach(queueTranslationRoot);
        }
    });
    translationObserver.observe(document.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: translationBindings.map((binding) => binding.attribute),
    });
}

const ERROR_KEY_MAP: Record<string, string> = {
    'A user may register at most 10 GPG keys': 'profile.gpgKeyLimit',
    'An error occurred during FIDO login': 'error.fidoLoginError',
    'An error occurred during login': 'login.loginError',
    'An unexpected error occurred while attempting to encode a Protobuf message': 'error.internalServerError',
    'Authentication failed': 'login.loginError',
    'Artifact or directory was deleted before publication': 'profile.gpgFailure.deletedBeforePublication',
    'Artifact redeployment is not allowed': 'profile.gpgFailure.redeploymentDenied',
    'Detached GPG signature was not uploaded before the publication deadline': 'profile.gpgFailure.signatureDeadline',
    'Failed to register GPG key': 'profile.gpgAddFailed',
    'GPG key could not be resolved by configured key servers': 'profile.gpgResolveFailed',
    'GPG key ID is ambiguous; use the full fingerprint': 'profile.gpgAmbiguousKey',
    'GPG key server URLs must contain only an HTTPS origin': 'settings.gpgOriginOnly',
    'GPG key server URLs must use HTTPS': 'settings.gpgHttpsOnly',
    'GPG validation timed out': 'profile.gpgFailure.validationTimedOut',
    'Invalid GPG key ID or fingerprint': 'profile.gpgInvalidKey',
    'Invalid profile links': 'profile.linksInvalid',
    'Maven artifact was not uploaded before the publication deadline': 'profile.gpgFailure.artifactDeadline',
    'Publication failed during GPG validation or storage commit': 'profile.gpgFailure.generic',
    'Failed to update profile links': 'profile.linksUpdateFailed',
    'Repository was deleted before publication': 'profile.gpgFailure.repositoryDeleted',
    'The detached GPG signature is invalid': 'profile.gpgFailure.invalidSignature',
    'The quarantined artifact or signature is no longer available': 'profile.gpgFailure.quarantineMissing',
    'The signing key is not registered for the uploader': 'profile.gpgFailure.keyUnregistered',
    'The target repository no longer exists': 'profile.gpgFailure.repositoryMissing',
    'Uploader account was deleted': 'profile.gpgFailure.uploaderDeleted',
    'at least one GPG key server is required': 'settings.gpgAtLeastOne',
    'at most 8 GPG key servers are allowed': 'settings.gpgAtMostEight',
    'at most 16 global proxies are allowed': 'settings.proxyAtMostSixteen',
    'global proxy configuration is too long': 'settings.proxyInvalidConfig',
    'global proxy credentials must use the username and password fields': 'settings.proxyInvalidUrl',
    'global proxy name is invalid': 'settings.proxyInvalidConfig',
    'global proxy name is required': 'settings.proxyNameRequired',
    'global proxy names must be unique': 'settings.proxyNamesUnique',
    'global proxy URL is invalid': 'settings.proxyInvalidUrl',
    'global proxy URL must not contain a path, query, or fragment': 'settings.proxyInvalidUrl',
    'global proxy URL must use http, https, or socks5': 'settings.proxyInvalidUrl',
    'invalid GPG key server URL': 'settings.gpgInvalidServer',
    'selected global proxy does not exist': 'settings.proxySelectedMissing',
    'SOCKS5 global proxy URL must include a port': 'settings.proxyInvalidUrl',
    'storage path cannot be changed while GPG publications are pending': 'settings.gpgPendingStorageChange',
    'Background image exceeds 5 MiB': 'error.bgExceedsSize',
    'Background URL must be a valid WebP image': 'error.bgMustBeWebp',
    'Bad path': 'error.badPath',
    'Bad request': 'error.badRequest',
    'Bad Request': 'error.badRequest',
    'Cancel': 'confirm.cancelBtn',
    'Cannot delete current account': 'error.cannotDeleteCurrentAccount',
    'Click to copy': 'prompt.clickToCopy',
    'Close mirrors': 'details.closeMirrors',
    'Close modal': 'modal.close',
    'Confirm': 'confirm.confirmBtn',
    'Confirm Action': 'confirm.title',
    'Conflict': 'error.conflict',
    'Copied to clipboard!': 'prompt.copied',
    'Could not resolve host': 'error.couldNotResolveHost',
    'Database DSN must not be empty': 'error.dbDsnEmpty',
    'Debug mode is not active (enable server.debug_mode and restart)': 'error.debugModeInactive',
    'Error': 'common.error',
    'Error generating token': 'profile.genTokenError',
    'Error loading FIDO devices': 'error.fidoLoadFailed',
    'Error updating password': 'profile.updatePasswordError',
    'Executable binary does not match current system or architecture': 'error.incompatibleBinary',
    'Failed to access background URL or returned non-success status': 'error.failedAccessBackgroundUrl',
    'Failed to begin FIDO login': 'error.fidoBeginLoginFailed',
    'Failed to begin registration': 'error.fidoBeginRegFailed',
    'Failed to create session': 'error.failedCreateSession',
    'Failed to delete FIDO device': 'error.fidoDeleteFailed',
    'Failed to delete file.': 'browser.failedDelete',
    'Failed to delete repository': 'repos.failedDelete',
    'Failed to delete token': 'users.failedDeleteToken',
    'Failed to generate token': 'profile.genTokenFailed',
    'Failed to load policy.': 'privacy.failedLoad',
    'Failed to parse assertion response': 'error.fidoParseAssertionFailed',
    'Failed to parse creation response': 'error.fidoParseCreationFailed',
    'Failed to read chunk': 'error.readChunk',
    'Failed to revoke session': 'sessions.revokeFailed',
    'Failed to revoke sessions': 'sessions.revokeOthersFailed',
    'Failed to save FIDO device': 'error.failedSaveFidoDevice',
    'Failed to save token': 'error.failedSaveToken',
    'Failed to save user': 'users.failedSaveUser',
    'Failed to update FIDO device': 'error.failedUpdateFidoDevice',
    'Failed to update password': 'profile.updatePasswordFailed',
    'Failed to update token': 'error.failedUpdateToken',
    'FIDO authentication failed': 'error.fidoAuthFailed',
    'FIDO credential not found': 'error.fidoCredNotFound',
    'File not found on S3': 'error.notFound',
    'Forbidden': 'error.forbidden',
    'Input Required': 'prompt.title',
    'Installation already in progress': 'error.installInProgress',
    'Insufficient disk space': 'error.insufficientStorage',
    'Insufficient disk space to download update package': 'updater.insufficientDiskSpace',
    'Insufficient disk space to generate POM': 'error.insufficientStorage',
    'Insufficient disk space to upload file': 'error.insufficientStorage',
    'Insufficient disk space to upload update package': 'updater.insufficientDiskSpace',
    'Insufficient storage': 'error.insufficientStorage',
    'Internal Server Error': 'error.internalServerError',
    'Invalid channel': 'error.invalidChannel',
    'Invalid credential payload': 'error.invalidCredentialPayload',
    'Invalid credentials': 'login.invalidCreds',
    'Invalid encrypted credential': 'login.invalidEncryptedCred',
    'invalid encrypted login payload': 'login.invalidEncryptedCred',
    'encrypted login payload expired': 'login.invalidEncryptedCred',
    'Account suspended': 'login.accountBanned',
    'Another login method is required': 'profile.passwordLoginNeedsAlternative',
    'Set a password before enabling password login': 'profile.passwordLoginNotConfigured',
    'Email address is already in use': 'profile.privateEmailConflict',
    'Account retirement confirmation does not match': 'profile.retireConfirmationMismatch',
    'Account retirement prerequisites are not satisfied': 'profile.retireBlockedHint',
    'Invalid database driver': 'error.invalidDbDriver',
    'Invalid domain': 'error.invalidDomain',
    'Invalid domain.': 'error.invalidDomain',
    'Invalid FIDO credential': 'error.invalidFidoCred',
    'Invalid mode': 'error.invalidMode',
    'Invalid mode. Expected \'full\' or \'diff\'': 'error.invalidRebuildMode',
    'Invalid or expired login session': 'error.invalidOrExpiredLoginSession',
    'Invalid or expired session': 'error.invalidOrExpiredSession',
    'Invalid repository name': 'error.invalidRepoName',
    'Invalid S3 key prefix': 'error.invalidS3KeyPrefix',
    'Invalid URL': 'error.invalidUrl',
    'Invalid URL host': 'error.invalidUrlHost',
    'Invalid visibility. Expected PUBLIC, HIDDEN, or PRIVATE': 'error.invalidVisibility',
    'Is a dir': 'error.isDirectory',
    'Javadocs preview is not enabled on this RenoP instance.': 'error.javadocsPreviewDisabled',
    'Max active requests must be positive': 'error.maxActiveRequestsPositive',
    'Max Javadocs size limit must be positive': 'error.maxJavadocSizePositive',
    'Method not allowed': 'error.methodNotAllowed',
    'No update package file uploaded': 'error.noUpdatePackageUploaded',
    'No update ready to install': 'error.noUpdateReady',
    'Not found': 'error.notFound',
    'Not Found': 'error.notFound',
    'OK': 'common.ok',
    'Password must be between 6 and 72 bytes': 'error.passwordLength',
    'Port must be between 1 and 65535': 'error.invalidPort',
    'profile not found': 'error.notFound',
    'Registration failed': 'error.fidoRegFailed',
    'Repository not found': 'error.notFound',
    'Request Entity Too Large': 'error.requestEntityTooLarge',
    'Service Unavailable': 'error.serviceUnavailable',
    'Session not found': 'error.sessionNotFound',
    'Storage path must not be empty': 'error.storagePathEmpty',
    'Target executable not found in update package': 'error.targetExeNotFound',
    'Task submission failed': 'error.taskFailed',
    'This is an invalid domain': 'error.invalidDomain',
    'This is an invalid domain.': 'error.invalidDomain',
    'Token name already exists': 'error.tokenExists',
    'Too Many Requests': 'error.tooManyRequests',
    'Unauthorized': 'error.unauthorized',
    'Uploaded file must be a .zip package': 'error.mustBeZipPackage',
    'Uploaded file must be a .br or .zip package': 'error.mustBeZipPackage',
    'URL must be http or https': 'error.urlMustBeHttpOrHttps',
    'URL must not contain credentials': 'error.urlNoCredentials',
    'URL points to an internal or private IP': 'error.urlInternalIp',
    'Users cannot clear their own activity logs': 'error.cannotClearOwnAuditLogs',
    'WebAuthn initialization failed': 'error.webauthnInitFailed',
    'Repository is already registered': 'repos.gitAlreadyRegistered',
    'Registration review is already pending for this repository': 'repos.gitRegistrationPending',
    'You are not an owner or member of this repository organization': 'repos.gitNotOwner',
    'You must link your GitHub account before registering a repository': 'repos.gitIdentityNotLinked',
    'You must link your GitLab account before registering a repository': 'repos.gitIdentityNotLinked',
    'GitHub OAuth is not configured on this server': 'repos.gitOauthDisabled',
    'GitLab OAuth is not configured on this server': 'repos.gitOauthDisabled',
    'Invalid repository format, expected owner/repository': 'repos.gitInvalidFormat',
    'Registration cooldown active': 'repos.gitRegistrationCooldown',
    'target_repo is required': 'repos.gitTargetRequired',
    'A quota review request is already pending for this repository': 'repos.gitQuotaPendingError',
    'Quota request cooldown active': 'repos.gitQuotaCooldownError',
    'Not authorized to request quota adjustments for this repository': 'repos.gitQuotaNotAuthorized',
};

/**
 * Translate an exact backend error only when it has a registered locale entry.
 */
export function translateKnownError(errorText: string): string {
    if (!errorText || typeof errorText !== 'string') return '';
    let normalized = errorText.trim();
    if (normalized.startsWith('{') && normalized.endsWith('}')) {
        try {
            const parsed = JSON.parse(normalized);
            if (parsed.error && typeof parsed.error === 'string') normalized = parsed.error.trim();
            else if (parsed.message && typeof parsed.message === 'string') normalized = parsed.message.trim();
        } catch {
            return '';
        }
    }

    const stripped = normalized.replace(/[\.:]+$/, '').trim();
    for (const candidate of normalized === stripped ? [normalized] : [normalized, stripped]) {
        const mappedKey = ERROR_KEY_MAP[candidate];
        if (mappedKey) return t(mappedKey);
        const direct = t(candidate);
        if (direct !== candidate) return direct;
    }
    return '';
}

/**
 * Match and translate backend error messages or system messages.
 */
export function translateError(errorText: string): string {
    if (!errorText || typeof errorText !== 'string') return errorText;
    let trimmed = errorText.trim();

    if (trimmed.startsWith('{') && trimmed.endsWith('}')) {
        try {
            const parsed = JSON.parse(trimmed);
            if (parsed.error && typeof parsed.error === 'string') {
                trimmed = parsed.error.trim();
            } else if (parsed.message && typeof parsed.message === 'string') {
                trimmed = parsed.message.trim();
            }
        } catch {
            /* ignore */
        }
    }

    const tryTranslateSingle = (str: string): string => {
        if (!str) return str;
        const clean = str.trim();
        if (ERROR_KEY_MAP[clean]) return t(ERROR_KEY_MAP[clean]);

        const stripped = clean.replace(/[\.:]+$/, '').trim();
        if (ERROR_KEY_MAP[stripped]) return t(ERROR_KEY_MAP[stripped]);

        const direct = t(clean);
        if (direct !== clean) return direct;

        const strippedDirect = t(stripped);
        if (strippedDirect !== stripped) return strippedDirect;

        return clean;
    };

    const directRes = tryTranslateSingle(trimmed);
    const trimmedStripped = trimmed.replace(/[\.:]+$/, '').trim();
    if (directRes !== trimmed && directRes !== trimmedStripped) {
        return directRes;
    }

    const prefixSplitter = ': ';
    if (trimmed.includes(prefixSplitter)) {
        const parts = trimmed.split(prefixSplitter);
        const prefix = parts[0].trim();
        const rest = parts.slice(1).join(prefixSplitter).trim();

        const translatedPrefix = tryTranslateSingle(prefix);
        const translatedRest = tryTranslateSingle(rest);

        if (translatedPrefix !== prefix || translatedRest !== rest) {
            return `${translatedPrefix}: ${translatedRest}`;
        }
    }

    return directRes;
}

/**
 * Update all DOM elements with data-i18n* attributes and refresh language UI.
 */
export function updatePageTranslations(): void {
    translateSubtree(document);
    updateLanguageUI();
    document.documentElement.lang = currentLang;
    document.documentElement.dataset.i18nReady = 'true';
}

/**
 * Set the active language, persist it, update the page, and emit `languageChanged`.
 */
export async function setLanguage(lang: string, source = 'user-set', signal?: AbortSignal): Promise<string> {
    let resolved = resolveLanguage(lang);
    const available = getAvailableLanguages();
    const requestID = ++languageRequestID;
    setLanguageLoading(true);

    try {
        if (!resolved) {
            console.warn(`[i18n] Language '${lang}' is not supported. Defaulting to '${DEFAULT_LANG}'. Available languages: ${available.join(', ')}`);
            resolved = DEFAULT_LANG;
            source = 'fallback';
        }

        try {
            await ensureLanguage(resolved);
        } catch (error) {
            console.error(`[i18n] Failed to load language '${resolved}'.`, error);
            resolved = DEFAULT_LANG;
            source = 'fallback';
            await ensureLanguage(DEFAULT_LANG);
        }
        if (requestID !== languageRequestID || signal?.aborted) return currentLang;

        currentLang = resolved;
        currentSource = source;
        localStorage.setItem(STORAGE_KEY, resolved);
        const langSelect = document.getElementById('lang-select') as HTMLSelectElement | null;
        if (langSelect && langSelect.value !== resolved) {
            langSelect.value = resolved;
        }
        updatePageTranslations();
        window.dispatchEvent(new CustomEvent('languageChanged', {detail: {lang: resolved, source}}));
        console.log(`[i18n] Language changed to '${resolved}'.`);
        return resolved;
    } finally {
        if (requestID === languageRequestID) setLanguageLoading(false);
    }
}

/**
 * Return (and log) the current language status for console / debugging.
 */
export function getLanguage(): LanguageStatus {
    return {
        current: currentLang,
        source: currentSource,
        revision: languageRequestID,
        available: getAvailableLanguages(),
    };
}

/**
 * Initialize the i18n subsystem: detect language, expose window helpers, wire the language modal.
 */
export async function initI18n(): Promise<string> {
    const detected = detectLanguage();
    currentLang = detected.lang;
    currentSource = detected.source;
    const initial = await loadInitialLocales(loadLocale, currentLang);
    Object.assign(languages, initial.dictionaries);
    if (initial.locale !== currentLang) currentSource = 'fallback';
    currentLang = initial.locale;

    window.setLanguage = setLanguage;
    window.getLanguage = getLanguage;
    window.getAvailableLanguages = getAvailableLanguages;
    window.getLanguageNames = getLanguageNames;
    window.getLanguageDetails = getLanguageDetails;
    window.translateError = translateError;
    window.i18n = {
        t,
        translateError,
        setLanguage,
        getLanguage,
        getAvailableLanguages,
        getLanguageNames,
        getLanguageDetails,
        currentLanguage: () => currentLang,
    };

    const setupLanguageModal = (): void => {
        const langGrid = document.getElementById('language-grid');
        let closeModal = (): void => {
        };

        if (langGrid && langGrid.children.length === 0) {
            getAvailableLanguages().forEach((code) => {
                const info = languageDetails[code] || {name: code, sub: '', code: code.substring(0, 2)};
                const card = createLangCard({
                    code,
                    name: info.name,
                    sub: info.sub,
                    active: code === currentLang,
                    onClick: async () => {
                        await setLanguage(code);
                        closeModal();
                    },
                });
                langGrid.appendChild(card);
            });
        }

        const chrome = bindModalChrome({
            modal: document.getElementById('language-modal'),
            openTriggers: [document.getElementById('lang-btn')],
            closeTriggers: [
                document.getElementById('btn-close-language-modal'),
                document.getElementById('language-backdrop'),
            ],
            onOpen: () => updateLanguageUI(),
        });
        if (chrome) closeModal = chrome.close;

        const langSelect = document.getElementById('lang-select') as HTMLSelectElement | null;
        if (langSelect) {
            langSelect.value = currentLang;
            langSelect.addEventListener('change', (e: Event) => {
                const target = e.target as HTMLSelectElement | null;
                if (target) void setLanguage(target.value);
            });
        }
        startTranslationObserver();
        updatePageTranslations();
    };

    if (!document.body) {
        document.addEventListener('DOMContentLoaded', setupLanguageModal);
    } else {
        setupLanguageModal();
    }

    console.log(`[i18n] Initialized language '${currentLang}' (source: ${currentSource}). Available: ${getAvailableLanguages().join(', ')}.`);
    return currentLang;
}
