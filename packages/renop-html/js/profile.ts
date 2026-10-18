/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {fetchProto, putProto} from './api.ts';
import {createTicketReportButton} from './ticket-report.ts';
import {createProfileBanAction} from './users/profile-ban.ts';
import {showAlert, showConfirm} from './alert.ts';
import {t} from './i18n.ts';
import {byId, el} from '@renop/ui/dom';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {createLoadingState} from '@renop/ui/loading';
import {createActionButton, createFieldRow, createIcon, createToggle, runButtonAction} from './components.ts';
import {attachPasswordStrength, confirmWeakPasswordIfNeeded, getPasswordLengthError} from './password-strength.ts';
import {openSessionsDialog} from './sessions.ts';
import {openLoginSecurity} from './login-security.ts';
import {cachedHasStatisticsAccess, cachedIsManager} from './auth.ts';
import {
    UpdateProfilePrivacyRequest,
    UpdateUserProfileRequest,
    UserPackageMembershipsResponse,
    UserProfileDto,
    UserProfileLinks,
    UserSuperTeamsResponse
} from '@renop/proto';
import {navigateToStatistics} from './subpage-routes.js';
import {loadOAuthPage} from './oauth-server.js';
import {closeModalWithAnim} from './app-ui.ts';
import {openAuditLogsDialog} from './audit.ts';
import {formatTimestamp} from './time.ts';
import {getRepositoryFormat} from './repository-formats.ts';
import {refreshOAuthProfile} from './oauth.ts';
import {refreshAccountSecurity} from './account-security.ts';
import {changeProfilePassword} from './password-change.ts';
import './account-retirement.ts';
import {mountInlineAPITokenManager} from './api-tokens.ts';
import {createProfileSuperTeamLimits, type SuperTeamLimits} from './super-teams.ts';
import {createPublicationQuotaPanel, openPublicationQuotaDialog} from './publication-quota.ts';
import {openTrafficQuotaDialog, refreshProfileTrafficQuota} from './traffic-quota.js';
import {openResetCards} from './traffic-tools.ts';
import {createProfileAvatarEditor} from './profile-avatar.ts';
import {
    createPublicProfileLinks,
    createPublicProfileLinksEditor,
    createSuperTeamPublicLink,
    packageResourceTarget
} from './profile-links.ts';
import {
    caughtErrorMessage,
    LocalizedResponseError,
    localizedResponseError,
    responseErrorMessage
} from './response-errors.ts';
import {collapseElement, expandElement, morphElementHeight} from '@renop/ui/height-anim';
import {
    getUserProfile,
    navigateToUserProfile,
    profileDisplayName,
    profileRouteFromPath,
    renderProfileAvatar,
    syncUserProfile,
} from './user-profiles.ts';

import type {
    FidoDevice,
    GPGKey,
    GPGRelease,
    GPGReleaseView,
    ParsedProfileRoute,
    ProfileMembership,
    ProfileSection,
    ProfileSuperTeamItem,
    SettingsSection,
    UserProfileData
} from './profile/types.ts';
import {
    buildProfileGPGKeysBody,
    buildProfileGPGReleasesBody,
    formatGPGDate,
    loadProfileGPGKeys,
    openProfileGPGDialog,
    openProfileGPGReleasesDialog
} from './profile/gpg.ts';
import {addFidoDevice, bumpProfileFidoLoadSeq, cancelFidoRegistration, loadProfileFidoDevices} from './profile/fido.ts';

export type {
    FidoDevice,
    GPGKey,
    GPGRelease,
    GPGReleaseView,
    ParsedProfileRoute,
    ProfileMembership,
    ProfileSection,
    ProfileSuperTeamItem,
    SettingsSection,
    UserProfileData
};

// GPG releases query: if (view.username) query.set('username', view.username);
export {
    formatGPGDate,
    loadProfileGPGKeys,
    openProfileGPGDialog,
    openProfileGPGReleasesDialog,
    addFidoDevice,
    loadProfileFidoDevices,
    cancelFidoRegistration
};
let profilePageLoadSeq = 0;
let displayedProfile: UserProfileData | null = null;
let stopInlineGPGReleases: (() => void) | null = null;
let activeSettingsSection: SettingsSection = 'profile';
let builtIdentityForUser = '';

function animatePanelSwap(panel: HTMLElement | null): void {
    if (!panel || typeof panel.animate !== 'function') return;
    if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    panel.animate(
        [{opacity: 0, transform: 'translateY(8px)'}, {opacity: 1, transform: 'none'}],
        {duration: 220, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)'}
    );
}

window.addEventListener('appNavigation', () => {
    stopInlineGPGReleases?.();
    stopInlineGPGReleases = null;
});
window.addEventListener('userProfileChanged', (event: Event) => {
    const custom = event as CustomEvent<{ profile?: UserProfileData }>;
    const updated = custom.detail?.profile;
    if (updated?.user_id && updated.user_id === displayedProfile?.user_id) displayedProfile.links = updated.links;
});
window.addEventListener('authChanged', () => {
    stopInlineGPGReleases?.();
    stopInlineGPGReleases = null;
    displayedProfile = null;
});
window.addEventListener('languageChanged', () => {
    if (!displayedProfile) return;
    const targetRoute = profileRouteFromPath(window.location?.pathname) as ParsedProfileRoute | null;
    if (!targetRoute) return;
    if (targetRoute.section === 'maven' || targetRoute.section === 'cargo' ||
        targetRoute.section === 'docker' || targetRoute.section === 'npm') {
        void renderProfileMemberships(displayedProfile, targetRoute.section, profilePageLoadSeq);
    } else if ((targetRoute.section === 'settings' || targetRoute.section === 'edit') &&
        (displayedProfile.own_profile || displayedProfile.administrator_view)) {
        builtIdentityForUser = '';
        showProfileEdit(displayedProfile, targetRoute.settingsSection || activeSettingsSection);
    } else if (targetRoute.section === 'packages' || targetRoute.section === 'teams') {
        renderPublicProfile(displayedProfile, targetRoute.section);
    } else {
        renderPublicProfile(displayedProfile, 'overview');
    }
});


/**
 * Format the account creation timestamp for the current locale.
 */
function formatProfileCreatedAt(value?: string): string {
    return formatTimestamp(value, {dateOnly: true, fallback: t('common.unknown')});
}

/**
 * Update the account heading shown above the profile editor.
 */
function updateProfileEditHeading(profile: UserProfileData): void {
    const editView = byId('profile-edit-view');
    if (!editView) return;
    const avatar = byId('profile-avatar-initials');
    const heading = byId('profile-display-name');
    const subtitle = editView.querySelector('.profile-hero-sub');
    renderProfileAvatar(avatar, profile, {length: 1});
    const settingsLabel = t('profile.accountSettings') || 'Account settings';
    if (heading) heading.textContent = `${profileDisplayName(profile)} · ${settingsLabel}`;
    if (subtitle) subtitle.textContent = `@${profile.username} · ${t('profile.subtitle') || t('profile.editSubtitle')}`;
    const publicBtn = byId('profile-go-public-btn') as HTMLButtonElement | null;
    if (publicBtn) {
        publicBtn.textContent = profile.own_profile
            ? (t('profile.viewPublicProfile') || 'Go to your personal profile')
            : (t('profile.viewUserProfile') || 'Go to user profile');
        publicBtn.onclick = () => navigateToUserProfile(profile.username, '');
    }
}

/**
 * Format the username-change allowance displayed in the identity editor.
 */
function profileRenameHint(profile: UserProfileData): string {
    const remaining = Number(profile.username_changes_remaining || 0);
    const resetAt = Number(profile.username_change_window_resets_at || 0);
    return remaining > 0
        ? t('profile.renameRemaining', {count: remaining})
        : t('profile.renameUnavailable', {
            date: formatTimestamp(resetAt, {fallback: t('profile.later')})
        });
}

/**
 * Leave the profile route while preserving normal browser history.
 */
