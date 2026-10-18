/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from './i18n.js';
import {LocalizedResponseError, localizedResponseError} from './response-errors.js';
import {fetchProto} from './api.js';
import {UserProfileDto, UserProfileDtoData, UserProfilesResponse} from '@renop/proto';
import {el} from '@renop/ui/dom';

export interface UserProfile extends UserProfileDtoData {
    bio?: string;
    email?: string;
    homepage?: string;
    github?: string | { linked?: boolean };

    [key: string]: any;
}

export interface CachedProfile {
    profile: UserProfile;
    expiresAt: number;
}

export interface ProfileBatchItem {
    resolve: (profile: UserProfile) => void;
    reject: (error: Error) => void;
    request: Promise<UserProfile>;
}

export type SettingsSection = 'profile' | 'account' | 'tokens' | 'gpg' | 'quotas' | 'applications';

export type ProfileSection = '' | 'edit' | 'settings' | 'packages' | 'teams' | 'maven' | 'cargo' | 'docker' | 'npm';

export interface ProfileRoute {
    username: string;
    section: ProfileSection;
    settingsSection?: SettingsSection;
}

const PROFILE_CACHE_TTL_MS = 5 * 60 * 1000;
const PROFILE_CACHE_MAX_ENTRIES = 256;
const profileCache = new Map<string, CachedProfile>();
const profileRequests = new Map<string, Promise<UserProfile>>();
const profileBatchQueue = new Map<string, ProfileBatchItem>();
let profileBatchScheduled = false;
let profileCacheGeneration = 0;

/**
 * Store one profile while pruning expired and oldest entries.
 */
export function cacheUserProfile(username: string, profile: UserProfile): void {
    const normalized = String(username || '').trim().toLowerCase();
    if (!normalized || !profile) return;
    const now = Date.now();
    profileCache.delete(normalized);
    for (const [cachedUsername, cached] of profileCache) {
        if (cached.expiresAt <= now) profileCache.delete(cachedUsername);
    }
    if (profileCache.size >= PROFILE_CACHE_MAX_ENTRIES) {
        profileCache.delete(profileCache.keys().next().value!);
    }
    profileCache.set(normalized, {profile, expiresAt: now + PROFILE_CACHE_TTL_MS});
}

/**
 * Fetch one profile without batching, used for route refreshes.
 */
async function fetchUserProfile(username: string): Promise<UserProfile> {
    const {
        response,
        data
    } = await fetchProto(`/api/users/${encodeURIComponent(username)}/profile`, UserProfileDto, {cache: 'no-store'});
    if (!response.ok || !data) {
        throw await localizedResponseError(response, 'profile.loadFailed');
    }
    return data;
}

/**
 * Resolve queued identity components in batches of at most 50 usernames.
 */
async function flushUserProfileBatch(): Promise<void> {
    profileBatchScheduled = false;
    const entries = Array.from(profileBatchQueue.entries());
    profileBatchQueue.clear();
    for (let offset = 0; offset < entries.length; offset += 50) {
        const batch = entries.slice(offset, offset + 50);
        const usernames = batch.map(([username]) => username);
        try {
            const {response, data: payload} = await fetchProto<any>(
                `/api/users/profiles?names=${encodeURIComponent(usernames.join(','))}`,
                UserProfilesResponse,
            );
            if (!response.ok) throw await localizedResponseError(response, 'profile.loadFailed');
            const profileList = ((payload as any)?.profiles || []) as UserProfile[];
            const profiles = new Map(profileList.map((profile: UserProfile) => [profile.username, profile]));
            for (const [username, handlers] of batch) {
                const profile = profiles.get(username);
                if (!profile) {
                    const error = new LocalizedResponseError(t('profile.notFound'), 404);
                    handlers.reject(error);
                    continue;
                }
                handlers.resolve(profile);
            }
        } catch (error: any) {
            for (const [, handlers] of batch) handlers.reject(error);
        }
    }
}

/**
 * Queue one component profile lookup for the current microtask batch.
 */
