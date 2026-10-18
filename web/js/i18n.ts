/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {availableLocales, loadLocale} from './i18n/catalog.generated.js';
import {loadInitialLocales} from '@renop/ui/i18n-startup';
import {createLangCard} from '@renop/ui/lang-card';
import {bindModalChrome, configureModalInert} from '@renop/ui/modal';
import {
    animateLangButtonLabel,
    detectLanguage as detectLanguageShared,
    matchLocaleKey,
    syncLangCardsActive,
    translateKey,
} from '@renop/ui/i18n-util';

declare global {
    interface Window {
        setLanguage?: (lang: string) => Promise<string>;
        getLanguage?: () => { current: string; available: string[] };
    }
}

export interface LanguageDetail {
    name: string;
    sub: string;
    code: string;
}

export interface LanguageInfo {
    current: string;
    available: string[];
}

const STORAGE_KEY = 'renop_web_language';
const DEFAULT_LANG = 'en-US';

/** Primary languages shown in the language modal. */
const AVAILABLE_LANGS: string[] = [
    'zh-Hans',
    'zh-Hant',
    'ko-KR',
    'en-US',
    'ja-JP',
    'de-DE',
    'fr-FR',
    'ru-RU',
    'es-ES',
    'pt-PT',
];

const languages: Record<string, Record<string, string>> = {};
const languageAliases: Record<string, string> = Object.fromEntries(availableLocales.map((code: string) => [code, code]));
let languageRequest = 0;

/** Load a language once while retaining the shared English fallback. */
async function ensureLanguage(lang: string): Promise<void> {
    if (!languages[lang]) {
        languages[lang] = await loadLocale(lang);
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

/**
 * @returns Copy of primary language codes shown in the language modal.
 */
export function getAvailableLanguages(): string[] {
    return AVAILABLE_LANGS.slice();
}

/**
 * @returns Display metadata keyed by language code.
 */
export function getLanguageDetails(): Record<string, LanguageDetail> {
    return languageDetails;
}

/**
 * @returns Active UI language code (e.g. `en-US`).
 */
export function getCurrentLang(): string {
    return currentLang;
}

/**
 * Translate a message key with optional `{param}` interpolation.
 * Falls back to the default language dictionary, then the key itself.
 */
export function t(key: string, params: Record<string, string | number> = {}): string {
    return translateKey(key, params, {
        current: languages[currentLang] || {},
        fallback: languages[DEFAULT_LANG] || {},
    });
}

/**
 * Sync the language button label and modal active card with `currentLang`.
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
 * Docs content locale folder under `content/docs/{locale}/`.
 * The documentation index owns per-document fallback to English.
 */
export function getDocsLocale(): string {
    return currentLang;
}

/**
 * Apply translations to all elements with `data-i18n*` attributes and refresh language UI.
 */
export function updatePageTranslations(): void {
    document.querySelectorAll('[data-i18n]').forEach((el) => {
        const key = el.getAttribute('data-i18n');
        if (!key) return;
        const translation = t(key);
        if (translation !== key) el.textContent = translation;
    });

    document.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
        const key = el.getAttribute('data-i18n-placeholder');
        if (!key) return;
        const translation = t(key);
        if (translation !== key && el instanceof HTMLInputElement) el.placeholder = translation;
    });

    document.querySelectorAll('[data-i18n-title]').forEach((el) => {
        const key = el.getAttribute('data-i18n-title');
        if (!key) return;
        const translation = t(key);
        if (translation !== key && el instanceof HTMLElement) el.title = translation;
    });

    document.querySelectorAll('[data-i18n-aria-label]').forEach((el) => {
        const key = el.getAttribute('data-i18n-aria-label');
        if (!key) return;
        const translation = t(key);
        if (translation !== key) el.setAttribute('aria-label', translation);
    });

    updateLanguageUI();
}

/**
 * Resolve browser / stored codes to one of the available primary languages.
 */
