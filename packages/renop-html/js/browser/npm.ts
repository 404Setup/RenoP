/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createTicketReportButton} from '../ticket-report.ts';
import {el} from '@renop/ui/dom';
import {apiRequest} from '../api.ts';
import {showAlert, showConfirm} from '../alert.ts';
import {bindAnimatedDetails} from '@renop/ui/disclosure';
import {canUpdateRepo} from '../auth.ts';
import {createButton, createIcon, createUserIdentity, RenopDialog} from '../components.ts';
import {t} from '../i18n.ts';
import {createSuperTeamBindingField} from '../super-team-selector.ts';
import {safeMarkdownURL} from '../markdown.ts';
// Renders safe Markdown using the repository-markdown layout
import {npmResponseError} from '../npm-errors.ts';
import {openSuperTeamTransferDialog, openTicketCenter} from '../tickets.ts';
import {getRepositoryFormat} from '../repository-formats.ts';
import {createSuperTeamPublicLink} from '../profile-links.ts';
import {
    createDeprecatePackageButton,
    createPackageDeprecationBadge,
    createPackageDeprecationNotice
} from '../package-deprecation.js';
import {createPackageDetailTabs} from './package-detail-tabs.ts';
import {
    ensureRepositoryView,
    formatRepositoryTimestamp,
    hideRepositoryView,
    replaceRepositoryView,
    setRepositoryViewBusy
} from './repository-view.ts';
import {RepositoryUserSuggestions} from './user-suggestions.ts';
import {formatBytes} from './utils.ts';
import {
    createResourceLockButton,
    createResourceLockNotices,
    LockableResource,
    ResourceLock,
    resourceReadLocked,
    resourceWriteLocked
} from '../resource-locks.ts';
import {
    createProtocolAction,
    createProtocolBackLink,
    createProtocolCatalogSection,
    createProtocolCodeField,
    createProtocolCommandSection,
    createProtocolError,
    createProtocolFactsSection,
    createProtocolHero,
    createProtocolLoading,
    createProtocolMetaItem,
    createProtocolMirrorBadge,
    createProtocolProjectLinks,
    createProtocolReadmeSection,
    createProtocolSection,
    createProtocolSplitLayout,
    createProtocolStateBadge,
    createProtocolTeamSection,
    createProtocolUserMeta,
    createProtocolVersionList,
    createProtocolVersionRow
} from './protocol-ui.ts';

export interface NPMPackageVersion extends LockableResource {
    version: string;
    created_at?: string | number;
    publisher?: string;
    size?: number;
    integrity?: string;
    shasum?: string;
    deprecated?: string;
    unpublished?: boolean;
    mirrored?: boolean;
    review_status?: string;
    locks?: ResourceLock[];
}

export interface NPMPackageSummary extends LockableResource {
    name: string;
    description?: string;
    latest_version?: string;
    deprecated?: boolean | string;
    private?: boolean;
    mirrored?: boolean;
    archived?: boolean;
    super_team_prefix?: string;
    locks?: ResourceLock[];
    permission_level?: number | string;
    repository?: string;
    version_count?: number;
    publish_enabled?: boolean;
    publisher?: string;
    created_at?: string | number;
    updated_at?: string | number;
}

export interface NPMProjectPerson {
    name?: string;
    email?: string;
    url?: string;
}

export interface NPMProjectMetadata {
    author?: NPMProjectPerson;
    contributors?: NPMProjectPerson[];
    maintainers?: NPMProjectPerson[];
    license?: string;
    node_engine?: string;
    package_manager?: string;
    keywords?: string[];
    homepage?: string;
    repository?: string;
    bugs?: string;
    funding?: string[];
    readme?: string;
    readme_filename?: string;
}

export interface NPMPackageMember {
    username: string;
    user_id?: string;
    level: number | string;
    added_at?: string | number;
}

export interface NPMPackageDetails {
    package: NPMPackageSummary;
    versions?: NPMPackageVersion[];
    dist_tags?: Record<string, string>;
    members?: NPMPackageMember[];
    member_count?: number;
    project?: NPMProjectMetadata;
    administrator?: boolean;
    moderator?: boolean;
    member?: boolean;
}

const npmIcon = getRepositoryFormat('npm').icon;
const pageSize = 24;
const versionPageSize = 8;
let view: HTMLElement | null = null;
let activeRepository = '';
let activeNavigate: ((path: string) => void) | null = null;
let loadSequence = 0;
let packageDetails: NPMPackageDetails | null = null;
let packageList: NPMPackageSummary[] = [];
let packageTotal = 0;
let packageOffset = 0;
let versionPage = 0;
let versionPackage = '';
let npmPackageView = 'overview';

/** Bind moderation changes to the package shown when the dialog opens. */
function npmResourceLockButton(pkg: NPMPackageSummary, version: NPMPackageVersion | null = null): HTMLElement {
    const endpoint = npmAPI('locks', pkg.name);
    const repository = activeRepository;
    return createResourceLockButton({
        locks: (version?.locks || pkg.locks || []) as ResourceLock[],
        inheritedLocks: (version ? pkg.locks || [] : []) as ResourceLock[],
        name: version ? `${pkg.name} ${version.version}` : pkg.name,
        request: (mode: string, reason: string, reasonText: string) => apiRequest(endpoint, {
            method: mode ? 'PUT' : 'DELETE', headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({version: version?.version || '', mode, reason, reason_text: reasonText})
        }),
        onSuccess: () => {
            if (activeRepository === repository && packageDetails?.package?.name === pkg.name) return refreshPackage();
        }
    });
}

/** Localized failure returned by the stable npm management error boundary. */
class NPMRequestError extends Error {
}

