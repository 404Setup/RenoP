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
import {apiRequest, fetchProto} from './api.js';
import {showAlert, showConfirm} from './alert.js';
import {el, setBusy} from '@renop/ui/dom';
import {type CustomSelectController, makeCustomSelect} from '@renop/ui/custom-select';
import {createLoadingState} from '@renop/ui/loading';
import {createUserIdentity, RenopDialog} from './components.js';
import {enableDragToScroll} from '@renop/ui/scroll';
import {type AuditLogEntryDtoData, AuditLogList, type AuditLogListData} from '@renop/proto';
import {formatTimestamp} from './time.js';
import {responseErrorMessage} from './response-errors.js';

let currentAuditModal: Promise<any> | null = null;

export interface OpenAuditLogsDialogOptions {
    mode?: 'self' | 'user' | 'global';
    username?: string;
}

type FilterInput = (HTMLInputElement | CustomSelectController) & {
    destroy?: () => void;
    getValue?: () => string;
    setValue?: (val: string) => void;
    setCustomValidity?: (msg: string) => void;
    reportValidity?: () => boolean;
};

/**
 * Build the centred status panel shown before the first audit page loads.
 */
function auditStatusPanel(kind: 'error' | 'empty' = 'empty'): HTMLElement {
    const isError = kind === 'error';
    return el('div', {
        text: t(isError ? 'common.error' : 'common.none'),
        style: {
            padding: isError ? '2rem' : '2.5rem',
            textAlign: 'center',
            fontSize: '0.9rem',
            ...(isError ? {color: '#ef4444'} : {opacity: '0.6'}),
        },
    });
}

/** Render a filterable account identity while preserving masked operators. */
function renderLogIdentity(username?: string): HTMLElement | string {
    if (username === 'Administrator') return t('audit.administrator');
    if (username === 'system') return t('audit.system');
    if (!username) return '-';
    return el('span', {style: {display: 'inline-grid', gap: '2px'}}, createUserIdentity(username),
        el('small', {style: {opacity: '.65'}}, '@' + username));
}

/**
 * Smoothly animate element height changes when content is updated.
 */
function animateModalHeight(element: HTMLElement | null, updateFn: () => void): void {
    if (!element || !element.isConnected) {
        updateFn();
        return;
    }
    const startHeight = element.getBoundingClientRect().height;

    updateFn();

    element.style.height = 'auto';
    const targetHeight = element.getBoundingClientRect().height;

    if (Math.abs(startHeight - targetHeight) < 2) {
        element.style.height = '';
        return;
    }

    element.style.height = `${startHeight}px`;
    element.style.overflow = 'hidden';
    element.style.transition = 'height 0.28s cubic-bezier(0.16, 1, 0.3, 1)';
    void element.offsetHeight;

    requestAnimationFrame(() => {
        element.style.height = `${targetHeight}px`;
    });

    const cleanup = () => {
        element.style.height = '';
        element.style.overflow = '';
        element.style.transition = '';
        element.removeEventListener('transitionend', onEnd);
    };

    const onEnd = (e: TransitionEvent) => {
        if (e.target === element && e.propertyName === 'height') {
            cleanup();
        }
    };

    element.addEventListener('transitionend', onEnd);
    setTimeout(cleanup, 320);
}

/**
 * Open Audit Logs modal.
 */
