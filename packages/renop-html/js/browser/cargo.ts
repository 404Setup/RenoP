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
import {el, retriggerClass} from '@renop/ui/dom';
import {morphElementHeight} from '@renop/ui/height-anim';
import {apiRequest} from '../api.ts';
import {cachedIsLoggedIn} from '../auth.ts';
import {showAlert, showConfirm} from '../alert.ts';
import {createIcon, createUserIdentity} from '../components.ts';
import {t} from '../i18n.ts';
import {safeMarkdownURL} from '../markdown.ts';
// Renders safe Markdown using the repository-markdown layout
import {openSuperTeamTransferDialog} from '../tickets.ts';
import {getRepositoryFormat} from '../repository-formats.ts';
import {caughtErrorMessage, localizedResponseError} from '../response-errors.ts';
import {createPackageDetailTabs} from './package-detail-tabs.ts';
import {decodePathSegment, encodePathSegment, formatBytes} from './utils.ts';
import {resolveUserDisplayName} from '../user-profiles.ts';
import {createSuperTeamPublicLink} from '../profile-links.ts';
import {
    createDeprecatePackageButton,
    createPackageDeprecationBadge,
    createPackageDeprecationNotice
} from '../package-deprecation.js';
import {hideRepositoryView, replaceRepositoryView, setRepositoryViewBusy} from './repository-view.ts';
import {
    createProtocolBackLink,
    createProtocolCatalogSection,
    createProtocolCodeField,
    createProtocolCommandSection,
    createProtocolEmpty,
    createProtocolError,
    createProtocolHero,
    createProtocolLoading,
    createProtocolMetaChip,
    createProtocolMetaItem,
    createProtocolMirrorBadge,
    createProtocolProjectLinks,
    createProtocolReadmeSection,
    createProtocolSplitLayout,
    createProtocolStateBadge,
    createProtocolTeamSection,
    createProtocolUserMeta,
    createProtocolVersionRow,
    formatRepositoryTimestamp,
    ProtocolCommandSection
} from './protocol-ui.ts';
import {RepositoryUserSuggestions} from './user-suggestions.ts';
import {
    createResourceLockButton,
    createResourceLockNotices,
    ResourceLock,
    resourceReadLocked,
    resourceWriteLocked
} from '../resource-locks.ts';

import {CargoPackageDetails, CargoPackageSummary, CargoPackageVersion} from './cargo/types.ts';
import {openCargoDocUploadDialog} from './cargo/doc-dialog.ts';
import {buildCargoInspectionSection as buildModularCargoInspectionSection} from './cargo/inspection.ts';

export * from './cargo/types.ts';

const cargoRepositoryIcon = getRepositoryFormat('cargo').icon;

/** Bind a lock dialog to the exact package and repository shown when it opens. */
function cargoResourceLockButton(packageRecord: CargoPackageSummary, version: CargoPackageVersion | null = null): HTMLElement {
    const endpoint = cargoAPIPath('crates', packageRecord.name, 'locks');
    const repository = activeRepository;
    return createResourceLockButton({
        locks: (version?.locks || packageRecord.locks || []) as ResourceLock[],
        inheritedLocks: (version ? packageRecord.locks || [] : []) as ResourceLock[],
        name: version ? `${packageRecord.name} ${version.version}` : packageRecord.name,
        request: (mode: string, reason: string, reasonText: string) => apiRequest(endpoint, {
            method: mode ? 'PUT' : 'DELETE', headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({version: version?.version || '', mode, reason, reason_text: reasonText})
        }),
        onSuccess: () => {
            if (activeRepository === repository && activePackageDetails?.package?.name === packageRecord.name) {
                return refreshCargoPackagePage();
            }
        }
    });
}

const CARGO_CATALOG_PAGE_SIZE = 50;
const CARGO_VERSION_PAGE_SIZE = 5;
let cargoLoadSequence = 0;
let activeRepository = '';
let activeAdministrator = false;
let activePackageDetails: CargoPackageDetails | null = null;
let activePackageList: CargoPackageSummary[] = [];
let activePublicPackageNames = new Set<string>();
let activePublicPackageTotal = 0;
let activeCatalogPage = 1;
let activeVersionListPage = 1;
let activeNavigate: ((path: string) => void) | null = null;
let activeView: HTMLElement | null = null;
let activeRouteKind = '';
let activeSelectedVersion = '';
let activePackageTab = 'dependencies';
let activeCargoDetailView = 'overview';
let activeCommandFormat = 'cargo-add';
let activePackageHeroUpdater: ((animate?: boolean) => void) | null = null;
let activeCommandsUpdater: ((animate?: boolean) => void) | null = null;
let activeFactsUpdater: ((animate?: boolean) => void) | null = null;
let activeInspectionUpdater: ((animate?: boolean) => void) | null = null;
let activeVersionsUpdater: ((animate?: boolean) => void) | null = null;
let activeVersionsObserver: ResizeObserver | null = null;
let listenersInitialized = false;

/**
 * Search users for the active Cargo package invitation form.
 * @param query - Username prefix.
 * @returns Bounded username results.
 */
async function searchCargoInvitationUsers(query: string): Promise<string[]> {
    if (!activePackageDetails?.package) return [];
    const payload = await cargoRequest<{ users?: string[] }>(
        `${cargoAPIPath('crates', activePackageDetails.package.name, 'users')}?q=${encodeURIComponent(query)}`
    );
    return Array.isArray(payload?.users) ? payload.users : [];
}

const cargoUserSuggestions = new RepositoryUserSuggestions({
    id: 'cargo-invite-suggestions',
    searchDelay: 160,
    closeDelay: 180,
    fetchUsers: searchCargoInvitationUsers,
    onError: (error: unknown) => console.error('Failed to search Cargo invitation users', error)
});

/**
 * Perform a same-origin Cargo registry API request and decode optional JSON.
 * @param path - Absolute repository API path.
 * @param options - Fetch options.
 * @param fallbackKey - Localized request-failure fallback.
 * @returns Decoded response payload.
 */
async function cargoRequest<T = any>(path: string, options: RequestInit = {}, fallbackKey = 'cargo.operationFailed'): Promise<T> {
    const response = await apiRequest(path, options, {logoutOnForbidden: false});
    if (!response.ok) throw await localizedResponseError(response, fallbackKey);
    if (response.status === 204) return null as T;
    const contentType = response.headers.get('content-type') || '';
    return contentType.includes('application/json') ? response.json() : null as T;
}

/**
 * Build a repository-owned Cargo API path with encoded path segments.
 * @param segments - API path segments after `/api/v1`.
 * @returns Encoded Cargo API path.
 */
function cargoAPIPath(...segments: string[]): string {
    const suffix = segments.map(encodeURIComponent).join('/');
    return `/${encodeURIComponent(activeRepository)}/api/v1/${suffix}`;
}

/**
 * Build the browser route for a Cargo package-management subpage.
 * @param packageName - Optional Cargo package name.
 * @returns Encoded application route.
 */
function cargoPagePath(packageName = ''): string {
    const base = `/${encodeURIComponent(activeRepository)}/packages`;
    return packageName ? `${base}/${encodeURIComponent(packageName)}` : base;
}

/**
 * Normalize Cargo package spelling for catalog merges (`-` and `_` are equivalent).
 * @param value - Package name candidate.
 * @returns Normalized package key.
 */