/**
 * Return only localized npm request failures to user-facing surfaces.
 * @param error - Caught request or runtime failure.
 * @param fallbackKey - Safe fallback translation key.
 * @returns Localized failure text.
 */
function npmErrorMessage(error: unknown, fallbackKey: string): string {
    return error instanceof NPMRequestError ? error.message : t(fallbackKey);
}

/**
 * Build an npm management endpoint with an optional package query.
 * @param suffix - Endpoint suffix.
 * @param packageName - Optional package name.
 * @returns Same-origin API URL.
 */
function npmAPI(suffix: string, packageName = ''): string {
    const base = `/api/npm/repositories/${encodeURIComponent(activeRepository)}/${suffix}`;
    return packageName ? `${base}?package=${encodeURIComponent(packageName)}` : base;
}

/**
 * Perform one npm management request and return its JSON payload.
 * @param url - Same-origin URL.
 * @param options - Fetch options.
 * @param fallbackKey - Failure translation.
 * @returns Parsed response or null for an empty response.
 */
async function npmRequest<T = any>(url: string, options: RequestInit = {}, fallbackKey = 'npm.operationFailed'): Promise<T> {
    const response = await apiRequest(url, options, {logoutOnForbidden: false});
    if (!response.ok) throw new NPMRequestError(npmResponseError(response, fallbackKey));
    if (response.status === 204) return null as T;
    return response.json();
}

/** @returns Persistent npm repository container. */
function ensureNPMView(): HTMLElement {
    view = ensureRepositoryView(view, {
        id: 'npm-repository-view', className: 'npm-repository-view', create: true,
        mountResolver: () => document.querySelector('.browser-column') ||
            document.querySelector('.file-list-container')?.parentElement || null
    });
    return view!;
}

/** Hide and clear the npm view. */
export function hideNPMRepositoryView(): void {
    loadSequence++;
    versionPackage = '';
    versionPage = 0;
    packageDetails = null;
    hideRepositoryView(view);
    npmUserSuggestions.detach();
}

/**
 * Search bounded account suggestions for the active npm package.
 * @param query - Username prefix.
 * @returns Matching account names.
 */
async function searchNPMUsers(query: string): Promise<string[]> {
    if (!activeRepository || !packageDetails?.package?.name) return [];
    const response = await apiRequest(
        `${npmAPI('users/search', packageDetails.package.name)}&q=${encodeURIComponent(query)}`,
        {}, {logoutOnForbidden: false}
    );
    if (!response.ok) return [];
    const payload = await response.json();
    return Array.isArray(payload?.users) ? payload.users : [];
}

const npmUserSuggestions = new RepositoryUserSuggestions({
    id: 'npm-invite-suggestions', searchDelay: 140, closeDelay: 160,
    fetchUsers: searchNPMUsers,
    onError: (error: unknown) => console.error('Failed to search npm invitation users', error)
});

/**
 * Format an npm package permission with its numeric level.
 * @param level - L0-L4 permission level.
 * @returns Localized permission label.
 */
function permissionLabel(level: number | string): string {
    const numeric = Math.max(0, Math.min(4, Number(level) || 0));
    return `L${numeric} — ${t(`npm.level${numeric}`)}`;
}

/**
 * Return the scope portion of one canonical npm package name.
 * @param packageName - Canonical package name.
 * @returns Scope including `@`, or an empty string.
 */
function packageScope(packageName: string): string {
    return String(packageName || '').startsWith('@') ? String(packageName).split('/', 1)[0] : '';
}

/**
 * Build one safe external npm project link.
 * @param label - Localized link label.
 * @param value - Candidate absolute URL.
 * @param icon - Canonical icon name.
 * @returns Safe link or null.
 */
function npmProjectLink(label: string, value: unknown, icon: string): HTMLAnchorElement | null {
    const href = typeof value === 'string' ? safeMarkdownURL(value) : null;
    if (!href) return null;
    return el('a', {
        class: 'npm-project-link', href, target: '_blank', rel: 'noopener noreferrer nofollow'
    }, createIcon(icon), el('span', {}, label)) as HTMLAnchorElement;
}

/**
 * Render one published author or contributor identity.
 * @param person - Bounded project person metadata.
 * @returns Person summary.
 */
function npmProjectPerson(person?: NPMProjectPerson | null): HTMLElement | null {
    if (!person || (!person.name && !person.email && !person.url)) return null;
    const link = npmProjectLink(person.name || person.url || '', person.url, 'user');
    return el('span', {class: 'npm-project-person'},
        link || el('strong', {}, person.name || t('common.unknown')),
        person.email ? el('span', {}, person.email) : null
    );
}

/**
 * Build a compact list of published people.
 * @param people - Bounded author-like records.
 * @returns People list.
 */
function npmProjectPeople(people?: NPMProjectPerson[] | null): HTMLElement | null {
    const rendered = (Array.isArray(people) ? people : []).map(npmProjectPerson).filter(Boolean) as HTMLElement[];
    return rendered.length ? el('div', {class: 'npm-project-people'}, ...rendered) : null;
}

/**
 * Build npm configuration and package command examples following public npm conventions.
 * @param packageName - Optional selected package.
 * @returns Commands section.
 */
