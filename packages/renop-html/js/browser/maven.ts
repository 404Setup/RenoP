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
import {navigateBack} from '../back-navigation.ts';
import {bindAnimatedDetails} from '@renop/ui/disclosure';
import {apiRequest, postProto} from '../api.ts';
import {ReviewTaskDto, SuperTeamTransferReviewRequest} from '@renop/proto';
import {cachedIsLoggedIn, cachedIsManager} from '../auth.ts';
import {showAlert, showConfirm} from '../alert.ts';
import {createIcon, createUserIdentity, RenopDialog, runButtonAction} from '../components.ts';
import {t} from '../i18n.ts';
import {openSuperTeamTransferDialog, openTicketCenter} from '../tickets.ts';
import {safeMarkdownURL} from '../markdown.ts';
import {getRepositoryFormat} from '../repository-formats.ts';
import {createSuperTeamPublicLink} from '../profile-links.ts';
import {
    createDeprecatePackageButton,
    createPackageDeprecationBadge,
    createPackageDeprecationNotice
} from '../package-deprecation.js';
import {caughtErrorMessage, localizedResponseError, responseErrorMessage} from '../response-errors.ts';
import {
    createResourceLockBadge,
    createResourceLockButton,
    createResourceLockNotices,
    resourceLockReason,
    resourceReadLocked,
    resourceWriteLocked
} from '../resource-locks.ts';
import {exitProtectedRouteOnDenial} from '../protected-route.ts';
import {decodePathSegment, encodePathSegment, formatBytes} from './utils.ts';
import {copyWithFeedback} from './copy-feedback.ts';
import {createPackageDetailTabs} from './package-detail-tabs.ts';
import {
    createRepositoryFactsSection,
    ensureRepositoryView,
    formatRepositoryTimestamp,
    hideRepositoryView,
    replaceRepositoryView,
    setRepositoryViewBusy
} from './repository-view.ts';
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
    createProtocolReadmeSection,
    createProtocolSplitLayout,
    createProtocolStateBadge,
    createProtocolTeamSection,
    createProtocolUserMeta,
    createProtocolVersionList,
    createProtocolVersionRow
} from './protocol-ui.ts';
import type {
    MavenArtifact,
    MavenArtifactDetailsResponse,
    MavenDomain,
    MavenDomainDetailsResponse,
    MavenProject,
    MavenVersion
} from './maven/types.ts';
import {
    openCreateDomainDialog as _openCreateDomainDialog,
    submitClaimDecision,
    submitCloseDomain,
    submitForceDeleteDomain,
    triggerDomainVerification,
    triggerForceVerification
} from './maven/domain-dialogs.ts';

export * from './maven/types.ts';

const mavenRepositoryIcon = getRepositoryFormat('maven').icon;
let mavenContainer: HTMLElement | null = null;
let mavenLoadSequence = 0;
let activeNavigate: ((path: string) => void) | null = null;
let domainCenterBody: HTMLElement | null = null;
let domainCenterSequence = 0;
let domainCenterOffset = 0;
const domainCenterPageSize = 12;
const domainCenterFilters = new Set<string>();
const domainCenterRouteRoot = '/account/maven-domains';
const publicDomainRouteRoot = '/domain';
const publicDomainPageSize = 20;
let publicDomainBody: HTMLElement | null = null;
let publicDomainSequence = 0;
let publicDomainOffset = 0;
let publicDomainName = '';
let artifactVersionPage = 0;
let artifactVersionKey = '';
let mavenCatalogRepo = '';
let mavenCatalogOffset = 0;
const mavenCatalogPageSize = 30;
let mavenArtifactView = 'overview';
let mavenImportFormat = 'maven';

/**
 * Parse the account Maven-domain route.
 */
export function mavenDomainRouteFromPath(pathname: string = window.location.pathname): { domain: string } | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (normalized === domainCenterRouteRoot) return {domain: ''};
    if (!normalized.startsWith(`${domainCenterRouteRoot}/`)) return null;
    const segment = normalized.slice(domainCenterRouteRoot.length + 1);
    if (!segment || segment.includes('/')) return null;
    try {
        const domain = decodeURIComponent(segment).trim().toLowerCase();
        return domain ? {domain} : null;
    } catch {
        return null;
    }
}

/**
 * Parse the public Maven-domain route.
 */
export function publicMavenDomainRouteFromPath(pathname: string = window.location.pathname): { domain: string } | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (!normalized.startsWith(`${publicDomainRouteRoot}/`)) return null;
    const segment = normalized.slice(publicDomainRouteRoot.length + 1);
    if (!segment || segment.includes('/')) return null;
    try {
        const domain = decodeURIComponent(segment).trim().toLowerCase();
        return domain ? {domain} : null;
    } catch {
        return null;
    }
}

/**
 * Navigate through the application shell without importing the browser module back into itself.
 */
