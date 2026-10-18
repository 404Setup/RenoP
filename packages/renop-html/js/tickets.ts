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
import {makeCustomSelect} from '@renop/ui/custom-select';
import {morphElementHeight} from '@renop/ui/height-anim';
import {createLoadingState} from '@renop/ui/loading';
import {apiRequest, decodeProtoResponse, fetchProto, PROTO_CONTENT_TYPE} from './api.ts';
import {getSharedSDK} from './sdk-client.js';
import {FileDetails, ReviewMessageListResponse,} from '@renop/proto';
import {showAlert, showConfirm} from './alert.ts';
import {
    createActionButton,
    createFieldRow,
    createIcon,
    createUserIdentity,
    RenopDialog,
    runButtonAction,
    runUIAction
} from './components.ts';
import {setSafeMarkdown} from './markdown.ts';
import {openUserBanDialog} from './users/ban.ts';
import {t} from './i18n.ts';
import {REVIEW_ERROR_KEYS} from './review-errors.ts';
import {caughtErrorMessage, localizedResponseError} from './response-errors.ts';
import {createSuperTeamBindingField} from './super-team-selector.ts';
import {formatTimestamp} from './time.ts';
import {requestProtectedRouteExit} from './protected-route.ts';

import {buildTaskResourceLockButton} from './tickets/resource-locks.ts';
import type {
    ParsedTicketRoute,
    ReviewFile,
    ReviewRequestOptions,
    SuperTeamTransferOptions,
    TicketMessage,
    TicketMessagePage,
    TicketTarget,
    TicketTask,
} from './tickets/types.ts';

export type {
    ParsedTicketRoute,
    ReviewFile,
    ReviewRequestOptions,
    SuperTeamTransferOptions,
    TicketMessage,
    TicketMessagePage,
    TicketTarget,
    TicketTask,
};

const routeRoot = '/account/tickets';
const pageSize = 15;
const resourceTypes: readonly string[] = Object.freeze([
    'docker_image', 'npm_package', 'cargo_package', 'maven_artifact', 'maven_domain', 'native_package',
    'user', 'superteam', 'support'
]);
let loadGeneration = 0;
let pageOffset = 0;
let activeView = 'reviewer';
let activeStatus = 'all';
let listOwner = '';
const activeTypes = new Set<string>();

/**
 * Send a review request without treating an authorization denial as an invalid browser session.
 * @param url - Review API URL.
 * @param options - Fetch options.
 * @returns Review response.
 */
function requestReview(url: string, options: ReviewRequestOptions = {}): Promise<Response> {
    return apiRequest(url, options as RequestInit, {logoutOnForbidden: false});
}

/**
 * Parse a ticket route and return its details or null.
 * @param pathname - Candidate path.
 * @returns Parsed ticket route or null.
 */
export function parseTicketRoute(pathname: string = window.location.pathname): ParsedTicketRoute | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    for (const root of [routeRoot, '/account/reviews']) {
        if (normalized === root) return {id: '', root};
        if (normalized.startsWith(`${root}/`)) {
            const segment = normalized.slice(root.length + 1);
            if (!segment || segment.includes('/')) return null;
            try {
                const id = decodeURIComponent(segment).trim();
                return id ? {id, root} : null;
            } catch {
                return null;
            }
        }
    }
    return null;
}

/**
 * Report whether a path belongs to the ticket center.
 * @param pathname - Candidate path.
 * @returns Whether the path belongs to the ticket center.
 */
export function ticketRouteFromPath(pathname: string = window.location.pathname): boolean {
    return parseTicketRoute(pathname) !== null;
}

/**
 * Open the routed review center in one supported view.
 * @param view - Initial task perspective.
 * @returns {void}
 */
export function openTicketCenter(view: 'reviewer' | 'requested' = 'reviewer'): void {
    activeView = view === 'requested' ? 'requested' : 'reviewer';
    activeStatus = 'all';
    activeTypes.clear();
    pageOffset = 0;
    listOwner = localStorage.getItem('username') || '';
    ++loadGeneration;
    if (window.location.pathname !== routeRoot || window.location.search || window.location.hash) {
        window.history.pushState(null, '', routeRoot);
    }
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/**
 * Report whether a bound resource may return to personal ownership.
 * @param resourceType - Stable review resource type.
 * @param resourceKey - Canonical resource key.
 * @returns Whether transfer-out is allowed.
 */
export function canReturnToPersonalOwnership(resourceType: string, resourceKey: string): boolean {
    if (resourceType === 'docker_image') return !String(resourceKey || '').includes('/');
    if (resourceType === 'npm_package') return !String(resourceKey || '').startsWith('@');
    return true;
}

/**
 * Open the shared project or publishing-domain transfer request dialog.
 * @param options - Resource context.
 * @returns {void}
 */
export function openSuperTeamTransferDialog({
                                                resourceType,
                                                repository = '',
                                                resourceKey,
                                                resourceName,
                                                currentTeamPrefix = '',
                                            }: SuperTeamTransferOptions): void {
    const transferringOut = Boolean(currentTeamPrefix);
    if (transferringOut && !canReturnToPersonalOwnership(resourceType, resourceKey)) {
        showAlert(t('review.transferRestricted'), 'error');
        return;
    }
    const binding = transferringOut
        ? null
        : createSuperTeamBindingField({minimumRole: 1, includePersonal: false});
    const body = el('div', {class: 'review-transfer-form'},
        el('div', {class: 'review-transfer-resource'},
            createIcon('filePackage'),
            el('div', {}, el('strong', {}, resourceName),
                el('span', {}, t(`review.type.${resourceType}`)))
        ),
        transferringOut
            ? el('p', {class: 'review-transfer-copy'},
                t('review.transferOutHint', {team: currentTeamPrefix}))
            : el('label', {}, el('span', {}, t('review.targetTeam')), binding!.element,
                el('small', {}, t('review.transferInHint')))
    );
    RenopDialog.show<boolean>({
        id: 'super-team-transfer-dialog', maxWidth: '560px', icon: 'refresh',
        title: t(transferringOut ? 'review.transferOut' : 'review.transferIn'),
        body,
        footer: [
            {text: t('common.cancel'), className: 'action-btn', onClick: (_event, dialog) => dialog.close(false)},
            {
                text: t('review.submitRequest'), className: 'action-btn primary-btn',
                onClick: async (event, dialog) => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                    try {
                        if (binding) await binding.ready;
                        const targetTeam = binding?.value() || '';
                        if (!transferringOut && !targetTeam) {
                            showAlert(t('review.selectTeam'), 'error');
                            return;
                        }
                        await getSharedSDK().tickets.requestSuperTeamTransfer({
                            resource_type: resourceType,
                            repository,
                            resource_key: resourceKey,
                            target_team_prefix: targetTeam,
                        });
                        dialog.close(true);
                        showAlert(t('review.requestSubmitted'), 'success');
                    } catch (error) {
                        showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                    }
                })
            }
        ]
    });
}

/**
 * Build or retrieve the stable review results region.
 * @param refreshToolbar - Whether localized toolbar labels must be rebuilt.
 * @returns Stable review results host.
 */