function normalizeCargoPackageName(value: unknown): string {
    return String(value || '').trim().toLowerCase().replaceAll('_', '-');
}

/**
 * Return a localized Cargo permission label.
 * @param level - Permission level 1 through 3.
 * @returns Permission label.
 */
function cargoPermissionLabel(level: number | string): string {
    return t(`cargo.permissionL${Number(level)}`);
}

/**
 * Format a Cargo metadata timestamp in the current locale.
 * @param value - Unix milliseconds.
 * @returns Localized date.
 */
function cargoDate(value?: number | string): string {
    return formatRepositoryTimestamp(value, {dateOnly: true, fallback: t('common.unknown')});
}

/**
 * Navigate within the repository browser without reloading the document.
 * @param event - Link click event.
 */
function handleCargoRouteLink(event: MouseEvent): void {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
        return;
    }
    event.preventDefault();
    const anchor = event.currentTarget as HTMLAnchorElement | null;
    if (typeof activeNavigate === 'function' && anchor?.href) {
        activeNavigate(new URL(anchor.href).pathname);
    }
}

/**
 * Build the Cargo repository overview header following public registry standards.
 * @returns Page hero.
 */
function buildCargoOverviewHero(): HTMLElement {
    return createProtocolHero({
        kicker: 'Cargo',
        icon: cargoRepositoryIcon,
        title: t('cargo.registryTitle'),
        description: t('cargo.registrySubtitle'),
        hint: t('cargo.searchHint')
    });
}

/**
 * Return the complete visible catalog count, including managed archived packages.
 * @returns Visible package count.
 */
function cargoCatalogCount(): number {
    const managedOnlyCount = activePackageList.reduce((count, packageRecord) => {
        const key = normalizeCargoPackageName(packageRecord?.name);
        return count + (key && packageRecord?.archived === true && !activePublicPackageNames.has(key) ? 1 : 0);
    }, 0);
    return activePublicPackageTotal + managedOnlyCount;
}

/**
 * Build the public Cargo package catalog using unified protocol catalog components.
 * @returns Package-catalog section.
 */
function buildCargoCatalogSection(): HTMLElement {
    const items = activePackageList.map(pkg => ({
        name: pkg.name,
        href: cargoPagePath(pkg.name),
        description: pkg.description || t('cargo.noDescription'),
        version: pkg.max_version,
        icon: 'filePackage',
        badges: [
            pkg.archived ? createProtocolStateBadge(t('cargo.archived'), 'archived') : null,
            pkg.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null,
            Number(pkg.permission_level) > 0 ? createProtocolStateBadge(`L${Number(pkg.permission_level)}`, 'permission') : null
        ],
        meta: []
    }));

    return createProtocolCatalogSection({
        title: t('cargo.packageCatalog'),
        subtitle: t('cargo.packageCatalogSubtitle'),
        items,
        total: cargoCatalogCount(),
        navigate: activeNavigate,
        emptyText: t('cargo.noPackages'),
        emptyIcon: cargoRepositoryIcon,
        loadMore: activePublicPackageNames.size < activePublicPackageTotal ? {
            label: t('cargo.loadMorePackages'),
            onClick: async () => {
                await loadMoreCargoPackages();
            }
        } : null
    });
}

/** Render the Cargo repository overview from cached package state. */
function renderCargoOverview(): void {
    if (!activeView) return;
    cargoUserSuggestions.detach();
    activePackageDetails = null;
    activeRouteKind = 'overview';
    activeView.replaceChildren(buildCargoOverviewHero(), buildCargoCatalogSection());
}

/**
 * Return the active selected version record or default to the newest non-yanked version.
 * @returns Active version record.
 */
function getSelectedVersion(): CargoPackageVersion | null {
    const versions = Array.isArray(activePackageDetails?.versions) ? activePackageDetails.versions : [];
    if (!versions.length) return null;
    if (activeSelectedVersion) {
        const found = versions.find(v => v.version === activeSelectedVersion);
        if (found && found.review_status !== 'pending') return found;
    }
    const defaultVer = versions.find(v => v.review_status !== 'pending' && !v.yanked) ||
        versions.find(v => v.review_status !== 'pending') || null;
    activeSelectedVersion = defaultVer?.version || '';
    return defaultVer;
}

/**
 * Build the interactive tool commands snippet section following crates.io conventions.
 * @param packageName - Package name.
 * @returns Commands section.
 */
function buildCargoCommandsSection(packageName: string): HTMLElement {
    function computeSnippet(fmt: string): string {
        const activeVersion = getSelectedVersion();
        const version = activeVersion?.version || '1.0.0';
        const versions = Array.isArray(activePackageDetails?.versions) ? activePackageDetails.versions : [];
        const isLatest = versions.length > 0 && versions[0]?.version === version;

        switch (fmt) {
            case 'cargo-toml':
                return `[dependencies]\n${packageName} = { version = "${version}", registry = "${activeRepository}" }`;
            case 'cargo-install':
                return isLatest
                    ? `cargo install ${packageName} --registry ${activeRepository}`
                    : `cargo install ${packageName} --version ${version} --registry ${activeRepository}`;
            case 'cargo-add':
            default:
                return isLatest
                    ? `cargo add ${packageName} --registry ${activeRepository}`
                    : `cargo add ${packageName}@${version} --registry ${activeRepository}`;
        }
    }

    const commandSection: ProtocolCommandSection = createProtocolCommandSection({
        title: t('cargo.installAndUse'),
        subtitle: t('cargo.toolCommands'),
        active: activeCommandFormat,
        onChange: (id) => {
            activeCommandFormat = id;
        },
        tabs: [
            {id: 'cargo-add', label: t('cargo.commandCargoAdd'), command: () => computeSnippet('cargo-add')},
            {id: 'cargo-toml', label: t('cargo.commandCargoToml'), command: () => computeSnippet('cargo-toml')},
            {id: 'cargo-install', label: t('cargo.commandCargoInstall'), command: () => computeSnippet('cargo-install')}
        ]
    });

    activeCommandsUpdater = (animate = true) => {
        commandSection.refresh(animate);
    };

    return commandSection;
}

/**
 * Build the metadata facts grid for the active version with in-place updates.
 * @returns Facts section.
 */