function registryCommands(packageName = ''): HTMLElement {
    const registry = `${window.location.origin}/${encodeURIComponent(activeRepository)}/`;
    const authPath = `${window.location.host}/${encodeURIComponent(activeRepository)}/`;
    if (!packageName) {
        return createProtocolCommandSection({
            title: t('npm.commands'),
            subtitle: t('npm.configureRegistry'),
            tabs: [
                {
                    id: 'npm-config',
                    label: 'npm config',
                    command: `npm config set registry ${registry}\nnpm config set //${authPath}:_authToken <API_TOKEN>`
                }
            ]
        });
    }
    return createProtocolCommandSection({
        title: t('npm.commands'),
        tabs: [
            {
                id: 'npm-install',
                label: 'npm i',
                command: `npm install ${packageName} --registry ${registry}`
            },
            {
                id: 'pnpm-add',
                label: 'pnpm add',
                command: `pnpm add ${packageName} --registry ${registry}`
            },
            {
                id: 'yarn-add',
                label: 'yarn add',
                command: `yarn add ${packageName} --registry ${registry}`
            },
            {
                id: 'npm-publish',
                label: 'npm publish',
                command: `npm publish --registry ${registry}`
            }
        ]
    });
}

/** @returns npm repository overview header. */
function catalogHero(): HTMLElement {
    const actions: HTMLElement[] = [];
    if (canUpdateRepo(activeRepository)) {
        const create = createButton(t('npm.createPackage'), {
            class: 'pill-btn pill-btn--primary pill-btn--sm', icon: 'plus'
        });
        create.addEventListener('click', showCreatePackageDialog);
        actions.push(create);
    }
    return createProtocolHero({
        kicker: 'npm',
        icon: npmIcon,
        title: activeRepository,
        description: t('npm.repositoryDescription'),
        actions
    });
}

/** @returns Current npm catalog sections. */
function renderCatalog(): HTMLElement[] {
    const items = packageList.map(pkg => ({
        name: pkg.name || '',
        href: `/${encodeURIComponent(activeRepository)}/packages/${encodeURIComponent(pkg.name)}`,
        description: pkg.description || t('npm.noDescription'),
        version: pkg.latest_version || undefined,
        icon: npmIcon,
        badges: [
            pkg.deprecated ? createPackageDeprecationBadge() : null,
            pkg.private ? createProtocolStateBadge(t('npm.private'), 'private') : null,
            pkg.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null,
            pkg.archived ? createProtocolStateBadge(t('npm.archived'), 'archived') : null
        ].filter(Boolean) as HTMLElement[]
    }));

    const catalogSection = createProtocolCatalogSection({
        title: t('npm.packages'),
        subtitle: t('npm.packageCount', {count: packageTotal}),
        items,
        total: packageTotal,
        navigate: activeNavigate,
        emptyText: t('npm.noPackages'),
        emptyIcon: npmIcon,
        loadMore: packageList.length < packageTotal ? {
            label: t('npm.loadMore'),
            onClick: loadMorePackages
        } : null
    });

    return [catalogHero(), registryCommands(), catalogSection];
}

/**
 * Load one bounded npm package page.
 * @param sequence - Active route-load sequence.
 * @param append - Append instead of replacing current rows.
 */
async function loadCatalog(sequence: number, append = false): Promise<void> {
    if (!append) {
        packageOffset = 0;
        packageList = [];
    }
    const payload = await npmRequest<{ packages?: NPMPackageSummary[]; total?: number }>(
        `${npmAPI('packages')}?limit=${pageSize}&offset=${packageOffset}`, {}, 'npm.loadFailed'
    );
    if (sequence !== loadSequence) return;
    const packages = Array.isArray(payload?.packages) ? payload.packages : [];
    packageList = append ? packageList.concat(packages) : packages;
    packageTotal = Number(payload?.total || packageList.length);
    packageOffset = packageList.length;
}

/** @returns Completion of the next catalog-page render. */
async function loadMorePackages(): Promise<void> {
    const sequence = loadSequence;
    if (!view) return;
    setRepositoryViewBusy(view, true);
    try {
        await loadCatalog(sequence, true);
        if (sequence === loadSequence && view) await replaceRepositoryView(view, renderCatalog(), {duration: 260});
    } catch (error) {
        showAlert(npmErrorMessage(error, 'npm.loadFailed'), 'error');
    } finally {
        if (sequence === loadSequence && view) setRepositoryViewBusy(view, false);
    }
}

/** Open package creation dialog. */
function showCreatePackageDialog(): void {
    const nameInput = el('input', {
        class: 'npm-input', type: 'text', placeholder: t('npm.packageNamePlaceholder'),
        required: true, autofocus: true, autocomplete: 'off'
    }) as HTMLInputElement;
    const descInput = el('textarea', {
        class: 'npm-textarea', rows: '3', maxlength: '4000',
        placeholder: t('npm.description')
    }) as HTMLTextAreaElement;
    const privateToggle = el('input', {type: 'checkbox'}) as HTMLInputElement;
    const teamBinding = createSuperTeamBindingField({minimumRole: 2});
    RenopDialog.show({
        id: 'npm-create-package-dialog', icon: npmIcon, title: t('npm.createPackage'),
        subtitle: t('npm.createPackageHint'),
        form: {
            id: 'npm-create-package-form', onSubmit: async (event: SubmitEvent, dialog: any) => {
                event.preventDefault();
                const name = nameInput.value.trim();
                if (!name) return;
                try {
                    await teamBinding.ready;
                    const pkg = await npmRequest(npmAPI('packages'), {
                        method: 'POST', headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({
                            name, description: descInput.value.trim(),
                            private: privateToggle.checked,
                            super_team_prefix: teamBinding.value()
                        })
                    }, 'npm.createFailed');
                    dialog.close(true);
                    if (pkg?.pending === true) {
                        showAlert(t('npm.packageCreationQueued'), 'success');
                        openTicketCenter('requested');
                        return;
                    }
                    showAlert(t('npm.packageCreated', {name}), 'success');
                    activeNavigate?.(`/${encodeURIComponent(activeRepository)}/packages/${encodeURIComponent(name)}`);
                } catch (error) {
                    showAlert(npmErrorMessage(error, 'npm.createFailed'), 'error');
                }
            }
        },
        body: el('div', {class: 'npm-dialog-fields'},
            el('label', {}, el('span', {}, t('npm.packageName')), nameInput),
            el('label', {}, el('span', {}, t('npm.description')), descInput),
            el('label', {}, el('span', {}, t('superTeam.projectOwner')), teamBinding.element,
                el('small', {}, t('superTeam.bindingHint'))),
            el('label', {class: 'npm-checkbox-label'}, privateToggle, el('span', {}, t('npm.privatePackage')))
        ),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: any) => dialog.close(false)
            },
            {text: t('common.create'), className: 'action-btn primary-btn', type: 'submit'}
        ]
    });
}

