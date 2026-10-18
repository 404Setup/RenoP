/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

declare global {
    interface Window {
        jsonEditorInstance?: any;
    }
}

import {initializeDemoMode} from './demo-mode.ts';
import {initTheme} from '@renop/ui/theme';
import {handleBackClick, navigateBack} from './back-navigation.ts';
import {
    cachedHasStatisticsAccess,
    cachedIsLoggedIn,
    cachedIsManager,
    canAccessStatisticsTab,
    initializeSession,
    isManagerTab,
    isStatisticsTab,
    refreshStatisticsAccess,
    setSwitchTabHandler,
} from './auth.ts';
import {initI18n, t} from './i18n.ts';
import {installAccountLanguageSync} from './account-language.ts';
import {RenopDialog} from './components.ts';
import {el, onReady, retriggerClass} from '@renop/ui/dom';
import {topOpenModal, updateModalInertState} from '@renop/ui/modal';
import {enableDragToScroll, smoothScrollToTop} from '@renop/ui/scroll';
import {registerTabContainer, scrollTabIntoView, updateTabIndicator} from '@renop/ui/tabs';
import {closeModalWithAnim} from './app-ui.ts';
import {fetchInstanceStatus, startDashboardRefresh, stopDashboardRefresh} from './dashboard.ts';
import {loadStoragePage} from './storage.ts';
import {loadStatisticsPage} from './statistics.ts';
import {loadNetworkTrafficPage, stopNetworkTrafficRefresh} from './network-traffic.ts';
import {
    loadTrafficCardCreatePage,
    loadTrafficCardsPage,
    loadTrafficCardStatusPage,
    loadTrafficLogsPage,
} from './traffic-subpages.ts';
import {
    setSubpageSwitchTabHandler,
    statisticsRouteFromPath,
    trafficSubpageFromPath,
} from './subpage-routes.ts';
import {loadDatabasePage} from './database.ts';
import {initSettings} from './settings.ts';
import {loadOAuthPage} from './oauth-server.ts';
import {oauthRouteFromPath} from './oauth-server-model.ts';
import {initRepositories} from './repositories.ts';
import {fetchTokens} from './users.ts';
import {setupProfile} from './profile.ts';
import {loadDirectory} from './browser.ts';
import {
    loadMavenDomainCenterPage,
    loadPublicMavenDomainPage,
    mavenDomainRouteFromPath,
    openMavenDomainCenter,
    publicMavenDomainRouteFromPath
} from './browser/maven.ts';
import {
    loadPublicSuperTeamPage,
    loadSuperTeamCenterPage,
    openSuperTeamCenter,
    publicSuperTeamRouteFromPath,
    superTeamRouteFromPath
} from './super-teams.ts';
import {loadTicketCenterPage, openTicketCenter, ticketRouteFromPath} from './tickets.ts';
import {initMessageCenter, openMessageCenter} from './messages.ts';
import {initNotificationComposer, openNotificationComposer} from './notification-composer.ts';
import {initializeLegalConsent, legalPageFromPath, loadLegalMetadata, resetLegalConsent} from './legal-consent.ts';
import {initializeLegalPages, updateLegalPage} from './legal-pages.ts';
import {initializeCookieConsent} from './cookie-consent.ts';
import './cargo-messages.ts';
import './docker-messages.ts';
import './maven-messages.ts';
import './npm-messages.ts';
import './team-messages.ts';
import './super-team-messages.ts';
import './updater-messages.ts';
import './ticket-messages.ts';
import {navigateToUserProfile, profileRouteFromPath} from './user-profiles.ts';
import {installBackendAvailabilityMonitor} from './backend-availability.ts';
import {initializeOAuth} from './oauth.ts';
import {updateAccountRecoveryPage} from './account-recovery.ts';
import {refreshRegistrationAvailability, updateRegistrationPage} from './registration.ts';
import {updateMFALoginPage} from './mfa-login.ts';
import {updateLoginApprovalPage} from './login-approval.ts';
import {refreshPasswordRecoveryAvailability, updatePasswordRecoveryPage} from './password-recovery.ts';
import {initConfiguredFont} from './font.ts';
import {protectedRouteDeniedEvent} from './protected-route.ts';
import {accountPageFromPath, isLoginPath, leaveLoginPage, loginReturnTo, navigateToLogin} from './login-route.ts';

// Policy detection can overlap locale loading; service consent remains fail-closed.
void loadLegalMetadata().catch(() => {
});
await initI18n();
initializeLegalConsent();
initializeLegalPages();
initializeCookieConsent();
installAccountLanguageSync();
initConfiguredFont();
const backendAvailability = installBackendAvailabilityMonitor();
document.addEventListener('click', event => {
    const target = event.target as Element | null;
    if (target?.closest?.('a[data-back]')) handleBackClick(event);
});

/**
 * Return the account-center tab represented by a pathname.
 * @param {string} [pathname=window.location.pathname] - Candidate route.
 * @returns {string} Account tab identifier or an empty string.
 */
function accountTabFromPath(pathname = window.location.pathname) {
    if (oauthRouteFromPath(pathname)) return 'oauth-server';
    if (mavenDomainRouteFromPath(pathname)) return 'maven-domains';
    if (superTeamRouteFromPath(pathname)) return 'super-teams';
    if (ticketRouteFromPath(pathname)) return 'tickets';
    return '';
}

/**
 * Report whether a tab is routed through the signed-in account center.
 * @param {string} tabId - Application tab identifier.
 * @returns {boolean} Whether the tab owns an account route.
 */
function isAccountTab(tabId: string): boolean {
    return tabId === 'maven-domains' || tabId === 'super-teams' || tabId === 'tickets' || tabId === 'oauth-server';
}

/**
 * Return the manager tab represented by a pathname.
 * @param {string} [pathname=window.location.pathname] - Candidate route.
 * @returns {string} Manager tab identifier or an empty string.
 */
export function managerTabFromPath(pathname: string = window.location.pathname): string {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (normalized === '/dashboard') return 'dashboard';
    if (normalized === '/dashboard/network') return 'network-traffic';
    if (normalized === '/dashboard/traffic-cards') return 'traffic-cards';
    if (normalized === '/dashboard/traffic-cards/create') return 'traffic-card-create';
    if (normalized === '/dashboard/traffic-cards/status' || normalized.startsWith('/dashboard/traffic-cards/status/')) {
        return 'traffic-card-status';
    }
    if (normalized === '/dashboard/traffic-logs') return 'traffic-logs';
    if (normalized === '/storage') return 'storage';
    if (normalized === '/database') return 'database';
    if (normalized === '/users') return 'users';
    if (normalized === '/repositories') return 'repositories';
    if (normalized === '/settings' || normalized.startsWith('/settings/')) return 'settings';
    return '';
}

