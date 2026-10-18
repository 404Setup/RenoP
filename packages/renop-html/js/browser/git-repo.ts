/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';
import {createActionButton} from '../components/button.ts';
import {createFieldRow, createIcon, createToggleRow, RenopDialog} from '../components.ts';
import {showAlert} from '../alert.ts';
import {cachedIsLoggedIn, cachedIsManager, cachedPermissions, canUpdateRepo} from '../auth.ts';
import {t} from '../i18n.ts';
import {deleteProto, fetchProto, postProto, putProto} from '../api.ts';
import {
    GitRepoPolicyResponse,
    type GitRepoPolicyResponseData,
    GitRepoQuotaRequest,
    type GitRepoQuotaRequestData,
    GitRepoRegisterRequest,
    type GitRepoRegisterRequestData,
    GitRepoSetLockRequest,
    type GitRepoSetLockRequestData,
    type RepoDetailsResponseData,
    ReviewTaskDto,
    type ReviewTaskDtoData,
    StatusOk,
    type StatusOkData
} from '@renop/proto';
import {caughtErrorMessage, localizedResponseError} from '../response-errors.ts';
import {decodePathSegment, formatBytes} from './utils.ts';
import {
    ensureRepositoryView,
    hideRepositoryView,
    replaceRepositoryView,
    setRepositoryViewBusy
} from './repository-view.ts';
import {
    createProtocolAction,
    createProtocolBackLink,
    createProtocolCatalogSection,
    createProtocolError,
    createProtocolFactsSection,
    createProtocolHero,
    createProtocolStatCard,
    createProtocolStateBadge,
    createProtocolStatsGrid
} from './protocol-ui.ts';

let container: HTMLElement | null = null;
let currentSequence = 0;
let activePath = '';
let activeDetails: RepoDetailsResponseData | null = null;
let activeNavigate: ((path: string) => void) | null = null;

export function hideGitRepoRepositoryView(): void {
    currentSequence++;
    activePath = '';
    activeDetails = null;
    activeNavigate = null;
    hideRepositoryView(container);
}

if (typeof window !== 'undefined') {
    window.addEventListener('languageChanged', () => {
        if (container && !container.hidden && activePath && activeDetails && activeNavigate) {
            void renderGitRepoRepository(activePath, activeDetails, activeNavigate);
        }
    });
}

/**
 * Render the dedicated dashboard view for GitHub and GitLab artifact mirror repositories.
 * @param path - Browser path.
 * @param details - Repository details.
 * @param navigate - Navigation callback.
 */
