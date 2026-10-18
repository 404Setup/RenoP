/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {css, el} from './dom.ts';

const THEME_COLOR_META = 'theme-color';
const DARK_MEDIA_QUERY = '(prefers-color-scheme: dark)';

export type ThemeMode = 'auto' | 'light' | 'dark';
export type ResolvedTheme = 'light' | 'dark';

export const THEME_MODES: readonly ThemeMode[] = ['auto', 'light', 'dark'];

const THEME_MODE_I18N_KEY: Record<ThemeMode, string> = {
    auto: 'nav.toggleThemeAuto',
    light: 'nav.toggleThemeLight',
    dark: 'nav.toggleThemeDark',
};

const THEME_MODE_FALLBACK_LABEL: Record<ThemeMode, string> = {
    auto: 'Theme: Auto',
    light: 'Theme: Light',
    dark: 'Theme: Night',
};

export interface InitThemeOptions {
    bindToggle?: boolean;
    toggleSelector?: string;
}

/**
 * Normalize an arbitrary theme string into one of `'auto' | 'light' | 'dark'`.
 */
export function normalizeThemeMode(mode: string | null | undefined): ThemeMode {
    if (mode === 'light' || mode === 'dark' || mode === 'auto') {
        return mode;
    }
    return 'auto';
}

/**
 * Detect whether the OS currently prefers a dark color scheme.
 */
function systemPrefersDark(): boolean {
    return typeof window !== 'undefined'
        && typeof window.matchMedia === 'function'
        && window.matchMedia(DARK_MEDIA_QUERY).matches;
}

/**
 * Resolve `'auto' | 'light' | 'dark'` to the concrete `'light' | 'dark'` appearance.
 */
export function resolveTheme(mode: ThemeMode | string = 'auto'): ResolvedTheme {
    const normalized = normalizeThemeMode(mode);
    if (normalized === 'auto') {
        return systemPrefersDark() ? 'dark' : 'light';
    }
    return normalized;
}

/**
 * Read the currently configured theme mode from `localStorage` or `<html data-theme-mode>`.
 */
export function getCurrentThemeMode(): ThemeMode {
    try {
        const stored = typeof localStorage !== 'undefined' ? localStorage.getItem('theme-mode') : null;
        if (stored) return normalizeThemeMode(stored);
    } catch {
        // Ignore storage errors in restricted contexts.
    }
    if (typeof document !== 'undefined') {
        return normalizeThemeMode(document.documentElement?.dataset?.themeMode);
    }
    return 'auto';
}

/**
 * Advance to the next mode in the cycle: `auto` -> `light` -> `dark` -> `auto`.
 */
export function getNextThemeMode(current: ThemeMode | string = getCurrentThemeMode()): ThemeMode {
    const normalized = normalizeThemeMode(current);
    const idx = THEME_MODES.indexOf(normalized);
    return THEME_MODES[(idx + 1) % THEME_MODES.length];
}

/**
 * Resolve the theme background that is currently in effect.
 * Reads the computed root background so custom-property overrides are honored.
 */
function resolveThemeColor(): string {
    const root = document.documentElement;
    const computed = typeof getComputedStyle === 'function' ? getComputedStyle(root) : null;
    const background = computed?.backgroundColor || '';
    if (background && background !== 'transparent' && background !== 'rgba(0, 0, 0, 0)') {
        return background;
    }
    return root.classList.contains('dark') ? '#000000' : '#f3f4f6';
}

/**
 * Keep the browser/OS chrome in step with the applied theme.
 */
function syncThemeColorMeta(color: string = resolveThemeColor()): void {
    if (typeof document === 'undefined') return;
    let meta = document.head?.querySelector<HTMLMetaElement>(`meta[name="${THEME_COLOR_META}"]`);
    if (!meta) {
        if (!document.head) return;
        meta = el('meta', {name: THEME_COLOR_META});
        document.head.prepend(meta);
    }
    meta.setAttribute('content', color);
}

/**
 * Synchronize `#theme-toggle` metadata attributes and notify listeners of theme changes.
 */
function syncThemeToggleMetadata(mode: ThemeMode, resolved: ResolvedTheme, btn?: HTMLElement | null): void {
    if (typeof document === 'undefined') return;
    const target = btn ?? document.getElementById('theme-toggle');
    if (target) {
        const key = THEME_MODE_I18N_KEY[mode];
        const fallback = THEME_MODE_FALLBACK_LABEL[mode];
        target.dataset.themeMode = mode;
        target.setAttribute('data-i18n-aria-label', key);
        target.setAttribute('data-i18n-title', key);
        target.setAttribute('aria-label', fallback);
        target.title = fallback;
    }
    if (typeof window !== 'undefined' && typeof CustomEvent === 'function') {
        window.dispatchEvent(new CustomEvent('renop:themechange', {
            detail: {mode, resolved, button: target, i18nKey: THEME_MODE_I18N_KEY[mode]},
        }));
    }
}