function leaveUserProfileRoute(): void {
    const route = profileRouteFromPath(window.location.pathname) as ParsedProfileRoute | null;
    const activeView = document.querySelector('#tab-content-profile .profile-route-view:not([hidden])');
    const executeLeave = () => {
        if (window.history.state?.renopProfileCanGoBack) {
            window.history.back();
            return;
        }
        if (route?.section) {
            window.history.replaceState({
                renopProfileReturnPath: '/',
                renopProfileCanGoBack: false
            }, '', `/user/${encodeURIComponent(route.username)}`);
        } else {
            window.history.replaceState(null, '', window.history.state?.renopProfileReturnPath || '/');
        }
        window.dispatchEvent(new PopStateEvent('popstate'));
    };
    if (activeView && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        activeView.classList.add('is-leaving');
        setTimeout(() => {
            activeView.classList.remove('is-leaving');
            executeLeave();
        }, 180);
        return;
    }
    executeLeave();
}

/**
 * Navigate from a profile membership row into the repository browser.
 */
function openProfilePackage(event: MouseEvent): void {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    const path = new URL((event.currentTarget as HTMLAnchorElement).href).pathname;
    window.history.pushState(null, '', path);
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/**
 * Format a package-team role without hiding its numeric level.
 */
function profileMembershipRole(format: string, level?: number | string): string {
    const numericLevel = Math.max(0, Number(level) || 0);
    const key = format === 'npm' ? `npm.level${numericLevel}` : `${format}.permissionL${numericLevel}`;
    const label = t(key);
    if (!label || label === key) return `L${numericLevel}`;
    const wrapped = new RegExp(`^L${numericLevel}\\s*[（(](.*)[）)]$`).exec(label);
    return `L${numericLevel} · ${wrapped ? wrapped[1] : label}`;
}

/**
 * Render a username-scoped package membership list.
 */
async function renderProfileMemberships(profile: UserProfileData, format: 'maven' | 'cargo' | 'docker' | 'npm', sequence: number): Promise<void> {
    const publicView = byId('profile-public-view');
    if (!publicView) return;
    const displayName = profileDisplayName(profile);
    const publicAvatar = el('div', {class: 'profile-public-avatar', 'aria-hidden': 'true'});
    renderProfileAvatar(publicAvatar, profile, {length: 1});
    const titleKey = `profile.${format}MembershipsTitle`;
    const list = el('div', {class: 'profile-membership-list'},
        createLoadingState(t('common.loading'), 'profile-route-loading')
    );
    publicView.replaceChildren(
        el('button', {type: 'button', class: 'profile-route-back', onclick: leaveUserProfileRoute},
            createIcon('chevronLeft'), el('span', {}, t('profile.backToProfile'))),
        el('section', {class: 'profile-memberships-card'},
            el('header', {class: 'profile-memberships-header'},
                el('span', {class: `profile-memberships-icon is-${format}`, 'aria-hidden': 'true'},
                    createIcon(getRepositoryFormat(format).icon || 'repositoryFiles')),
                el('div', {},
                    el('h2', {}, t(titleKey, {name: displayName})),
                    el('p', {}, `@${profile.username}`)
                )
            ),
            list
        )
    );
    try {
        const {response, data: payload} = await fetchProto(
            `/api/users/${encodeURIComponent(profile.username)}/memberships?format=${encodeURIComponent(format)}`,
            UserPackageMembershipsResponse
        );
        if (sequence !== profilePageLoadSeq) return;
        if (!response.ok || !payload) throw await localizedResponseError(response, 'profile.membershipsLoadFailed');
        const memberships = Array.isArray(payload.memberships) ? (payload.memberships as ProfileMembership[]) : [];
        await morphElementHeight(list, () => {
            list.replaceChildren();
            if (memberships.length === 0) {
                list.appendChild(el('div', {class: 'profile-memberships-empty'}, t('profile.membershipsEmpty')));
                return;
            }
            memberships.forEach(membership => {
                const link = el('a', {
                        class: 'profile-membership-row',
                        href: packageResourceTarget(membership)
                    },
                    el('span', {class: 'profile-membership-main'},
                        el('strong', {}, String(membership.name || '')),
                        el('span', {}, membership.description || (format === 'maven'
                            ? t('maven.domainScopeGlobal') : membership.repository))
                    ),
                    el('span', {class: 'profile-membership-meta'},
                        membership.repository
                            ? el('span', {class: 'profile-membership-repository'}, membership.repository)
                            : null,
                        el('span', {class: 'profile-membership-role'},
                            profileMembershipRole(format, membership.permission_level)),
                        createIcon('chevron')
                    )) as HTMLAnchorElement;
                link.addEventListener('click', openProfilePackage);
                list.appendChild(link);
            });
        }, {duration: 280});
    } catch (error) {
        if (sequence !== profilePageLoadSeq) return;
        console.error('Failed to load profile memberships', error);
        await morphElementHeight(list, () => {
            list.replaceChildren(el('div', {class: 'profile-memberships-empty is-error'},
                t('profile.membershipsLoadFailed')));
        }, {duration: 240});
    }
}

/**
 * Format one global-team membership role.
 */
function profileSuperTeamRole(level?: number | string): string {
    const bounded = Math.max(1, Math.min(4, Number(level) || 1));
    return `T${bounded} · ${t(`superTeam.roleT${bounded}`)}`;
}

/**
 * Load one bounded global-team page into a public user profile.
 */
async function loadProfileSuperTeams(profile: UserProfileData, section: HTMLElement, sequence: number, offset: number = 0): Promise<void> {
    const pageSize = 12;
    const list = section.querySelector('.profile-super-team-list') as HTMLElement | null;
    if (!list) return;
    const requestSequence = (Number(section.dataset.loadSequence) || 0) + 1;
    section.dataset.loadSequence = String(requestSequence);
    try {
        const {response, data: payload} = await fetchProto(
            `/api/users/${encodeURIComponent(profile.username)}/super-teams?limit=${pageSize}&offset=${offset}`,
            UserSuperTeamsResponse
        );
        if (sequence !== profilePageLoadSeq || !section.isConnected ||
            section.dataset.loadSequence !== String(requestSequence)) return;
        if (!response.ok || !payload) throw await localizedResponseError(response, 'superTeam.profileTeamsLoadFailed');
        const teams = Array.isArray(payload.teams) ? (payload.teams as ProfileSuperTeamItem[]) : [];
        const total = Math.max(0, Number(payload.total) || 0);
        if (total === 0) {
            if (section.dataset.keepEmpty === 'true') {
                section.querySelector('.profile-super-team-pager')?.replaceChildren();
                await morphElementHeight(list, () => list.replaceChildren(
                    el('div', {class: 'profile-memberships-empty'}, t('profile.teamsEmpty'))
                ), {duration: 240});
                return;
            }
            section.remove();
            return;
        }
        const currentOffset = offset >= total ? Math.max(0, Math.floor((total - 1) / pageSize) * pageSize) : offset;
        if (currentOffset !== offset) {
            await loadProfileSuperTeams(profile, section, sequence, currentOffset);
            return;
        }
        await morphElementHeight(list, () => list.replaceChildren(...teams.map(team =>
            el('div', {class: 'profile-super-team-row'},
                el('span', {class: 'profile-super-team-icon', 'aria-hidden': 'true'}, createIcon('identity')),
                el('span', {class: 'profile-super-team-main'},
                    el('strong', {}, team.name || team.prefix),
                    el('span', {}, team.description || t('superTeam.noDescription'))
                ),
                el('span', {class: 'profile-super-team-meta'},
                    el('span', {class: 'super-team-role-badge'}, profileSuperTeamRole(team.level)),
                    team.visible === false
                        ? el('span', {class: 'super-team-visibility-badge'}, t('superTeam.membershipHidden'))
                        : null,
                    createSuperTeamPublicLink(team.prefix)
                )
            ))), {duration: 260});
        const page = Math.floor(currentOffset / pageSize);
        const pages = Math.max(1, Math.ceil(total / pageSize));
        const pager = section.querySelector('.profile-super-team-pager');
        if (!pager) return;
        pager.replaceChildren();
        if (pages > 1) {
            const summary = t('superTeam.pageSummary', {page: page + 1, pages, total});
            pager.append(
                el('button', {
                    type: 'button', class: 'renop-pagination-btn', disabled: page === 0,
                    onclick: () => void loadProfileSuperTeams(profile, section, sequence,
                        Math.max(0, currentOffset - pageSize))
                }, t('common.prev')),
                el('span', {class: 'renop-pagination-summary'}, summary),
                el('button', {
                    type: 'button', class: 'renop-pagination-btn', disabled: page >= pages - 1,
                    onclick: () => void loadProfileSuperTeams(profile, section, sequence, currentOffset + pageSize)
                }, t('common.next'))
            );
            pager.setAttribute('aria-label', summary);
        }
    } catch (error) {
        if (sequence !== profilePageLoadSeq || !section.isConnected ||
            section.dataset.loadSequence !== String(requestSequence)) return;
        console.error('Failed to load profile global teams', error);
        section.querySelector('.profile-super-team-pager')?.replaceChildren();
        await morphElementHeight(list, () => list.replaceChildren(
            el('div', {class: 'profile-memberships-empty is-error'}, t('superTeam.profileTeamsLoadFailed'))
        ), {duration: 240});
    }
}

/**
 * Build the asynchronously populated global-team section on a public profile.
 */
function createProfileSuperTeamSection(profile: UserProfileData, keepEmpty: boolean = false): HTMLElement {
    const section = el('section', {
            class: 'profile-super-teams-card',
            'data-keep-empty': keepEmpty ? 'true' : 'false'
        },
        el('header', {class: 'profile-super-teams-header'},
            el('span', {class: 'profile-super-team-icon', 'aria-hidden': 'true'}, createIcon('identity')),
            el('div', {},
                el('h3', {}, t('superTeam.profileTeamsTitle')),
                el('p', {}, t('superTeam.profileTeamsSubtitle', {name: profileDisplayName(profile)}))
            )
        ),
        el('div', {class: 'profile-super-team-list'},
            createLoadingState(t('common.loading'), 'profile-route-loading')
        ),
        el('nav', {class: 'renop-pagination profile-super-team-pager'})
    );
    void loadProfileSuperTeams(profile, section, profilePageLoadSeq);
    return section;
}

/**
 * Build one private profile action card from existing profile copy and icons.
 */
function profilePrivateActionCard(icon: string, modifier: string, titleKey: string, descriptionKey: string, buttonKey: string, action: () => void): HTMLElement {
    return el('div', {class: 'profile-settings-section profile-private-action-card'},
        el('div', {class: 'profile-section-card-header'},
            el('div', {class: `profile-section-icon profile-section-icon--${modifier}`, 'aria-hidden': 'true'},
                createIcon(icon)),
            el('div', {class: 'profile-section-meta'},
                el('h3', {class: 'profile-section-title'}, t(titleKey)),
                el('p', {class: 'profile-section-desc'}, t(descriptionKey))
            )
        ),
        el('div', {class: 'profile-section-body'},
            el('button', {type: 'button', class: 'pill-btn pill-btn--primary', onclick: action}, t(buttonKey))
        )
    );
}

type ProfilePackageFormat = 'maven' | 'cargo' | 'docker' | 'npm';

interface EcosystemCardMeta {
    format: ProfilePackageFormat;
    labelKey: string;
    count: number;
    icon: string;
}

function profileEcosystemCards(profile: UserProfileData): EcosystemCardMeta[] {
    return [
        {format: 'maven', labelKey: 'profile.mavenDomains', count: Number(profile.maven_domain_count || 0), icon: getRepositoryFormat('maven').icon || 'repositoryFiles'},
        {format: 'cargo', labelKey: 'profile.cargoPackages', count: Number(profile.cargo_package_count || 0), icon: getRepositoryFormat('cargo').icon || 'repositoryFiles'},
        {format: 'docker', labelKey: 'profile.dockerImages', count: Number(profile.docker_image_count || 0), icon: getRepositoryFormat('docker').icon || 'repositoryFiles'},
        {format: 'npm', labelKey: 'profile.npmPackages', count: Number(profile.npm_package_count || 0), icon: getRepositoryFormat('npm').icon || 'repositoryFiles'}
    ];
}

function buildEcosystemRepoCard(profile: UserProfileData, item: EcosystemCardMeta): HTMLButtonElement {
    return el('button', {
            type: 'button',
            class: 'profile-gh-repo-card',
            onclick: () => navigateToUserProfile(profile.username, item.format)
        },
        el('div', {class: 'profile-gh-repo-head'},
            el('span', {class: 'profile-gh-repo-title'},
                createIcon(item.icon),
                el('span', {}, t(item.labelKey))
            ),
            el('span', {class: 'profile-gh-count'}, String(item.count))
        ),
        el('div', {class: 'profile-gh-repo-meta'},
            el('span', {}, item.format.toUpperCase()),
            createIcon('chevron')
        )
    ) as HTMLButtonElement;
}

async function loadCombinedProfilePackages(
    profile: UserProfileData,
    host: HTMLElement,
    filterFormat: ProfilePackageFormat | 'all',
    sequence: number
): Promise<void> {
    const cards = profileEcosystemCards(profile).filter(c => filterFormat === 'all' || c.format === filterFormat);
    const activeFormats = cards.filter(c => c.count > 0);
    if (activeFormats.length === 0) {
        host.replaceChildren(el('div', {class: 'profile-memberships-empty'}, t('profile.membershipsEmpty')));
        return;
    }
    host.replaceChildren(createLoadingState(t('common.loading'), 'profile-route-loading'));
    try {
        const responses = await Promise.all(activeFormats.map(async card => {
            const {response, data: payload} = await fetchProto(
                `/api/users/${encodeURIComponent(profile.username)}/memberships?format=${encodeURIComponent(card.format)}`,
                UserPackageMembershipsResponse
            );
            if (!response.ok || !payload) return {format: card.format, items: [] as ProfileMembership[]};
            return {
                format: card.format,
                items: Array.isArray(payload.memberships) ? (payload.memberships as ProfileMembership[]) : []
            };
        }));
        if (sequence !== profilePageLoadSeq || !host.isConnected) return;
        const rows: HTMLElement[] = [];
        for (const group of responses) {
            for (const membership of group.items) {
                const link = el('a', {
                        class: 'profile-membership-row',
                        href: packageResourceTarget(membership)
                    },
                    el('span', {class: 'profile-membership-main'},
                        el('strong', {}, String(membership.name || '')),
                        el('span', {}, membership.description || (group.format === 'maven'
                            ? t('maven.domainScopeGlobal') : membership.repository || ''))
                    ),
                    el('span', {class: 'profile-membership-meta'},
                        el('span', {class: 'profile-membership-repository'}, group.format.toUpperCase()),
                        membership.repository
                            ? el('span', {class: 'profile-membership-repository'}, membership.repository)
                            : null,
                        el('span', {class: 'profile-membership-role'}, profileMembershipRole(group.format, membership.permission_level)),
                        createIcon('chevron')
                    )) as HTMLAnchorElement;
                link.addEventListener('click', openProfilePackage);
                rows.push(link);
            }
        }
        if (rows.length === 0) {
            host.replaceChildren(el('div', {class: 'profile-memberships-empty'}, t('profile.membershipsEmpty')));
            return;
        }
        host.replaceChildren(el('div', {class: 'profile-membership-list'}, ...rows));
    } catch (error) {
        if (sequence !== profilePageLoadSeq || !host.isConnected) return;
        console.error('Failed to load profile packages list', error);
        host.replaceChildren(el('div', {class: 'profile-memberships-empty is-error'}, t('profile.membershipsLoadFailed')));
    }
}

/**
 * Build the main column panels for a public profile tab without recreating the sidebar or nav bar.
 */
function buildPublicProfileMainContent(profile: UserProfileData, section: 'overview' | 'packages' | 'teams'): HTMLElement[] {
    if (section === 'packages') {
        const totalPackages = profileEcosystemCards(profile).reduce((sum, item) => sum + item.count, 0);
        const listHost = el('div', {class: 'profile-packages-host'});
        const panel = el('section', {class: 'profile-gh-panel'},
            el('div', {class: 'profile-gh-section-head'},
                el('h3', {}, t('profile.tabPackages')),
                el('span', {class: 'profile-gh-count'}, String(totalPackages))
            ),
            listHost
        );
        void loadCombinedProfilePackages(profile, listHost, 'all', profilePageLoadSeq);
        return [panel];
    }

    if (section === 'teams') {
        return [createProfileSuperTeamSection(profile, true)];
    }

    const ecosystems = profileEcosystemCards(profile);
    const ecosystemsPanel = el('section', {class: 'profile-gh-panel'},
        el('div', {class: 'profile-gh-section-head'},
            el('h3', {}, t('profile.packagesSummaryTitle')),
            el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm',
                onclick: () => navigateToUserProfile(profile.username, 'packages')
            }, t('profile.viewAllPackages'))
        ),
        el('div', {class: 'profile-gh-repo-grid'},
            ...ecosystems.map(item => buildEcosystemRepoCard(profile, item))
        )
    );
    return [ecosystemsPanel, createProfileSuperTeamSection(profile, false)];
}