function ensureReviewShell(refreshToolbar: boolean = false): HTMLElement | null {
    const host = document.getElementById('review-page-content');
    if (!host) return null;
    let results = host.querySelector(':scope > .review-results') as HTMLElement | null;
    if (!results || refreshToolbar) {
        results = el('div', {class: 'review-results'}) as HTMLElement;
        host.replaceChildren(toolbar(), results);
    }
    return results;
}

/**
 * Replace the content of the review shell.
 * @param nodes - Replacement nodes.
 * @returns Animation completion.
 */
async function replaceContent(...nodes: Array<Node | null | undefined | false>): Promise<void> {
    const host = ensureReviewShell();
    if (!host) return;
    const visibleNodes = nodes.filter(node => node !== null && node !== undefined && node !== false) as Node[];
    await morphElementHeight(host, () => host.replaceChildren(...visibleNodes), {duration: 280});
}

/**
 * Return a review loading state element.
 * @returns Review loading surface.
 */
function loadingState(): HTMLElement {
    return createLoadingState(t('common.loading'), 'review-state');
}

/**
 * Return localized status label.
 * @param status - Stable task status.
 * @returns Localized status.
 */
function statusLabel(status: string): string {
    return t(`ticket.status.${status}`);
}

/**
 * Return localized transfer direction label.
 * @param task - Review task.
 * @returns Localized transfer direction.
 */
function directionLabel(task: TicketTask): string {
    const kind = task.kind || '';
    if (['feedback', 'suggestion', 'report'].includes(kind)) {
        return t(`ticket.kind.${kind}`);
    }
    if (kind === 'maven_restore') return t('maven.restorePublication');
    if (kind === 'publication') {
        if (task.resource_version === '@create') {
            if (task.review_team_prefix) {
                return t('review.teamCreationApproval', {team: task.review_team_prefix});
            }
            if (task.target_team_prefix) return t('review.repositoryCreationApproval');
            return t('review.packageCreation');
        }
        return t('review.publicationVersion', {version: task.resource_version || ''});
    }
    if (kind === 'git_repo_registration') return t('repos.gitApplyRegister');
    if (kind === 'git_repo_quota') return t('repos.gitApplyQuota');
    if (task.target_team_prefix) {
        return t('review.directionIn', {team: task.target_team_prefix});
    }
    if (task.source_team_prefix) {
        return t('review.directionOut', {team: task.source_team_prefix});
    }
    return t('review.transferOwnership');
}

/**
 * Return informative task title.
 * @param task - Review or ticket task.
 * @returns Informative title.
 */
function taskTitle(task: TicketTask | null | undefined): string {
    if (!task) return '';
    if (task.title) return task.title;
    const name = task.resource_name || '';
    if (task.kind === 'git_repo_registration') {
        return t('ticket.titleCreation', {resource: name});
    }
    if (task.kind === 'git_repo_quota') {
        return t('ticket.titleUpdate', {resource: name});
    }
    if (task.kind === 'publication') {
        if (task.resource_version === '@create') {
            return t('ticket.titleCreation', {resource: name});
        }
        const resWithVer = task.resource_version ? `${name} @ ${task.resource_version}` : name;
        return t('ticket.titleUpdate', {resource: resWithVer});
    }
    if (task.kind === 'super_team_transfer') {
        return `${t('review.transferOwnership')} · ${name}`;
    }
    if (task.kind === 'maven_restore') {
        return `${t('maven.restorePublication')} · ${name}`;
    }
    return name || t('ticket.open');
}

/**
 * Submit a task decision and refresh the active page.
 * @param task - Pending review task.
 * @param decision - `approved` or `rejected`.
 * @param reason - Optional decision reason.
 * @param reasonCode - Optional stable publication rejection reason.
 * @returns Completion.
 */
async function submitDecision(task: TicketTask, decision: string, reason: string = '', reasonCode: string = ''): Promise<void> {
    const result = await getSharedSDK().tickets.decideTicket(task.id, {decision, reason, reason_code: reasonCode});
    const publication = task.kind === 'publication';
    const creation = publication && task.resource_version === '@create';
    const resultKey = task.kind === 'maven_restore'
        ? decision === 'approved' ? 'maven.restoreApproved' : 'maven.restoreRejected'
        : (task.kind === 'git_repo_registration' || task.kind === 'git_repo_quota')
            ? decision === 'approved' ? 'ticket.event.approved' : 'ticket.event.rejected'
            : creation && decision === 'approved' && result?.status === 'pending'
                ? 'review.creationForwarded'
                : creation
                    ? decision === 'approved' ? 'review.creationApproved' : 'review.creationRejected'
                    : publication
                        ? decision === 'approved' ? 'review.publicationApproved' : 'review.publicationRejected'
                        : decision === 'approved' ? 'review.approved' : 'review.rejected';
    showAlert(t(resultKey), 'success');
    await loadTasks();
}

/**
 * Open dialog to reject a task.
 * @param task - Pending task.
 * @returns {void}
 */
function openRejectDialog(task: TicketTask): void {
    const reason = el('textarea', {
        class: 'profile-input',
        maxlength: task.kind === 'publication' ? '505' : '512',
        rows: '4'
    }) as HTMLTextAreaElement;
    const publication = task.kind === 'publication';
    const creation = publication && task.resource_version === '@create';
    let reasonCode = publication ? 'invalid_metadata' : '';
    const reasonField = el('label', {class: 'review-reject-field'},
        el('span', {}, t('review.rejectReason')), reason);
    if (publication) reasonField.hidden = true;
    const reasonSelect = publication ? makeCustomSelect([
        'invalid_metadata', 'quality', 'policy_violation', 'copyright', 'malware', 'custom'
    ].map(value => ({value, label: t(`review.rejectPreset.${value}`)})), reasonCode, value => {
        reasonCode = value;
        reasonField.hidden = value !== 'custom';
        if (!reasonField.hidden) requestAnimationFrame(() => reason.focus());
    }) : null;
    RenopDialog.show<boolean>({
        id: 'review-reject-dialog', maxWidth: '520px', icon: 'warning',
        title: t(creation ? 'review.rejectCreationTitle' : publication ? 'review.rejectPublicationTitle' : 'review.rejectTitle'),
        body: el('div', {class: 'review-reject-form'},
            publication ? el('label', {class: 'review-reject-field'},
                el('span', {}, t('review.rejectPresetLabel')), reasonSelect) : null,
            reasonField),
        footer: [
            {text: t('common.cancel'), className: 'action-btn', onClick: (_event, dialog) => dialog.close(false)},
            {
                text: t('review.reject'), className: 'action-btn danger-btn',
                onClick: async (event, dialog) => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                    if ((!publication || reasonCode === 'custom') && !reason.value.trim()) {
                        reason.focus();
                        showAlert(t('review.reasonRequired'), 'error');
                        return;
                    }
                    try {
                        await submitDecision(task, 'rejected', reason.value.trim(), reasonCode);
                        dialog.close(true);
                    } catch (error) {
                        showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                    }
                })
            }
        ]
    });
    if (!publication) requestAnimationFrame(() => reason.focus());
}

/**
 * Download one review file with two retries after the initial attempt.
 * @param task - Publication review task.
 * @param file - Review file metadata.
 * @returns File bytes.
 */
