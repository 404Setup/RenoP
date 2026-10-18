/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {apiRequest, fetchProto, postProto, putProto} from './api.js';
import {
    type APITokenDetailsData,
    APITokenList,
    APITokenRequest,
    APITokenResult,
    APITokenScopes,
    APITokenState,
    type APITokenTargetValuesData
} from '@renop/proto/security';
import {showAlert, showConfirm} from './alert.js';
import {writeClipboardText} from './clipboard.js';
import {createIcon, RenopDialog} from './components.js';
import {openAPITokenTargets} from './api-token-targets.js';
import {openAPITokenIPPolicy} from './api-token-ip-policy.js';
import {runButtonAction} from '@renop/ui';
import {t} from './i18n.js';
import {formatTimestamp} from './time.js';
import {el} from '@renop/ui/dom';
import {type CustomSelectController, makeCustomSelect} from '@renop/ui/custom-select';
import {morphElementHeight} from '@renop/ui/height-anim';

export interface DecodedAPIToken {
    id: string;
    name: string;
    scopes: string[];
    targets: Record<string, string[]>;
    expires_at?: number | string | null;
    created_at?: number | string | null;
    disabled?: boolean;
}

export interface APITokenCatalog {
    scopes: string[];
    targetKinds: Record<string, string>;
    targetLimit: number;
}

interface APITokenManagerState {
    count: HTMLElement;
    create: HTMLButtonElement;
    list: HTMLElement;
    tokens: DecodedAPIToken[];
    limit: number;
    reload: (() => Promise<void>) | null;
    loaded: boolean;
    loadFailed: boolean;
    catalog: APITokenCatalog;
}

interface APITokenCreateState {
    expiration: HTMLElement;
    getValue: () => string;
}

const scopeKeys: Record<string, string> = Object.freeze({
    'repository:read': 'repositoryRead',
    'repository:publish': 'repositoryPublish',
    'repository:delete': 'repositoryDelete',
    'package:create': 'packageCreate',
    'package:metadata': 'packageMetadata',
    'package:lifecycle': 'packageLifecycle',
    'team:manage': 'teamManage',
    'domain:read': 'domainRead',
    'domain:create': 'domainCreate',
    'domain:verify': 'domainVerify',
    'domain:lifecycle': 'domainLifecycle',
    'package:manage': 'packageManage',
    'domain:manage': 'domainManage',
    'messages:read': 'messagesRead',
    'account:read': 'accountRead',
    'account:write': 'accountWrite',
    'statistics:read': 'statisticsRead',
    'admin:users': 'adminUsers',
    'admin:repositories': 'adminRepositories',
    'admin:settings': 'adminSettings',
    'admin:audit': 'adminAudit',
    'admin:notifications': 'adminNotifications',
    'admin:updates': 'adminUpdates',
    'admin:statistics': 'adminStatistics',
});

interface ScopeGroupDef {
    key: string;
    scopes: string[];
}

const scopeGroups: readonly ScopeGroupDef[] = Object.freeze([
    {key: 'repository', scopes: ['repository:read', 'repository:publish', 'repository:delete']},
    {key: 'package', scopes: ['package:create', 'package:metadata', 'package:lifecycle', 'team:manage']},
    {key: 'domain', scopes: ['domain:read', 'domain:create', 'domain:verify', 'domain:lifecycle']},
    {key: 'account', scopes: ['messages:read', 'account:read', 'account:write', 'statistics:read']},
    {
        key: 'administration', scopes: [
            'admin:users', 'admin:repositories', 'admin:settings', 'admin:audit',
            'admin:notifications', 'admin:updates', 'admin:statistics'
        ]
    },
]);

let apiTokenLoadSequence = 0;
let cachedTokenCount: number | null = null;
let cachedTokenLimit = 50;
let activeAPITokenManager: APITokenManagerState | null = null;
let activeAPITokenCreate: APITokenCreateState | null = null;

/**
 * Translate one stable API-token scope.
 */
function scopeLabel(scope: string): string {
    const suffix = scopeKeys[scope];
    return suffix ? t(`profile.apiTokenScope.${suffix}`) : scope;
}

/**
 * Render the profile API-token summary from cached non-secret metadata.
 */
function renderAPITokenSummary(count: number, limit: number): void {
    const status = document.getElementById('profile-api-token-status');
    if (!status) return;
    status.removeAttribute('data-i18n');
    status.textContent = count === 0
        ? t('profile.apiTokensNone')
        : t('profile.apiTokensCount', {count, limit});
}

/**
 * Set a localized inline form error and retain its key for live language changes.
 */