function tarballURL(packageName: string, version: string): string {
    const baseName = packageName.includes('/') ? packageName.slice(packageName.lastIndexOf('/') + 1) : packageName;
    return `/${encodeURIComponent(activeRepository)}/${packageName.split('/').map(encodeURIComponent).join('/')}/-/${encodeURIComponent(`${baseName}-${version}.tgz`)}`;
}

/**
 * Build the selected package header and authorized lifecycle actions following npmjs.com layout.
 * @param pkg - Selected package metadata.
 * @returns Package hero header.
 */
function packageHero(pkg: NPMPackageSummary): HTMLElement {
    const badges = [
        pkg.private ? createProtocolStateBadge(t('npm.private'), 'private') : null,
        pkg.archived ? createProtocolStateBadge(t('npm.archived'), 'archived') : null,
        pkg.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
    ].filter(Boolean) as HTMLElement[];

    const actions: HTMLElement[] = [];
    const canLifecycle = Boolean(packageDetails?.administrator || Number(pkg.permission_level) >= 2);
    const canOwn = Boolean(packageDetails?.administrator || Number(pkg.permission_level) >= 4);
    const canDeprecate = Boolean(packageDetails?.administrator || Number(pkg.permission_level) >= 3);
    const canChange = !pkg.deprecated && !resourceWriteLocked(pkg);
    const canRewrite = canChange && !packageDetails?.versions?.some(version => resourceWriteLocked(version));

    if (packageDetails?.moderator) actions.push(npmResourceLockButton(pkg));
    actions.push(createTicketReportButton({format: 'npm', repository: activeRepository, name: pkg.name},
        Boolean(pkg.mirrored || Number(pkg.permission_level) >= 4 || resourceReadLocked(pkg))));

    if (canDeprecate && !pkg.mirrored && canRewrite) {
        actions.push(createDeprecatePackageButton(
            () => apiRequest(npmAPI('packages/deprecate', pkg.name), {method: 'PUT'}),
            refreshPackage
        ));
    }
    if (canLifecycle && !pkg.mirrored && canChange) {
        const edit = createButton(t('npm.editDescription'), {
            class: 'pill-btn pill-btn--soft pill-btn--sm',
            icon: 'edit'
        });
        edit.addEventListener('click', showDescriptionDialog);
        actions.push(edit);
    }
    if (canOwn && !pkg.mirrored && canChange) {
        const transfer = createButton(t('review.transferOwnership'), {
            class: 'pill-btn pill-btn--soft pill-btn--sm', icon: 'refresh'
        });
        transfer.addEventListener('click', () => openSuperTeamTransferDialog({
            resourceType: 'npm_package', repository: activeRepository, resourceKey: pkg.name,
            resourceName: pkg.name, currentTeamPrefix: pkg.super_team_prefix || ''
        }));
        actions.push(transfer);

        if (pkg.name.startsWith('@')) {
            const visibility = createButton(pkg.private ? t('npm.makePublic') : t('npm.makePrivate'), {
                class: 'pill-btn pill-btn--soft pill-btn--sm', icon: 'eye'
            });
            visibility.addEventListener('click', () => mutatePackage({private: !pkg.private}, 'npm.visibilityUpdated'));
            actions.push(visibility);
        }
        const archive = createButton(pkg.archived ? t('npm.restorePackage') : t('npm.archivePackage'), {
            class: 'pill-btn pill-btn--soft pill-btn--sm'
        });
        archive.addEventListener('click', () => mutatePackage({archived: !pkg.archived},
            pkg.archived ? 'npm.packageRestored' : 'npm.packageArchived'));
        if (canRewrite) actions.push(archive);

        const remove = createButton(t('npm.deletePackage'), {
            class: 'pill-btn pill-btn--danger pill-btn--sm',
            icon: 'delete'
        });
        remove.addEventListener('click', deletePackage);
        if (canRewrite) actions.push(remove);
    }

    const project = packageDetails?.project;
    const projectLinks = createProtocolProjectLinks([
        project?.homepage ? {label: t('npm.homepage') || 'Homepage', url: project.homepage, icon: 'fileWeb'} : null,
        project?.repository ? {
            label: t('npm.repository') || 'Repository',
            url: project.repository,
            icon: 'fileCode'
        } : null,
        project?.bugs ? {label: t('npm.bugTracker') || 'Issues', url: project.bugs, icon: 'alertCircle'} : null
    ]);

    const metaItems = [
        createProtocolUserMeta(t('npm.publisher'), pkg.publisher),
        pkg.latest_version ? createProtocolMetaItem({
            label: t('npm.latestVersion'),
            value: `v${pkg.latest_version}`,
            icon: 'filePackage'
        }) : null,
        pkg.updated_at ? createProtocolMetaItem({
            label: t('npm.updated'),
            value: formatRepositoryTimestamp(pkg.updated_at),
            icon: 'clock'
        }) : null,
        project?.license ? createProtocolMetaItem({
            label: t('npm.license'),
            value: project.license,
            icon: 'fileText'
        }) : null
    ];

    return createProtocolHero({
        backButton: createProtocolBackLink({
            path: `/${encodeURIComponent(activeRepository)}`,
            label: t('npm.backToPackages'),
            navigate: activeNavigate || undefined
        }),
        kicker: t('npm.packageKicker') || 'npm',
        icon: npmIcon,
        title: pkg.name,
        version: pkg.latest_version,
        badges,
        actions,
        description: pkg.description || t('npm.noDescription'),
        projectLinks,
        metaItems
    });
}