export async function renderGitRepoRepository(
    path: string,
    details: RepoDetailsResponseData,
    navigate: (path: string) => void
): Promise<void> {
    const seq = ++currentSequence;
    activePath = path;
    activeDetails = details;
    activeNavigate = navigate;
    const parts = path.split('/').filter(Boolean).map(decodePathSegment);
    const repoName = parts[0] || details?.name || '';
    const isUpstreamRepo = parts.length >= 3;
    const targetRepo = isUpstreamRepo ? `${parts[1]}/${parts[2]}` : '';

    container = ensureRepositoryView(container, {
        id: 'git-repo-repository-view',
        className: 'git-repo-repository-view',
        create: true,
        mountResolver: () => (document.querySelector('.browser-column') ||
            document.querySelector('.file-list-container')?.parentElement || null) as HTMLElement | null
    });
    if (!container) return;
    container.hidden = false;
    setRepositoryViewBusy(container, true);

    try {
        let policyUrl = `/api/git-repo/repositories/${encodeURIComponent(repoName)}/policy`;
        if (isUpstreamRepo) {
            policyUrl += `?target_repo=${encodeURIComponent(targetRepo)}`;
        }

        const {response, data: policyData} = await fetchProto(policyUrl, GitRepoPolicyResponse);
        if (seq !== currentSequence) return;

        let policy: GitRepoPolicyResponseData = {
            mode: 'lax',
            max_version_size_bytes: 300 * 1024 * 1024,
            max_daily_traffic_bytes: 25 * 1024 * 1024 * 1024,
            retain_latest_workflow_runs: true,
            retain_latest_releases: true,
            quota_request_cooldown_hours: 72,
            owner: '',
            registered_repos: [],
            daily_traffic_today_bytes: 0,
            target_repo: targetRepo,
            is_locked: false
        };

        if (response?.ok && policyData) {
            policy = {...policy, ...policyData};
        }

        const isStrict = policy.mode === 'strict';
        const isGitLab = details?.format === 'gitlab';
        const iconName = isGitLab ? 'repositoryGitlab' : 'repositoryGithub';

        if (isUpstreamRepo) {
            // Upstream repository view (/repoName/owner/repo)
            const upstreamBase = isGitLab ? `https://gitlab.com/${targetRepo}` : `https://github.com/${targetRepo}`;
            const actions: HTMLElement[] = [];

            if (cachedIsLoggedIn) {
                actions.push(createActionButton(
                    t('repos.gitApplyQuota'),
                    () => openQuotaRequestDialog(repoName, targetRepo, policy, () => renderGitRepoRepository(path, details, navigate)),
                    {icon: 'database', class: 'pill-btn pill-btn--soft pill-btn--sm'}
                ));
            }

            const canModerate = cachedIsManager || cachedPermissions?.some(p =>
                p.identifier?.includes('admin') || p.identifier?.includes('moderate') || p.identifier?.includes(repoName)
            );
            if (canModerate) {
                actions.push(createActionButton(
                    policy.is_locked ? (t('repos.gitUnlockResource') || 'Unlock Resource') : (t('repos.gitLockResource') || 'Lock Resource'),
                    () => openLockDialog(repoName, targetRepo, !!policy.is_locked, () => renderGitRepoRepository(path, details, navigate)),
                    {
                        icon: 'fileLock',
                        class: policy.is_locked ? 'pill-btn pill-btn--danger pill-btn--sm' : 'pill-btn pill-btn--soft pill-btn--sm'
                    }
                ));
            }

            actions.push(createProtocolAction({
                label: 'Upstream',
                icon: 'externalLink',
                variant: 'soft',
                href: upstreamBase,
                external: true
            }));

            const badges = [
                createProtocolStateBadge(isStrict ? t('repos.gitModeStrict') : t('repos.gitModeLax'), isStrict ? 'pending' : 'success'),
                ...(policy.is_locked ? [createProtocolStateBadge(t('resourceLock.blocked'), 'deprecated', 'fileLock')] : [])
            ];

            const hero = createProtocolHero({
                backButton: createProtocolBackLink({
                    path: `/${encodeURIComponent(repoName)}`,
                    label: repoName,
                    navigate
                }),
                kicker: isGitLab ? 'GitLab' : 'GitHub',
                icon: iconName,
                title: targetRepo,
                badges,
                actions
            });

            // 4 Unified Stats Cards for this repository
            const maxTraffic = Number(policy.max_daily_traffic_bytes) || 0;
            const usedTraffic = Number(policy.daily_traffic_today_bytes) || 0;
            const trafficPercent = maxTraffic > 0 ? Math.min(100, Math.round((usedTraffic / maxTraffic) * 100)) : 0;
            const maxVersionSize = Number(policy.max_version_size_bytes) || 0;

            const statsGrid = createProtocolStatsGrid([
                createProtocolStatCard({
                    label: t('repos.gitDailyTraffic'),
                    value: maxTraffic > 0
                        ? `${formatBytes(usedTraffic)} / ${formatBytes(maxTraffic)}`
                        : `${formatBytes(usedTraffic)} (${t('repos.gitUnlimited')})`,
                    progress: maxTraffic > 0 ? {
                        percent: trafficPercent,
                        variant: trafficPercent > 90 ? 'danger' : trafficPercent > 70 ? 'warning' : 'normal'
                    } : null
                }),
                createProtocolStatCard({
                    label: t('repos.gitMaxVersionSize'),
                    value: maxVersionSize > 0 ? formatBytes(maxVersionSize) : t('repos.gitUnlimited')
                }),
                createProtocolStatCard({
                    label: t('repos.gitRetainWorkflows'),
                    value: policy.retain_latest_workflow_runs ? `✓ ${t('common.active')}` : `✕ ${t('common.inactive')}`
                }),
                createProtocolStatCard({
                    label: t('repos.gitQuotaCooldown'),
                    value: `${policy.quota_request_cooldown_hours || 72}h`
                })
            ]);

            const policyFacts = createProtocolFactsSection(t('repos.gitPolicyTitle'), [
                {label: t('repos.gitMode'), value: isStrict ? t('repos.gitModeStrict') : t('repos.gitModeLax')},
                {label: t('repos.gitRetainReleases'), value: policy.retain_latest_releases ? t('common.yes') : t('common.no')},
                {label: t('repos.gitRetainWorkflows'), value: policy.retain_latest_workflow_runs ? t('common.yes') : t('common.no')},
                {label: t('repos.gitQuotaCooldown'), value: `${policy.quota_request_cooldown_hours || 72}h`},
                policy.owner ? {label: t('superTeam.projectOwner'), value: policy.owner, code: true} : null,
                policy.super_team_prefix ? {label: t('repos.gitSuperTeam'), value: policy.super_team_prefix, code: true} : null
            ]);

            const root = [hero, statsGrid, policyFacts];
            await replaceRepositoryView(container, root, {duration: 280, enterDuration: 420});
        } else {
            // Overview page (/repoName)
            const actions: HTMLElement[] = [];

            if (canUpdateRepo(repoName)) {
                actions.push(createActionButton(
                    t('repos.gitApplyRegister'),
                    () => openRegisterDialog(repoName, isGitLab, () => renderGitRepoRepository(path, details, navigate)),
                    {icon: 'plus', class: 'pill-btn pill-btn--primary pill-btn--sm'}
                ));
            }

            const badges = [
                createProtocolStateBadge(isStrict ? t('repos.gitModeStrict') : t('repos.gitModeLax'), isStrict ? 'pending' : 'success'),
                ...(policy.super_team_prefix ? [createProtocolStateBadge(policy.super_team_prefix, 'tag', 'identity')] : [])
            ];

            const hero = createProtocolHero({
                kicker: isGitLab ? 'GitLab' : 'GitHub',
                icon: iconName,
                title: repoName,
                description: isGitLab ? t('repos.formatGitlabDesc') : t('repos.formatGithubDesc'),
                badges,
                actions
            });

            const registeredList: string[] = policy.registered_repos || [];
            const catalogItems = registeredList.map(repoSlug => ({
                name: repoSlug,
                href: `/${encodeURIComponent(repoName)}/${repoSlug}`,
                icon: iconName,
                badges: [
                    createProtocolStateBadge(isGitLab ? 'GitLab' : 'GitHub', 'tag', iconName)
                ]
            }));

            const reposSection = createProtocolCatalogSection({
                title: t('repos.gitRegisteredRepos'),
                items: catalogItems,
                navigate,
                emptyText: t('repos.gitRegisteredEmpty'),
                emptyHint: isStrict ? t('repos.gitRegisterDialogHint') : undefined,
                emptyIcon: iconName
            });

            const root = [hero, reposSection];
            await replaceRepositoryView(container, root, {duration: 280, enterDuration: 420});
        }
    } catch (err) {
        console.error('Failed to render git repository dashboard', err);
        if (seq === currentSequence) {
            await replaceRepositoryView(container, createProtocolError({
                title: t('browser.errorState')
            }));
        }
    } finally {
        if (seq === currentSequence) {
            setRepositoryViewBusy(container, false);
        }
    }
}