function setInlineError(target: HTMLElement, key: string, params: Record<string, string | number> = {}): void {
    if (!key) {
        delete target.dataset.apiTokenErrorKey;
        delete target.dataset.apiTokenErrorParams;
        target.textContent = '';
        return;
    }
    target.dataset.apiTokenErrorKey = key;
    target.dataset.apiTokenErrorParams = JSON.stringify(params);
    target.textContent = t(key, params);
}

/**
 * Morph a token form around a localized error update.
 */
function morphInlineError(container: HTMLElement, target: HTMLElement, key: string, params: Record<string, string | number> = {}): void {
    void morphElementHeight(container, () => setInlineError(target, key, params), {duration: 200});
}

/**
 * Build localized expiration choices for the shared custom-select control.
 */
function expirationOptions(): Array<{ value: string, label: string }> {
    return [
        ['7', 'sevenDays'], ['30', 'thirtyDays'], ['90', 'ninetyDays'],
        ['365', 'oneYear'], ['0', 'never']
    ].map(([value, key]) => ({value, label: t(`profile.apiTokenExpiry.${key}`)}));
}

/**
 * Load the current token metadata without exposing credential values.
 */
async function fetchAPITokens(): Promise<{ tokens: DecodedAPIToken[], limit: number }> {
    const {
        response,
        data: result
    } = await fetchProto('/api/auth/profile/api-tokens', APITokenList, {cache: 'no-store'});
    if (!response.ok || !result) throw new Error('API token list request failed');
    return {
        tokens: Array.isArray(result.tokens) ? result.tokens.map(decodeAPIToken) : [],
        limit: Number(result.limit) || 50,
    };
}

/**
 * Load the scope catalog already reduced to the current account's permissions.
 */
async function fetchAllowedScopes(): Promise<APITokenCatalog> {
    const {
        response,
        data: result
    } = await fetchProto('/api/auth/profile/api-tokens/scopes', APITokenScopes, {cache: 'no-store'});
    if (!response.ok || !result) throw new Error('API token scope request failed');
    return {
        scopes: Array.isArray(result.scopes) ? result.scopes : [],
        targetKinds: result.target_kinds && typeof result.target_kinds === 'object' ? result.target_kinds : {},
        targetLimit: Number(result.target_limit) || 128,
    };
}

function encodeAPITokenTargets(targets: Record<string, string[]>): Record<string, APITokenTargetValuesData> {
    return Object.fromEntries(
        Object.entries(targets || {}).map(([scope, values]) => [scope, {values: values || []}])
    );
}

function decodeAPIToken(token: APITokenDetailsData): DecodedAPIToken {
    const targetEntries = Object.entries(token.targets || {}) as [string, APITokenTargetValuesData][];
    return {
        id: token.id || '',
        name: token.name || '',
        scopes: token.scopes || [],
        targets: Object.fromEntries(
            targetEntries.map(([scope, entry]) => [scope, entry?.values || []])
        ),
        expires_at: token.expires_at,
        created_at: token.created_at,
        disabled: token.disabled,
    };
}

/**
 * Update the compact API-token count on the profile page.
 */
export async function refreshAPITokenSummary(): Promise<void> {
    const sequence = ++apiTokenLoadSequence;
    const status = document.getElementById('profile-api-token-status');
    if (!status) return;
    try {
        const result = await fetchAPITokens();
        if (sequence !== apiTokenLoadSequence) return;
        cachedTokenCount = result.tokens.length;
        cachedTokenLimit = result.limit;
        renderAPITokenSummary(cachedTokenCount, cachedTokenLimit);
    } catch (err) {
        if (sequence !== apiTokenLoadSequence) return;
        const error = err as Error;
        console.error('Failed to load API token summary', error);
        status.textContent = t('profile.apiTokensLoadFailed');
    }
}

/**
 * Show a newly generated secret exactly once with shared clipboard feedback.
 */
