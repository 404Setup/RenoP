/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createTicketReportButton} from './ticket-report.js';
import {el} from '@renop/ui/dom';
import {navigateBack} from './back-navigation.js';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {morphElementHeight} from '@renop/ui/height-anim';
import {createLoadingState} from '@renop/ui/loading';
import {apiRequest, putProto} from './api.js';
import {getSharedSDK} from './sdk-client.js';
import {
    ResourceLockDto,
    type ResourceLockDtoData,
    ResourceLockRequest,
    type ResourceLockRequestData,
} from '@renop/proto';
import {cachedIsLoggedIn} from './auth.js';
import {
    createResourceLockButton,
    createResourceLockNotices,
    ResourceLock,
    resourceWriteLocked
} from './resource-locks.js';
import {showAlert} from './alert.js';
import {createFieldRow, createIcon, createUserIdentity, RenopDialog, runButtonAction} from './components.js';
import {t} from './i18n.js';
import {caughtErrorMessage} from './response-errors.js';
import {RepositoryUserSuggestions} from './browser/user-suggestions.js';
import {requestProtectedRouteExit} from './protected-route.js';
import {
    createPublicationQuotaPanel,
    openPublicationQuotaDialog,
    PublicationQuotaStatusData
} from './publication-quota.js';
import {createPublicProfileLinks, createPublicProfileLinksEditor, ProfileLinks} from './profile-links.js';
import {createSuperTeamResourcesSection} from './super-team-resources.js';

const routeRoot = '/account/teams';
const publicRouteRoot = '/team';
const pageSize = 12;
let loadGeneration = 0;
let listOffset = 0;
let activePrefix = '';

export interface SuperTeamLimits {
    created_count?: number | string;
    joined_count?: number | string;
    create_limit?: number | string;
    join_limit?: number | string;
    create_limit_inherited?: boolean;
    join_limit_inherited?: boolean;
}

export interface ProfileSuperTeamLimitsOptions {
    showManage?: boolean;
    editable?: boolean;
    ownerKey?: string;
    onSaved?: ((saved: SuperTeamLimits) => void) | null;
}

export interface SuperTeamMember {
    username: string;
    level?: number | string;
    visible?: boolean;
}

export interface SuperTeamInfo {
    prefix: string;
    name?: string;
    description?: string;
    role_level?: number | string;
    member_count?: number | string;
    created_by?: string;
    locks?: ResourceLock[];
    links?: ProfileLinks;
}

export interface SuperTeamDetails {
    team: SuperTeamInfo;
    members?: SuperTeamMember[];
    administrator?: boolean;
    moderator?: boolean;
}

interface SuperTeamListPayload {
    teams?: SuperTeamInfo[];
    total?: number;
}

/**
 * Validate the immutable ASCII prefix accepted by every package engine.
 */
function validPrefix(prefix: string): boolean {
    return prefix.length >= 2 && prefix.length <= 64 &&
        /^[a-z0-9](?:[a-z0-9_-]*[a-z0-9])$/.test(prefix);
}

const userSuggestions = new RepositoryUserSuggestions({
    id: 'super-team-user-suggestions',
    async fetchUsers(query: string): Promise<string[]> {
        if (!activePrefix) return [];
        try {
            const data = await getSharedSDK().superTeams.searchUsers(activePrefix, query);
            return Array.isArray(data?.users) ? data.users : [];
        } catch (err) {
            throw new Error(caughtErrorMessage(err, 'superTeam.searchFailed'));
        }
    },
    onError(error: Error): void {
        console.error('Failed to search global team users', error);
    },
});

/**
 * Parse a global-team account route.
 */
export function superTeamRouteFromPath(pathname: string = window.location.pathname): { prefix: string } | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (normalized === routeRoot) return {prefix: ''};
    if (!normalized.startsWith(`${routeRoot}/`)) return null;
    const segment = normalized.slice(routeRoot.length + 1);
    if (!segment || segment.includes('/')) return null;
    try {
        const prefix = decodeURIComponent(segment).trim().toLowerCase();
        return validPrefix(prefix) ? {prefix} : null;
    } catch {
        return null;
    }
}

/**
 * Parse a public global-team route.
 */
