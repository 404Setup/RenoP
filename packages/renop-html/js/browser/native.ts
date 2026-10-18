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
import {bindAnimatedDetails} from '@renop/ui/disclosure';
import {apiRequest, createJSONClient, PROTO_CONTENT_TYPE} from '../api.ts';
import {NativeMemberMutateRequest, PackageDeprecateRequest, ResourceLockRequest} from '@renop/proto';
import {createActionButton} from '../components/button.ts';
import {createIcon, createSkeleton} from '../components.ts';
import {showAlert, showConfirm} from '../alert.ts';
import {cachedIsLoggedIn} from '../auth.ts';
import {caughtErrorMessage} from '../response-errors.ts';
import {t} from '../i18n.ts';
import {getRepositoryFormat} from '../repository-formats.ts';
import {decodePathSegment, encodeRelativePath, formatBytes} from './utils.ts';
import {
    ensureRepositoryView,
    formatRepositoryTimestamp,
    hideRepositoryView,
    replaceRepositoryView,
    setRepositoryViewBusy
} from './repository-view.ts';
import {
    createProtocolAction,
    createProtocolBackLink,
    createProtocolCatalogSection,
    createProtocolCommandSection,
    createProtocolEmpty,
    createProtocolError,
    createProtocolFactsSection,
    createProtocolHero,
    createProtocolMetaChip,
    createProtocolMetaItem,
    createProtocolSection,
    createProtocolSplitLayout,
    createProtocolStateBadge,
    createProtocolTeamSection
} from './protocol-ui.ts';
import {createPackageDetailTabs} from './package-detail-tabs.ts';
import {RepositoryUserSuggestions} from './user-suggestions.ts';
import {createTicketReportButton} from '../ticket-report.ts';
import {
    createDeprecatePackageButton,
    createPackageDeprecationBadge,
    createPackageDeprecationNotice
} from '../package-deprecation.js';
import {createResourceLockBadge, createResourceLockButton, createResourceLockNotices} from '../resource-locks.ts';
import {openProfileGPGDialog} from '../profile.js';

const errorKeys: Record<string, string> = Object.freeze({
    native_invalid: 'native.invalid', native_permission: 'native.permission', native_not_found: 'native.notFound',
    native_exists: 'native.exists', native_last_owner: 'native.lastOwner', native_busy: 'native.busy',
    native_signature_required: 'native.signatureRequired', native_review_failed: 'native.reviewFailed',
});
let container: HTMLElement | null = null;
let sequence = 0;
let suggestions: RepositoryUserSuggestions | null = null;
let activeResourceKey = '';
let activeDetailTab = 'overview';

export function hideNativeRepositoryView(): void {
    sequence++;
    suggestions?.detach();
    suggestions = null;
    hideRepositoryView(container);
}

const resourcePath = (repository: string, name = ''): string =>
    `/${encodeURIComponent(repository)}/${name ? `~/${encodeURIComponent(name)}` : ''}`;
const field = (key: string, control: Node | string): HTMLElement =>
    el('label', {class: 'native-field'}, el('span', {}, t(key)), control) as HTMLElement;

function permissionLabel(level: number | string): string {
    const numeric = Math.max(0, Math.min(4, Number(level) || 0));
    return `L${numeric} — ${t(`npm.level${numeric}`) || `L${numeric}`}`;
}

interface ParsedArtifactInfo {
    version: string;
    arch: string;
    build: string;
}

function parseArtifactInfo(rawVersion?: string): ParsedArtifactInfo {
    let version = rawVersion || '';
    let arch = '';
    let build = '';
    if (version.includes('#')) {
        const parts = version.split('#');
        version = parts[0] || '';
        build = parts.slice(1).join('#');
    } else if (version.includes('/')) {
        const parts = version.split('/');
        version = parts[0] || '';
        arch = parts[1] || '';
        build = parts.slice(2).join('/');
    }
    return {version, arch, build};
}

