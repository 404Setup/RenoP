/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export type LocaleRegistry = Record<string, Record<string, string> | string | boolean> | readonly string[];

/**
 * Match a raw language tag against a registry of known keys.
 * Handles exact match, Chinese family heuristics, then base-language prefix.
 */
export function matchLocaleKey(
    lang: string | null | undefined,
    languages: LocaleRegistry,
): string | null {
    if (!lang || typeof lang !== 'string') return null;
    const clean = lang.trim().replaceAll('_', '-');
    if (!clean || clean.length > 64) return null;

    const keys = Array.isArray(languages) ? languages : Object.keys(languages || {});
    if (!keys.length) return null;

    const cleanLower = clean.toLowerCase();

    for (const key of keys) {
        if (key.toLowerCase() === cleanLower) return key;
    }

    if (/^(?:zh|yue)(?:-|$)/.test(cleanLower)) {
        let locale: Intl.Locale;
        try {
            locale = new Intl.Locale(cleanLower === 'zh-yue' ? 'yue' : clean);
        } catch {
            return null;
        }
        const traditional = locale.script === 'Hant' || (locale.script !== 'Hans' &&
            (locale.language === 'yue' || (locale.region !== undefined && ['TW', 'HK', 'MO'].includes(locale.region))));
        const canonical = traditional ? 'zh-Hant' : 'zh-Hans';
        const matched = keys.find((key) => key.toLowerCase() === canonical.toLowerCase());
        if (matched) return matched;
        const aliases = traditional ? ['zh-TW', 'zh-HK', 'zh-MO', 'zh-YUE', 'yue-HK', 'yue'] : ['zh-CN', 'zh-SG'];
        for (const alias of aliases) {
            const legacy = keys.find((key) => key.toLowerCase() === alias.toLowerCase());
            if (legacy) return legacy;
        }
        return keys.find((key) => key.toLowerCase() === 'zh') || null;
    }

    const base = clean.split(/[-_]/)[0].toLowerCase();
    if (!base) return null;
    for (const key of keys) {
        if (key.toLowerCase() === base || key.toLowerCase().startsWith(`${base}-`)) {
            return key;
        }
    }
    return null;
}

export interface DetectLanguageOptions {
    storageKey: string;
    resolve: (raw: string) => string | null;
    defaultLang: string;
}

export interface DetectedLanguageResult {
    lang: string;
    source: 'localStorage' | 'browser' | 'fallback';
}

/**
 * Detect preferred language from localStorage, then `navigator.languages`, then default.
 */
export function detectLanguage({storageKey, resolve, defaultLang}: DetectLanguageOptions): DetectedLanguageResult {
    const saved = typeof localStorage !== 'undefined' ? localStorage.getItem(storageKey) : null;
    if (saved) {
        const resolved = resolve(saved);
        if (resolved) {
            if (resolved !== saved) localStorage.setItem(storageKey, resolved);
            return {lang: resolved, source: 'localStorage'};
        }
    }

    const browserLangs = (typeof navigator !== 'undefined' && navigator.languages?.length)
        ? navigator.languages
        : (typeof navigator !== 'undefined' ? [navigator.language] : []);

    for (const bLang of browserLangs) {
        if (!bLang) continue;
        const resolved = resolve(bLang);
        if (resolved) return {lang: resolved, source: 'browser'};
    }

    return {lang: defaultLang, source: 'fallback'};
}

/**
 * Interpolate `{name}` placeholders in a message string.
 */
export function interpolateMessage(text: string, params: Record<string, string | number | boolean> = {}): string {
    if (typeof text !== 'string' || !params || typeof params !== 'object') return text;
    let out = text;
    for (const [pKey, pVal] of Object.entries(params)) {
        out = out.replace(new RegExp(`\\{${pKey}\\}`, 'g'), String(pVal));
    }
    return out;
}

export interface TranslateKeyDictionaries {
    current?: Record<string, string>;
    fallback?: Record<string, string>;
}

/**
 * Look up a message key in current then fallback dictionaries, with interpolation.
 */
export function translateKey(
    key: string,
    params: Record<string, string | number | boolean> = {},
    {current = {}, fallback = {}}: TranslateKeyDictionaries = {},
): string {
    const text = current[key] || fallback[key] || key;
    return interpolateMessage(text, params);
}

export interface AnimateLangButtonLabelOptions {
    nameEl: HTMLElement | null | undefined;
    btn: HTMLElement | null | undefined;
    newName: string;
}

/**
 * Animate the header language button label width when the display name changes.
 */
export function animateLangButtonLabel({nameEl, btn, newName}: AnimateLangButtonLabelOptions): void {
    if (!nameEl) return;

    const oldName = (nameEl.textContent || '').trim();
    if (oldName && oldName !== newName && btn && document.readyState !== 'loading') {
        const startWidth = btn.getBoundingClientRect().width;

        btn.style.width = `${startWidth}px`;
        btn.classList.add('is-animating');
        nameEl.classList.add('lang-name-changing');

        setTimeout(() => {
            nameEl.textContent = newName;

            btn.style.width = 'auto';
            const targetWidth = btn.getBoundingClientRect().width;

            btn.style.width = `${startWidth}px`;
            void btn.offsetWidth;

            btn.style.width = `${targetWidth}px`;
            nameEl.classList.remove('lang-name-changing');
            nameEl.classList.add('lang-name-changed');

            setTimeout(() => {
                btn.style.width = '';
                btn.classList.remove('is-animating');
                nameEl.classList.remove('lang-name-changed');
            }, 300);
        }, 120);
    } else {
        nameEl.textContent = newName;
    }
}

/**
 * Toggle `.active` on `.lang-card` nodes to match the current language.
 */
export function syncLangCardsActive(grid: ParentNode | null | undefined, currentLang: string): void {
    if (!grid) return;
    grid.querySelectorAll('.lang-card').forEach((card) => {
        card.classList.toggle('active', card.getAttribute('data-lang') === currentLang);
    });
}