function showAPITokenSecret(secret: string, token: DecodedAPIToken): void {
    const code = el('code', {class: 'profile-api-token-secret'}, secret);
    const body = el('div', {class: 'profile-api-token-secret-dialog'},
        el('div', {
            class: 'profile-recovery-warning', 'data-i18n': 'profile.apiTokenSecretWarning'
        }, t('profile.apiTokenSecretWarning')),
        el('div', {class: 'profile-api-token-secret-name'}, token.name || ''),
        code
    );
    void RenopDialog.show({
        id: 'profile-api-token-secret-dialog',
        maxWidth: '680px',
        icon: 'fileKey',
        title: el('span', {'data-i18n': 'profile.apiTokenCreatedTitle'}, t('profile.apiTokenCreatedTitle')),
        subtitle: el('span', {'data-i18n': 'profile.apiTokenCreatedDesc'}, t('profile.apiTokenCreatedDesc')),
        body,
        footer: [
            {
                id: 'profile-api-token-copy',
                text: t('profile.apiTokenCopy'),
                className: 'action-btn',
                onClick: async () => {
                    try {
                        await writeClipboardText(secret);
                        showAlert(t('prompt.copied'), 'success');
                    } catch (err) {
                        const error = err as Error;
                        console.error('Failed to copy API token', error);
                        showAlert(t('profile.apiTokenCopyFailed'), 'error');
                    }
                }
            },
            {
                id: 'profile-api-token-secret-close',
                text: t('common.close'),
                className: 'action-btn primary-btn',
                onClick: (_event, dialog) => dialog.close(true)
            }
        ]
    });
}

/**
 * Create a scope checkbox using the server-approved scope catalog.
 */
function createScopeOption(
    scope: string,
    targetKind: string | undefined,
    targetSelections: Map<string, string[]>,
    targetLimit: number
): HTMLDivElement {
    const input = el('input', {type: 'checkbox', value: scope, name: 'api-token-scope'}) as HTMLInputElement;
    if (scope === 'repository:read' || scope === 'repository:publish') input.checked = true;
    const option = el('label', {class: 'profile-api-token-scope-option'}, input,
        el('span', {class: 'profile-api-token-scope-copy'},
            el('strong', {'data-api-token-scope': scope}, scopeLabel(scope)), el('code', {}, scope))
    );
    const entry = el('div', {class: 'profile-api-token-scope-entry'}, option) as HTMLDivElement;
    if (!targetKind) return entry;
    const summary = el('small', {class: 'profile-api-token-target-summary', 'data-api-token-target-count': '0'},
        t('profile.apiTokenAllTargets')) as HTMLElement;
    const edit = el('button', {
        type: 'button', class: 'profile-api-token-target-edit',
        title: t('common.edit'), 'aria-label': t('common.edit') + ' · ' + scopeLabel(scope),
        onclick: () => openAPITokenTargets({
            label: scopeLabel(scope), kind: targetKind, targets: targetSelections.get(scope) || [], limit: targetLimit,
            onConfirm: (values: string[]) => {
                targetSelections.set(scope, values);
                summary.dataset.apiTokenTargetCount = String(values.length);
                summary.textContent = values.length ? t('profile.apiTokenSelectedTargets', {count: values.length}) : t('profile.apiTokenAllTargets');
                summary.title = values.join(', ');
            },
        }),
    }, createIcon('edit')) as HTMLButtonElement;
    // The controls stay inside one compact card; neither column expands on selection.
    const sync = () => {
        edit.disabled = !input.checked;
        entry.classList.toggle('is-selected', input.checked);
    };
    input.addEventListener('change', sync);
    sync();
    const copySpan = option.querySelector('.profile-api-token-scope-copy');
    if (copySpan) copySpan.appendChild(summary);
    entry.appendChild(edit);
    return entry;
}

/**
 * Group server-approved scopes by target capability without reordering within each group.
 */
function createScopeGroups(
    allowedScopes: string[],
    targetKinds: Record<string, string>,
    targetSelections: Map<string, string[]>,
    targetLimit: number
): HTMLDivElement {
    const allowed = new Set(allowedScopes);
    const groups = scopeGroups.map(group => {
        const scopes = group.scopes.filter(scope => allowed.has(scope));
        if (scopes.length === 0) return null;
        return el('section', {class: 'profile-api-token-scope-group'},
            el('h4', {
                class: 'profile-api-token-scope-group-title',
                'data-i18n': `profile.apiTokenScopeGroup.${group.key}`
            }, t(`profile.apiTokenScopeGroup.${group.key}`)),
            el('div', {class: 'profile-api-token-scope-grid'},
                ...scopes.map(scope => createScopeOption(scope, targetKinds[scope], targetSelections, targetLimit)))
        );
    }).filter((g): g is HTMLElement => Boolean(g));
    return el('div', {class: 'profile-api-token-scope-groups'}, ...groups) as HTMLDivElement;
}

/**
 * Open the token creation form and return through onCreated after persistence.
 */