async function downloadReviewFile(task: TicketTask, file: ReviewFile): Promise<Uint8Array> {
    const url = `/api/tickets/${encodeURIComponent(task.id)}/files/${encodeURIComponent(file.id)}`;
    let lastError: unknown = null;
    for (let attempt = 0; attempt < 3; attempt += 1) {
        try {
            const response = await requestReview(url);
            if (!response.ok) {
                throw await localizedResponseError(response, 'review.downloadFailed', {}, REVIEW_ERROR_KEYS);
            }
            const bytes = new Uint8Array(await response.arrayBuffer());
            const expectedSize = Math.max(0, Number(file.size) || 0);
            if (expectedSize > 0 && bytes.byteLength !== expectedSize) {
                throw new Error(t('review.downloadFailed'));
            }
            return bytes;
        } catch (error) {
            lastError = error;
        }
    }
    throw lastError || new Error(t('review.downloadFailed'));
}

/**
 * Select an adaptive bounded download concurrency.
 * @param fileCount - Number of files to fetch.
 * @returns Worker count between one and four.
 */
function reviewDownloadConcurrency(fileCount: number): number {
    const nav = navigator as unknown as {
        connection?: { saveData?: boolean; effectiveType?: string };
        mozConnection?: { saveData?: boolean; effectiveType?: string };
        webkitConnection?: { saveData?: boolean; effectiveType?: string };
    };
    const connection = nav.connection || nav.mozConnection || nav.webkitConnection;
    const slow = Boolean(connection?.saveData || ['slow-2g', '2g'].includes(connection?.effectiveType || ''));
    const hardware = Math.max(1, Number(navigator.hardwareConcurrency) || 2);
    return Math.max(1, Math.min(fileCount, slow ? 1 : hardware >= 4 ? 4 : 2));
}

/**
 * Fetch review files through a bounded cooperative worker pool.
 * @param task - Publication review task.
 * @param files - Review file metadata.
 * @returns Download result.
 */
async function fetchReviewFiles(task: TicketTask, files: ReviewFile[]): Promise<{
    entries: Map<string, Uint8Array>;
    failed: ReviewFile[]
}> {
    const entries = new Map<string, Uint8Array>();
    const failed: ReviewFile[] = [];
    let cursor = 0;
    const worker = async (): Promise<void> => {
        while (cursor < files.length) {
            const file = files[cursor];
            cursor += 1;
            try {
                entries.set(file.path, await downloadReviewFile(task, file));
            } catch {
                failed.push(file);
            }
        }
    };
    await Promise.all(Array.from({length: reviewDownloadConcurrency(files.length)}, worker));
    return {entries, failed};
}

/**
 * Trigger a browser download for one generated blob.
 * @param blob - Download payload.
 * @param filename - Suggested filename.
 * @returns {void}
 */
function saveReviewBlob(blob: Blob, filename: string): void {
    const url = URL.createObjectURL(blob);
    const anchor = el('a', {href: url, download: filename}) as HTMLAnchorElement;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    setTimeout(() => URL.revokeObjectURL(url), 30_000);
}

/**
 * Fall back to direct browser downloads for critical files after bounded retries fail.
 * @param task - Publication review task.
 * @param files - Critical files.
 * @returns {void}
 */
function triggerCriticalReviewDownloads(task: TicketTask, files: ReviewFile[]): void {
    for (const file of files) {
        const anchor = el('a', {
            href: `/api/tickets/${encodeURIComponent(task.id)}/files/${encodeURIComponent(file.id)}`,
            download: file.name || 'artifact'
        }) as HTMLAnchorElement;
        document.body.appendChild(anchor);
        anchor.click();
        anchor.remove();
    }
}

/**
 * Download all review files and assemble the standard repository layout as a ZIP archive.
 * @param task - Publication review task.
 * @returns Completion.
 */
async function downloadPublicationBundle(task: TicketTask): Promise<void> {
    const payload = await getSharedSDK().tickets.listFiles(task.id);
    const files = (Array.isArray(payload?.files) ? payload.files : []) as ReviewFile[];
    if (files.length === 0) throw new Error(t('review.noFiles'));
    const {entries, failed} = await fetchReviewFiles(task, files);
    if (failed.length > 0) {
        const critical = files.filter(file => file.critical === true);
        triggerCriticalReviewDownloads(task, critical.length > 0 ? critical : files.slice(0, 1));
        throw new Error(t('review.downloadPartial', {count: failed.length}));
    }
    const archiveEntries: Record<string, Uint8Array> = Object.fromEntries(entries);
    const {zip} = await import('fflate');
    const archive = await new Promise<Uint8Array>((resolve, reject) => {
        zip(archiveEntries, {level: 6}, (error: Error | null, data: Uint8Array) => error ? reject(error) : resolve(data));
    });
    const safeName = String(task.resource_name || 'publication').replace(/[^a-zA-Z0-9._-]+/g, '-');
    saveReviewBlob(new Blob([archive as unknown as BlobPart], {type: 'application/zip'}),
        `${safeName}-${task.resource_version || 'review'}.zip`);
}

/**
 * Return localized resource label.
 * @param type - Stored resource type.
 * @returns Localized label.
 */
function resourceLabel(type: string = ''): string {
    const aliases: Record<string, string> = {
        docker: 'docker_image', npm: 'npm_package', cargo: 'cargo_package',
        maven: 'maven_artifact', 'maven-domain': 'maven_domain',
        git: 'git_repo', github: 'git_repo', gitlab: 'git_repo'
    };
    return ['user', 'superteam', 'support'].includes(type)
        ? t(`ticket.type.${type}`) : t(`review.type.${aliases[type] || type}`);
}

/**
 * Submit a ticket transition action.
 * @param id - Ticket ID.
 * @param action - Transition payload.
 * @returns Completion.
 */
async function transitionTicket(id: string, action: Record<string, unknown>): Promise<void> {
    await getSharedSDK().tickets.transitionTicket(id, action);
}

/**
 * Open the close-ticket dialog with reason choices and optional explanation.
 * @param task - Target ticket.
 * @param onChanged - Refresh callback.
 * @returns {void}
 */
export function openCloseTicketDialog(task: TicketTask, onChanged?: (() => void | Promise<void>) | null): void {
    let reason = 'resolved';
    const reasonSelect = makeCustomSelect([
        {value: 'resolved', label: t('ticket.closeReason.resolved')},
        {value: 'invalid', label: t('ticket.closeReason.invalid')},
        {value: 'planned', label: t('ticket.closeReason.planned')}
    ], reason, value => {
        reason = value;
    });
    const comment = el('textarea', {
        class: 'profile-input',
        rows: '4',
        maxlength: '4096',
        placeholder: t('ticket.closeCommentPlaceholder')
    }) as HTMLTextAreaElement;
    RenopDialog.show<boolean>({
        id: 'ticket-close-dialog', maxWidth: '520px', icon: 'close',
        title: t('ticket.closeTicket'),
        body: el('div', {class: 'review-reject-form'},
            el('label', {class: 'review-reject-field'},
                el('span', {}, t('ticket.closeReason.title')),
                reasonSelect
            ),
            el('label', {class: 'review-reject-field'},
                el('span', {}, t('ticket.closeComment')),
                comment
            )
        ),
        footer: [
            {text: t('common.cancel'), className: 'action-btn', onClick: (_event, dialog) => dialog.close(false)},
            {
                text: t('ticket.closeTicket'), className: 'action-btn danger-btn',
                onClick: async (event, dialog) => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                    try {
                        await getSharedSDK().tickets.closeTicket(task.id, {
                            action: 'close',
                            outcome: reason,
                            response: comment.value.trim()
                        });
                        dialog.close(true);
                        showAlert(t('ticket.closedSuccess'), 'success');
                        if (typeof onChanged === 'function') {
                            await onChanged();
                        } else {
                            await loadTasks();
                        }
                    } catch (error) {
                        showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                    }
                })
            }
        ]
    });
}