function queueUserProfile(username: string): Promise<UserProfile> {
    const queued = profileBatchQueue.get(username);
    if (queued) return queued.request;
    let handlers!: { resolve: (p: UserProfile) => void; reject: (err: Error) => void };
    const request = new Promise<UserProfile>((resolve, reject) => {
        handlers = {resolve, reject};
    });
    profileBatchQueue.set(username, {
        resolve: handlers.resolve,
        reject: handlers.reject,
        request,
    });
    if (!profileBatchScheduled) {
        profileBatchScheduled = true;
        queueMicrotask(() => void flushUserProfileBatch());
    }
    return request;
}

/**
 * Read one public profile with bounded shared caching.
 */
export async function getUserProfile(username: string, {refresh = false}: {
    refresh?: boolean
} = {}): Promise<UserProfile> {
    const normalized = String(username || '').trim().toLowerCase();
    if (!normalized) throw new Error(t('profile.notFound'));
    const now = Date.now();
    const cached = profileCache.get(normalized);
    if (!refresh && cached && cached.expiresAt > now) return cached.profile;
    if (cached) profileCache.delete(normalized);
    if (!refresh && profileRequests.has(normalized)) return profileRequests.get(normalized)!;
    const generation = profileCacheGeneration;
    const request = (async (): Promise<UserProfile> => {
        const profile = refresh
            ? await fetchUserProfile(normalized)
            : await queueUserProfile(normalized);
        if (generation === profileCacheGeneration) cacheUserProfile(normalized, profile);
        return profile;
    })();
    profileRequests.set(normalized, request);
    try {
        return await request;
    } finally {
        if (profileRequests.get(normalized) === request) profileRequests.delete(normalized);
    }
}

/** Clear all cached profile payloads when the authenticated account changes. */
export function clearUserProfileCache(): void {
    profileCacheGeneration++;
    profileCache.clear();
    profileRequests.clear();
}

/**
 * Return a public-facing name without exposing the account username.
 */
export function profileDisplayName(profile?: UserProfile | null): string {
    return String(profile?.nickname || '').trim() || t('profile.unnamedUser');
}

/**
 * Return a shared initials fallback for identity avatars.
 */
export function profileAvatarText(profile?: UserProfile | null, length: number = 2): string {
    const boundedLength = Math.max(1, Math.min(2, Math.trunc(Number(length) || 2)));
    return Array.from(profileDisplayName(profile)).slice(0, boundedLength).join('').toUpperCase() || '?';
}

/**
 * Return a same-origin cached avatar URL from a public profile payload.
 */
export function profileAvatarURL(profile?: UserProfile | null): string {
    const value = String(profile?.avatar_url || '').trim();
    if (!value.startsWith('/api/users/')) return '';
    try {
        const url = new URL(value, window.location.origin);
        return url.origin === window.location.origin && url.pathname.startsWith('/api/users/') ? url.href : '';
    } catch {
        return '';
    }
}

/**
 * Render a cached avatar image with the shared initials fallback.
 */
export function renderProfileAvatar(
    element: HTMLElement | null,
    profile?: UserProfile | null,
    {length = 2}: { length?: number } = {},
): void {
    if (!element) return;
    const fallback = profileAvatarText(profile, length);
    const avatarURL = profileAvatarURL(profile);
    if (avatarURL && element.dataset.avatarUrl === avatarURL && element.querySelector('img')) return;
    element.dataset.avatarUrl = avatarURL;
    element.replaceChildren(document.createTextNode(fallback));
    element.classList.toggle('has-profile-avatar', Boolean(avatarURL));
    if (!avatarURL) return;
    element.style.overflow = 'hidden';
    element.style.aspectRatio = '1 / 1';
    element.style.flexShrink = '0';
    element.style.position = 'relative';
    const image = el('img', {
        src: avatarURL,
        alt: '',
        decoding: 'async',
        draggable: false,
        style: 'width: 100%; height: 100%; object-fit: cover; object-position: center; border-radius: inherit; display: block; position: absolute; inset: 0;',
    });
    image.addEventListener('error', () => {
        if (element.dataset.avatarUrl !== avatarURL || !element.contains(image)) return;
        image.remove();
        element.classList.remove('has-profile-avatar');
        element.dataset.avatarUrl = '';
    }, {once: true});
    element.appendChild(image);
}

/**
 * Resolve one username to its nickname-first public label.
 */
export async function resolveUserDisplayName(username: string): Promise<string> {
    try {
        return profileDisplayName(await getUserProfile(username));
    } catch {
        return t('profile.unnamedUser');
    }
}

