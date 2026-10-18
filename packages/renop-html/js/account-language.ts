/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {demoMode} from './demo-mode.js';
import {apiRequest, decodeProtoResponse} from './api.js';
import {
    UpdateUserProfileLocaleRequest,
    UserProfileLocaleResponse,
    type UserProfileLocaleResponseData
} from '@renop/proto';
import {getAvailableLanguages, getLanguage, setLanguage, t} from './i18n.js';
import {showAlert} from './alert.js';

const endpoint = '/api/auth/profile/locale';
const pendingKey = 'renop_account_language_pending';

export interface AccountLanguageState {
    username: string;
    userID?: string;
    controller: AbortController;
    ready: boolean;
    pending: string;
    saved?: string;
    saving?: boolean;
    saveFailed?: boolean;
    loading?: boolean;
    loadFailed?: boolean;
}

export interface AccountLanguagePendingStorage {
    user_id: string;
    locale: string;
}

export interface AccountLanguageEventDetail {
    isLoggedIn?: boolean;
    username?: string;
    hasLocale?: boolean;
    userID?: string;
    locale?: string;
    source?: string;
    lang?: string;
}

export interface AccountLocalePayload {
    user_id: string;
    username: string;
    locale: string;
}

/** Restore each signed-in account's language and serialize subsequent preference writes. */
export function installAccountLanguageSync(): void {
    let active: AccountLanguageState | null = null;

    /** Preserve a single unfinished choice across reloads without applying it to another account. */
    function remember(state: AccountLanguageState, language: string): void {
        state.pending = language;
        if (state.userID) {
            const entry: AccountLanguagePendingStorage = {user_id: state.userID, locale: language};
            localStorage.setItem(pendingKey, JSON.stringify(entry));
        }
    }

    /** A completed request must not discard a newer choice from another tab. */
    function forget(state: AccountLanguageState, language: string): void {
        const stored = localStorage.getItem(pendingKey);
        const expected: AccountLanguagePendingStorage = {user_id: state.userID || '', locale: language};
        if (stored === JSON.stringify(expected)) {
            localStorage.removeItem(pendingKey);
        }
    }

    /** Save the newest choice after an older request completes. */
    async function save(state: AccountLanguageState): Promise<void> {
        if (active !== state || !state.ready || state.saving || !state.pending) return;
        if (state.pending === state.saved) {
            forget(state, state.pending);
            state.pending = '';
            return;
        }
        const language = state.pending;
        state.saving = true;
        try {
            const bodyBytes = UpdateUserProfileLocaleRequest.encode({
                user_id: state.userID || '',
                locale: language
            }).finish();
            const body: BodyInit = (bodyBytes.buffer.slice(bodyBytes.byteOffset, bodyBytes.byteOffset + bodyBytes.byteLength) as ArrayBuffer);
            const response = await apiRequest(endpoint, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/x-protobuf',
                    'Accept': 'application/x-protobuf'
                },
                body,
                keepalive: true,
                signal: AbortSignal.any([state.controller.signal, AbortSignal.timeout(10000)]),
            });
            if (!response.ok) throw new Error('Account language update failed');
            if (active !== state) return;
            state.saved = language;
            state.saveFailed = false;
            if (state.pending === language) {
                state.pending = '';
                forget(state, language);
            }
        } catch {
            if (active === state && !state.saveFailed) {
                state.saveFailed = true;
                showAlert(t('profile.languageSaveFailed'), 'error');
            }
        } finally {
            state.saving = false;
            if (active === state && state.pending && state.pending !== language) void save(state);
        }
    }

    /** Account hydration must not overwrite a newer selection or an unfinished local write. */
    async function hydrate(state: AccountLanguageState, initialData: AccountLocalePayload | null = null): Promise<void> {
        if (active !== state || state.loading) return;
        state.loading = true;
        const revision = getLanguage().revision;
        try {
            let data: UserProfileLocaleResponseData | null = initialData;
            if (!data) {
                const response = await apiRequest(endpoint, {
                    headers: {'Accept': 'application/x-protobuf'},
                    signal: AbortSignal.any([state.controller.signal, AbortSignal.timeout(10000)])
                });
                if (!response.ok) throw new Error('Account language lookup failed');
                data = await decodeProtoResponse(response, UserProfileLocaleResponse);
            }
            if (active !== state || !data) return;
            if (data.username !== state.username) throw new Error('Active account changed');
            if (typeof data.user_id !== 'string' || !data.user_id || data.user_id.length > 64) throw new Error('Invalid account identity');
            if (data.locale !== '' && !getAvailableLanguages().includes(data.locale || '')) throw new Error('Invalid account language');
            state.userID = data.user_id;
            if (state.pending) remember(state, state.pending);
            else {
                try {
                    const rawStorage = localStorage.getItem(pendingKey);
                    const parsed = rawStorage ? (JSON.parse(rawStorage) as AccountLanguagePendingStorage) : null;
                    if (parsed?.user_id === state.userID && getAvailableLanguages().includes(parsed.locale)) {
                        state.pending = parsed.locale;
                    }
                } catch {
                    localStorage.removeItem(pendingKey);
                }
            }
            state.saved = data.locale || '';
            state.ready = true;
            state.loadFailed = false;
            if (state.pending) {
                if (getLanguage().revision === revision && getLanguage().current !== state.pending) {
                    await setLanguage(state.pending, 'account', state.controller.signal);
                }
                void save(state);
            } else if (getLanguage().revision === revision) {
                if (data.locale) {
                    if (getLanguage().current !== data.locale) {
                        await setLanguage(data.locale, 'account', state.controller.signal);
                    }
                } else {
                    remember(state, getLanguage().current);
                    void save(state);
                }
            }
        } catch {
            if (active === state && !state.loadFailed) {
                state.loadFailed = true;
                showAlert(t('profile.languageLoadFailed'), 'error');
            }
        } finally {
            state.loading = false;
        }
    }

    window.addEventListener('authChanged', (event: Event) => {
        const customEvent = event as CustomEvent<AccountLanguageEventDetail>;
        if (demoMode.enabled) {
            active?.controller.abort();
            active = null;
            return;
        }
        const username = customEvent.detail?.isLoggedIn ? (customEvent.detail.username || '') : '';
        if (active?.username === username) return;
        active?.controller.abort();
        active = null;
        if (!username) return;
        const state: AccountLanguageState = {username, controller: new AbortController(), ready: false, pending: ''};
        active = state;
        const initialData = customEvent.detail?.hasLocale && typeof customEvent.detail?.userID === 'string' && customEvent.detail.userID
            ? {username, user_id: customEvent.detail.userID, locale: String(customEvent.detail.locale || '')}
            : null;
        void hydrate(state, initialData);
    });
    window.addEventListener('languageChanged', (event: Event) => {
        const customEvent = event as CustomEvent<AccountLanguageEventDetail>;
        if (!active || customEvent.detail?.source !== 'user-set') return;
        remember(active, customEvent.detail.lang || '');
        void save(active);
    });
    const retry = (): void => {
        if (active?.ready) void save(active);
        else if (active) void hydrate(active);
    };
    window.addEventListener('online', retry);
    window.addEventListener('pageshow', retry);
    document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') retry();
    });
}
