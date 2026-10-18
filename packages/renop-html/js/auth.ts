/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {ensureLegalConsent} from './legal-consent.js';
import {decodeProtoResponse, fetchProto, getAuthHeaders, postProto, PROTO_CONTENT_TYPE} from './api.js';
import {showAlert} from './alert.js';
import {t} from './i18n.js';
import {updateTabIndicator} from '@renop/ui/tabs';
import {leaveLoginPage, navigateToLogin} from './login-route.js';
import {stopDashboardRefresh} from './dashboard.js';
import {
    EmailLoginConfirmRequest,
    EmailLoginRequest,
    EmailLoginStatusResponse,
    LoginPublicKeyResponse,
    LoginRequest,
    LoginRequestData,
    LogoutResponse,
    MFAChallengeResponse,
    SessionDetails,
    SessionDetailsData,
    StatisticsScopesResponse,
    StatusOk
} from '@renop/proto';
import {passkeyErrorMessage, requestPasskeyAssertion} from './fido-utils.js';
import {showMFALogin} from './mfa-login.js';
import {
    cacheUserProfile,
    clearUserProfileCache,
    getUserProfile,
    profileDisplayName,
    renderProfileAvatar,
    UserProfile
} from './user-profiles.js';
import {LocalizedResponseError, responseErrorMessage} from './response-errors.js';
import {acquireCaptchaProof} from './captcha.js';
import {runButtonAction} from './components/button.js';
import {requestProtectedRouteExit} from './protected-route.js';

const loginBtn = document.getElementById('login-btn') as HTMLElement | null;
const logoutBtn = document.getElementById('logout-btn') as HTMLElement | null;
const userInfo = document.getElementById('user-info') as HTMLElement | null;
const usernameDisplay = document.getElementById('username-display') as HTMLElement | null;
const loginForm = document.getElementById('login-form') as HTMLFormElement | null;
const loginError = document.getElementById('login-error') as HTMLElement | null;
const btnFidoLogin = document.getElementById('btn-fido-login') as HTMLElement | null;
const profileTrigger = document.getElementById('profile-trigger') as HTMLElement | null;

export interface SessionPermission {
    identifier?: string;
    shortcut?: string;
}

export interface SessionRoute {
    path?: string;
    permission?: SessionPermission;
}

export let cachedIsLoggedIn: boolean = false;
export let cachedIsManager: boolean = false;
export let cachedIsModerator: boolean = false;
export let cachedHasStatisticsAccess: boolean = false;
export let cachedUsername: string = '';
export let cachedPermissions: SessionPermission[] = [];
export let cachedRoutes: SessionRoute[] = [];

const MANAGER_PERMISSION_IDS = new Set([
    'manager',
    'm',
    'access-token:manager',
    'admin',
]);
const MANAGER_TAB_IDS = new Set([
    'dashboard',
    'users',
    'repositories',
    'settings',
    'storage',
    'database',
    'network-traffic',
    'traffic-cards',
    'traffic-card-create',
    'traffic-card-status',
    'traffic-logs',
]);

export interface CurrentUserSummary {
    username: string;
    isManager: boolean;
    isModerator: boolean;
    hasStatisticsAccess: boolean;
    isLoggedIn: boolean;
    permissions: SessionPermission[];
}

export function getCurrentUser(): CurrentUserSummary {
    return {
        username: cachedUsername,
        isManager: cachedIsManager,
        isModerator: cachedIsModerator,
        hasStatisticsAccess: cachedHasStatisticsAccess,
        isLoggedIn: cachedIsLoggedIn,
        permissions: cachedPermissions,
    };
}

export function hasPermission(id: string): boolean {
    if (cachedIsManager) return true;
    return cachedPermissions.some((p: SessionPermission) => p?.identifier === id || p?.shortcut === id);
}

/**
 * Whether session permissions include any repository moderation permission.
 */
export function isModeratorFromSession(permissions: Array<SessionPermission | string>): boolean {
    if (!permissions || !permissions.length) return false;
    return permissions.some((p: SessionPermission | string) => {
        if (typeof p === 'string') return p.startsWith('canmoderate:');
        return !!p && (String(p.identifier || '').startsWith('canmoderate:') || String(p.shortcut || '').startsWith('canmoderate:'));
    });
}

/**
 * Whether an application section requires manager privileges.
 */
export function isManagerTab(tabId: string): boolean {
    return MANAGER_TAB_IDS.has(tabId);
}

/**
 * Whether an application section is the detailed statistics workspace.
 */
export function isStatisticsTab(tabId: string): boolean {
    return tabId === 'statistics';
}

