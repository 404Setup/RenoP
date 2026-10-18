/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from './i18n.ts';
import {showAlert} from './alert.ts';
import {fetchProto, putProto} from './api.ts';
import {logout} from './auth.ts';
import {
    MavenRepositoriesResponse,
    ProxyConfig,
    Repository,
    RepositoryDownloadStatisticsResponse,
    RepositoryPublicationReviewsResponse,
} from '@renop/proto';
import {el, retriggerClass} from '@renop/ui/dom';
import {createEmptyState, createSkeleton} from './components.ts';
import {getRepositoryFormat} from './repository-formats.ts';
import {paginateRepositoryNames, sortedRepositoryNames} from './repository-list.ts';
import {responseErrorMessage} from './response-errors.ts';
import {exitProtectedRouteOnDenial} from './protected-route.ts';
import {
    GlobalProxyConfig,
    RepositoriesConfig,
    RepositorySettingsEntry,
    SaveRepoSettingsOptions,
} from './repositories/types.ts';
import {openRepositoryCreateDialog as openModularRepositoryCreateDialog} from './repositories/create-dialog.ts';
import {buildRepositoryListToolbar, buildRepositoryPagination} from './repositories/list-controls.ts';
import {buildRepoSection} from './repositories/repo-section.ts';

export * from './repositories/types.ts';

let currentConfig: RepositoriesConfig | null = null;
let initialReposMap: Record<string, RepositorySettingsEntry> = {};
let globalProxyConfig: GlobalProxyConfig = {selected: '', proxies: []};
const saveSeqByRepo = new Map<string, number>();
const selectedRepositoryEngines = new Set<string>();
const repositoryPageSize = 10;
let repositoryPage = 0;

/**
 * Renders a repository-list skeleton placeholder in the repositories container.
 */
function renderRepositoriesSkeleton(): void {
    const container = document.getElementById('repositories-container');
    if (!container) return;
    container.classList.remove('is-content-entering');
    container.innerHTML = '';
    container.appendChild(createSkeleton('repo', 2));
}

function handleDeniedResponse(response: Response): boolean {
    if (exitProtectedRouteOnDenial(response)) {
        if (response.status === 401) void logout('kicked');
        return true;
    }
    return false;
}

/**
 * Loads package repositories from the API and renders the repositories settings UI.
 */
export async function initRepositories(): Promise<void> {
    renderRepositoriesSkeleton();
    try {
        const [repositoriesResult, proxyResult, statisticsResult, reviewResult] = await Promise.all([
            fetchProto('/api/settings/repositories', MavenRepositoriesResponse),
            fetchProto('/api/settings/domain/proxy', ProxyConfig),
            fetchProto('/api/settings/repositories/download-statistics', RepositoryDownloadStatisticsResponse),
            fetchProto('/api/settings/repositories/publication-reviews', RepositoryPublicationReviewsResponse),
        ]);
        const {response, data} = repositoriesResult;
        if (proxyResult.response.ok && proxyResult.data) {
            globalProxyConfig = proxyResult.data as GlobalProxyConfig;
        }
        if (response.ok && data) {
            const repos = (data.repositories || {}) as Record<string, RepositorySettingsEntry>;
            const statistics = (statisticsResult?.response?.ok && (statisticsResult?.data as { repositories?: Record<string, boolean> })?.repositories)
                ? (statisticsResult.data as { repositories: Record<string, boolean> }).repositories
                : {};
            const reviews = (reviewResult?.response?.ok && (reviewResult?.data as { repositories?: Record<string, string> })?.repositories)
                ? (reviewResult.data as { repositories: Record<string, string> }).repositories
                : {};
            for (const [name, repository] of Object.entries(repos)) {
                const format = getRepositoryFormat(repository.format);
                repository._download_statistics_enabled = typeof statistics[name] === 'boolean'
                    ? statistics[name]
                    : !format.disableDownloadStatistics;
                repository._publication_review = typeof reviews[name] === 'string' ? reviews[name] : 'off';
            }
            currentConfig = {repositories: repos};
            initialReposMap = JSON.parse(JSON.stringify(repos));
            renderRepositories(document.getElementById('repositories-container'), currentConfig);
        } else if (exitProtectedRouteOnDenial(response)) {
            if (response.status === 401) void logout('kicked');
        }
    } catch (e) {
        console.error('Failed to load repositories', e);
    }
}

/**
 * Renders all package repository sections (or empty state) into the container.
 */