function navigateApplicationPath(path: string): void {
    if (!path || !path.startsWith('/')) return;
    if (window.location.pathname !== path || window.location.search || window.location.hash) {
        window.history.pushState(null, '', path);
    }
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/**
 * Change the Maven-domain subpage route and let the app shell render it.
 */
function navigateMavenDomainCenter(domain: string = ''): void {
    const path = domain
        ? `${domainCenterRouteRoot}/${encodeURIComponent(String(domain).trim().toLowerCase())}`
        : domainCenterRouteRoot;
    if (window.location.pathname !== path || window.location.search || window.location.hash) {
        window.history.pushState(null, '', path);
    }
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/**
 * Return the persistent Maven repository view container.
 */
function ensureContainer(): HTMLElement | null {
    mavenContainer = ensureRepositoryView(mavenContainer, {id: 'maven-repository-view'});
    return mavenContainer;
}

/** Hide and clear the Maven view. */
export function hideMavenRepositoryView(): void {
    mavenLoadSequence++;
    hideRepositoryView(mavenContainer);
}

/**
 * Format a Maven permission with its explicit level.
 */
function permissionLabel(level: number | string): string {
    const normalized = Math.max(0, Math.min(4, Number(level) || 0));
    return `L${normalized} · ${t(`maven.permissionL${normalized}`)}`;
}

/** Show effective access while preserving the stored membership role. */
function domainPermissionLabel(domain: MavenDomain): string {
    return resourceWriteLocked(domain) ? t('resourceLock.write') : permissionLabel(domain.permission_level ?? 0);
}

/**
 * Format a timestamp for the current locale.
 */
function formatDate(value: number | string | undefined | null): string {
    return formatRepositoryTimestamp(value, {fallback: t('common.unknown')});
}

/**
 * Copy text with the same icon and toast feedback used by other repository views.
 */
async function copyText(button: HTMLButtonElement, value: string): Promise<void> {
    try {
        await copyWithFeedback(button, value, {copiedLabel: t('details.copied')});
    } catch {
        showAlert(t('maven.copyFailed'), 'error');
    }
}

/**
 * Create a standard back button for the Maven view.
 */
function backButton(path: string, label: string): HTMLElement {
    return createProtocolBackLink({path, label, navigate: activeNavigate || undefined});
}

/**
 * Open the domain creation dialog.
 */
function openCreateDomainDialog(onCreated?: (created: MavenDomain) => void | Promise<void>): void {
    return _openCreateDomainDialog(onCreated);
}

/** Build a browser-session action for this domain's independent manual lock. */
function domainLockButton(details: MavenDomainDetailsResponse, refresh: () => void | Promise<void>): HTMLElement | null {
    if (!cachedIsLoggedIn || !details.moderator) return null;
    const domain = details.domain;
    return createResourceLockButton({
        locks: domain.locks, name: domain.domain,
        request: (mode: string | boolean, reason: string, reasonText: string) => apiRequest(`/api/maven/domains/${encodeURIComponent(domain.domain)}/locks`, {
            method: mode ? 'PUT' : 'DELETE',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({mode, reason, reason_text: reasonText})
        }),
        onSuccess: refresh,
    });
}

/** Build the domain's report and authorized moderation actions. */
function domainActions(details: MavenDomainDetailsResponse, refresh: () => void | Promise<void>): HTMLElement | null {
    if (!cachedIsLoggedIn) return null;
    const domain = details.domain;
    return el('div', {class: 'maven-domain-actions'},
        createTicketReportButton({format: 'maven-domain', name: domain.domain},
            Number(domain.permission_level) >= 4 || resourceReadLocked(domain)), domainLockButton(details, refresh));
}

/** Describe the domain's current publication state. */
function mavenDomainStatus(domain?: MavenDomain): { tone: string; icon: string; label: string; description: string } {
    if (Number(domain?.health?.locked_at) > 0) {
        return {
            tone: 'pending', icon: 'fileLock', label: t('maven.healthLocked'),
            description: t(domain?.released ? 'maven.domainReleasedHint' : 'maven.redemptionHint')
        };
    }
    if (resourceWriteLocked(domain)) {
        const lock = domain?.locks?.find(l => l.mode === 'read') || domain?.locks?.[0];
        return {
            tone: 'pending', icon: 'fileLock', label: t(`resourceLock.${lock?.mode || 'write'}`),
            description: lock ? resourceLockReason(lock) : ''
        };
    }
    if (Number(domain?.closed_at) > 0) {
        const released = domain?.released === true;
        return {
            tone: 'pending', icon: released ? 'network' : 'fileLock',
            label: t(released ? 'maven.domainReleased' : 'maven.domainClosed'),
            description: t(released ? 'maven.domainReleasedHint' : 'maven.domainClosedHint')
        };
    }
    const claimLabels: Record<string, [string, string]> = {
        awaiting_verification: ['maven.pendingVerification', 'maven.pendingVerification'],
        pending: ['maven.claimReviewPending', 'maven.claimReviewPendingHint'],
        rejected: ['maven.claimReviewRejected', 'maven.claimReviewRejectedHint']
    };
    const claim = claimLabels[String(domain?.claim_status || '')];
    if (claim) {
        return {tone: 'pending', icon: 'clock', label: t(claim[0]), description: t(claim[1])};
    }
    return domain?.verified
        ? {tone: 'verified', icon: 'success', label: t('maven.verified'), description: t('maven.verified')}
        : {tone: 'pending', icon: 'clock', label: t('maven.pending'), description: t('maven.pendingVerification')};
}

/**
 * Read and validate a Maven artifact page without treating request failures as an empty catalog.
 */
async function readArtifactPage(response: Response): Promise<{ artifacts: MavenArtifact[]; total: number }> {
    if (!response.ok) throw new Error(t('maven.loadFailed'));
    const data = await response.json();
    if (!data || !Array.isArray(data.artifacts) || !Number.isFinite(Number(data.total))) {
        throw new Error(t('maven.loadFailed'));
    }
    return data as { artifacts: MavenArtifact[]; total: number };
}

/**
 * Return a localized Maven domain verification method.
 */
function verificationMethodLabel(verificationType?: string): string {
    const labels: Record<string, string> = {
        dns: 'maven.verificationDns',
        github: 'maven.verificationGithub',
        gitlab: 'maven.verificationGitlab',
        legacy: 'maven.verificationLegacy',
        mirror: 'maven.verificationMirror'
    };
    return t(labels[String(verificationType || '').toLowerCase()] || 'common.unknown');
}

/**
 * Build globally consistent domain facts, plus an optional repository-local artifact count.
 */
function domainInformationSection(details: MavenDomainDetailsResponse, {
    repository = '',
    repositoryArtifactCount = null
}: {
    repository?: string;
    repositoryArtifactCount?: number | null;
} = {}): HTMLElement {
    const domain = details.domain;
    const status = mavenDomainStatus(domain);
    const canViewGlobalCounts = Boolean(details.administrator || domain.member);
    const access = resourceWriteLocked(domain) ? t('resourceLock.write') : details.administrator
        ? t('maven.administratorAccess')
        : (domain.member ? permissionLabel(domain.permission_level ?? 0) : t('maven.readOnlyAccess'));
    const facts = [
        {label: t('maven.domainScope'), value: t('maven.domainScopeGlobal')},
        {label: t('superTeam.domainOwner'), value: createSuperTeamPublicLink(domain.super_team_prefix || '')},
        {label: t('maven.verificationMethod'), value: verificationMethodLabel(domain.verification_type)},
        {label: t('maven.verificationTarget'), value: domain.verification_host || '', code: true},
        {label: t('maven.domainStatus'), value: status.label},
        {label: t('maven.createdAt'), value: formatDate(domain.created_at)},
        {label: t('maven.verifiedAtLabel'), value: domain.verified_at ? formatDate(domain.verified_at) : null},
        {label: t('maven.lastChecked'), value: domain.last_check_at ? formatDate(domain.last_check_at) : null},
        {label: t('maven.closedAt'), value: domain.closed_at ? formatDate(domain.closed_at) : null},
        {label: t('maven.releaseAt'), value: domain.release_at ? formatDate(domain.release_at) : null},
        {
            label: t('maven.healthCheckedAt'),
            value: domain.health?.checked_at ? formatDate(domain.health.checked_at) : null
        },
        {
            label: t('maven.healthStatus'),
            value: domain.health?.status ? t(`maven.health.${domain.health.status}`) : null
        },
        {
            label: t('maven.healthExpiresAt'),
            value: domain.health?.expires_at ? formatDate(domain.health.expires_at) : null
        },
        {
            label: t('maven.healthReleaseAt'),
            value: domain.health?.release_at ? formatDate(domain.health.release_at) : null
        },
        {
            label: t('maven.providerIdentity'),
            value: domain.health?.provider_id ? `${domain.health.provider_type} #${domain.health.provider_id}` : null
        },
        {
            label: t('maven.claimVerifiedAt'),
            value: domain.claim_verified_at ? formatDate(domain.claim_verified_at) : null
        },
        {label: t('maven.teamMembers'), value: Number(domain.member_count) || 0},
        {label: t('maven.repositoryCount'), value: canViewGlobalCounts ? Number(domain.repository_count) || 0 : null},
        {label: t('maven.globalArtifactCount'), value: canViewGlobalCounts ? Number(domain.artifact_count) || 0 : null},
        {
            label: repository ? t('maven.repositoryArtifactCount', {repository}) : '',
            value: repository && Number.isFinite(Number(repositoryArtifactCount)) ? Number(repositoryArtifactCount) : null
        },
        {label: t('maven.accessLevel'), value: access}
    ];
    return el('div', {}, createResourceLockNotices(domain.locks),
        createRepositoryFactsSection(t('maven.domainInformation'), facts));
}

/**
 * Build Maven artifact facts from durable catalog metadata.
 */
function artifactInformationSection(details: MavenArtifactDetailsResponse, repository: string): HTMLElement {
    const artifact = details.artifact;
    const access = details.administrator
        ? t('maven.administratorAccess')
        : (Number(artifact.permission_level) > 0
            ? permissionLabel(artifact.permission_level ?? 0)
            : t('maven.readOnlyAccess'));
    return createRepositoryFactsSection(t('maven.artifactInformation'), [
        {label: t('maven.repositoryLabel'), value: repository, code: true},
        {label: t('maven.domainLabel'), value: artifact.domain, code: true},
        {label: t('maven.groupId'), value: artifact.group_id, code: true},
        {label: t('maven.artifactId'), value: artifact.artifact_id, code: true},
        {label: t('superTeam.projectOwner'), value: createSuperTeamPublicLink(artifact.super_team_prefix || '')},
        {
            label: t('maven.latestVersion'),
            value: artifact.latest_version || t('common.unknown'),
            code: Boolean(artifact.latest_version)
        },
        {label: t('maven.versionCountLabel'), value: Number(artifact.version_count) || 0},
        {label: t('maven.fileCount'), value: Number(details.file_count) || 0},
        {
            label: t('maven.totalSize'),
            value: formatBytes(Number(details.total_file_size) || Number(artifact.total_size) || 0)
        },
        {label: t('maven.signedFileCount'), value: Number(details.signed_file_count) || 0},
        {label: t('maven.createdAt'), value: formatDate(artifact.created_at)},
        {label: t('maven.lastUpdated'), value: formatDate(artifact.updated_at)},
        {
            label: t('maven.publisher'),
            value: artifact.publisher ? createUserIdentity(artifact.publisher) : t('common.unknown')
        },
        {label: t('maven.accessLevel'), value: access}
    ]);
}

/**
 * Build a safe external link from published POM metadata.
 */
function mavenExternalLink(value: string, label: string = value): HTMLElement {
    const raw = String(value || '').trim();
    const text = String(label || raw).trim();
    const href = safeMarkdownURL(raw);
    if (href) {
        return el('a', {
            href,
            target: '_blank',
            rel: 'noopener noreferrer nofollow',
            title: raw
        }, text || raw);
    }
    return el('span', {}, text || raw);
}

/**
 * Join trusted text or element values into a compact metadata row.
 */
function mavenMetadataList(values: Array<Node | string | null | undefined>): HTMLElement | null {
    const filtered = values.filter(Boolean);
    if (filtered.length === 0) return null;
    const wrapper = el('span', {class: 'maven-metadata-list'});
    filtered.forEach((value, index) => {
        if (index > 0) wrapper.appendChild(document.createTextNode(' · '));
        if (value && typeof value === 'object' && 'nodeType' in value) {
            wrapper.appendChild(value);
        } else {
            wrapper.appendChild(document.createTextNode(String(value)));
        }
    });
    return wrapper;
}

/**
 * Build rich project facts from the latest indexed POM.
 */
function mavenProjectInformationSection(details?: MavenArtifactDetailsResponse | null): HTMLElement | null {
    const project = details?.project;
    if (!project) return null;
    const parent = project.parent
        ? [project.parent.group_id, project.parent.artifact_id, project.parent.version].filter(Boolean).join(':')
        : '';
    const licenses = mavenMetadataList((project.licenses || []).map(license =>
        license.url
            ? mavenExternalLink(license.url, license.name || license.url)
            : String(license.name || '')
    ));
    const developers = mavenMetadataList((project.developers || []).map(developer => {
        const name = developer.name || developer.id || developer.organization || '';
        return developer.url ? mavenExternalLink(developer.url, name || developer.url) : name;
    }));
    const organization = project.organization_url
        ? mavenExternalLink(project.organization_url, project.organization_name || project.organization_url)
        : (project.organization_name || null);
    const issueTracker = project.issue_management_url
        ? mavenExternalLink(project.issue_management_url,
            project.issue_management_system || project.issue_management_url)
        : (project.issue_management_system || null);
    return createRepositoryFactsSection(t('maven.projectInformation'), [
        {label: t('maven.projectName'), value: project.name || null},
        {label: t('maven.packaging'), value: project.packaging || null, code: true},
        {label: t('maven.modelVersion'), value: project.model_version || null, code: true},
        {label: t('maven.parentProject'), value: parent || null, code: true},
        {label: t('maven.projectUrl'), value: project.url ? mavenExternalLink(project.url) : null},
        {label: t('maven.organization'), value: organization},
        {label: t('maven.inceptionYear'), value: project.inception_year ? String(project.inception_year) : null},
        {label: t('maven.licenses'), value: licenses},
        {label: t('maven.scm'), value: project.scm_url ? mavenExternalLink(project.scm_url) : null},
        {label: t('maven.issueTracker'), value: issueTracker, wide: true},
        {label: t('maven.developers'), value: developers}
    ]);
}

/**
 * Build copy-ready Maven and Gradle dependency declarations using unified protocol commands.
 */
function mavenImportSection(artifact: MavenArtifact): HTMLElement {
    const version = artifact.latest_version || '<version>';
    const coordinate = `${artifact.group_id}:${artifact.artifact_id}:${version}`;
    const formats = [
        {
            id: 'maven', label: 'Maven', value: `<dependency>\n  <groupId>${artifact.group_id}</groupId>\n` +
                `  <artifactId>${artifact.artifact_id}</artifactId>\n  <version>${version}</version>\n</dependency>`
        },
        {id: 'gradle-kotlin', label: 'Gradle Kotlin DSL', value: `implementation("${coordinate}")`},
        {id: 'gradle-groovy', label: 'Gradle Groovy DSL', value: `implementation '${coordinate}'`},
        {
            id: 'sbt',
            label: 'SBT',
            value: `libraryDependencies += "${artifact.group_id}" % "${artifact.artifact_id}" % "${version}"`
        },
        {
            id: 'ivy',
            label: 'Ivy',
            value: `<dependency org="${artifact.group_id}" name="${artifact.artifact_id}" rev="${version}" />`
        },
        {
            id: 'grape',
            label: 'Grape',
            value: `@Grapes(\n  @Grab(group='${artifact.group_id}', module='${artifact.artifact_id}', version='${version}')\n)`
        },
        {id: 'leiningen', label: 'Leiningen', value: `[${artifact.group_id}/${artifact.artifact_id} "${version}"]`},
        {id: 'bazel', label: 'Bazel', value: `artifact("${coordinate}")`},
        {id: 'jbang', label: 'JBang', value: `//DEPS ${coordinate}`}
    ];
    let current = formats.find(f => f.id === mavenImportFormat) || formats[0]!;
    const copy = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        title: t('details.copy'),
        onclick: () => void copyText(copy, current.value)
    }, createIcon('copy'), el('span', {}, t('details.copy')));

    return createProtocolCommandSection({
        title: t('maven.addDependency'),
        subtitle: t('maven.addDependencyHint'),
        tabs: formats.map(f => ({id: f.id, label: f.label, command: f.value})),
        active: current.id,
        onChange: (id) => {
            mavenImportFormat = id;
            current = formats.find(f => f.id === id) || formats[0]!;
        }
    });
}

