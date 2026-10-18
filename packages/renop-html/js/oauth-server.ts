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
import {createActionButton} from './components/button.js';
import {createIcon, createUserIdentity, RenopDialog} from './components.js';
import {fetchProto, postProto, putProto, sendProto} from './api.js';
import {t} from './i18n.js';
import {cachedIsManager} from './auth.js';
import {showAlert, showConfirm} from './alert.js';
import {caughtErrorMessage, LocalizedResponseError, responseErrorMessage} from './response-errors.js';
import {exitProtectedRouteOnDenial} from './protected-route.js';
import {writeClipboardText} from './clipboard.js';
import {formatTimestamp} from './time.js';
import {
    applicationMetadata,
    oauthRouteFromPath,
    pendingOAuthAuthorization,
    rememberOAuthAuthorization
} from './oauth-server-model.js';

type OAuthServerModule = typeof import('@renop/proto/oauth-server');

export interface OAuthClientMetadata {
    name?: string;
    description?: string;
    website_url?: string;
    privacy_url?: string;
    redirect_uris?: string[];
    public_client?: boolean;
    scopes?: string[];
    [key: string]: unknown;
}

export interface OAuthApplication {
    id?: string;
    owner_id?: string;
    owner_username?: string;
    owner_nickname?: string;
    revision?: number | string;
    disabled?: boolean;
    created_at?: number | string;
    pending?: OAuthClientMetadata;
    approved?: OAuthClientMetadata;
    [key: string]: unknown;
}

export interface OAuthApplicationResult {
    application?: OAuthApplication;
    client_secret?: string;
    [key: string]: unknown;
}

export interface OAuthAuthorizationDetails {
    intent?: string;
    application?: OAuthClientMetadata;
    client_id?: string;
    client_name?: string;
    scopes?: string[];
    redirect_uri?: string;
    state?: string;
    [key: string]: unknown;
}

export interface OAuthGrant {
    id?: string;
    application_name?: string;
    client_id?: string;
    scopes?: string[];
    created_at?: number | string;
    last_used_at?: number | string;
    [key: string]: unknown;
}

let generation = 0;
let account = '';
let accountManager = false;
let lastActive = false;
let activeContainer: HTMLElement | null = null;
let schemaPromise: Promise<OAuthServerModule> | null = null;

function authorizationStorage(): Storage | null {
    try {
        return window.sessionStorage;
    } catch {
        return null;
    }
}

rememberOAuthAuthorization(window.location, authorizationStorage());

async function schema(): Promise<OAuthServerModule> {
    schemaPromise ||= import('@renop/proto/oauth-server').catch(error => {
        schemaPromise = null;
        throw error;
    });
    return schemaPromise;
}

async function checked<T>(result: { response: Response; data: T | null }): Promise<T> {
    if (!result.response.ok || result.data === null || result.data === undefined) {
        exitProtectedRouteOnDenial(result.response);
        throw new LocalizedResponseError(await responseErrorMessage(result.response, 'oauthServer.failed'), result.response.status);
    }
    return result.data;
}

function action(label: string, callback: () => Promise<unknown>, props: Record<string, unknown> = {}): HTMLElement {
    return createActionButton(t(label), callback, {errorKey: 'oauthServer.failed', ...props});
}

function safeExternalURL(raw?: string): string | null {
    if (!raw) return null;
    try {
        const parsed = new URL(raw);
        if (parsed.protocol === 'https:' || parsed.protocol === 'http:') return parsed.href;
    } catch {
        return null;
    }
    return null;
}