/**
 * Return the canonical pathname for a manager tab.
 * @param {string} tabId - Application tab identifier.
 * @returns {string} Canonical pathname or an empty string.
 */
export function managerRouteForTab(tabId: string): string {
    switch (tabId) {
        case 'dashboard':
            return '/dashboard';
        case 'network-traffic':
            return '/dashboard/network';
        case 'traffic-cards':
            return '/dashboard/traffic-cards';
        case 'traffic-card-create':
            return '/dashboard/traffic-cards/create';
        case 'traffic-card-status':
            return '/dashboard/traffic-cards/status';
        case 'traffic-logs':
            return '/dashboard/traffic-logs';
        case 'storage':
            return '/storage';
        case 'database':
            return '/database';
        case 'users':
            return '/users';
        case 'repositories':
            return '/repositories';
        case 'settings':
            return '/settings';
        default:
            return '';
    }
}

window.addEventListener('languageChanged', async () => {
    updateCopyrightFooter();

    const currentTab = legalPageFromPath() ? 'legal' : profileRouteFromPath(window.location.pathname)
        ? 'profile'
        : (publicMavenDomainRouteFromPath() ? 'maven-domain'
            : (publicSuperTeamRouteFromPath() ? 'super-team'
                : (statisticsRouteFromPath(window.location.pathname)
                    || accountTabFromPath()
                    || trafficSubpageFromPath(window.location.pathname)?.tabId
                    || (typeof managerTabFromPath === 'function' ? managerTabFromPath(window.location.pathname) : '')
                    || 'overview')));
    await switchTab(currentTab);

    if (currentTab === 'dashboard') {
        fetchInstanceStatus();
    }

});

(function () {
    const bgUrlMeta = document.querySelector('meta[name="renop-background-url"]');
    const bgUrl = bgUrlMeta ? bgUrlMeta.getAttribute("content") : "";
    if (bgUrl && bgUrl !== "{{RENOP.BACKGROUND_URL}}") {
        const img = new Image();
        img.crossOrigin = "anonymous";
        img.onload = function () {
            document.body.style.backgroundImage = 'url("' + bgUrl.replace(/"/g, '\\"') + '")';
            document.body.style.backgroundSize = 'cover';
            document.body.style.backgroundPosition = 'center';
            document.body.style.backgroundAttachment = 'fixed';

            try {
                const canvas = el('canvas', {width: '32', height: '32'});
                const ctx = canvas.getContext('2d');
                if (!ctx) return;
                ctx.drawImage(img, 0, 0, 32, 32);
                const imageData = ctx.getImageData(0, 0, 32, 32);
                const data = imageData.data;
                let totalLum = 0;
                for (let i = 0; i < data.length; i += 4) {
                    const r = data[i];
                    const g = data[i + 1];
                    const b = data[i + 2];
                    totalLum += 0.299 * r + 0.587 * g + 0.114 * b;
                }
                const avgLum = totalLum / (data.length / 4);
                if (avgLum > 130) {
                    document.documentElement.setAttribute('data-custom-bg', 'light');
                    document.body.classList.add('light-custom-bg');
                } else {
                    document.documentElement.setAttribute('data-custom-bg', 'dark');
                    document.body.classList.remove('light-custom-bg');
                }
            } catch (e) {
                document.documentElement.setAttribute('data-custom-bg', 'custom');
                document.body.classList.add('custom-bg-active');
            }
        };
        img.onerror = function () {
            console.error('Failed to load background image, falling back to default.');
        };
        img.src = bgUrl;
    }

    const storedHash = localStorage.getItem('renop_assets_hash');
    fetch('/api/status/hash')
        .then(res => res.json())
        .then(data => {
            const currentHash = data;
            if (currentHash && storedHash && storedHash !== currentHash) {
                const updateMsg = el('p', {
                    style: {
                        margin: '0',
                        lineHeight: '1.6',
                        fontSize: '0.95rem',
                        color: 'var(--text-color)',
                        textAlign: 'center'
                    }
                }, t('main.updateAvailableDesc'));

                RenopDialog.show({
                    id: 'asset-update-modal',
                    glass: true,
                    maxWidth: '420px',
                    closable: false,
                    centered: true,
                    title: t('main.updateAvailable'),
                    headerStyle: {padding: '1.1rem 1.25rem 0.6rem', textAlign: 'center'},
                    titleStyle: {justifyContent: 'center', textAlign: 'center', width: '100%', fontSize: '1.15rem'},
                    body: updateMsg,
                    bodyStyle: {
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'center',
                        textAlign: 'center',
                        padding: '0.85rem 1.25rem 1.1rem'
                    },
                    footerStyle: {justifyContent: 'center', padding: '0.75rem 1.25rem'},
                    footer: [
                        {
                            text: t('main.forceUpdate'),
                            className: 'pill-btn pill-btn--primary',
                            style: {padding: '0.65rem 2.25rem', fontSize: '0.95rem', minWidth: '150px'},
                            onClick: async () => {
                                if ('caches' in window) {
                                    try {
                                        const cacheNames = await caches.keys();
                                        await Promise.all(cacheNames.map(name => caches.delete(name)));
                                    } catch (e) {
                                    }
                                }
                                if ('serviceWorker' in navigator) {
                                    try {
                                        const registrations = await navigator.serviceWorker.getRegistrations();
                                        for (let r of registrations) {
                                            await r.unregister();
                                        }
                                    } catch (e) {
                                    }
                                }
                                sessionStorage.clear();
                                localStorage.setItem('renop_assets_hash', currentHash);

                                try {
                                    await fetch(window.location.href, {cache: 'reload'});
                                } catch (e) {
                                }

                                const url = new URL(window.location.href);
                                url.searchParams.set('_v', currentHash);
                                url.searchParams.set('_t', Date.now().toString());
                                window.location.href = url.toString();
                            }
                        }
                    ]
                });
            } else if (!storedHash && currentHash) {
                localStorage.setItem('renop_assets_hash', currentHash);
            }
        })
        .catch(e => console.error('Failed to check assets hash', e));
})();

const tabs = document.querySelectorAll('#tabs .tab');
const instanceUrlSpan = document.getElementById('instance-url');
const tabContents = document.querySelectorAll('.tab-content');
const profileMenu = document.getElementById('profile-menu');
const profileMenuWrap = document.getElementById('profile-menu-wrap');
const profileTrigger = document.getElementById('profile-trigger');
let profileMenuAnimation: Animation | undefined;
const submenuAnimations = new WeakMap<HTMLElement, Animation>();

/**
 * Open or close the signed-in account navigation menu.
 * @param {boolean} open - Whether the menu should be visible.
 * @param {boolean} [focusFirst=false] - Focus the first menu item after opening.
 * @returns {void}
 */
function isMenuItemVisible(item: HTMLElement | null): boolean {
    if (!item || item.hidden) return false;
    return item.style.display !== 'none';
}

function setSubmenuOpen(group: HTMLElement, open: boolean, focusFirst: boolean = false, immediate: boolean = false): void {
    const trigger = group.querySelector<HTMLElement>('.nav-profile-menu-group-trigger');
    const submenu = group.querySelector<HTMLElement>('.nav-profile-submenu');
    if (!trigger || !submenu) return;
    if (open && profileMenu) {
        profileMenu.querySelectorAll<HTMLElement>('.nav-profile-menu-group').forEach(other => {
            if (other !== group) setSubmenuOpen(other, false);
        });
    }
    const wasOpen = group.dataset.submenuOpen === 'true';
    const changed = wasOpen !== open || submenu.hidden === open;
    group.dataset.submenuOpen = open ? 'true' : 'false';
    trigger.setAttribute('aria-expanded', open ? 'true' : 'false');

    if (changed) {
        submenuAnimations.get(submenu)?.cancel();
        submenuAnimations.delete(submenu);
        submenu.style.height = '';
        submenu.style.overflow = '';

        const reducedMotion = immediate
            || typeof submenu.animate !== 'function'
            || window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        if (reducedMotion) {
            submenu.hidden = !open;
        } else {
            const wasHidden = submenu.hidden;
            const style = getComputedStyle(submenu);
            const isInline = style.position === 'static';
            submenu.hidden = false;

            let keyframes: Keyframe[];
            if (isInline) {
                const startHeight = wasHidden ? '0px' : `${submenu.getBoundingClientRect().height}px`;
                const endHeight = open ? `${submenu.scrollHeight}px` : '0px';
                submenu.style.overflow = 'hidden';
                keyframes = [
                    {opacity: wasHidden ? 0 : Number(style.opacity || 1), height: startHeight, transform: wasHidden ? 'translateY(-0.25rem)' : style.transform},
                    {opacity: open ? 1 : 0, height: endHeight, transform: open ? 'none' : 'translateY(-0.25rem)'},
                ];
            } else {
                const closedTransform = 'translateX(0.45rem) scale(0.97)';
                const from: Keyframe = wasHidden
                    ? {opacity: 0, transform: closedTransform}
                    : {opacity: Number(style.opacity || 1), transform: style.transform === 'none' ? 'none' : style.transform};
                const to: Keyframe = open
                    ? {opacity: 1, transform: 'none'}
                    : {opacity: 0, transform: closedTransform};
                keyframes = [from, to];
            }

            const animation = submenu.animate(keyframes, {
                duration: isInline ? 180 : 160,
                easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)',
            });
            submenuAnimations.set(submenu, animation);
            animation.onfinish = () => {
                if (submenuAnimations.get(submenu) !== animation) return;
                submenuAnimations.delete(submenu);
                submenu.style.height = '';
                submenu.style.overflow = '';
                submenu.hidden = !open;
            };
        }
    }

    if (open && focusFirst) {
        requestAnimationFrame(() => {
            const first = Array.from(submenu.querySelectorAll<HTMLElement>('.nav-profile-menu-item'))
                .find(isMenuItemVisible);
            first?.focus();
        });
    }
}