/**
 * Build direct dependency rows from the latest indexed POM.
 */
function mavenDependencySection(project?: MavenProject | null): HTMLElement | null {
    if (!project) return null;
    const dependencies = Array.isArray(project.dependencies) ? project.dependencies : [];
    const managedCount = Number(project.managed_dependency_count) || 0;
    if (dependencies.length === 0 && managedCount === 0) return null;
    const list = el('div', {class: 'maven-dependency-list'});
    dependencies.forEach(dependency => {
        const coordinate = [dependency.group_id, dependency.artifact_id].filter(Boolean).join(':');
        const metadata = [
            dependency.version ? el('code', {}, dependency.version) : null,
            dependency.scope ? el('span', {class: 'maven-dependency-badge'}, dependency.scope) : null,
            dependency.type && dependency.type !== 'jar'
                ? el('span', {class: 'maven-dependency-badge'}, dependency.type)
                : null,
            dependency.classifier ? el('span', {class: 'maven-dependency-badge'}, dependency.classifier) : null,
            dependency.optional ? el('span', {class: 'maven-dependency-badge is-optional'}, t('maven.optionalDependency')) : null
        ].filter(Boolean) as HTMLElement[];
        list.appendChild(el('div', {class: 'maven-dependency-row'},
            el('code', {class: 'maven-dependency-coordinate', title: coordinate}, coordinate),
            el('div', {class: 'maven-dependency-meta'}, ...metadata)
        ));
    });
    return el('section', {class: 'protocol-page-section maven-dependency-section'},
        el('div', {class: 'protocol-section-header'},
            el('div', {class: 'protocol-section-header-left'},
                el('h3', {class: 'protocol-section-title'}, t('maven.dependenciesTitle')),
                el('p', {class: 'protocol-section-subtitle'}, t('maven.dependenciesSummary', {
                    count: dependencies.length,
                    managed: managedCount
                }))
            )
        ),
        list,
        project.dependencies_truncated
            ? el('p', {class: 'protocol-empty-hint'}, t('maven.dependenciesTruncated'))
            : null
    );
}

/**
 * Build an expandable primary-file list for one Maven version.
 */
function mavenVersionFiles(version: MavenVersion): HTMLElement | null {
    const files = Array.isArray(version.files) ? version.files : [];
    if (files.length === 0) return null;
    const list = el('div', {class: 'maven-version-file-list'});
    files.forEach(file => {
        const integrity = [
            file.signed ? t('maven.fileSigned') : '',
            ...(Array.isArray(file.checksums) ? file.checksums : [])
        ].filter(Boolean).join(' · ');
        list.appendChild(el('div', {class: 'maven-version-file-row'},
            el('div', {class: 'maven-version-file-name'},
                createIcon(file.extension === 'pom' ? 'fileCode' : 'filePackage'),
                el('code', {title: file.name}, file.name)
            ),
            el('div', {class: 'maven-version-file-meta'},
                file.classifier ? el('span', {class: 'maven-file-classifier'}, file.classifier) : null,
                integrity ? el('span', {title: t('maven.fileIntegrity')}, integrity) : null,
                el('span', {}, formatBytes(Number(file.size) || 0)),
                file.modified_at ? el('span', {}, formatDate(file.modified_at)) : null
            )
        ));
    });
    const body = el('div', {class: 'maven-version-files-body'},
        list,
        version.files_truncated ? el('p', {class: 'protocol-empty-hint'}, t('maven.filesTruncated')) : null
    );
    const details = el('details', {class: 'maven-version-files'},
        el('summary', {}, createIcon('folder'),
            el('span', {}, t('maven.versionFiles', {count: Number(version.file_count) || files.length}))),
        body
    ) as HTMLDetailsElement;
    bindAnimatedDetails(details, {content: body, marginTop: '0.55rem'});
    return details;
}

/**
 * Render the Maven repository landing catalog.
 */
async function renderCatalog(container: HTMLElement, repository: string, sequence: number): Promise<void> {
    setRepositoryViewBusy(container, true);
    if (mavenCatalogRepo !== repository) {
        mavenCatalogRepo = repository;
        mavenCatalogOffset = 0;
    }
    try {
        const [domainResponse, artifactResponse] = await Promise.all([
            apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/domains`),
            apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/packages?limit=${mavenCatalogPageSize}&offset=${mavenCatalogOffset}`)
        ]);
        if (sequence !== mavenLoadSequence) return;
        if (!domainResponse.ok) throw new Error(t('maven.loadFailed'));
        const domainData = await domainResponse.json();
        const artifactData = await readArtifactPage(artifactResponse);
        const domains = Array.isArray(domainData.domains) ? (domainData.domains as MavenDomain[]) : [];
        const artifacts = Array.isArray(artifactData.artifacts) ? artifactData.artifacts : [];
        const verifiedCount = domains.filter(domain => domain.verified).length;

        const hero = createProtocolHero({
            kicker: t('maven.kicker'),
            icon: mavenRepositoryIcon,
            title: repository,
            description: t('maven.subtitle'),
            metaItems: [
                createProtocolMetaItem({
                    label: t('maven.domainsLabel'),
                    value: domains.length,
                    icon: 'network'
                }),
                createProtocolMetaItem({
                    label: t('maven.verifiedDomainsLabel'),
                    value: verifiedCount,
                    icon: 'check'
                }),
                createProtocolMetaItem({
                    label: t('maven.artifactsLabel'),
                    value: Number(artifactData.total) || 0,
                    icon: 'filePackage'
                })
            ]
        });

        const domainCatalog = createProtocolCatalogSection({
            title: t('maven.domainsTitle'),
            navigate: activeNavigate,
            emptyText: t('maven.noDomains'),
            emptyIcon: 'network',
            items: domains.map(domain => {
                const status = mavenDomainStatus(domain);
                return {
                    name: domain.domain,
                    href: `/${encodePathSegment(repository)}/domains/${encodePathSegment(domain.domain)}`,
                    description: status.description,
                    icon: status.icon,
                    badges: [
                        createProtocolStateBadge(status.label, status.tone === 'verified' ? 'tag' : 'permission'),
                        domain.member ? createProtocolStateBadge(domainPermissionLabel(domain), 'permission') : null
                    ],
                    meta: [
                        createProtocolMetaChip({
                            icon: 'filePackage',
                            value: t('maven.artifactCount', {count: Number(domain.artifact_count) || 0})
                        })
                    ]
                };
            })
        });

        const artifactCatalog = createProtocolCatalogSection({
            title: t('maven.artifactsTitle'),
            total: Number(artifactData.total) || artifacts.length,
            navigate: activeNavigate,
            emptyText: t('maven.noArtifacts'),
            emptyIcon: 'filePackage',
            items: artifacts.map(artifact => ({
                name: `${artifact.group_id}:${artifact.artifact_id}`,
                href: `/${encodePathSegment(repository)}/packages/${encodePathSegment(artifact.group_id)}/${encodePathSegment(artifact.artifact_id)}`,
                description: artifact.description || undefined,
                version: artifact.latest_version,
                icon: 'filePackage',
                badges: [
                    createResourceLockBadge(artifact),
                    artifact.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
                ],
                meta: [
                    createProtocolMetaChip({
                        icon: 'fileCode',
                        value: t('maven.versionCount', {count: Number(artifact.version_count) || 0})
                    }),
                    Number(artifact.total_size) > 0 ? createProtocolMetaChip({
                        icon: 'storage',
                        value: formatBytes(Number(artifact.total_size))
                    }) : null
                ]
            }))
        });

        const catalogPagination = mavenServerPagination({
            offset: mavenCatalogOffset,
            total: Number(artifactData.total) || 0,
            pageSize: mavenCatalogPageSize,
            label: t('common.pagination', {
                page: Math.floor(mavenCatalogOffset / mavenCatalogPageSize) + 1,
                pages: Math.max(1, Math.ceil((Number(artifactData.total) || 0) / mavenCatalogPageSize)),
                total: Number(artifactData.total) || 0
            }),
            summary: state => t('common.pagination', state),
            onPage: offset => {
                mavenCatalogOffset = offset;
                void renderCatalog(container, repository, sequence);
            }
        });

        const content = [hero, domainCatalog, artifactCatalog, catalogPagination].filter(Boolean) as HTMLElement[];
        await replaceRepositoryView(container, content, {duration: 280, enterDuration: 420});
    } catch (error) {
        if (sequence !== mavenLoadSequence) return;
        await replaceRepositoryView(container,
            createProtocolError({
                title: t('maven.loadFailed'),
                message: caughtErrorMessage(error, 'maven.loadFailed')
            }),
            {duration: 240, enter: false});
    }
}