export async function openAuditLogsDialog(options: OpenAuditLogsDialogOptions = {}): Promise<void> {
    const isSelf = options.mode === 'self';
    const isGlobal = options.mode === 'global';
    const targetUsername = options.username || localStorage.getItem('username') || '';

    let page = 1;
    const pageSize = 15;
    let isFetching = false;
    let hasLoadedOnce = false;

    const titleText = isGlobal ? t('audit.globalTitle') : isSelf
        ? (t('profile.auditLogsTitle') || 'Activity Logs')
        : (t('users.auditLogsTitle', {user: targetUsername}) || `Activity Logs for "${targetUsername}"`);

    const container = el('div', {
        class: 'audit-logs-container',
        style: {minHeight: 'auto', display: 'flex', flexDirection: 'column', gap: '12px'}
    });

    const contentArea = el('div', {
        class: 'audit-logs-list',
        style: {flex: '1', overflowX: 'auto', overflowY: 'auto', maxHeight: '420px'}
    });
    enableDragToScroll(contentArea);

    const paginationArea = el('div', {
        class: 'audit-logs-pagination',
        style: {
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            paddingTop: '8px',
            borderTop: '1px solid var(--border-color, #e5e7eb)',
            fontSize: '0.85rem'
        }
    });

    const fields: Record<string, FilterInput> = {};
    const fieldset = el('fieldset', {
        style: {
            border: '0',
            padding: '0',
            margin: '0',
            minWidth: '0',
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(min(100%, 150px), 1fr))',
            gap: '10px'
        }
    }) as HTMLFieldSetElement;

    const addFilter = (name: string, label: string, type: string = 'text', choices: Array<[string, string]> | null = null) => {
        if (choices) {
            const selectOptions = choices.map(([value, text]) => ({value, label: text}));
            const select = makeCustomSelect(selectOptions, '', () => {
            }) as CustomSelectController;
            fields[name] = select as FilterInput;
            select.style.minWidth = '0';
            fieldset.append(el('label', {
                style: {display: 'grid', gap: '4px', minWidth: '0', fontSize: '.85rem'}
            }, el('span', {}, t(label)), select));
        } else {
            const input = el('input', {
                class: 'cfg-input',
                name,
                type,
                maxLength: name === 'operator' || name === 'username' || name === 'initiator' ? 255 : 64
            }) as HTMLInputElement;
            fields[name] = input as FilterInput;
            input.style.minWidth = '0';
            fieldset.append(el('label', {
                class: type === 'datetime-local' ? 'audit-filter-date' : '',
                style: {display: 'grid', gap: '4px', minWidth: '0', fontSize: '.85rem'}
            }, el('span', {}, t(label)), input));
        }
    };

    const all: [string, string] = ['', t('audit.all')];
    const triggerLabels: Record<string, string> = {
        web: t('audit.trigger.web'),
        api: t('audit.trigger.api'),
        http: t('audit.trigger.http'),
        system: t('audit.trigger.system'),
        unknown: t('audit.trigger.unknown')
    };
    const severityLabels: Record<string, string> = {
        info: t('audit.severity.info'),
        warning: t('audit.severity.warning'),
        error: t('audit.severity.error')
    };
    const AUDIT_ACTIONS = [
        'LOGIN', 'LOGOUT', 'UPLOAD', 'UPLOAD_QUEUED_GPG', 'UPLOAD_QUEUED_REVIEW', 'DELETE',
        'PASSWORD_UPDATE', 'FIDO_UPDATE', 'SETTINGS_UPDATE', 'SESSION_REVOKE',
        'TOKEN_GENERATE', 'TOKEN_REVOKE', 'TOKEN_DISABLE', 'TOKEN_ENABLE',
        'USER_PERMISSION_UPDATE', 'USER_REGISTER', 'USER_BAN', 'USER_UNBAN',
        'ACCOUNT_RETIRE', 'ACCOUNT_EMAIL_RELEASE', 'ACCOUNT_AUDIT_PURGE',
        'PACKAGE_DEPRECATE', 'LOG_CLEAR', 'GPG_UPDATE', 'PROFILE_UPDATE', 'MESSAGE_SEND',
        'REPOSITORY_MIGRATE', 'SUPER_TEAM_CREATE', 'SUPER_TEAM_UPDATE', 'SUPER_TEAM_DELETE',
        'SUPER_TEAM_INVITE', 'SUPER_TEAM_MEMBER_ADD', 'SUPER_TEAM_MEMBER_LEVEL',
        'SUPER_TEAM_MEMBER_VISIBILITY', 'SUPER_TEAM_MEMBER_REMOVE', 'SUPER_TEAM_INVITATION',
        'SUPER_TEAM_LIMIT', 'PUBLICATION_QUOTA_UPDATE', 'REVIEW_REQUEST', 'TICKET_CREATE',
        'TICKET_UPDATE', 'REVIEW_DECISION', 'REVIEW_CANCEL',
        'CARGO_PUBLISH', 'RESOURCE_LOCK', 'RESOURCE_UNLOCK', 'CARGO_DOCS_UPLOAD',
        'CARGO_DOCS_DELETE', 'CARGO_YANK', 'CARGO_UNYANK', 'CARGO_VERSION_DELETE',
        'CARGO_PACKAGE_ARCHIVE', 'CARGO_PACKAGE_RESTORE', 'CARGO_PACKAGE_DELETE',
        'CARGO_TEAM_ADD', 'CARGO_TEAM_INVITE', 'CARGO_TEAM_REMOVE', 'CARGO_TEAM_LEVEL',
        'CARGO_INVITE_ACCEPT', 'CARGO_INVITE_REJECT',
        'DOCKER_MANIFEST_PUT', 'DOCKER_MANIFEST_DELETE', 'DOCKER_BLOB_UPLOAD',
        'DOCKER_BLOB_MOUNT', 'DOCKER_BLOB_DELETE', 'DOCKER_IMAGE_CREATE',
        'DOCKER_IMAGE_UPDATE', 'DOCKER_IMAGE_DELETE', 'DOCKER_TAG_DELETE',
        'DOCKER_TEAM_ADD', 'DOCKER_TEAM_INVITE', 'DOCKER_TEAM_LEVEL',
        'DOCKER_TEAM_REMOVE', 'DOCKER_INVITE_ACCEPT', 'DOCKER_INVITE_REJECT',
        'NPM_PACKAGE_CREATE', 'NPM_PUBLISH', 'NPM_METADATA_UPDATE', 'NPM_VERSION_DELETE',
        'NPM_PACKAGE_ARCHIVE', 'NPM_PACKAGE_RESTORE', 'NPM_PACKAGE_DELETE', 'NPM_DIST_TAG',
        'NPM_TEAM_ADD', 'NPM_TEAM_INVITE', 'NPM_TEAM_LEVEL', 'NPM_TEAM_REMOVE',
        'NPM_INVITE_ACCEPT', 'NPM_INVITE_REJECT',
        'MAVEN_DOMAIN_CREATE', 'MAVEN_DOMAIN_VERIFY', 'MAVEN_DOMAIN_FORCE_VERIFY',
        'MAVEN_DOMAIN_CLOSE', 'MAVEN_DOMAIN_CLAIM_APPROVE', 'MAVEN_DOMAIN_CLAIM_REJECT',
        'MAVEN_ARTIFACT_UPDATE', 'MAVEN_VERSION_DELETE', 'MAVEN_TEAM_ADD',
        'MAVEN_TEAM_INVITE', 'MAVEN_TEAM_LEVEL', 'MAVEN_TEAM_REMOVE', 'MAVEN_TEAM_INVITATION'
    ];
    const actionChoices: Array<[string, string]> = [
        all,
        ...AUDIT_ACTIONS.map(act => {
            const key = 'audit.action.' + act;
            const text = t(key);
            const pair: [string, string] = [act, text === key ? act : text];
            return pair;
        })
    ];
    if (isGlobal) addFilter('kind', 'audit.kind', 'text', [all, ['audit', t('profile.auditLogsTitle')], ['system', t('audit.system')]]);
    addFilter('action', 'audit.action', 'text', actionChoices);
    addFilter('operator', 'audit.operator', 'text', isSelf ? [all, [targetUsername, targetUsername], ['@administrator', t('audit.administrator')]] : null);
    addFilter('initiator', 'audit.initiator', 'text', isSelf ? [all, [targetUsername, targetUsername], ['@administrator', t('audit.administrator')]] : null);
    if (isGlobal) addFilter('username', 'audit.account');
    addFilter('trigger', 'audit.trigger', 'text', [all, ...Object.entries(triggerLabels)]);
    if (isGlobal) addFilter('severity', 'audit.severity', 'text', [all, ...Object.entries(severityLabels)]);
    addFilter('from', 'audit.from', 'datetime-local');
    addFilter('until', 'audit.until', 'datetime-local');

    let filters = new URLSearchParams();
    const filterForm = el('form', {class: 'audit-filters'}, fieldset) as HTMLFormElement;
    const apply = el('button', {type: 'submit', class: 'pill-btn pill-btn--primary'}, t('audit.apply'));
    const reset = el('button', {
        type: 'button', class: 'pill-btn', onClick: () => {
            if (isFetching) return;
            filterForm.reset();
            for (const input of Object.values(fields)) {
                if (typeof input.setValue === 'function') {
                    input.setValue('');
                }
            }
            if (fields.until?.setCustomValidity) fields.until.setCustomValidity('');
            filters = new URLSearchParams();
            page = 1;
            void loadLogs();
        }
    }, t('audit.reset'));
    fieldset.append(el('div', {style: {display: 'flex', gap: '6px', alignItems: 'end'}}, apply, reset));

    filterForm.addEventListener('submit', event => {
        event.preventDefault();
        if (isFetching) return;
        const next = new URLSearchParams();
        for (const [name, input] of Object.entries(fields)) {
            const val = typeof input.getValue === 'function' ? input.getValue() : (input as HTMLInputElement).value;
            if (val) next.set(name, name === 'from' || name === 'until' ? String(new Date(val).getTime()) : val.trim());
        }
        if (next.has('from') && next.has('until') && Number(next.get('from')) > Number(next.get('until'))) {
            if (fields.until?.setCustomValidity) fields.until.setCustomValidity(t('audit.invalidFilter'));
            if (fields.until?.reportValidity) fields.until.reportValidity();
            return;
        }
        filters = next;
        page = 1;
        void loadLogs();
    });

    fields.from?.addEventListener?.('input', () => fields.until?.setCustomValidity?.(''));
    fields.until?.addEventListener?.('input', () => fields.until?.setCustomValidity?.(''));
    container.appendChild(filterForm);
    container.appendChild(contentArea);
    container.appendChild(paginationArea);

    const loadLogs = async (direction: 'next' | 'prev' | null = null): Promise<void> => {
        if (isFetching) return;
        isFetching = true;
        fieldset.disabled = true;

        const modalContent = container.closest<HTMLElement>('.modal-content');

        if (!hasLoadedOnce) {
            contentArea.replaceChildren(
                createLoadingState(t('audit.loading'), 'sessions-loading')
            );
            paginationArea.replaceChildren();
        } else {
            setBusy(contentArea);
            paginationArea.querySelectorAll('button').forEach(b => {
                b.disabled = true;
            });
        }

        try {
            const query = new URLSearchParams(filters);
            query.set('page', String(page));
            query.set('page_size', String(pageSize));
            const base = isGlobal ? '/api/auth/logs' : isSelf
                ? '/api/auth/profile/audit-logs'
                : `/api/auth/users/${encodeURIComponent(targetUsername)}/audit-logs`;
            const endpoint = `${base}?${query}`;

            const {response: res, data} = await fetchProto<AuditLogListData>(endpoint, AuditLogList);
            if (!res.ok || !data) {
                showAlert(await responseErrorMessage(res, 'common.error'), 'error');
                setBusy(contentArea, false);
                if (!hasLoadedOnce) {
                    contentArea.replaceChildren(auditStatusPanel('error'));
                } else {
                    showAlert(t('common.error'), 'error');
                }
                return;
            }

            const logs = data.logs || [];
            const total = Number(data.total || 0);

            const renderNewContent = () => {
                setBusy(contentArea, false);
                contentArea.replaceChildren();

                container.style.minHeight = 'auto';
                if (logs.length === 0) {
                    contentArea.replaceChildren(auditStatusPanel('empty'));
                } else {
                    const table = el('table', {
                            class: 'audit-table',
                            style: {width: '100%', minWidth: '650px', borderCollapse: 'collapse', fontSize: '0.85rem'}
                        },
                        el('thead', {},
                            el('tr', {
                                    style: {
                                        borderBottom: '1px solid var(--border-color, #e5e7eb)',
                                        textAlign: 'left',
                                        opacity: '0.7'
                                    }
                                },
                                el('th', {
                                    style: {
                                        padding: '8px 12px',
                                        whiteSpace: 'nowrap'
                                    }
                                }, t('audit.time') || 'Time'),
                                el('th', {
                                    style: {
                                        padding: '8px 12px',
                                        whiteSpace: 'nowrap'
                                    }
                                }, t('audit.action') || 'Action'),
                                el('th', {
                                    style: {
                                        padding: '8px 12px',
                                        whiteSpace: 'nowrap'
                                    }
                                }, t('audit.operator') || 'Operator'),
                                el('th', {style: {padding: '8px 12px', whiteSpace: 'nowrap'}}, t('audit.initiator')),
                                el('th', {style: {padding: '8px 12px', whiteSpace: 'nowrap'}}, t('audit.trigger')),
                                ...(isGlobal ? [el('th', {style: {padding: '8px 12px'}}, t('audit.account'))] : []),
                                el('th', {style: {padding: '8px 12px'}}, t('audit.details') || 'Details'),
                                el('th', {
                                    style: {
                                        padding: '8px 12px',
                                        whiteSpace: 'nowrap'
                                    }
                                }, t('audit.authMethod') || 'Auth Method'),
                                el('th', {style: {padding: '8px 12px', whiteSpace: 'nowrap'}}, t('audit.ip') || 'IP')
                            )
                        )
                    );

                    const tbody = el('tbody');
                    logs.forEach((log: AuditLogEntryDtoData) => {
                        const tr = el('tr', {
                            style: {
                                borderBottom: '1px solid var(--border-color, #e5e7eb)',
                                opacity: '0.9'
                            }
                        });

                        const timeTd = el('td', {style: {padding: '8px 12px', whiteSpace: 'nowrap', opacity: '0.75'}},
                            formatTimestamp(log.created_at, {fallback: t('common.unknown')})
                        );

                        const actionBadge = renderActionBadge(log.action || '');
                        if (isGlobal && log.kind === 'system') actionBadge.title = severityLabels[log.severity || ''] || log.severity || '';
                        const actionTd = el('td', {style: {padding: '8px 12px', whiteSpace: 'nowrap'}}, actionBadge);
                        if (isGlobal) actionTd.append(el('div', {
                                style: {
                                    fontSize: '.72rem',
                                    opacity: '.75',
                                    marginTop: '4px'
                                }
                            },
                            `${log.kind === 'system' ? t('audit.system') : t('profile.auditLogsTitle')} · ${severityLabels[log.severity || ''] || log.severity || ''}`));

                        const displayOp = renderLogIdentity(log.operator);
                        const opTd = el('td', {
                            style: {
                                padding: '8px 12px',
                                fontWeight: '500',
                                whiteSpace: 'nowrap'
                            }
                        }, displayOp);

                        const detailsTd = el('td', {
                            style: {
                                padding: '8px 12px',
                                maxWidth: '280px',
                                minWidth: '160px',
                                wordBreak: 'break-word'
                            }
                        }, log.details || '-');

                        const authTd = el('td', {
                            style: {
                                padding: '8px 12px',
                                whiteSpace: 'nowrap',
                                opacity: '0.8'
                            }
                        }, log.auth_method || '-');

                        const ipTd = el('td', {
                            style: {
                                padding: '8px 12px',
                                whiteSpace: 'nowrap',
                                fontFamily: 'monospace',
                                opacity: '0.75'
                            }
                        }, log.ip || '-');

                        const triggerLabel = triggerLabels[log.trigger || ''] || log.trigger || '-';
                        const triggerTd = el('td', {style: {padding: '8px 12px', whiteSpace: 'nowrap'}}, triggerLabel);
                        const initiator = renderLogIdentity(log.initiator);
                        tr.append(timeTd, actionTd, opTd, el('td', {style: {padding: '8px 12px'}}, initiator), triggerTd);
                        if (isGlobal) tr.append(el('td', {style: {padding: '8px 12px'}}, renderLogIdentity(log.username)));
                        tr.append(detailsTd, authTd, ipTd);
                        tbody.appendChild(tr);
                    });

                    table.appendChild(tbody);

                    if (direction === 'next') {
                        tbody.classList.add('is-page-enter-next');
                    } else if (direction === 'prev') {
                        tbody.classList.add('is-page-enter-prev');
                    } else if (hasLoadedOnce) {
                        tbody.classList.add('is-content-entering');
                    }

                    contentArea.appendChild(table);
                }

                paginationArea.replaceChildren();
                const totalPages = Math.ceil(total / pageSize) || 1;
                const recordsLabel = total === 1 ? (t('common.record') || 'record') : (t('common.records') || 'records');
                const pageInfo = el('span', {style: {opacity: '0.7'}}, `${total} ${recordsLabel}`);

                const prevBtn = el('button', {
                    type: 'button',
                    class: 'pill-btn',
                    style: {padding: '4px 10px', fontSize: '0.8rem'},
                    disabled: page <= 1,
                    onClick: () => {
                        if (page > 1 && !isFetching) {
                            page--;
                            void loadLogs('prev');
                        }
                    }
                }, t('common.prev') || 'Prev') as HTMLButtonElement;

                const nextBtn = el('button', {
                    type: 'button',
                    class: 'pill-btn',
                    style: {padding: '4px 10px', fontSize: '0.8rem'},
                    disabled: page >= totalPages,
                    onClick: () => {
                        if (page < totalPages && !isFetching) {
                            page++;
                            void loadLogs('next');
                        }
                    }
                }, t('common.next') || 'Next') as HTMLButtonElement;

                const jumpInput = el('input', {
                    type: 'number',
                    class: 'cfg-input',
                    min: '1',
                    max: String(totalPages),
                    value: String(page),
                    style: {
                        width: '54px',
                        padding: '2px 6px',
                        fontSize: '0.8rem',
                        textAlign: 'center',
                        margin: '0 4px',
                        display: 'inline-block'
                    }
                }) as HTMLInputElement;

                const doJump = () => {
                    if (isFetching) return;
                    let target = parseInt(jumpInput.value, 10);
                    if (isNaN(target) || target < 1) target = 1;
                    if (target > totalPages) target = totalPages;
                    if (target !== page) {
                        const dir = target > page ? 'next' : 'prev';
                        page = target;
                        void loadLogs(dir);
                    } else {
                        jumpInput.value = String(page);
                    }
                };

                jumpInput.addEventListener('keydown', (e: KeyboardEvent) => {
                    if (e.key === 'Enter') {
                        e.preventDefault();
                        doJump();
                    }
                });
                jumpInput.addEventListener('change', () => {
                    doJump();
                });

                const jumpLabel = el('span', {
                        style: {
                            opacity: '0.85',
                            display: 'inline-flex',
                            alignItems: 'center',
                            gap: '4px'
                        }
                    },
                    el('span', {}, t('common.page') || 'Page'),
                    jumpInput,
                    el('span', {}, `/ ${totalPages}`)
                );

                const controls = el('div', {style: {display: 'flex', alignItems: 'center', gap: '6px'}},
                    prevBtn,
                    jumpLabel,
                    nextBtn
                );

                paginationArea.append(pageInfo, controls);
            };

            if (modalContent) {
                animateModalHeight(modalContent, renderNewContent);
            } else {
                renderNewContent();
            }

            hasLoadedOnce = true;

        } catch (err) {
            console.error('Failed to load audit logs:', err);
            setBusy(contentArea, false);
            if (!hasLoadedOnce) {
                contentArea.replaceChildren(auditStatusPanel('error'));
            } else {
                showAlert(t('common.error'), 'error');
            }
        } finally {
            isFetching = false;
            fieldset.disabled = false;
        }
    };

    const footerButtons: Array<{
        text: string;
        className: string;
        onClick: (event: Event, dialog: RenopDialog<any>) => Promise<void> | void;
    }> = [];

    const destroySelects = () => {
        for (const input of Object.values(fields)) {
            if (typeof input.destroy === 'function') {
                input.destroy();
            }
        }
    };

    if (isGlobal) {
        footerButtons.push({
            text: t('audit.clearGlobalLogs') || 'Clear Global Logs',
            className: 'pill-btn pill-btn--danger pill-btn--sm',
            onClick: async (_e, _dialog) => {
                const confirmMsg = t('audit.confirmClearGlobalLogs') || 'Are you sure you want to clear global audit logs?';
                if (await showConfirm(confirmMsg)) {
                    try {
                        const delRes = await apiRequest('/api/auth/logs', {method: 'DELETE'});
                        if (delRes.ok) {
                            showAlert(t('audit.globalLogsCleared') || 'Global audit logs cleared', 'success');
                            void loadLogs();
                        } else {
                            showAlert(t('common.error'), 'error');
                        }
                    } catch {
                        showAlert(t('common.error'), 'error');
                    }
                }
            }
        });
    }

    if (!isSelf && !isGlobal && targetUsername) {
        footerButtons.push({
            text: t('users.clearAuditLogs') || 'Clear User Logs',
            className: 'pill-btn pill-btn--danger pill-btn--sm',
            onClick: async (_e, _dialog) => {
                const confirmMsg = t('users.confirmClearAuditLogs', {user: targetUsername});
                if (await showConfirm(confirmMsg)) {
                    try {
                        const delRes = await apiRequest(`/api/auth/users/${encodeURIComponent(targetUsername)}/audit-logs`, {method: 'DELETE'});
                        if (delRes.ok) {
                            showAlert(t('users.auditLogsCleared'), 'success');
                            void loadLogs();
                        } else {
                            showAlert(t('common.error'), 'error');
                        }
                    } catch {
                        showAlert(t('common.error'), 'error');
                    }
                }
            }
        });
    }

    footerButtons.push({
        text: t('common.close') || 'Close',
        className: 'pill-btn pill-btn--soft pill-btn--sm',
        onClick: (_e, dialog) => {
            destroySelects();
            dialog.close(true);
        }
    });

    currentAuditModal = RenopDialog.show({
        id: 'audit-logs-modal',
        maxWidth: '850px',
        icon: 'fileText',
        title: titleText,
        body: container,
        footer: footerButtons
    });

    void loadLogs();
}