function closeAllProfileSubmenus(immediate: boolean = false): void {
    profileMenu?.querySelectorAll<HTMLElement>('.nav-profile-menu-group').forEach(group => {
        setSubmenuOpen(group, false, false, immediate);
    });
}

/**
 * Compute split notification button width so super-admins get a wide ~25%-33% compose zone
 * without clipping the Messages label or unread badge.
 */
function syncProfileMenuSplitWidth(): void {
    const splitRow = document.getElementById('message-center-split-row') as HTMLElement | null;
    const messageBtn = document.getElementById('message-center-btn') as HTMLElement | null;
    const composeBtn = document.getElementById('message-compose-menu-btn') as HTMLElement | null;
    if (!splitRow || !messageBtn) return;
    const canCompose = cachedIsManager && !!composeBtn && isMenuItemVisible(composeBtn);
    splitRow.classList.toggle('is-single-action', !canCompose);
    if (!canCompose || profileMenu?.hidden) return;
    const rowWidth = splitRow.clientWidth;
    if (!rowWidth) return;
    const labelSpan = messageBtn.querySelector<HTMLElement>('[data-i18n="messages.title"]');
    const badge = document.getElementById('message-unread-badge') as HTMLElement | null;
    const badgeWidth = badge && !badge.hidden ? badge.offsetWidth : 0;
    const iconEl = messageBtn.querySelector<HTMLElement>('renop-icon');
    const iconWidth = iconEl ? iconEl.offsetWidth : 16;
    const labelWidth = labelSpan ? labelSpan.scrollWidth : 56;
    const requiredMainWidth = iconWidth + labelWidth + badgeWidth + 38;
    const maxFreeRatio = Math.floor(((rowWidth - requiredMainWidth) / rowWidth) * 100);
    const widthPct = Math.max(25, Math.min(33, maxFreeRatio || 29));
    splitRow.style.setProperty('--nav-split-action-width', `${widthPct}%`);
}

/**
 * Hide empty menu groups/separators and sync the super-admin notification split row.
 */