/**
 * Build one immutable npm version row.
 * @param version - Version metadata.
 * @param tagsByVersion - Dist-tags grouped by version.
 * @param canDelete - Whether unpublish is available.
 * @returns Version row element.
 */
function npmVersionItem(version: NPMPackageVersion, tagsByVersion: Map<string, string[]>, canDelete: boolean): HTMLElement {
    if (!packageDetails) return el('div');
    const pendingReview = version.review_status === 'pending';
    const tagNames = (tagsByVersion.get(version.version) || [])
        .sort((left, right) => left.localeCompare(right, undefined, {sensitivity: 'base'}));
    const badges = [
        ...tagNames.map(tag => createProtocolStateBadge(tag, 'tag')),
        version.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null,
        version.deprecated ? createProtocolStateBadge(t('npm.deprecated'), 'deprecated') : null,
        version.unpublished ? createProtocolStateBadge(t('npm.unpublished'), 'archived') : null,
        pendingReview ? createProtocolStateBadge(t('npm.reviewPending'), 'pending') : null
    ].filter(Boolean) as HTMLElement[];

    const summary = [
        version.publisher ? createUserIdentity(version.publisher) : el('span', {}, t('common.unknown')),
        (version.size || 0) > 0 ? el('span', {}, formatBytes(Number(version.size))) : null,
        el('time', {}, formatRepositoryTimestamp(version.created_at))
    ];

    const actions: HTMLElement[] = [];
    actions.push(createTicketReportButton({
        format: 'npm', repository: activeRepository,
        name: packageDetails.package.name, version: version.version
    }, Boolean(pendingReview || version.unpublished || version.mirrored ||
        packageDetails.package.mirrored || Number(packageDetails.package.permission_level) >= 4 || resourceReadLocked(packageDetails.package, version))));

    if (packageDetails.moderator && !pendingReview) actions.push(npmResourceLockButton(packageDetails.package, version));

    if (!version.unpublished && !pendingReview) {
        if (!resourceReadLocked(packageDetails.package, version)) {
            actions.push(createProtocolAction({
                label: t('npm.downloadTarball'),
                icon: 'download',
                variant: 'soft',
                href: tarballURL(packageDetails.package.name, version.version),
                download: `${packageDetails.package.name.replace('/', '-')}-${version.version}.tgz`
            }));
        }
        if (canDelete && !version.mirrored && !resourceWriteLocked(version)) {
            actions.push(createProtocolAction({
                label: t('npm.deleteVersion'),
                icon: 'delete',
                variant: 'danger',
                onClick: () => deleteVersion(version.version)
            }));
        }
    }

    const digestFields: HTMLElement[] = [];
    if (version.integrity) {
        digestFields.push(createProtocolCodeField(version.integrity, {caption: t('npm.integrity')}));
    }
    if (version.shasum) {
        digestFields.push(createProtocolCodeField(version.shasum, {caption: t('npm.shasum')}));
    }

    const notices = [
        createResourceLockNotices(version.locks as any[]),
        version.deprecated ? el('p', {
            class: 'protocol-state-badge is-deprecated',
            style: {display: 'block', margin: '0.4rem 0'}
        }, version.deprecated) : null
    ].filter(Boolean) as HTMLElement[];

    let details: HTMLDetailsElement | null = null;
    if (digestFields.length) {
        const detailsBody = el('div', {class: 'protocol-version-details-body'}, ...digestFields) as HTMLElement;
        details = el('details', {class: 'protocol-version-details'},
            el('summary', {}, createIcon('info'), el('span', {}, t('npm.versionDetails'))),
            detailsBody
        ) as HTMLDetailsElement;
        bindAnimatedDetails(details, {content: detailsBody, marginTop: '0.7rem'});
    }

    return createProtocolVersionRow({
        title: `v${version.version}`,
        badges,
        summary,
        actions,
        notices,
        details,
        muted: version.unpublished
    });
}

/** @returns Immutable npm version list. */
function versionsSection(): HTMLElement {
    if (!packageDetails) return el('section');
    const versions = Array.isArray(packageDetails.versions) ? packageDetails.versions : [];
    const canDelete = !packageDetails.package.deprecated && !resourceWriteLocked(packageDetails.package) &&
        Boolean(packageDetails.administrator || Number(packageDetails.package.permission_level) >= 2);
    const tagsByVersion = new Map<string, string[]>();
    for (const [tag, ver] of Object.entries(packageDetails.dist_tags || {})) {
        const list = tagsByVersion.get(ver) || [];
        list.push(tag);
        tagsByVersion.set(ver, list);
    }

    const versionList = createProtocolVersionList<NPMPackageVersion>({
        items: versions,
        pageSize: versionPageSize,
        initialPage: versionPage,
        renderItem: (ver) => npmVersionItem(ver, tagsByVersion, canDelete),
        emptyText: t('npm.noVersions'),
        onPageChanged: (page: number) => {
            versionPage = page;
        }
    });

    return createProtocolSection(t('npm.versions'), [versionList], {
        subtitle: t('npm.versionCountLabel', {count: versions.length}),
        count: versions.length
    });
}