function openRegisterDialog(repoName: string, isGitLab: boolean, onComplete?: () => void): void {
    if (!cachedIsLoggedIn) {
        showAlert(t('repos.gitLoginRequired'), 'error');
        return;
    }

    const input = el('input', {
        type: 'text',
        class: 'cfg-input',
        placeholder: 'owner/repository',
        required: true,
        style: {width: '100%'}
    }) as HTMLInputElement;

    const body = el('div', {class: 'git-dialog-body'},
        el('p', {class: 'git-dialog-hint'}, t('repos.gitRegisterDialogHint')),
        el('label', {class: 'cfg-field-label', style: {display: 'block', marginTop: '1rem'}},
            el('span', {}, t('repos.gitTargetRepo')),
            input
        )
    );

    RenopDialog.show({
        id: 'git-repo-register-dialog',
        title: t('repos.gitRegisterDialogTitle'),
        icon: isGitLab ? 'repositoryGitlab' : 'repositoryGithub',
        maxWidth: '520px',
        body,
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (e: Event, dlg: RenopDialog) => dlg.close()
            },
            {
                text: t('review.submitRequest'),
                className: 'action-btn primary-btn',
                onClick: async (e: Event, dlg: RenopDialog) => {
                    const target = input.value.trim();
                    const parts = target.split('/');
                    if (parts.length !== 2 || !parts[0] || !parts[1]) {
                        showAlert(t('repos.gitInvalidFormat'), 'error');
                        return;
                    }
                    try {
                        const {response: res} = await postProto<GitRepoRegisterRequestData, ReviewTaskDtoData>(
                            `/api/git-repo/repositories/${encodeURIComponent(repoName)}/register`,
                            GitRepoRegisterRequest,
                            {target_repo: target},
                            ReviewTaskDto
                        );
                        if (!res.ok) throw await localizedResponseError(res, 'repos.gitRegisterFailed');
                        dlg.close();
                        showAlert(t('repos.gitRegisterSuccess'), 'success');
                        if (onComplete) onComplete();
                    } catch (err) {
                        showAlert(caughtErrorMessage(err, 'repos.gitRegisterFailed'), 'error');
                    }
                }
            }
        ]
    });
}