function syncProfileMenuGroups(): void {
    if (!profileMenu) return;
    profileMenu.querySelectorAll<HTMLElement>('.nav-profile-menu-group').forEach(group => {
        const items = Array.from(group.querySelectorAll<HTMLElement>('.nav-profile-submenu > .nav-profile-menu-item'));
        const hasVisible = items.some(isMenuItemVisible);
        group.hidden = !hasVisible;
        if (!hasVisible) setSubmenuOpen(group, false);
    });
    const children = Array.from(profileMenu.children) as HTMLElement[];
    let prevWasSeparator = true;
    for (const child of children) {
        if (child.classList.contains('nav-profile-menu-separator')) {
            child.hidden = prevWasSeparator;
            prevWasSeparator = true;
        } else if (isMenuItemVisible(child) && !(child.classList.contains('nav-profile-menu-group') && child.hidden)) {
            prevWasSeparator = false;
        }
    }
    syncProfileMenuSplitWidth();
}

/**
 * Show or hide the dropdown menu attached to the signed-in user trigger.
 * @param {boolean} open - Target visibility state.
 * @param {boolean} [focusFirst=false] - Whether to focus the first visible item on open.
 * @returns {void}
 */
function setProfileMenuOpen(open: boolean, focusFirst: boolean = false): void {
    if (!profileMenu || !profileTrigger) return;
    const changed = profileTrigger.getAttribute('aria-expanded') !== String(open);
    profileTrigger.setAttribute('aria-expanded', String(open));
    profileMenu.inert = !open;
    if (!open) closeAllProfileSubmenus();
    if (!open && profileMenu.hidden) return;
    if (open) syncProfileMenuGroups();
    if (changed) {
        const style = getComputedStyle(profileMenu);
        const from = profileMenu.hidden ? {opacity: 0, transform: 'translateY(-0.35rem) scale(0.98)'}
            : {opacity: style.opacity, transform: style.transform};
        profileMenuAnimation?.cancel();
        profileMenu.hidden = false;
        if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) profileMenu.hidden = !open;
        else {
            const animation = profileMenu.animate([from, open ? {opacity: 1, transform: 'none'}
                : {opacity: 0, transform: 'translateY(-0.35rem) scale(0.98)'}], {duration: 160, easing: 'ease-out'});
            profileMenuAnimation = animation;
            animation.onfinish = () => {
                if (profileMenuAnimation !== animation) return;
                profileMenu.hidden = !open;
                profileMenuAnimation = undefined as any;
            };
        }
    }
    if (open) {
        requestAnimationFrame(() => {
            syncProfileMenuSplitWidth();
            if (focusFirst) {
                const topVisible = Array.from(profileMenu.children)
                    .flatMap(node => {
                        if (node.classList.contains('nav-profile-menu-group') && !(node as HTMLElement).hidden) {
                            const trigger = node.querySelector<HTMLElement>('.nav-profile-menu-group-trigger');
                            return trigger ? [trigger] : [];
                        }
                        if (node.classList.contains('nav-profile-menu-split-row')) {
                            return Array.from(node.querySelectorAll<HTMLElement>('.nav-profile-menu-item'));
                        }
                        return node.classList.contains('nav-profile-menu-item') ? [node as HTMLElement] : [];
                    })
                    .find(isMenuItemVisible);
                topVisible?.focus();
            }
        });
    }
}

/**
 * Mark the menu item representing the active application or profile section.
 * @param {string} tabId - Active application section.
 * @returns {void}
 */
function updateProfileMenuSelection(tabId: string): void {
    if (!profileMenu) return;
    const route = profileRouteFromPath(window.location.pathname);
    const isSettingsRoute = route?.section === 'settings' || route?.section === 'edit';
    const effectiveMenuTab = (tabId === 'network-traffic' || tabId.startsWith('traffic-')) ? 'dashboard' : tabId;
    profileMenu.querySelectorAll<HTMLElement>('.nav-profile-menu-item:not(.nav-profile-menu-group-trigger)').forEach(item => {
        const action = item.dataset.profileAction;
        const accountAction = item.dataset.accountAction;
        const menuTab = item.dataset.profileTab;
        const active = (menuTab === effectiveMenuTab && (menuTab !== 'overview' || window.location.pathname === '/'))
            || (tabId === 'profile' && action === 'view' && !isSettingsRoute)
            || (tabId === 'profile' && action === 'settings' && isSettingsRoute)
            || (isAccountTab(tabId) && accountAction === tabId);
        item.classList.toggle('is-active', active);
        if (active) item.setAttribute('aria-current', 'page');
        else item.removeAttribute('aria-current');
    });
    profileMenu.querySelectorAll<HTMLElement>('.nav-profile-menu-group').forEach(group => {
        const trigger = group.querySelector<HTMLElement>('.nav-profile-menu-group-trigger');
        if (!trigger) return;
        const hasActiveChild = !!group.querySelector('.nav-profile-submenu .nav-profile-menu-item.is-active');
        trigger.classList.toggle('is-active', hasActiveChild);
    });
}

/**
 * Reset the browser route and active application view to the home page.
 * @param {{replace?: boolean}} [options={}] - Whether to replace the current history entry.
 * @returns {Promise<void>}
 */
async function navigateHome({replace = false} = {}) {
    if (window.location.pathname !== '/' || window.location.search || window.location.hash) {
        if (replace) window.history.replaceState(null, '', '/');
        else window.history.pushState(null, '', '/');
    }
    await switchTab('overview');
}

window.addEventListener(protectedRouteDeniedEvent, (event: any) => {
    if (event.detail?.status === 401 && accountPageFromPath()) return;
    if (event.detail?.status === 401) navigateToLogin(window.location.pathname, {replace: true});
    else void navigateHome({replace: true});
});

/**
 * Activate a main app tab: update tab UI, show matching content, and run tab-specific init.
 * @param {string} tabId - Tab id (e.g. 'overview', 'dashboard', 'settings').
 * @returns {Promise<void>}
 */