/**
 * Render the GitHub Issues-style conversation and ticket management view.
 * @param task - Ticket details.
 * @param refresh - Detail refresh callback.
 * @param messages - Conversation timeline messages.
 * @param loadOlder - Fetch the preceding conversation page.
 * @returns Conversation view root.
 */
function renderTicketConversationView(
    task: TicketTask,
    refresh: () => Promise<void>,
    messages: TicketMessage[] = [],
    loadOlder: (() => Promise<void>) | null = null
): HTMLElement {
    const allowed = new Set(task.actions || []);
    const isStaff = allowed.has('claim') || allowed.has('force_claim') || allowed.has('release') ||
        allowed.has('escalate') || allowed.has('process') || allowed.has('complete') ||
        allowed.has('decision') || activeView === 'reviewer';

    const statusIcons: Record<string, string> = {
        unprocessed: 'alertCircle',
        pending: 'alertCircle',
        in_progress: 'clock',
        processed: 'check',
        completed: 'check',
        closed: 'close',
        rejected: 'close'
    };

    const header = el('header', {class: 'ticket-header'},
        el('div', {class: 'ticket-header-title'},
            el('h2', {}, taskTitle(task)),
            el('span', {class: 'ticket-header-id'}, `#${task.id.slice(0, 8)}`)
        ),
        el('div', {class: 'ticket-header-meta'},
            el('span', {class: `ticket-status-pill is-${task.ticket_status}`},
                createIcon(statusIcons[task.ticket_status || ''] || 'alertCircle'),
                el('span', {}, statusLabel(task.ticket_status || ''))
            ),
            el('span', {class: 'ticket-header-by'},
                createUserIdentity(task.requested_by || '', {avatar: false}),
                el('span', {}, ' ' + t('ticket.openedAt') + ' '),
                el('time', {}, formatTimestamp(task.created_at, {fallback: t('common.unknown')}))
            ),
            task.repository ? el('span', {class: 'ticket-chip'}, task.repository) : null,
            task.resource_type ? el('span', {class: 'ticket-chip'}, resourceLabel(task.resource_type)) : null
        )
    );

    const initialBody = el('div', {class: 'ticket-comment-body'});
    if (task.target) {
        initialBody.appendChild(el('div', {class: 'ticket-target-banner'},
            el('strong', {}, t('ticket.reportedTarget') + ': '),
            el('span', {}, `${task.target.format ? resourceLabel(task.target.format) + ' ' : ''}${task.target.name || ''}${task.target.version ? ' @ ' + task.target.version : ''}`)
        ));
    }
    const initialMarkdown = el('div', {class: 'ticket-markdown-body repository-markdown'});
    setSafeMarkdown(initialMarkdown, task.body || t('ticket.noDescription'));
    initialBody.appendChild(initialMarkdown);

    if (task.response) {
        initialBody.appendChild(el('div', {class: 'ticket-response', style: {marginTop: '0.8rem'}},
            el('strong', {}, t(`ticket.outcome.${task.outcome}`)),
            el('p', {class: 'ticket-body'}, task.response)
        ));
    }

    const initialCard = el('div', {class: 'ticket-comment-card is-initial'},
        el('div', {class: 'ticket-comment-header'},
            createUserIdentity(task.requested_by || '', {avatar: true}),
            el('span', {class: 'ticket-badge is-author'}, t('ticket.role.author')),
            el('time', {}, formatTimestamp(task.created_at, {fallback: t('common.unknown')}))
        ),
        initialBody
    );

    const timelineItems: HTMLElement[] = [initialCard];
    if (loadOlder) {
        timelineItems.push(createActionButton(t('ticket.olderMessages'), loadOlder,
            {class: 'pill-btn pill-btn--soft', errorKey: 'review.loadFailed'}));
    }
    const eventIcons: Record<string, string> = {
        claimed: 'refresh',
        released: 'refresh',
        escalated: 'warning',
        closed: 'close',
        approved: 'check',
        rejected: 'close',
        processed: 'alertCircle',
        completed: 'check'
    };

    for (const msg of messages) {
        if (msg.event_type) {
            const eventItem = el('div', {class: `ticket-event-item is-${msg.event_type}`},
                el('div', {class: 'ticket-event-icon'}, createIcon(eventIcons[msg.event_type] || 'refresh')),
                el('div', {class: 'ticket-event-content'},
                    msg.author_id ? createUserIdentity(msg.author_name || '', {avatar: false}) : el('span', {}, t('ticket.role.staff')),
                    el('span', {}, ' ' + (t(`ticket.event.${msg.event_type}`) || msg.event_type) +
                        (msg.body ? ` (${t(`ticket.closeReason.${msg.body}`) || msg.body})` : '')),
                    el('time', {}, formatTimestamp(msg.created_at, {fallback: t('common.unknown')}))
                )
            );
            timelineItems.push(eventItem);
        } else {
            const isMsgAuthor = msg.author_name === task.requested_by;
            const roleClass = isMsgAuthor ? 'is-author'
                : msg.author_role === 'admin' ? 'is-admin'
                    : msg.author_role === 'moderator' ? 'is-moderator'
                        : msg.author_role === 'team_admin' ? 'is-team-admin'
                            : 'is-staff';
            const roleText = isMsgAuthor ? t('ticket.role.author')
                : t(`ticket.role.${msg.author_role}`) || t('ticket.role.staff');

            const commentBody = el('div', {class: 'ticket-comment-body'});
            const md = el('div', {class: 'ticket-markdown-body repository-markdown'});
            setSafeMarkdown(md, msg.body || '');
            commentBody.appendChild(md);

            const commentCard = el('div', {class: 'ticket-comment-card'},
                el('div', {class: 'ticket-comment-header'},
                    msg.author_id ? createUserIdentity(msg.author_name || '', {avatar: true}) : el('span', {}, t('ticket.role.staff')),
                    el('span', {class: `ticket-badge ${roleClass}`}, roleText),
                    el('time', {}, formatTimestamp(msg.created_at, {fallback: t('common.unknown')}))
                ),
                commentBody
            );
            timelineItems.push(commentCard);
        }
    }

    // Composer
    const writeTab = el('button', {type: 'button', class: 'ticket-tab-btn is-active'}, t('ticket.tabWrite'));
    const previewTab = el('button', {type: 'button', class: 'ticket-tab-btn'}, t('ticket.tabPreview'));
    const textarea = el('textarea', {
        class: 'ticket-composer-textarea',
        placeholder: t('ticket.replyPlaceholder'),
        rows: '4', maxlength: '16384'
    }) as HTMLTextAreaElement;
    const preview = el('div', {class: 'ticket-composer-preview repository-markdown', hidden: true});

    writeTab.onclick = () => {
        writeTab.classList.add('is-active');
        previewTab.classList.remove('is-active');
        textarea.hidden = false;
        preview.hidden = true;
    };
    previewTab.onclick = () => {
        previewTab.classList.add('is-active');
        writeTab.classList.remove('is-active');
        textarea.hidden = true;
        preview.hidden = false;
        setSafeMarkdown(preview, textarea.value.trim() || t('ticket.previewEmpty'));
    };

    const replyBtn = el('button', {
        type: 'button', class: 'pill-btn pill-btn--primary pill-btn--sm'
    }, t('ticket.reply')) as HTMLButtonElement;

    replyBtn.onclick = event => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
        const val = textarea.value.trim();
        if (!val) {
            showAlert(t('ticket.replyEmpty'), 'error');
            return;
        }
        try {
            await getSharedSDK().tickets.createMessage(task.id, {body: val});
            textarea.value = '';
            writeTab.click();
            await refresh();
        } catch (err) {
            showAlert(caughtErrorMessage(err, 'review.operationFailed'), 'error');
        }
    });

    const composerFooter = el('div', {class: 'ticket-composer-footer'});
    if (allowed.has('close') || allowed.has('cancel')) {
        composerFooter.appendChild(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => openCloseTicketDialog(task, refresh)
        }, createIcon('close'), el('span', {}, t('ticket.closeTicket'))));
    }
    composerFooter.appendChild(replyBtn);

    const composerCard = el('div', {class: 'ticket-composer-card'},
        el('div', {class: 'ticket-composer-tabs'}, writeTab, previewTab),
        textarea,
        preview,
        composerFooter
    );
    if (task.status === 'pending') timelineItems.push(composerCard);

    const timelineColumn = el('div', {class: 'ticket-timeline-column'}, ...timelineItems);

    // Sidebar
    const sidebarSections: HTMLElement[] = [];

    const propRows = [
        el('div', {class: 'ticket-sidebar-prop'},
            el('span', {class: 'ticket-sidebar-prop-label'}, t('ticket.properties')),
            el('span', {class: 'ticket-sidebar-prop-value'}, directionLabel(task))
        ),
        el('div', {class: 'ticket-sidebar-prop'},
            el('span', {class: 'ticket-sidebar-prop-label'}, t('ticket.scope')),
            el('span', {class: 'ticket-sidebar-prop-value'}, task.repository || t('ticket.globalScope'))
        )
    ];
    if (task.resource_name) {
        propRows.push(el('div', {class: 'ticket-sidebar-prop'},
            el('span', {class: 'ticket-sidebar-prop-label'}, resourceLabel(task.resource_type)),
            el('span', {class: 'ticket-sidebar-prop-value'},
                task.resource_name + (task.resource_version ? ` @ ${task.resource_version}` : ''))
        ));
    }
    propRows.push(el('div', {class: 'ticket-sidebar-prop'},
        el('span', {class: 'ticket-sidebar-prop-label'}, t('ticket.assignee', {name: ''}).replace(/[:：].*/, '')),
        el('span', {class: 'ticket-sidebar-prop-value'},
            task.assignee ? createUserIdentity(task.assignee, {avatar: true}) : t('ticket.unassigned'))
    ));
    if (task.escalated_by) {
        propRows.push(el('div', {class: 'ticket-sidebar-prop'},
            el('span', {class: 'ticket-sidebar-prop-label'}, t('ticket.escalatedBy', {name: task.escalated_by}))
        ));
    }
    if (task.escalations) {
        propRows.push(el('div', {class: 'ticket-sidebar-prop'},
            el('span', {class: 'ticket-sidebar-prop-label'}, t('ticket.escalations', {count: task.escalations}))
        ));
    }
    if (task.decision_reason) {
        propRows.push(el('div', {class: 'ticket-sidebar-prop'},
            el('span', {class: 'ticket-sidebar-prop-label'}, t('review.rejectReason')),
            el('span', {class: 'ticket-sidebar-prop-value'},
                task.decision_reason.startsWith('preset:') ? t(`review.rejectPreset.${task.decision_reason.slice(7)}`)
                    : task.decision_reason.startsWith('custom:') ? task.decision_reason.slice(7) : task.decision_reason)
        ));
    }
    sidebarSections.push(el('div', {class: 'ticket-sidebar-card'},
        el('h3', {}, t('ticket.properties')),
        ...propRows
    ));

    const workflowButtons = createTicketTransitionButtons(task, refresh, false);
    if (workflowButtons.length > 0) {
        sidebarSections.push(el('div', {class: 'ticket-sidebar-card'},
            el('h3', {}, t('ticket.workflowActions')),
            el('div', {class: 'ticket-sidebar-actions'}, ...workflowButtons)
        ));
    }

    const modButtons: HTMLElement[] = [];
    if (allowed.has('decision')) {
        modButtons.push(
            el('button', {
                type: 'button', class: 'pill-btn pill-btn--primary pill-btn--sm',
                onclick: async (event: MouseEvent) => {
                    const btn = event.currentTarget as HTMLButtonElement;
                    const confirmKey = task.kind === 'maven_restore' ? 'maven.restoreApproveConfirm' : task.kind === 'publication'
                        ? task.resource_version === '@create'
                            ? 'review.approveCreationConfirm' : 'review.approvePublicationConfirm'
                        : task.kind === 'git_repo_registration'
                            ? 'review.approveCreationConfirm'
                            : 'review.approveConfirm';
                    if (!await showConfirm(t(confirmKey, {
                        resource: task.resource_name || '', version: task.resource_version || ''
                    }))) return;
                    await runButtonAction(btn, async () => {
                        try {
                            await submitDecision(task, 'approved');
                            await refresh();
                        } catch (error) {
                            showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                        }
                    });
                }
            }, createIcon('check'), el('span', {}, t('review.approve'))),
            el('button', {
                type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm',
                onclick: () => openRejectDialog(task)
            }, createIcon('close'), el('span', {}, t('review.reject')))
        );
    }
    if (task.kind === 'publication' && task.status === 'pending') {
        modButtons.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: (event: MouseEvent) => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                try {
                    await downloadPublicationBundle(task);
                } catch (error) {
                    showAlert(caughtErrorMessage(error, 'review.downloadFailed'), 'error');
                }
            })
        }, createIcon('download'), el('span', {}, t('review.downloadBundle'))));
    }

    if (isStaff) {
        const lockBtn = buildTaskResourceLockButton(task, refresh);
        if (lockBtn) {
            modButtons.push(lockBtn);
        }

        const targetUser = (task.target?.format === 'user' ? task.target.name : task.resource_type === 'user' ? task.resource_name : '') ||
            (task.kind === 'report' && task.resource_type === 'user' ? task.resource_name : '');
        if (targetUser) {
            modButtons.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm',
                onclick: () => openUserBanDialog({name: targetUser}, refresh)
            }, createIcon('warning'), el('span', {}, t('ticket.banTargetUser', {name: targetUser}))));
        }
        if (task.requested_by && task.requested_by !== targetUser) {
            modButtons.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
                onclick: () => openUserBanDialog({name: task.requested_by!}, refresh)
            }, createIcon('warning'), el('span', {}, t('ticket.banRequester', {name: task.requested_by}))));
        }
    }

    if (allowed.has('close') || allowed.has('cancel')) {
        modButtons.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => openCloseTicketDialog(task, refresh)
        }, createIcon('close'), el('span', {}, t('ticket.closeTicket'))));
    }

    if (modButtons.length > 0) {
        sidebarSections.push(el('div', {class: 'ticket-sidebar-card'},
            el('h3', {}, t('ticket.moderationActions')),
            el('div', {class: 'ticket-sidebar-actions'}, ...modButtons)
        ));
    }

    const sidebar = el('aside', {class: 'ticket-sidebar'}, ...sidebarSections);
    const layout = el('div', {class: 'ticket-detail-layout'}, timelineColumn, sidebar);

    return el('div', {class: 'ticket-conversation-view'}, header, layout);
}