function openQuotaRequestDialog(repoName: string, targetRepo: string, policy: GitRepoPolicyResponseData, onComplete?: () => void): void {
    const curSizeMib = Math.max(0, Math.round((Number(policy?.max_version_size_bytes) || 300 * 1048576) / 1048576));
    const curTrafficGib = Math.max(0, Math.round((Number(policy?.max_daily_traffic_bytes) || 25 * 1073741824) / 1073741824));

    const sizeInput = el('input', {
        type: 'number', min: '0', class: 'cfg-input', value: String(curSizeMib), style: {width: '100%'}
    }) as HTMLInputElement;
    const trafficInput = el('input', {
        type: 'number', min: '0', class: 'cfg-input', value: String(curTrafficGib), style: {width: '100%'}
    }) as HTMLInputElement;
    let retainWorkflows = policy?.retain_latest_workflow_runs !== false;
    let retainReleases = policy?.retain_latest_releases !== false;
    const reasonInput = el('textarea', {
        class: 'cfg-input', rows: '3', style: {width: '100%'}, placeholder: t('repos.gitQuotaReason')
    }) as HTMLTextAreaElement;

    const targetBadge = el('div', {class: 'git-repo-target-chip'},
        createIcon('fileCode', {width: 14, height: 14}),
        el('strong', {}, targetRepo)
    );

    const body = el('div', {class: 'cfg-fields'},
        createFieldRow(t('repos.gitTargetRepo'), '', targetBadge),
        createFieldRow(t('repos.gitMaxVersionSize'), t('repos.gitMaxVersionSizeHint') || 'MiB', sizeInput),
        createFieldRow(t('repos.gitDailyTraffic'), t('repos.gitDailyTrafficHint') || 'GiB', trafficInput),
        createToggleRow(t('repos.gitRetainWorkflows'), t('repos.gitRetainWorkflowsHint'), retainWorkflows, checked => {
            retainWorkflows = checked;
        }),
        createToggleRow(t('repos.gitRetainReleases'), t('repos.gitRetainReleasesHint'), retainReleases, checked => {
            retainReleases = checked;
        }),
        createFieldRow(t('repos.gitQuotaReason'), '', reasonInput, 'cfg-field-row--stacked')
    );

    RenopDialog.show({
        id: 'git-repo-quota-dialog',
        title: t('repos.gitQuotaDialogTitle'),
        icon: 'database',
        maxWidth: '520px',
        body,
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (e: Event, dlg: RenopDialog) => dlg.close()
            },
            {
                text: t('review.submitRequest'),
                className: 'action-btn primary-btn',
                onClick: async (e: Event, dlg: RenopDialog) => {
                    if (!targetRepo) {
                        showAlert(t('repos.gitTargetRequired'), 'error');
                        return;
                    }
                    const mib = Number(sizeInput.value);
                    const gib = Number(trafficInput.value);
                    const payload = {
                        target_repo: targetRepo,
                        max_version_size_bytes: mib > 0 ? Math.round(mib * 1048576) : 0,
                        max_daily_traffic_bytes: gib > 0 ? Math.round(gib * 1073741824) : 0,
                        retain_latest_workflow_runs: retainWorkflows,
                        retain_latest_releases: retainReleases,
                        reason: reasonInput.value.trim()
                    };
                    try {
                        const {response: res} = await postProto<GitRepoQuotaRequestData, ReviewTaskDtoData>(
                            `/api/git-repo/repositories/${encodeURIComponent(repoName)}/quota-request`,
                            GitRepoQuotaRequest,
                            payload,
                            ReviewTaskDto
                        );
                        if (!res.ok) throw await localizedResponseError(res, 'review.operationFailed');
                        dlg.close();
                        showAlert(t('repos.gitQuotaSuccess'), 'success');
                        if (onComplete) onComplete();
                    } catch (err) {
                        showAlert(caughtErrorMessage(err, 'review.operationFailed'), 'error');
                    }
                }
            }
        ]
    });
}