/**
 * Render provider-specific verification instructions.
 */
function verificationPanel(domain: MavenDomain): HTMLElement {
    if (domain.verification_type === 'mirror') {
        return el('div', {class: 'maven-verification-panel'},
            el('p', {}, t('maven.mirrorDomainHint')),
            el('div', {class: 'maven-verification-target'},
                el('span', {}, t('maven.domainLabel')),
                el('code', {}, domain.domain)
            )
        );
    }
    const instructionKey = domain.verification_type === 'dns'
        ? 'maven.verifyDnsInstruction'
        : (domain.verification_type === 'github' ? 'maven.verifyGithubInstruction' : 'maven.verifyGitlabInstruction');
    return el('div', {class: 'maven-verification-panel'},
        el('p', {}, t(instructionKey, {target: domain.verification_host || ''})),
        el('div', {class: 'maven-verification-target'},
            el('span', {}, domain.verification_type === 'dns' ? t('maven.dnsRoot') : t('maven.account')),
            el('code', {}, domain.verification_host || '')
        ),
        domain.verification_code
            ? createProtocolCodeField(domain.verification_code, {label: t('details.copy')})
            : el('div', {class: 'maven-verification-code'}, el('code', {}, t('maven.codeHidden')))
    );
}

/**
 * Render domain team controls using unified protocol team management.
 */
function teamPanel(details: MavenDomainDetailsResponse, refresh: () => void | Promise<void>): HTMLElement | null {
    const members = Array.isArray(details.members) ? details.members : [];
    const administrator = Boolean(details.administrator);
    if (members.length === 0 && !administrator) return null;
    const level = Number(details.domain.permission_level) || 0;
    const locked = resourceWriteLocked(details.domain);
    const canManage = !locked && (administrator || level >= 3);
    const canTransfer = !locked && (administrator || level === 4);
    const editableLevels = canTransfer ? [0, 1, 2, 3, 4] : [0, 1, 2, 3];

    return createProtocolTeamSection({
        title: t('maven.teamTitle'),
        count: members.length,
        members: members.map(member => ({
            username: member.username,
            userId: member.user_id,
            level: Number(member.level) || 0
        })),
        levelLabel: value => permissionLabel(value),
        canManage,
        editableLevels: member => member.level < 4 ? editableLevels : [],
        isProtected: member => member.level >= 4,
        protectedLabel: permissionLabel(4),
        canLeave: member => !locked && member.level < 4,
        onLevelChange: async (member, nextLevel) => {
            const response = await apiRequest(`/api/maven/domains/${encodeURIComponent(details.domain.domain)}/members/${encodeURIComponent(member.userId || member.username)}`, {
                method: 'PUT',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({level: nextLevel})
            });
            if (!response.ok) {
                showAlert(await responseErrorMessage(response, 'maven.updateMemberFailed'), 'error');
            } else {
                await refresh();
            }
        },
        onRemove: async (member, isSelf) => {
            if (!(await showConfirm(isSelf ? t('maven.leaveConfirm') : t('maven.removeMemberConfirm', {name: member.username}), {danger: true}))) return;
            const response = await apiRequest(`/api/maven/domains/${encodeURIComponent(details.domain.domain)}/members/${encodeURIComponent(member.userId || member.username)}`, {method: 'DELETE'});
            if (!response.ok) {
                showAlert(await responseErrorMessage(response, 'maven.removeMemberFailed'), 'error');
            } else {
                await refresh();
            }
        },
        invite: canManage ? {
            levels: editableLevels,
            defaultLevel: 1,
            heading: t('maven.invite'),
            placeholder: t('maven.invitePlaceholder'),
            submitLabel: t('maven.invite'),
            onSubmit: async (rawUsers, inviteLevel) => {
                const users = rawUsers.split(/[\s,]+/).map(v => v.trim()).filter(Boolean);
                if (users.length === 0) return t('maven.inviteRequired');
                const response = await apiRequest(`/api/maven/domains/${encodeURIComponent(details.domain.domain)}/members`, {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({users, level: inviteLevel})
                });
                if (!response.ok) {
                    return await responseErrorMessage(response, 'maven.inviteFailed');
                }
                showAlert(t('maven.inviteSent'), 'success');
                await refresh();
            }
        } : null
    });
}

/**
 * Build the API URL for the active permission and source filters.
 */
function managedDomainListURL(): string {
    if (cachedIsManager) domainCenterFilters.delete('level-0');
    else {
        domainCenterFilters.delete('state-unverified');
        domainCenterFilters.delete('state-mirror');
        domainCenterFilters.delete('state-review');
    }
    const params = new URLSearchParams({
        view: 'managed', limit: String(domainCenterPageSize), offset: String(domainCenterOffset)
    });
    const levels = [...domainCenterFilters]
        .filter(value => value.startsWith('level-'))
        .map(value => value.slice('level-'.length));
    const states = [...domainCenterFilters]
        .filter(value => value.startsWith('state-'))
        .map(value => value.slice('state-'.length));
    if (levels.length > 0) params.set('levels', levels.join(','));
    if (states.length > 0) params.set('states', states.join(','));
    return `/api/maven/domains?${params}`;
}

/**
 * Build one toggle button for the multi-select domain filter.
 */
function domainFilterButton(filter: string, label: string, container: HTMLElement): HTMLButtonElement {
    const selected = domainCenterFilters.has(filter);
    return el('button', {
        type: 'button', class: `maven-domain-filter${selected ? ' is-active' : ''}`,
        'aria-pressed': String(selected),
        onclick: (event: MouseEvent) => {
            const active = domainCenterFilters.has(filter);
            if (active) domainCenterFilters.delete(filter);
            else domainCenterFilters.add(filter);
            const target = event.currentTarget as HTMLElement;
            target.classList.toggle('is-active', !active);
            target.setAttribute('aria-pressed', String(!active));
            domainCenterOffset = 0;
            void renderDomainCenterList(container);
        }
    }, label) as HTMLButtonElement;
}

/**
 * Build bounded previous/next controls for a server-backed Maven collection.
 */
function mavenServerPagination({offset, total, pageSize, label, summary, onPage}: {
    offset: number;
    total: number;
    pageSize: number;
    label: string;
    summary: (state: { page: number; pages: number; total: number }) => string;
    onPage: (offset: number) => void;
}): HTMLElement | null {
    if (total <= pageSize) return null;
    const pageCount = Math.max(1, Math.ceil(total / pageSize));
    const page = Math.floor(offset / pageSize) + 1;
    const previous = el('button', {
        type: 'button', class: 'protocol-pager-btn', disabled: offset === 0,
        onclick: () => onPage(Math.max(0, offset - pageSize))
    }, createIcon('chevronLeft'), el('span', {}, t('common.prev')));
    const next = el('button', {
        type: 'button', class: 'protocol-pager-btn',
        disabled: offset + pageSize >= total,
        onclick: () => onPage(offset + pageSize)
    }, el('span', {}, t('common.next')), createIcon('chevronRight'));
    return el('nav', {class: 'protocol-pager', 'aria-label': label},
        previous,
        el('span', {class: 'protocol-pager-info'}, summary({page, pages: pageCount, total})),
        next
    );
}

/**
 * Build the account-domain pager.
 */
function domainCenterPagination(container: HTMLElement, total: number): HTMLElement | null {
    return mavenServerPagination({
        offset: domainCenterOffset,
        total,
        pageSize: domainCenterPageSize,
        label: t('maven.paginationLabel'),
        summary: state => t('maven.pagination', state),
        onPage: offset => {
            domainCenterOffset = offset;
            void renderDomainCenterList(container);
        }
    });
}

/**
 * Build the stable toolbar and filter controls for the Maven-domain list.
 */