/**
 * Invalidate cached identity after a profile change.
 */
export function invalidateUserProfiles(...usernames: string[]): void {
    const invalidated: string[] = [];
    for (const username of usernames) {
        const normalized = String(username || '').trim().toLowerCase();
        if (normalized) {
            profileCache.delete(normalized);
            profileRequests.delete(normalized);
            invalidated.push(normalized);
        }
    }
    if (invalidated.length > 0) {
        profileCacheGeneration++;
        window.dispatchEvent(new CustomEvent('userProfilesInvalidated', {detail: {usernames: invalidated}}));
    }
}

/**
 * Publish one authoritative profile update to the shared cache and every mounted identity.
 */
export function syncUserProfile(profile: UserProfile, {oldUsername = ''}: { oldUsername?: string } = {}): void {
    const username = String(profile?.username || '').trim().toLowerCase();
    if (!username) return;
    profileCacheGeneration++;
    profileRequests.delete(username);
    const previous = String(oldUsername || '').trim().toLowerCase();
    if (previous && previous !== username) profileCache.delete(previous);
    cacheUserProfile(username, profile);
    window.dispatchEvent(new CustomEvent('userProfileChanged', {
        detail: {profile, username, oldUsername: previous},
    }));
}

/**
 * Parse a username-based profile route and its optional package section.
 */
const VALID_SETTINGS_SECTIONS: ReadonlySet<string> = new Set([
    'profile',
    'account',
    'tokens',
    'gpg',
    'quotas',
    'applications',
]);

export function profileRouteFromPath(path: string): ProfileRoute | null {
    const cleaned = String(path || '');
    const settingsMatch = /^\/user\/([^/]+)\/settings(?:\/([^/]+))?\/?$/.exec(cleaned);
    if (settingsMatch) {
        try {
            const username = decodeURIComponent(settingsMatch[1]).trim().toLowerCase();
            if (!username) return null;
            const sub = (settingsMatch[2] || 'profile').toLowerCase();
            if (!VALID_SETTINGS_SECTIONS.has(sub)) return null;
            return {username, section: 'settings', settingsSection: sub as SettingsSection};
        } catch {
            return null;
        }
    }
    const match = /^\/user\/([^/]+)(?:\/(edit|packages|teams|maven|cargo|docker|npm))?\/?$/.exec(cleaned);
    if (!match) return null;
    try {
        const username = decodeURIComponent(match[1]).trim().toLowerCase();
        const section = (match[2] || '') as ProfileSection;
        if (!username) return null;
        return section === 'edit'
            ? {username, section, settingsSection: 'profile'}
            : {username, section};
    } catch {
        return null;
    }
}

/**
 * Navigate to a user profile through browser history.
 */
export function navigateToUserProfile(
    username: string,
    section: ProfileSection = '',
    replace: boolean = false,
    settingsSection?: SettingsSection,
): void {
    const normalized = String(username || '').trim().toLowerCase();
    if (!normalized) return;
    let suffix = '';
    if (section === 'settings' || section === 'edit') {
        const sub = settingsSection && VALID_SETTINGS_SECTIONS.has(settingsSection)
            ? settingsSection
            : 'profile';
        suffix = sub === 'profile' ? '/settings' : `/settings/${sub}`;
    } else if (
        section === 'packages' || section === 'teams' ||
        section === 'maven' || section === 'cargo' ||
        section === 'docker' || section === 'npm'
    ) {
        suffix = `/${section}`;
    }
    const path = `/user/${encodeURIComponent(normalized)}${suffix}`;
    if (!replace && window.location.pathname.replace(/\/$/, '') === path) return;
    const currentRoute = profileRouteFromPath(window.location.pathname);
    const returnPath = window.history.state?.renopProfileReturnPath
        || (currentRoute ? '/' : window.location.pathname);
    const state = {
        renopProfileReturnPath: returnPath,
        renopProfileCanGoBack: replace
            ? Boolean(window.history.state?.renopProfileCanGoBack)
            : true,
    };
    if (replace) window.history.replaceState(state, '', path);
    else window.history.pushState(state, '', path);
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/**
 * Navigate to a profile using its current username.
 */
export function navigateToUsernameProfile(username: string, replace: boolean = false): void {
    navigateToUserProfile(username, '', replace);
}