function field(
    form: HTMLElement,
    labelKey: string,
    name: string,
    value = '',
    multiline = false,
    hintKey = '',
    placeholder = ''
): HTMLInputElement | HTMLTextAreaElement {
    const input = el(multiline ? 'textarea' : 'input', {
        name,
        value,
        placeholder: placeholder || null,
        required: name !== 'description',
        maxlength: name === 'name' ? '144' : name === 'redirectUris' ? '16384' : '2048',
        class: 'cfg-input oauth-editor-input',
        style: multiline ? {minHeight: '4.5rem'} : {}
    }) as HTMLInputElement | HTMLTextAreaElement;
    if (multiline) input.value = value;
    const labelChildren: Node[] = [el('span', {class: 'cfg-label-text'}, t(labelKey))];
    if (hintKey && t(hintKey)) {
        labelChildren.push(el('small', {class: 'cfg-label-hint'}, t(hintKey)));
    }
    const row = el('div', {class: 'cfg-field-row cfg-field-row--stacked'},
        el('div', {class: 'cfg-field-label'}, ...labelChildren),
        el('div', {class: 'cfg-field-control'}, input)
    );
    form.append(row);
    return input;
}

async function showSecretModal(clientId: string, clientSecret: string): Promise<void> {
    const body = el('div', {class: 'traffic-card-result-box'});
    const idRow = el('div', {class: 'traffic-card-code-display'},
        el('div', {}, el('small', {class: 'hint-text'}, t('oauthServer.clientID') || 'Client ID'), el('br'), el('code', {}, clientId)),
        el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm'
        }, t('common.copy') || 'Copy')
    );
    (idRow.lastElementChild as HTMLButtonElement).addEventListener('click', async () => {
        await writeClipboardText(clientId);
        showAlert(t('trafficCards.copied') || 'Copied', 'success');
    });

    const secretRow = el('div', {class: 'traffic-card-code-display'},
        el('div', {}, el('small', {class: 'hint-text'}, t('oauthServer.clientSecret') || 'Client Secret'), el('br'), el('code', {}, clientSecret)),
        el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--primary pill-btn--sm'
        }, t('common.copy') || 'Copy')
    );
    (secretRow.lastElementChild as HTMLButtonElement).addEventListener('click', async () => {
        await writeClipboardText(clientSecret);
        showAlert(t('trafficCards.copied') || 'Copied', 'success');
    });

    body.append(
        el('div', {class: 'oauth-secret-banner'},
            el('div', {class: 'oauth-secret-banner-title'}, createIcon('warning'), el('span', {}, t('common.warning') || 'Important')),
            el('p', {class: 'hint-text', style: {margin: '0'}}, t('oauthServer.secret'))
        ),
        idRow,
        secretRow
    );

    await RenopDialog.show({
        title: t('oauthServer.approved') || 'OAuth Credentials',
        body,
        maxWidth: '650px'
    });
}