function buildCargoVersionFactsSection(): HTMLElement {
    const section = el('section', {class: 'protocol-page-section protocol-facts-section'},
        el('div', {class: 'protocol-section-header'},
            el('div', {class: 'protocol-section-header-left'},
                el('h3', {class: 'protocol-section-title'}, t('cargo.packageDetails'))
            )
        )
    );

    const grid = el('div', {class: 'protocol-facts-grid'});
    section.appendChild(grid);

    function updateFacts(): void {
        const activeVersion = getSelectedVersion();
        const packageRecord = activePackageDetails?.package;
        const permissionLevel = Number(packageRecord?.permission_level);
        const accessLabel = activeAdministrator
            ? t('cargo.administratorAccess')
            : permissionLevel > 0 ? cargoPermissionLabel(permissionLevel) : t('cargo.readOnlyAccess');

        const licenseVal = activeVersion?.license || t('cargo.unspecified');
        const msrvVal = activeVersion?.rust_version || t('cargo.unspecified');
        const sizeVal = activeVersion?.size && Number(activeVersion.size) > 0 ? formatBytes(Number(activeVersion.size)) : t('common.unknown');
        const pubDate = activeVersion?.created_at ? cargoDate(activeVersion.created_at) : cargoDate(packageRecord?.updated_at);
        const publisher = activeVersion?.publisher || '';

        const items: HTMLElement[] = [
            el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.license')),
                el('span', {class: 'protocol-fact-value'}, licenseVal)
            ),
            el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.msrv')),
                el('span', {class: 'protocol-fact-value'}, msrvVal)
            ),
            el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.crateSize')),
                el('span', {class: 'protocol-fact-value'}, sizeVal)
            ),
            el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.published')),
                el('span', {class: 'protocol-fact-value'}, pubDate)
            ),
            el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.publisher')),
                el('span', {class: 'protocol-fact-value'},
                    publisher ? createUserIdentity(publisher) : t('common.unknown')
                )
            ),
            el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.readOnlyAccess')),
                el('span', {class: 'protocol-fact-value'}, accessLabel)
            )
        ];

        if (packageRecord?.super_team_prefix) {
            items.push(el('div', {class: 'protocol-fact'},
                el('span', {class: 'protocol-fact-label'}, t('superTeam.projectOwner')),
                el('span', {class: 'protocol-fact-value'}, createSuperTeamPublicLink(packageRecord.super_team_prefix))
            ));
        }

        if (activeVersion?.checksum) {
            items.push(el('div', {class: 'protocol-fact is-wide'},
                el('span', {class: 'protocol-fact-label'}, t('cargo.checksum')),
                createProtocolCodeField(String(activeVersion.checksum), {label: t('cargo.copyChecksum')})
            ));
        }

        grid.replaceChildren(...items);
    }

    updateFacts();
    activeFactsUpdater = updateFacts;

    return section;
}

/**
 * Build the dependencies and features breakdown tabs section with in-place switching.
 * @returns Inspection section.
 */
function buildCargoInspectionSection(): HTMLElement {
    return buildModularCargoInspectionSection({
        getSelectedVersion,
        getActivePackageTab: () => activePackageTab,
        setActivePackageTab: (tab: string) => {
            activePackageTab = tab;
        },
        cargoPagePath,
        handleCargoRouteLink,
        onUpdaterReady: (updater) => {
            activeInspectionUpdater = updater;
        }
    });
}

/**
 * Build the version list with selection, pagination, and L2/L3 operations.
 * @returns Version section.
 */
function buildCargoVersionsSection(): HTMLElement {
    if (!activePackageDetails) return el('section');
    const packageRecord = activePackageDetails.package;
    const canManageVersions = !packageRecord.deprecated &&
        Boolean(activeAdministrator || Number(packageRecord.permission_level) >= 2);
    const versions = Array.isArray(activePackageDetails.versions) ? activePackageDetails.versions : [];

    const section = el('section', {class: 'protocol-page-section cargo-versions-section'},
        el('div', {class: 'protocol-section-header'},
            el('div', {class: 'protocol-section-header-left'},
                el('h3', {class: 'protocol-section-title'}, t('cargo.versions')),
                el('span', {class: 'protocol-section-count'}, String(versions.length)),
                el('p', {class: 'protocol-section-subtitle'}, t('cargo.packageCatalogSubtitle'))
            )
        )
    );

    if (versions.length === 0) {
        section.appendChild(createProtocolEmpty({text: t('cargo.noVersions')}));
        return section;
    }

    const listWrap = el('div', {class: 'cargo-version-list-wrap'});
    const list = el('div', {class: 'protocol-version-list'});
    listWrap.appendChild(list);
    section.appendChild(listWrap);

    const paginationWrap = el('div', {class: 'protocol-pager'});
    section.appendChild(paginationWrap);

    let versionRows: { row: HTMLElement; version: string }[] = [];

    function updateVersionSelection(): void {
        const curVer = getSelectedVersion();
        for (const item of versionRows) {
            const isSelected = Boolean(curVer && item.version === curVer.version);
            item.row.classList.toggle('is-selected', isSelected);
        }
    }

    function renderVersionPage(animate = false): void {
        const totalPages = Math.ceil(versions.length / CARGO_VERSION_PAGE_SIZE) || 1;
        if (activeVersionListPage > totalPages) activeVersionListPage = totalPages;
        if (activeVersionListPage < 1) activeVersionListPage = 1;

        const startIdx = (activeVersionListPage - 1) * CARGO_VERSION_PAGE_SIZE;
        const pageVersions = versions.slice(startIdx, startIdx + CARGO_VERSION_PAGE_SIZE);

        versionRows = [];
        const nextRows: HTMLElement[] = [];

        for (const version of pageVersions) {
            const pendingReview = version.review_status === 'pending';
            const actions: HTMLElement[] = [];

            actions.push(createTicketReportButton({
                format: 'cargo', repository: activeRepository,
                name: packageRecord.name, version: version.version
            }, Boolean(pendingReview || packageRecord.mirrored || version.mirrored ||
                Number(packageRecord.permission_level) >= 4 || resourceReadLocked(packageRecord, version))));

            if (version.has_docs === true && !resourceReadLocked(packageRecord, version)) {
                const docLink = el('a', {
                    class: 'pill-btn pill-btn--soft pill-btn--sm',
                    href: `/cargodoc/${encodePathSegment(activeRepository)}/${encodePathSegment(packageRecord.name)}/${encodePathSegment(version.version)}/`,
                    target: '_blank', rel: 'noopener noreferrer'
                }, createIcon('docs'), el('span', {}, t('cargo.viewDocs')));
                actions.push(docLink);
            }

            if (canManageVersions && !pendingReview && !resourceWriteLocked(packageRecord, version)) {
                const restoreLocked = Boolean(version.yanked && (
                    (version.admin_yanked && !activeAdministrator) || packageRecord.archived
                ));
                if (!version.has_docs) {
                    actions.push(el('button', {
                        type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
                        'data-cargo-action': 'upload-docs',
                        'data-cargo-version': String(version.version || '')
                    }, createIcon('upload'), el('span', {}, t('cargo.uploadDocs'))));
                }
                if (version.has_docs === true) {
                    actions.push(el('button', {
                        type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
                        'data-cargo-action': 'delete-docs',
                        'data-cargo-version': String(version.version || '')
                    }, t('cargo.deleteDocs')));
                }
                actions.push(el('button', {
                    type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
                    'data-cargo-action': version.yanked ? 'unyank-version' : 'yank-version',
                    'data-cargo-version': String(version.version || ''), disabled: restoreLocked
                }, version.yanked ? t('cargo.restoreVersion') : t('cargo.yankVersion')));
                actions.push(el('button', {
                    type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm',
                    'data-cargo-action': 'delete-version', 'data-cargo-version': String(version.version || '')
                }, t('common.delete')));
            }
            if (activePackageDetails?.moderator && !pendingReview) {
                actions.push(cargoResourceLockButton(packageRecord, version));
            }

            const badges = [
                version.yanked ? createProtocolStateBadge(t('cargo.yanked'), 'yanked') : null,
                version.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null,
                pendingReview ? createProtocolStateBadge(t('cargo.reviewPending'), 'pending') : null
            ];

            const summary = [
                version.publisher ? createProtocolUserMeta(t('cargo.publisher'), version.publisher) : null,
                version.size ? createProtocolMetaChip({
                    icon: 'storage',
                    value: formatBytes(Number(version.size))
                }) : null,
                version.created_at ? createProtocolMetaChip({
                    icon: 'clock',
                    value: cargoDate(version.created_at)
                }) : null
            ];

            const notices = version.locks ? [createResourceLockNotices(version.locks as any[])] : [];

            const isSelected = activeSelectedVersion === version.version;
            const row = createProtocolVersionRow({
                title: version.version,
                selected: isSelected,
                muted: version.yanked,
                badges,
                summary,
                actions,
                notices,
                className: 'is-clickable'
            });

            row.addEventListener('click', (event: MouseEvent) => {
                const target = event.target as HTMLElement | null;
                if (target?.closest('button, a, input, select')) return;
                if (pendingReview) return;
                if (activeSelectedVersion === version.version) return;
                activeSelectedVersion = version.version;
                updateVersionSelection();
                activePackageHeroUpdater?.(true);
                activeCommandsUpdater?.(true);
                activeFactsUpdater?.(true);
                activeInspectionUpdater?.(true);
            });

            versionRows.push({row, version: version.version});
            nextRows.push(row);
        }

        const mutateDOM = () => {
            list.replaceChildren(...nextRows);
            updateVersionSelection();
            if (totalPages > 1) {
                const prevBtn = el('button', {
                    type: 'button',
                    class: 'protocol-pager-btn',
                    disabled: activeVersionListPage <= 1,
                    title: t('common.prev'),
                    'aria-label': t('common.prev')
                }, createIcon('chevronLeft')) as HTMLButtonElement;
                prevBtn.addEventListener('click', () => {
                    if (activeVersionListPage > 1) {
                        activeVersionListPage--;
                        renderVersionPage(true);
                    }
                });

                const pageInfo = el('span', {class: 'protocol-pager-info'}, `${activeVersionListPage} / ${totalPages}`);

                const nextBtn = el('button', {
                    type: 'button',
                    class: 'protocol-pager-btn',
                    disabled: activeVersionListPage >= totalPages,
                    title: t('common.next'),
                    'aria-label': t('common.next')
                }, createIcon('chevronRight')) as HTMLButtonElement;
                nextBtn.addEventListener('click', () => {
                    if (activeVersionListPage < totalPages) {
                        activeVersionListPage++;
                        renderVersionPage(true);
                    }
                });

                paginationWrap.hidden = false;
                paginationWrap.replaceChildren(prevBtn, pageInfo, nextBtn);
            } else {
                paginationWrap.hidden = true;
                paginationWrap.replaceChildren();
            }
        };

        if (animate) {
            morphElementHeight(listWrap, mutateDOM, {duration: 200});
        } else {
            mutateDOM();
        }
    }

    if (activeVersionsObserver) {
        activeVersionsObserver.disconnect();
        activeVersionsObserver = null;
    }
    if (typeof ResizeObserver !== 'undefined') {
        activeVersionsObserver = new ResizeObserver(() => {
            updateVersionSelection();
        });
        activeVersionsObserver.observe(list);
    }

    renderVersionPage(false);
    activeVersionsUpdater = () => {
        updateVersionSelection();
    };

    return section;
}