/**
 * Swap only the public profile main column when switching between overview, packages, and teams tabs.
 */
function updatePublicProfileSection(profile: UserProfileData, section: 'overview' | 'packages' | 'teams'): boolean {
    const publicView = byId('profile-public-view');
    if (!publicView) return false;
    const mainColumn = publicView.querySelector<HTMLElement>('.profile-gh-main');
    const navTabs = publicView.querySelector<HTMLElement>('.profile-gh-nav-tabs');
    if (!mainColumn || !navTabs) return false;
    stopInlineGPGReleases?.();
    stopInlineGPGReleases = null;
    navTabs.querySelectorAll<HTMLButtonElement>('.profile-gh-nav-tab[data-profile-section]').forEach(btn => {
        const active = btn.dataset.profileSection === section;
        btn.classList.toggle('is-active', active);
        btn.setAttribute('aria-selected', active ? 'true' : 'false');
    });
    mainColumn.replaceChildren(...buildPublicProfileMainContent(profile, section));
    animatePanelSwap(mainColumn);
    return true;
}

/**
 * Render the GitHub-style public-facing profile page (Overview, Packages, Teams tabs).
 */
function renderPublicProfile(profile: UserProfileData, section: 'overview' | 'packages' | 'teams' = 'overview'): void {
    stopInlineGPGReleases?.();
    stopInlineGPGReleases = null;
    const publicView = byId('profile-public-view');
    const editView = byId('profile-edit-view');
    if (!publicView || !editView) return;
    const wasEditing = !editView.hidden;
    editView.hidden = true;
    publicView.hidden = false;
    if (wasEditing && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        publicView.classList.add('is-entering');
        setTimeout(() => publicView.classList.remove('is-entering'), 250);
    }
    if (Number(profile.deleted_at) > 0) {
        publicView.replaceChildren(
            el('button', {
                type: 'button', class: 'profile-route-back', onclick: leaveUserProfileRoute
            }, createIcon('chevronLeft'), el('span', {}, t('profile.back'))),
            el('article', {class: 'profile-public-card'},
                el('div', {class: 'profile-public-banner', 'aria-hidden': 'true'}),
                el('div', {class: 'profile-public-content'},
                    el('div', {class: 'profile-public-avatar', 'aria-hidden': 'true'}, createIcon('fileLock')),
                    el('div', {class: 'profile-public-heading'},
                        el('h2', {class: 'profile-public-name'}, `@${profile.username}`),
                        el('p', {class: 'profile-public-description'}, t('profile.accountRetired')),
                        el('p', {class: 'profile-public-username'}, t('profile.accountRetiredAt', {
                            date: formatTimestamp(profile.deleted_at, {fallback: t('common.unknown')})
                        }))
                    )
                )
            )
        );
        return;
    }

    const displayName = profileDisplayName(profile);
    const ecosystems = profileEcosystemCards(profile);
    const totalPackages = ecosystems.reduce((sum, item) => sum + item.count, 0);

    const publicAvatar = el('div', {class: 'profile-public-avatar', 'aria-hidden': 'true'});
    renderProfileAvatar(publicAvatar, profile, {length: 1});

    const sidebarActions = el('div', {class: 'profile-gh-sidebar-actions'});
    if (profile.own_profile) {
        sidebarActions.appendChild(el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--primary pill-btn--sm',
            onclick: () => navigateToUserProfile(profile.username, 'settings', false, 'profile')
        }, createIcon('settings'), el('span', {}, t('profile.accountSettings'))));
    } else if (profile.administrator_view) {
        sidebarActions.appendChild(el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => navigateToUserProfile(profile.username, 'settings', false, 'quotas')
        }, createIcon('barChart'), el('span', {}, t('profile.manageUserQuotasBtn'))));
    }
    if (cachedHasStatisticsAccess && (profile.own_profile || profile.administrator_view)) {
        sidebarActions.appendChild(el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => navigateToStatistics()
        }, createIcon('barChart'), el('span', {}, t('tabs.statistics'))));
    }
    sidebarActions.appendChild(createTicketReportButton({format: 'user', name: profile.username}, profile.own_profile));
    const banAction = createProfileBanAction(profile);
    if (banAction) sidebarActions.appendChild(banAction);
    if (cachedIsManager && !profile.own_profile) {
        sidebarActions.appendChild(el('button', {
            type: 'button', class: 'pill-btn pill-btn--sm manager-only',
            onclick: () => {
                if (cachedIsManager) openLoginSecurity(profile.username);
            }
        }, t('profile.loginSecurityTitle')));
    }

    const navBar = el('div', {class: 'profile-gh-nav-bar'},
        el('div', {class: 'profile-gh-nav-tabs', role: 'tablist', 'aria-label': t('profile.profileSectionsAria')},
            el('button', {
                type: 'button',
                role: 'tab',
                'data-profile-section': 'overview',
                class: `profile-gh-nav-tab${section === 'overview' ? ' is-active' : ''}`,
                'aria-selected': section === 'overview' ? 'true' : 'false',
                onclick: () => navigateToUserProfile(profile.username, '')
            }, createIcon('home'), el('span', {}, t('profile.tabOverview'))),
            el('button', {
                type: 'button',
                role: 'tab',
                'data-profile-section': 'packages',
                class: `profile-gh-nav-tab${section === 'packages' ? ' is-active' : ''}`,
                'aria-selected': section === 'packages' ? 'true' : 'false',
                onclick: () => navigateToUserProfile(profile.username, 'packages')
            }, createIcon('repositoryFiles'), el('span', {}, t('profile.tabPackages')), el('span', {class: 'profile-gh-count'}, String(totalPackages))),
            el('button', {
                type: 'button',
                role: 'tab',
                'data-profile-section': 'teams',
                class: `profile-gh-nav-tab${section === 'teams' ? ' is-active' : ''}`,
                'aria-selected': section === 'teams' ? 'true' : 'false',
                onclick: () => navigateToUserProfile(profile.username, 'teams')
            }, createIcon('identity'), el('span', {}, t('profile.tabTeams')))
        ),
        el('button', {
            type: 'button', class: 'profile-route-back', onclick: leaveUserProfileRoute
        }, createIcon('chevronLeft'), el('span', {}, t('profile.back')))
    );

    const sidebar = el('aside', {class: 'profile-gh-sidebar'},
        el('div', {class: 'profile-gh-avatar-wrap'}, publicAvatar),
        el('div', {class: 'profile-gh-identity'},
            el('h2', {class: 'profile-gh-displayname', title: displayName}, displayName),
            el('span', {class: 'profile-gh-handle'}, `@${profile.username}`)
        ),
        profile.private ? null : el('p', {class: 'profile-gh-bio'}, t('profile.publicDescription')),
        createPublicProfileLinks(profile.links),
        sidebarActions.childElementCount ? sidebarActions : null,
        el('div', {class: 'profile-gh-meta-list'},
            el('div', {class: 'profile-gh-meta-row'}, createIcon('user'), el('span', {}, profile.username)),
            el('div', {class: 'profile-gh-meta-row'}, createIcon('clock'), el('span', {}, t('profile.memberSinceValue', {date: formatProfileCreatedAt(profile.created_at)}))),
            el('div', {class: 'profile-gh-meta-row'}, createIcon('repositoryFiles'), el('span', {}, t('profile.totalPackagesCount', {count: totalPackages})))
        )
    );

    const mainColumn = el('div', {class: 'profile-gh-main'}, ...buildPublicProfileMainContent(profile, section));

    publicView.replaceChildren(
        navBar,
        el('div', {class: 'profile-gh-layout'}, sidebar, mainColumn)
    );
    animatePanelSwap(mainColumn);
}

