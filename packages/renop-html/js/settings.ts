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
import {showAlert, showConfirm} from './alert.js';
import {el} from '@renop/ui/dom';
import {morphElementHeight} from '@renop/ui/height-anim';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {apiRequest, fetchProto, putProto} from './api.js';
import {buildInput, createSection} from './cfg-ui.js';
import {createCallout, createFieldRow, createIcon, createSkeleton} from './components.js';
import {exitProtectedRouteOnDenial} from './protected-route.js';
import {logout} from './auth.js';
import {restartApp} from './dashboard.js';
import {getSharedSDK} from './sdk-client.js';
import {
    CacheSettings,
    CaptchaSettings,
    FrontendConfig,
    IndexDomainSettings,
    IPDatabaseConfig,
    LegalSettings,
    MavenDomainConfig,
    OAuthSettings,
    ProxyConfig,
    PublicationQuotaConfig,
    RegistrationConfig,
    ServerConfig,
    SettingsDomainsResponse,
    StorageConfig,
    SuperTeamConfig,
    TrafficLimitConfig,
    UpdaterConfig
} from '@renop/proto';
import {OAuthServerSettings} from '@renop/proto/oauth-server';
import {renderCaptchaSettings} from './settings/captcha.js';
import {renderLegalSettings} from './settings/legal.js';
import {renderCacheSettings} from './settings/cache.js';
import {renderRegistrationSettings} from './settings/registration.js';
import {renderMavenDomainSettings} from './settings/maven-domains.js';
import {renderOAuthSettings} from './settings/oauth.js';
import {renderMailSettings} from './settings/mail.js';
import {renderTrafficLimitSettings} from './settings/traffic-limit.js';
import {renderAboutSettings} from './settings/about.js';
import {renderIPDatabaseSettings} from './settings/ip-database.js';
import {renderProxySettings as _renderProxySettings} from './settings/proxy.js';
import {renderStorageSettings as _renderStorageSettings} from './settings/storage.js';
import {renderUpdaterSettings as _renderUpdaterSettings} from './settings/updater.js';
import {renderIndexSettings as _renderIndexSettings} from './settings/index.js';
import {renderServerSettings as _renderServerSettings} from './settings/server.js';
import {initSettingsSearch} from './settings/search.js';
import {settingsGroupFor, settingsGroups} from './settings/navigation.js';
import {caughtErrorMessage, LocalizedResponseError, responseErrorMessage} from './response-errors.js';

// Note: currentConfig.avatar_max_size_bytes = Math.round(n * 1048576)
function renderServerSettings(container: HTMLElement, data: any, changed: () => void) {
    return _renderServerSettings(container, data, changed);
}

function renderProxySettings(container: HTMLElement, data: any, changed: () => void) {
    return _renderProxySettings(container, data, changed);
}

function renderStorageSettings(container: HTMLElement, data: any, changed: () => void) {
    return _renderStorageSettings(container, data, changed);
}

function renderUpdaterSettings(container: HTMLElement, data: any, changed: () => void) {
    return _renderUpdaterSettings(container, data, changed, containerManaged);
}

function renderIndexSettings(container: HTMLElement) {
    return _renderIndexSettings(container);
}

export interface SettingsDraftState {
    domain: string;
    draft: Record<string, any>;
    isDirty: boolean;
}

export interface SettingsPageDefinition {
    label: string;
    render: (container: HTMLElement, options?: any) => Promise<void> | void;
}

export type SettingsDomain =
    | 'frontend'
    | 'server'
    | 'storage'
    | 'proxy'
    | 'updater'
    | 'index'
    | 'super_teams'
    | 'publication_quota'
    | 'maven_domains'
    | 'traffic_limit'
    | 'ip_database'
    | 'cache'
    | 'captcha'
    | 'legal';
const DOMAIN_MESSAGE_TYPES = {
    frontend: FrontendConfig,
    server: ServerConfig,
    storage: StorageConfig,
    proxy: ProxyConfig,
    updater: UpdaterConfig,
    index: IndexDomainSettings,
    super_teams: SuperTeamConfig,
    publication_quota: PublicationQuotaConfig,
    maven_domains: MavenDomainConfig,
    traffic_limit: TrafficLimitConfig,
    ip_database: IPDatabaseConfig,
} as Record<string, any>;

const SETTINGS_PAGES: Record<string, {
    label: string;
    render: (container: HTMLElement, data: any, changed: () => void) => void | Promise<void>
}> = Object.freeze({
    captcha: {label: 'captcha.title', render: renderCaptchaSettings},
    legal: {label: 'legal.title', render: renderLegalSettings},
    frontend: {label: 'settings.domainFrontend', render: renderFrontendSettings},
    server: {label: 'settings.domainServer', render: renderServerSettings},
    proxy: {label: 'settings.domainProxy', render: renderProxySettings},
    traffic_limit: {label: 'trafficLimit.settingsTitle', render: renderTrafficLimitSettings},
    ip_database: {label: 'ipDatabase.title', render: renderIPDatabaseSettings},
    storage: {label: 'settings.domainStorage', render: renderStorageSettings},
    oauth_providers: {label: 'oauth.settingsTitle', render: renderOAuthSettings},
    super_teams: {label: 'superTeam.settingsTitle', render: renderSuperTeamSettings},
    publication_quota: {label: 'publicationQuota.settingsTitle', render: renderPublicationQuotaSettings},
    maven_domains: {label: 'maven.healthSettings', render: renderMavenDomainSettings},
    cache: {label: 'cache.title', render: renderCacheSettings},
    mail: {label: 'mail.title', render: renderMailSettings},
    registration: {label: 'registration.settingsTitle', render: renderRegistrationSettings},
    updater: {label: 'settings.domainUpdater', render: renderUpdaterSettings},
    index: {label: 'settings.domainIndex', render: renderIndexSettings},
    about: {label: 'settings.groupAbout', render: renderAboutSettings},
});