/**
 * Build the package team section using unified protocol team management.
 * @param animate - Animate rows after a server-side update.
 * @returns Team section.
 */
function buildCargoTeamSection(animate = false): HTMLElement {
    if (!activePackageDetails) return el('section');
    const packageRecord = activePackageDetails.package;
    const canManageTeam = !packageRecord.deprecated && !resourceWriteLocked(packageRecord) &&
        Boolean(activeAdministrator || Number(packageRecord.permission_level) >= 3);
    const members = (activePackageDetails.members || []).map(m => ({
        username: String(m.login || ''),
        userId: String(m.user_id || ''),
        level: Number(m.level),
        addedAt: m.added_at
    }));

    const canTransferOwnership = activeAdministrator ||
        Number(packageRecord.permission_level) === 4;
    const editableLevels = canTransferOwnership ? [1, 2, 3, 4] : [1, 2, 3];

    return createProtocolTeamSection({
        title: t('cargo.team'),
        members,
        canManage: canManageTeam,
        levelLabel: (lvl) => `L${lvl} — ${cargoPermissionLabel(lvl)}`,
        editableLevels: (m) => m.level === 4 ? [] : editableLevels,
        isProtected: (m) => m.level === 4 && !canTransferOwnership,
        protectedLabel: cargoPermissionLabel(4),
        onLevelChange: async (member, level) => {
            await updateCargoMemberLevel(member.username, member.userId || '', level);
        },
        onRemove: async (member) => {
            await removeCargoMember(packageRecord.name, member.username, member.userId || '');
        },
        invite: canManageTeam ? {
            levels: [1, 2, 3, 4],
            defaultLevel: 1,
            heading: t('cargo.inviteMember'),
            hint: t('cargo.inviteMemberHint'),
            placeholder: t('cargo.inviteUsernamePlaceholder'),
            submitLabel: t('cargo.sendInvite'),
            suggestions: cargoUserSuggestions,
            onSubmit: async (username, level) => {
                try {
                    await cargoRequest(
                        cargoAPIPath('crates', packageRecord.name, 'owners'),
                        {
                            method: 'PUT',
                            headers: {'Content-Type': 'application/json'},
                            body: JSON.stringify({users: [username], level})
                        },
                        'cargo.inviteFailed'
                    );
                    showAlert(t('cargo.inviteSent', {name: username}), 'success');
                    await refreshCargoPackagePage();
                } catch (error) {
                    return caughtErrorMessage(error, 'cargo.inviteFailed');
                }
            }
        } : null,
        animate
    });
}

/**
 * Build the package page hero header and authorized actions following crates.io.
 * @returns Page header element.
 */