function openCreateAPITokenDialog(catalog: APITokenCatalog, onCreated: () => Promise<void>): void {
    if (document.getElementById('profile-api-token-create-dialog')) return;
    const nameInput = el('input', {
        class: 'profile-input', type: 'text', maxlength: '80', autocomplete: 'off',
        placeholder: t('profile.apiTokenNamePlaceholder'),
        'data-i18n-placeholder': 'profile.apiTokenNamePlaceholder'
    }) as HTMLInputElement;
    let expirationValue = '30';
    const expiration = makeCustomSelect(expirationOptions(), expirationValue, value => {
        expirationValue = value;
    });
    expiration.classList.add('profile-api-token-expiration');
    const targetSelections = new Map<string, string[]>();
    const scopeGrid = createScopeGroups(catalog.scopes, catalog.targetKinds, targetSelections, catalog.targetLimit);
    const error = el('p', {class: 'password-recovery-error', role: 'alert'}) as HTMLParagraphElement;
    const body = el('div', {class: 'profile-api-token-create-form'},
        el('label', {}, el('span', {'data-i18n': 'profile.apiTokenName'}, t('profile.apiTokenName')), nameInput),
        el('label', {}, el('span', {'data-i18n': 'profile.apiTokenExpiration'}, t('profile.apiTokenExpiration')), expiration),
        el('fieldset', {class: 'profile-api-token-scopes'},
            el('legend', {'data-i18n': 'profile.apiTokenScopes'}, t('profile.apiTokenScopes')),
            el('p', {
                class: 'profile-security-hint', 'data-i18n': 'profile.apiTokenScopesHint'
            }, t('profile.apiTokenScopesHint')),
            scopeGrid
        ),
        error
    ) as HTMLDivElement;
    void RenopDialog.show({
        id: 'profile-api-token-create-dialog',
        glass: false,
        className: 'profile-api-token-create-modal',
        maxWidth: '720px',
        icon: 'fileKey',
        title: el('span', {'data-i18n': 'profile.createApiToken'}, t('profile.createApiToken')),
        subtitle: el('span', {'data-i18n': 'profile.createApiTokenDesc'}, t('profile.createApiTokenDesc')),
        body,
        form: {
            id: 'profile-api-token-create-form',
            onSubmit: async (event: Event, dialog: RenopDialog) => {
                event.preventDefault();
                morphInlineError(body, error, '');
                const checkedBoxes = Array.from(scopeGrid.querySelectorAll('input:checked')) as HTMLInputElement[];
                const scopes = checkedBoxes.map(input => input.value);
                if (!nameInput.value.trim()) {
                    morphInlineError(body, error, 'profile.apiTokenNameRequired');
                    nameInput.focus();
                    return;
                }
                if (scopes.length === 0) {
                    morphInlineError(body, error, 'profile.apiTokenScopeRequired');
                    return;
                }
                const targets: Record<string, string[]> = {};
                let targetCount = 0;
                scopes.forEach(scope => {
                    const values = targetSelections.get(scope) || [];
                    if (values.length > 0) {
                        targets[scope] = values;
                        targetCount += values.length;
                    }
                });
                if (targetCount > catalog.targetLimit) {
                    morphInlineError(body, error, 'profile.apiTokenTargetLimitReached', {
                        limit: catalog.targetLimit,
                    });
                    return;
                }
                const submit = dialog.querySelector('#profile-api-token-create-submit') as HTMLButtonElement | null;
                await runButtonAction(submit, async () => {
                    const days = Number(expirationValue) || 0;
                    const {response, data: result} = await postProto('/api/auth/profile/api-tokens', APITokenRequest, {
                        name: nameInput.value.trim(), scopes, targets: encodeAPITokenTargets(targets),
                        expires_at: days > 0 ? Date.now() + days * 86400000 : null,
                    }, APITokenResult);
                    if (!response.ok || !result) {
                        const code = response.headers.get('X-Renop-Error-Code');
                        morphInlineError(body, error, code === 'API_TOKEN_NAME_CONFLICT'
                            ? 'profile.apiTokenNameConflict'
                            : (code === 'API_TOKEN_LIMIT'
                                ? 'profile.apiTokenLimitReached'
                                : 'profile.apiTokenCreateFailed'));
                        return;
                    }
                    if (!result.secret || !result.token) {
                        morphInlineError(body, error, 'profile.apiTokenCreateFailed');
                        return;
                    }
                    dialog.close(true);
                    showAPITokenSecret(result.secret, decodeAPIToken(result.token));
                    showAlert(t('profile.apiTokenCreatedNotice'), 'success');
                    try {
                        await onCreated();
                    } catch (reloadErr) {
                        const reloadError = reloadErr as Error;
                        console.error('Failed to refresh API tokens after creation', reloadError);
                    }
                });
            }
        },
        footer: [
            {
                id: 'profile-api-token-create-cancel', text: t('common.cancel'), className: 'action-btn',
                onClick: (_event, dialog) => dialog.close(false)
            },
            {
                id: 'profile-api-token-create-submit', text: t('common.create'),
                className: 'action-btn primary-btn', type: 'submit'
            }
        ]
    }).finally(() => {
        if (activeAPITokenCreate?.expiration === expiration) activeAPITokenCreate = null;
    });
    activeAPITokenCreate = {
        expiration,
        getValue: () => expirationValue,
    };
    requestAnimationFrame(() => nameInput.focus());
}