function editor(application: OAuthApplication | null | undefined, messages: OAuthServerModule, container: HTMLElement, current: number): void {
    const metadata = application?.pending || application?.approved || {};
    const form = el('form', {
        class: 'oauth-section-card oauth-editor-card'
    }) as HTMLFormElement;

    const header = el('div', {class: 'oauth-section-header'},
        el('h4', {class: 'oauth-section-title'},
            createIcon(application ? 'edit' : 'plus'),
            el('span', {}, application ? t('oauthServer.edit') : t('oauthServer.create'))
        ),
        action('common.cancel', async () => {
            if (current === generation) await loadOAuthPage(true, true);
        }, {class: 'pill-btn pill-btn--soft pill-btn--sm'})
    );
    form.append(header);

    const fieldsContainer = el('div', {class: 'oauth-editor-fields'});
    const fields = {
        name: field(fieldsContainer, 'oauthServer.name', 'name', metadata.name, false, 'oauthServer.nameHint', 'My Application'),
        description: field(fieldsContainer, 'oauthServer.description', 'description', metadata.description, true, 'oauthServer.descriptionHint'),
        websiteUrl: field(fieldsContainer, 'oauthServer.website', 'websiteUrl', metadata.website_url, false, 'oauthServer.websiteHint', 'https://app.example.com'),
        privacyUrl: field(fieldsContainer, 'oauthServer.privacy', 'privacyUrl', metadata.privacy_url || '', false, 'oauthServer.privacyHint', 'https://app.example.com/privacy'),
        redirectUris: field(fieldsContainer, 'oauthServer.redirects', 'redirectUris', (metadata.redirect_uris || []).join('\n'), true, 'oauthServer.redirectsHint', 'https://app.example.com/oauth/callback\nhttp://localhost:3000/callback'),
    };
    (fields.websiteUrl as HTMLInputElement).type = (fields.privacyUrl as HTMLInputElement).type = 'url';

    const publicClient = el('input', {
        type: 'checkbox',
        checked: !!metadata.public_client,
        disabled: !!application
    }) as HTMLInputElement;
    const publicClientRow = el('div', {class: 'cfg-field-row cfg-field-row--toggle'},
        el('div', {class: 'cfg-field-label'},
            el('span', {class: 'cfg-label-text'}, t('oauthServer.publicClient')),
            el('small', {class: 'cfg-label-hint'}, t('oauthServer.publicClientHint'))
        ),
        el('div', {class: 'cfg-field-control'},
            el('label', {class: 'profile-security-switch'},
                publicClient,
                el('span', {'aria-hidden': 'true'})
            )
        )
    );
    fieldsContainer.append(publicClientRow);

    const scopesList = el('div', {class: 'oauth-editor-scopes'});
    const scopes = ['profile', 'email'].map(scope => {
        const input = el('input', {
            type: 'checkbox',
            checked: metadata.scopes?.includes(scope) ?? scope === 'profile'
        }) as HTMLInputElement;
        const card = el('label', {class: 'oauth-editor-scope-option'},
            input,
            el('div', {},
                el('strong', {}, scope),
                el('span', {}, t(`oauthServer.scope.${scope}`))
            )
        );
        scopesList.append(card);
        return {scope, input};
    });

    fieldsContainer.append(
        el('div', {class: 'cfg-field-row cfg-field-row--stacked'},
            el('div', {class: 'cfg-field-label'},
                el('span', {class: 'cfg-label-text'}, t('oauthServer.scopes')),
                el('small', {class: 'cfg-label-hint'}, t('oauthServer.scopesHint'))
            ),
            el('div', {class: 'cfg-field-control'}, scopesList)
        )
    );
    form.append(fieldsContainer);

    const secretOutput = el('div', {role: 'status'});
    const submit = async () => {
        if (!form.reportValidity()) return false;
        const values = Object.fromEntries(Object.entries(fields).map(([name, input]) => [name, input.value]));
        const payload = {
            metadata: applicationMetadata({
                ...values,
                publicClient: publicClient.checked,
                scopes: scopes.filter(item => item.input.checked).map(item => item.scope)
            }),
            revision: application?.revision || 0
        };

        const result = await checked(await (application
            ? putProto(`/api/oauth/applications/${encodeURIComponent(application.id || '')}`, messages.OAuthApplicationRequest, payload, messages.OAuthApplicationResult)
            : postProto('/api/oauth/applications', messages.OAuthApplicationRequest, payload, messages.OAuthApplicationResult)
        )) as OAuthApplicationResult;

        if (current !== generation) return false;
        application = result.application;
        publicClient.disabled = true;

        if (result.client_secret) {
            await showSecretModal(result.application?.id || '', result.client_secret);
        } else {
            showAlert(t('oauthServer.pending'), 'info');
        }
        await loadOAuthPage(true, true);
    };

    const button = action('oauthServer.submit', submit, {
        class: 'pill-btn pill-btn--primary'
    });
    const footerActions = el('div', {class: 'oauth-editor-actions'},
        action('common.cancel', async () => {
            if (current === generation) await loadOAuthPage(true, true);
        }, {class: 'pill-btn pill-btn--soft'}),
        button
    );
    form.addEventListener('submit', event => {
        event.preventDefault();
        button.click();
    });
    form.append(footerActions, secretOutput);
    container.replaceChildren(form);
    fields.name.focus();
}