function domainCenterListShell(container: HTMLElement, administrator: boolean, results: HTMLElement): HTMLElement[] {
    const createBtn = el('button', {
        type: 'button', class: 'pill-btn pill-btn--primary',
        onclick: () => openCreateDomainDialog(created => navigateMavenDomainCenter(created.domain))
    }, createIcon('plus'), el('span', {}, t('maven.createDomain')));
    const header = el('div', {class: 'maven-domain-center-toolbar'},
        el('div', {},
            el('h3', {}, t('maven.domainSettings')),
            el('p', {}, t('maven.domainCenterHint'))
        ),
        createBtn
    );
    const filters = el('div', {class: 'maven-domain-filter-bar'},
        el('span', {class: 'maven-domain-filter-label'}, t('maven.filterLabel'))
    );
    const permissionLevels = administrator ? [1, 2, 3, 4] : [0, 1, 2, 3, 4];
    permissionLevels.forEach(level => filters.appendChild(
        domainFilterButton(`level-${level}`, permissionLabel(level), container)
    ));
    if (administrator) {
        filters.append(
            domainFilterButton('state-unverified', t('maven.filterUnverified'), container),
            domainFilterButton('state-mirror', t('maven.filterMirrored'), container),
            domainFilterButton('state-review', t('maven.filterClaimReview'), container)
        );
    }
    return [header, filters, results];
}

/**
 * Build the replaceable domain cards and pagination controls.
 */
function domainCenterResultNodes(container: HTMLElement, domains: MavenDomain[], total: number): HTMLElement[] {
    const catalog = createProtocolCatalogSection({
        title: t('maven.domainsTitle'),
        emptyText: t(domainCenterFilters.size > 0 ? 'maven.noFilteredDomains' : 'maven.noManagedDomains'),
        emptyIcon: 'network',
        items: domains.map(domain => {
            const status = mavenDomainStatus(domain);
            return {
                name: domain.domain,
                href: `${domainCenterRouteRoot}/${encodeURIComponent(domain.domain)}`,
                description: status.description,
                icon: status.icon,
                badges: [
                    createProtocolStateBadge(status.label, status.tone === 'verified' ? 'tag' : 'permission'),
                    domain.member ? createProtocolStateBadge(domainPermissionLabel(domain), 'permission') : null
                ],
                meta: [
                    createProtocolMetaChip({
                        icon: 'filePackage',
                        value: t('maven.artifactCount', {count: Number(domain.artifact_count) || 0})
                    })
                ]
            };
        })
    });
    return [catalog, domainCenterPagination(container, total)].filter(Boolean) as HTMLElement[];
}

/**
 * Render the global Maven domain-management list.
 */
async function renderDomainCenterList(container: HTMLElement): Promise<void> {
    const sequence = ++domainCenterSequence;
    const existingResults = container.querySelector(':scope > .maven-domain-results') as HTMLElement | null;
    const busyTarget = existingResults || container;
    if (!container.firstElementChild) container.replaceChildren(createProtocolLoading());
    setRepositoryViewBusy(busyTarget, true);
    try {
        const response = await apiRequest(managedDomainListURL());
        if (sequence !== domainCenterSequence || container !== domainCenterBody) return;
        if (exitProtectedRouteOnDenial(response)) return;
        if (!response.ok) throw await localizedResponseError(response, 'maven.loadFailed');
        const payload = await response.json();
        const domains = Array.isArray(payload.domains) ? (payload.domains as MavenDomain[]) : [];
        const total = Number(payload.total);
        if (!Number.isInteger(total) || total < 0) throw new Error(t('maven.loadFailed'));
        const administrator = Boolean(payload.administrator);
        const activeLanguage = (window as unknown as {
            i18n?: { currentLanguage?: () => string }
        }).i18n?.currentLanguage?.() || '';
        if (administrator) domainCenterFilters.delete('level-0');
        else {
            domainCenterFilters.delete('state-unverified');
            domainCenterFilters.delete('state-mirror');
            domainCenterFilters.delete('state-review');
        }
        if (total > 0 && domainCenterOffset >= total) {
            domainCenterOffset = Math.floor((total - 1) / domainCenterPageSize) * domainCenterPageSize;
            await renderDomainCenterList(container);
            return;
        }
        const preserveShell = existingResults?.dataset.administrator === String(administrator) &&
            existingResults.dataset.language === activeLanguage;
        if (preserveShell) {
            await replaceRepositoryView(existingResults, domainCenterResultNodes(container, domains, total), {
                duration: 260,
                enterDuration: 380
            });
        } else {
            const results = el('div', {
                class: 'maven-domain-results',
                'data-administrator': String(administrator),
                'data-language': activeLanguage
            }, ...domainCenterResultNodes(container, domains, total));
            await replaceRepositoryView(container, domainCenterListShell(container, administrator, results), {
                duration: 300,
                enterDuration: 420
            });
        }
    } catch (error: any) {
        if (sequence !== domainCenterSequence || container !== domainCenterBody) return;
        if (error?.message === 'Unauthorized') return;
        await replaceRepositoryView(existingResults || container,
            createProtocolError({
                title: t('maven.loadFailed'),
                message: caughtErrorMessage(error, 'maven.loadFailed')
            }),
            {duration: 240, enterDuration: 340});
    } finally {
        if (sequence === domainCenterSequence) setRepositoryViewBusy(busyTarget, false);
    }
}

/**
 * Render one globally managed Maven domain.
 */
async function renderManagedDomain(container: HTMLElement, domainName: string): Promise<void> {
    const sequence = ++domainCenterSequence;
    if (!container.firstElementChild) container.replaceChildren(createProtocolLoading());
    setRepositoryViewBusy(container, true);
    const refresh = () => renderManagedDomain(container, domainName);
    try {
        const response = await apiRequest(`/api/maven/domains/${encodeURIComponent(domainName)}`);
        if (sequence !== domainCenterSequence || container !== domainCenterBody) return;
        if (exitProtectedRouteOnDenial(response)) return;
        if (!response.ok) throw await localizedResponseError(response, 'maven.domainLoadFailed');
        const details = (await response.json()) as MavenDomainDetailsResponse;
        if (sequence !== domainCenterSequence || container !== domainCenterBody) return;
        const domain = details.domain;
        const locked = resourceWriteLocked(domain);
        const canOwn = !locked && (details.administrator || Number(domain.permission_level) === 4);
        const closed = Number(domain.closed_at) > 0;
        const claimPending = domain.claim_status === 'pending';
        const canRedeem = !closed && domain.member && Number(domain.permission_level) === 4 && Number(domain.health?.locked_at) > 0;
        const status = mavenDomainStatus(domain);

        const actions: HTMLElement[] = [];
        const baseActions = domainActions(details, () => {
            if (sequence === domainCenterSequence && container === domainCenterBody) return refresh();
        });
        if (baseActions) actions.push(baseActions);

        if (canRedeem) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--primary', onclick: async (event: MouseEvent) => {
                    await runButtonAction(event.currentTarget as HTMLElement, async () => {
                        const redeemResp = await apiRequest(`/api/maven/domains/${encodeURIComponent(domain.domain)}/redeem`, {method: 'POST'});
                        if (!redeemResp.ok) {
                            showAlert(t(redeemResp.status === 429 ? 'maven.verifyRateLimited' : 'maven.redemptionFailed'), 'error');
                            return;
                        }
                        showAlert(t('maven.redemptionSuccess'), 'success');
                        await refresh();
                    }).catch(error => showAlert(caughtErrorMessage(error, 'maven.redemptionFailed'), 'error'));
                }
            }, createIcon('refresh'), el('span', {}, t('maven.redeem'))));
        }
        if (canOwn && !closed) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--soft',
                onclick: () => openSuperTeamTransferDialog({
                    resourceType: 'maven_domain', resourceKey: domain.domain, resourceName: domain.domain,
                    currentTeamPrefix: domain.super_team_prefix || ''
                })
            }, createIcon('refresh'), el('span', {}, t('review.transferOwnership'))));
        }
        if (!domain.verified && !closed && !claimPending && canOwn && domain.verification_code) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--primary',
                onclick: (event: MouseEvent) => triggerDomainVerification(domain, event.currentTarget as HTMLElement, refresh)
            }, createIcon('check'), el('span', {}, t('maven.verifyNow'))));
        }
        if (!locked && !domain.verified && !closed && !claimPending && cachedIsManager) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--soft',
                onclick: (event: MouseEvent) => triggerForceVerification(domain, event.currentTarget as HTMLElement, refresh)
            }, createIcon('warning'), el('span', {}, t('maven.forceVerify'))));
        }
        if (!locked && claimPending && details.administrator) {
            for (const decision of ['approved', 'rejected'] as const) {
                const approve = decision === 'approved';
                actions.push(el('button', {
                        type: 'button', class: approve ? 'pill-btn pill-btn--primary' : 'pill-btn pill-btn--ghost-danger',
                        onclick: (event: MouseEvent) => submitClaimDecision(domain, decision, event.currentTarget as HTMLElement, refresh)
                    }, createIcon(approve ? 'check' : 'close'),
                    el('span', {}, t(approve ? 'review.approve' : 'review.reject'))));
            }
        }
        // Sub-module route signatures:
        // /domains/${encodeURIComponent(domain.domain)}/claim`
        // body: JSON.stringify({decision})
        // /domains/${encodeURIComponent(domain.domain)}/close`, {method: 'POST'})
        if (canOwn && !closed && domain.verification_type !== 'mirror') {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--ghost-danger',
                onclick: () => submitCloseDomain(domain, refresh)
            }, createIcon('fileLock'), el('span', {}, t('maven.closeDomain'))));
        }
        if (details.administrator) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--ghost-danger',
                onclick: () => submitForceDeleteDomain(domain, () => navigateMavenDomainCenter())
            }, createIcon('delete'), el('span', {}, t('maven.forceRemoveDomain'))));
        }

        const back = el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', onclick: () => navigateMavenDomainCenter()
        }, createIcon('chevronLeft'), el('span', {}, t('maven.backToDomains')));

        const hero = createProtocolHero({
            backButton: back,
            kicker: t('maven.domainKicker'),
            icon: 'network',
            title: domain.domain,
            badges: [
                createProtocolStateBadge(status.label, status.tone === 'verified' ? 'tag' : 'permission'),
                domain.member ? createProtocolStateBadge(domainPermissionLabel(domain), 'permission') : null
            ],
            actions,
            metaItems: [
                createProtocolMetaItem({
                    label: t('maven.artifactsLabel'),
                    value: Number(domain.artifact_count) || 0,
                    icon: 'filePackage'
                }),
                domain.verified_at ? createProtocolMetaItem({
                    label: t('maven.verifiedAtLabel'),
                    value: formatDate(domain.verified_at),
                    icon: 'check'
                }) : null
            ]
        });

        const verificationCard = canRedeem || (!domain.verified && !closed && !claimPending)
            ? verificationPanel(domain)
            : null;

        const team = teamPanel(details, refresh);
        await replaceRepositoryView(container, [
            hero,
            canRedeem ? el('p', {class: 'protocol-empty-hint'}, t('maven.redemptionHint')) : null,
            verificationCard,
            domainInformationSection(details),
            team
        ].filter(Boolean) as HTMLElement[], {
            duration: 300,
            enterDuration: 420
        });
    } catch (error: any) {
        if (sequence !== domainCenterSequence || container !== domainCenterBody) return;
        if (error?.message === 'Unauthorized') return;
        await replaceRepositoryView(container, [
            el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--soft pill-btn--sm',
                    onclick: () => navigateMavenDomainCenter()
                },
                createIcon('chevronLeft'), el('span', {}, t('maven.backToDomains'))),
            createProtocolError({
                title: t('maven.domainLoadFailed'),
                message: caughtErrorMessage(error, 'maven.domainLoadFailed')
            })
        ], {duration: 240, enterDuration: 380});
    } finally {
        if (sequence === domainCenterSequence) setRepositoryViewBusy(container, false);
    }
}