/**
 * Apply `'auto'`, `'light'`, or `'dark'` mode on `<html>`.
 */
export function applyTheme(mode: ThemeMode | string = 'auto', btn?: HTMLElement | null): void {
    const normalized = normalizeThemeMode(mode);
    const resolved = resolveTheme(normalized);
    const dark = resolved === 'dark';
    const root = document.documentElement;
    root.dataset.themeMode = normalized;
    root.classList.toggle('dark', dark);
    root.classList.toggle('light', !dark);
    syncThemeColorMeta();
    syncThemeToggleMetadata(normalized, resolved, btn);
}

let systemThemeWatcherBound = false;

/**
 * Listen to OS `prefers-color-scheme` changes and animate transitions when in `'auto'` mode.
 */
function bindSystemThemeWatcher(toggleSelector: string): void {
    if (systemThemeWatcherBound) return;
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return;

    const mediaQuery = window.matchMedia(DARK_MEDIA_QUERY);
    if (!mediaQuery) return;
    systemThemeWatcherBound = true;

    const handleChange = () => {
        if (getCurrentThemeMode() !== 'auto') return;
        const btn = document.querySelector<HTMLElement>(toggleSelector) ?? document.getElementById('theme-toggle');
        playThemeTransition('auto', btn);
    };

    if (typeof mediaQuery.addEventListener === 'function') {
        mediaQuery.addEventListener('change', handleChange);
    } else if (typeof mediaQuery.addListener === 'function') {
        mediaQuery.addListener(handleChange);
    }
}

/**
 * Restore theme from `localStorage` (`theme-mode`), defaulting to `'auto'` (system preference).
 * Optionally binds the `#theme-toggle` button (default: true) and watches system theme changes.
 */
export function initTheme({
                              bindToggle = true,
                              toggleSelector = '#theme-toggle',
                          }: InitThemeOptions = {}): void {
    const initialMode = getCurrentThemeMode();
    const toggleBtn = document.querySelector<HTMLElement>(toggleSelector) ?? undefined;
    applyTheme(initialMode, toggleBtn);
    bindSystemThemeWatcher(toggleSelector);

    if (bindToggle) {
        bindThemeToggle(toggleBtn);
    }
}

let themeToggleBound = false;

/**
 * Wire a theme toggle control: click cycles `auto` -> `light` -> `dark` -> `auto` with animation.
 * Safe to call multiple times; only the first non-null button is bound.
 */
export function bindThemeToggle(btn: HTMLElement | null = document.getElementById('theme-toggle')): void {
    if (!btn || themeToggleBound) return;
    themeToggleBound = true;

    btn.addEventListener('click', () => {
        const nextMode = getNextThemeMode(getCurrentThemeMode());
        try {
            localStorage.setItem('theme-mode', nextMode);
        } catch {
            // Ignore storage errors in restricted contexts.
        }
        playThemeTransition(nextMode, btn);
    });
}

/**
 * Play the icon spin (and ripple overlay when light/dark appearance changes), then apply the theme mode.
 */
export function playThemeTransition(newMode: ThemeMode | string, btn?: HTMLElement | null): void {
    const normalized = normalizeThemeMode(newMode);
    const nextResolved = resolveTheme(normalized);
    const currentResolved: ResolvedTheme = document.documentElement.classList.contains('dark') ? 'dark' : 'light';
    const appearanceChanged = nextResolved !== currentResolved;

    if (btn) {
        btn.classList.remove('theme-btn--switching');
        void btn.offsetWidth;
        btn.classList.add('theme-btn--switching');
        btn.addEventListener('animationend', () => {
            btn.classList.remove('theme-btn--switching');
        }, {once: true});
    }

    const animDuration = 380;
    if (!appearanceChanged || typeof document.body === 'undefined' || !document.body) {
        setTimeout(() => applyTheme(normalized, btn), Math.round(animDuration * 0.4));
        return;
    }

    const targetColor = nextResolved === 'dark' ? '#000000' : '#f3f4f6';
    syncThemeColorMeta(targetColor);
    const overlay = css(el('div', {class: 'theme-transition-overlay'}), {
        '--theme-transition-color': targetColor,
    }) as HTMLElement;

    if (btn) {
        const rect = btn.getBoundingClientRect();
        css(overlay, {
            '--ripple-x': `${rect.left + rect.width / 2}px`,
            '--ripple-y': `${rect.top + rect.height / 2}px`,
        });
    }

    document.body.append(overlay);
    setTimeout(() => applyTheme(normalized, btn), animDuration * 0.4);
    setTimeout(() => overlay.remove(), animDuration + 50);
}