const drafts: Map<string, { config: any; initial: any }> = new Map();
let currentDomain: string | null = null;
let currentConfig: any = null;
let domainsList: string[] = [];
let activeFetchId = 0;
let discoveryId = 0;
let accountGeneration = 0;
let settingsOwner = '';
let saving = false;
let containerManaged = false;
let buttonsBound = false;

/** @param {string} domain - Domain key. @returns {string} Localized page name. */
function domainLabel(domain: string): string {
    const page = SETTINGS_PAGES[domain];
    const labels = [page ? page.label : domain];
    if (domain === 'frontend') labels.push('legal.title');
    if (domain === 'storage') labels.push('settings.domainIndex');
    return labels.map(label => t(label)).join(' · ');
}

/** @param {object|undefined} draft - Page draft. @returns {boolean} Whether it differs from saved state. */
function dirtyDraft(draft: any): boolean {
    return Boolean(draft && JSON.stringify(draft.config) !== JSON.stringify(draft.initial));
}

/** @returns {void} Refresh save state, current-page metadata, and draft markers. */
function enableSave(): void {
    const dirty = dirtyDraft(currentDomain ? drafts.get(currentDomain) : undefined);
    const save = document.getElementById('settings-save-btn') as HTMLButtonElement | null;
    if (save) {
        save.disabled = saving || !currentConfig || !dirty || currentDomain === 'index' || currentDomain === 'about';
        save.classList.toggle('is-saving', saving);
    }
    const reset = document.getElementById('settings-reset-btn') as HTMLButtonElement | null;
    if (reset) reset.disabled = saving || !currentConfig || !dirty;
    const status = document.getElementById('settings-draft-status');
    if (status) status.textContent = t(saving ? 'settings.saving' : dirty ? 'settings.unsaved' : 'settings.upToDate');
    for (const button of document.querySelectorAll<HTMLButtonElement>('#settings-subnav [data-settings-domain]')) {
        const domain = button.dataset.settingsDomain || '';
        const hasDraft = dirtyDraft(drafts.get(domain));
        button.classList.toggle('has-draft', hasDraft);
        button.setAttribute('aria-label', domainLabel(domain) + (hasDraft ? ` · ${t('settings.unsaved')}` : ''));
        button.disabled = saving;
    }
    const groups = settingsGroups(domainsList);
    for (const button of document.querySelectorAll<HTMLButtonElement>('#settings-nav [data-settings-group]')) {
        const group = groups.find(group => group.id === button.dataset.settingsGroup);
        const hasDraft = group?.domains.some(domain => dirtyDraft(drafts.get(domain)));
        button.classList.toggle('has-draft', Boolean(hasDraft));
        button.setAttribute('aria-label', t(group ? group.label : '') + (hasDraft ? ` · ${t('settings.unsaved')}` : ''));
        button.disabled = saving;
    }
    const form = document.getElementById('settings-form-container') as HTMLElement | null;
    if (form) (form as any).inert = saving;
    const picker = document.querySelector<HTMLButtonElement>('#settings-page-picker button');
    if (picker) picker.disabled = saving;
    for (const button of document.querySelectorAll<HTMLButtonElement>('#settings-pagination button')) {
        const index = (currentDomain ? domainsList.indexOf(currentDomain) : -1) + Number(button.dataset.step);
        button.disabled = saving || index < 0 || index >= domainsList.length;
    }
}