/**
 * Open dialog to edit token name and scope / target policies.
 */
function openEditAPITokenDialog(token: DecodedAPIToken, catalog: APITokenCatalog, onUpdated: () => Promise<void>): void {
    if (document.getElementById('profile-api-token-edit-dialog')) return;
    const nameInput = el('input', {
        class: 'profile-input', type: 'text', maxlength: '80', autocomplete: 'off',
        value: token.name || '',
        placeholder: t('profile.apiTokenNamePlaceholder'),
        'data-i18n-placeholder': 'profile.apiTokenNamePlaceholder'
    }) as HTMLInputElement;
    const targetSelections = new Map<string, string[]>();
    if (token.targets && typeof token.targets === 'object') {
        Object.entries(token.targets).forEach(([scope, targets]) => {
            if (Array.isArray(targets) && targets.length > 0) {
                targetSelections.set(scope, [...targets]);
            }
        });
    }
    const tokenScopes = new Set(Array.isArray(token.scopes) ? token.scopes : []);
    const scopeGrid = createScopeGroups(catalog.scopes, catalog.targetKinds, targetSelections, catalog.targetLimit);
    (scopeGrid.querySelectorAll('input[type="checkbox"]') as NodeListOf<HTMLInputElement>).forEach(input => {
        input.checked = tokenScopes.has(input.value);
        input.dispatchEvent(new Event('change'));
    });
    targetSelections.forEach((targets, scope) => {
        const entry = scopeGrid.querySelector(`input[value="${CSS.escape(scope)}"]`)?.closest('.profile-api-token-scope-entry');
        const summary = entry?.querySelector('.profile-api-token-target-summary') as HTMLElement | null;
        if (summary) {
            summary.dataset.apiTokenTargetCount = String(targets.length);
            summary.textContent = targets.length ? t('profile.apiTokenSelectedTargets', {count: targets.length}) : t('profile.apiTokenAllTargets');
            summary.title = targets.join(', ');
        }
    });
    const error = el('p', {class: 'password-recovery-error', role: 'alert'}) as HTMLParagraphElement;
    const body = el('div', {class: 'profile-api-token-create-form'},
        el('label', {}, el('span', {'data-i18n': 'profile.apiTokenName'}, t('profile.apiTokenName')), nameInput),
        el('fieldset', {class: 'profile-api-token-scopes'},
            el('legend', {'data-i18n': 'profile.apiTokenScopes'}, t('profile.apiTokenScopes')),
            el('p', {
                class: 'profile-security-hint', 'data-i18n': 'profile.apiTokenScopesHint'
            }, t('profile.apiTokenScopesHint')),
            scopeGrid
        ),
        error
    ) as HTMLDivElement;
    void RenopDialog.show({
        id: 'profile-api-token-edit-dialog',
        glass: false,
        className: 'profile-api-token-create-modal',
        maxWidth: '720px',
        icon: 'fileKey',
        title: el('span', {'data-i18n': 'profile.apiTokenEditTitle'}, t('profile.apiTokenEditTitle')),
        subtitle: el('span', {'data-i18n': 'profile.apiTokenEditDesc'}, t('profile.apiTokenEditDesc')),
        body,
        form: {
            id: 'profile-api-token-edit-form',
            onSubmit: async (event: Event, dialog: RenopDialog) => {
                event.preventDefault();
                morphInlineError(body, error, '');
                const checkedBoxes = Array.from(scopeGrid.querySelectorAll('input:checked')) as HTMLInputElement[];
                const scopes = checkedBoxes.map(input => input.value);
                if (!nameInput.value.trim()) {
                    morphInlineError(body, error, 'profile.apiTokenNameRequired');
                    nameInput.focus();
                    return;
                }
                if (scopes.length === 0) {
                    morphInlineError(body, error, 'profile.apiTokenScopeRequired');
                    return;
                }
                const targets: Record<string, string[]> = {};
                let targetCount = 0;
                scopes.forEach(scope => {
                    const values = targetSelections.get(scope) || [];
                    if (values.length > 0) {
                        targets[scope] = values;
                        targetCount += values.length;
                    }
                });
                if (targetCount > catalog.targetLimit) {
                    morphInlineError(body, error, 'profile.apiTokenTargetLimitReached', {
                        limit: catalog.targetLimit,
                    });
                    return;
                }
                const submit = dialog.querySelector('#profile-api-token-edit-submit') as HTMLButtonElement | null;
                await runButtonAction(submit, async () => {
                    const {response} = await putProto(`/api/auth/profile/api-tokens/${encodeURIComponent(token.id)}`,
                        APITokenRequest, {
                            name: nameInput.value.trim(),
                            scopes,
                            targets: encodeAPITokenTargets(targets)
                        }, APITokenResult);
                    if (!response.ok) {
                        const code = response.headers.get('X-Renop-Error-Code');
                        morphInlineError(body, error, code === 'API_TOKEN_NAME_CONFLICT'
                            ? 'profile.apiTokenNameConflict'
                            : 'profile.apiTokenEditFailed');
                        return;
                    }
                    dialog.close(true);
                    showAlert(t('profile.apiTokenEdited'), 'success');
                    try {
                        await onUpdated();
                    } catch (reloadErr) {
                        const reloadError = reloadErr as Error;
                        console.error('Failed to refresh API tokens after edit', reloadError);
                    }
                });
            }
        },
        footer: [
            {
                id: 'profile-api-token-edit-cancel', text: t('common.cancel'), className: 'action-btn',
                onClick: (_event, dialog) => dialog.close(false)
            },
            {
                id: 'profile-api-token-edit-submit', text: t('common.save'),
                className: 'action-btn primary-btn', type: 'submit'
            }
        ]
    });
    requestAnimationFrame(() => nameInput.focus());
}