/**
 * Reset a profile disclosure without animation.
 */
function resetProfileDisclosure(card: HTMLDetailsElement): void {
    const content = card.querySelector('.profile-collapsible-content') as HTMLElement | null;
    const summary = card.querySelector('.profile-collapsible-summary');
    card.open = false;
    card.dataset.disclosureAnimating = 'false';
    if (summary) summary.setAttribute('aria-expanded', 'false');
    if (content) {
        content.hidden = true;
        content.classList.remove('is-visible');
        content.style.display = 'none';
        content.style.height = '';
        content.style.overflow = '';
        content.style.opacity = '';
        content.style.transition = '';
    }
}

/**
 * Add an animated, accessible toggle to one profile settings section.
 */
function wireProfileDisclosure(card: HTMLDetailsElement): void {
    if (card.dataset.disclosureWired === 'true') return;
    const summary = card.querySelector('.profile-collapsible-summary');
    const content = card.querySelector('.profile-collapsible-content') as HTMLElement | null;
    if (!summary || !content) return;
    card.dataset.disclosureWired = 'true';
    summary.setAttribute('aria-expanded', 'false');
    summary.addEventListener('click', async event => {
        event.preventDefault();
        if (card.dataset.disclosureAnimating === 'true') return;
        card.dataset.disclosureAnimating = 'true';
        if (card.open) {
            summary.setAttribute('aria-expanded', 'false');
            await collapseElement(content, {duration: 240, marginTop: false});
            card.open = false;
        } else {
            card.open = true;
            summary.setAttribute('aria-expanded', 'true');
            await expandElement(content, {duration: 280});
        }
        card.dataset.disclosureAnimating = 'false';
    });
}

