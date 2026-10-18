/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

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

/**
 * Return the list of primary (canonical) language codes shown in the UI.
 */
export declare function getAvailableLanguages(): string[];

/**
 * Return a map of language code → native display name for UI labels.
 */
export declare function getLanguageNames(): Record<string, string>;

/**
 * Return detailed language metadata (native name, English sublabel, short code).
 */
export declare function getLanguageDetails(): Record<string, LanguageDetail>;

/**
 * Translate a key into the active language, with optional `{param}` interpolation.
 */
export declare function t(key: string, params?: Record<string, string | number | boolean>): string;

/**
 * Translate an exact backend error only when it has a registered locale entry.
 */
export declare function translateKnownError(errorText: string): string;

/**
 * Match and translate backend error messages or system messages.
 */
export declare function translateError(errorText: string): string;

/**
 * Update all DOM elements with data-i18n* attributes and refresh language UI.
 */
export declare function updatePageTranslations(): void;

/**
 * Set the active language, persist it, update the page, and emit `languageChanged`.
 */
export declare function setLanguage(lang: string, source?: string, signal?: AbortSignal): Promise<string>;

/**
 * Return (and log) the current language status for console / debugging.
 */
export declare function getLanguage(): LanguageStatus;

/**
 * Initialize the i18n subsystem: detect language, expose window helpers, wire the language modal.
 */
export declare function initI18n(): Promise<string>;