/** @returns {void} Render categories with independently editable subpages. */
function renderDomainNavigation(): void {
    const nav = document.getElementById('settings-nav');
    if (!nav) return;
    const groups = settingsGroups(domainsList);
    const active = settingsGroupFor(currentDomain || '', groups);
    const openGroup = (group?: { id: string; domains: string[]; label: string }) => {
        if (group && group.id !== active?.id) void loadDomainSettings(group.domains[0], true);
    };
    const existingButtons = Array.from(nav.querySelectorAll<HTMLButtonElement>(':scope > .settings-nav-item') || []);
    const isMatching = existingButtons.length === groups.length &&
        existingButtons.every((btn, i) => btn.dataset?.settingsGroup === groups[i].id);
    if (isMatching) {
        existingButtons.forEach((btn, i) => {
            const group = groups[i];
            if (group.id === active?.id) {
                btn.setAttribute('aria-current', 'page');
            } else {
                btn.removeAttribute('aria-current');
            }
            const label = btn.firstElementChild;
            if (label && label.textContent !== t(group.label)) label.textContent = t(group.label);
            btn.onclick = () => openGroup(group);
        });
    } else {
        nav.replaceChildren(...groups.map(group => el('button', {
            type: 'button', class: 'settings-nav-item', 'data-settings-group': group.id,
            'aria-current': group.id === active?.id ? 'page' : null,
            onclick: () => openGroup(group)
        }, el('span', {}, t(group.label)), el('span', {class: 'settings-draft-dot', 'aria-hidden': 'true'}))));
    }
    const subnav = document.getElementById('settings-subnav');
    const sublist = subnav?.querySelector('.settings-subnav-list') || subnav;
    if (subnav && sublist) {
        const activeDomains = active?.domains || [];
        const open = activeDomains.length >= 2;
        subnav.dataset.open = String(open);
        subnav.setAttribute('aria-hidden', String(!open));
        subnav.inert = !open;
        if (open) {
            const existingSub = Array.from(sublist.querySelectorAll<HTMLButtonElement>(':scope > .settings-nav-item') || []);
            const sameGroup = existingSub.length === activeDomains.length &&
                existingSub.every((btn, i) => btn.dataset?.settingsDomain === activeDomains[i]);
            if (sameGroup) {
                existingSub.forEach((btn, i) => {
                    const domain = activeDomains[i];
                    if (domain === currentDomain) {
                        btn.setAttribute('aria-current', 'page');
                    } else {
                        btn.removeAttribute('aria-current');
                    }
                    const label = btn.firstElementChild;
                    if (label && label.textContent !== domainLabel(domain)) label.textContent = domainLabel(domain);
                    btn.onclick = () => {
                        if (domain !== currentDomain) void loadDomainSettings(domain, true);
                    };
                });
            } else {
                sublist.replaceChildren(...activeDomains.map((domain, index) => el('button', {
                        type: 'button', class: 'settings-nav-item settings-subnav-item',
                        'data-settings-domain': domain,
                        style: `--subnav-index:${index}`,
                        'aria-current': domain === currentDomain ? 'page' : null,
                        onclick: () => {
                            if (domain !== currentDomain) void loadDomainSettings(domain, true);
                        }
                    }, el('span', {class: 'settings-subnav-label'}, domainLabel(domain)),
                    el('span', {class: 'settings-draft-dot', 'aria-hidden': 'true'}))));
            }
        }
    }

    const picker = document.getElementById('settings-page-picker');
    if (picker) {
        const select = makeCustomSelect(groups.map(group => ({value: group.id, label: t(group.label)})),
            active?.id || '', id => openGroup(groups.find(group => group.id === id)));
        select.querySelector('button')?.setAttribute('aria-label', t('settings.sections'));
        picker.replaceChildren(select);
    }
    const heading = document.getElementById('settings-page-title');
    if (heading) heading.textContent = currentDomain ? domainLabel(currentDomain) : t('settings.title');
    const pager = document.getElementById('settings-pagination');
    if (pager) pager.replaceChildren(...(currentDomain ? [
        el('button', {
            type: 'button', class: 'renop-pagination-btn', 'data-step': '-1',
            onclick: () => void loadDomainSettings(domainsList[domainsList.indexOf(currentDomain!) - 1], true)
        }, t('common.prev')),
        el('span', {class: 'renop-pagination-summary'}, t('settings.sectionPage', {
            page: domainsList.indexOf(currentDomain!) + 1, pages: domainsList.length
        })),
        el('button', {
            type: 'button', class: 'renop-pagination-btn', 'data-step': '1',
            onclick: () => void loadDomainSettings(domainsList[domainsList.indexOf(currentDomain!) + 1], true)
        }, t('common.next'))
    ] : []));
    enableSave();
}

/** @param {string} message - Localized error or empty state. @param {Function} retry - Retry action. @returns {void} */
function settingsLoadState(message: string, retry?: () => void) {
    document.getElementById('settings-form-container')?.replaceChildren(el('div', {
            class: 'settings-load-state',
            role: 'status'
        },
        createIcon('warning'), el('p', {}, message),
        el('button', {type: 'button', class: 'pill-btn pill-btn--soft', onclick: retry}, t('offline.retryBtn'))));
}

/**
 * Parse the settings domain from the current route.
 * @param {string} [pathname=window.location?.pathname] - Candidate path.
 * @returns {string} Settings domain identifier or an empty string.
 */
export function settingsDomainFromPath(pathname: string = window.location?.pathname || ""): string | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (!normalized.startsWith('/settings/')) return '';
    const segment = normalized.slice('/settings/'.length);
    if (!segment || segment.includes('/')) return '';
    try {
        return decodeURIComponent(segment).trim();
    } catch {
        return '';
    }
}