function renderRepositories(container: HTMLElement | null, data: RepositoriesConfig): void {
    if (!container) return;
    if (!data.repositories) data.repositories = {};

    const originalHeight = container.offsetHeight;
    if (originalHeight > 0) {
        container.style.minHeight = `${originalHeight}px`;
    }

    try {
        const layout = el('div', {class: 'cfg-layout'});
        const allKeys = sortedRepositoryNames(data.repositories);
        const filteredKeys = sortedRepositoryNames(data.repositories, selectedRepositoryEngines);
        const page = paginateRepositoryNames(filteredKeys, repositoryPage, repositoryPageSize);
        repositoryPage = page.page;

        if (allKeys.length === 0) {
            layout.appendChild(createEmptyState(t('repos.noRepos')));
        } else if (filteredKeys.length === 0) {
            layout.appendChild(createEmptyState(t('repos.noFilteredRepos')));
        }

        page.names.forEach(repoKey => {
            const repo = data.repositories![repoKey];
            layout.appendChild(buildRepoSection({
                repoKey,
                repo,
                getGlobalProxyConfig: () => globalProxyConfig,
                saveRepoSettings,
                onDenied: handleDeniedResponse,
                onDeleted: (deletedKey, section) => {
                    if (data.repositories) delete data.repositories[deletedKey];
                    delete initialReposMap[deletedKey];
                    saveSeqByRepo.delete(deletedKey);
                    animateRemoveRepoSection(section, container, data);
                },
                onMigrated: initRepositories,
            }));
        });

        container.replaceChildren();
        retriggerClass(container, 'is-content-entering');
        if (allKeys.length > 0) {
            container.appendChild(buildRepositoryListToolbar(selectedRepositoryEngines, () => {
                repositoryPage = 0;
                renderRepositories(container, data);
            }));
        }
        container.appendChild(layout);
        const pagination = buildRepositoryPagination(page, nextPage => {
            repositoryPage = nextPage;
            renderRepositories(container, data);
        });
        if (pagination) container.appendChild(pagination);
    } finally {
        container.style.minHeight = '';
    }
}

function animateRemoveRepoSection(section: HTMLElement | null, container: HTMLElement, data: RepositoriesConfig): void {
    if (!section) {
        renderRepositories(container, data);
        return;
    }
    section.classList.add('cfg-section--leaving');
    section.style.pointerEvents = 'none';
    let settled = false;
    const finish = (): void => {
        if (settled) return;
        settled = true;
        renderRepositories(container, data);
    };
    const onEnd = (e: AnimationEvent): void => {
        if (e.target !== section) return;
        section.removeEventListener('animationend', onEnd as EventListener);
        finish();
    };
    section.addEventListener('animationend', onEnd as EventListener);
    setTimeout(finish, 380);
}

function animateAddRepoSection(container: HTMLElement | null, data: RepositoriesConfig, repoKey: string): void {
    if (!container) return;
    selectedRepositoryEngines.clear();
    const keys = sortedRepositoryNames(data.repositories);
    repositoryPage = Math.max(0, Math.floor(keys.indexOf(repoKey) / repositoryPageSize));
    renderRepositories(container, data);
    const section = Array.from(container.querySelectorAll('.cfg-section'))
        .find(candidate => (candidate as HTMLElement).dataset.repository === repoKey) as HTMLElement | undefined;
    if (!section) return;
    section.classList.add('cfg-section--entering');
    section.addEventListener('animationend', () => {
        section.classList.remove('cfg-section--entering');
    }, {once: true});
    setTimeout(() => section.classList.remove('cfg-section--entering'), 450);
}

function openRepositoryCreateDialog(): void {
    openModularRepositoryCreateDialog({
        getConfig: () => currentConfig,
        setConfig: config => {
            currentConfig = config;
        },
        saveRepoSettings,
        onCreated: (container, config, repoName) => {
            animateAddRepoSection(container, config, repoName);
        },
    });
}

document.getElementById('btn-add-repository')?.addEventListener('click', openRepositoryCreateDialog);

/**
 * Persists a single repository via PUT. Skips the request when unchanged (unless creating).
 */
async function saveRepoSettings(
    repoKey: string,
    repo: RepositorySettingsEntry,
    options: SaveRepoSettingsOptions = {},
): Promise<boolean> {
    const {silent = false, isCreate = false} = options;
    const seq = (saveSeqByRepo.get(repoKey) || 0) + 1;
    saveSeqByRepo.set(repoKey, seq);
    try {
        const orig = initialReposMap[repoKey];
        if (orig && !isCreate && JSON.stringify(orig) === JSON.stringify(repo)) {
            if (!silent && saveSeqByRepo.get(repoKey) === seq) {
                showAlert(t('repos.savedSuccess'), 'success');
            }
            return true;
        }

        const payload = JSON.parse(JSON.stringify(repo));
        const {response} = await putProto(
            `/api/settings/repositories/${encodeURIComponent(repoKey)}`,
            Repository,
            payload,
        );
        if (saveSeqByRepo.get(repoKey) !== seq) {
            return true;
        }
        if (response.ok) {
            initialReposMap[repoKey] = payload;
            window.dispatchEvent(new CustomEvent('repositorySettingsChanged', {
                detail: {repository: repoKey, format: payload.format},
            }));
            if (!silent) {
                showAlert(t('repos.savedSuccess'), 'success');
            }
            return true;
        }
        showAlert(await responseErrorMessage(response, 'repos.saveFailed'), 'error');
        return false;
    } catch {
        if (saveSeqByRepo.get(repoKey) === seq) {
            showAlert(t('repos.saveFailed'), 'error');
        }
        return false;
    }
}

window.addEventListener('languageChanged', () => {
    if (currentConfig && document.getElementById('repositories-container')) {
        renderRepositories(document.getElementById('repositories-container'), currentConfig);
    }
});