export async function switchTab(tabId: string): Promise<void> {
    window.dispatchEvent(new Event('appNavigation'));
    const accountPage = accountPageFromPath();
    if (accountPage) tabId = accountPage;
    if (legalPageFromPath()) tabId = 'legal';
    const routedAccountTab = accountTabFromPath();
    const routedStatisticsTab = typeof statisticsRouteFromPath === 'function' ? statisticsRouteFromPath(window.location.pathname) : '';
    const routedTrafficSubpage = typeof trafficSubpageFromPath === 'function' ? trafficSubpageFromPath(window.location.pathname) : null;
    const routedManagerTab = (typeof managerTabFromPath === 'function' ? managerTabFromPath(window.location.pathname) : '')
        || routedTrafficSubpage?.tabId || '';
    if (!cachedIsLoggedIn && (isAccountTab(tabId) || routedAccountTab)) {
        navigateToLogin(window.location.pathname, {replace: true});
        return;
    }
    const profileRouteSection = profileRouteFromPath(window.location.pathname)?.section;
    if (!cachedIsLoggedIn && (profileRouteSection === 'edit' || profileRouteSection === 'settings')) {
        navigateToLogin(window.location.pathname, {replace: true});
        return;
    }
    if (!cachedIsLoggedIn && (isManagerTab(tabId) || routedManagerTab)) {
        navigateToLogin(window.location.pathname, {replace: true});
        return;
    }
    if (!cachedIsLoggedIn && (isStatisticsTab(tabId) || routedStatisticsTab)) {
        navigateToLogin(window.location.pathname, {replace: true});
        return;
    }
    if (isManagerTab(tabId) && !cachedIsManager) {
        if (routedManagerTab) {
            void navigateHome({replace: true});
            return;
        }
        tabId = 'overview';
    }
    if (isStatisticsTab(tabId) && !canAccessStatisticsTab()) {
        await refreshStatisticsAccess();
        if (!canAccessStatisticsTab()) {
            if (routedStatisticsTab) {
                void navigateHome({replace: true});
                return;
            }
            tabId = 'overview';
        }
    }
    if (tabId === 'overview' && profileRouteFromPath(window.location.pathname)) {
        tabId = 'profile';
    }
    if (tabId === 'overview' && publicMavenDomainRouteFromPath(window.location.pathname)) {
        tabId = 'maven-domain';
    }
    if (tabId === 'overview' && publicSuperTeamRouteFromPath(window.location.pathname)) {
        tabId = 'super-team';
    }
    if (tabId === 'overview' && accountTabFromPath()) {
        tabId = accountTabFromPath();
    }
    if (tabId === 'overview' && routedStatisticsTab) {
        tabId = routedStatisticsTab;
    }
    if (tabId === 'overview' && routedManagerTab) {
        tabId = routedManagerTab;
    }
    let activeTabElement: HTMLElement | null = null;
    tabs.forEach(el => {
        const tab = el as HTMLElement;
        if (tab.dataset.tab === tabId) {
            tab.classList.add('active');
            activeTabElement = tab;
        } else {
            tab.classList.remove('active');
        }
    });

    if (activeTabElement) scrollTabIntoView(activeTabElement);

    updateTabIndicator(document.querySelector('#tabs'));

    if (window.scrollY > 0) {
        smoothScrollToTop();
    }

    const enteringRegistration = tabId === 'registration' && !document.getElementById('tab-content-registration')?.classList.contains('active');
    const enteringLogin = tabId === 'login' && !document.getElementById('tab-content-login')?.classList.contains('active');
    const enteringLoginApproval = tabId === 'login-approval' && !document.getElementById('tab-content-login-approval')?.classList.contains('active');
    const enteringRecovery = tabId === 'recovery' && !document.getElementById('tab-content-recovery')?.classList.contains('active');
    const enteringPasswordRecovery = tabId === 'password-recovery' && !document.getElementById('tab-content-password-recovery')?.classList.contains('active');
    if (tabId !== 'login') {
        (document.getElementById('login-form') as HTMLFormElement | null)?.reset();
        const errEl = document.getElementById('login-error');
        if (errEl) errEl.style.display = 'none';
    }
    tabContents.forEach(el => {
        const content = el as HTMLElement;
        if (content.id === `tab-content-${tabId}`) {
            content.style.display = 'block';
            content.classList.add('active');
        } else {
            content.style.display = 'none';
            content.classList.remove('active');
        }
    });

    void updateLegalPage(tabId === 'legal');
    void loadOAuthPage(tabId === 'oauth-server');
    if (enteringLogin) (document.getElementById('username') as HTMLElement | null)?.focus({preventScroll: true});
    updateAccountRecoveryPage(tabId === 'recovery', enteringRecovery);
    updateMFALoginPage(tabId === 'login', enteringLogin);
    updateLoginApprovalPage(tabId === 'login-approval', enteringLoginApproval);
    updateRegistrationPage(tabId === 'registration', enteringRegistration);
    if (tabId !== 'login') resetLegalConsent('login');
    if (tabId !== 'registration') resetLegalConsent('registration');
    updatePasswordRecoveryPage(tabId === 'password-recovery', enteringPasswordRecovery);
    if (accountPage) {
        if (tabId === 'login' || tabId === 'password-recovery') void refreshPasswordRecoveryAvailability(false);
        if (tabId === 'login') void refreshRegistrationAvailability(false);
        const returnTo = loginReturnTo();
        const search = returnTo === '/' ? '' : '?return_to=' + encodeURIComponent(returnTo);
        const btnRecover = document.getElementById('btn-recover-account') as HTMLAnchorElement | null;
        if (btnRecover) btnRecover.href = '/account/recovery' + search;
        const regBack = document.getElementById('registration-back-login') as HTMLAnchorElement | null;
        if (regBack) regBack.href = '/account/login' + search;
        document.querySelectorAll<HTMLAnchorElement>('[data-registration-link]').forEach(link => {
            link.href = '/account/register' + search;
        });
        const recBack = document.getElementById('recovery-back-login') as HTMLAnchorElement | null;
        if (recBack) recBack.href = '/account/login' + search;
        const pwBack = document.getElementById('password-reset-back-login') as HTMLAnchorElement | null;
        if (pwBack) pwBack.href = '/account/login' + search;
        const pwRecover = document.getElementById('password-reset-recover-account') as HTMLAnchorElement | null;
        if (pwRecover) pwRecover.href = '/account/recovery' + search;
        document.querySelectorAll<HTMLAnchorElement>('[data-password-reset-link]').forEach(link => {
            link.href = '/account/forgot-password' + search;
        });
    }

    if (tabId === 'dashboard') {
        startDashboardRefresh();
        const content = document.getElementById('tab-content-dashboard');
        if (content) retriggerClass(content, 'is-content-entering');
    } else {
        stopDashboardRefresh();
    }

    if (tabId === 'network-traffic') {
        await loadNetworkTrafficPage();
        const content = document.getElementById('tab-content-network-traffic');
        if (content) retriggerClass(content, 'is-content-entering');
    } else {
        stopNetworkTrafficRefresh();
    }

    if (tabId === 'statistics') {
        await loadStatisticsPage();
        const content = document.getElementById('tab-content-statistics');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'traffic-cards') {
        await loadTrafficCardsPage();
        const content = document.getElementById('tab-content-traffic-cards');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'traffic-card-create') {
        loadTrafficCardCreatePage();
        const content = document.getElementById('tab-content-traffic-card-create');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'traffic-card-status') {
        const subRoute = trafficSubpageFromPath(window.location.pathname);
        await loadTrafficCardStatusPage(subRoute?.tabId === 'traffic-card-status' ? (subRoute.cardId || '') : '');
        const content = document.getElementById('tab-content-traffic-card-status');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'traffic-logs') {
        await loadTrafficLogsPage();
        const content = document.getElementById('tab-content-traffic-logs');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'storage') {
        await loadStoragePage();
        const content = document.getElementById('tab-content-storage');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'database') {
        await loadDatabasePage();
        const content = document.getElementById('tab-content-database');
        if (content) retriggerClass(content, 'is-content-entering');
    }

    if (tabId === 'settings') {
        initSettings();
    } else if (typeof window.jsonEditorInstance !== 'undefined' && window.jsonEditorInstance) {
        window.jsonEditorInstance.destroy();
        window.jsonEditorInstance = null;
    }

    if (tabId === 'repositories') {
        initRepositories();
    }
    if (tabId === 'users') {
        fetchTokens();
    }
    if (tabId === 'profile') {
        await setupProfile(profileRouteFromPath(window.location.pathname));
    }
    if (tabId === 'maven-domains') {
        await loadMavenDomainCenterPage();
    }
    if (tabId === 'maven-domain') {
        await loadPublicMavenDomainPage();
    }
    if (tabId === 'super-teams') {
        await loadSuperTeamCenterPage();
    }
    if (tabId === 'super-team') {
        await loadPublicSuperTeamPage();
    }
    if (tabId === 'tickets') {
        await loadTicketCenterPage();
    }
    if (tabId === 'overview') {
        loadDirectory(window.location.pathname);
    }
    updateProfileMenuSelection(tabId);
}