/**
 * Whether the active session can view at least one statistics scope.
 */
export function canAccessStatisticsTab(): boolean {
    return cachedIsLoggedIn && (cachedIsManager || cachedIsModerator || cachedHasStatisticsAccess);
}

/** Set by main.js after switchTab is defined — avoids auth↔main import cycle. */
let switchTabHandler: ((tab: string) => any) | null = null;
let navProfileLoadSequence: number = 0;
let logoutPromise = null as Promise<void> | null;
let navProfile: UserProfile | null = null;
let navProfileAnimation: Animation | null = null;

/**
 * Apply a public profile identity to the compact navigation control.
 */
function applyNavProfile(profile: UserProfile | null): void {
    const displayName = profileDisplayName(profile);
    navProfile = profile;
    const previousName = usernameDisplay?.textContent || '';
    const startWidth = profileTrigger?.getBoundingClientRect().width || 0;
    if (usernameDisplay) usernameDisplay.textContent = displayName;
    const avatarDot = document.getElementById('user-avatar-dot');
    renderProfileAvatar(avatarDot, profile, {length: 1});
    if (!profileTrigger || !previousName || previousName === displayName ||
        typeof profileTrigger.animate !== 'function' ||
        window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    const targetWidth = profileTrigger.getBoundingClientRect().width;
    if (Math.abs(startWidth - targetWidth) < 0.5) return;
    navProfileAnimation?.cancel();
    navProfileAnimation = profileTrigger.animate([
        {width: `${startWidth}px`},
        {width: `${targetWidth}px`}
    ], {duration: 280, easing: 'cubic-bezier(0.16, 1, 0.3, 1)'});
    navProfileAnimation.addEventListener('finish', () => {
        navProfileAnimation = null;
    }, {once: true});
}

/**
 * Refresh the signed-in user's nickname without exposing the username in navigation.
 */
async function refreshNavProfile(username: string): Promise<void> {
    const sequence = ++navProfileLoadSequence;
    try {
        const profile = await getUserProfile(username);
        if (sequence === navProfileLoadSequence) applyNavProfile(profile);
    } catch {
        if (sequence === navProfileLoadSequence && !navProfile) applyNavProfile(null);
    }
}

window.addEventListener('userProfileChanged', ((event: CustomEvent): void => {
    const detail = event?.detail;
    const currentUsername = String(localStorage.getItem('username') || '').toLowerCase();
    if (detail?.username !== currentUsername) return;
    navProfileLoadSequence++;
    applyNavProfile(detail.profile);
}) as EventListener);

window.addEventListener('userProfilesInvalidated', ((event: CustomEvent): void => {
    const usernames = event?.detail?.usernames;
    const currentUsername = String(localStorage.getItem('username') || '').toLowerCase();
    if (Array.isArray(usernames) && usernames.includes(currentUsername)) void refreshNavProfile(currentUsername);
}) as EventListener);

window.addEventListener('languageChanged', (): void => {
    if (cachedIsLoggedIn && navProfile) applyNavProfile(navProfile);
});

/**
 * Register the tab-switch callback from main.js (avoids auth↔main import cycle).
 */
export function setSwitchTabHandler(fn: (tab: string) => any): void {
    switchTabHandler = fn;
}

/**
 * Switch to a tab via the registered handler.
 */
function requestSwitchTab(tabId: string): void {
    if (typeof switchTabHandler === 'function') {
        switchTabHandler(tabId);
    }
}

/**
 * Whether session permissions grant management UI / admin APIs.
 */
export function isManagerFromSession(permissions: Array<SessionPermission | string>): boolean {
    if (!permissions || !permissions.length) return false;
    return permissions.some((p: SessionPermission | string) => {
        const id = typeof p === 'string' ? p : p && p.identifier;
        return !!id && MANAGER_PERMISSION_IDS.has(id);
    });
}

/**
 * Decode the first path segment as a repository name.
 */
export function repoNameFromPath(path?: string): string {
    if (!path) return '';
    const parts = String(path).split('/').filter(p => p.length > 0);
    if (parts.length === 0) return '';
    try {
        return decodeURIComponent(parts[0]);
    } catch {
        return parts[0];
    }
}

/**
 * Whether the current session may moderate a repository or all repositories.
 */
export function canModerateRepo(repoName: string = ''): boolean {
    if (!cachedIsLoggedIn) return false;
    if (cachedIsManager) return true;
    if (!repoName) {
        return cachedPermissions.some((p: SessionPermission | string) => {
            const id = typeof p === 'string' ? p : p?.identifier;
            return id === 'canmoderate:*';
        });
    }
    const name = String(repoName).toLowerCase();
    return cachedPermissions.some((p: SessionPermission | string) => {
        const id = typeof p === 'string' ? p : p?.identifier;
        return id === 'canmoderate:*' || id === `canmoderate:${name}`;
    });
}

/**
 * Whether the current session may view full identity details (link, username) for a private profile.
 */
export function canViewIdentityDetails(username: string, repoName: string = ''): boolean {
    if (!cachedIsLoggedIn) return false;
    if (cachedIsManager) return true;
    if (cachedUsername && username && cachedUsername.toLowerCase() === String(username).toLowerCase()) return true;
    return canModerateRepo(repoName);
}

/**
 * Whether the current session may write (PUT/POST/DELETE) to a repository.
 */
export function canUpdateRepo(repoName?: string): boolean {
    if (!cachedIsLoggedIn) return false;
    if (cachedIsManager) return true;
    if (!repoName) return false;

    let name = repoName;
    try {
        name = decodeURIComponent(repoName);
    } catch {
        name = repoName;
    }

    for (const p of cachedPermissions) {
        const id = typeof p === 'string' ? p : p && p.identifier;
        if (!id) continue;
        if (id === 'canupdate:*') return true;
        if (id === `canupdate:${name}`) return true;
    }

    for (const r of cachedRoutes) {
        if (!r) continue;
        const permId = r.permission && r.permission.identifier;
        if (permId !== 'route:write' && permId !== 'w') continue;
        if (r.path === '*' || r.path === name) return true;
    }

    return false;
}

/**
 * Update module-level session caches from login/session payload.
 */
function applySessionCaches(
    isLoggedIn: boolean,
    permissions: SessionPermission[] = [],
    routes: SessionRoute[] = [],
    name: string = ''
): void {
    cachedIsLoggedIn = isLoggedIn;
    cachedPermissions = isLoggedIn && Array.isArray(permissions) ? permissions : [];
    cachedRoutes = isLoggedIn && Array.isArray(routes) ? routes : [];
    cachedIsManager = isLoggedIn && isManagerFromSession(cachedPermissions);
    cachedIsModerator = isLoggedIn && (cachedIsManager || isModeratorFromSession(cachedPermissions));
    cachedHasStatisticsAccess = cachedIsManager || cachedIsModerator;
    cachedUsername = isLoggedIn ? name : '';
}

function syncStatisticsVisibility(): void {
    const visible = canAccessStatisticsTab();
    for (const element of document.querySelectorAll('.statistics-only')) {
        setAuthControlledDisplay(element as HTMLElement, visible);
    }
    window.dispatchEvent(new CustomEvent('statisticsAccessChanged', {detail: {hasAccess: visible}}));
}

/**
 * Refresh whether the current session can view at least one statistics scope (global, moderated repos, owned teams/packages).
 */
export async function refreshStatisticsAccess(): Promise<boolean> {
    if (!cachedIsLoggedIn) {
        cachedHasStatisticsAccess = false;
        syncStatisticsVisibility();
        return false;
    }
    if (cachedIsManager || cachedIsModerator) {
        cachedHasStatisticsAccess = true;
        syncStatisticsVisibility();
        return true;
    }
    try {
        const {response, data} = await fetchProto('/api/statistics/scopes', StatisticsScopesResponse);
        if (response.ok && data) {
            cachedHasStatisticsAccess = Boolean(
                data.can_view_global ||
                (data.repositories && data.repositories.length > 0) ||
                (data.teams && data.teams.length > 0) ||
                (data.packages && data.packages.length > 0)
            );
        } else {
            cachedHasStatisticsAccess = false;
        }
    } catch {
        cachedHasStatisticsAccess = false;
    }
    syncStatisticsVisibility();
    return cachedHasStatisticsAccess;
}

/**
 * Refresh auth-related UI (login/logout controls, manager tabs, avatar) and session caches.
 */
export function updateAuthUI(
    isLoggedIn: boolean,
    name: string = '',
    isManager: boolean = false,
    permissions: SessionPermission[] = [],
    routes: SessionRoute[] = [],
    sessionMeta: SessionDetailsData | null = null
): void {
    applySessionCaches(isLoggedIn, permissions, routes, name);
    if (isLoggedIn && (!permissions || permissions.length === 0) && isManager) {
        cachedIsManager = true;
    }
    isManager = cachedIsManager;

    const avatarDot = document.getElementById('user-avatar-dot');

    if (isLoggedIn) {
        if (loginBtn) loginBtn.style.display = 'none';
        if (userInfo) userInfo.style.display = 'flex';
        if (sessionMeta?.profile?.username) {
            cacheUserProfile(sessionMeta.profile.username, sessionMeta.profile);
            navProfileLoadSequence++;
            applyNavProfile(sessionMeta.profile);
        } else {
            void refreshNavProfile(name);
        }
    } else {
        if (loginBtn) loginBtn.style.display = 'inline-flex';
        if (userInfo) userInfo.style.display = 'none';
        if (usernameDisplay) usernameDisplay.textContent = '';
        if (avatarDot) {
            avatarDot.replaceChildren();
            avatarDot.classList.remove('has-profile-avatar');
            avatarDot.dataset.avatarUrl = '';
        }
        navProfile = null;
        navProfileAnimation?.cancel();
        navProfileAnimation = null;
    }

    for (const element of document.querySelectorAll('.manager-only')) {
        setAuthControlledDisplay(element as HTMLElement, isManager);
    }

    for (const element of document.querySelectorAll('.statistics-only')) {
        setAuthControlledDisplay(element as HTMLElement, canAccessStatisticsTab());
    }

    for (const element of document.querySelectorAll('.user-only')) {
        setAuthControlledDisplay(element as HTMLElement, isLoggedIn);
    }

    window.dispatchEvent(new CustomEvent('statisticsAccessChanged', {detail: {hasAccess: canAccessStatisticsTab()}}));

    const visibleTabs = Array.from(document.querySelectorAll('#tabs .tab')).filter(el => (el as HTMLElement).style.display !== 'none');
    const tabsContainer = document.querySelector('#tabs')?.closest('.tabs-container');
    const tabsEl = document.querySelector('#tabs') as HTMLElement | null;
    if (tabsEl) {
        let indicator = tabsEl.querySelector('.tab-indicator') as HTMLElement | null;
        if (!indicator) {
            indicator = document.createElement('div');
            indicator.className = 'tab-indicator';
            tabsEl.appendChild(indicator);
        }
        if (tabsContainer) {
            if (visibleTabs.length <= 1) {
                tabsContainer.classList.add('single-tab');
                indicator.style.display = 'none';
            } else {
                tabsContainer.classList.remove('single-tab');
                indicator.style.display = 'block';
            }
        }
        updateTabIndicator(tabsEl);
    }

    const currentTabId = (document.querySelector('#tabs .tab.active') as HTMLElement | null)?.dataset.tab || 'overview';
    if (!isLoggedIn || (isManagerTab(currentTabId) && !isManager)) {
        if (isManagerTab(currentTabId)) requestProtectedRouteExit(isLoggedIn ? 403 : 401);
        requestSwitchTab('overview');
    }

    window.dispatchEvent(new CustomEvent('authChanged', {
        detail: {
            isLoggedIn,
            isManager,
            username: name,
            userID: sessionMeta?.user_id || sessionMeta?.profile?.user_id || '',
            locale: typeof sessionMeta?.locale === 'string' ? sessionMeta.locale : '',
            hasLocale: Boolean(sessionMeta && (sessionMeta.user_id || sessionMeta.profile?.user_id)),
            unreadCount: typeof sessionMeta?.unread_count === 'number' || typeof sessionMeta?.unread_count === 'string'
                ? Number(sessionMeta.unread_count)
                : null
        }
    }));
}

/**
 * Preserve the intended layout mode of controls gated by authentication.
 */
function setAuthControlledDisplay(element: HTMLElement, visible: boolean): void {
    element.style.display = visible ? (element.dataset.authDisplay || 'inline-block') : 'none';
}

/**
 * Restore session state from `/api/auth/me` and update the auth UI.
 */
export async function initializeSession(beforePublish: Promise<unknown> = Promise.resolve()): Promise<void> {
    localStorage.removeItem('session-token');
    const wasLoggedIn = !!localStorage.getItem('username');

    try {
        const [{response, data: sessionData}] = await Promise.all([
            fetchProto('/api/auth/me', SessionDetails), beforePublish,
        ]);
        if (response.ok) {
            const permissions = (sessionData && sessionData.permissions) || [];
            const routes = (sessionData && sessionData.routes) || [];
            const isManager = isManagerFromSession(permissions);

            const serverName = sessionData && sessionData.access_token && sessionData.access_token.name
                ? sessionData.access_token.name
                : (localStorage.getItem('username') || '');

            if (serverName) {
                localStorage.setItem('username', serverName);
            }

            updateAuthUI(true, serverName, isManager, permissions, routes, sessionData);
            const path = window.location.pathname.replace(/\/+$/, '') || '/';
            if (path === '/statistics' || path === '/dashboard/statistics') {
                await refreshStatisticsAccess();
            } else {
                void refreshStatisticsAccess();
            }
        } else if (response.status === 401) {
            if (wasLoggedIn) {
                void logout('expired');
            } else {
                updateAuthUI(false);
            }
        } else {
            const username = localStorage.getItem('username') || '';
            updateAuthUI(!!username, username, false);
        }
    } catch (error) {
        console.error('Failed to fetch session:', error);
        updateAuthUI(false);
    }
}

/** Cached login RSA-OAEP public key. */
let cachedLoginCryptoKey: CryptoKey | null = null;

async function getLoginCryptoKey(forceRefresh: boolean = false): Promise<CryptoKey | null> {
    if (cachedLoginCryptoKey && !forceRefresh) return cachedLoginCryptoKey;
    if (typeof window === 'undefined' || !window.crypto || !window.crypto.subtle) return null;
    try {
        const {response, data} = await fetchProto('/api/auth/login/public-key', LoginPublicKeyResponse, {
            cache: 'no-store',
        });
        if (!response.ok || !data?.public_key) {
            cachedLoginCryptoKey = null;
            return null;
        }
        const binary = atob(data.public_key);
        const bytes = new Uint8Array(binary.length);
        for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
        cachedLoginCryptoKey = await window.crypto.subtle.importKey(
            'spki',
            bytes.buffer as ArrayBuffer,
            {name: 'RSA-OAEP', hash: 'SHA-256'},
            false,
            ['encrypt']
        );
        return cachedLoginCryptoKey;
    } catch (e) {
        console.warn('Failed to load login encryption key:', e);
        cachedLoginCryptoKey = null;
        return null;
    }
}

async function encryptLoginPassword(secret: string, forceRefresh: boolean = false): Promise<string | null> {
    const key = await getLoginCryptoKey(forceRefresh);
    if (!key) return null;
    const payload = JSON.stringify({secret, timestamp: Date.now()});
    const encoded = new TextEncoder().encode(payload);
    const encrypted = await window.crypto.subtle.encrypt(
        {name: 'RSA-OAEP'},
        key,
        encoded
    );
    const bytes = new Uint8Array(encrypted);
    let binary = '';
    for (let i = 0; i < bytes.byteLength; i++) binary += String.fromCharCode(bytes[i]);
    return btoa(binary);
}

export async function login(name: string, secret: string): Promise<void> {
    if (!(await ensureLegalConsent('login'))) return;
    if (loginError) loginError.style.display = 'none';

    try {
        const encryptedSecret = await encryptLoginPassword(secret).catch(e => {
            console.warn('Login password encryption failed, falling back:', e);
            return null;
        });
        const req: LoginRequestData = {name};
        if (encryptedSecret) {
            req.encrypted_secret = encryptedSecret;
        } else {
            req.secret = secret;
        }

        let {response, data: sessionData} = await postProto(
            '/api/auth/login',
            LoginRequest,
            req,
            SessionDetails
        );

        if (!response.ok && req.encrypted_secret && response.status === 400) {
            const errClone = response.clone();
            const errText = await errClone.text().catch(() => '');
            if (errText.includes('Invalid encrypted credential') || errText.includes('invalid encrypted login payload') || errText.includes('encrypted login payload expired')) {
                console.warn('Login credential decryption error, refreshing key and retrying...');
                cachedLoginCryptoKey = null;
                const freshEncrypted = await encryptLoginPassword(secret, true).catch(() => null);
                if (freshEncrypted) {
                    req.encrypted_secret = freshEncrypted;
                    delete req.secret;
                } else {
                    delete req.encrypted_secret;
                    req.secret = secret;
                }
                const retried = await postProto(
                    '/api/auth/login',
                    LoginRequest,
                    req,
                    SessionDetails
                );
                response = retried.response;
                sessionData = retried.data;
            }
        }

        if (response.ok) {
            completeLogin(sessionData, name);
        } else if (response.headers.get('X-Renop-Error-Code') === 'MFA_REQUIRED') {
            let challengeStatus = null;
            try {
                challengeStatus = await decodeProtoResponse(response.clone(), MFAChallengeResponse);
            } catch {
                challengeStatus = await response.clone().json().catch(() => null);
            }
            await showMFALogin({status: challengeStatus});
        } else {
            if (loginError) {
                loginError.textContent = await responseErrorMessage(response, 'login.invalidCreds');
                loginError.style.display = 'block';
            }
        }
    } catch (error) {
        console.error('Login error:', error);
        if (loginError) {
            loginError.textContent = t('login.loginError');
            loginError.style.display = 'block';
        }
    }
}

/** Apply one completed browser login, including its optional second-factor step. */
function completeLogin(session: SessionDetailsData | null | undefined, fallback: string = ''): void {
    const name = session?.access_token?.name || fallback;
    const permissions = session?.permissions || [];
    const routes = session?.routes || [];
    localStorage.removeItem('token-name');
    localStorage.removeItem('token-secret');
    localStorage.removeItem('session-token');
    localStorage.setItem('username', name);
    updateAuthUI(true, name, isManagerFromSession(permissions), permissions, routes, session);
    void refreshStatisticsAccess();
    loginForm?.reset();
    showAlert(t('login.welcomeBack', {name: name || ''}), 'success');
    leaveLoginPage();
}

window.addEventListener('mfaLoginCompleted', ((event: CustomEvent): void => completeLogin(event.detail)) as EventListener);

/**
 * End the server session, clear local auth state, and reset UI to the overview tab.
 */
export function logout(reason?: string): Promise<void> {
    requestProtectedRouteExit(reason === 'expired' || reason === 'kicked' ? 401 : 0);
    if (logoutPromise) return logoutPromise;
    logoutPromise = performLogout(reason).finally(() => {
        logoutPromise = null;
    });
    return logoutPromise;
}

/**
 * Complete one server and browser logout operation.
 */
async function performLogout(reason?: string): Promise<void> {
    const wasLoggedIn = !!localStorage.getItem('username');
    let providerRevocationFailed = false;
    try {
        const response = await fetch('/api/auth/logout', {
            method: 'POST',
            credentials: 'include',
            headers: {
                ...getAuthHeaders(),
                'Cache-Control': 'no-store',
            },
        });
        if (response.ok && response.status !== 204 && response.headers.get('Content-Type')?.startsWith(PROTO_CONTENT_TYPE)) {
            const result = await decodeProtoResponse(response, LogoutResponse);
            providerRevocationFailed = ['failed', 'unavailable'].includes(result.provider_status || '');
        }
    } catch (error) {
        console.error('Failed to logout on server:', error);
    }
    localStorage.removeItem('session-token');
    localStorage.removeItem('username');
    localStorage.removeItem('token-name');
    localStorage.removeItem('token-secret');
    document.cookie = 'renop_session=; path=/; max-age=0; expires=Thu, 01 Jan 1970 00:00:00 GMT';
    document.cookie = 'renop_session=; path=/; max-age=0; expires=Thu, 01 Jan 1970 00:00:00 GMT; secure';
    cachedLoginCryptoKey = null;
    navProfileLoadSequence++;
    clearUserProfileCache();
    updateAuthUI(false);

    if (wasLoggedIn && providerRevocationFailed) {
        showAlert(t('oauth.logoutRevokeFailed'), 'error');
    } else if (wasLoggedIn && (reason === 'expired' || reason === 'kicked')) {
        showAlert(t('login.sessionExpired'), 'error');
    } else if (wasLoggedIn && reason !== 'silent' && reason !== 'account_deleted') {
        showAlert(t('login.signedOut'), 'info');
    }

    stopDashboardRefresh();

    requestSwitchTab('overview');
}

let fidoLoginAbort: AbortController | undefined;

/** Cancel unfinished Passkey login when navigating away. */
function cancelFidoLogin(): void {
    fidoLoginAbort?.abort();
}

window.addEventListener('popstate', cancelFidoLogin);
window.addEventListener('pagehide', cancelFidoLogin);

/** Complete one primary Passkey login while its originating page remains active. */
export async function fidoLogin(): Promise<void> {
    cancelFidoLogin();
    if (loginError) loginError.style.display = 'none';

    if (!window.PublicKeyCredential) {
        if (loginError) {
            loginError.textContent = t('login.fidoUnsupported');
            loginError.style.display = 'block';
        }
        return;
    }

    const controller = new AbortController();
    fidoLoginAbort = controller;
    const usernameInput = document.getElementById('username') as HTMLInputElement | null;
    const name = usernameInput ? usernameInput.value.trim() : '';

    try {
        if (!(await ensureLegalConsent('login')) || controller.signal.aborted) return;
        const proof = await acquireCaptchaProof('password_login', controller.signal);
        controller.signal.throwIfAborted();
        const headers: Record<string, string> = {'Content-Type': 'application/json'};
        if (proof) headers['X-Renop-Captcha'] = proof;
        const beginRes = await fetch('/api/auth/fido/login/begin', {
            method: 'POST',
            signal: controller.signal,
            headers,
            body: JSON.stringify({username: name})
        });
        controller.signal.throwIfAborted();

        if (!beginRes.ok) {
            if (loginError) {
                loginError.textContent = await responseErrorMessage(beginRes, 'login.fidoFailed');
                loginError.style.display = 'block';
            }
            return;
        }

        const {session_id, options} = await beginRes.json();
        controller.signal.throwIfAborted();
        if (!options || !options.publicKey) {
            if (loginError) {
                loginError.textContent = t('login.fidoFailed');
                loginError.style.display = 'block';
            }
            return;
        }

        const credentialJSON = await requestPasskeyAssertion(options, {
            signal: controller.signal,
            button: btnFidoLogin || undefined
        });
        controller.signal.throwIfAborted();

        const finishRes = await fetch('/api/auth/fido/login/finish', {
            method: 'POST',
            signal: controller.signal,
            credentials: 'include',
            headers: {
                'Content-Type': 'application/json',
                'Accept': 'application/x-protobuf, application/json'
            },
            body: JSON.stringify({
                session_id,
                credential: credentialJSON
            })
        });

        controller.signal.throwIfAborted();
        if (finishRes.ok) {
            let session: SessionDetailsData | null = null;
            const contentType = finishRes.headers?.get?.('Content-Type') || '';
            if (contentType.includes('application/x-protobuf') && typeof decodeProtoResponse === 'function') {
                session = await decodeProtoResponse(finishRes, SessionDetails);
            } else {
                session = await finishRes.json();
            }
            controller.signal.throwIfAborted();
            completeLogin(session, name);
        } else if (finishRes.headers?.get?.('X-Renop-Error-Code') === 'MFA_REQUIRED') {
            let challengeStatus = null;
            try {
                challengeStatus = await decodeProtoResponse(finishRes.clone(), MFAChallengeResponse);
            } catch {
                challengeStatus = await finishRes.clone().json().catch(() => null);
            }
            await showMFALogin({status: challengeStatus});
        } else {
            if (loginError) {
                loginError.textContent = await responseErrorMessage(finishRes, 'error.invalidFidoCred');
                loginError.style.display = 'block';
            }
        }
    } catch (error: unknown) {
        if (controller.signal.aborted) return;
        if (loginError) {
            loginError.textContent = error instanceof LocalizedResponseError ? error.message : passkeyErrorMessage(error as Error | null);
            loginError.style.display = 'block';
        }
    } finally {
        if (fidoLoginAbort === controller) fidoLoginAbort = undefined;
    }
}

if (loginBtn) {
    loginBtn.addEventListener('click', () => navigateToLogin());
}

if (loginForm) {
    loginForm.addEventListener('submit', (e: Event) => {
        e.preventDefault();
        const usernameEl = document.getElementById('username') as HTMLInputElement | null;
        const passwordEl = document.getElementById('password') as HTMLInputElement | null;
        const name = usernameEl ? usernameEl.value : '';
        const secret = passwordEl ? passwordEl.value : '';
        void runButtonAction(loginForm.querySelector('[type="submit"]') as HTMLElement | null, () => login(name, secret));
    });
}

if (btnFidoLogin) {
    btnFidoLogin.addEventListener('click', (e: MouseEvent) => {
        e.preventDefault();
        void runButtonAction(btnFidoLogin, fidoLogin);
    });
}

if (logoutBtn) {
    logoutBtn.addEventListener('click', () => void logout());
}

const btnSwitchEmailLogin = document.getElementById("btn-switch-email-login") as HTMLElement | null;
const emailLoginForm = document.getElementById("email-login-form") as HTMLFormElement | null;
const emailLoginEmail = document.getElementById("email-login-email") as HTMLInputElement | null;
const emailLoginCode = document.getElementById("email-login-code") as HTMLInputElement | null;
const btnSendEmailCode = document.getElementById("btn-send-email-code") as HTMLButtonElement | null;
const btnSwitchPasswordLogin = document.getElementById("btn-switch-password-login") as HTMLElement | null;
const emailLoginError = document.getElementById("email-login-error") as HTMLElement | null;

export async function initEmailLogin(): Promise<void> {
    if (!btnSwitchEmailLogin) return;
    try {
        const {response, data} = await fetchProto("/api/auth/email-login/status", EmailLoginStatusResponse);
        if (response.ok && data?.enabled) {
            btnSwitchEmailLogin.hidden = false;
        }
    } catch {
        // Leave hidden
    }
}

let emailCodeTimer: ReturnType<typeof setInterval> | null = null;

async function sendEmailLoginCode(): Promise<void> {
    if (!emailLoginEmail) return;
    const email = emailLoginEmail.value.trim();
    if (!email) {
        if (emailLoginError) {
            emailLoginError.textContent = t("login.invalidCreds");
            emailLoginError.style.display = "block";
        }
        return;
    }
    if (emailLoginError) emailLoginError.style.display = "none";
    try {
        const {response} = await postProto(
            "/api/auth/email-login/request",
            EmailLoginRequest,
            {email},
            StatusOk
        );
        if (response.ok) {
            showAlert(t("login.codeSent"), "info");
            let remaining = 60;
            if (btnSendEmailCode) {
                btnSendEmailCode.disabled = true;
                btnSendEmailCode.textContent = `${remaining}s`;
                if (emailCodeTimer) clearInterval(emailCodeTimer);
                emailCodeTimer = setInterval(() => {
                    remaining--;
                    if (remaining <= 0) {
                        if (emailCodeTimer) clearInterval(emailCodeTimer);
                        btnSendEmailCode.disabled = false;
                        btnSendEmailCode.textContent = t("login.sendEmailCode");
                    } else {
                        btnSendEmailCode.textContent = `${remaining}s`;
                    }
                }, 1000);
            }
            emailLoginCode?.focus();
        } else {
            const err = await responseErrorMessage(response, "login.loginError");
            if (emailLoginError) {
                emailLoginError.textContent = err;
                emailLoginError.style.display = "block";
            }
        }
    } catch (e) {
        if (emailLoginError) {
            emailLoginError.textContent = t("login.loginError");
            emailLoginError.style.display = "block";
        }
    }
}

async function emailCodeLogin(email: string, code: string): Promise<void> {
    if (!(await ensureLegalConsent("login"))) return;
    if (emailLoginError) emailLoginError.style.display = "none";
    try {
        const {response, data: sessionData} = await postProto(
            "/api/auth/email-login/confirm",
            EmailLoginConfirmRequest,
            {email, code},
            SessionDetails
        );
        if (response.ok) {
            completeLogin(sessionData, sessionData?.access_token?.name || email);
            if (emailLoginForm) {
                emailLoginForm.reset();
                emailLoginForm.hidden = true;
                if (loginForm) loginForm.hidden = false;
            }
        } else {
            const err = await responseErrorMessage(response, "login.emailCodeInvalid");
            if (emailLoginError) {
                emailLoginError.textContent = err;
                emailLoginError.style.display = "block";
            }
        }
    } catch (err) {
        console.error("Email login error:", err);
        if (emailLoginError) {
            emailLoginError.textContent = t("login.loginError");
            emailLoginError.style.display = "block";
        }
    }
}

if (btnSwitchEmailLogin) {
    if (typeof btnSwitchEmailLogin?.addEventListener === 'function') btnSwitchEmailLogin.addEventListener("click", (e: MouseEvent) => {
        e.preventDefault();
        if (loginForm) loginForm.hidden = true;
        if (emailLoginForm) {
            emailLoginForm.hidden = false;
            if (emailLoginError) emailLoginError.style.display = "none";
            emailLoginEmail?.focus();
        }
    });
}

if (btnSwitchPasswordLogin) {
    if (typeof btnSwitchPasswordLogin?.addEventListener === 'function') btnSwitchPasswordLogin.addEventListener("click", (e: MouseEvent) => {
        e.preventDefault();
        if (emailLoginForm) emailLoginForm.hidden = true;
        if (loginForm) loginForm.hidden = false;
        if (loginError) loginError.style.display = "none";
        document.getElementById("username")?.focus();
    });
}

if (btnSendEmailCode) {
    if (typeof btnSendEmailCode?.addEventListener === 'function') btnSendEmailCode.addEventListener("click", () => {
        void runButtonAction(btnSendEmailCode, sendEmailLoginCode);
    });
}

if (emailLoginForm) {
    if (typeof emailLoginForm?.addEventListener === 'function') emailLoginForm.addEventListener("submit", (e: Event) => {
        e.preventDefault();
        const email = emailLoginEmail ? emailLoginEmail.value.trim() : "";
        const code = emailLoginCode ? emailLoginCode.value.trim() : "";
        void runButtonAction(emailLoginForm.querySelector('[type="submit"]') as HTMLElement | null, () => emailCodeLogin(email, code));
    });
}

void initEmailLogin();