/**
 * Build and insert the identity editor above the security settings.
 */
function buildProfileIdentityEditor(profile: UserProfileData): HTMLDetailsElement | null {
    const settingsHost = byId('profile-identity-host') || document.querySelector('#profile-edit-view .profile-settings-card');
    if (!settingsHost) return null;
    settingsHost.querySelector('.profile-identity-card')?.remove();
    const nicknameInput = el('input', {
        id: 'profile-nickname', class: 'profile-input', type: 'text',
        autocomplete: 'nickname', value: profile.nickname || '',
        placeholder: t('profile.nicknamePlaceholder')
    }) as HTMLInputElement;
    const nicknameCounter = el('span', {class: 'profile-character-count'});
    const updateCounter = () => {
        const count = Array.from(nicknameInput.value).length;
        nicknameCounter.textContent = t('profile.nicknameCount', {count});
        nicknameInput.setCustomValidity(count > 36 ? t('profile.nicknameHint') : '');
    };
    nicknameInput.addEventListener('input', updateCounter);
    updateCounter();
    const usernameInput = el('input', {
        id: 'profile-username', class: 'profile-input', type: 'text',
        autocomplete: 'username', value: profile.username,
        'aria-describedby': 'profile-username-hint'
    }) as HTMLInputElement;
    usernameInput.addEventListener('input', () => usernameInput.setCustomValidity(''));
    const rateHint = el('p', {class: 'profile-rate-hint'}, profileRenameHint(profile));
    let privateProfile = profile.private === true;
    const privacyToggle = createToggle(privateProfile, (value: boolean) => {
        privateProfile = value;
    });
    const privacyRow = createFieldRow(t('profile.privateProfile'), t('profile.privacyHint'), privacyToggle, 'cfg-field-row--toggle');
    const saveButton = el('button', {
        type: 'submit', class: 'pill-btn pill-btn--primary'
    }, t('users.saveBtn')) as HTMLButtonElement;
    const form = el('form', {class: 'profile-identity-form', action: 'javascript:void(0);'},
        createProfileAvatarEditor(profile, {
            onUpdated: updated => {
                profile = updated as UserProfileData;
                updateProfileEditHeading(profile);
            }
        }),
        el('div', {class: 'profile-field'},
            el('div', {class: 'profile-field-label-row'},
                el('label', {for: 'profile-nickname'}, t('profile.nicknameLabel')),
                nicknameCounter
            ),
            nicknameInput,
            el('p', {class: 'profile-field-hint'}, t('profile.nicknameHint'))
        ),
        el('div', {class: 'profile-field'},
            el('label', {for: 'profile-username'}, t('profile.usernameLabel')),
            usernameInput,
            el('p', {id: 'profile-username-hint', class: 'profile-field-hint'}, t('profile.usernameHint')),
            rateHint
        ),
        privacyRow,
        el('div', {class: 'profile-identity-actions'}, saveButton)
    ) as HTMLFormElement;
    form.addEventListener('submit', async event => {
        event.preventDefault();
        const requestedUsername = usernameInput.value.trim().toLowerCase();
        const requestedNickname = nicknameInput.value.trim();
        if (requestedUsername !== profile.username && !/^[A-Za-z0-9_]{4,18}$/.test(requestedUsername)) {
            usernameInput.setCustomValidity(t('profile.usernameHint'));
        }
        if (!form.reportValidity()) return;
        if (requestedUsername !== profile.username) {
            const confirmed = await showConfirm(t('profile.renameConfirm', {name: requestedUsername}), {
                title: t('profile.renameTitle'), confirmText: t('profile.renameAction')
            });
            if (!confirmed) return;
        }
        saveButton.disabled = true;
        try {
            let changed = false;
            if (requestedUsername !== profile.username || requestedNickname !== (profile.nickname || '')) {
                const {response, data: updated} = await putProto(
                    '/api/auth/profile',
                    UpdateUserProfileRequest,
                    {username: requestedUsername, nickname: requestedNickname},
                    UserProfileDto
                );
                if (!response.ok || !updated) {
                    const message = response.status === 409
                        ? t('profile.usernameExists')
                        : (response.status === 429
                            ? t('profile.renameRateLimited')
                            : (response.status === 400
                                ? t('profile.identityInvalid')
                                : await responseErrorMessage(response, 'profile.updateFailed')));
                    throw new LocalizedResponseError(message, response.status);
                }
                const oldUsername = profile.username;
                profile = {...profile, ...(updated as UserProfileData)};
                localStorage.setItem('username', updated.username || '');
                syncUserProfile(profile, {oldUsername});
                if (oldUsername !== updated.username) {
                    const route = profileRouteFromPath(window.location.pathname) as ParsedProfileRoute | null;
                    const suffix = route?.section === 'edit' ? '/edit' : '';
                    const path = `/user/${encodeURIComponent(updated.username || '')}${suffix}`;
                    window.history.replaceState(window.history.state, '', path);
                }
                nicknameInput.value = updated.nickname || '';
                usernameInput.value = updated.username || '';
                rateHint.textContent = profileRenameHint(updated as UserProfileData);
                updateCounter();
                updateProfileEditHeading(updated as UserProfileData);
                void refreshOAuthProfile(updated.username || '');
                changed = true;
            }
            if (privateProfile !== (profile.private === true)) {
                const {response: privRes, data: privData} = await putProto(
                    '/api/auth/profile/privacy',
                    UpdateProfilePrivacyRequest,
                    {user_id: profile.user_id, private: privateProfile},
                    UserProfileDto
                );
                if (!privRes.ok || !privData) {
                    throw new LocalizedResponseError(await responseErrorMessage(privRes, 'profile.privacySaveFailed'), privRes.status);
                }
                Object.assign(profile, privData);
                syncUserProfile(privData);
                changed = true;
            }
            if (changed) {
                showAlert(t('profile.updated'), 'success');
            }
        } catch (error) {
            console.error('Failed to update profile identity', error);
            showAlert(caughtErrorMessage(error, 'profile.updateFailed'), 'error');
        } finally {
            saveButton.disabled = false;
        }
    });
    const card = el('details', {class: 'profile-settings-section profile-identity-card profile-collapsible-card'},
        el('summary', {class: 'profile-section-card-header profile-collapsible-summary'},
            el('div', {class: 'profile-section-icon'}, createIcon('user')),
            el('div', {class: 'profile-section-meta'},
                el('h3', {class: 'profile-section-title'}, t('profile.identityTitle')),
                el('p', {class: 'profile-section-desc'}, t('profile.identityDescription'))
            ),
            createIcon('chevronDown', {class: 'profile-collapse-chevron'})
        ),
        el('div', {class: 'profile-collapsible-content', hidden: true},
            el('div', {class: 'profile-section-body'}, form)
        )
    ) as HTMLDetailsElement;
    settingsHost.prepend(card);
    return card;
}