function resolveLanguage(lang: string | null | undefined): string | null {
    const matched = matchLocaleKey(lang, languageAliases);
    if (!matched) return null;
    const resolved = languageAliases[matched] || matched;
    return languageDetails[resolved] ? resolved : null;
}

/**
 * Pick the initial language from localStorage, then browser preferences, then default.
 */
function detectLanguage(): string {
    const {lang} = detectLanguageShared({
        storageKey: STORAGE_KEY,
        defaultLang: DEFAULT_LANG,
        resolve: (raw: string | null | undefined) => {
            const resolved = resolveLanguage(raw);
            return resolved && languageDetails[resolved] ? resolved : null;
        },
    });
    return lang;
}

/**
 * Switch UI language, persist it, re-translate the page, and dispatch `languageChanged`.
 */
export async function setLanguage(lang: string): Promise<string> {
    const resolved = resolveLanguage(lang) || DEFAULT_LANG;
    const primary = languageDetails[resolved] ? resolved : DEFAULT_LANG;
    const request = ++languageRequest;
    const modal = document.getElementById('language-modal');
    modal?.setAttribute('aria-busy', 'true');
    try {
        await ensureLanguage(primary);
        if (request !== languageRequest) return currentLang;
        currentLang = primary;
        localStorage.setItem(STORAGE_KEY, primary);
        updatePageTranslations();
        window.dispatchEvent(new CustomEvent('languageChanged', {detail: {lang: primary}}));
        return primary;
    } catch {
        if (request === languageRequest) {
            const status = document.getElementById('language-load-status');
            if (status) status.textContent = t('language.loadFailed');
        }
        return currentLang;
    } finally {
        if (request === languageRequest) modal?.removeAttribute('aria-busy');
    }
}

/** Closes the language modal (wired in `initI18n`). */
let closeLanguageModal: () => void = () => {
};

/**
 * Rebuild language-selection cards inside `#language-grid`.
 */
function populateLanguageGrid(): void {
    const grid = document.getElementById('language-grid');
    if (!grid) return;
    grid.innerHTML = '';
    for (const code of getAvailableLanguages()) {
        const d = languageDetails[code];
        grid.appendChild(
            createLangCard({
                code,
                name: d.name,
                sub: d.sub,
                active: code === currentLang,
                onClick: async () => {
                    if (await setLanguage(code) === code) closeLanguageModal();
                },
            }),
        );
    }
}

/**
 * Detect language, apply translations, wire modal controls, and expose `window.setLanguage` / `getLanguage`.
 */
export async function initI18n(): Promise<void> {
    currentLang = detectLanguage();
    if (!languageDetails[currentLang]) {
        currentLang = DEFAULT_LANG;
    }

    const initial = await loadInitialLocales(loadLocale, currentLang);
    Object.assign(languages, initial.dictionaries);
    currentLang = initial.locale;
    const grid = document.getElementById('language-grid');
    if (grid && !document.getElementById('language-load-status')) {
        const status = document.createElement('p');
        status.id = 'language-load-status';
        status.setAttribute('role', 'status');
        grid.after(status);
    }
    configureModalInert({
        modalIds: ['language-modal'],
        rootSelectors: ['#app', '.top-nav', 'main'],
        installGlobal: true,
    });

    updatePageTranslations();
    populateLanguageGrid();

    const chrome = bindModalChrome({
        modal: document.getElementById('language-modal'),
        openTriggers: [document.getElementById('lang-btn')],
        closeTriggers: [
            document.getElementById('btn-close-language-modal'),
            document.getElementById('language-backdrop'),
        ],
        onOpen: () => {
            populateLanguageGrid();
            const status = document.getElementById('language-load-status');
            if (status) status.textContent = '';
        },
    });
    if (chrome) closeLanguageModal = chrome.close;

    window.setLanguage = setLanguage;
    window.getLanguage = () => ({current: currentLang, available: getAvailableLanguages()});
}