/**
 * Open the ticket detail page.
 * @param id - Ticket ID.
 */
function openTicket(id: string): void {
    const root = window.location.pathname.startsWith('/account/reviews') ? '/account/reviews' : routeRoot;
    const path = `${root}/${encodeURIComponent(id)}`;
    if (window.location.pathname !== path || window.location.search || window.location.hash) {
        window.history.pushState(null, '', path);
    }
    void loadTicketDetail(id);
}

/**
 * Fetch one bounded message page and its opaque older-message cursor.
 * @param id - Ticket ID.
 * @param before - Cursor to page backwards from.
 * @returns Message page.
 */
export async function loadTicketMessagePage(id: string, before: string = ''): Promise<TicketMessagePage> {
    const query = new URLSearchParams({limit: '50'});
    if (before) query.set('before', before);
    const response = await requestReview(`/api/tickets/${encodeURIComponent(id)}/messages?${query}`, {
        headers: {Accept: PROTO_CONTENT_TYPE}
    });
    if (!response.ok) throw await localizedResponseError(response, 'review.loadFailed', {}, REVIEW_ERROR_KEYS);
    const payload = await decodeProtoResponse(response, ReviewMessageListResponse);
    return {
        messages: (payload?.messages || []) as TicketMessage[],
        before: response.headers.get('X-Renop-Next-Cursor') || ''
    };
}