function openLockDialog(repoName: string, targetRepo: string, isLocked: boolean, onComplete?: () => void): void {
    if (isLocked) {
        RenopDialog.show({
            id: 'git-repo-lock-dialog',
            title: t('repos.gitUnlockResource') || 'Unlock Resource',
            icon: 'fileLock',
            maxWidth: '480px',
            body: el('div', {class: 'git-dialog-body'},
                el('p', {}, t('repos.gitConfirmUnlock') || `Unlock repository ${targetRepo}?`)
            ),
            footer: [
                {
                    text: t('common.cancel'),
                    className: 'action-btn',
                    onClick: (e: Event, dlg: RenopDialog) => dlg.close()
                },
                {
                    text: t('resourceLock.unlock') || 'Unlock',
                    className: 'action-btn primary-btn',
                    onClick: async (e: Event, dlg: RenopDialog) => {
                        try {
                            const params = new URLSearchParams({target_repo: targetRepo});
                            const {response: res} = await deleteProto(
                                `/api/git-repo/repositories/${encodeURIComponent(repoName)}/locks?` + params,
                                StatusOk
                            );
                            if (!res.ok) throw await localizedResponseError(res, 'resourceLock.failed');
                            dlg.close();
                            showAlert(t('resourceLock.saved'), 'success');
                            if (onComplete) onComplete();
                        } catch (err) {
                            showAlert(caughtErrorMessage(err, 'resourceLock.failed'), 'error');
                        }
                    }
                }
            ]
        });
        return;
    }

    const versionInput = el('input', {
        type: 'text', class: 'cfg-input', placeholder: t('repos.gitVersion'), style: {width: '100%'}
    }) as HTMLInputElement;
    const reasonInput = el('input', {
        type: 'text', class: 'cfg-input', placeholder: t('repos.gitLockReasonText'), style: {width: '100%'}
    }) as HTMLInputElement;

    const targetBadge = el('div', {class: 'git-repo-target-chip'},
        createIcon('fileCode', {width: 14, height: 14}),
        el('strong', {}, targetRepo)
    );

    const body = el('div', {class: 'cfg-fields'},
        createFieldRow(t('repos.gitTargetRepo'), '', targetBadge),
        createFieldRow(t('repos.gitVersion'), '', versionInput),
        createFieldRow(t('repos.gitLockReasonText'), '', reasonInput)
    );

    RenopDialog.show({
        id: 'git-repo-lock-dialog',
        title: t('repos.gitLockRepo') || 'Lock Resource',
        icon: 'fileLock',
        maxWidth: '520px',
        body,
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (e: Event, dlg: RenopDialog) => dlg.close()
            },
            {
                text: t('repos.gitLock'),
                className: 'action-btn primary-btn',
                onClick: async (e: Event, dlg: RenopDialog) => {
                    const ver = versionInput.value.trim();
                    const reason = reasonInput.value.trim();
                    try {
                        const {response: res} = await putProto<GitRepoSetLockRequestData, StatusOkData>(
                            `/api/git-repo/repositories/${encodeURIComponent(repoName)}/locks`,
                            GitRepoSetLockRequest,
                            {
                                target_repo: targetRepo,
                                version: ver,
                                reason: reason || 'manual'
                            },
                            StatusOk
                        );
                        if (!res.ok) throw await localizedResponseError(res, 'resourceLock.failed');
                        dlg.close();
                        showAlert(t('resourceLock.saved'), 'success');
                        if (onComplete) onComplete();
                    } catch (err) {
                        showAlert(caughtErrorMessage(err, 'resourceLock.failed'), 'error');
                    }
                }
            }
        ]
    });
}