/**
 * Build the independent public-link editor after the identity card.
 */
function buildProfileLinksEditor(profile: UserProfileData, identityCard: HTMLElement | null): HTMLDetailsElement | null {
    const settingsHost = byId('profile-identity-host') || document.querySelector('#profile-edit-view .profile-settings-card');
    if (!settingsHost) return null;
    settingsHost.querySelector('.profile-links-card')?.remove();
    const editor = createPublicProfileLinksEditor(profile.links, {boundProviders: true});
    const saveButton = createActionButton(t('common.save'), async () => {
        const links = editor.value();
        if (!links) {
            showAlert(t('profile.linksInvalid'), 'error');
            return false;
        }
        const {response, data} = await putProto('/api/auth/profile/links', UserProfileLinks, links, UserProfileLinks);
        if (!response.ok) throw new Error(await responseErrorMessage(response, 'profile.linksUpdateFailed'));
        profile.links = data || undefined;
        syncUserProfile(profile);
    }, {errorKey: 'profile.linksUpdateFailed', successKey: 'profile.linksUpdated'});
    const card = el('details', {class: 'profile-settings-section profile-links-card profile-collapsible-card'},
        el('summary', {class: 'profile-section-card-header profile-collapsible-summary'},
            el('div', {class: 'profile-section-icon'}, createIcon('network')),
            el('div', {class: 'profile-section-meta'},
                el('h3', {class: 'profile-section-title'}, t('profile.linksTitle')),
                el('p', {class: 'profile-section-desc'}, t('profile.linksDescription'))
            ),
            createIcon('chevronDown', {class: 'profile-collapse-chevron'})
        ),
        el('div', {class: 'profile-collapsible-content', hidden: true},
            el('div', {class: 'profile-section-body'},
                el('div', {class: 'profile-links-form'}, editor.element,
                    el('div', {class: 'profile-identity-actions'}, saveButton)))
        )
    ) as HTMLDetailsElement;
    if (identityCard) identityCard.after(card);
    else settingsHost.prepend(card);
    return card;
}

/**
 * Render publication quota, traffic quota, super team limits, and reset cards inside Account Settings.
 */
function renderProfileQuotasPanel(profile: UserProfileData): void {
    const host = byId('profile-quotas-host');
    if (!host) return;
    if (!profile.private_details && !profile.own_profile && !profile.administrator_view) {
        host.replaceChildren(el('p', {class: 'profile-security-hint'}, t('common.forbidden')));
        return;
    }
    const administrator = profile.administrator_view === true;
    const quotaPanel = createPublicationQuotaPanel(profile.publication_quota, {
        editable: administrator,
        onEdit: administrator ? () => void openPublicationQuotaDialog({
            ownerType: 'user',
            ownerKey: profile.username,
            onSaved: saved => {
                profile.publication_quota = saved;
                renderProfileQuotasPanel(profile);
            }
        }) : null
    });
    const teamLimits = createProfileSuperTeamLimits(profile.super_team_limits, {
        showManage: profile.own_profile === true,
        editable: administrator,
        ownerKey: profile.username,
        onSaved: administrator ? (saved: SuperTeamLimits) => {
            profile.super_team_limits = saved;
            renderProfileQuotasPanel(profile);
        } : null
    });
    const trafficQuotaContainer = el('div', {
        id: 'profile-traffic-quota-container',
        class: 'profile-traffic-quota-container'
    }, el('p', {class: 'profile-security-hint'}, t('profile.trafficQuotaLoading') || 'Loading traffic quota…'));
    let triggerTrafficQuotaRefresh: () => unknown = () => {};
    const blocks: HTMLElement[] = [quotaPanel, trafficQuotaContainer, teamLimits]
        .filter((item): item is HTMLElement => Boolean(item));
    if (profile.own_profile) {
        blocks.push(profilePrivateActionCard('creditCard', 'traffic-cards', 'trafficCards.title', 'trafficCards.profileDesc',
            'trafficCards.profileBtn', () => void openResetCards(() => triggerTrafficQuotaRefresh())));
    }
    host.replaceChildren(...blocks);
    const refreshTrafficQuota = () => refreshProfileTrafficQuota(profile.username, {
        editable: administrator,
        onEdit: administrator ? () => void openTrafficQuotaDialog({
            username: profile.username,
            onSaved: () => void refreshTrafficQuota()
        }) : null
    });
    triggerTrafficQuotaRefresh = refreshTrafficQuota;
    void refreshTrafficQuota();
}

/**
 * Render GPG signing keys and GPG publication history inline inside Account Settings.
 */
function renderProfileGPGPanel(profile: UserProfileData): void {
    const host = byId('profile-gpg-host');
    if (!host) return;
    stopInlineGPGReleases?.();
    stopInlineGPGReleases = null;
    const keysBody = buildProfileGPGKeysBody(profile, {inline: true});
    const {body: releasesBody, stop} = buildProfileGPGReleasesBody(profile, {inline: true});
    stopInlineGPGReleases = stop;
    host.replaceChildren(
        el('div', {class: 'profile-subpanel-card profile-gpg-section'},
            el('div', {class: 'profile-section-card-header'},
                el('div', {class: 'profile-section-icon profile-section-icon--gpg', 'aria-hidden': 'true'}, createIcon('fileKey')),
                el('div', {class: 'profile-section-meta'},
                    el('h3', {class: 'profile-section-title'}, t('profile.gpgTitle')),
                    el('p', {class: 'profile-section-desc'}, t(profile.own_profile ? 'profile.gpgManageSubtitle' : 'profile.gpgViewSubtitle'))
                )
            ),
            keysBody
        ),
        el('div', {class: 'profile-subpanel-card profile-gpg-section'},
            el('div', {class: 'profile-section-card-header'},
                el('div', {class: 'profile-section-icon profile-section-icon--gpg-releases', 'aria-hidden': 'true'}, createIcon('clock')),
                el('div', {class: 'profile-section-meta'},
                    el('h3', {class: 'profile-section-title'}, t('profile.gpgReleasesTitle')),
                    el('p', {class: 'profile-section-desc'}, t('profile.gpgReleasesDialogDesc'))
                )
            ),
            releasesBody
        )
    );
}

/**
 * Sync the GitHub-style Account Settings left sidebar and visible sub-panel.
 */