/**
 * Load ticket detail by ID.
 * @param id - Ticket ID.
 */
async function loadTicketDetail(id: string): Promise<void> {
    const host = document.getElementById('review-page-content');
    if (!host) return;
    const generation = ++loadGeneration;
    host.replaceChildren(loadingState());
    try {
        const task = (await getSharedSDK().tickets.getTicket(id)) as TicketTask;
        if (generation !== loadGeneration) return;

        let currentTask = task;
        let page = await loadTicketMessagePage(id);
        if (generation !== loadGeneration) return;
        const render = () => morphElementHeight(host, () => {
            if (generation !== loadGeneration) return;
            host.replaceChildren(renderTicketConversationView(currentTask, refresh, page.messages,
                page.before ? loadOlder : null));
        }, {duration: 280});
        const loadOlder = async (): Promise<void> => {
            const older = await loadTicketMessagePage(id, page.before);
            if (generation !== loadGeneration) return;
            page = {messages: [...older.messages, ...page.messages], before: older.before};
            await render();
        };
        const refresh = async (): Promise<void> => {
            if (generation !== loadGeneration) return;
            const updated = (await getSharedSDK().tickets.getTicket(id)) as TicketTask;
            const updatedPage = await loadTicketMessagePage(id);
            if (generation !== loadGeneration) return;
            currentTask = updated;
            page = updatedPage;
            await render();
        };
        await render();
    } catch (error: any) {
        if (generation !== loadGeneration) return;
        const status = Number(error?.status) || 0;
        if (status === 401 || status === 403) {
            requestProtectedRouteExit(status);
            return;
        }
        if (error?.message === 'Unauthorized') return;
        const host2 = document.getElementById('review-page-content');
        if (host2) await morphElementHeight(host2, () => host2.replaceChildren(
            el('div', {class: 'review-state is-error'}, createIcon('warning'),
                el('span', {}, caughtErrorMessage(error, 'review.loadFailed')))), {duration: 280});
    }
}

/**
 * Open resolution dialog for a claimed ticket.
 * @param task - Claimed ticket.
 * @param action - Resolution step.
 * @param onChanged - Refresh detail callback.
 */
function openResolutionDialog(task: TicketTask, action: string, onChanged: () => void | Promise<void>): void {
    const response = el('textarea', {
        class: 'profile-input',
        rows: '6',
        maxlength: '4096',
        required: true
    }, task.response || '') as HTMLTextAreaElement;
    let outcome = task.kind === 'report' ? task.outcome === 'upheld' ? 'upheld' : 'dismissed' : 'resolved';
    const choices = task.kind === 'report' && action !== 'close'
        ? makeCustomSelect(['dismissed', 'upheld'].map(value => ({value, label: t(`ticket.outcome.${value}`)})),
            outcome, value => {
                outcome = value;
            }) : null;
    void RenopDialog.show<boolean>({
        id: 'ticket-resolution-dialog', maxWidth: '600px', title: t(`ticket.action.${action}`),
        body: el('div', {class: 'review-reject-form'},
            choices ? el('label', {class: 'review-reject-field'}, el('span', {}, t('ticket.outcome')), choices) : null,
            el('label', {class: 'review-reject-field'}, el('span', {}, t('ticket.response')), response),
            el('p', {class: 'review-transfer-copy'}, t('ticket.responsePrivacy'))),
        footer: [
            {text: t('common.cancel'), className: 'action-btn', onClick: (_event, dialog) => dialog.close(false)},
            {
                text: t(`ticket.action.${action}`), className: 'action-btn primary-btn',
                onClick: (event, dialog) => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                    if (!response.reportValidity()) return;
                    try {
                        await transitionTicket(task.id, {action, outcome, response: response.value.trim()});
                        dialog.close(true);
                        await onChanged();
                    } catch (error) {
                        showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                    }
                })
            }
        ]
    });
}

/**
 * Open the composer dialog to create a new ticket or report a resource.
 * @param target - Optional report resource.
 */