export function isOAuthAppAwaitingApproval(app: OAuthApplication): boolean {
    return Boolean(app.pending) && !(Boolean(app.disabled) && !app.approved);
}

function buildApplicantNode(app: OAuthApplication): HTMLElement | null {
    const username = String(app.owner_username || '').trim();
    const nickname = String(app.owner_nickname || '').trim();
    const fallback = String(app.owner_id || '').trim();
    if (!username && !nickname && !fallback) return null;

    let valueNode: HTMLElement;
    if (username && typeof createUserIdentity === 'function') {
        valueNode = createUserIdentity(username, {avatar: true});
    } else if (nickname && username) {
        valueNode = el('span', {class: 'oauth-applicant-text'}, `${nickname} (@${username})`);
    } else {
        valueNode = el('span', {class: 'oauth-applicant-text'}, nickname || username || fallback);
    }

    return el('div', {class: 'oauth-meta-row oauth-applicant-row'},
        createIcon('user'),
        el('span', {class: 'oauth-meta-label'}, `${t('oauthServer.applicant')}:`),
        valueNode
    );
}

async function management(container: HTMLElement, messages: OAuthServerModule, current: number): Promise<void> {
    const requests = [
        fetchProto('/api/oauth/applications', messages.OAuthApplicationList),
        fetchProto('/api/oauth/grants', messages.OAuthGrantList),
        fetchProto('/api/oauth/status', messages.OAuthServerSettings)
    ];
    if (cachedIsManager) {
        requests.push(fetchProto('/api/oauth/applications?review=1', messages.OAuthApplicationList));
    }
    const data = await Promise.all(requests.map(async req => checked(await (req as Promise<{ response: Response; data: unknown }>))));
    if (current !== generation) return;
    container.replaceChildren();
    container.classList?.add('oauth-server-content');

    const [applications, grants, availability, reviews] = data as [
        { applications?: OAuthApplication[] },
        { grants?: OAuthGrant[] },
        { enabled?: boolean },
        { applications?: OAuthApplication[] }?
    ];

    const createBtn = action('oauthServer.create', async () => {
        editor(null, messages, container, current);
    }, {
        disabled: !availability?.enabled,
        class: 'pill-btn pill-btn--primary'
    });

    const heroCard = el('div', {class: 'oauth-hero-card'},
        el('div', {class: 'oauth-hero-info'},
            el('div', {class: 'oauth-hero-icon'}, createIcon('identity')),
            el('div', {class: 'oauth-hero-text'},
                el('h3', {}, t('oauthServer.title')),
                el('p', {}, t('oauthServer.subtitle') || 'Register and manage OAuth 2.0 applications and authorizations.')
            )
        ),
        createBtn
    );

    container.append(heroCard);

    if (!availability?.enabled) {
        container.append(el('div', {class: 'oauth-disabled-banner', role: 'status'},
            createIcon('warning'),
            el('span', {}, t('oauthServer.disabled'))
        ));
    }

    type CardMode = 'mine' | 'review' | 'all';

    const renderAppCard = (app: OAuthApplication, mode: CardMode): HTMLElement => {
        const metadata = (mode === 'review' ? app.pending : (app.pending || app.approved)) || {};
        const isApproved = Boolean(app.approved);
        const isPending = Boolean(app.pending);
        const isDisabled = Boolean(app.disabled);
        const awaitingApproval = isOAuthAppAwaitingApproval(app);

        const card = el('article', {class: 'oauth-app-card'});

        const badges: HTMLElement[] = [];
        if (isDisabled) {
            badges.push(el('span', {class: 'cfg-badge cfg-badge--error'}, t('oauthServer.disabled') || 'Disabled'));
        } else if (isPending && isApproved) {
            badges.push(el('span', {class: 'cfg-badge cfg-badge--success'}, t('oauthServer.approved') || 'Approved'));
            badges.push(el('span', {class: 'cfg-badge cfg-badge--warning'}, t('oauthServer.pendingUpdate') || 'Pending update'));
        } else if (isPending) {
            badges.push(el('span', {class: 'cfg-badge cfg-badge--warning'}, t('oauthServer.pending') || 'Pending Review'));
        } else {
            badges.push(el('span', {class: 'cfg-badge cfg-badge--success'}, t('oauthServer.approved') || 'Approved'));
        }

        badges.push(el('span', {class: 'oauth-type-chip'},
            metadata.public_client ? t('oauthServer.publicClient') : t('oauthServer.confidentialClient')
        ));

        const header = el('div', {class: 'oauth-app-header'},
            el('div', {class: 'oauth-app-title-wrap'},
                el('h4', {class: 'oauth-app-name'}, metadata.name || 'Application'),
                metadata.description ? el('p', {class: 'oauth-app-desc'}, metadata.description) : null
            ),
            el('div', {class: 'oauth-app-badges'}, ...badges)
        );

        const copyIdBtn = el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm'
        }, createIcon('copy'), el('span', {}, t('common.copy') || 'Copy')) as HTMLButtonElement;
        copyIdBtn.addEventListener('click', async () => {
            await writeClipboardText(app.id || '');
            showAlert(t('trafficCards.copied') || 'Copied ID', 'success');
        });
        const clientIdBar = el('div', {class: 'oauth-client-id-bar'},
            el('span', {class: 'oauth-client-id-label'}, `${t('oauthServer.clientID') || 'Client ID'}:`),
            el('code', {}, app.id || ''),
            copyIdBtn
        );

        const metaRows: HTMLElement[] = [];
        if (mode === 'review' || mode === 'all') {
            const applicantRow = buildApplicantNode(app);
            if (applicantRow) metaRows.push(applicantRow);
        }

        const websiteHref = safeExternalURL(metadata.website_url);
        const privacyHref = safeExternalURL(metadata.privacy_url);
        if (websiteHref || privacyHref) {
            const links = el('div', {class: 'oauth-meta-row oauth-meta-links'}, createIcon('fileWeb'));
            if (websiteHref) {
                links.append(el('a', {href: websiteHref, target: '_blank', rel: 'noopener noreferrer nofollow'}, websiteHref));
            }
            if (privacyHref) {
                if (websiteHref) links.append(el('span', {}, '·'));
                links.append(el('a', {href: privacyHref, target: '_blank', rel: 'noopener noreferrer nofollow'}, t('oauthServer.privacy')));
            }
            metaRows.push(links);
        }

        const redirects = Array.isArray(metadata.redirect_uris) ? metadata.redirect_uris.filter(Boolean) : [];
        if (redirects.length > 0) {
            metaRows.push(el('div', {class: 'oauth-meta-row'},
                createIcon('externalLink'),
                el('code', {class: 'oauth-redirect-code'}, redirects.join(', '))
            ));
        }

        if (app.created_at) {
            metaRows.push(el('div', {class: 'oauth-meta-row'},
                createIcon('clock'),
                el('span', {}, `${t('oauthServer.createdAt')}: ${formatTimestamp(Number(app.created_at))}`)
            ));
        }

        const metaBlock = metaRows.length > 0 ? el('div', {class: 'oauth-app-meta'}, ...metaRows) : null;

        const scopesList = el('div', {class: 'oauth-scopes-tags'},
            ...(metadata.scopes || []).map((scope: string) => el('span', {class: 'oauth-scope-chip'}, t(`oauthServer.scope.${scope}`)))
        );

        const actionsBar = el('div', {class: 'oauth-app-actions'});

        const addActionBtn = (
            labelKey: string,
            act: 'approve' | 'reject' | 'disable' | 'enable' | 'delete' | 'rotate',
            className: string
        ) => {
            const btn = el('button', {type: 'button', class: className}, t(labelKey)) as HTMLButtonElement;
            btn.addEventListener('click', async () => {
                if (act === 'delete' && !await showConfirm(`${t('oauthServer.delete')}?`, {danger: true})) return;
                btn.disabled = true;
                try {
                    const result = await checked(await postProto(
                        `/api/oauth/applications/${encodeURIComponent(app.id || '')}/actions`,
                        messages.OAuthApplicationAction,
                        {revision: app.revision, action: act},
                        messages.OAuthApplicationResult
                    )) as OAuthApplicationResult;
                    if (current !== generation) return;
                    if (result.client_secret) {
                        await showSecretModal(app.id || '', result.client_secret);
                        app.revision = result.application?.revision;
                    } else {
                        showAlert(t('settings.savedSuccess') || 'Updated', 'success');
                    }
                    await loadOAuthPage(true, true);
                } catch (err: unknown) {
                    showAlert(caughtErrorMessage(err, 'oauthServer.failed'), 'error');
                } finally {
                    btn.disabled = false;
                }
            });
            actionsBar.append(btn);
        };

        if (mode === 'review') {
            addActionBtn('oauthServer.approve', 'approve', 'pill-btn pill-btn--primary pill-btn--sm');
            addActionBtn('oauthServer.reject', 'reject', 'pill-btn pill-btn--soft pill-btn--sm');
        } else if (mode === 'all') {
            if (awaitingApproval) {
                addActionBtn('oauthServer.approve', 'approve', 'pill-btn pill-btn--primary pill-btn--sm');
                addActionBtn('oauthServer.reject', 'reject', 'pill-btn pill-btn--soft pill-btn--sm');
            }
            if (isApproved) {
                if (isDisabled) addActionBtn('oauthServer.enable', 'enable', 'pill-btn pill-btn--soft pill-btn--sm');
                else addActionBtn('oauthServer.disable', 'disable', 'pill-btn pill-btn--soft pill-btn--sm');
            }
            addActionBtn('oauthServer.delete', 'delete', 'pill-btn pill-btn--ghost-danger pill-btn--sm');
        } else {
            const editBtn = el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm'
            }, t('oauthServer.edit'));
            editBtn.addEventListener('click', () => {
                editor(app, messages, container, current);
            });
            actionsBar.append(editBtn);

            if (isApproved) {
                if (isDisabled) addActionBtn('oauthServer.enable', 'enable', 'pill-btn pill-btn--soft pill-btn--sm');
                else addActionBtn('oauthServer.disable', 'disable', 'pill-btn pill-btn--soft pill-btn--sm');
            }
            if (!metadata.public_client) {
                addActionBtn('oauthServer.rotate', 'rotate', 'pill-btn pill-btn--soft pill-btn--sm');
            }
            addActionBtn('oauthServer.delete', 'delete', 'pill-btn pill-btn--ghost-danger pill-btn--sm');
        }

        card.append(header, clientIdBar);
        if (metaBlock) card.append(metaBlock);
        card.append(scopesList, actionsBar);
        return card;
    };

    const myApps = applications?.applications || [];
    const myAppsSection = el('section', {class: 'oauth-section-card'},
        el('div', {class: 'oauth-section-header'},
            el('h4', {class: 'oauth-section-title'}, createIcon('folder'), el('span', {}, t('oauthServer.myApps'))),
            el('span', {class: 'cfg-badge'}, String(myApps.length))
        )
    );
    if (myApps.length === 0) {
        myAppsSection.append(el('p', {class: 'hint-text'}, t('oauthServer.empty')));
    } else {
        myAppsSection.append(el('div', {class: 'oauth-grid'}, ...myApps.map(app => renderAppCard(app, 'mine'))));
    }
    container.append(myAppsSection);

    if (cachedIsManager && reviews) {
        const allApplications = reviews.applications || [];
        const pendingApplications = allApplications.filter(isOAuthAppAwaitingApproval);

        const reviewSection = el('section', {class: 'oauth-section-card'},
            el('div', {class: 'oauth-section-header'},
                el('h4', {class: 'oauth-section-title'}, createIcon('eye'), el('span', {}, t('oauthServer.pending'))),
                el('span', {
                    class: pendingApplications.length > 0 ? 'cfg-badge cfg-badge--warning' : 'cfg-badge'
                }, String(pendingApplications.length))
            )
        );
        if (pendingApplications.length === 0) {
            reviewSection.append(el('p', {class: 'hint-text'}, t('oauthServer.noPending')));
        } else {
            reviewSection.append(el('div', {class: 'oauth-grid'},
                ...pendingApplications.map(app => renderAppCard(app, 'review'))
            ));
        }
        container.append(reviewSection);

        const allSection = el('section', {class: 'oauth-section-card'},
            el('div', {class: 'oauth-section-header'},
                el('h4', {class: 'oauth-section-title'}, createIcon('shield'), el('span', {}, t('oauthServer.allApps'))),
                el('span', {class: 'cfg-badge'}, String(allApplications.length))
            )
        );
        if (allApplications.length === 0) {
            allSection.append(el('p', {class: 'hint-text'}, t('oauthServer.noAllApps')));
        } else {
            allSection.append(el('div', {class: 'oauth-grid'},
                ...allApplications.map(app => renderAppCard(app, 'all'))
            ));
        }
        container.append(allSection);
    }

    const grantList = grants?.grants || [];
    const grantsSection = el('section', {class: 'oauth-section-card'},
        el('div', {class: 'oauth-section-header'},
            el('h4', {class: 'oauth-section-title'}, createIcon('check'), el('span', {}, t('oauthServer.grants'))),
            el('span', {class: 'cfg-badge'}, String(grantList.length))
        )
    );
    if (grantList.length === 0) {
        grantsSection.append(el('p', {class: 'hint-text'}, t('oauthServer.noGrants')));
    } else {
        const grantsGrid = el('div', {class: 'oauth-grid'});
        for (const grant of grantList) {
            const revokeBtn = el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--ghost-danger pill-btn--sm'
            }, t('oauthServer.revoke')) as HTMLButtonElement;
            revokeBtn.addEventListener('click', async () => {
                if (!await showConfirm(`${t('oauthServer.revoke')}?`, {danger: true})) return;
                revokeBtn.disabled = true;
                try {
                    await checked(await sendProto(`/api/oauth/grants/${encodeURIComponent(grant.id || '')}`, 'DELETE'));
                    showAlert(t('settings.savedSuccess') || 'Revoked', 'success');
                    if (current === generation) await loadOAuthPage(true, true);
                } catch (err: unknown) {
                    showAlert(caughtErrorMessage(err, 'oauthServer.failed'), 'error');
                } finally {
                    revokeBtn.disabled = false;
                }
            });

            const grantCard = el('article', {class: 'oauth-app-card'},
                el('div', {class: 'oauth-app-header'},
                    el('div', {},
                        el('h4', {class: 'oauth-app-name'}, grant.application_name || 'Application'),
                        grant.created_at ? el('p', {
                            class: 'hint-text',
                            style: {margin: '0.25rem 0 0'}
                        }, formatTimestamp(Number(grant.created_at))) : null
                    )
                ),
                el('div', {class: 'oauth-scopes-tags'},
                    ...(grant.scopes || []).map((scope: string) => el('span', {class: 'oauth-scope-chip'}, t(`oauthServer.scope.${scope}`)))
                ),
                el('div', {class: 'oauth-app-actions'}, revokeBtn)
            );

            grantsGrid.append(grantCard);
        }
        grantsSection.append(grantsGrid);
    }

    container.append(grantsSection);
}