function renderAPITokenList(
    list: HTMLElement,
    tokens: DecodedAPIToken[],
    reload: () => Promise<void>,
    getCatalog: () => APITokenCatalog
): void {
    list.replaceChildren();
    if (tokens.length === 0) {
        list.appendChild(el('div', {class: 'profile-api-token-empty'}, t('profile.apiTokensNone')));
        return;
    }
    const now = Date.now();
    tokens.forEach(token => {
        const expired = Number(token.expires_at) > 0 && Number(token.expires_at) <= now;
        const disabled = token.disabled === true;
        const scopeList = el('div', {class: 'profile-api-token-badges'},
            ...(Array.isArray(token.scopes) ? token.scopes : []).map(scope =>
                el('span', {
                    class: 'profile-api-token-scope-badge', title: scope, 'data-api-token-scope': scope
                }, scopeLabel(scope)))
        );
        const targetPolicy = token.targets && typeof token.targets === 'object'
            ? Object.entries(token.targets).filter(([, targets]) => Array.isArray(targets) && targets.length > 0)
            : [];
        const targetList = targetPolicy.length > 0
            ? el('div', {class: 'profile-api-token-target-policy'}, ...targetPolicy.map(([scope, targets]) =>
                el('div', {class: 'profile-api-token-target-policy-row'},
                    el('strong', {'data-api-token-scope': scope}, scopeLabel(scope)),
                    el('code', {}, targets.join(', ')))))
            : null;
        const revoke = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
        }, t('profile.apiTokenRevoke')) as HTMLButtonElement;
        revoke.addEventListener('click', () => {
            void runButtonAction(revoke, async () => {
                if (!(await showConfirm(t('profile.apiTokenRevokeConfirm', {name: token.name})))) return;
                const response = await apiRequest(`/api/auth/profile/api-tokens/${encodeURIComponent(token.id)}`, {
                    method: 'DELETE'
                });
                if (!response.ok) {
                    showAlert(t('profile.apiTokenRevokeFailed'), 'error');
                    return;
                }
                showAlert(t('profile.apiTokenRevoked'), 'success');
                await reload();
            });
        });
        const editButton = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', disabled: expired,
        }, t('profile.apiTokenEdit')) as HTMLButtonElement;
        const ipPolicyButton = el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm',
            disabled: expired
        }, t('profile.ipPolicyTitle')) as HTMLButtonElement;
        ipPolicyButton.addEventListener('click', () => openAPITokenIPPolicy(token));
        editButton.addEventListener('click', () => {
            const catalog = typeof getCatalog === 'function' ? getCatalog() : (activeAPITokenManager?.catalog || {
                scopes: [],
                targetKinds: {},
                targetLimit: 128
            });
            openEditAPITokenDialog(token, catalog, reload);
        });
        const rotateButton = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', disabled: expired,
        }, t('profile.apiTokenRotate')) as HTMLButtonElement;
        rotateButton.addEventListener('click', () => {
            void runButtonAction(rotateButton, async () => {
                if (!(await showConfirm(t('profile.apiTokenRotateConfirm', {name: token.name})))) return;
                const {
                    response,
                    data: result
                } = await postProto(`/api/auth/profile/api-tokens/${encodeURIComponent(token.id)}/rotate`,
                    null, null, APITokenResult);
                if (!response.ok || !result) {
                    showAlert(t('profile.apiTokenRotateFailed'), 'error');
                    return;
                }
                if (result.secret && result.token) {
                    showAPITokenSecret(result.secret, decodeAPIToken(result.token));
                }
                showAlert(t('profile.apiTokenRotated'), 'success');
                await reload();
            });
        });
        const stateButton = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', disabled: expired,
        }, t(disabled ? 'profile.apiTokenEnable' : 'profile.apiTokenDisable')) as HTMLButtonElement;
        stateButton.addEventListener('click', () => {
            void runButtonAction(stateButton, async () => {
                const nextDisabled = !disabled;
                if (nextDisabled && !(await showConfirm(
                    t('profile.apiTokenDisableConfirm', {name: token.name})))) return;
                const {response} = await putProto(`/api/auth/profile/api-tokens/${encodeURIComponent(token.id)}/state`,
                    APITokenState, {disabled: nextDisabled}, APITokenState);
                if (!response.ok) {
                    showAlert(t('profile.apiTokenStateFailed'), 'error');
                    return;
                }
                showAlert(t(nextDisabled ? 'profile.apiTokenDisabledSuccess' : 'profile.apiTokenEnabledSuccess'),
                    'success');
                await reload();
            });
        });
        const expiryText = token.expires_at
            ? t(expired ? 'profile.apiTokenExpiredAt' : 'profile.apiTokenExpiresAt', {
                date: formatTimestamp(token.expires_at, {fallback: t('common.unknown')})
            })
            : t('profile.apiTokenNeverExpires');
        const stateBadge = disabled
            ? el('span', {class: 'profile-api-token-state is-disabled'}, t('profile.apiTokenDisabled'))
            : null;
        list.appendChild(el('article', {
                class: `profile-api-token-card${expired ? ' is-expired' : ''}${disabled ? ' is-disabled' : ''}`
            },
            el('div', {class: 'profile-api-token-card-head'},
                el('div', {},
                    el('div', {class: 'profile-api-token-title'},
                        el('strong', {}, token.name || t('common.unknown')), stateBadge),
                    el('p', {class: 'profile-security-hint'},
                        t('profile.apiTokenCreatedAt', {
                            date: formatTimestamp(token.created_at, {fallback: t('common.unknown')})
                        }))
                ),
                el('div', {class: 'profile-api-token-card-actions'}, editButton, ipPolicyButton, rotateButton, stateButton, revoke)
            ),
            scopeList,
            ...(targetList ? [targetList] : []),
            el('p', {class: `profile-api-token-expiry${expired ? ' is-expired' : ''}`}, expiryText)
        ));
    });
}