setSwitchTabHandler(switchTab);
setSubpageSwitchTabHandler(switchTab);

tabs.forEach(el => {
    const tab = el as HTMLElement;
    tab.addEventListener('click', (e) => {
        e.preventDefault();
        if (tab.classList.contains('active')) return;
        const targetTab = tab.dataset.tab || '';
        const managerPath = typeof managerRouteForTab === 'function' ? managerRouteForTab(targetTab) : '';
        if (managerPath) {
            if (window.location.pathname !== managerPath || window.location.search || window.location.hash) {
                window.history.pushState(null, '', managerPath);
            }
        } else if (accountPageFromPath() || legalPageFromPath() || profileRouteFromPath(window.location.pathname) || accountTabFromPath() || (typeof managerTabFromPath === 'function' && managerTabFromPath(window.location.pathname))) {
            window.history.pushState(null, '', '/');
        }
        switchTab(targetTab);
    });
});

window.addEventListener('popstate', () => {
    if (profileRouteFromPath(window.location.pathname)) {
        void switchTab('profile');
        return;
    }
    if (publicMavenDomainRouteFromPath(window.location.pathname)) {
        void switchTab('maven-domain');
        return;
    }
    if (publicSuperTeamRouteFromPath(window.location.pathname)) {
        void switchTab('super-team');
        return;
    }
    const statsTab = statisticsRouteFromPath(window.location.pathname);
    if (statsTab) {
        void switchTab(statsTab);
        return;
    }
    const accountTab = accountTabFromPath();
    if (accountTab) {
        void switchTab(accountTab);
        return;
    }
    const trafficTab = trafficSubpageFromPath(window.location.pathname)?.tabId || '';
    const managerTab = trafficTab || (typeof managerTabFromPath === 'function' ? managerTabFromPath(window.location.pathname) : '');
    if (managerTab) {
        void switchTab(managerTab);
        return;
    }
    void switchTab(accountPageFromPath() || (legalPageFromPath() ? 'legal' : 'overview'));
});

document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
        const m = topOpenModal();
        // Dynamic dialogs own their dismissal and resolve the caller's draft result.
        if (m instanceof RenopDialog) return;
        if (m) {
            const closeBtn = (m.querySelector('.close-btn') || m.querySelector('#user-editor-cancel')) as HTMLElement | null;
            if (closeBtn) {
                closeBtn.click();
            } else {
                closeModalWithAnim(m);
            }
        }
        if (document.activeElement && document.activeElement !== document.body) {
            (document.activeElement as HTMLElement).blur();
        }
    } else if (e.key === 'Tab') {
        const openModal = topOpenModal();
        if (openModal) {
            const focusableElements = openModal.querySelectorAll<HTMLElement>('button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])');
            const focusable = Array.from(focusableElements).filter(el => !(el as any).disabled && el.style.display !== 'none' && el.offsetWidth > 0);

            if (focusable.length === 0) {
                e.preventDefault();
                return;
            }
            const first = focusable[0];
            const last = focusable[focusable.length - 1];

            if (e.shiftKey && document.activeElement === first) {
                e.preventDefault();
                last.focus();
            } else if (!e.shiftKey && document.activeElement === last) {
                e.preventDefault();
                first.focus();
            } else if (!openModal.contains(document.activeElement)) {
                e.preventDefault();
                first.focus();
            }
        }
    }
});

/**
 * Refresh the footer copyright line with the current year range and translated notices.
 * @returns {void}
 */
export function updateCopyrightFooter() {
    const copyrightDiv = document.getElementById('footer-copyright');
    if (copyrightDiv) {
        const currentYear = new Date().getFullYear();
        const yearDisplay = currentYear > 2026 ? `2026 - ${currentYear}` : '2026';
        copyrightDiv.innerHTML = '';
        copyrightDiv.append(
            document.createTextNode(`${yearDisplay} `),
            el('a', {href: 'https://github.com/404Setup/RenoP', target: '_blank'}, 'RenoP'),
            document.createTextNode(`. ${t('footer.allRights')} ${t('footer.licenseNotice')}`)
        );
    }
}