/** @returns Sorted distribution-tag summary when tags exist. */
function distTagsSection(): HTMLElement | null {
    const tags = Object.entries(packageDetails?.dist_tags || {})
        .sort(([left], [right]) => left.localeCompare(right, undefined, {sensitivity: 'base'}));
    if (tags.length === 0) return null;
    return createProtocolSection(t('npm.distTags'), [
        el('div', {class: 'npm-dist-tags'}, ...tags.map(([tag, version]) =>
            el('div', {class: 'npm-dist-tag'}, el('code', {}, tag), el('span', {}, version))
        ))
    ]);
}

/** @returns Unified team section with invitation and member permission controls. */
function teamSection(): HTMLElement {
    if (!packageDetails) return el('section');
    const canManage = Boolean(packageDetails.administrator || Number(packageDetails.package.permission_level) >= 3);
    const canOwn = Boolean(packageDetails.administrator || Number(packageDetails.package.permission_level) >= 4);
    const members = Array.isArray(packageDetails.members) ? packageDetails.members : [];

    return createProtocolTeamSection({
        title: t('npm.team'),
        subtitle: t('npm.teamHint'),
        count: Number(packageDetails.member_count || members.length),
        members: members.map(m => ({
            username: m.username,
            userId: m.user_id,
            level: Math.max(0, Math.min(4, Number(m.level) || 0)),
            addedAt: m.added_at
        })),
        levelLabel: (lvl) => permissionLabel(lvl),
        canManage,
        notice: packageDetails.package.mirrored
            ? t('npm.mirrorNoTeam')
            : (!canManage ? t('npm.teamRestricted') : null),
        editableLevels: (member) => {
            if (member.level === 4 && !canOwn) return [];
            const levels = [0, 1, 2, 3];
            if (canOwn) levels.push(4);
            return levels;
        },
        isProtected: (member) => member.level === 4 && !canOwn,
        protectedLabel: t('npm.owner'),
        protectedTitle: t('npm.ownerProtected'),
        onLevelChange: async (member, level) => {
            if (!packageDetails) return;
            try {
                await npmRequest(npmAPI(`owners/${encodeURIComponent(member.userId || member.username)}`,
                    packageDetails.package.name), {
                    method: 'PUT', headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({level})
                }, 'npm.teamUpdateFailed');
                showAlert(t('npm.memberUpdated', {name: member.username}), 'success');
                await refreshPackage();
            } catch (error) {
                showAlert(npmErrorMessage(error, 'npm.teamUpdateFailed'), 'error');
                await refreshPackage();
            }
        },
        onRemove: async (member) => {
            if (!packageDetails) return;
            if (!await showConfirm(t('npm.removeMemberConfirm', {name: member.username}), {danger: true})) return;
            try {
                await npmRequest(npmAPI(`owners/${encodeURIComponent(member.userId || member.username)}`,
                    packageDetails.package.name), {method: 'DELETE'}, 'npm.removeMemberFailed');
                showAlert(t('npm.memberRemoved', {name: member.username}), 'success');
                await refreshPackage();
            } catch (error) {
                showAlert(npmErrorMessage(error, 'npm.removeMemberFailed'), 'error');
            }
        },
        addedLabel: (date) => t('npm.addedAt', {date}),
        invite: canManage ? {
            levels: canOwn ? [0, 1, 2, 3, 4] : [0, 1, 2, 3],
            defaultLevel: 1,
            heading: t('npm.invite'),
            hint: t('npm.inviteMemberHint'),
            placeholder: t('npm.invitePlaceholder'),
            submitLabel: t('npm.invite'),
            suggestions: npmUserSuggestions,
            onSubmit: async (username, level) => {
                if (!packageDetails) return;
                try {
                    await npmRequest(npmAPI(`owners/${encodeURIComponent(username)}`,
                        packageDetails.package.name), {
                        method: 'POST', headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify({level})
                    }, 'npm.inviteFailed');
                    showAlert(t('npm.inviteSent', {name: username}), 'success');
                    await refreshPackage();
                } catch (error) {
                    return npmErrorMessage(error, 'npm.inviteFailed');
                }
            }
        } : null
    });
}

/**
 * Update inline validation state for npm invitation controls.
 * @param input - Optional username input.
 * @param errorNode - Optional error message element.
 * @param message - Optional error text.
 */
function setInviteValidation(input?: HTMLInputElement | null, errorNode?: HTMLElement | null, message = ''): void {
    if (input) {
        input.classList.toggle('is-invalid', Boolean(message));
        input.setAttribute('aria-invalid', message ? 'true' : 'false');
    }
    if (errorNode) {
        errorNode.textContent = message;
        errorNode.id = 'npm-invite-error';
        errorNode.hidden = !message;
    }
}