export function publicSuperTeamRouteFromPath(pathname: string = window.location.pathname): { prefix: string } | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (!normalized.startsWith(`${publicRouteRoot}/`)) return null;
    const segment = normalized.slice(publicRouteRoot.length + 1);
    if (!segment || segment.includes('/')) return null;
    try {
        const prefix = decodeURIComponent(segment).trim().toLowerCase();
        return validPrefix(prefix) ? {prefix} : null;
    } catch {
        return null;
    }
}

/** Open the global-team account center. */
export function openSuperTeamCenter(): void {
    navigate('');
}

/**
 * Navigate inside the global-team account center.
 */
function navigate(prefix: string): void {
    const path = prefix ? `${routeRoot}/${encodeURIComponent(prefix)}` : routeRoot;
    if (window.location.pathname !== path || window.location.search || window.location.hash) {
        window.history.pushState(null, '', path);
    }
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/** @returns {HTMLElement|null} Stable account-page content host. */
function contentHost(): HTMLElement | null {
    return document.getElementById('super-team-page-content');
}

/** @returns {HTMLElement|null} Stable public team-page content host. */
function publicContentHost(): HTMLElement | null {
    return document.getElementById('public-super-team-page-content');
}

/**
 * Height-morph one team page to a new set of nodes.
 */
async function replaceHostContent(host: HTMLElement | null, ...nodes: Array<Node | null | undefined>): Promise<void> {
    if (!host) return;
    await morphElementHeight(host, () => host.replaceChildren(...(nodes.filter(Boolean) as Node[])), {duration: 300});
}

/**
 * Height-morph the account page to a new set of nodes.
 */
async function replaceContent(...nodes: Array<Node | null | undefined>): Promise<void> {
    await replaceHostContent(contentHost(), ...nodes);
}

/**
 * Format one T1–T4 role.
 */
function roleLabel(level: number | string): string {
    const role = Math.max(1, Math.min(4, Number(level) || 1));
    return `T${role} · ${t(`superTeam.roleT${role}`)}`;
}

/**
 * Build bounded role options.
 */
function roleOptions(maximum: number = 4): Array<{ value: string; label: string }> {
    const options: Array<{ value: string; label: string }> = [];
    for (let level = 1; level <= maximum; level++) {
        options.push({value: String(level), label: roleLabel(level)});
    }
    return options;
}

/** @returns {HTMLElement} Loading state. */
function loadingState(): HTMLElement {
    return createLoadingState(t('common.loading'), 'super-team-state');
}

/** @returns {HTMLElement} Empty team-list state. */
function emptyState(): HTMLElement {
    return el('div', {class: 'super-team-state super-team-empty'},
        el('span', {class: 'super-team-empty-icon'}, createIcon('identity')),
        el('strong', {}, t('superTeam.empty')),
        el('span', {}, t('superTeam.emptyHint'))
    );
}

/**
 * Build one quota-style team limit card.
 */
function limitCard(label: string, used: number | string | undefined, limit: number | string | undefined, inherited?: boolean): HTMLElement {
    const boundedLimit = Math.max(0, Number(limit) || 0);
    const boundedUsed = Math.max(0, Number(used) || 0);
    const percent = boundedLimit > 0 ? Math.min(100, (boundedUsed / boundedLimit) * 100) : 100;
    return el('div', {class: 'super-team-limit-card'},
        el('div', {class: 'super-team-limit-heading'},
            el('span', {}, label),
            inherited ? el('span', {class: 'super-team-inherited'}, t('superTeam.inherited')) : null
        ),
        el('strong', {}, `${boundedUsed} / ${boundedLimit}`),
        el('span', {class: 'super-team-limit-track', 'aria-hidden': 'true'},
            el('span', {style: {width: `${percent}%`}})
        )
    );
}

/**
 * Build one global-team catalog card.
 */
function teamCard(team: SuperTeamInfo): HTMLButtonElement {
    const prefix = String(team.prefix || '');
    const locked = resourceWriteLocked(team);
    const locks = team.locks || [];
    const card = el('button', {
            type: 'button', class: 'super-team-card', onclick: () => navigate(prefix)
        },
        el('span', {class: 'super-team-card-icon', 'aria-hidden': 'true'}, createIcon('identity')),
        el('span', {class: 'super-team-card-main'},
            el('span', {class: 'super-team-card-title'},
                el('strong', {}, team.name || prefix),
                el('code', {}, prefix)
            ),
            el('span', {class: 'super-team-card-description'}, team.description || t('superTeam.noDescription'))
        ),
        el('span', {class: 'super-team-card-meta'},
            locked ? el('span', {class: 'super-team-role-badge'},
                t(`resourceLock.${locks.some(lock => lock.mode === 'read') ? 'read' : 'write'}`)) : null,
            team.role_level ? el('span', {class: 'super-team-role-badge'}, roleLabel(team.role_level)) : null,
            el('span', {}, t('superTeam.memberCount', {count: Number(team.member_count) || 0})),
            createIcon('chevron')
        )) as HTMLButtonElement;
    return card;
}

/**
 * Build server-backed previous/next pagination.
 */
function pager(total: number): HTMLElement | null {
    const pages = Math.max(1, Math.ceil(total / pageSize));
    const page = Math.floor(listOffset / pageSize);
    if (pages <= 1) return null;
    const previous = el('button', {
        type: 'button', class: 'renop-pagination-btn', disabled: page === 0,
        onclick: () => {
            listOffset = Math.max(0, listOffset - pageSize);
            void loadList();
        }
    }, t('common.prev'));
    const next = el('button', {
        type: 'button', class: 'renop-pagination-btn', disabled: page >= pages - 1,
        onclick: () => {
            listOffset += pageSize;
            void loadList();
        }
    }, t('common.next'));
    const summary = t('superTeam.pageSummary', {page: page + 1, pages, total});
    return el('nav', {class: 'renop-pagination', 'aria-label': summary},
        previous, el('span', {class: 'renop-pagination-summary'}, summary), next
    );
}

function openCreateDialog(): void {
    const prefix = el('input', {class: 'profile-input', maxlength: '64', autocomplete: 'off'}) as HTMLInputElement;
    const name = el('input', {class: 'profile-input', maxlength: '80', autocomplete: 'off'}) as HTMLInputElement;
    const form = el('div', {class: 'super-team-dialog-form'},
        el('label', {}, el('span', {}, t('superTeam.prefix')), prefix,
            el('small', {}, t('superTeam.prefixHint'))),
        el('label', {}, el('span', {}, t('superTeam.name')), name)
    );
    void RenopDialog.show({
        id: 'super-team-create-dialog', maxWidth: '560px', icon: 'identity',
        title: t('superTeam.create'), body: form,
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<string | boolean | null>) => dialog.close(false)
            },
            {
                text: t('common.create'), className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<string | boolean | null>) => {
                    const target = event.currentTarget as HTMLElement | null;
                    if (!target) return;
                    void runButtonAction(target, async () => {
                        const payload = {
                            prefix: prefix.value.trim().toLowerCase(),
                            name: name.value.trim(),
                        };
                        if (!payload.prefix || !payload.name) {
                            if (!payload.prefix) prefix.focus();
                            else if (!payload.name) name.focus();
                            showAlert(t('superTeam.invalidRequest'), 'error');
                            return;
                        }
                        try {
                            const created = await getSharedSDK().superTeams.createTeam(payload);
                            dialog.close(true);
                            showAlert(t('superTeam.created'), 'success');
                            navigate(created.team?.prefix || payload.prefix);
                        } catch (err) {
                            const error = err as Error;
                            console.error('Failed to create global team', error);
                            showAlert(caughtErrorMessage(error, 'superTeam.createFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
    requestAnimationFrame(() => prefix.focus());
}

async function loadList(): Promise<void> {
    const generation = ++loadGeneration;
    activePrefix = '';
    userSuggestions.detach();
    await replaceContent(loadingState());
    try {
        const [payload, limitsData] = await Promise.all([
            getSharedSDK().superTeams.listTeams(pageSize, listOffset),
            getSharedSDK().superTeams.getLimits(),
        ]);
        const limits = limitsData as SuperTeamLimits;
        if (generation !== loadGeneration) return;
        const teams = Array.isArray(payload.teams) ? (payload.teams as SuperTeamInfo[]) : [];
        const total = Math.max(0, Number(payload.total) || 0);
        if (listOffset > 0 && listOffset >= total) {
            listOffset = Math.max(0, (Math.ceil(total / pageSize) - 1) * pageSize);
            await loadList();
            return;
        }
        const toolbar = el('div', {class: 'super-team-toolbar'},
            el('div', {class: 'super-team-limits'},
                limitCard(t('superTeam.createUsage'), limits.created_count, limits.create_limit, limits.create_limit_inherited),
                limitCard(t('superTeam.joinUsage'), limits.joined_count, limits.join_limit, limits.join_limit_inherited)
            ),
            el('button', {
                type: 'button', class: 'pill-btn pill-btn--primary',
                disabled: Number(limits.created_count || 0) >= Number(limits.create_limit || 0),
                onclick: openCreateDialog
            }, createIcon('plus'), el('span', {}, t('superTeam.create')))
        );
        const list = el('div', {class: 'super-team-grid'}, ...(teams.length ? teams.map(teamCard) : [emptyState()]));
        await replaceContent(toolbar, list, pager(total));
    } catch (err) {
        if (generation !== loadGeneration) return;
        const status = Number((err as { status?: number })?.status) || 0;
        if (status === 401 || status === 403) {
            requestProtectedRouteExit(status);
            return;
        }
        const error = err as Error;
        if (error?.message === 'Unauthorized') return;
        console.error('Failed to load global teams', err);
        await replaceContent(el('div', {class: 'super-team-state is-error'},
            createIcon('warning'), el('span', {}, caughtErrorMessage(err, 'superTeam.loadFailed'))));
    }
}

function openEditDialog(details: SuperTeamDetails): void {
    const name = el('input', {
        class: 'profile-input',
        maxlength: '80',
        value: details.team.name || ''
    }) as HTMLInputElement;
    const description = el('textarea', {
        class: 'profile-input super-team-description-input',
        maxlength: '512',
        rows: '3',
        value: details.team.description || ''
    }) as HTMLTextAreaElement;
    const linksEditor = createPublicProfileLinksEditor(details.team.links);
    void RenopDialog.show({
        id: 'super-team-edit-dialog', maxWidth: '560px', icon: 'edit', title: t('superTeam.edit'),
        body: el('div', {class: 'super-team-dialog-form'},
            el('label', {}, el('span', {}, t('superTeam.name')), name),
            el('label', {}, el('span', {}, t('superTeam.description')), description),
            linksEditor.element
        ),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<string | boolean | null>) => dialog.close(false)
            },
            {
                text: t('common.save'), className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<string | boolean | null>) => {
                    const target = event.currentTarget as HTMLElement | null;
                    if (!target) return;
                    void runButtonAction(target, async () => {
                        const links = linksEditor.value();
                        if (!links) {
                            showAlert(t('profile.linksInvalid'), 'error');
                            return;
                        }
                        try {
                            await getSharedSDK().superTeams.updateTeam(details.team.prefix, {
                                name: name.value.trim(),
                                description: description.value.trim(),
                                links
                            });
                            dialog.close(true);
                            showAlert(t('superTeam.updated'), 'success');
                            await loadDetails(details.team.prefix);
                        } catch (err) {
                            const error = err as Error;
                            showAlert(caughtErrorMessage(error, 'superTeam.updateFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}

function openInviteDialog(details: SuperTeamDetails): void {
    activePrefix = details.team.prefix;
    const input = el('input', {class: 'profile-input', maxlength: '255', autocomplete: 'off'}) as HTMLInputElement;
    const maximum = details.administrator || Number(details.team.role_level) >= 4 ? 4 : 2;
    let selectedLevel = '1';
    const roleSelect = makeCustomSelect(roleOptions(maximum), selectedLevel, (value: string) => {
        selectedLevel = value;
    });
    void RenopDialog.show({
        id: 'super-team-invite-dialog', maxWidth: '520px', icon: 'userPlus', title: t('superTeam.invite'),
        onClose: () => userSuggestions.detach(),
        body: el('div', {class: 'super-team-dialog-form'},
            el('label', {}, el('span', {}, t('superTeam.inviteUser')), input),
            el('label', {}, el('span', {}, t('superTeam.inviteRole')), roleSelect)
        ),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, current: RenopDialog<string | boolean | null>) => current.close(false)
            },
            {
                text: t('superTeam.invite'), className: 'action-btn primary-btn',
                onClick: async (event: Event, current: RenopDialog<string | boolean | null>) => {
                    const target = event.currentTarget as HTMLElement | null;
                    if (!target) return;
                    void runButtonAction(target, async () => {
                        const username = input.value.trim().toLowerCase();
                        if (!username) {
                            input.focus();
                            showAlert(t('superTeam.userRequired'), 'error');
                            return;
                        }
                        try {
                            await getSharedSDK().superTeams.addMembers(details.team.prefix, {
                                users: [username],
                                level: Number(selectedLevel)
                            });
                            current.close(true);
                            showAlert(t(details.administrator ? 'superTeam.memberAdded' : 'superTeam.invited'), 'success');
                            await loadDetails(details.team.prefix);
                        } catch (err) {
                            const error = err as Error;
                            showAlert(caughtErrorMessage(error, 'superTeam.inviteFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
    userSuggestions.attach(input);
    requestAnimationFrame(() => input.focus());
}

async function changeMemberLevel(details: SuperTeamDetails, member: SuperTeamMember, level: string | number): Promise<void> {
    try {
        await getSharedSDK().superTeams.updateMemberLevel(details.team.prefix, member.username, {
            level: Number(level)
        });
        showAlert(t('superTeam.memberUpdated'), 'success');
        await loadDetails(details.team.prefix);
    } catch (err) {
        const error = err as Error;
        showAlert(caughtErrorMessage(error, 'superTeam.memberUpdateFailed'), 'error');
        await loadDetails(details.team.prefix);
    }
}

async function changeMembershipVisibility(details: SuperTeamDetails, member: SuperTeamMember, button: HTMLButtonElement): Promise<void> {
    const visible = member.visible === false;
    await runButtonAction(button, async () => {
        try {
            await getSharedSDK().superTeams.updateVisibility(details.team.prefix, {visible});
            showAlert(t('superTeam.visibilityUpdated'), 'success');
            await loadDetails(details.team.prefix);
        } catch (err) {
            const error = err as Error;
            showAlert(caughtErrorMessage(error, 'superTeam.visibilityFailed'), 'error');
        }
    });
}

async function removeTeamMember(details: SuperTeamDetails, member: SuperTeamMember): Promise<void> {
    const confirmed = window.showConfirm
        ? await window.showConfirm(t('superTeam.removeConfirm', {name: member.username}))
        : window.confirm(t('superTeam.removeConfirm', {name: member.username}));
    if (!confirmed) return;
    try {
        await getSharedSDK().superTeams.removeMember(details.team.prefix, member.username);
        showAlert(t('superTeam.memberRemoved'), 'success');
        await loadDetails(details.team.prefix);
    } catch (err) {
        const error = err as Error;
        showAlert(caughtErrorMessage(error, 'superTeam.memberRemoveFailed'), 'error');
    }
}

function openLeaveTeamDialog(details: SuperTeamDetails): void {
    const prefix = details.team.prefix;
    void RenopDialog.show({
        id: 'super-team-leave-dialog', maxWidth: '460px', icon: 'logout',
        title: t('superTeam.leave'),
        body: el('p', {class: 'super-team-leave-copy'}, t('team.leaveConfirm')),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, current: RenopDialog<string | boolean | null>) => current.close(false)
            },
            {
                text: t('superTeam.leave'), className: 'action-btn primary-btn btn-danger',
                onClick: async (event: Event, current: RenopDialog<string | boolean | null>) => {
                    const target = event.currentTarget as HTMLElement | null;
                    if (!target) return;
                    void runButtonAction(target, async () => {
                        try {
                            await getSharedSDK().superTeams.leaveTeam(prefix);
                            current.close(true);
                            showAlert(t('team.left'), 'success');
                            navigate('');
                        } catch (err) {
                            const error = err as Error;
                            showAlert(caughtErrorMessage(error, 'superTeam.leaveFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}

function memberRow(details: SuperTeamDetails, member: SuperTeamMember, {readOnly = false}: {
    readOnly?: boolean
} = {}): HTMLElement {
    const actorLevel = Number(details.team.role_level) || 0;
    const memberLevel = Number(member.level) || 1;
    const currentUsername = String(localStorage.getItem('username') || '').toLowerCase();
    const own = String(member.username || '').toLowerCase() === currentUsername;
    const visible = member.visible !== false;
    const canManage = !readOnly && !resourceWriteLocked(details.team) && (details.administrator || actorLevel >= 4 ||
        (actorLevel >= 3 && memberLevel < 3));
    const controls = el('div', {class: 'super-team-member-controls'});
    if (canManage && !own) {
        const maximum = details.administrator || actorLevel >= 4 ? 4 : 2;
        controls.appendChild(makeCustomSelect(roleOptions(maximum), String(memberLevel),
            (value: string) => void changeMemberLevel(details, member, value)));
    } else {
        controls.appendChild(el('span', {class: 'super-team-role-badge'}, roleLabel(memberLevel)));
    }
    if (!visible) controls.appendChild(el('span', {class: 'super-team-visibility-badge'},
        createIcon('eye'), el('span', {}, t('superTeam.membershipHidden'))));
    if (own && !readOnly && !resourceWriteLocked(details.team)) {
        const visibilityButton = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => void changeMembershipVisibility(details, member, visibilityButton)
        }, createIcon('eye'), el('span', {}, t(visible ? 'superTeam.hideMembership' : 'superTeam.showMembership'))) as HTMLButtonElement;
        controls.appendChild(visibilityButton);
    }
    if (canManage && !own) {
        controls.appendChild(el('button', {
            type: 'button', class: 'icon-btn is-danger', title: t('common.remove'),
            ariaLabel: t('common.remove'),
            onclick: () => void removeTeamMember(details, member)
        }, createIcon('delete')));
    }
    return el('div', {class: 'super-team-member-row'},
        el('span', {class: 'super-team-member-name'},
            createUserIdentity(member.username, {avatar: true}),
            el('small', {}, t(`superTeam.roleT${memberLevel}Desc`))
        ),
        controls
    );
}

async function deleteTeam(details: SuperTeamDetails): Promise<void> {
    const confirmed = window.showConfirm
        ? await window.showConfirm(t('superTeam.deleteConfirm', {prefix: details.team.prefix}))
        : window.confirm(t('superTeam.deleteConfirm', {prefix: details.team.prefix}));
    if (!confirmed) return;
    try {
        await getSharedSDK().superTeams.deleteTeam(details.team.prefix);
        showAlert(t('superTeam.deleted'), 'success');
        navigate('');
    } catch (err) {
        const error = err as Error;
        showAlert(caughtErrorMessage(error, 'superTeam.deleteFailed'), 'error');
    }
}

interface TeamDetailContentOptions {
    publicView?: boolean;
    quotaStatus?: PublicationQuotaStatusData | null;
}

function teamDetailContent(
    details: SuperTeamDetails,
    prefix: string,
    {publicView = false, quotaStatus = null}: TeamDetailContentOptions = {}
): Array<HTMLElement | null> {
    const team = details.team || {prefix};
    const actorLevel = Number(team.role_level) || 0;
    const locked = resourceWriteLocked(team);
    const generation = loadGeneration;
    const canOwn = !publicView && !locked && (details.administrator || actorLevel >= 4);
    const canManage = !publicView && !locked && (details.administrator || actorLevel >= 3);
    const actions = el('div', {class: 'super-team-detail-actions'});
    actions.appendChild(createTicketReportButton({format: 'superteam', name: team.prefix || prefix}, actorLevel >= 4));
    if (!publicView && !locked && actorLevel > 0 && actorLevel < 4) actions.appendChild(el('button', {
        type: 'button', class: 'pill-btn pill-btn--ghost-danger pill-btn--sm',
        onclick: () => openLeaveTeamDialog(details)
    }, createIcon('logout'), el('span', {}, t('superTeam.leave'))));
    if (canManage) actions.appendChild(el('button', {
        type: 'button', class: 'pill-btn pill-btn--primary pill-btn--sm', onclick: () => openInviteDialog(details)
    }, createIcon('userPlus'), el('span', {}, t('superTeam.invite'))));
    if (canOwn) {
        actions.append(
            el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm',
                onclick: () => openEditDialog(details)
            }, createIcon('edit'), el('span', {}, t('common.edit'))),
            el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--danger pill-btn--sm',
                onclick: () => void deleteTeam(details)
            }, createIcon('delete'), el('span', {}, t('common.delete')))
        );
    }
    if (details.moderator && cachedIsLoggedIn) actions.appendChild(createResourceLockButton({
        locks: team.locks, name: team.prefix || prefix,
        request: (mode: string, reason: string, reasonText: string) => mode
            ? putProto<ResourceLockRequestData, ResourceLockDtoData>(
                `/api/super-teams/${encodeURIComponent(team.prefix || prefix)}/locks`,
                ResourceLockRequest,
                {mode, reason, reason_text: reasonText},
                ResourceLockDto
            ).then(({response}) => response)
            : apiRequest(
                `/api/super-teams/${encodeURIComponent(team.prefix || prefix)}/locks`,
                {method: 'DELETE'}
            ),
        onSuccess: () => {
            if (generation !== loadGeneration) return;
            return publicView ? loadPublicSuperTeamPage() : loadDetails(prefix);
        },
    }));
    const hero = el('section', {class: 'super-team-detail-hero'},
        el('button', {
            type: 'button', class: 'super-team-back',
            onclick: publicView ? () => navigateBack() : () => navigate('')
        }, createIcon('chevronLeft'), el('span', {}, t(publicView ? 'nav.backPrevious' : 'superTeam.back'))),
        el('div', {class: 'super-team-detail-heading'},
            el('span', {class: 'super-team-detail-icon'}, createIcon('identity')),
            el('div', {}, el('span', {class: 'super-team-prefix'}, team.prefix || prefix),
                el('h2', {}, team.name || prefix),
                el('p', {}, team.description || t('superTeam.noDescription')),
                createPublicProfileLinks(team.links)),
            actions.childElementCount ? actions : null
        ),
        el('div', {class: 'super-team-facts'},
            actorLevel ? el('span', {}, roleLabel(actorLevel)) : null,
            el('span', {}, t('superTeam.memberCount', {count: Number(team.member_count) || 0})),
            team.created_by
                ? createUserIdentity(team.created_by, {template: 'superTeam.createdBy'})
                : null
        )
    );
    const members = Array.isArray(details.members) ? details.members : [];
    const memberSection = el('section', {class: 'super-team-members-section'},
        el('header', {}, el('div', {}, el('h3', {}, t('superTeam.members')),
            el('p', {}, t('superTeam.membersHint')))),
        el('div', {class: 'super-team-member-list'},
            ...members.map(member => memberRow(details, member, {readOnly: publicView})))
    );
    const quotaPanel = quotaStatus ? createPublicationQuotaPanel(quotaStatus, {
        editable: Boolean(details.administrator) && !locked,
        onEdit: () => void openPublicationQuotaDialog({
            ownerType: 'super_team', ownerKey: team.prefix || prefix,
            onSaved: () => void loadDetails(prefix),
        }),
    }) : null;
    return [hero, createResourceLockNotices(team.locks), quotaPanel, createSuperTeamResourcesSection(team.prefix || prefix), memberSection];
}

async function loadDetails(prefix: string): Promise<void> {
    const generation = ++loadGeneration;
    activePrefix = prefix;
    userSuggestions.detach();
    await replaceContent(loadingState());
    try {
        const teamPromise = getSharedSDK().superTeams.getTeam(prefix, true);
        const quotaPromise = getSharedSDK().quota.getSuperTeam(prefix).catch((err: { status?: number }) => {
            if (err?.status === 403) return null;
            throw err;
        });
        const [teamData, quotaData] = await Promise.all([teamPromise, quotaPromise]);
        const details = teamData as SuperTeamDetails;
        const quotaStatus = quotaData as PublicationQuotaStatusData | null;
        if (generation !== loadGeneration) return;
        await replaceContent(...teamDetailContent(details, prefix, {quotaStatus}));
    } catch (err) {
        if (generation !== loadGeneration) return;
        const status = Number((err as { status?: number })?.status) || 0;
        if (status === 401 || status === 403) {
            requestProtectedRouteExit(status);
            return;
        }
        const error = err as Error;
        if (error?.message === 'Unauthorized') return;
        console.error('Failed to load global team', err);
        await replaceContent(el('div', {class: 'super-team-state is-error'},
            createIcon('warning'), el('span', {}, caughtErrorMessage(err, 'superTeam.loadFailed'))));
    }
}

/** Load the active global-team account page. */
export async function loadSuperTeamCenterPage(): Promise<void> {
    const route = superTeamRouteFromPath();
    if (!route) return;
    if (route.prefix) await loadDetails(route.prefix);
    else await loadList();
}

/**
 * Load the active public global-team page.
 */
export async function loadPublicSuperTeamPage(): Promise<void> {
    const route = publicSuperTeamRouteFromPath();
    const host = publicContentHost();
    if (!route || !host) return;
    const generation = ++loadGeneration;
    activePrefix = '';
    userSuggestions.detach();
    await replaceHostContent(host, loadingState());
    try {
        const data = await getSharedSDK().superTeams.getTeam(route.prefix, false);
        const details = data as SuperTeamDetails;
        if (generation !== loadGeneration) return;
        await replaceHostContent(host, ...teamDetailContent(details, route.prefix, {publicView: true}));
    } catch (err) {
        const error = err as Error;
        if (generation !== loadGeneration) return;
        console.error('Failed to load public global team', error);
        await replaceHostContent(host, el('div', {class: 'super-team-state is-error'},
            createIcon('warning'), el('span', {}, caughtErrorMessage(error, 'superTeam.loadFailed'))));
    }
}

function openProfileSuperTeamLimitsDialog(
    username: string,
    limits: SuperTeamLimits,
    onSaved?: ((saved: SuperTeamLimits) => void) | null
): void {
    const limitInput = (value: number | string | undefined, inherited?: boolean): HTMLInputElement => el('input', {
        class: 'cfg-input', type: 'number', min: '0', max: '1000', step: '1',
        value: inherited ? '' : String(value ?? ''),
        placeholder: `${t('superTeam.inherited')} (${Math.max(0, Number(value) || 0)})`
    }) as HTMLInputElement;

    const createLimit = limitInput(limits.create_limit, limits.create_limit_inherited);
    const joinLimit = limitInput(limits.join_limit, limits.join_limit_inherited);
    const fields = el('div', {class: 'cfg-fields'},
        createFieldRow(t('superTeam.createLimit'), t('superTeam.createLimitHint'), createLimit),
        createFieldRow(t('superTeam.joinLimit'), t('superTeam.joinLimitHint'), joinLimit)
    );

    const readLimit = (input: HTMLInputElement): number | null => {
        const raw = input.value.trim();
        if (!raw) return -1;
        const value = Number(raw);
        return Number.isSafeInteger(value) && value >= 0 && value <= 1000 ? value : null;
    };

    void RenopDialog.show({
        id: 'profile-super-team-limits-dialog', maxWidth: '620px', icon: 'identity',
        title: t('superTeam.profileLimitsTitle'), body: fields,
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<string | boolean | null>) => dialog.close(false)
            },
            {
                text: t('common.save'), className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<string | boolean | null>) => {
                    const target = event.currentTarget as HTMLElement | null;
                    if (!target) return;
                    void runButtonAction(target, async () => {
                        const create = readLimit(createLimit);
                        const join = readLimit(joinLimit);
                        if (create === null || join === null) {
                            showAlert(t('superTeam.invalidRequest'), 'error');
                            return;
                        }
                        try {
                            const saved = await getSharedSDK().superTeams.updateUserLimits(username, {
                                create_limit: create,
                                join_limit: join
                            });
                            dialog.close(true);
                            showAlert(t('audit.action.SUPER_TEAM_LIMIT'), 'success');
                            if (typeof onSaved === 'function') onSaved(saved as SuperTeamLimits);
                        } catch (err) {
                            const error = err as Error;
                            showAlert(caughtErrorMessage(error, 'superTeam.settingsSaveFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}

/**
 * Build effective global-team limits for an authorized profile view.
 */
export function createProfileSuperTeamLimits(
    limits: SuperTeamLimits | null | undefined,
    {
        showManage = false,
        editable = false,
        ownerKey = '',
        onSaved = null,
    }: ProfileSuperTeamLimitsOptions = {}
): HTMLElement | null {
    if (!limits) return null;
    const body: Node[] = [
        limitCard(t('superTeam.createUsage'), limits.created_count, limits.create_limit, limits.create_limit_inherited),
        limitCard(t('superTeam.joinUsage'), limits.joined_count, limits.join_limit, limits.join_limit_inherited),
    ];
    if (showManage) body.push(el('button', {
        type: 'button', class: 'pill-btn pill-btn--soft', onclick: openSuperTeamCenter
    }, t('superTeam.openTeams')));
    if (editable && ownerKey) body.push(el('button', {
        type: 'button', class: 'pill-btn pill-btn--soft',
        onclick: () => openProfileSuperTeamLimitsDialog(ownerKey, limits, onSaved)
    }, createIcon('edit'), el('span', {}, t('common.edit'))));
    return el('div', {class: 'profile-settings-section profile-super-team-limits'},
        el('div', {class: 'profile-section-card-header'},
            el('div', {class: 'profile-section-icon', 'aria-hidden': 'true'}, createIcon('identity')),
            el('div', {class: 'profile-section-meta'},
                el('h3', {class: 'profile-section-title'}, t('superTeam.profileLimitsTitle')),
                el('p', {class: 'profile-section-desc'}, t('superTeam.profileLimitsDesc'))
            )
        ),
        el('div', {class: 'profile-section-body super-team-profile-limit-body'}, ...body)
    );
}