/**
 * Mount the API-token manager inline inside the Account Settings Tokens panel.
 */
export function mountInlineAPITokenManager(host: HTMLElement | null = document.getElementById('profile-api-token-inline-host')): void {
    if (!host) return;
    const count = el('span', {
        class: 'profile-api-token-manager-count', 'data-i18n': 'profile.apiTokensLoading'
    }, t('profile.apiTokensLoading')) as HTMLElement;
    const create = el('button', {
        type: 'button', class: 'pill-btn pill-btn--primary pill-btn--sm', disabled: true,
        id: 'btn-create-api-token',
        'data-i18n': 'profile.createApiToken'
    }, t('profile.createApiToken')) as HTMLButtonElement;
    const list = el('div', {class: 'profile-api-token-list'},
        el('div', {class: 'sessions-loading'}, t('profile.apiTokensLoading'))
    ) as HTMLElement;
    const body = el('div', {class: 'profile-api-token-manager'},
        el('div', {class: 'profile-api-token-manager-toolbar'}, count, create),
        list
    ) as HTMLElement;
    host.replaceChildren(body);

    let scopeCatalog: APITokenCatalog = {scopes: [], targetKinds: {}, targetLimit: 128};
    let tokenLimit = 50;
    let scopesLoaded = false;
    const managerState: APITokenManagerState = {
        count,
        create,
        list,
        tokens: [],
        limit: tokenLimit,
        reload: null,
        loaded: false,
        loadFailed: false,
        catalog: scopeCatalog
    };
    /**
     * Synchronize create-button availability after either bounded request completes.
     */
    const updateCreateAvailability = () => {
        create.disabled = managerState.loadFailed || !managerState.loaded || !scopesLoaded ||
            managerState.tokens.length >= managerState.limit || scopeCatalog.scopes.length === 0;
    };
    /**
     * Reload non-secret token metadata and update the inline manager.
     */
    const reload = async (): Promise<void> => {
        const result = await fetchAPITokens();
        cachedTokenCount = result.tokens.length;
        cachedTokenLimit = result.limit;
        tokenLimit = result.limit;
        managerState.tokens = result.tokens;
        managerState.limit = result.limit;
        managerState.loaded = true;
        managerState.loadFailed = false;
        count.removeAttribute('data-i18n');
        count.textContent = t('profile.apiTokensCount', {count: result.tokens.length, limit: result.limit});
        updateCreateAvailability();
        renderAPITokenList(list, result.tokens, reload, () => scopeCatalog);
        renderAPITokenSummary(cachedTokenCount, cachedTokenLimit);
    };
    managerState.reload = reload;
    activeAPITokenManager = managerState;
    create.addEventListener('click', () => openCreateAPITokenDialog(scopeCatalog, reload));

    void fetchAllowedScopes().then(catalog => {
        if (activeAPITokenManager !== managerState || !host.isConnected) return;
        scopeCatalog = catalog;
        managerState.catalog = catalog;
        scopesLoaded = true;
        updateCreateAvailability();
    }).catch(err => {
        if (activeAPITokenManager !== managerState || !host.isConnected) return;
        const error = err as Error;
        console.error('Failed to load API token scopes', error);
        scopesLoaded = false;
        updateCreateAvailability();
    });
    void reload().catch(err => {
        if (activeAPITokenManager !== managerState || !host.isConnected) return;
        const error = err as Error;
        console.error('Failed to load API tokens', error);
        managerState.loadFailed = true;
        list.replaceChildren(el('div', {class: 'profile-api-token-empty'}, t('profile.apiTokensLoadFailed')));
        updateCreateAvailability();
    });
}