async function consent(container: HTMLElement, messages: OAuthServerModule, current: number): Promise<void> {
    const query = pendingOAuthAuthorization(window.location, authorizationStorage());
    if (!query) throw new Error(t('oauthServer.failed'));
    const details = await checked(await fetchProto('/api/oauth/authorization' + query, messages.OAuthAuthorizationDetails)) as OAuthAuthorizationDetails;
    if (current !== generation) return;

    const application = details.application || {};

    let answered = false;
    const answer = (approved: boolean) => async () => {
        if (answered || current !== generation) return false;
        answered = true;
        try {
            const result = await checked(await postProto<{ intent?: string; approved: boolean }, { location?: string }>('/api/oauth/consent', messages.OAuthConsentRequest, {
                intent: details.intent,
                approved
            }, messages.OAuthRedirect));
            if (current !== generation) return false;
            const destination = new URL(result.location || '');
            const expected = new URL(details.redirect_uri || '');
            if (destination.origin !== expected.origin || destination.pathname !== expected.pathname) throw new Error(t('oauthServer.failed'));
            try {
                authorizationStorage()?.removeItem('renop.oauth.authorization');
            } catch {
            }
            window.location.assign(destination.href);
        } catch (error) {
            answered = false;
            throw error;
        }
    };

    const allowBtn = action('oauthServer.allow', answer(true), {class: 'pill-btn pill-btn--primary'});
    const denyBtn = action('oauthServer.deny', answer(false), {class: 'pill-btn pill-btn--soft'});

    const consentWrapper = el('div', {class: 'oauth-consent-wrapper'},
        el('div', {class: 'oauth-consent-icon'}, createIcon('identity')),
        el('h2', {class: 'oauth-consent-title'}, application.name || 'Application'),
        el('p', {class: 'oauth-consent-subtitle'}, t('oauthServer.consent')),
        el('div', {class: 'oauth-consent-permissions'},
            el('strong', {style: {fontSize: '0.85rem'}}, t('oauthServer.scopes') || 'Requested access:'),
            ...(details.scopes || []).map((scope: string) =>
                el('div', {class: 'oauth-consent-perm-item'},
                    el('span', {class: 'oauth-consent-perm-icon'}, createIcon('check')),
                    el('span', {}, t(`oauthServer.scope.${scope}`))
                )
            )
        ),
        el('div', {class: 'oauth-consent-redirect'},
            el('span', {}, (t('oauthServer.redirects') || 'Return URL') + ': '),
            el('code', {}, details.redirect_uri || '')
        ),
        el('div', {class: 'oauth-consent-actions'},
            denyBtn,
            allowBtn
        )
    );

    container.replaceChildren(consentWrapper);
}