/** @returns Project metadata section when any fields exist. */
function projectMetadataSection(): HTMLElement | null {
    if (!packageDetails) return null;
    const project = packageDetails.project || {};
    const author = npmProjectPerson(project.author);
    const contributors = npmProjectPeople(project.contributors);
    const maintainers = npmProjectPeople(project.maintainers);
    const keywords = Array.isArray(project.keywords) && project.keywords.length
        ? el('div', {class: 'npm-keyword-list'}, ...project.keywords.map(keyword =>
            el('span', {class: 'npm-keyword'}, keyword)))
        : null;
    const links = [
        npmProjectLink(t('npm.homepage'), project.homepage, 'fileWeb'),
        npmProjectLink(t('npm.sourceRepository'), project.repository, 'fileCode'),
        npmProjectLink(t('npm.bugTracker'), project.bugs, 'alertCircle'),
        ...(Array.isArray(project.funding) ? project.funding.map((url, index) =>
            npmProjectLink(t('npm.fundingLink', {index: index + 1}), url, 'network')) : [])
    ].filter(Boolean) as HTMLAnchorElement[];
    const facts = [
        {label: t('npm.author'), value: author, wide: true},
        {label: t('npm.contributors'), value: contributors, wide: true},
        {label: t('npm.maintainers'), value: maintainers, wide: true},
        {label: t('npm.license'), value: project.license},
        {label: t('npm.nodeEngine'), value: project.node_engine, code: true},
        {label: t('npm.packageManager'), value: project.package_manager, code: true},
        {label: t('npm.keywords'), value: keywords, wide: true}
    ];
    if (!facts.some(fact => fact.value) && links.length === 0) return null;
    const section = createProtocolFactsSection(t('npm.projectInformation'), facts);
    if (links.length) section.appendChild(el('div', {class: 'npm-project-links'}, ...links));
    return section;
}

/** @returns Safely rendered published package README section. */
function readmeSection(): HTMLElement | null {
    if (!packageDetails) return null;
    const project = packageDetails.project || {};
    if (!project.readme) return null;
    return createProtocolReadmeSection(project.readme, {
        title: t('npm.readme')
    });
}

/** @returns Selected npm package sections following npmjs.com structure. */
function renderPackage(): HTMLElement[] {
    if (!packageDetails) return [];
    const pkg = packageDetails.package;
    const scope = packageScope(pkg.name);
    const source = pkg.mirrored ? t('npm.mirrorOrigin') : t('npm.localOrigin');
    const facts = createProtocolFactsSection(t('npm.packageInformation'), [
        {label: t('npm.packageName'), value: pkg.name, code: true, wide: true},
        {label: t('npm.repository'), value: pkg.repository, code: true},
        {label: t('npm.scope'), value: scope || t('npm.unscoped'), code: Boolean(scope)},
        {label: t('superTeam.projectOwner'), value: createSuperTeamPublicLink(pkg.super_team_prefix || '')},
        {label: t('npm.latestVersion'), value: pkg.latest_version || t('npm.noVersions'), code: true},
        {label: t('npm.versionCount'), value: pkg.version_count},
        {label: t('npm.distTagCount'), value: Object.keys(packageDetails.dist_tags || {}).length},
        {label: t('npm.memberCountLabel'), value: Number(packageDetails.member_count || 0)},
        {label: t('npm.publisher'), value: pkg.publisher ? createUserIdentity(pkg.publisher) : t('common.unknown')},
        {label: t('npm.visibility'), value: pkg.private ? t('npm.private') : t('npm.public')},
        {label: t('npm.origin'), value: source},
        {
            label: t('npm.publishStatus'),
            value: pkg.publish_enabled ? t('npm.publishEnabled') : t('npm.publishDisabled')
        },
        {label: t('npm.created'), value: formatRepositoryTimestamp(pkg.created_at)},
        {label: t('npm.updated'), value: formatRepositoryTimestamp(pkg.updated_at)},
        {
            label: t('npm.permission'), value: packageDetails.administrator ? t('npm.administrator') :
                packageDetails.member ? permissionLabel(pkg.permission_level ?? 0) : t('npm.publicAccess'), wide: true
        }
    ]);
    const readme = readmeSection();
    const project = projectMetadataSection();
    const canManageTeam = !pkg.mirrored && !pkg.deprecated &&
        Boolean(packageDetails.administrator || Number(pkg.permission_level) >= 3);
    const detail = createPackageDetailTabs({
        id: 'npm-package-detail', active: npmPackageView,
        tabs: [
            {
                id: 'overview', label: t('npm.packageInformation'),
                content: [createProtocolSplitLayout(
                    readme ? [readme] : [],
                    [registryCommands(pkg.name), facts, project].filter(Boolean) as HTMLElement[]
                )]
            },
            {id: 'versions', label: t('npm.versions'), content: [distTagsSection(), versionsSection()].filter(Boolean) as HTMLElement[]},
            {
                id: 'team',
                label: t('npm.team'),
                content: [canManageTeam ? teamSection() : null].filter(Boolean) as HTMLElement[]
            },
        ],
        onChange: (value: string) => {
            npmPackageView = value;
        },
    });
    return [
        packageHero(pkg),
        pkg.deprecated ? createPackageDeprecationNotice() : null,
        createResourceLockNotices((pkg.locks || []) as any[]),
        detail
    ].filter(Boolean) as HTMLElement[];
}

/** @returns Completion of a selected-package refresh. */
async function refreshPackage(): Promise<void> {
    if (!packageDetails?.package?.name || view?.hidden || versionPackage !== packageDetails.package.name) return;
    const sequence = ++loadSequence;
    const payload = await npmRequest<NPMPackageDetails>(npmAPI('packages', packageDetails.package.name), {}, 'npm.loadFailed');
    if (sequence !== loadSequence || !view) return;
    packageDetails = payload;
    await replaceRepositoryView(view, renderPackage(), {duration: 280});
}

/**
 * Apply one package metadata or lifecycle change.
 * @param change - Single-setting mutation payload.
 * @param successKey - Success translation key.
 * @returns Whether the mutation and refresh succeeded.
 */
async function mutatePackage(change: Record<string, any>, successKey: string): Promise<boolean> {
    if (!packageDetails) return false;
    try {
        await npmRequest(npmAPI('packages', packageDetails.package.name), {
            method: 'PUT', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(change)
        });
        showAlert(t(successKey), 'success');
        await refreshPackage();
        return true;
    } catch (error) {
        showAlert(npmErrorMessage(error, 'npm.operationFailed'), 'error');
        return false;
    }
}