function buildCargoPackageHero(): HTMLElement {
    const packageRecord = activePackageDetails?.package;
    const packageName = String(packageRecord?.name || '');
    const activeVersion = getSelectedVersion();

    const backButton = createProtocolBackLink({
        path: cargoPagePath(),
        label: t('cargo.backToPackages'),
        navigate: activeNavigate || undefined
    });

    const badges = [
        packageRecord?.archived ? createProtocolStateBadge(t('cargo.archived'), 'archived') : null,
        activeVersion?.yanked ? createProtocolStateBadge(t('cargo.yanked'), 'yanked') : null,
        packageRecord?.deprecated ? createPackageDeprecationBadge() : null,
        packageRecord?.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
    ].filter(Boolean) as HTMLElement[];

    const actions: HTMLElement[] = [];
    if (packageRecord) {
        actions.push(createTicketReportButton({format: 'cargo', repository: activeRepository, name: packageName},
            Boolean(packageRecord.mirrored || Number(packageRecord.permission_level) >= 4 || resourceReadLocked(packageRecord))));
    }

    const downloadBtn = el('a', {class: 'pill-btn pill-btn--primary pill-btn--sm'}) as HTMLAnchorElement;
    const downloadIcon = createIcon('download');
    const downloadLabel = el('span', {});
    downloadBtn.append(downloadIcon, downloadLabel);

    function updateDownloadBtn(curVer: CargoPackageVersion | null): void {
        if (!curVer?.version || !packageRecord || resourceReadLocked(packageRecord, curVer)) {
            downloadBtn.hidden = true;
            return;
        }
        downloadBtn.hidden = false;
        downloadBtn.href = `/${encodePathSegment(activeRepository)}/api/v1/crates/${encodePathSegment(packageName)}/${encodePathSegment(curVer.version)}/download`;
        downloadBtn.download = `${packageName}-${curVer.version}.crate`;
        downloadLabel.textContent = curVer.size && Number(curVer.size) > 0
            ? `${t('cargo.downloadCrate')} (${formatBytes(Number(curVer.size))})`
            : t('cargo.downloadCrate');
    }

    updateDownloadBtn(activeVersion);
    actions.push(downloadBtn);

    const docBtn = el('a', {
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        target: '_blank', rel: 'noopener noreferrer'
    }, createIcon('docs'), el('span', {}, t('cargo.viewDocs'))) as HTMLAnchorElement;
    docBtn.hidden = true;
    actions.push(docBtn);

    const canModifyPackage = !packageRecord?.deprecated && !resourceWriteLocked(packageRecord) &&
        Boolean(activeAdministrator || Number(packageRecord?.permission_level) >= 1);
    let uploadDocBtn: HTMLElement | null = null;
    if (canModifyPackage) {
        uploadDocBtn = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            'data-cargo-action': 'upload-docs'
        }, createIcon('upload'), el('span', {}, t('cargo.uploadDocs')));
        actions.push(uploadDocBtn);
    }

    function updateDocsButtons(curVer: CargoPackageVersion | null): void {
        if (curVer?.has_docs === true && !resourceReadLocked(packageRecord, curVer)) {
            docBtn.href = `/cargodoc/${encodePathSegment(activeRepository)}/${encodePathSegment(packageName)}/${encodePathSegment(curVer.version)}/`;
            docBtn.hidden = false;
            if (uploadDocBtn) uploadDocBtn.hidden = true;
        } else {
            docBtn.hidden = true;
            if (uploadDocBtn) uploadDocBtn.hidden = !canModifyPackage || resourceWriteLocked(curVer);
        }
    }

    updateDocsButtons(activeVersion);

    const canManagePackage = Boolean(activeAdministrator || Number(packageRecord?.permission_level) >= 3);
    const canOwnPackage = Boolean(activeAdministrator || Number(packageRecord?.permission_level) >= 4);
    const anyLockedVersion = activePackageDetails?.versions?.some(version => resourceWriteLocked(version));
    const canRewritePackage = !resourceWriteLocked(packageRecord) && !anyLockedVersion;

    if (activePackageDetails?.moderator && packageRecord) actions.push(cargoResourceLockButton(packageRecord));
    if (canManagePackage && canRewritePackage && !packageRecord?.mirrored && !packageRecord?.deprecated) {
        actions.push(createDeprecatePackageButton(
            () => apiRequest(cargoAPIPath('crates', packageName, 'deprecate'), {method: 'PUT'}),
            refreshCargoPackagePage
        ));
    }
    if (canOwnPackage && !resourceWriteLocked(packageRecord) && !packageRecord?.mirrored && !packageRecord?.deprecated) {
        actions.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => openSuperTeamTransferDialog({
                resourceType: 'cargo_package', repository: activeRepository,
                resourceKey: normalizeCargoPackageName(packageName), resourceName: packageName,
                currentTeamPrefix: packageRecord?.super_team_prefix || ''
            })
        }, createIcon('refresh'), el('span', {}, t('review.transferOwnership'))));
    }
    if (canManagePackage && canRewritePackage && !packageRecord?.deprecated) {
        const restoreLocked = Boolean(packageRecord?.archived && packageRecord?.admin_archived && !activeAdministrator);
        actions.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            'data-cargo-action': 'toggle-package-archive', disabled: restoreLocked
        }, packageRecord?.archived ? t('cargo.restorePackage') : t('cargo.archivePackage')));
        actions.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm',
            'data-cargo-action': 'delete-package'
        }, t('cargo.deletePackage')));
    }

    const homepage = safeMarkdownURL(packageRecord?.homepage || activeVersion?.homepage);
    const documentation = safeMarkdownURL(packageRecord?.documentation || activeVersion?.documentation);
    const repository = safeMarkdownURL(packageRecord?.repository_url || activeVersion?.repository_url);
    const projectLinks = createProtocolProjectLinks([
        homepage ? {label: t('cargo.homepage'), url: homepage, icon: 'fileWeb'} : null,
        documentation ? {label: t('cargo.documentation'), url: documentation, icon: 'docs'} : null,
        repository ? {label: t('cargo.repository'), url: repository, icon: 'fileCode'} : null
    ]);

    const metaItems = [
        createProtocolUserMeta(t('cargo.publisher'), activeVersion?.publisher),
        activeVersion?.license ? createProtocolMetaItem({
            label: t('cargo.license'),
            value: activeVersion.license,
            icon: 'fileText'
        }) : null,
        activeVersion?.rust_version ? createProtocolMetaItem({
            label: 'Rust',
            value: activeVersion.rust_version,
            icon: 'fileRust'
        }) : null,
        activeVersion?.size ? createProtocolMetaItem({
            label: t('cargo.crateSize'),
            value: formatBytes(Number(activeVersion.size)),
            icon: 'storage'
        }) : null,
        packageRecord?.updated_at ? createProtocolMetaItem({
            label: t('cargo.published'),
            value: formatRepositoryTimestamp(packageRecord.updated_at),
            icon: 'clock'
        }) : null
    ];

    const hero = createProtocolHero({
        backButton,
        kicker: 'Cargo',
        icon: cargoRepositoryIcon,
        title: packageName,
        version: activeVersion?.version ? `v${activeVersion.version}` : null,
        badges,
        actions,
        description: packageRecord?.description || activeVersion?.description || t('cargo.noDescription'),
        projectLinks,
        metaItems
    });

    activePackageHeroUpdater = (animate = false) => {
        const curVer = getSelectedVersion();
        const verBadge = hero.querySelector('.protocol-version-badge') as HTMLElement | null;
        if (verBadge) {
            if (curVer?.version) {
                verBadge.textContent = `v${curVer.version}`;
                verBadge.hidden = false;
                if (animate) retriggerClass(verBadge, 'protocol-badge-anim');
            } else {
                verBadge.hidden = true;
            }
        }
        updateDownloadBtn(curVer);
        updateDocsButtons(curVer);
        if (animate) {
            if (downloadBtn && !downloadBtn.hidden) retriggerClass(downloadBtn, 'protocol-badge-anim');
            if (docBtn && !docBtn.hidden) retriggerClass(docBtn, 'protocol-badge-anim');
        }
    };

    return hero;
}

/**
 * Build the README extracted from the latest locally published crate archive.
 * @returns Safe Markdown README section when content exists.
 */
function buildCargoReadmeSection(): HTMLElement | null {
    const readme = String(activePackageDetails?.package?.readme || '');
    if (!readme) return null;
    return createProtocolReadmeSection(readme, {
        title: t('cargo.readme')
    });
}

/**
 * Replace the Cargo package subpage from the latest server state.
 * Overview tab uses split layout (README on left, Commands & Facts on right) matching crates.io.
 * @param animateTeam - Animate refreshed team rows.
 */