export async function loadOAuthPage(
    active = true,
    refresh = false,
    target: HTMLElement | null = null,
): Promise<void> {
    const container = target || activeContainer || document.getElementById('oauth-server-content');
    if (target) activeContainer = target;
    if (active && lastActive && !refresh && container?.querySelector('form')) return;
    lastActive = active;
    const current = ++generation;
    if (!active || !container) return;
    container.replaceChildren(el('p', {role: 'status', class: 'hint-text'}, t('common.loading')));
    try {
        const messages = await schema();
        if (current !== generation) return;
        if (window.location.pathname === '/oauth/consent') await consent(container, messages, current);
        else await management(container, messages, current);
    } catch (error: unknown) {
        if (current !== generation) return;
        container.replaceChildren(
            el('p', {role: 'alert', class: 'error-text'}, caughtErrorMessage(error, 'oauthServer.failed')),
            createActionButton(t('offline.retryBtn') || 'Retry', () => loadOAuthPage(true, true, container), {errorKey: 'oauthServer.failed'})
        );
    }
}

window.addEventListener('authChanged', (event: Event) => {
    const detail = (event as CustomEvent<{ isLoggedIn?: boolean; username?: string; isManager?: boolean }>).detail;
    const identity = detail?.isLoggedIn ? (detail.username || '') : '';
    const manager = !!detail?.isManager;
    if (identity && identity === account && manager === accountManager) return;
    account = identity;
    accountManager = manager;
    generation++;
    document.getElementById('oauth-server-content')?.replaceChildren();
    activeContainer?.replaceChildren();
    activeContainer = null;
    if (identity && lastActive && oauthRouteFromPath(window.location.pathname)) void loadOAuthPage();
});