window.addEventListener('languageChanged', () => {
    if (cachedTokenCount !== null) renderAPITokenSummary(cachedTokenCount, cachedTokenLimit);
    (document.querySelectorAll('[data-api-token-target-count]') as NodeListOf<HTMLElement>).forEach(node => {
        const count = Number(node.dataset.apiTokenTargetCount);
        node.textContent = count ? t('profile.apiTokenSelectedTargets', {count}) : t('profile.apiTokenAllTargets');
    });
    (document.querySelectorAll('[data-api-token-scope]') as NodeListOf<HTMLElement>).forEach(node => {
        node.textContent = scopeLabel(node.dataset.apiTokenScope || '');
    });
    (document.querySelectorAll('[data-api-token-error-key]') as NodeListOf<HTMLElement>).forEach(node => {
        let params: Record<string, string | number> = {};
        try {
            params = JSON.parse(node.dataset.apiTokenErrorParams || '{}');
        } catch {
            params = {};
        }
        node.textContent = t(node.dataset.apiTokenErrorKey || '', params);
    });
    const labels: Record<string, string> = {
        'profile-api-token-copy': 'profile.apiTokenCopy',
        'profile-api-token-secret-close': 'common.close',
        'profile-api-token-create-cancel': 'common.cancel',
        'profile-api-token-create-submit': 'common.create',
        'profile-api-token-manager-close': 'common.close',
    };
    Object.entries(labels).forEach(([id, key]) => {
        const node = document.getElementById(id);
        if (node) node.textContent = t(key);
    });
    if (activeAPITokenManager?.list?.isConnected && activeAPITokenManager.loaded) {
        const manager = activeAPITokenManager;
        manager.count.textContent = t('profile.apiTokensCount', {
            count: manager.tokens.length, limit: manager.limit
        });
        if (manager.reload) {
            renderAPITokenList(manager.list, manager.tokens, manager.reload, () => manager.catalog || {
                scopes: [],
                targetKinds: {},
                targetLimit: 128
            });
        }
    }
    if (activeAPITokenCreate?.expiration?.isConnected) {
        const value = activeAPITokenCreate.getValue();
        (activeAPITokenCreate.expiration as unknown as CustomSelectController).setOptions(expirationOptions(), value);
    }
});