async function handleSearchSelect(entry: any) {
    if (!entry || !entry.domain) return;
    await loadDomainSettings(entry.domain, false);

    setTimeout(() => {
        const container = document.getElementById('settings-form-container');
        if (!container) return;

        const targetTitle = t(entry.title) || entry.title;
        const targetSection = t(entry.section) || entry.section;

        let foundEl = null;

        const labels = container.querySelectorAll('.cfg-field-label, label, .cfg-toggle-title');
        for (const label of labels) {
            if (label.textContent && (label.textContent.includes(targetTitle) || targetTitle.includes(label.textContent.trim()))) {
                foundEl = label.closest('.cfg-field, .cfg-toggle, .cfg-section') || label;
                break;
            }
        }

        if (!foundEl) {
            const sectionHeaders = container.querySelectorAll('.cfg-section-title, .cfg-section-header');
            for (const header of sectionHeaders) {
                if (header.textContent && (header.textContent.includes(targetSection) || targetSection.includes(header.textContent.trim()))) {
                    foundEl = header.closest('.cfg-section') || header;
                    break;
                }
            }
        }

        if (foundEl) {
            const parentSection = foundEl.closest('.cfg-section.is-collapsed');
            if (parentSection) {
                parentSection.querySelector<HTMLElement>('.cfg-section-header')?.click();
            }

            foundEl.scrollIntoView({behavior: 'smooth', block: 'center'});
            foundEl.classList.add('settings-search-highlight');
            setTimeout(() => {
                foundEl?.classList.remove('settings-search-highlight');
            }, 2500);
        }
    }, 150);
}

/** Discover permitted pages; each page loads only its own configuration. */
export async function initSettings() {
    if (saving) return;
    if (!buttonsBound) {
        buttonsBound = true;
        initSettingsSearch(handleSearchSelect, () => domainsList);
        document.getElementById('settings-save-btn')?.addEventListener('click', saveDomainSettings);
        document.getElementById('settings-reset-btn')?.addEventListener('click', async () => {
            const domain = currentDomain;
            if (!domain || saving || !dirtyDraft(drafts.get(domain)) || !await showConfirm(t('settings.discardConfirm'))) return;
            if (domain !== currentDomain || saving) return;
            drafts.delete(domain);
            await loadDomainSettings(domain);
        });
        document.getElementById('settings-restart-btn')?.addEventListener('click', async () => {
            if (!saving && await showConfirm(t('settings.confirmRestart'))) await restartApp();
        });
    }
    const requestId = ++discoveryId;
    try {
        const [{response, data}, updater] = await Promise.all([
            fetchProto('/api/settings/domains', SettingsDomainsResponse),
            getSharedSDK().system.getUpdateStatus().catch(() => null),
        ]);
        if (requestId !== discoveryId) return;
        containerManaged = updater?.status === 'disabled';
        const restart = document.getElementById('settings-restart-btn') as HTMLButtonElement | null;
        if (restart) {
            restart.disabled = containerManaged;
            restart.title = containerManaged ? t('updater.containerManaged') : '';
        }
        if (exitProtectedRouteOnDenial(response)) {
            if (response.status === 401) void logout('kicked');
            return;
        }
        if (!response.ok || !data) throw new LocalizedResponseError(await responseErrorMessage(response, 'settings.loadFailed'), response.status);
        domainsList = settingsGroups([...(data.domains || []), 'about'].filter(domain => Object.hasOwn(SETTINGS_PAGES, domain)))
            .flatMap(group => group.domains);
        for (const domain of drafts.keys()) if (!domainsList.includes(domain)) drafts.delete(domain);
        const domainFromPath = settingsDomainFromPath();
        currentDomain = (domainFromPath && domainsList.includes(domainFromPath)) ? domainFromPath
            : ((currentDomain && domainsList.includes(currentDomain)) ? currentDomain : domainsList[0] || null);
        renderDomainNavigation();
        if (currentDomain) await loadDomainSettings(currentDomain);
        else settingsLoadState(t('settings.noSections'), () => void initSettings());
    } catch (error) {
        if (requestId === discoveryId) settingsLoadState(caughtErrorMessage(error, 'settings.loadFailed'), () => void initSettings());
    }
}

/** @param {string} domain - Known page key. @returns {Promise<{response: Response, data: object|null}>} Configuration response. */
async function fetchDomainSettings(domain: string): Promise<{ response: Response; data: any }> {
    if (domain === 'about') return {response: new Response(null, {status: 200}), data: {}};
    if (domain === 'traffic_limit') return fetchProto('/api/settings/traffic-limit', TrafficLimitConfig);
    if (domain === 'ip_database') return fetchProto('/api/settings/ip-database', IPDatabaseConfig);
    if (domain === 'oauth_providers') {
        const [result, serverResult] = await Promise.all([
            fetchProto('/api/settings/oauth-providers', OAuthSettings),
            fetchProto('/api/settings/oauth-server', OAuthServerSettings, {logoutOnForbidden: false}).catch(() => ({response: new Response(null, {status: 200}), data: null})),
        ]);
        if (result?.data?.providers) {
            result.data.providers = result.data.providers.filter(p => p.type !== 'github' || p.client_id || p.enabled || p.client_secret_configured);
        }
        if (result?.data) {
            (result.data as any).server = {
                enabled: Boolean(serverResult?.data?.enabled),
                issuer: serverResult?.data?.issuer || '',
            };
        }
        return result;
    }
    if (domain === 'legal') return fetchProto('/api/settings/legal', LegalSettings);
    if (domain === 'registration') return fetchProto('/api/settings/registration', RegistrationConfig);
    if (domain === 'cache') return fetchProto('/api/settings/cache', CacheSettings, {logoutOnForbidden: false});
    if (domain === 'captcha') return fetchProto('/api/settings/captcha', CaptchaSettings, {logoutOnForbidden: false});
    const MessageType = DOMAIN_MESSAGE_TYPES[domain];
    if (MessageType) return fetchProto(`/api/settings/domain/${domain}`, MessageType);
    const response = await apiRequest(`/api/settings/${domain.replaceAll('_', '-')}`, {}, {logoutOnForbidden: false});
    return {response, data: response.ok ? await response.json() : null};
}