function renderCargoPackagePage(animateTeam = false): void {
    if (!activeView || !activePackageDetails?.package) return;
    cargoUserSuggestions.detach();
    activeRouteKind = 'package';
    const packageName = String(activePackageDetails.package.name || '');
    const canViewTeam = Boolean(activeAdministrator || Number(activePackageDetails.package.permission_level) > 0);

    const readmeSection = buildCargoReadmeSection();
    const overviewContent = [
        createProtocolSplitLayout(
            readmeSection ? [readmeSection] : [],
            [buildCargoCommandsSection(packageName), buildCargoVersionFactsSection()]
        )
    ];

    const detail = createPackageDetailTabs({
        id: 'cargo-package-detail', active: activeCargoDetailView,
        tabs: [
            {
                id: 'overview', label: t('cargo.packageDetails'),
                content: overviewContent
            },
            {
                id: 'versions', label: t('cargo.versions'),
                content: [buildCargoInspectionSection(), buildCargoVersionsSection()]
            },
            {
                id: 'team',
                label: t('cargo.team'),
                content: [canViewTeam ? buildCargoTeamSection(animateTeam) : null].filter(Boolean) as HTMLElement[]
            },
        ],
        onChange: (value: string) => {
            activeCargoDetailView = value;
        },
    });
    activeView.replaceChildren(...[
        buildCargoPackageHero(),
        activePackageDetails.package.deprecated ? createPackageDeprecationNotice() : null,
        createResourceLockNotices(activePackageDetails.package.locks as any[]),
        detail
    ].filter(Boolean) as HTMLElement[]);
}

/**
 * Render a loading surface inside the Cargo subpage.
 * @param title - Localized loading title.
 */
function renderCargoLoading(title: string): void {
    if (!activeView) return;
    activeView.replaceChildren(createProtocolLoading(title));
}

/**
 * Render a route-level Cargo error without exposing raw server responses.
 * @param message - Localized error message.
 */
function renderCargoError(message: string): void {
    if (!activeView) return;
    activeRouteKind = 'error';
    activeView.replaceChildren(createProtocolError({
        title: t('cargo.pageUnavailable'),
        message,
        backButton: createProtocolBackLink({
            path: cargoPagePath(),
            label: t('cargo.backToPackages'),
            navigate: activeNavigate || undefined
        })
    }));
}

/**
 * Mark the Cargo view busy without removing the currently rendered route.
 * @param updating - Whether a route request is in flight.
 */
function setCargoUpdating(updating: boolean): void {
    setRepositoryViewBusy(activeView, updating);
}

/**
 * Show an initial skeleton only when no Cargo content can be preserved.
 * @param title - Localized loading title.
 */
function beginCargoRouteLoad(title: string): void {
    if (!activeView) return;
    if (!activeView.firstElementChild) renderCargoLoading(title);
    setCargoUpdating(true);
}

/**
 * Merge public catalog results with package records carrying management state.
 * @param publicPackages - Public search results.
 * @param managedPackages - Packages visible through the management endpoint.
 * @param reset - Whether to replace prior catalog state.
 */
function mergeCargoPackageRecords(publicPackages: CargoPackageSummary[], managedPackages: CargoPackageSummary[], reset = false): void {
    const records = reset ? [] : activePackageList;
    const packagesByName = new Map<string, CargoPackageSummary>();
    for (const packageRecord of records) {
        const key = normalizeCargoPackageName(packageRecord?.name);
        if (key) packagesByName.set(key, packageRecord);
    }
    for (const packageRecord of publicPackages) {
        const key = normalizeCargoPackageName(packageRecord?.name);
        if (!key) continue;
        activePublicPackageNames.add(key);
        packagesByName.set(key, {...(packagesByName.get(key) || {name: packageRecord.name}), ...packageRecord});
    }
    for (const packageRecord of managedPackages) {
        const key = normalizeCargoPackageName(packageRecord?.name);
        if (!key) continue;
        if (packageRecord?.archived !== true) activePublicPackageNames.add(key);
        packagesByName.set(key, {...(packagesByName.get(key) || {name: packageRecord.name}), ...packageRecord});
    }
    activePackageList = Array.from(packagesByName.values()).sort((left, right) =>
        normalizeCargoPackageName(left?.name).localeCompare(normalizeCargoPackageName(right?.name))
    );
}

/**
 * Load the public package catalog plus optional management metadata.
 * @param sequence - Route generation owning this request.
 */
async function loadCargoCatalog(sequence: number): Promise<void> {
    const catalogRequest = cargoRequest<{ crates?: CargoPackageSummary[]; meta?: { total?: number } }>(
        `${cargoAPIPath('crates')}?q=&per_page=${CARGO_CATALOG_PAGE_SIZE}&page=1`, {}, 'cargo.loadFailed'
    );
    const managementRequest = cachedIsLoggedIn
        ? cargoRequest<{
            packages?: CargoPackageSummary[];
            administrator?: boolean
        }>(cargoAPIPath('me', 'crates'), {}, 'cargo.loadFailed')
        : Promise.resolve(null);
    const [catalogResult, managementResult] = await Promise.allSettled([catalogRequest, managementRequest]);
    if (catalogResult.status === 'rejected') throw catalogResult.reason;
    if (sequence !== cargoLoadSequence) return;

    let managementPayload: { packages?: CargoPackageSummary[]; administrator?: boolean } | null = null;
    if (managementResult.status === 'fulfilled') {
        managementPayload = managementResult.value;
    } else {
        console.error('Failed to load Cargo package management state', managementResult.reason);
    }

    const catalogPayload = catalogResult.value;
    activeAdministrator = managementPayload?.administrator === true;
    activePublicPackageNames = new Set<string>();
    activePublicPackageTotal = Math.max(0, Number(catalogPayload?.meta?.total) || 0);
    activeCatalogPage = 1;
    mergeCargoPackageRecords(
        Array.isArray(catalogPayload?.crates) ? catalogPayload.crates : [],
        Array.isArray(managementPayload?.packages) ? managementPayload.packages : [],
        true
    );
}

/**
 * Load and render the Cargo package overview route.
 * @param sequence - Route generation owning this request.
 */
async function loadCargoOverview(sequence: number): Promise<void> {
    activePackageDetails = null;
    activeSelectedVersion = '';
    activeVersionListPage = 1;
    activePackageHeroUpdater = null;
    activeCommandsUpdater = null;
    activeFactsUpdater = null;
    activeInspectionUpdater = null;
    activeVersionsUpdater = null;
    if (activeVersionsObserver) {
        activeVersionsObserver.disconnect();
        activeVersionsObserver = null;
    }
    beginCargoRouteLoad(t('cargo.loadingPackages'));
    try {
        await loadCargoCatalog(sequence);
        if (sequence !== cargoLoadSequence || !activeView) return;
        await replaceRepositoryView(activeView, renderCargoOverview, {duration: 300, enterDuration: 440});
    } catch (error) {
        if (sequence !== cargoLoadSequence) return;
        console.error('Failed to load Cargo packages', error);
        renderCargoError(t('cargo.loadFailed'));
    } finally {
        if (sequence === cargoLoadSequence) setCargoUpdating(false);
    }
}

/**
 * Load and render one Cargo package-management route.
 * @param packageName - Cargo package name.
 * @param sequence - Route generation owning this request.
 */