/**
 * Initialize the application shell after the document is ready.
 * @returns {Promise<void>}
 */
async function initializeApplication() {
    window.addEventListener('renop:themechange', (event: Event) => {
        const detail = (event as CustomEvent<{button?: HTMLElement | null; i18nKey?: string}>).detail;
        const btn = detail?.button || document.getElementById('theme-toggle');
        const key = detail?.i18nKey || btn?.getAttribute('data-i18n-title') || '';
        if (!btn || !key) return;
        const translated = t(key);
        if (translated && translated !== key) {
            btn.title = translated;
            btn.setAttribute('aria-label', translated);
        }
    });
    initTheme();
    initMessageCenter();
    initNotificationComposer();

    document.querySelectorAll<HTMLElement>('.snippet-tabs').forEach(enableDragToScroll);
    document.querySelectorAll<HTMLElement>('.snippet-content').forEach(enableDragToScroll);
    document.querySelectorAll<HTMLElement>('#tab-content-users .border-container').forEach(enableDragToScroll);
    document.querySelectorAll<HTMLElement>('#breadcrumb-links, .breadcrumb-trail').forEach(enableDragToScroll);

    if (instanceUrlSpan) {
        instanceUrlSpan.textContent = window.location.origin + '/';
    }

    const _checkModals = () => {
        updateModalInertState();
    };
    const modalObserver = new MutationObserver(_checkModals);
    modalObserver.observe(document.body, {attributes: true, subtree: true, attributeFilter: ['style']});
    modalObserver.observe(document.body, {childList: true, subtree: false});

    updateModalInertState();

    try {
        updateCopyrightFooter();

        const demoReady = initializeDemoMode();
        void initializeOAuth();
        // Fetch the cookie session immediately, publishing only after demo mode is known.
        await initializeSession(demoReady);
        const loginQuery = new URLSearchParams(window.location.search);
        if (isLoginPath() && cachedIsLoggedIn && !loginQuery.has('reauth') && !loginQuery.has('mfa')) leaveLoginPage();

        const mainTabs = document.querySelector('#tabs');
        if (mainTabs) {
            registerTabContainer(mainTabs);
        }

        const profileRoute = profileRouteFromPath(window.location.pathname);
        const accountPage = accountPageFromPath();
        const accountTab = accountTabFromPath();
        const statisticsTab = statisticsRouteFromPath(window.location.pathname);
        const trafficTab = trafficSubpageFromPath(window.location.pathname)?.tabId || '';
        const managerTab = trafficTab || (typeof managerTabFromPath === 'function' ? managerTabFromPath(window.location.pathname) : '');
        let savedTab = accountPage || (profileRoute
            ? 'profile'
            : (statisticsTab || accountTab || managerTab || 'overview'));
        if (!accountPage && ((!profileRoute && !accountTab && !statisticsTab && !cachedIsLoggedIn && !managerTab) ||
            (accountTab && !cachedIsLoggedIn) || (statisticsTab && !cachedIsLoggedIn) || (isManagerTab(savedTab) && !cachedIsManager))) {
            savedTab = 'overview';
        }
        document.getElementById('startup-loading')?.remove();
        await switchTab(savedTab);

        if (profileTrigger && profileMenu && profileMenuWrap) {
            const hoverMedia = window.matchMedia('(hover: hover) and (pointer: fine)');
            profileMenu.querySelectorAll<HTMLElement>('.nav-profile-menu-group').forEach(group => {
                group.addEventListener('mouseenter', () => {
                    if (!hoverMedia.matches || profileMenu.hidden) return;
                    setSubmenuOpen(group, true, false);
                });
                group.addEventListener('mouseleave', () => {
                    if (!hoverMedia.matches) return;
                    setSubmenuOpen(group, false, false);
                });
            });

            profileTrigger.addEventListener('click', event => {
                event.stopPropagation();
                setProfileMenuOpen(profileTrigger.getAttribute('aria-expanded') !== 'true');
            });
            profileTrigger.addEventListener('keydown', event => {
                if (event.key !== 'ArrowDown') return;
                event.preventDefault();
                setProfileMenuOpen(true, true);
            });
            profileMenu.addEventListener('click', async event => {
                const target = event.target as Element | null;
                const trigger = target?.closest('.nav-profile-menu-group-trigger') as HTMLElement | null;
                if (trigger && profileMenu.contains(trigger)) {
                    event.stopPropagation();
                    const group = trigger.closest('.nav-profile-menu-group') as HTMLElement | null;
                    if (group) setSubmenuOpen(group, group.dataset.submenuOpen !== 'true', false);
                    return;
                }
                const item = target?.closest('.nav-profile-menu-item') as HTMLElement | null;
                if (!item || !profileMenu.contains(item)) return;
                setProfileMenuOpen(false);
                const username = localStorage.getItem('username') || '';
                const accountAction = item.dataset.accountAction || '';
                if (accountAction === 'maven-domains') {
                    openMavenDomainCenter();
                    return;
                }
                if (accountAction === 'super-teams') {
                    openSuperTeamCenter();
                    return;
                }
                if (accountAction === 'tickets') {
                    openTicketCenter();
                    return;
                }
                if (accountAction === 'messages') {
                    await openMessageCenter();
                    return;
                }
                if (accountAction === 'compose-notification') {
                    openNotificationComposer();
                    return;
                }
                if (accountAction === 'logout') return;
                if (item.dataset.profileAction) {
                    if (item.dataset.profileAction === 'settings') {
                        navigateToUserProfile(username, 'settings', false, 'profile');
                    } else {
                        navigateToUserProfile(username, '');
                    }
                    return;
                }
                const targetTab = item.dataset.profileTab;
                if (!targetTab) return;
                if (targetTab === 'overview') {
                    await navigateHome();
                    return;
                }
                if (targetTab === 'statistics') {
                    if (!canAccessStatisticsTab()) {
                        await refreshStatisticsAccess();
                        if (!canAccessStatisticsTab()) return;
                    }
                    const statsPath = '/statistics';
                    if (window.location.pathname !== statsPath || window.location.search || window.location.hash) {
                        window.history.pushState(null, '', statsPath);
                    }
                    await switchTab('statistics');
                    return;
                }
                if (!cachedIsManager) return;
                const managerPath = typeof managerRouteForTab === 'function' ? managerRouteForTab(targetTab) : '';
                if (managerPath) {
                    if (window.location.pathname !== managerPath || window.location.search || window.location.hash) {
                        window.history.pushState(null, '', managerPath);
                    }
                } else if (accountPageFromPath() || legalPageFromPath() || profileRouteFromPath(window.location.pathname) || accountTabFromPath() || (typeof managerTabFromPath === 'function' && managerTabFromPath(window.location.pathname))) {
                    window.history.pushState(null, '', '/');
                }
                await switchTab(targetTab);
            });
            profileMenu.addEventListener('keydown', event => {
                const activeEl = document.activeElement as HTMLElement | null;
                const activeSubmenu = activeEl?.closest('.nav-profile-submenu') as HTMLElement | null;
                if (activeSubmenu && profileMenu.contains(activeSubmenu)) {
                    const subItems = Array.from(activeSubmenu.querySelectorAll<HTMLElement>('.nav-profile-menu-item'))
                        .filter(isMenuItemVisible);
                    const subIndex = subItems.indexOf(activeEl as HTMLElement);
                    if (event.key === 'ArrowRight') {
                        event.preventDefault();
                        const group = activeSubmenu.closest('.nav-profile-menu-group') as HTMLElement | null;
                        if (group) {
                            setSubmenuOpen(group, false, false);
                            group.querySelector<HTMLElement>('.nav-profile-menu-group-trigger')?.focus();
                        }
                        return;
                    }
                    if (event.key === 'ArrowDown' || event.key === 'ArrowUp' || event.key === 'Home' || event.key === 'End') {
                        event.preventDefault();
                        if (!subItems.length) return;
                        let targetIdx = 0;
                        if (event.key === 'ArrowDown') targetIdx = (subIndex + 1) % subItems.length;
                        else if (event.key === 'ArrowUp') targetIdx = (subIndex - 1 + subItems.length) % subItems.length;
                        else if (event.key === 'End') targetIdx = subItems.length - 1;
                        subItems[targetIdx].focus();
                        return;
                    }
                }
                const triggerGroup = activeEl?.closest('.nav-profile-menu-group') as HTMLElement | null;
                if (event.key === 'ArrowLeft' && triggerGroup && activeEl?.classList.contains('nav-profile-menu-group-trigger')) {
                    event.preventDefault();
                    setSubmenuOpen(triggerGroup, true, true);
                    return;
                }
                const topItems = Array.from(profileMenu.children)
                    .flatMap(node => {
                        if (node.classList.contains('nav-profile-menu-group')) {
                            if ((node as HTMLElement).hidden) return [];
                            const trigger = node.querySelector<HTMLElement>('.nav-profile-menu-group-trigger');
                            return trigger ? [trigger] : [];
                        }
                        if (node.classList.contains('nav-profile-menu-split-row')) {
                            return Array.from(node.querySelectorAll<HTMLElement>('.nav-profile-menu-item'));
                        }
                        return node.classList.contains('nav-profile-menu-item') ? [node as HTMLElement] : [];
                    })
                    .filter(isMenuItemVisible);
                const currentIndex = activeEl ? topItems.indexOf(activeEl) : -1;
                let nextIndex = -1;
                if (event.key === 'ArrowDown') nextIndex = (currentIndex + 1) % topItems.length;
                else if (event.key === 'ArrowUp') nextIndex = (currentIndex - 1 + topItems.length) % topItems.length;
                else if (event.key === 'Home') nextIndex = 0;
                else if (event.key === 'End') nextIndex = topItems.length - 1;
                else if (event.key === 'Escape') {
                    event.preventDefault();
                    event.stopPropagation();
                    setProfileMenuOpen(false);
                    profileTrigger.focus();
                    return;
                }
                if (nextIndex >= 0 && topItems.length > 0) {
                    event.preventDefault();
                    closeAllProfileSubmenus();
                    topItems[nextIndex].focus();
                }
            });
            document.addEventListener('click', event => {
                const target = event.target as Node | null;
                if (!profileMenuWrap.contains(target)) setProfileMenuOpen(false);
            });
            window.addEventListener('authChanged', event => {
                const customEvent = event as CustomEvent<{ isLoggedIn?: boolean }>;
                if (!customEvent.detail?.isLoggedIn) setProfileMenuOpen(false);
                syncProfileMenuGroups();
            });
            window.addEventListener('statisticsAccessChanged', () => {
                syncProfileMenuGroups();
            });
            window.addEventListener('messageUnreadChanged', () => {
                syncProfileMenuSplitWidth();
            });
            window.addEventListener('resize', () => {
                syncProfileMenuSplitWidth();
            });
            syncProfileMenuGroups();
        }

        const reloadBtn = document.getElementById('reload-btn') as HTMLButtonElement | null;
        if (reloadBtn) {
            reloadBtn.addEventListener('click', async () => {
                reloadBtn.disabled = true;
                if (await backendAvailability.retry()) window.location.reload();
                else reloadBtn.disabled = false;
            });
        }

        const homeLink = document.getElementById('home-link');
        if (homeLink) {
            homeLink.addEventListener('click', event => {
                if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
                event.preventDefault();
                void navigateHome();
            });
        }

        document.getElementById('super-team-home')?.addEventListener('click', () => navigateBack());
        document.getElementById('review-home')?.addEventListener('click', () => navigateBack());

        const headerLogo = document.getElementById('header-logo');
        if (headerLogo) {
            headerLogo.addEventListener('error', function () {
                this.style.display = 'none';
            });
        }


        const icpText = document.getElementById('icp-text');
        const icpContainer = document.getElementById('icp-container');
        if (icpText && icpContainer) {
            const text = icpText.textContent.trim();
            if (text && text !== '{{RENOP.ICP_LICENSE}}') {
                icpContainer.style.display = 'inline';
            }
        }

        const publicSecurityFilingText = document.getElementById('public-security-filing-text');
        const publicSecurityFilingContainer = document.getElementById('public-security-filing-container');
        if (publicSecurityFilingText && publicSecurityFilingContainer) {
            const text = publicSecurityFilingText.textContent.trim();
            if (text && text !== '{{RENOP.PUBLIC_SECURITY_FILING}}') {
                publicSecurityFilingContainer.style.display = 'inline';
            }
        }

    } catch (e) {
    }
}

onReady(initializeApplication);