/** @param {string} domain - Page to open. @param {boolean} [focus=false] - Focus the page heading after navigation. @returns {Promise<void>} */
async function loadDomainSettings(domain: string, focus = false) {
    if (saving || !domainsList.includes(domain)) return;
    const fetchId = ++activeFetchId;
    currentDomain = domain;
    currentConfig = null;
    renderDomainNavigation();
    if (window.location?.pathname?.startsWith('/settings')) {
        const path = `/settings/${encodeURIComponent(domain)}`;
        if (window.location.pathname !== path || window.location.search || window.location.hash) {
            window.history?.replaceState?.(null, '', path);
        }
    }
    const container = document.getElementById('settings-form-container');
    if (!container) return;
    container.setAttribute('aria-busy', 'true');
    container.inert = true;
    if (!container.firstElementChild) container.replaceChildren(createSkeleton('form', 2));
    try {
        let draft = drafts.get(domain);
        const fresh = !dirtyDraft(draft);
        if (fresh) {
            const {response, data} = await fetchDomainSettings(domain);
            if (fetchId !== activeFetchId) return;
            if (exitProtectedRouteOnDenial(response)) {
                if (response.status === 401) void logout('kicked');
                return;
            }
            if (!response.ok || !data) throw new LocalizedResponseError(await responseErrorMessage(response, 'settings.loadFailed'), response.status);
            draft = {config: data, initial: structuredClone(data)};
            drafts.set(domain, draft);
        }
        if (fetchId !== activeFetchId || !draft) return;
        currentConfig = draft.config;
        renderSettingsForm(domain, currentConfig);
        if (fresh) draft.initial = structuredClone(draft.config);
        enableSave();
    } catch (error) {
        if (fetchId === activeFetchId) settingsLoadState(caughtErrorMessage(error, 'settings.loadFailed'), () => void loadDomainSettings(domain));
    } finally {
        if (fetchId === activeFetchId) {
            container.setAttribute('aria-busy', 'false');
            container.inert = false;
            if (focus) document.getElementById('settings-page-title')?.focus();
        }
    }
}

/** @param {string} domain - Known page key. @param {object} data - Mutable page configuration. @returns {void} */
function renderSettingsForm(domain: string, data: any) {
    const container = document.getElementById('settings-form-container');
    if (!container) return;
    void morphElementHeight(container, () => {
        container.replaceChildren();
        SETTINGS_PAGES[domain].render(container, data, enableSave);
    }, {duration: 280});
}

/**
 * Render global per-account team creation and membership limits.
 * @param {HTMLElement} container - Service settings stack.
 * @param {{create_limit?: number, join_limit?: number}} data - Mutable global team limits.
 * @returns {void}
 */
function renderSuperTeamSettings(container: HTMLElement, data: any) {
    const wrap = el('div', {class: 'cfg-layout'});
    const section = createSection(
        createIcon('identity'),
        t('superTeam.settingsTitle'),
        t('superTeam.settingsSubtitle'),
        {defaultCollapsed: true}
    );
    const fields = section.querySelector('.cfg-fields') as HTMLElement;
    const createLimit = buildInput('number', Number(data.create_limit) || 5, '5', event => {
        const value = Number(event.target.value);
        if (!Number.isInteger(value) || value < 1 || value > 1000) return;
        data.create_limit = value;
        enableSave();
    });
    createLimit.min = '1';
    createLimit.max = '1000';
    const joinLimit = buildInput('number', Number(data.join_limit) || 20, '20', event => {
        const value = Number(event.target.value);
        if (!Number.isInteger(value) || value < 1 || value > 1000) return;
        data.join_limit = value;
        enableSave();
    });
    joinLimit.min = '1';
    joinLimit.max = '1000';
    fields.append(
        createFieldRow(t('superTeam.createLimit'), t('superTeam.createLimitHint'), createLimit),
        createFieldRow(t('superTeam.joinLimit'), t('superTeam.joinLimitHint'), joinLimit)
    );
    wrap.appendChild(section);
    container.appendChild(wrap);
}

/**
 * Render global publication quota defaults inherited by accounts and global teams.
 * @param {HTMLElement} container - Service settings stack.
 * @param {{file_limit?: number, byte_limit?: number, publication_limit?: number, period?: string}} data - Mutable quota defaults.
 * @returns {void}
 */