/**
 * Render the current account Maven-domain subpage.
 */
export async function loadMavenDomainCenterPage(): Promise<void> {
    if (!cachedIsLoggedIn) return;
    const container = document.getElementById('maven-domain-page-content');
    const homeButton = document.getElementById('maven-domain-home');
    if (!container) return;
    domainCenterBody = container;
    if (homeButton && homeButton.dataset.bound !== 'true') {
        homeButton.dataset.bound = 'true';
        homeButton.addEventListener('click', () => navigateBack());
    }
    const route = mavenDomainRouteFromPath();
    if (!route) return;
    if (route.domain) await renderManagedDomain(container, route.domain);
    else await renderDomainCenterList(container);
}

/**
 * Render a public Maven domain and its readable cross-repository artifact page.
 */
async function renderPublicMavenDomain(container: HTMLElement, domainName: string): Promise<void> {
    const sequence = ++publicDomainSequence;
    if (!container.firstElementChild) container.replaceChildren(createProtocolLoading());
    setRepositoryViewBusy(container, true);
    try {
        const packagesURL = `/api/maven/domains/${encodeURIComponent(domainName)}/packages` +
            `?limit=${publicDomainPageSize}&offset=${publicDomainOffset}`;
        const [domainResponse, artifactsResponse] = await Promise.all([
            apiRequest(`/api/maven/domains/${encodeURIComponent(domainName)}`),
            apiRequest(packagesURL)
        ]);
        if (sequence !== publicDomainSequence || container !== publicDomainBody) return;
        if (!domainResponse.ok) throw await localizedResponseError(domainResponse, 'maven.domainLoadFailed');
        const details = (await domainResponse.json()) as MavenDomainDetailsResponse;
        const artifactData = await readArtifactPage(artifactsResponse);
        if (sequence !== publicDomainSequence || container !== publicDomainBody) return;
        const domain = details.domain;
        const status = mavenDomainStatus(domain);
        const artifacts = artifactData.artifacts;

        const hero = createProtocolHero({
            backButton: el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--soft pill-btn--sm',
                    onclick: () => navigateBack()
                },
                createIcon('chevronLeft'), el('span', {}, t('nav.backPrevious'))),
            kicker: t('maven.domainKicker'),
            icon: 'network',
            title: domain.domain,
            badges: [
                createProtocolStateBadge(status.label, status.tone === 'verified' ? 'tag' : 'permission')
            ],
            actions: [domainActions(details, () => {
                if (sequence === publicDomainSequence && container === publicDomainBody) return renderPublicMavenDomain(container, domainName);
            })].filter(Boolean) as HTMLElement[],
            metaItems: [
                createProtocolMetaItem({
                    label: t('maven.artifactsLabel'),
                    value: artifactData.total,
                    icon: 'filePackage'
                })
            ]
        });

        const artifactCatalog = createProtocolCatalogSection({
            title: t('maven.artifactsTitle'),
            navigate: navigateApplicationPath,
            emptyText: t('maven.noDomainArtifacts'),
            emptyIcon: 'filePackage',
            items: artifacts.map(artifact => ({
                name: `${artifact.group_id}:${artifact.artifact_id}`,
                href: `/${encodePathSegment(artifact.repository || '')}/packages/${encodePathSegment(artifact.group_id)}/${encodePathSegment(artifact.artifact_id)}`,
                description: artifact.description || undefined,
                version: artifact.latest_version,
                icon: 'filePackage',
                badges: [
                    createResourceLockBadge(artifact),
                    artifact.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
                ],
                meta: [
                    artifact.repository ? createProtocolMetaChip({icon: 'folder', value: artifact.repository}) : null,
                    createProtocolMetaChip({
                        icon: 'fileCode',
                        value: t('maven.versionCount', {count: Number(artifact.version_count) || 0})
                    })
                ]
            }))
        });

        const pagination = mavenServerPagination({
            offset: publicDomainOffset,
            total: artifactData.total,
            pageSize: publicDomainPageSize,
            label: t('common.pagination', {
                page: Math.floor(publicDomainOffset / publicDomainPageSize) + 1,
                pages: Math.max(1, Math.ceil(artifactData.total / publicDomainPageSize)),
                total: artifactData.total
            }),
            summary: state => t('common.pagination', state),
            onPage: offset => {
                publicDomainOffset = offset;
                void renderPublicMavenDomain(container, domainName);
            }
        });

        await replaceRepositoryView(container, [
            hero,
            domainInformationSection(details),
            artifactCatalog,
            pagination
        ].filter(Boolean) as HTMLElement[], {duration: 280, enterDuration: 420});
    } catch (error: unknown) {
        if (sequence !== publicDomainSequence || container !== publicDomainBody) return;
        await replaceRepositoryView(container, [
            el('button', {type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', onclick: () => navigateBack()},
                createIcon('chevronLeft'), el('span', {}, t('nav.backPrevious'))),
            createProtocolError({
                title: t('maven.domainLoadFailed'),
                message: caughtErrorMessage(error, 'maven.domainLoadFailed')
            })
        ], {duration: 240, enterDuration: 380});
    } finally {
        if (sequence === publicDomainSequence) setRepositoryViewBusy(container, false);
    }
}

/**
 * Render the current public Maven-domain route.
 */
export async function loadPublicMavenDomainPage(): Promise<void> {
    const route = publicMavenDomainRouteFromPath();
    const container = document.getElementById('public-maven-domain-page-content');
    if (!route || !container) return;
    if (publicDomainName !== route.domain) {
        publicDomainName = route.domain;
        publicDomainOffset = 0;
    }
    publicDomainBody = container;
    await renderPublicMavenDomain(container, route.domain);
}

/**
 * Open global Maven domain configuration from the account menu.
 */
export function openMavenDomainCenter(): void {
    if (!cachedIsLoggedIn) return;
    domainCenterOffset = 0;
    navigateMavenDomainCenter();
}

/**
 * Render one Maven domain and its team/catalog.
 */