export async function openTicketComposer(target: TicketTarget | null = null): Promise<void> {
    if (target?.format === 'user' && String(target.name).toLowerCase() === String(localStorage.getItem('username') || '').toLowerCase()) return;
    try {
        let repository = target?.repository || '';
        let kind = target ? 'report' : 'feedback';
        let scope: HTMLElement | null = null;
        if (!target) {
            const {response, data} = await fetchProto('/api/repositories/details', FileDetails);
            if (!response.ok) throw await localizedResponseError(response, 'review.loadFailed', {}, REVIEW_ERROR_KEYS);
            const files = (data?.files || []) as Array<{ name?: string }>;
            scope = makeCustomSelect([{value: '', label: t('ticket.globalScope')},
                    ...files.map(repo => ({value: repo.name || '', label: repo.name || ''}))], repository,
                value => {
                    repository = value;
                });
        }
        const title = el('input', {
            type: 'text',
            class: 'profile-input',
            maxlength: '160',
            required: true
        }) as HTMLInputElement;
        const description = el('textarea', {
            class: 'profile-input',
            rows: '7',
            maxlength: '8000',
            required: true
        }) as HTMLTextAreaElement;
        const reason = target ? makeCustomSelect(['', 'spam', 'abuse', 'malware', 'copyright', 'impersonation', 'other'].map(value => ({
            value, label: t(`ticket.reason.${value || 'choose'}`)
        })), '', value => {
            if (value) title.value = t(`ticket.reason.${value}`);
            title.focus();
        }) : null;
        const kindSelect = target ? null : makeCustomSelect(['feedback', 'suggestion'].map(value => ({
            value, label: t(`ticket.kind.${value}`)
        })), kind, value => {
            kind = value;
        });
        void RenopDialog.show<boolean>({
            id: 'ticket-compose-dialog', maxWidth: '640px', title: t(target ? 'ticket.report' : 'ticket.create'),
            body: el('div', {class: 'review-reject-form'},
                target ? el('p', {class: 'review-transfer-resource'}, target.name,
                    target.version ? ` · ${target.version}` : '') : null,
                kindSelect ? createFieldRow(t('ticket.kind'), '', kindSelect) : null,
                scope ? createFieldRow(t('ticket.scope'), '', scope) : null,
                reason ? createFieldRow(t('ticket.reasonTitle'), '', reason) : null,
                el('label', {class: 'review-reject-field'}, el('span', {}, t('ticket.subject')), title),
                el('label', {class: 'review-reject-field'}, el('span', {}, t('ticket.body')), description),
                el('p', {class: 'review-transfer-copy'}, t(target ? 'ticket.reportPrivacy' : 'ticket.createHint'))),
            footer: [
                {text: t('common.cancel'), className: 'action-btn', onClick: (_event, dialog) => dialog.close(false)},
                {
                    text: t('review.submitRequest'), className: 'action-btn primary-btn',
                    onClick: (event, dialog) => runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                        if (!title.reportValidity() || !description.reportValidity()) return;
                        try {
                            await getSharedSDK().tickets.createTicket({
                                kind,
                                repository,
                                title: title.value.trim(),
                                body: description.value.trim(),
                                target: target ? {
                                    format: target.format || '',
                                    repository: target.repository || '',
                                    name: target.name || '',
                                    version: target.version || ''
                                } : undefined
                            });
                            dialog.close(true);
                            showAlert(t('ticket.created'), 'success');
                            activeStatus = 'all';
                            openTicketCenter('requested');
                        } catch (error) {
                            showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                        }
                    })
                }
            ]
        });
    } catch (error) {
        showAlert(caughtErrorMessage(error, 'review.loadFailed'), 'error');
    }
}

/**
 * Build server-authorized workflow controls shared by ticket cards and conversation sidebars.
 * @param task - Ticket task.
 * @param refresh - Refresh callback.
 * @param includeClose - Whether close button should be included.
 * @returns Array of workflow button elements.
 */
function createTicketTransitionButtons(
    task: TicketTask,
    refresh: () => void | Promise<void>,
    includeClose: boolean = true
): HTMLElement[] {
    const allowed = new Set(task.actions || []);
    return ['claim', 'force_claim', 'release', 'escalate', 'process', 'complete', 'close']
        .filter(action => allowed.has(action) && (includeClose || action !== 'close'))
        .map(action => el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: (event: MouseEvent) => {
                if (action === 'close') return openCloseTicketDialog(task, refresh);
                if (['process', 'complete'].includes(action)) return openResolutionDialog(task, action, refresh);
                return runUIAction(event.currentTarget as HTMLButtonElement, async () => {
                    if (action !== 'claim' && !await showConfirm(t(`ticket.confirm.${action}`))) return false;
                    await transitionTicket(task.id, {
                        action: action === 'force_claim' ? 'claim' : action,
                        force: action === 'force_claim'
                    });
                    await refresh();
                }, {errorKey: 'review.operationFailed'});
            }
        }, t(`ticket.action.${action}`)));
}

/**
 * Build a ticket card.
 * @param task - Ticket.
 * @param onChanged - Detail refresh callback.
 * @returns Ticket card.
 */
export function taskCard(task: TicketTask, onChanged: (() => void | Promise<void>) | null = null): HTMLElement {
    const actions = el('div', {class: 'review-card-actions'});
    const allowed = new Set(onChanged ? task.actions || [] : []);
    if (!onChanged) actions.appendChild(el('button', {
        type: 'button', class: 'pill-btn pill-btn--primary pill-btn--sm',
        onclick: (event: MouseEvent) => runButtonAction(event.currentTarget as HTMLButtonElement, () => openTicket(task.id))
    }, t('ticket.open')));
    if (onChanged) actions.append(...createTicketTransitionButtons(task, onChanged));
    if (onChanged && task.kind === 'publication' && task.status === 'pending') {
        actions.appendChild(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', onclick: (event: MouseEvent) => {
                void runButtonAction(event.currentTarget as HTMLButtonElement, async () => {
                    try {
                        await downloadPublicationBundle(task);
                    } catch (error) {
                        showAlert(caughtErrorMessage(error, 'review.downloadFailed'), 'error');
                    }
                });
            }
        }, createIcon('download'), el('span', {}, t('review.downloadBundle'))));
    }
    if (allowed.has('decision')) {
        actions.append(
            el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--primary pill-btn--sm',
                onclick: async (event: MouseEvent) => {
                    const btn = event.currentTarget as HTMLButtonElement;
                    const confirmKey = task.kind === 'maven_restore' ? 'maven.restoreApproveConfirm' : task.kind === 'publication'
                        ? task.resource_version === '@create'
                            ? 'review.approveCreationConfirm' : 'review.approvePublicationConfirm'
                        : task.kind === 'git_repo_registration'
                            ? 'review.approveCreationConfirm'
                            : 'review.approveConfirm';
                    if (!await showConfirm(t(confirmKey, {
                        resource: task.resource_name || '', version: task.resource_version || ''
                    }))) return;
                    await runButtonAction(btn, async () => {
                        try {
                            await submitDecision(task, 'approved');
                        } catch (error) {
                            showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error');
                        }
                    });
                }
            }, createIcon('check'), el('span', {}, t('review.approve'))),
            el('button', {
                type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm', onclick: () => openRejectDialog(task)
            }, createIcon('close'), el('span', {}, t('review.reject')))
        );
    }
    if (allowed.has('cancel') && !allowed.has('close')) {
        actions.appendChild(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', onclick: () => {
                openCloseTicketDialog(task, onChanged);
            }
        }, t('ticket.action.close')));
    }
    return el('article', {class: 'review-card'},
        el('div', {class: 'review-card-icon'}, createIcon(task.kind === 'publication' ? 'filePackage' : 'refresh')),
        el('div', {class: 'review-card-main'},
            el('div', {class: 'review-card-heading'},
                el('strong', {}, taskTitle(task)),
                el('span', {class: `review-status is-${task.ticket_status}`}, statusLabel(task.ticket_status || ''))
            ),
            el('span', {class: 'review-card-type'}, resourceLabel(task.resource_type),
                task.repository ? ` · ${task.repository}` : ''),
            el('p', {}, directionLabel(task)),
            task.kind === 'report' ? el('p', {}, task.resource_name,
                task.resource_version ? ` · ${task.resource_version}` : '') : null,
            onChanged && task.body ? el('p', {class: 'ticket-body'}, task.body) : null,
            onChanged && task.response ? el('div', {class: 'ticket-response'},
                el('strong', {}, t(`ticket.outcome.${task.outcome}`)), el('p', {class: 'ticket-body'}, task.response)) : null,
            task.admin_only ? el('p', {}, t('ticket.adminOnly')) : null,
            el('div', {class: 'review-card-meta'},
                el('span', {}, t('review.requestedBy', {name: task.requested_by || ''})),
                el('time', {}, formatTimestamp(task.created_at, {fallback: t('common.unknown')})),
                task.decided_by ? el('span', {}, t('review.decidedBy', {name: task.decided_by})) : null,
                task.assignee ? el('span', {}, t('ticket.assignee', {name: task.assignee})) : null,
                task.escalated_by ? el('span', {}, t('ticket.escalatedBy', {name: task.escalated_by})) : null,
                task.escalations ? el('span', {}, t('ticket.escalations', {count: task.escalations})) : null,
                task.kind !== 'report' && task.status === 'rejected' && task.decision_reason
                    ? el('span', {}, task.decision_reason.startsWith('preset:')
                        ? t(`review.rejectPreset.${task.decision_reason.slice(7)}`)
                        : task.decision_reason.startsWith('custom:')
                            ? task.decision_reason.slice(7)
                            : task.decision_reason) : null
            )
        ),
        actions
    );
}