function getInstallCommand(format: any, repository: string, name: string): string {
    const origin = typeof window !== 'undefined' && window?.location?.origin ? window.location.origin : '';
    const repoUrl = origin ? `${origin}/${encodeURIComponent(repository)}` : `/${encodeURIComponent(repository)}`;
    switch (format.protocol) {
        case 'apk':
            return `apk add --repository "${repoUrl}" ${name}`;
        case 'apt':
            return `apt-get install ${name}`;
        case 'conan':
            return `conan install --requires="${name}/<version>"`;
        case 'conda':
            return `conda install --channel "${repoUrl}" ${name}`;
        case 'rpm':
            return `dnf install ${name}`;
        default:
            return '';
    }
}

/** Managed native resources share one unified catalog, tabbed detail view, and permission editor. */
export async function renderNativeRepository(
    path: string,
    details: any,
    navigate: (path: string) => void,
    offset = 0
): Promise<void> {
    const current = ++sequence;
    suggestions?.detach();
    const parts = path.split('/').filter(Boolean).map(decodePathSegment);
    const repository = parts[0] || '';
    const name = parts[1] === '~' ? parts.slice(2).join('/') : '';
    const resourceKey = `${repository}/${name}`;
    if (activeResourceKey !== resourceKey) {
        activeResourceKey = resourceKey;
        activeDetailTab = 'overview';
    }
    const format = getRepositoryFormat(details?.format);
    const request = createJSONClient<any, any>(
        `/api/native/repositories/${encodeURIComponent(repository)}/resources`,
        'native.failed',
        {errorKeys}
    );

    container = ensureRepositoryView(container, {
        id: 'native-repository-view',
        className: 'native-repository-view',
        create: true,
        mountResolver: () => (document.querySelector('.browser-column') ||
            document.querySelector('.file-list-container')?.parentElement || null) as HTMLElement | null
    });
    if (!container) return;
    container.hidden = false;
    setRepositoryViewBusy(container, true);

    if (!container.firstElementChild) {
        container.replaceChildren(
            el('header', {class: 'protocol-page-hero'}, createSkeleton('text', 2)),
            el('section', {class: 'protocol-page-section'}, createSkeleton('list', 3))
        );
    }

    const refresh = async () => {
        if (current === sequence) await renderNativeRepository(path, details, navigate, offset);
    };
    const action = (label: string, work: () => Promise<any>, className = 'pill-btn pill-btn--soft'): HTMLButtonElement =>
        createActionButton(t(label), async () => {
            if (current !== sequence) return false;
            return work();
        }, {errorKey: 'native.failed', className});

    try {
        const data = await request(`?limit=50&offset=${offset}${name ? `&name=${encodeURIComponent(name)}` : ''}`);
        if (current !== sequence) return;
        const nodes: (Node | null | undefined)[] = [];

        if (!name) {
            const resources = Array.isArray(data.resources) ? data.resources : [];
            const totalCount = resources.length;
            const hero = createProtocolHero({
                kicker: t(format.labelKey),
                icon: format.icon,
                title: repository,
                description: t('native.intro'),
                badges: totalCount > 0
                    ? [createProtocolStateBadge(t('native.resourceCount', {count: totalCount}), 'count')]
                    : []
            });
            nodes.push(hero);

            if (data.can_create) {
                const input = el('input', {
                    class: 'cfg-input',
                    type: 'text',
                    maxLength: 255,
                    required: true,
                    autocomplete: 'off',
                    placeholder: format.protocol === 'conan' ? 'pkg/1.0.0@user/channel' : 'my-package'
                }) as HTMLInputElement;
                const nameHintKey = `native.${format.protocol}NameHint`;
                const nameHint = t(nameHintKey) || t('native.nameHint');
                nodes.push(createProtocolSection(t('native.reserve'), [
                    el('div', {class: 'native-reserve-form'},
                        field('native.name', input),
                        el('p', {class: 'native-hint'}, nameHint),
                        action('native.reserve', async () => {
                            if (!input.reportValidity()) return false;
                            const resource = await request('', {json: {name: input.value.trim()}});
                            if (current === sequence) navigate(resourcePath(repository, resource.name));
                        }, 'pill-btn pill-btn--primary')
                    )
                ]));
            }

            const catalog = createProtocolCatalogSection({
                title: t(format.labelKey),
                items: resources.map((resource: any) => {
                    const isPublished = Boolean(resource.published_at);
                    return {
                        name: resource.name,
                        href: resourcePath(repository, resource.name),
                        description: resource.description || t('native.noDescription'),
                        icon: 'box',
                        badges: [
                            createProtocolStateBadge(
                                t(isPublished ? 'native.published' : 'native.reserved'),
                                isPublished ? 'success' : 'pending'
                            )
                        ],
                        meta: [
                            resource.created_at ? createProtocolMetaChip({
                                icon: 'clock',
                                value: formatRepositoryTimestamp(resource.created_at, {dateOnly: true})
                            }) : null
                        ]
                    };
                }),
                total: totalCount,
                navigate,
                emptyText: t('native.empty'),
                emptyHint: t('native.reserveHint'),
                emptyIcon: format.icon
            });
            nodes.push(catalog);
        } else {
            const resource = data.resource;
            const isPublished = Boolean(resource.published_at);
            const canManage = Boolean(details?.administrator || resource.permission_level >= 3);
            const canOwn = Boolean(details?.administrator || resource.permission_level >= 4);

            const backButton = createProtocolBackLink({
                path: resourcePath(repository),
                label: t('native.back'),
                navigate
            });

            const actions: HTMLElement[] = [];
            actions.push(createTicketReportButton({format: format.protocol, repository, name}));

            if (details?.moderator && cachedIsLoggedIn) {
                actions.push(createResourceLockButton({
                    locks: resource.locks || [],
                    name,
                    request: (mode: any, reason: any, reasonText: any) => {
                        const body = ResourceLockRequest.encode({
                            name,
                            mode,
                            reason,
                            reason_text: reasonText
                        }).finish() as unknown as BodyInit;
                        return apiRequest(`/api/native/repositories/${encodeURIComponent(repository)}/resources/locks`, {
                            method: mode ? 'PUT' : 'DELETE',
                            headers: {'Content-Type': PROTO_CONTENT_TYPE},
                            body
                        }, {logoutOnForbidden: false});
                    },
                    onSuccess: refresh
                }));
            }

            if (canManage && !resource.deprecated) {
                actions.push(createDeprecatePackageButton(
                    async () => {
                        const body = PackageDeprecateRequest.encode({name}).finish() as unknown as BodyInit;
                        return await apiRequest(`/api/native/repositories/${encodeURIComponent(repository)}/resources/deprecate`, {
                            method: 'PUT',
                            headers: {'Content-Type': PROTO_CONTENT_TYPE},
                            body
                        }, {logoutOnForbidden: false});
                    },
                    refresh
                ));
            }

            if (canManage) {
                actions.push(action(resource.archived ? 'npm.restorePackage' : 'npm.archivePackage', async () => {
                    const confirmMsg = t(resource.archived ? 'npm.restorePackage' : 'npm.archivePackage');
                    if (!await showConfirm(confirmMsg)) return;
                    await request('', {method: 'PUT', json: {name, archived: !resource.archived}});
                    await refresh();
                }, 'pill-btn pill-btn--soft pill-btn--sm'));
            }

            if (data.has_key) {
                actions.push(createProtocolAction({
                    label: t('native.downloadKey'),
                    icon: 'download',
                    variant: 'soft',
                    href: `/api/native/repositories/${encodeURIComponent(repository)}/resources/key?name=${encodeURIComponent(name)}`,
                    download: `${name}.pub`
                }));
            }

            if (canOwn && offset === 0) {
                actions.push(action('native.release', async () => {
                    if (!await showConfirm(t('native.releaseConfirm'), {danger: true})) return false;
                    await request('', {method: 'DELETE', json: {name}});
                    if (current === sequence) navigate(resourcePath(repository));
                }, 'pill-btn pill-btn--danger pill-btn--sm'));
            }

            const badges: (HTMLElement | null)[] = [
                createProtocolStateBadge(t(format.labelKey), 'tag', format.icon),
                createProtocolStateBadge(
                    t(isPublished ? 'native.published' : 'native.reserved'),
                    isPublished ? 'success' : 'pending'
                ),
                resource.deprecated ? createPackageDeprecationBadge() : null,
                resource.archived ? createProtocolStateBadge(t('npm.archived') || 'Archived', 'archived') : null,
                resource.locked ? createResourceLockBadge(resource) : null
            ];

            const hero = createProtocolHero({
                backButton,
                kicker: t(format.labelKey),
                icon: format.icon,
                title: name,
                badges,
                actions,
                description: resource.description || t('native.noDescription'),
                metaItems: [
                    createProtocolMetaItem({label: t('native.format'), value: t(format.labelKey), icon: format.icon}),
                    createProtocolMetaItem({
                        label: t('native.created'),
                        value: formatRepositoryTimestamp(resource.created_at),
                        icon: 'clock'
                    }),
                    createProtocolMetaItem({
                        label: t('native.status'),
                        value: t(isPublished ? 'native.published' : 'native.reserved'),
                        icon: isPublished ? 'check' : 'clock'
                    }),
                    createProtocolMetaItem({
                        label: t('native.permissionLevel'),
                        value: `L${resource.permission_level}`,
                        icon: 'shield'
                    })
                ]
            });
            nodes.push(hero);

            if (resource.locked) {
                const lockNotice = createResourceLockNotices(resource.locks || []);
                if (lockNotice) nodes.push(lockNotice);
            }
            if (resource.deprecated) {
                nodes.push(createPackageDeprecationNotice());
            }
            if (resource.archived) {
                nodes.push(el('div', {class: 'resource-lock-notice resource-lock-notice--readonly'},
                    createIcon('fileLock'),
                    el('span', {}, t('npm.packageArchived') || 'This package is archived.')
                ));
            }

            const installCmd = getInstallCommand(format, repository, name);
            const commandsSection = installCmd
                ? createProtocolCommandSection({
                    title: t('native.installCommand'),
                    tabs: [{id: format.protocol || 'install', label: t(format.labelKey), command: installCmd}]
                })
                : null;

            const factsSection = createProtocolFactsSection(t('tabs.overview'), [
                {label: t('native.name'), value: name, code: true, wide: true},
                {label: t('native.format'), value: t(format.labelKey)},
                {label: t('native.status'), value: t(isPublished ? 'native.published' : 'native.reserved')},
                {label: t('native.created'), value: formatRepositoryTimestamp(resource.created_at)},
                {label: t('native.permissionLevel'), value: `L${resource.permission_level}`}
            ]);

            const overviewContent = [
                createProtocolSplitLayout(
                    [],
                    [commandsSection, factsSection].filter(Boolean) as HTMLElement[]
                )
            ];

            // Versions tab
            const artifactsList: any[] = data.artifacts || [];
            const versionBodyNodes: HTMLElement[] = [];
            if (artifactsList.length) {
                const versionGroups = new Map<string, any>();
                for (const artifact of artifactsList) {
                    const info = parseArtifactInfo(artifact.version);
                    const vKey = info.version || 'unknown';
                    if (!versionGroups.has(vKey)) {
                        versionGroups.set(vKey, {
                            version: vKey,
                            published: artifact.published,
                            created_at: artifact.created_at,
                            artifacts: []
                        });
                    }
                    const group = versionGroups.get(vKey);
                    if (artifact.published) group.published = true;
                    if (artifact.created_at > group.created_at) group.created_at = artifact.created_at;
                    group.artifacts.push({...artifact, arch: info.arch, build: info.build});
                }

                for (const group of versionGroups.values()) {
                    const archs = [...new Set(group.artifacts.map((a: any) => a.arch).filter(Boolean))];
                    const versionHeaderRight = el('div', {class: 'native-version-actions'}) as HTMLElement;
                    versionHeaderRight.addEventListener('click', (event: MouseEvent) => event.stopPropagation());
                    if (resource.permission_level >= 2) {
                        versionHeaderRight.append(action('common.delete', async () => {
                            if (!await showConfirm(t('native.deleteVersionConfirm') || t('native.deleteConfirm'))) return;
                            try {
                                await request('', {method: 'DELETE', json: {name, version: group.version}});
                                await refresh();
                            } catch (err) {
                                showAlert(caughtErrorMessage(err, 'native.failed'), 'error');
                            }
                        }, 'pill-btn pill-btn--danger pill-btn--sm'));
                    }

                    const artifactsListEl = el('div', {class: 'native-version-artifacts'},
                        ...group.artifacts.map((artifact: any) => {
                            const href = `/${encodeURIComponent(repository)}/${encodeRelativePath(artifact.path)}`;
                            const row = el('div', {class: 'native-artifact-item'},
                                el('div', {class: 'native-artifact-info'},
                                    createIcon('file', {class: 'native-artifact-icon'}),
                                    artifact.published
                                        ? el('a', {href, download: '', class: 'native-artifact-link'}, artifact.path)
                                        : el('span', {class: 'native-artifact-path'}, artifact.path),
                                    artifact.arch ? createProtocolStateBadge(String(artifact.arch), 'tag') : null,
                                    artifact.build ? createProtocolStateBadge(String(artifact.build), 'count') : null,
                                    el('span', {class: 'native-artifact-size'}, formatBytes(artifact.size)),
                                    createProtocolStateBadge(
                                        t(artifact.published ? 'native.published' : 'native.queued'),
                                        artifact.published ? 'success' : 'pending'
                                    )
                                )
                            ) as HTMLElement;
                            if (resource.permission_level >= 2) {
                                row.append(action('common.delete', async () => {
                                    if (!await showConfirm(t('native.deleteConfirm'))) return;
                                    try {
                                        const response = await apiRequest(href, {method: 'DELETE'}, {logoutOnForbidden: false});
                                        if (!response.ok) throw new Error(t('native.failed'));
                                        await refresh();
                                    } catch (err) {
                                        showAlert(caughtErrorMessage(err, 'native.failed'), 'error');
                                    }
                                }, 'pill-btn pill-btn--danger pill-btn--sm'));
                            }
                            return row;
                        })
                    );
                    const artifactsBody = el('div', {class: 'native-version-body'}, artifactsListEl) as HTMLElement;
                    const versionCard = el('details', {class: 'native-version-card', open: true},
                        el('summary', {class: 'native-version-header'},
                            el('div', {class: 'native-version-title'},
                                createIcon('chevronDown', {class: 'native-version-chevron'}),
                                createIcon('box', {class: 'native-version-icon'}),
                                el('strong', {}, group.version),
                                createProtocolStateBadge(
                                    t(group.published ? 'native.published' : 'native.queued'),
                                    group.published ? 'success' : 'pending'
                                ),
                                ...archs.map(arch => createProtocolStateBadge(String(arch), 'tag')),
                                group.created_at ? el('span', {class: 'native-artifact-size'}, formatRepositoryTimestamp(group.created_at)) : null
                            ),
                            versionHeaderRight
                        ),
                        artifactsBody
                    ) as HTMLDetailsElement;
                    if (typeof bindAnimatedDetails === 'function') {
                        bindAnimatedDetails(versionCard, {content: artifactsBody});
                    }
                    versionBodyNodes.push(versionCard);
                }
            } else {
                versionBodyNodes.push(createProtocolEmpty({text: t('native.noArtifacts'), icon: 'filePackage'}));
            }
            const versionsSection = createProtocolSection(t('native.versions'), versionBodyNodes, {
                count: versionBodyNodes.length && artifactsList.length ? versionBodyNodes.length : 0
            });

            // Team tab (L3+ and L4/Admin)
            let teamSection: HTMLElement | null = null;
            if (canManage) {
                suggestions = new RepositoryUserSuggestions({
                    id: 'native-member-suggestions',
                    fetchUsers: async query => {
                        const result = await request(`/users?name=${encodeURIComponent(name)}&q=${encodeURIComponent(query)}`);
                        return result.users || [];
                    }
                });
                const editableLevels = canOwn ? [0, 1, 2, 3, 4] : [0, 1, 2, 3];
                teamSection = createProtocolTeamSection({
                    title: t('native.members'),
                    count: (data.members || []).length,
                    members: (data.members || []).map((m: any) => ({
                        username: m.username,
                        level: Number(m.level) || 0,
                        addedAt: m.added_at
                    })),
                    levelLabel: permissionLabel,
                    canManage: true,
                    editableLevels: member => (member.level === 4 && !canOwn) ? [] : editableLevels,
                    isProtected: member => member.level === 4 && !canOwn,
                    protectedLabel: t('npm.owner') || 'Owner',
                    onLevelChange: async (member, level) => {
                        try {
                            const body = NativeMemberMutateRequest.encode({
                                name,
                                username: member.username,
                                level
                            }).finish() as unknown as BodyInit;
                            const res = await apiRequest(`/api/native/repositories/${encodeURIComponent(repository)}/resources/members`, {
                                method: 'PUT',
                                headers: {'Content-Type': PROTO_CONTENT_TYPE},
                                body
                            }, {logoutOnForbidden: false});
                            if (!res.ok) throw new Error('Member update failed');
                            await refresh();
                        } catch (err) {
                            showAlert(caughtErrorMessage(err, 'native.failed'), 'error');
                        }
                    },
                    onRemove: async (member) => {
                        if (!await showConfirm(t('npm.removeMemberConfirm', {name: member.username}) || `Remove ${member.username}?`, {danger: true})) return;
                        try {
                            const body = NativeMemberMutateRequest.encode({
                                name,
                                username: member.username,
                                level: -1
                            }).finish() as unknown as BodyInit;
                            const res = await apiRequest(`/api/native/repositories/${encodeURIComponent(repository)}/resources/members`, {
                                method: 'PUT',
                                headers: {'Content-Type': PROTO_CONTENT_TYPE},
                                body
                            }, {logoutOnForbidden: false});
                            if (!res.ok) throw new Error('Member removal failed');
                            await refresh();
                        } catch (err) {
                            showAlert(caughtErrorMessage(err, 'native.failed'), 'error');
                        }
                    },
                    invite: {
                        levels: editableLevels,
                        defaultLevel: 1,
                        heading: t('npm.invite') || 'Invite member',
                        hint: t('npm.inviteMemberHint') || '',
                        placeholder: t('npm.invitePlaceholder') || '',
                        submitLabel: t('native.addMember'),
                        suggestions,
                        onSubmit: async (username, level) => {
                            try {
                                const body = NativeMemberMutateRequest.encode({
                                    name,
                                    username,
                                    level
                                }).finish() as unknown as BodyInit;
                                const res = await apiRequest(`/api/native/repositories/${encodeURIComponent(repository)}/resources/members`, {
                                    method: 'PUT',
                                    headers: {'Content-Type': PROTO_CONTENT_TYPE},
                                    body
                                }, {logoutOnForbidden: false});
                                if (!res.ok) throw new Error('Member invite failed');
                                await refresh();
                            } catch (err) {
                                return caughtErrorMessage(err, 'native.failed');
                            }
                        }
                    }
                });
            }

            // Settings tab (L3+ and L4/Admin)
            let settingsSection: HTMLElement | null = null;
            if (canManage) {
                const description = el('textarea', {
                    class: 'cfg-textarea',
                    rows: 3,
                    maxLength: 2000
                }, resource.description || '') as HTMLTextAreaElement;
                const isGPGFormat = ['rpm', 'conan'].includes(format.protocol || '');
                const isAPKFormat = format.protocol === 'apk';
                const isRPMFormat = format.protocol === 'rpm';
                const isConanFormat = format.protocol === 'conan';
                const key = el('textarea', {
                    class: 'cfg-textarea native-key-input',
                    rows: 6,
                    placeholder: '-----BEGIN ...-----'
                }, resource.signing_key || '') as HTMLTextAreaElement;

                let signingHintKey = 'native.signingHint';
                if (isAPKFormat) signingHintKey = 'native.apkSigningHint';
                else if (isRPMFormat) signingHintKey = 'native.rpmSigningHint';
                else if (isConanFormat) signingHintKey = 'native.conanSigningHint';
                const signingHint = t(signingHintKey) || t('native.signingHint');

                const settingsChildren: (Node | string | null | undefined)[] = [field('native.description', description)];
                if (isGPGFormat) {
                    settingsChildren.push(
                        el('div', {class: 'native-gpg-info'},
                            el('p', {class: 'native-hint'}, signingHint),
                            el('div', {class: 'native-gpg-actions'},
                                action('profile.gpgBtn', async () => {
                                    if (typeof openProfileGPGDialog === 'function') {
                                        openProfileGPGDialog();
                                    } else {
                                        navigate('/profile');
                                    }
                                }, 'pill-btn pill-btn--soft pill-btn--sm')
                            )
                        ),
                        field('native.signingKey', key),
                        el('p', {class: 'native-hint'}, t('native.gpgOverrideHint'))
                    );
                } else if (isAPKFormat) {
                    settingsChildren.push(
                        field('native.signingKey', key),
                        el('p', {class: 'native-hint'}, signingHint)
                    );
                }
                settingsChildren.push(
                    action('common.save', async () => {
                        const signingKeyVal = (isGPGFormat || isAPKFormat) ? key.value : '';
                        await request('', {
                            method: 'PUT',
                            json: {name, description: description.value, signing_key: signingKeyVal}
                        });
                        await refresh();
                    }, 'pill-btn pill-btn--primary')
                );
                settingsSection = createProtocolSection(t('native.settings'), [
                    el('div', {class: 'native-card'}, ...settingsChildren)
                ]);
            }

            const tabs = createPackageDetailTabs({
                id: 'native-package-detail',
                active: activeDetailTab,
                tabs: [
                    {id: 'overview', label: t('tabs.overview'), content: overviewContent},
                    {id: 'versions', label: t('native.versions'), content: [versionsSection]},
                    {id: 'team', label: t('native.members'), content: teamSection ? [teamSection] : []},
                    {id: 'settings', label: t('native.settings'), content: settingsSection ? [settingsSection] : []},
                ],
                onChange: (value: string) => {
                    activeDetailTab = value;
                }
            });
            if (tabs) nodes.push(tabs);
        }

        const count = (name ? data.artifacts : data.resources)?.length || 0;
        if (offset > 0 || count >= 50) {
            const pager = el('nav', {class: 'native-pagination', 'aria-label': t('native.pages')});
            const previous = action('common.prev', async () => {
                renderNativeRepository(path, details, navigate, Math.max(0, offset - 50));
            }, 'native-pagination-btn');
            const next = action('common.next', async () => {
                renderNativeRepository(path, details, navigate, offset + 50);
            }, 'native-pagination-btn');
            previous.disabled = offset === 0;
            next.disabled = count < 50 || offset >= 10000;
            pager.append(previous, next);
            nodes.push(pager);
        }

        if (current === sequence) {
            await replaceRepositoryView(container, nodes.filter((n): n is Node => Boolean(n)), {
                duration: 260,
                enterDuration: 360
            });
        }
    } catch (error) {
        if (current === sequence) {
            await replaceRepositoryView(container, createProtocolError({
                title: t('native.failed'),
                message: caughtErrorMessage(error as any, 'native.failed'),
                backButton: name ? createProtocolBackLink({
                    path: resourcePath(repository),
                    label: t('native.back'),
                    navigate
                }) : null
            }));
        }
    } finally {
        if (current === sequence) setRepositoryViewBusy(container, false);
    }
}

window.addEventListener('authChanged', hideNativeRepositoryView);