async function renderDomain(container: HTMLElement, repository: string, domainName: string, sequence: number): Promise<void> {
    setRepositoryViewBusy(container, true);
    try {
        const [domainResponse, artifactsResponse] = await Promise.all([
            apiRequest(`/api/maven/domains/${encodeURIComponent(domainName)}`),
            apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/packages?domain=${encodeURIComponent(domainName)}&limit=50&offset=0`)
        ]);
        if (sequence !== mavenLoadSequence) return;
        if (!domainResponse.ok) throw await localizedResponseError(domainResponse, 'maven.domainLoadFailed');
        const details = (await domainResponse.json()) as MavenDomainDetailsResponse;
        const artifactData = await readArtifactPage(artifactsResponse);
        if (sequence !== mavenLoadSequence) return;
        const domain = details.domain;
        const status = mavenDomainStatus(domain);

        const hero = createProtocolHero({
            backButton: backButton(`/${encodePathSegment(repository)}`, t('maven.backToRepository')),
            kicker: t('maven.domainKicker'),
            icon: 'network',
            title: domain.domain,
            badges: [
                createProtocolStateBadge(status.label, status.tone === 'verified' ? 'tag' : 'permission'),
                Number(domain.permission_level) > 0 ? createProtocolStateBadge(domainPermissionLabel(domain), 'permission') : null
            ],
            actions: [domainActions(details, () => {
                if (sequence === mavenLoadSequence) return renderDomain(container, repository, domainName, sequence);
            })].filter(Boolean) as HTMLElement[],
            metaItems: [
                createProtocolMetaItem({
                    label: t('maven.artifactsLabel'),
                    value: Number(artifactData.total) || 0,
                    icon: 'filePackage'
                }),
                domain.verified_at ? createProtocolMetaItem({
                    label: t('maven.verifiedAtLabel'),
                    value: formatDate(domain.verified_at),
                    icon: 'check'
                }) : null
            ]
        });

        const artifacts = Array.isArray(artifactData.artifacts) ? artifactData.artifacts : [];
        const artifactCatalog = createProtocolCatalogSection({
            title: t('maven.artifactsTitle'),
            navigate: activeNavigate,
            emptyText: t('maven.noDomainArtifacts'),
            emptyIcon: 'filePackage',
            items: artifacts.map(artifact => ({
                name: `${artifact.group_id}:${artifact.artifact_id}`,
                href: `/${encodePathSegment(repository)}/packages/${encodePathSegment(artifact.group_id)}/${encodePathSegment(artifact.artifact_id)}`,
                description: artifact.description || undefined,
                version: artifact.latest_version,
                icon: 'filePackage',
                badges: [
                    createResourceLockBadge(artifact),
                    artifact.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
                ],
                meta: [
                    createProtocolMetaChip({
                        icon: 'fileCode',
                        value: t('maven.versionCount', {count: Number(artifact.version_count) || 0})
                    })
                ]
            }))
        });

        const sections = [
            hero,
            domainInformationSection(details, {repository, repositoryArtifactCount: artifactData.total}),
            artifactCatalog
        ];
        await replaceRepositoryView(container, sections, {duration: 280, enterDuration: 420});
    } catch (error: unknown) {
        if (sequence !== mavenLoadSequence) return;
        await replaceRepositoryView(container, [
            backButton(`/${encodePathSegment(repository)}`, t('maven.backToRepository')),
            createProtocolError({
                title: t('maven.domainLoadFailed'),
                message: caughtErrorMessage(error, 'maven.domainLoadFailed')
            })
        ], {duration: 240, enter: false});
    }
}

/**
 * Open the artifact description editor.
 */
function openDescriptionEditor(container: HTMLElement, repository: string, artifact: MavenArtifact, sequence: number): void {
    const textarea = el('textarea', {
        maxlength: '4000', rows: '8', value: artifact.description || ''
    }) as HTMLTextAreaElement;
    RenopDialog.show({
        id: 'maven-description-dialog', maxWidth: '680px', icon: 'edit', title: t('maven.editDescription'),
        body: el('div', {class: 'maven-dialog-form'}, textarea),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(false)
            },
            {
                text: t('common.save'),
                className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    const button = event.currentTarget as HTMLElement;
                    await runButtonAction(button, async () => {
                        try {
                            const query = new URLSearchParams({
                                group: artifact.group_id,
                                artifact: artifact.artifact_id
                            });
                            const response = await apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/package?${query}`, {
                                method: 'PUT',
                                headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({description: textarea.value.trim()})
                            });
                            if (!response.ok) {
                                showAlert(await responseErrorMessage(response, 'maven.updateDescriptionFailed'), 'error');
                            } else {
                                dialog.close(true);
                                await renderArtifact(container, repository, artifact.group_id, artifact.artifact_id, sequence);
                            }
                        } catch (error) {
                            console.error('Failed to update Maven artifact description', error);
                            showAlert(t('maven.updateDescriptionFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}

/**
 * Open the bounded Markdown README editor for one Maven artifact.
 */
function openArtifactReadmeEditor(container: HTMLElement, repository: string, artifact: MavenArtifact, sequence: number): void {
    const textarea = el('textarea', {
        maxlength: '524288', rows: '16', placeholder: t('maven.readmePlaceholder')
    }, artifact.readme || '') as HTMLTextAreaElement;
    RenopDialog.show({
        id: 'maven-readme-dialog', maxWidth: '760px', icon: 'fileMarkdown', title: t('maven.editReadme'),
        body: el('div', {class: 'maven-dialog-form repository-markdown-editor'}, textarea),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(false)
            },
            {
                text: t('common.save'),
                className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    await runButtonAction(event.currentTarget as HTMLElement, async () => {
                        try {
                            const query = new URLSearchParams({
                                group: artifact.group_id,
                                artifact: artifact.artifact_id
                            });
                            const response = await apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/package?${query}`, {
                                method: 'PUT', headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({readme: textarea.value.trim()})
                            });
                            if (!response.ok) {
                                showAlert(await responseErrorMessage(response, 'maven.updateReadmeFailed'), 'error');
                                return;
                            }
                            dialog.close(true);
                            showAlert(t('maven.readmeSaved'), 'success');
                            await renderArtifact(container, repository, artifact.group_id, artifact.artifact_id, sequence);
                        } catch (error) {
                            console.error('Failed to update Maven artifact README', error);
                            showAlert(t('maven.updateReadmeFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}

/**
 * Build the safe Markdown README card for one Maven artifact.
 */
function mavenArtifactReadmeSection(container: HTMLElement, repository: string, artifact: MavenArtifact, sequence: number, canManage: boolean): HTMLElement | null {
    if (!artifact.readme && !canManage) return null;
    const actions = canManage ? el('button', {
        type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
        onclick: () => openArtifactReadmeEditor(container, repository, artifact, sequence)
    }, createIcon('edit'), el('span', {}, t('maven.editReadme'))) : null;

    if (!artifact.readme) {
        return el('section', {class: 'protocol-page-section'},
            el('div', {class: 'protocol-section-header'},
                el('h3', {class: 'protocol-section-title'}, t('maven.readme')),
                actions
            ),
            createProtocolEmpty({
                text: t('maven.noReadme'),
                icon: 'fileMarkdown'
            })
        );
    }

    return createProtocolReadmeSection(artifact.readme, {
        title: t('maven.readme'),
        actions
    });
}

/**
 * Build one Maven version row with bounded file metadata and management actions.
 */
function mavenVersionEntry(version: MavenVersion, {
    canManageVersions,
    manageLock,
    container,
    repository,
    artifact,
    groupID,
    artifactID,
    sequence,
}: {
    canManageVersions: boolean;
    manageLock: ((version?: MavenVersion) => HTMLElement | null) | null;
    container?: HTMLElement;
    repository?: string;
    artifact: MavenArtifact;
    groupID?: string;
    artifactID?: string;
    sequence?: number;
}): HTMLElement {
    const actions: HTMLElement[] = [];
    const pendingReview = version.review_status === 'pending';
    actions.push(createTicketReportButton({
        format: 'maven', repository: repository || '',
        name: `${groupID || ''}:${artifactID || ''}`, version: version.version
    }, pendingReview || artifact.mirrored || version.mirrored ||
        Number(artifact.permission_level) >= 4 || resourceReadLocked(artifact, version)));

    if (manageLock && !pendingReview) {
        const lockBtn = manageLock(version);
        if (lockBtn) actions.push(lockBtn);
    }
    if (canManageVersions && !resourceWriteLocked(version) && !pendingReview) {
        actions.push(el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--danger pill-btn--sm',
            title: t('maven.deleteVersion'),
            onclick: async () => {
                if (!(await showConfirm(t('maven.deleteVersionConfirm', {version: version.version})))) return;
                const deleteQuery = new URLSearchParams({
                    group: artifact.group_id, artifact: artifact.artifact_id, version: version.version
                });
                const deleteResponse = await apiRequest(
                    `/api/maven/repositories/${encodeURIComponent(repository || '')}/versions?${deleteQuery}`,
                    {method: 'DELETE'}
                );
                if (!deleteResponse.ok) {
                    showAlert(await responseErrorMessage(deleteResponse, 'maven.deleteVersionFailed'), 'error');
                } else if (container && groupID && artifactID && sequence !== undefined) {
                    await renderArtifact(container, repository || '', groupID, artifactID, sequence);
                }
            }
        }, createIcon('delete'), el('span', {}, t('common.delete'))));
    }

    const badges = [
        createResourceLockBadge(artifact, version),
        pendingReview ? createProtocolStateBadge(t('maven.reviewPending'), 'pending') : null,
        version.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
    ];

    const summary = [
        version.publisher ? createProtocolUserMeta(t('maven.publisher'), version.publisher) : null,
        Number(version.file_count) > 0
            ? createProtocolMetaChip({icon: 'folder', value: t('maven.versionFiles', {count: Number(version.file_count)})})
            : null,
        Number(version.signed_file_count) > 0
            ? createProtocolMetaChip({icon: 'check', value: t('maven.signedFiles', {count: Number(version.signed_file_count)})})
            : null,
        createProtocolMetaChip({
            icon: 'storage',
            value: formatBytes(Number(version.total_file_size) || Number(version.size) || 0)
        }),
        createProtocolMetaChip({
            icon: 'clock',
            value: formatDate(version.last_modified || version.created_at)
        })
    ];

    return createProtocolVersionRow({
        title: el('code', {}, version.version),
        badges,
        summary,
        actions,
        notices: [createResourceLockNotices(version.locks)],
        details: mavenVersionFiles(version),
        className: 'maven-version-entry'
    });
}

/**
 * Render Maven artifact details and version management.
 * Follows Maven Central layout with Overview (Commands + README + POM Facts), Versions, and Dependencies.
 */
async function renderArtifact(container: HTMLElement, repository: string, groupID: string, artifactID: string, sequence: number): Promise<void> {
    setRepositoryViewBusy(container, true);
    try {
        const versionKey = `${repository}/${groupID}/${artifactID}`;
        if (artifactVersionKey !== versionKey) {
            artifactVersionKey = versionKey;
            artifactVersionPage = 0;
            mavenArtifactView = 'overview';
            mavenImportFormat = 'maven';
        }
        const query = new URLSearchParams({group: groupID, artifact: artifactID});
        const response = await apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/package?${query}`);
        if (sequence !== mavenLoadSequence) return;
        if (!response.ok) throw await localizedResponseError(response, 'maven.artifactLoadFailed');
        const details = (await response.json()) as MavenArtifactDetailsResponse;
        if (sequence !== mavenLoadSequence) return;
        const artifact = details.artifact;
        const project = details.project || null;
        const versions = Array.isArray(details.versions) ? details.versions : [];
        const isDeprecated = artifact.deprecated === true;
        const writeLocked = resourceWriteLocked(artifact);
        const canDeprecate = !writeLocked && !artifact.version_locked &&
            (details.administrator || Number(artifact.permission_level) >= 3);
        const canManageVersions = !isDeprecated && !writeLocked &&
            (details.administrator || Number(artifact.permission_level) >= 2);
        const canOwnArtifact = !isDeprecated && !writeLocked &&
            (details.administrator || Number(artifact.permission_level) >= 4);
        const manageLock = details.moderator && cachedIsLoggedIn ? (version?: MavenVersion) => createResourceLockButton({
            locks: version?.locks || artifact.locks || [],
            inheritedLocks: version ? artifact.locks || [] : [],
            name: `${artifact.group_id}:${artifact.artifact_id}${version ? ` ${version.version}` : ''}`,
            request: (mode: string | boolean, reason: string, reasonText: string) => apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/package/locks?${query}`, {
                method: mode ? 'PUT' : 'DELETE', headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({version: version?.version || '', mode, reason, reason_text: reasonText})
            }),
            onSuccess: () => {
                if (sequence === mavenLoadSequence) return renderArtifact(container, repository, groupID, artifactID, sequence);
            }
        }) : null;

        const artifactActions: HTMLElement[] = [];
        if (details.can_request_restore) artifactActions.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft',
            onclick: (event: MouseEvent) => runButtonAction(event.currentTarget as HTMLElement, async () => {
                const {response: resp} = await postProto('/api/tickets/maven-restorations', SuperTeamTransferReviewRequest, {
                    resource_type: 'maven_artifact',
                    repository,
                    resource_key: `${groupID}:${artifactID}`,
                    target_team_prefix: ''
                }, ReviewTaskDto);
                if (!resp.ok) {
                    showAlert(await responseErrorMessage(resp, 'review.operationFailed'), 'error');
                    return;
                }
                showAlert(t('maven.restoreRequested'), 'success');
                openTicketCenter('requested');
            }).catch(error => showAlert(caughtErrorMessage(error, 'review.operationFailed'), 'error'))
        }, createIcon('refresh'), el('span', {}, t('maven.restorePublication'))));

        if (manageLock) {
            const btn = manageLock();
            if (btn) artifactActions.push(btn);
        }
        artifactActions.push(createTicketReportButton({
                format: 'maven',
                repository,
                name: `${groupID}:${artifactID}`
            },
            artifact.mirrored || Number(artifact.permission_level) >= 4 || resourceReadLocked(artifact)));

        if (canDeprecate && !artifact.mirrored && !isDeprecated) {
            artifactActions.push(createDeprecatePackageButton(
                () => apiRequest(`/api/maven/repositories/${encodeURIComponent(repository)}/package/deprecate?${query}`, {
                    method: 'PUT'
                }),
                () => renderArtifact(container, repository, groupID, artifactID, sequence)
            ));
        }
        if (canManageVersions) artifactActions.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => openDescriptionEditor(container, repository, artifact, sequence)
        }, createIcon('edit'), el('span', {}, t('maven.editDescription'))));
        if (canOwnArtifact && !artifact.mirrored) artifactActions.push(el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
            onclick: () => openSuperTeamTransferDialog({
                resourceType: 'maven_artifact', repository,
                resourceKey: `${artifact.group_id}:${artifact.artifact_id}`,
                resourceName: `${artifact.group_id}:${artifact.artifact_id}`,
                currentTeamPrefix: artifact.super_team_prefix || ''
            })
        }, createIcon('refresh'), el('span', {}, t('review.transferOwnership'))));

        const coordinate = `${artifact.group_id}:${artifact.artifact_id}`;
        const hero = createProtocolHero({
            backButton: backButton(`/${encodePathSegment(repository)}`, t('maven.backToRepository')),
            kicker: t('maven.artifactKicker'),
            icon: 'filePackage',
            title: coordinate,
            version: artifact.latest_version || null,
            badges: [
                createResourceLockBadge(artifact),
                isDeprecated ? createPackageDeprecationBadge() : null,
                artifact.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
            ],
            actions: artifactActions,
            description: artifact.description || project?.description || t('maven.noDescription'),
            metaItems: [
                createProtocolMetaItem({label: t('maven.domainLabel'), value: artifact.domain, icon: 'network'}),
                createProtocolMetaItem({
                    label: t('maven.versionCountLabel'),
                    value: Number(artifact.version_count) || versions.length,
                    icon: 'fileCode'
                }),
                Number(details.file_count) > 0 ? createProtocolMetaItem({
                    label: t('maven.fileCount'),
                    value: Number(details.file_count),
                    icon: 'folder'
                }) : null,
                Number(details.signed_file_count) > 0 ? createProtocolMetaItem({
                    label: t('maven.signedFilesLabel'),
                    value: Number(details.signed_file_count),
                    icon: 'check'
                }) : null,
                project?.packaging ? createProtocolMetaItem({
                    label: t('maven.packaging'),
                    value: project.packaging,
                    icon: 'filePackage'
                }) : null,
                artifact.publisher ? createProtocolUserMeta(t('maven.publisher'), artifact.publisher) : null,
                artifact.super_team_prefix ? createProtocolMetaItem({
                    label: t('superTeam.projectOwner'),
                    value: createSuperTeamPublicLink(artifact.super_team_prefix),
                    icon: 'identity'
                }) : null
            ]
        });

        const versionsSection = el('section', {class: 'protocol-page-section'},
            el('div', {class: 'protocol-section-header'},
                el('div', {class: 'protocol-section-header-left'},
                    el('h3', {class: 'protocol-section-title'}, t('maven.versionsTitle')),
                    el('span', {class: 'protocol-section-count'}, String(versions.length))
                )
            ),
            createProtocolVersionList({
                items: versions,
                pageSize: 8,
                initialPage: artifactVersionPage,
                emptyText: t('maven.noVersions'),
                renderItem: version => mavenVersionEntry(version, {
                    canManageVersions, manageLock, container, repository, artifact, groupID, artifactID, sequence
                }),
                onPageChanged: (page) => {
                    artifactVersionPage = page;
                }
            })
        );

        const readme = mavenArtifactReadmeSection(container, repository, artifact, sequence, canManageVersions);
        const dependencySec = mavenDependencySection(project);

        const overviewMain: (HTMLElement | null)[] = [
            readme,
            dependencySec
        ];
        const overviewSidebar: (HTMLElement | null)[] = [
            mavenImportSection(artifact),
            artifactInformationSection(details, repository),
            mavenProjectInformationSection(details)
        ];

        const overviewContent = [
            createProtocolSplitLayout(
                overviewMain.filter(Boolean) as HTMLElement[],
                overviewSidebar.filter(Boolean) as HTMLElement[]
            )
        ];

        const detail = createPackageDetailTabs({
            id: 'maven-package-detail', active: mavenArtifactView,
            tabs: [
                {
                    id: 'overview', label: t('maven.overviewTab'),
                    content: overviewContent
                },
                {id: 'versions', label: t('maven.versionsTitle'), content: [versionsSection]},
            ],
            onChange: value => {
                mavenArtifactView = value;
            },
        });
        await replaceRepositoryView(container, [
            hero,
            isDeprecated ? createPackageDeprecationNotice() : null,
            createResourceLockNotices(artifact.locks),
            detail
        ].filter(Boolean) as HTMLElement[], {duration: 280, enterDuration: 420});
    } catch (error: unknown) {
        if (sequence !== mavenLoadSequence) return;
        await replaceRepositoryView(container, [
            backButton(`/${encodePathSegment(repository)}`, t('maven.backToRepository')),
            createProtocolError({
                title: t('maven.artifactLoadFailed'),
                message: caughtErrorMessage(error, 'maven.artifactLoadFailed')
            })
        ], {duration: 240, enter: false});
    }
}

/**
 * Render a format-aware Maven repository route.
 */
export async function renderMavenRepository(path: string, _repoDetails: unknown, navigateToPath: (p: string) => void): Promise<void> {
    const sequence = ++mavenLoadSequence;
    const container = ensureContainer();
    if (!container) return;
    container.hidden = false;
    activeNavigate = navigateToPath;
    const parts = path.split('/').filter(Boolean).map(decodePathSegment);
    const repository = parts[0] || '';
    if (!container.firstElementChild) {
        container.replaceChildren(createProtocolLoading());
    }
    if (parts[1] === 'domains' && parts[2]) {
        await renderDomain(container, repository, parts.slice(2).join('/'), sequence);
    } else if (parts[1] === 'packages' && parts[2] && parts[3]) {
        await renderArtifact(container, repository, parts[2], parts.slice(3).join('/'), sequence);
    } else {
        await renderCatalog(container, repository, sequence);
    }
}