async function loadCargoPackage(packageName: string, sequence: number): Promise<void> {
    if (activePackageDetails?.package?.name !== packageName) activeCargoDetailView = 'overview';
    activePackageHeroUpdater = null;
    activeCommandsUpdater = null;
    activeFactsUpdater = null;
    activeInspectionUpdater = null;
    activeVersionsUpdater = null;
    if (activeVersionsObserver) {
        activeVersionsObserver.disconnect();
        activeVersionsObserver = null;
    }
    activeVersionListPage = 1;
    beginCargoRouteLoad(t('cargo.loadingPackage'));
    try {
        const details = await cargoRequest<CargoPackageDetails>(cargoAPIPath('crates', packageName), {}, 'cargo.loadFailed');
        if (sequence !== cargoLoadSequence || !activeView) return;
        activePackageDetails = details;
        activeAdministrator = details?.administrator === true;
        await replaceRepositoryView(activeView, renderCargoPackagePage, {duration: 300, enterDuration: 440});
    } catch (error) {
        if (sequence !== cargoLoadSequence) return;
        console.error('Failed to load Cargo package', error);
        renderCargoError(caughtErrorMessage(error, 'cargo.loadFailed'));
    } finally {
        if (sequence === cargoLoadSequence) setCargoUpdating(false);
    }
}

/** Append the next bounded public catalog page and preserve any management metadata. */
async function loadMoreCargoPackages(): Promise<void> {
    if (!activeView || activePublicPackageNames.size >= activePublicPackageTotal) return;
    const sequence = cargoLoadSequence;
    const nextPage = activeCatalogPage + 1;
    setCargoUpdating(true);
    try {
        const payload = await cargoRequest<{ crates?: CargoPackageSummary[]; meta?: { total?: number } }>(
            `${cargoAPIPath('crates')}?q=&per_page=${CARGO_CATALOG_PAGE_SIZE}&page=${nextPage}`,
            {},
            'cargo.loadFailed'
        );
        if (sequence !== cargoLoadSequence || !activeView) return;
        activeCatalogPage = nextPage;
        activePublicPackageTotal = Math.max(activePublicPackageTotal, Number(payload?.meta?.total) || 0);
        mergeCargoPackageRecords(Array.isArray(payload?.crates) ? payload.crates : [], []);
        await morphElementHeight(activeView, renderCargoOverview, {duration: 300});
    } catch (error) {
        if (sequence !== cargoLoadSequence) return;
        console.error('Failed to load more Cargo packages', error);
        showAlert(t('cargo.loadFailed'), 'error');
    } finally {
        if (sequence === cargoLoadSequence) setCargoUpdating(false);
    }
}

/** Refresh active package details without tearing down outer container dimensions. */
async function refreshCargoPackagePage(): Promise<void> {
    if (!activePackageDetails?.package || !activeView) return;
    setCargoUpdating(true);
    try {
        const nextDetails = await cargoRequest<CargoPackageDetails>(cargoAPIPath('crates', activePackageDetails.package.name));
        activePackageDetails = nextDetails;
        activeAdministrator = nextDetails?.administrator === true;
        await morphElementHeight(activeView, () => renderCargoPackagePage(true), {duration: 280});
    } finally {
        setCargoUpdating(false);
    }
}

/**
 * Send a version or package mutation then refresh the package subpage.
 * @param path - Cargo API path.
 * @param method - HTTP method.
 * @param successKey - Translation key for success feedback.
 */
async function mutateCargoPackage(path: string, method: string, successKey: string): Promise<void> {
    await cargoRequest(path, {method});
    showAlert(t(successKey), 'success');
    await refreshCargoPackagePage();
}

/**
 * Handle package, version, and team operation buttons on the Cargo subpage.
 * @param event - Delegated page click.
 */
async function handleCargoPageClick(event: MouseEvent): Promise<void> {
    const target = event.target as HTMLElement | null;
    const button = target?.closest('[data-cargo-action]') as HTMLButtonElement | null;
    if (!button || button.disabled) return;
    const action = button.dataset.cargoAction;
    if (action === 'load-more-packages') {
        button.disabled = true;
        try {
            await loadMoreCargoPackages();
        } finally {
            if (button.isConnected) button.disabled = false;
        }
        return;
    }
    if (!activePackageDetails?.package) return;
    const packageName = activePackageDetails.package.name;
    const version = button.dataset.cargoVersion || '';
    button.disabled = true;
    try {
        switch (action) {
            case 'toggle-package-archive':
                await mutateCargoPackage(
                    cargoAPIPath('crates', packageName, 'archive'),
                    activePackageDetails.package.archived ? 'DELETE' : 'PUT',
                    activePackageDetails.package.archived ? 'cargo.packageRestored' : 'cargo.packageArchived'
                );
                break;
            case 'delete-package':
                await deleteCargoPackage(packageName);
                break;
            case 'yank-version':
                await mutateCargoPackage(cargoAPIPath('crates', packageName, version, 'yank'), 'DELETE', 'cargo.versionYanked');
                break;
            case 'unyank-version':
                await mutateCargoPackage(cargoAPIPath('crates', packageName, version, 'unyank'), 'PUT', 'cargo.versionRestored');
                break;
            case 'delete-version':
                await deleteCargoVersion(packageName, version);
                break;
            case 'upload-docs': {
                const targetVer = version || getSelectedVersion()?.version || activePackageDetails.versions?.[0]?.version || '';
                await showCargoDocUploadDialog(packageName, targetVer);
                break;
            }
            case 'delete-docs': {
                const targetVer = version || getSelectedVersion()?.version || activePackageDetails.versions?.[0]?.version || '';
                await deleteCargoDocs(packageName, targetVer);
                break;
            }
            default:
                break;
        }
    } catch (error) {
        console.error('Cargo package operation failed', error);
        showAlert(caughtErrorMessage(error, 'cargo.operationFailed'), 'error');
    } finally {
        if (button.isConnected) button.disabled = false;
    }
}

/**
 * Show a modal dialog allowing users to upload a cargo doc archive (.tar.gz, .zip).
 * Reuses the standard Renop modal dropzone and progress styling from offline updates.
 * @param packageName - Cargo crate name.
 * @param version - Target crate version.
 * @returns Promise resolving to boolean dialog result.
 */
export function showCargoDocUploadDialog(packageName: string, version: string): Promise<boolean> {
    return openCargoDocUploadDialog({
        packageName,
        version,
        repository: activeRepository,
        onUploaded: refreshCargoPackagePage
    });
}

/**
 * Delete cargo documentation for a specific package version after confirmation.
 * @param packageName - Cargo package name.
 * @param version - Version string.
 */
async function deleteCargoDocs(packageName: string, version: string): Promise<void> {
    const confirmed = await showConfirm(t('cargo.confirmDeleteDocs', {version}), {
        title: t('cargo.deleteDocs'),
        confirmText: t('common.delete'),
        danger: true
    });
    if (!confirmed) return;
    await cargoRequest(cargoAPIPath('crates', packageName, version, 'docs'), {method: 'DELETE'});
    showAlert(t('cargo.docsDeleted'), 'success');
    await refreshCargoPackagePage();
}

/**
 * Delete an entire Cargo package after explicit confirmation.
 * @param packageName - Package name.
 */