/**
 * Build a localized, color-coded audit action badge.
 */
function renderActionBadge(action: string): HTMLSpanElement {
    let color = '#6b7280';
    let bg = 'rgba(107, 114, 128, 0.1)';

    switch (action) {
        case 'LOGIN':
            color = '#10b981';
            bg = 'rgba(16, 185, 129, 0.1)';
            break;
        case 'LOGOUT':
            color = '#f59e0b';
            bg = 'rgba(245, 158, 11, 0.1)';
            break;
        case 'UPLOAD':
            color = '#3b82f6';
            bg = 'rgba(59, 130, 246, 0.1)';
            break;
        case 'DELETE':
            color = '#ef4444';
            bg = 'rgba(239, 68, 68, 0.1)';
            break;
        case 'PASSWORD_UPDATE':
            color = '#8b5cf6';
            bg = 'rgba(139, 92, 246, 0.1)';
            break;
        case 'FIDO_UPDATE':
            color = '#10b981';
            bg = 'rgba(16, 185, 129, 0.1)';
            break;
        case 'SETTINGS_UPDATE':
            color = '#6366f1';
            bg = 'rgba(99, 102, 241, 0.1)';
            break;
        case 'SESSION_REVOKE':
            color = '#ec4899';
            bg = 'rgba(236, 72, 153, 0.1)';
            break;
        case 'TOKEN_GENERATE':
            color = '#06b6d4';
            bg = 'rgba(6, 182, 212, 0.1)';
            break;
        case 'USER_PERMISSION_UPDATE':
            color = '#f97316';
            bg = 'rgba(249, 115, 22, 0.1)';
            break;
        case 'LOG_CLEAR':
            color = '#ef4444';
            bg = 'rgba(239, 68, 68, 0.1)';
            break;
    }
    if (String(action).startsWith('CARGO_')) {
        color = '#b45309';
        bg = 'rgba(245, 158, 11, 0.12)';
    }

    const badge = document.createElement('span');
    badge.className = 'audit-action-badge';
    badge.style.cssText = `display: inline-block; white-space: nowrap; flex-shrink: 0; padding: 2px 8px; border-radius: 6px; font-size: 0.75rem; font-weight: 600; color: ${color}; background: ${bg};`;
    const translationKey = 'audit.action.' + action;
    const translation = t(translationKey);
    badge.textContent = translation === translationKey ? action : translation;
    return badge;
}