function renderPublicationQuotaSettings(container: HTMLElement, data: any) {
    const wrap = el('div', {class: 'cfg-layout'});
    const section = createSection(
        createIcon('database'),
        t('publicationQuota.settingsTitle'),
        t('publicationQuota.settingsSubtitle'),
        {defaultCollapsed: true}
    );
    const fields = section.querySelector('.cfg-fields') as HTMLElement;
    const fileLimit = buildInput('number', Number.isFinite(Number(data.file_limit)) ? Number(data.file_limit) : 600, '600', event => {
        const value = Number(event.target.value);
        if (!Number.isSafeInteger(value) || value < 1 || value > 10000000) return;
        data.file_limit = value;
        enableSave();
    });
    fileLimit.min = '1';
    fileLimit.max = '10000000';
    const byteLimit = buildInput('number', Math.round(Number(data.byte_limit || 0) / (1024 * 1024)), '40', event => {
        const value = Number(event.target.value);
        if (!Number.isSafeInteger(value) || value < 1 || value > 1073741824) return;
        data.byte_limit = value * 1024 * 1024;
        enableSave();
    });
    byteLimit.min = '1';
    byteLimit.max = '1073741824';
    const publicationLimit = buildInput('number', Number.isFinite(Number(data.publication_limit)) ? Number(data.publication_limit) : 20, '20', event => {
        const value = Number(event.target.value);
        if (!Number.isSafeInteger(value) || value < 1 || value > 1000000) return;
        data.publication_limit = value;
        enableSave();
    });
    publicationLimit.min = '1';
    publicationLimit.max = '1000000';
    const period = makeCustomSelect([
        {value: 'day', label: t('publicationQuota.period.day')},
        {value: 'week', label: t('publicationQuota.period.week')},
        {value: 'month', label: t('publicationQuota.period.month')},
        {value: 'lifetime', label: t('publicationQuota.period.lifetime')},
    ], data.period || 'month', value => {
        data.period = value;
        enableSave();
    });
    fields.append(
        createFieldRow(t('publicationQuota.filesLimit'), t('publicationQuota.filesLimitHint'), fileLimit),
        createFieldRow(t('publicationQuota.storageLimitMiB'), t('publicationQuota.storageLimitHint'), byteLimit),
        createFieldRow(t('publicationQuota.publicationLimit'), t('publicationQuota.publicationLimitHint'), publicationLimit),
        createFieldRow(t('publicationQuota.period'), t('publicationQuota.periodHint'), period)
    );
    wrap.appendChild(section);
    container.appendChild(wrap);
}

/**
 * Renders frontend domain settings (identity, branding, compliance).
 * @param {HTMLElement} container - Form container element.
 * @param {object} data - FrontendConfig fields.
 * @returns {void}
 */