async function deleteCargoPackage(packageName: string): Promise<void> {
    const confirmed = await showConfirm(t('cargo.deletePackageConfirm', {package: packageName}), {
        title: t('cargo.deletePackage'), confirmText: t('cargo.deletePackage'), danger: true
    });
    if (!confirmed) return;
    await cargoRequest(cargoAPIPath('crates', packageName), {method: 'DELETE'});
    showAlert(t('cargo.packageDeleted'), 'success');
    if (typeof activeNavigate === 'function') activeNavigate(cargoPagePath());
}

/**
 * Delete one Cargo version after explicit confirmation.
 * @param packageName - Package name.
 * @param version - Version string.
 */
async function deleteCargoVersion(packageName: string, version: string): Promise<void> {
    const confirmed = await showConfirm(t('cargo.deleteVersionConfirm', {version}), {
        title: t('cargo.deleteVersion'), confirmText: t('common.delete'), danger: true
    });
    if (!confirmed) return;
    await mutateCargoPackage(cargoAPIPath('crates', packageName, version), 'DELETE', 'cargo.versionDeleted');
}

/**
 * Remove a package team member after explicit confirmation.
 * @param packageName - Package name.
 * @param username - Team username.
 * @param userID - Immutable team member ID.
 */
async function removeCargoMember(packageName: string, username: string, userID = ''): Promise<void> {
    const isSelf = username.toLowerCase() === String(localStorage.getItem('username') || '').trim().toLowerCase();
    const displayName = isSelf ? '' : await resolveUserDisplayName(username);
    const confirmed = await showConfirm(
        isSelf ? t('team.leaveConfirm') : t('cargo.removeMemberConfirm', {name: displayName}), {
            title: isSelf ? t('team.leave') : t('cargo.removeMember'),
            confirmText: isSelf ? t('team.leave') : t('common.remove'), danger: true
        });
    if (!confirmed) return;
    const path = cargoAPIPath('crates', packageName, 'owners', userID || username);
    if (isSelf) {
        await cargoRequest(path, {method: 'DELETE'});
        showAlert(t('team.left'), 'success');
        if (typeof activeNavigate === 'function') activeNavigate(cargoPagePath());
        return;
    }
    await mutateCargoPackage(
        path,
        'DELETE',
        'cargo.memberRemoved'
    );
}

/**
 * Update one package team member's permission without rebuilding sibling controls.
 * @param username - Team username.
 * @param userID - Immutable team member ID.
 * @param level - Permission level 1 through 4.
 */
async function updateCargoMemberLevel(username: string, userID: string, level: number): Promise<void> {
    const member = activePackageDetails?.members?.find(candidate => candidate?.login === username);
    const previousLevel = Number(member?.level);
    if (!activePackageDetails?.package || level < 1 || level > 4 || level === previousLevel) return;
    const currentUsername = String(localStorage.getItem('username') || '').trim().toLowerCase();
    const transfersOwnership = level === 4 && Number(activePackageDetails.package.permission_level) === 4 &&
        username.toLowerCase() !== currentUsername;
    if (transfersOwnership) {
        const displayName = await resolveUserDisplayName(username);
        const confirmed = await showConfirm(t('team.transferOwnershipConfirm', {name: displayName}), {
            title: t('team.transferOwnership'), confirmText: t('team.transferOwnership')
        });
        if (!confirmed) {
            return;
        }
    }
    try {
        await cargoRequest(cargoAPIPath('crates', activePackageDetails.package.name, 'owners', userID || username), {
            method: 'PUT', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({level})
        });
        if (member) member.level = level;
        showAlert(t('cargo.memberUpdated'), 'success');
        await refreshCargoPackagePage();
    } catch (error) {
        console.error('Failed to update Cargo member permission', error);
        showAlert(caughtErrorMessage(error, 'cargo.operationFailed'), 'error');
    }
}

/**
 * Reload Cargo state after authentication or package invitation changes.
 * @param event - State change event.
 */
function handleCargoStateChanged(event: Event): void {
    const changedRepository = event instanceof CustomEvent ? event.detail?.repository : '';
    if (!activeRepository || (changedRepository && changedRepository !== activeRepository) || !activeNavigate) return;
    void renderCargoRepository(window.location.pathname, {format: 'cargo'}, activeNavigate);
}

/** Re-render cached Cargo content when the active language changes. */
function handleCargoLanguageChanged(): void {
    if (!activeView || activeView.hidden) return;
    if (activeRouteKind === 'package' && activePackageDetails) renderCargoPackagePage();
    else if (activeRouteKind === 'overview') renderCargoOverview();
}

/** Attach stable delegated Cargo UI listeners once. */
function initializeCargoPageListeners(): void {
    if (listenersInitialized) return;
    listenersInitialized = true;
    document.getElementById('cargo-repository-view')?.addEventListener('click', (e) => void handleCargoPageClick(e));
    window.addEventListener('authChanged', handleCargoStateChanged);
    window.addEventListener('cargoMembershipChanged', handleCargoStateChanged);
    window.addEventListener('languageChanged', handleCargoLanguageChanged);
}

/**
 * Render a Cargo repository overview or package-management subpage.
 * @param path - Current browser route.
 * @param repositoryDetails - Repository metadata.
 * @param navigate - In-app navigation callback.
 * @returns Whether the route belongs to a Cargo repository.
 */
export async function renderCargoRepository(
    path: string,
    repositoryDetails: { format?: string; name?: string } | null | undefined,
    navigate: (path: string) => void
): Promise<boolean> {
    initializeCargoPageListeners();
    const format = getRepositoryFormat(repositoryDetails?.format).id;
    if (format !== 'cargo') {
        hideCargoRepositoryView();
        return false;
    }
    const parts = path.split('/').filter(Boolean).map(decodePathSegment);
    if (parts.length === 0) {
        hideCargoRepositoryView();
        return false;
    }
    const sequence = ++cargoLoadSequence;
    activeRepository = parts[0];
    activeNavigate = navigate;
    activeView = document.getElementById('cargo-repository-view');
    if (!activeView) return true;
    activeView.hidden = false;
    activeView.classList.add('is-visible');

    if (parts.length === 1 || (parts.length === 2 && parts[1] === 'packages')) {
        await loadCargoOverview(sequence);
        return true;
    }
    if (parts.length === 3 && parts[1] === 'packages' && parts[2]) {
        await loadCargoPackage(parts[2], sequence);
        return true;
    }
    renderCargoError(t('cargo.routeNotFound'));
    return true;
}

/** Hide and reset the Cargo repository subpage when browsing another format. */
export function hideCargoRepositoryView(): void {
    cargoLoadSequence++;
    cargoUserSuggestions.detach();
    activeRepository = '';
    activeAdministrator = false;
    activePackageDetails = null;
    activePackageList = [];
    activePublicPackageNames = new Set<string>();
    activePublicPackageTotal = 0;
    activeCatalogPage = 1;
    activeVersionListPage = 1;
    activeNavigate = null;
    activeSelectedVersion = '';
    activePackageHeroUpdater = null;
    activeCommandsUpdater = null;
    activeFactsUpdater = null;
    activeInspectionUpdater = null;
    activeVersionsUpdater = null;
    if (activeVersionsObserver) {
        activeVersionsObserver.disconnect();
        activeVersionsObserver = null;
    }
    activeView = document.getElementById('cargo-repository-view');
    hideRepositoryView(activeView);
}