const PROFILE_SETTINGS_SECTION_OPTIONS: ReadonlyArray<{
    section: SettingsSection;
    labelKey: string;
    groupKey: string;
}> = [
    {section: 'profile', labelKey: 'profile.settingsNavProfile', groupKey: 'profile.settingsGroupProfile'},
    {section: 'account', labelKey: 'profile.settingsNavAccount', groupKey: 'profile.settingsGroupAccess'},
    {section: 'tokens', labelKey: 'profile.settingsNavTokens', groupKey: 'profile.settingsGroupAccess'},
    {section: 'gpg', labelKey: 'profile.settingsNavGpg', groupKey: 'profile.settingsGroupAccess'},
    {section: 'quotas', labelKey: 'profile.settingsNavQuotas', groupKey: 'profile.settingsGroupResources'},
    {section: 'applications', labelKey: 'profile.settingsNavApplications', groupKey: 'profile.settingsGroupResources'},
];

function syncAccountSettingsLayout(profile: UserProfileData, section: SettingsSection): SettingsSection {
    const editView = byId('profile-edit-view');
    const isOwn = profile.own_profile === true;
    const isAdminOnly = !isOwn && profile.administrator_view === true;
    const allowed = new Set<SettingsSection>(
        isOwn ? ['profile', 'account', 'tokens', 'gpg', 'quotas', 'applications']
            : (isAdminOnly ? ['quotas', 'gpg'] : [])
    );
    const resolved: SettingsSection = allowed.has(section) ? section : (isAdminOnly ? 'quotas' : 'profile');
    activeSettingsSection = resolved;

    const nav = byId('profile-settings-nav');
    if (nav) {
        nav.querySelectorAll<HTMLButtonElement>('.profile-gh-settings-nav-item').forEach(btn => {
            const btnSec = (btn.dataset.settingsSection || 'profile') as SettingsSection;
            const visible = allowed.has(btnSec);
            btn.hidden = !visible;
            btn.classList.toggle('is-active', visible && btnSec === resolved);
            btn.setAttribute('aria-current', visible && btnSec === resolved ? 'page' : 'false');
            btn.onclick = () => {
                if (visible) navigateToUserProfile(profile.username, 'settings', false, btnSec);
            };
        });
        nav.querySelectorAll<HTMLElement>('.profile-gh-settings-group-label').forEach(label => {
            let hasVisible = false;
            let cursor = label.nextElementSibling as HTMLElement | null;
            while (cursor && !cursor.classList.contains('profile-gh-settings-group-label')) {
                if (cursor.classList.contains('profile-gh-settings-nav-item') && !cursor.hidden) {
                    hasVisible = true;
                    break;
                }
                cursor = cursor.nextElementSibling as HTMLElement | null;
            }
            label.hidden = !hasVisible;
        });
    }

    const picker = byId('profile-settings-picker');
    if (picker) {
        const pickerOptions = PROFILE_SETTINGS_SECTION_OPTIONS
            .filter(item => allowed.has(item.section))
            .map(item => ({
                value: item.section,
                label: t(item.labelKey),
                group: t(item.groupKey),
            }));
        if (pickerOptions.length > 0) {
            const select = makeCustomSelect(
                pickerOptions,
                resolved,
                nextSec => navigateToUserProfile(profile.username, 'settings', false, nextSec as SettingsSection)
            );
            const ariaLabel = t('profile.accountSettings');
            select.querySelector('button')?.setAttribute('aria-label', ariaLabel);
            picker.replaceChildren(select);
        } else {
            picker.replaceChildren();
        }
    }

    editView?.querySelectorAll<HTMLElement>('[data-settings-panel]').forEach(panel => {
        const panelSec = panel.dataset.settingsPanel as SettingsSection;
        panel.hidden = panelSec !== resolved;
    });
    return resolved;
}

/**
 * Switch an own profile (or admin-viewed quotas/GPG) to Account Settings subpages.
 */
function showProfileEdit(profile: UserProfileData, section: SettingsSection = 'profile'): void {
    const publicView = byId('profile-public-view');
    const editView = byId('profile-edit-view');
    if (!publicView || !editView) return;

    const backBtn = byId('profile-edit-back-btn');
    if (backBtn) backBtn.onclick = leaveUserProfileRoute;

    const wasAlreadyEditing = !editView.hidden && publicView.hidden;

    const applyEdit = () => {
        publicView.hidden = true;
        publicView.classList.remove('is-leaving');
        editView.hidden = false;
        if (!wasAlreadyEditing && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            editView.classList.add('is-entering');
            setTimeout(() => editView.classList.remove('is-entering'), 250);
        }
        const resolved = syncAccountSettingsLayout(profile, section);
        if (resolved !== 'gpg') {
            stopInlineGPGReleases?.();
            stopInlineGPGReleases = null;
        }
        updateProfileEditHeading(profile);
        if (profile.own_profile) {
            const usernameKey = String(profile.username || '').toLowerCase();
            if (builtIdentityForUser !== usernameKey || !byId('profile-identity-host')?.childElementCount) {
                const identityCard = buildProfileIdentityEditor(profile);
                buildProfileLinksEditor(profile, identityCard);
                builtIdentityForUser = usernameKey;
            }
            editView.querySelectorAll<HTMLDetailsElement>('details.profile-collapsible-card').forEach(card => {
                if (card.dataset.disclosureWired !== 'true') {
                    resetProfileDisclosure(card);
                    wireProfileDisclosure(card);
                    card.dataset.disclosureWired = 'true';
                }
            });
            wireProfileEditActions(profile);
            if (resolved === 'account') {
                void refreshOAuthProfile(profile.username);
                void refreshAccountSecurity();
            } else if (resolved === 'tokens') {
                mountInlineAPITokenManager();
            } else if (resolved === 'applications') {
                const appsHost = byId('profile-settings-applications-host');
                if (appsHost) void loadOAuthPage(true, false, appsHost);
            }
        }
        if (resolved === 'gpg') renderProfileGPGPanel(profile);
        else if (resolved === 'quotas') renderProfileQuotasPanel(profile);
        const activePanel = editView.querySelector<HTMLElement>(`[data-settings-panel="${resolved}"]`);
        animatePanelSwap(activePanel);
        if (!wasAlreadyEditing) {
            window.scrollTo({top: 0, behavior: 'smooth'});
        }
    };

    if (!publicView.hidden && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        publicView.classList.add('is-leaving');
        setTimeout(applyEdit, 140);
    } else {
        applyEdit();
    }
}

/**
 * Load and render a username-based profile route.
 */