function renderFrontendSettings(container: HTMLElement, data: any) {
    const currentConfig = data;
    const wrap = el('div', {class: 'cfg-layout'});

    const identitySection = createSection(
        createIcon('identity'),
        t('settings.identity'),
        t('settings.identityDesc')
    );
    const identityFields = identitySection.querySelector('.cfg-fields') as HTMLElement;

    const idInput = buildInput('text', data.id, 'e.g. my-renop', e => {
        currentConfig.id = e.target.value;
        enableSave();
    });
    identityFields.appendChild(createFieldRow(t('settings.instanceId'), t('settings.instanceIdHint'), idInput));

    const titleInput = buildInput('text', data.title, 'e.g. My Maven Repository', e => {
        currentConfig.title = e.target.value;
        enableSave();
    });
    identityFields.appendChild(createFieldRow(t('settings.titleLabel'), t('settings.titleHint'), titleInput));

    const descInput = buildInput('text', data.description, t('settings.descHint'), e => {
        currentConfig.description = e.target.value;
        enableSave();
    });
    identityFields.appendChild(createFieldRow(t('settings.descLabel'), t('settings.descHint'), descInput));

    const brandSection = createSection(
        createIcon('branding'),
        t('settings.branding'),
        t('settings.brandingDesc')
    );
    const brandFields = brandSection.querySelector('.cfg-fields') as HTMLElement;

    const orgWebInput = buildInput('text', data.organization_website, 'https://example.com', e => {
        currentConfig.organization_website = e.target.value;
        enableSave();
    });
    brandFields.appendChild(createFieldRow(t('settings.orgWeb'), t('settings.orgWebHint'), orgWebInput));

    const orgLogoInput = buildInput('text', data.organization_logo, 'https://example.com/logo.png', e => {
        currentConfig.organization_logo = e.target.value;
        enableSave();
    });
    brandFields.appendChild(createFieldRow(t('settings.orgLogo'), t('settings.orgLogoHint'), orgLogoInput));

    const bgInput = buildInput('text', data.background_url, 'https://example.com/bg.jpg', e => {
        currentConfig.background_url = e.target.value;
        enableSave();
    });
    brandFields.appendChild(createFieldRow(t('settings.bgUrl'), t('settings.bgUrlHint'), bgInput));

    const typographySection = createSection(
        createIcon('fileFont'),
        t('settings.typography'),
        t('settings.typographyDesc')
    );
    const typographyFields = typographySection.querySelector('.cfg-fields') as HTMLElement;
    const fontOptions = [
        {value: 'system', label: t('settings.fontSystem')},
        {value: 'inter', label: t('settings.fontInter')},
        {value: 'noto_sans', label: t('settings.fontNotoSans')},
        {value: 'open_sans', label: t('settings.fontOpenSans')},
        {value: 'source_sans', label: t('settings.fontSourceSans')},
        {value: 'custom', label: t('settings.fontCustom')}
    ];
    currentConfig.font_preset = data.font_preset || 'system';
    currentConfig.font_url = data.font_url || '';
    currentConfig.font_css = data.font_css || '';
    const fontUrlInput = buildInput('url', currentConfig.font_url, 'https://example.com/font.woff2', e => {
        currentConfig.font_url = e.target.value;
        enableSave();
    });
    const fontUrlRow = createFieldRow(t('settings.fontUrl'), t('settings.fontUrlHint'), fontUrlInput);

    const fontCssTextarea = el('textarea', {
        class: 'cfg-input',
        style: {minHeight: '70px', fontFamily: 'monospace', fontSize: '0.85rem', width: '100%', resize: 'vertical'},
        placeholder: '@font-face { ... }',
        value: currentConfig.font_css
    });
    fontCssTextarea.addEventListener('input', (e: Event) => {
        currentConfig.font_css = (e.target as HTMLTextAreaElement).value;
        enableSave();
    });
    const fontCssRow = createFieldRow(t('settings.fontCss'), t('settings.fontCssHint'), fontCssTextarea);

    /**
     * Shows the resource URL only for the custom webfont mode.
     * @returns {void}
     */
    function updateFontUrlVisibility() {
        const custom = currentConfig.font_preset === 'custom';
        fontUrlRow.hidden = !custom;
        fontUrlInput.required = custom;
    }

    const fontSelect = makeCustomSelect(fontOptions, currentConfig.font_preset, value => {
        currentConfig.font_preset = value;
        updateFontUrlVisibility();
        enableSave();
    });
    typographyFields.appendChild(createFieldRow(
        t('settings.fontPreset'),
        t('settings.fontPresetHint'),
        fontSelect
    ));
    typographyFields.appendChild(fontUrlRow);
    typographyFields.appendChild(fontCssRow);
    typographySection.appendChild(createCallout('info', t('settings.fontApplyHint'), 'info'));
    updateFontUrlVisibility();

    const complianceSection = createSection(
        createIcon('compliance'),
        t('settings.compliance'),
        t('settings.complianceDesc')
    );
    const complianceFields = complianceSection.querySelector('.cfg-fields') as HTMLElement;

    const icpInput = buildInput('text', data.icp_license, 'e.g. 京ICP备XXXXXXXX号', e => {
        currentConfig.icp_license = e.target.value;
        enableSave();
    });
    complianceFields.appendChild(createFieldRow(t('settings.icpLicense'), t('settings.icpLicenseHint'), icpInput));

    const publicSecurityFilingInput = buildInput('text', data.public_security_filing, 'e.g. 京公网安备XXXXXXXXXXXXXX号', e => {
        currentConfig.public_security_filing = e.target.value;
        enableSave();
    });
    complianceFields.appendChild(createFieldRow(
        t('settings.publicSecurityFiling'),
        t('settings.publicSecurityFilingHint'),
        publicSecurityFilingInput
    ));

    wrap.appendChild(identitySection);
    wrap.appendChild(brandSection);
    wrap.appendChild(typographySection);
    wrap.appendChild(complianceSection);
    container.appendChild(wrap);
    if (data.legal) renderLegalSettings(container, data.legal, enableSave);
}