/** Open the package-description editor. */
function showDescriptionDialog(): void {
    if (!packageDetails) return;
    const textarea = el('textarea', {
        maxlength: '4000', rows: '5', value: packageDetails.package.description || ''
    }) as HTMLTextAreaElement;
    RenopDialog.show({
        id: 'npm-description-dialog', icon: 'edit', title: t('npm.editDescription'),
        form: {
            id: 'npm-description-form', onSubmit: async (event: SubmitEvent, dialog: any) => {
                event.preventDefault();
                if (await mutatePackage({description: textarea.value}, 'npm.descriptionUpdated')) dialog.close(true);
            }
        },
        body: el('div', {class: 'npm-dialog-fields'}, el('label', {}, el('span', {}, t('npm.description')), textarea)),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: any) => dialog.close(false)
            },
            {text: t('common.save'), className: 'action-btn primary-btn', type: 'submit'}
        ]
    });
}

/**
 * Confirm and unpublish one immutable version.
 * @param version - Semantic version to tombstone.
 */
async function deleteVersion(version: string): Promise<void> {
    if (!packageDetails) return;
    if (!await showConfirm(t('npm.deleteVersionConfirm', {version}), {danger: true})) return;
    try {
        await npmRequest(`${npmAPI('versions', packageDetails.package.name)}&version=${encodeURIComponent(version)}`,
            {method: 'DELETE'}, 'npm.deleteVersionFailed');
        showAlert(t('npm.versionDeleted'), 'success');
        await refreshPackage();
    } catch (error) {
        showAlert(npmErrorMessage(error, 'npm.deleteVersionFailed'), 'error');
    }
}

/** @returns Completion of a confirmed package deletion. */
async function deletePackage(): Promise<void> {
    if (!packageDetails) return;
    const name = packageDetails.package.name;
    if (!await showConfirm(t('npm.deletePackageConfirm', {name}), {danger: true})) return;
    try {
        await npmRequest(npmAPI('packages', name), {method: 'DELETE'}, 'npm.deletePackageFailed');
        showAlert(t('npm.packageDeleted'), 'success');
        activeNavigate?.(`/${encodeURIComponent(activeRepository)}`);
    } catch (error) {
        showAlert(npmErrorMessage(error, 'npm.deletePackageFailed'), 'error');
    }
}

/**
 * Load and animate the npm repository overview.
 * @param sequence - Active route-load sequence.
 */
async function loadOverview(sequence: number): Promise<void> {
    if (!view) return;
    packageDetails = null;
    versionPackage = '';
    setRepositoryViewBusy(view, true);
    if (!view.firstElementChild) view.replaceChildren(createProtocolLoading());
    try {
        await loadCatalog(sequence);
        if (sequence === loadSequence && view) await replaceRepositoryView(view, renderCatalog(), {duration: 300});
    } catch (error) {
        if (sequence === loadSequence && view) view.replaceChildren(createProtocolError({
            title: t('npm.pageUnavailable'),
            message: npmErrorMessage(error, 'npm.loadFailed')
        }));
    } finally {
        if (sequence === loadSequence && view) setRepositoryViewBusy(view, false);
    }
}

/**
 * Load and animate one npm package page.
 * @param packageName - Canonical package name.
 * @param sequence - Active route-load sequence.
 */
async function loadPackage(packageName: string, sequence: number): Promise<void> {
    if (!view) return;
    setRepositoryViewBusy(view, true);
    if (!view.firstElementChild) view.replaceChildren(createProtocolLoading());
    try {
        if (versionPackage !== packageName) {
            versionPackage = packageName;
            versionPage = 0;
            npmPackageView = 'overview';
        }
        const payload = await npmRequest<NPMPackageDetails>(npmAPI('packages', packageName), {}, 'npm.loadFailed');
        if (sequence !== loadSequence || !view) return;
        packageDetails = payload;
        await replaceRepositoryView(view, renderPackage(), {duration: 300});
    } catch (error) {
        if (sequence === loadSequence && view) view.replaceChildren(createProtocolError({
            title: t('npm.pageUnavailable'),
            message: npmErrorMessage(error, 'npm.loadFailed'),
            backButton: createProtocolBackLink({
                path: `/${encodeURIComponent(activeRepository)}`,
                label: t('npm.backToPackages'),
                navigate: activeNavigate || undefined
            })
        }));
    } finally {
        if (sequence === loadSequence && view) setRepositoryViewBusy(view, false);
    }
}

/**
 * Render an npm repository root or package subpage.
 * @param path - Application path.
 * @param repoDetails - Repository metadata.
 * @param navigate - SPA navigation callback.
 */
export async function renderNPMRepository(path: string, repoDetails: any, navigate: (path: string) => void): Promise<void> {
    const container = ensureNPMView();
    container.hidden = false;
    activeNavigate = navigate;
    const parts = String(path || '').split('/').filter(Boolean);
    activeRepository = decodeURIComponent(parts[0] || repoDetails?.name || '');
    const sequence = ++loadSequence;
    if (parts[1] === 'packages' && parts.length >= 3) {
        let packageName = parts.slice(2).map(part => {
            try {
                return decodeURIComponent(part);
            } catch {
                return part;
            }
        }).join('/');
        packageName = packageName.replace(/^%40/i, '@');
        await loadPackage(packageName, sequence);
        return;
    }
    await loadOverview(sequence);
}

window.addEventListener('languageChanged', () => {
    if (!view || view.hidden) return;
    void (packageDetails?.package ? replaceRepositoryView(view, renderPackage(), {duration: 220}) :
        replaceRepositoryView(view, renderCatalog(), {duration: 220}));
});