export async function setupProfile(route: ParsedProfileRoute | null = null): Promise<void> {
    const targetRoute = (route || profileRouteFromPath(window.location.pathname)) as ParsedProfileRoute | null;
    const targetUsername = String(targetRoute?.username || '').trim().toLowerCase();
    const publicView = byId('profile-public-view');
    const editView = byId('profile-edit-view');
    if (!publicView || !editView) return;
    if (!editView.hidden && displayedProfile && displayedProfile.username.toLowerCase() === targetUsername &&
        (targetRoute?.section === 'settings' || targetRoute?.section === 'edit')) {
        const canEditOwn = displayedProfile.own_profile === true;
        const canAdminInspect = !canEditOwn && displayedProfile.administrator_view === true;
        if (canEditOwn || canAdminInspect) {
            const reqSection: SettingsSection = targetRoute.settingsSection || (canAdminInspect ? 'quotas' : 'profile');
            const effectiveSection: SettingsSection = canAdminInspect && reqSection !== 'quotas' && reqSection !== 'gpg'
                ? 'quotas'
                : reqSection;
            if (targetRoute.section === 'edit' || effectiveSection !== targetRoute.settingsSection) {
                window.history.replaceState(
                    window.history.state,
                    '',
                    `/user/${encodeURIComponent(displayedProfile.username)}/settings/${effectiveSection}`
                );
            }
            showProfileEdit(displayedProfile, effectiveSection);
            return;
        }
    }
    const targetPublicSection: 'overview' | 'packages' | 'teams' | null =
        targetRoute?.section === 'packages' ? 'packages'
            : (targetRoute?.section === 'teams' ? 'teams'
                : (!targetRoute?.section ? 'overview' : null));
    if (!publicView.hidden && targetPublicSection && displayedProfile &&
        displayedProfile.username.toLowerCase() === targetUsername && Number(displayedProfile.deleted_at || 0) <= 0) {
        if (updatePublicProfileSection(displayedProfile, targetPublicSection)) {
            return;
        }
    }
    stopInlineGPGReleases?.();
    stopInlineGPGReleases = null;
    editView.hidden = true;
    publicView.hidden = false;
    const sequence = ++profilePageLoadSeq;
    publicView.replaceChildren(createLoadingState(t('common.loading'), 'profile-route-loading'));
    if (!targetUsername) {
        publicView.replaceChildren(el('div', {class: 'profile-route-error'}, t('profile.notFound')));
        return;
    }
    try {
        const profile = (await getUserProfile(targetUsername, {refresh: true})) as UserProfileData;
        if (sequence !== profilePageLoadSeq) return;
        displayedProfile = profile;
        if (targetRoute?.section === 'maven' || targetRoute?.section === 'cargo' ||
            targetRoute?.section === 'docker' || targetRoute?.section === 'npm') {
            await renderProfileMemberships(profile, targetRoute.section, sequence);
        } else if (targetRoute?.section === 'settings' || targetRoute?.section === 'edit') {
            const canEditOwn = profile.own_profile === true;
            const canAdminInspect = !canEditOwn && profile.administrator_view === true;
            if (!canEditOwn && !canAdminInspect) {
                window.history.replaceState(window.history.state, '', `/user/${encodeURIComponent(profile.username)}`);
                renderPublicProfile(profile, 'overview');
                return;
            }
            const reqSection: SettingsSection = targetRoute.settingsSection || (canAdminInspect ? 'quotas' : 'profile');
            const effectiveSection: SettingsSection = canAdminInspect && reqSection !== 'quotas' && reqSection !== 'gpg'
                ? 'quotas'
                : reqSection;
            if (targetRoute.section === 'edit' || effectiveSection !== targetRoute.settingsSection) {
                window.history.replaceState(
                    window.history.state,
                    '',
                    `/user/${encodeURIComponent(profile.username)}/settings/${effectiveSection}`
                );
            }
            showProfileEdit(profile, effectiveSection);
        } else if (targetRoute?.section === 'packages' || targetRoute?.section === 'teams') {
            renderPublicProfile(profile, targetRoute.section);
        } else {
            renderPublicProfile(profile, 'overview');
        }
    } catch (error: unknown) {
        if (sequence !== profilePageLoadSeq) return;
        const status = (error as { status?: number })?.status;
        publicView.replaceChildren(
            el('button', {type: 'button', class: 'profile-route-back', onclick: leaveUserProfileRoute},
                createIcon('chevronLeft'), el('span', {}, t('profile.back'))),
            el('div', {class: 'profile-route-error'},
                createIcon('alertCircle'),
                el('h2', {}, status === 404 ? t('profile.notFound') : t('profile.loadFailed'))
            )
        );
    }
}

/**
 * Wire up the profile page: password changes, API-token summaries, sessions, and FIDO devices.
 */
function wireProfileEditActions(profile: UserProfileData): void {
    const username = profile?.username || localStorage.getItem('username') || '';
    const avatarEl = byId('profile-avatar-initials');
    const usernameHiddenEl = byId('profile-username-hidden') as HTMLInputElement | null;
    if (usernameHiddenEl) {
        usernameHiddenEl.value = username;
    }
    if (avatarEl) {
        renderProfileAvatar(avatarEl, profile, {length: 1});
    }
    updateProfileEditHeading(profile);

    const passwordInput = byId('profile-new-password') as HTMLInputElement | null;
    const strengthCtrl = passwordInput ? attachPasswordStrength(passwordInput) : null;

    const btnUpdatePassword = byId('btn-update-password') as HTMLButtonElement | null;

    const passwordForm = byId('profile-password-form');
    if (passwordForm && !passwordForm.dataset.listenerAttached) {
        passwordForm.dataset.listenerAttached = 'true';
        passwordForm.addEventListener('submit', (e: Event) => {
            e.preventDefault();
            if (btnUpdatePassword) {
                btnUpdatePassword.click();
            }
        });
    }

    if (btnUpdatePassword && !btnUpdatePassword.dataset.listenerAttached) {
        btnUpdatePassword.dataset.listenerAttached = 'true';
        btnUpdatePassword.addEventListener('click', async (e: Event) => {
            if (e) e.preventDefault();
            const input = byId('profile-new-password') as HTMLInputElement;
            const newPassword = input.value;
            const lengthError = getPasswordLengthError(newPassword);
            if (lengthError) {
                showAlert(lengthError, 'error');
                return;
            }

            if (!(await confirmWeakPasswordIfNeeded(newPassword))) {
                return;
            }

            if (btnUpdatePassword.disabled) return;
            btnUpdatePassword.disabled = true;
            try {
                const changed = await changeProfilePassword(newPassword);

                if (changed) {
                    showAlert(t('profile.passwordUpdated'), 'success');
                    input.value = '';
                    if (strengthCtrl) strengthCtrl.reset();
                    void refreshAccountSecurity();
                }
            } catch (error) {
                showAlert(caughtErrorMessage(error, 'profile.updatePasswordError'), 'error');
            } finally {
                btnUpdatePassword.disabled = false;
            }
        });
    }

    const btnSessions = byId('btn-profile-sessions');
    const loginSecurity = byId('btn-profile-login-security');
    if (loginSecurity && !loginSecurity.dataset.listenerAttached) {
        loginSecurity.dataset.listenerAttached = 'true';
        loginSecurity.addEventListener('click', () => openLoginSecurity());
    }
    if (btnSessions && !btnSessions.dataset.listenerAttached) {
        btnSessions.dataset.listenerAttached = 'true';
        btnSessions.addEventListener('click', () => {
            openSessionsDialog({mode: 'self'});
        });
    }

    const btnProfileFido = byId('btn-profile-fido');
    if (btnProfileFido && !btnProfileFido.dataset.listenerAttached) {
        btnProfileFido.dataset.listenerAttached = 'true';
        btnProfileFido.addEventListener('click', () => {
            openProfileFidoDialog();
        });
    }

    const btnAddFido = byId('btn-add-fido-device') as HTMLButtonElement | null;
    if (btnAddFido && !btnAddFido.dataset.listenerAttached) {
        btnAddFido.dataset.listenerAttached = 'true';
        btnAddFido.addEventListener('click', () => {
            void runButtonAction(btnAddFido, addFidoDevice);
        });
    }

    const btnAuditLogs = byId('btn-profile-audit-logs');
    if (btnAuditLogs && !btnAuditLogs.dataset.listenerAttached) {
        btnAuditLogs.dataset.listenerAttached = 'true';
        btnAuditLogs.addEventListener('click', () => {
            openAuditLogsDialog({mode: 'self'});
        });
    }
}

export function openProfileFidoDialog(): void {
    const modal = byId('profile-fido-modal');
    const closeBtn = byId('close-profile-fido-modal');
    const backdrop = byId('profile-fido-backdrop');
    if (!modal) return;

    if (closeBtn && !closeBtn.dataset.listenerAttached) {
        closeBtn.dataset.listenerAttached = 'true';
        closeBtn.addEventListener('click', () => {
            cancelFidoRegistration();
            bumpProfileFidoLoadSeq();
            closeModalWithAnim(modal);
        });
    }

    if (backdrop && !backdrop.dataset.listenerAttached) {
        backdrop.dataset.listenerAttached = 'true';
        backdrop.addEventListener('click', () => {
            cancelFidoRegistration();
            bumpProfileFidoLoadSeq();
            closeModalWithAnim(modal);
        });
    }

    modal.style.display = 'flex';
    if ((window as unknown as { updateModalInertState?: () => void }).updateModalInertState) {
        (window as unknown as { updateModalInertState?: () => void }).updateModalInertState!();
    }
    loadProfileFidoDevices();
}