/** Persist only the active page; lock editing until its response has settled. */
export async function saveDomainSettings() {
    const domain = currentDomain;
    if (!domain) return;
    const draft = drafts.get(domain), generation = accountGeneration;
    if (saving || !currentConfig || !dirtyDraft(draft) || !draft || domain === 'index' || domain === 'about') return;
    const invalid = document.querySelector('#settings-form-container input:invalid:not([data-mail-test]), #settings-form-container textarea:invalid');
    if (invalid) {
        for (const section of document.querySelectorAll('#settings-form-container .cfg-section.is-collapsed')) {
            if (section.contains(invalid)) section.querySelector<HTMLElement>('.cfg-section-header')?.click();
        }
        (invalid as HTMLInputElement | HTMLTextAreaElement).reportValidity();
        return;
    }
    const submitted = structuredClone(draft.config) as { providers: Array<{ type?: string; [key: string]: any }>; [key: string]: any };
    saving = true;
    enableSave();
    try {
        let response, savedData;
        if (domain === 'oauth_providers') {
            const hasGitHub = submitted.providers.some(p => p.type === 'github');
            const providersToSend = hasGitHub ? submitted.providers : [
                ...submitted.providers,
                {
                    id: 'github',
                    type: 'github',
                    name: 'GitHub',
                    enabled: false,
                    client_id: '',
                    callback_url: '',
                    clear_client_secret: true,
                    clear_revocation_secret: true
                }
            ];
            const promises: [Promise<any>, Promise<any>?] = [
                putProto('/api/settings/oauth-providers', OAuthSettings,
                    {providers: providersToSend, replace_providers: true}, OAuthSettings)
            ];
            if (submitted.server) {
                promises.push(putProto('/api/settings/oauth-server', OAuthServerSettings, {
                    enabled: Boolean(submitted.server.enabled),
                    issuer: String(submitted.server.issuer || '').trim()
                }, OAuthServerSettings));
            }
            const [providersResult, serverResult] = await Promise.all(promises);
            response = !providersResult.response?.ok ? providersResult.response : (serverResult?.response?.ok ? serverResult.response : (serverResult?.response || providersResult.response));
            if (providersResult.response?.ok && (!serverResult || serverResult.response?.ok)) {
                savedData = {
                    providers: providersResult.data?.providers && !hasGitHub
                        ? providersResult.data.providers.filter((p: any) => p.type !== 'github')
                        : (providersResult.data?.providers || providersToSend),
                    server: serverResult?.data || submitted.server
                };
            }
        } else if (domain === 'legal') {
            ({
                response,
                data: savedData
            } = await putProto('/api/settings/legal', LegalSettings, submitted, LegalSettings));
        } else if (domain === 'traffic_limit') {
            ({
                response,
                data: savedData
            } = await putProto('/api/settings/traffic-limit', TrafficLimitConfig, submitted, TrafficLimitConfig));
        } else if (domain === 'ip_database') {
            ({
                response,
                data: savedData
            } = await putProto('/api/settings/ip-database', IPDatabaseConfig, submitted, IPDatabaseConfig));
        } else if (domain === 'registration') {
            ({
                response,
                data: savedData
            } = await putProto('/api/settings/registration', RegistrationConfig, submitted, RegistrationConfig));
        } else if (domain === 'cache') {
            ({
                response,
                data: savedData
            } = await putProto('/api/settings/cache', CacheSettings, submitted, CacheSettings, {logoutOnForbidden: false}));
        } else if (domain === 'captcha') {
            ({
                response,
                data: savedData
            } = await putProto('/api/settings/captcha', CaptchaSettings, submitted, CaptchaSettings, {logoutOnForbidden: false}));
        } else if (DOMAIN_MESSAGE_TYPES[domain]) {
            ({response} = await putProto(`/api/settings/domain/${domain}`, DOMAIN_MESSAGE_TYPES[domain], submitted));
        } else {
            response = await apiRequest(`/api/settings/${domain.replaceAll('_', '-')}`, {
                method: 'PUT', headers: {'Content-Type': 'application/json'},
                body: JSON.stringify(domain === 'oauth_providers' ? {providers: submitted.providers} : submitted),
            }, {logoutOnForbidden: false});
            if (response.ok) savedData = await response.json();
        }
        if (generation !== accountGeneration) return;
        if (!response.ok) throw new LocalizedResponseError(await responseErrorMessage(response, 'settings.saveFailed'), response.status);
        draft.config = savedData || submitted;
        if (domain === 'cache') Object.assign(draft.config, {password: '', clear_password: false});
        if (domain === 'mail') draft.config.clear_secrets = {};
        currentConfig = draft.config;
        renderSettingsForm(domain, currentConfig);
        draft.initial = structuredClone(draft.config);
        if (domain === 'oauth_providers') window.dispatchEvent(new Event('oauthProvidersChanged'));
        if (domain === 'legal' || domain === 'frontend' && submitted.legal) window.dispatchEvent(new Event('legalSettingsChanged'));
        if (domain === 'captcha') window.dispatchEvent(new Event('captchaSettingsChanged'));
        showAlert(t('settings.savedSuccess'), 'success');
    } catch (error) {
        if (generation === accountGeneration) showAlert(caughtErrorMessage(error, 'settings.saveFailed'), 'error');
    } finally {
        if (generation === accountGeneration) {
            saving = false;
            enableSave();
        }
    }
}

window.addEventListener('beforeunload', event => {
    if ([...drafts.values()].some(dirtyDraft)) {
        event.preventDefault();
        event.returnValue = '';
    }
});
window.addEventListener('languageChanged', () => {
    if (domainsList.length) {
        renderDomainNavigation();
        if (currentDomain && currentConfig) {
            renderSettingsForm(currentDomain, currentConfig);
            enableSave();
        }
    }
});
window.addEventListener('authChanged', (event: Event) => {
    const user = (event as CustomEvent).detail;
    if (user?.isLoggedIn && user.isManager && user.username === settingsOwner) return;
    settingsOwner = user?.isLoggedIn && user.isManager ? user.username : '';
    accountGeneration++;
    activeFetchId++;
    discoveryId++;
    drafts.clear();
    currentDomain = null;
    currentConfig = null;
    saving = false;
    domainsList = [];
    document.getElementById('settings-form-container')?.replaceChildren();
    renderDomainNavigation();
});

export function getActiveSettingsDomain(): string {
    return currentDomain || 'server';
}

export function setActiveSettingsDomain(domain: string): void {
    currentDomain = domain;
}

export function getSettingsDraft(domain: string): Record<string, any> | undefined {
    return drafts.get(domain);
}

export function setSettingsDraft(domain: string, draft: { config: any; initial: any } | Record<string, any>): void {
    drafts.set(domain, draft as { config: any; initial: any });
}

export function clearSettingsDraft(domain: string): void {
    drafts.delete(domain);
}

export function hasDirtyDraft(domain: string): boolean {
    return dirtyDraft(drafts.get(domain));
}