/**
 * Build filter and view toolbar.
 * @returns Toolbar element.
 */
function toolbar(): HTMLElement {
    const viewSelect = makeCustomSelect([
        {value: 'reviewer', label: t('review.assignedToMe')},
        {value: 'requested', label: t('review.requestedByMe')}
    ], activeView, value => {
        activeView = value;
        pageOffset = 0;
        void loadTasks();
    });
    const statusSelect = makeCustomSelect([
        'unprocessed', 'in_progress', 'processed', 'closed', 'completed', 'all'
    ].map(value => ({value, label: statusLabel(value)})), activeStatus, value => {
        activeStatus = value;
        pageOffset = 0;
        void loadTasks();
    });
    const filters = el('div', {class: 'review-type-filters'});
    for (const type of resourceTypes) {
        const button = el('button', {
            type: 'button', class: 'review-filter-chip', 'aria-pressed': String(activeTypes.has(type)),
            onclick: () => {
                if (activeTypes.has(type)) activeTypes.delete(type);
                else activeTypes.add(type);
                button.setAttribute('aria-pressed', String(activeTypes.has(type)));
                pageOffset = 0;
                void loadTasks();
            }
        }, resourceLabel(type));
        filters.appendChild(button);
    }
    return el('div', {class: 'review-toolbar'},
        el('div', {class: 'review-toolbar-selects'}, viewSelect, statusSelect,
            el('button', {
                type: 'button', class: 'action-btn primary-btn',
                onclick: (event: MouseEvent) => runButtonAction(event.currentTarget as HTMLButtonElement, () => openTicketComposer())
            }, t('ticket.create'))), filters);
}

/**
 * Build pagination controls.
 * @param total - Total matching tasks.
 * @returns Pager element or null.
 */
function pager(total: number): HTMLElement | null {
    if (total <= pageSize) return null;
    const page = Math.floor(pageOffset / pageSize);
    const pages = Math.ceil(total / pageSize);
    return el('nav', {class: 'renop-pagination', 'aria-label': t('review.pageSummary', {page: page + 1, pages, total})},
        el('button', {
            type: 'button', class: 'renop-pagination-btn', disabled: page === 0, onclick: () => {
                pageOffset = Math.max(0, pageOffset - pageSize);
                void loadTasks();
            }
        }, t('common.prev')),
        el('span', {class: 'renop-pagination-summary'}, t('review.pageSummary', {page: page + 1, pages, total})),
        el('button', {
            type: 'button', class: 'renop-pagination-btn', disabled: page >= pages - 1, onclick: () => {
                pageOffset += pageSize;
                void loadTasks();
            }
        }, t('common.next'))
    );
}

/**
 * Load and render the active review page.
 * @param options - Rendering options.
 * @returns Completion.
 */
async function loadTasks({refreshToolbar = false}: { refreshToolbar?: boolean } = {}): Promise<void> {
    const generation = ++loadGeneration;
    ensureReviewShell(refreshToolbar);
    await replaceContent(loadingState());
    let types: string | undefined;
    if (activeTypes.size > 0) {
        const aliases: Record<string, string> = {
            docker_image: 'docker', npm_package: 'npm', cargo_package: 'cargo',
            maven_artifact: 'maven', maven_domain: 'maven-domain'
        };
        types = [...activeTypes].flatMap(type => aliases[type] ? [type, aliases[type]] : [type]).join(',');
    }
    try {
        const payload = await getSharedSDK().tickets.listTickets({
            view: activeView,
            status: activeStatus,
            limit: pageSize,
            offset: pageOffset,
            types
        });
        if (generation !== loadGeneration) return;
        const tasks = (Array.isArray(payload?.tasks) ? payload.tasks : []) as TicketTask[];
        const total = Math.max(0, Number(payload?.total) || 0);
        if (pageOffset >= total && pageOffset > 0) {
            pageOffset = Math.max(0, (Math.ceil(total / pageSize) - 1) * pageSize);
            await loadTasks();
            return;
        }
        const list = tasks.length
            ? el('div', {class: 'review-list'}, ...tasks.map(task => taskCard(task)))
            : el('div', {class: 'review-state review-empty'}, createIcon('success'),
                el('strong', {}, t('review.empty')), el('span', {}, t('review.emptyHint')));
        await replaceContent(list, pager(total));
    } catch (error: any) {
        if (generation !== loadGeneration) return;
        const status = Number(error?.status) || 0;
        if (status === 401 || status === 403) {
            requestProtectedRouteExit(status);
            return;
        }
        if (error?.message === 'Unauthorized') return;
        await replaceContent(el('div', {class: 'review-state is-error'},
            createIcon('warning'), el('span', {}, caughtErrorMessage(error, 'review.loadFailed'))));
    }
}

/**
 * Render the routed review center.
 */
export async function loadTicketCenterPage(): Promise<void> {
    const route = parseTicketRoute();
    if (!route) return;
    const owner = localStorage.getItem('username') || '';
    if (owner !== listOwner) {
        listOwner = owner;
        activeView = 'reviewer';
        activeStatus = 'all';
        activeTypes.clear();
        pageOffset = 0;
    }
    if (route.id) {
        await loadTicketDetail(route.id);
    } else {
        if (window.location.pathname !== route.root && window.location.pathname !== routeRoot) {
            window.history.replaceState(null, '', routeRoot);
        }
        await loadTasks({refreshToolbar: true});
    }
}
