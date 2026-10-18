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
import {el, svg} from '@renop/ui/dom';
import {createPaginatedCollection} from '@renop/ui/pagination';
import {apiRequest, fetchProto} from '../api.ts';
import {UserSearchResponse} from '@renop/proto';
import {canUpdateRepo} from '../auth.ts';
import {showAlert, showConfirm} from '../alert.ts';
import {createIcon, createUserIdentity, RenopDialog, runButtonAction} from '../components.ts';
import {dockerResponseError} from '../docker-errors.ts';
import {t} from '../i18n.ts';
import {createSuperTeamBindingField} from '../super-team-selector.ts';
import {getRepositoryFormat} from '../repository-formats.ts';
import {openSuperTeamTransferDialog, openTicketCenter} from '../tickets.ts';
import {copyWithFeedback} from './copy-feedback.ts';
import {createPackageDetailTabs} from './package-detail-tabs.ts';
import {decodePathSegment, encodePathSegment, encodeRelativePath, formatBytes} from './utils.ts';
import {resolveUserDisplayName} from '../user-profiles.ts';
import {createSuperTeamPublicLink} from '../profile-links.ts';
import {
    createDeprecatePackageButton,
    createPackageDeprecationBadge,
    createPackageDeprecationNotice
} from '../package-deprecation.js';
import {
    ensureRepositoryView,
    hideRepositoryView,
    replaceRepositoryView,
    setRepositoryViewBusy
} from './repository-view.ts';
import {
    createProtocolBackLink,
    createProtocolCatalogItem,
    createProtocolCommandSection,
    createProtocolEmpty,
    createProtocolError,
    createProtocolFactsSection,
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
import {RepositoryUserSuggestions} from './user-suggestions.ts';
import {
    createResourceLockButton,
    createResourceLockNotices,
    resourceReadLocked,
    resourceWriteLocked
} from '../resource-locks.ts';
import type {
    DockerCatalogImage,
    DockerCatalogResponse,
    DockerImage,
    DockerImageDetailsResponse
} from './docker/types.ts';
import {
    buildDockerCommandTabs,
    filterDockerCatalogImages,
    formatDockerTimestamp,
    shortenDockerDigest
} from './docker/helpers.ts';
import {
    openDockerDescriptionDialog,
    openDockerManifestDialog,
    openDockerReadmeDialog
} from './docker/dialogs.ts';

export type {
    DockerCatalogImage,
    DockerCatalogResponse,
    DockerImage,
    DockerImageDetailsResponse,
    DockerManifestResponse,
    DockerMember,
    DockerTag
} from './docker/types.ts';

const dockerRepositoryIcon = getRepositoryFormat('docker').icon;
const dockerTagPageSize = 10;
const dockerCatalogPageSize = 12;

let dockerViewContainer: HTMLElement | null = null;
let activeRepository = '';
let activePath = '';
let activeNavigate: ((path: string) => void) | null = null;
let dockerLoadSequence = 0;
let dockerTagPage = 0;
let dockerTagImage = '';
let dockerPackageView = 'overview';
let dockerCatalogRepo = '';
let dockerCatalogQuery = '';
let dockerCatalogPage = 0;
let dockerLanguageSyncBound = false;

/**
 * Search users for the active Docker image invitation form.
 */
async function searchDockerInvitationUsers(query: string): Promise<string[]> {
    if (!activeRepository) return [];
    try {
        const {response, data} = await fetchProto(
            `/api/docker/repositories/${encodeURIComponent(activeRepository)}/users/search?q=${encodeURIComponent(query)}`,
            UserSearchResponse
        );
        if (!response.ok) return [];
        return Array.isArray(data?.users) ? (data.users as string[]) : [];
    } catch {
        return [];
    }
}

const dockerUserSuggestions = new RepositoryUserSuggestions({
    id: 'docker-invite-suggestions',
    searchDelay: 140,
    closeDelay: 160,
    fetchUsers: searchDockerInvitationUsers,
    onError: (error: unknown) => console.error('Failed to search Docker invitation users', error)
});

/**
 * Subscribe once to locale changes so visible Docker/OCI pages re-render cleanly.
 */
function ensureDockerLanguageSync(): void {
    if (dockerLanguageSyncBound || typeof window === 'undefined') return;
    dockerLanguageSyncBound = true;
    window.addEventListener('languageChanged', () => {
        if (!dockerViewContainer || dockerViewContainer.hidden || !activeRepository || !activeNavigate) return;
        const routePath = activePath || `/${encodePathSegment(activeRepository)}`;
        void renderDockerRepository(routePath, null, activeNavigate);
    });
}

/**
 * Return or lazily create the persistent Docker view container.
 */
function ensureDockerContainer(): HTMLElement {
    dockerViewContainer = ensureRepositoryView(dockerViewContainer, {
        id: 'docker-repository-view',
        className: 'docker-repository-view',
        create: true,
        mountResolver: () => document.querySelector('.browser-column') ||
            document.querySelector('.file-list-container')?.parentElement || null
    });
    return dockerViewContainer!;
}

/**
 * Hide the Docker repository view when switching to another repository format.
 */
export function hideDockerRepositoryView(): void {
    ++dockerLoadSequence;
    hideRepositoryView(dockerViewContainer);
    dockerUserSuggestions.detach();
}

/**
 * Trigger copy animation with toast feedback on a copy button or element.
 */
async function triggerDockerCopy(element: HTMLElement | null, text: string): Promise<void> {
    if (!element || !text) return;
    try {
        await copyWithFeedback(element as HTMLButtonElement, text, {
            copiedLabel: t('details.copied'),
            preserveContent: element.classList.contains('docker-tag-digest')
        });
    } catch (err) {
        console.error('Failed to copy', err);
        showAlert(t('docker.copyFailed'), 'error');
    }
}

/**
 * Format a Docker permission level with its explicit L0–L4 label.
 */
function dockerPermissionLabel(level: number | string): string {
    const normalized = Math.max(0, Math.min(4, Number(level) || 0));
    return t(`docker.permissionL${normalized}`);
}

/**
 * Open the explicit Docker image creation dialog.
 */
function openCreateImageDialog(repoName: string): void {
    const imageInput = el('input', {
        type: 'text', maxlength: '255', autocomplete: 'off', class: 'docker-create-image-input',
        placeholder: t('docker.imageNamePlaceholder')
    }) as HTMLInputElement;
    const privateInput = el('input', {type: 'checkbox'}) as HTMLInputElement;
    const teamBinding = createSuperTeamBindingField({minimumRole: 2});
    const privateOption = el('label', {class: 'docker-create-private-option'},
        privateInput,
        el('span', {class: 'docker-create-private-copy'},
            el('strong', {}, t('docker.privateImage')),
            el('span', {}, t('docker.privateImageHint'))
        )
    );
    RenopDialog.show({
        id: 'docker-image-create-dialog', maxWidth: '560px', icon: dockerRepositoryIcon,
        title: t('docker.createImage'), subtitle: t('docker.createImageSubtitle'),
        body: el('div', {class: 'docker-create-image-form'},
            el('label', {class: 'docker-create-image-field'},
                el('span', {}, t('docker.imageName')),
                imageInput,
                el('small', {}, t('docker.imageNameHint'))
            ),
            el('label', {class: 'docker-create-image-field'},
                el('span', {}, t('superTeam.projectOwner')), teamBinding.element,
                el('small', {}, t('superTeam.creationBindingHint'))
            ),
            privateOption
        ),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(false)
            },
            {
                text: t('common.create'), className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    const imageName = imageInput.value.trim().toLowerCase();
                    if (!imageName) {
                        imageInput.focus();
                        return;
                    }
                    const button = event.currentTarget as HTMLElement;
                    await runButtonAction(button, async () => {
                        try {
                            await teamBinding.ready;
                            const response = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/images`, {
                                method: 'POST', headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({
                                    image: imageName, private: privateInput.checked,
                                    super_team_prefix: teamBinding.value()
                                })
                            });
                            if (!response.ok) {
                                showAlert(dockerResponseError(response,
                                    response.status === 409 ? 'docker.imageAlreadyExists' :
                                        (response.status === 503 ? 'docker.imageNameCheckFailed' : 'docker.createImageFailed')), 'error');
                                return;
                            }
                            const image = (await response.json()) as DockerImage;
                            dialog.close(true);
                            if (response.status === 202 || image.pending === true) {
                                showAlert(t('docker.imageCreationQueued'), 'success');
                                openTicketCenter('requested');
                                return;
                            }
                            showAlert(t('docker.imageCreated'), 'success');
                            activeNavigate?.(`/${encodePathSegment(repoName)}/${encodeRelativePath(image.image_name)}`);
                        } catch (error) {
                            console.error('Failed to create Docker image', error);
                            showAlert(t('docker.createImageFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
    requestAnimationFrame(() => imageInput.focus());
}

function createImageButton(repoName: string): HTMLButtonElement | null {
    if (!canUpdateRepo(repoName)) return null;
    return el('button', {
        type: 'button', class: 'pill-btn pill-btn--primary', onclick: () => openCreateImageDialog(repoName)
    }, createIcon('plus', {class: 'icon-svg'}), el('span', {}, t('docker.createImage'))) as HTMLButtonElement;
}

/**
 * Render the searchable, paginated container image catalog for a Docker/OCI repository.
 */
async function renderCatalogView(container: HTMLElement, repoName: string, seq: number): Promise<void> {
    dockerUserSuggestions.detach();
    setRepositoryViewBusy(container, true);
    if (dockerCatalogRepo !== repoName) {
        dockerCatalogRepo = repoName;
        dockerCatalogQuery = '';
        dockerCatalogPage = 0;
    }

    try {
        const response = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/images`);
        if (seq !== dockerLoadSequence) return;
        if (!response.ok) {
            await replaceRepositoryView(container,
                createProtocolError({title: t('docker.loadFailed')}),
                {duration: 260, enter: false});
            return;
        }

        const data = (await response.json()) as DockerCatalogResponse;
        const images = data.images || [];
        const totalTags = images.reduce((acc, img) => acc + (img.tag_count || 0), 0);
        const totalPulls = images.reduce((acc, img) => acc + (img.pull_count || 0), 0);

        const hero = createProtocolHero({
            kicker: t('docker.kickerRegistry'),
            icon: dockerRepositoryIcon,
            title: repoName,
            description: t('docker.imagesSubtitle'),
            actions: [createImageButton(repoName)].filter(Boolean) as HTMLElement[],
            metaItems: [
                createProtocolMetaItem({
                    label: t('docker.imagesLabel'),
                    value: images.length,
                    icon: dockerRepositoryIcon
                }),
                createProtocolMetaItem({
                    label: t('docker.tagsLabel'),
                    value: totalTags,
                    icon: 'fileCode'
                }),
                createProtocolMetaItem({
                    label: t('docker.pullsLabel'),
                    value: totalPulls,
                    icon: 'download'
                })
            ]
        });

        const gridEl = el('div', {class: 'protocol-catalog-list'}) as HTMLElement;
        const pagerEl = el('div', {class: 'protocol-pager'}) as HTMLElement;
        const countBadge = el('span', {class: 'protocol-section-count'}, String(images.length));

        const searchInput = el('input', {
            type: 'search',
            class: 'docker-catalog-search-input',
            value: dockerCatalogQuery,
            placeholder: t('docker.searchPlaceholder'),
            'aria-label': t('docker.searchPlaceholder')
        }) as HTMLInputElement;

        const clearFilterBtn = el('button', {
            type: 'button',
            class: 'docker-catalog-search-clear',
            title: t('common.close'),
            hidden: !dockerCatalogQuery
        }, createIcon('close', {class: 'icon-svg'})) as HTMLButtonElement;

        const renderCatalogPage = (resetPage = false) => {
            if (resetPage) dockerCatalogPage = 0;
            const filtered = filterDockerCatalogImages(images, dockerCatalogQuery);
            countBadge.textContent = String(filtered.length);
            clearFilterBtn.hidden = !dockerCatalogQuery;

            createPaginatedCollection<DockerCatalogImage>({
                list: gridEl,
                pager: pagerEl,
                items: filtered,
                pageSize: dockerCatalogPageSize,
                initialPage: dockerCatalogPage,
                renderItem: (img) => createProtocolCatalogItem({
                    name: img.image_name,
                    href: `/${encodePathSegment(repoName)}/${encodeRelativePath(img.image_name)}`,
                    description: img.description || undefined,
                    version: img.latest_tag
                        ? img.latest_tag
                        : (img.tag_count ? t('docker.tagCount', {count: img.tag_count}) : undefined),
                    icon: dockerRepositoryIcon,
                    badges: [
                        img.private ? createProtocolStateBadge(t('docker.private'), 'private', 'ssl') : null,
                        img.deprecated ? createPackageDeprecationBadge() : null,
                        img.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
                    ],
                    meta: [
                        img.publisher ? createProtocolUserMeta(t('docker.publisher'), img.publisher) : null,
                        createProtocolMetaChip({icon: 'download', value: t('docker.pullCount', {count: img.pull_count || 0})}),
                        img.updated_at ? createProtocolMetaChip({icon: 'clock', value: formatDockerTimestamp(img.updated_at)}) : null
                    ]
                }, activeNavigate),
                renderEmpty: () => createProtocolEmpty({
                    text: t('docker.noImages'),
                    hint: images.length === 0 ? t('docker.createFirstHint') : undefined,
                    icon: dockerRepositoryIcon
                }),
                previousLabel: t('common.prev'),
                nextLabel: t('common.next'),
                summary: (state: object) => t('common.pagination', state as Record<string, string | number | boolean>),
                onPageChanged: (page) => {
                    dockerCatalogPage = page;
                }
            });
        };

        searchInput.addEventListener('input', () => {
            dockerCatalogQuery = searchInput.value;
            renderCatalogPage(true);
        });
        clearFilterBtn.addEventListener('click', () => {
            dockerCatalogQuery = '';
            searchInput.value = '';
            renderCatalogPage(true);
            searchInput.focus();
        });

        renderCatalogPage(false);

        const searchWrap = images.length > 0
            ? el('div', {class: 'docker-catalog-search'},
                svg('svg', {
                        'aria-hidden': 'true',
                        class: 'icon-svg docker-catalog-search-icon',
                        fill: 'none',
                        height: '15',
                        stroke: 'currentColor',
                        'stroke-linecap': 'round',
                        'stroke-linejoin': 'round',
                        'stroke-width': '2',
                        viewBox: '0 0 24 24',
                        width: '15'
                    },
                    svg('circle', {cx: '11', cy: '11', r: '7'}),
                    svg('path', {d: 'm20 20-3.5-3.5'})
                ),
                searchInput,
                clearFilterBtn
            )
            : null;

        const catalogSection = el('section', {class: 'protocol-page-section'},
            el('div', {class: 'protocol-section-header docker-catalog-header'},
                el('div', {class: 'protocol-section-header-left'},
                    el('h3', {class: 'protocol-section-title'}, t('docker.imagesTitle')),
                    countBadge
                ),
                searchWrap ? el('div', {class: 'protocol-section-actions'}, searchWrap) : null
            ),
            gridEl,
            pagerEl
        );

        await replaceRepositoryView(container, [hero, catalogSection], {duration: 280, enterDuration: 440});
    } catch (err) {
        if (seq !== dockerLoadSequence) return;
        console.error('Failed to load Docker image catalog', err);
        await replaceRepositoryView(container,
            createProtocolError({title: t('docker.loadFailed')}),
            {duration: 260, enter: false});
    }
}

/**
 * Render details, tags, README, and team collaborators for a specific Docker/OCI image.
 */
export async function renderImageDetailsView(container: HTMLElement, repoName: string, imageName: string, seq: number): Promise<void> {
    if (seq !== dockerLoadSequence || container.hidden) return;
    seq = ++dockerLoadSequence;
    const animateTeam = container.querySelector('.protocol-team-list') !== null;
    dockerUserSuggestions.detach();
    setRepositoryViewBusy(container, true);
    try {
        const response = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/images?image=${encodeURIComponent(imageName)}`);
        if (seq !== dockerLoadSequence) return;
        if (!response.ok) {
            await replaceRepositoryView(container,
                createProtocolError({
                    title: t('docker.imageNotFound'),
                    backButton: createProtocolBackLink({
                        path: `/${encodePathSegment(repoName)}`,
                        label: t('docker.backToImages'),
                        navigate: activeNavigate || undefined
                    })
                }),
                {duration: 260, enter: false});
            return;
        }

        const details = (await response.json()) as DockerImageDetailsResponse;
        if (seq !== dockerLoadSequence) return;
        const image: DockerImage = details.image || {image_name: imageName};
        const tags = details.tags || [];
        const visibleTags = tags.filter(tag => tag.review_status !== 'pending');
        const pendingTags = tags.filter(tag => tag.review_status === 'pending');
        const tagImageKey = `${repoName}/${imageName}`;
        if (dockerTagImage !== tagImageKey) {
            dockerTagImage = tagImageKey;
            dockerTagPage = 0;
            dockerPackageView = 'overview';
        }

        const members = details.members || [];
        const permissionLevel = Number(details.permission_level || 0);
        const isAdministrator = Boolean(details.administrator);
        const isDeprecated = image.deprecated === true;
        const isLocked = resourceWriteLocked(image);
        const anyVersionLocked = image.version_locked === true;
        const lockButton = (version = '', locks = image.locks) => details.moderator === true
            ? createResourceLockButton({
                locks,
                inheritedLocks: version ? image.locks || [] : [],
                name: version ? `${imageName}@${version}` : imageName,
                request: (mode: string | boolean, reason: string, reasonText: string) => apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/locks?image=${encodeURIComponent(imageName)}`, {
                    method: mode ? 'PUT' : 'DELETE', headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({version, mode, reason, reason_text: reasonText})
                }),
                onSuccess: () => renderImageDetailsView(container, repoName, imageName, seq)
            }) : null;

        const canDeprecate = !isLocked && !anyVersionLocked && (isAdministrator || permissionLevel >= 3);
        const canManageL2 = !isDeprecated && !isLocked && (isAdministrator || permissionLevel >= 2);
        const canManageL3 = !isDeprecated && !isLocked && (isAdministrator || permissionLevel >= 3);
        const canTransferOwnership = !isDeprecated && !isLocked && (isAdministrator || permissionLevel === 4);
        const canPush = !isDeprecated && !isLocked && (isAdministrator || permissionLevel >= 1);

        const pullableTag = visibleTags.find(tag => !resourceReadLocked(image, tag));
        const latestTag = pullableTag?.tag || visibleTags[0]?.tag || 'latest';

        const backBtn = createProtocolBackLink({
            path: `/${encodePathSegment(repoName)}`,
            label: t('docker.backToImages'),
            navigate: activeNavigate || undefined
        });

        const badges = [
            image.private ? createProtocolStateBadge(t('docker.private'), 'private', 'ssl') : null,
            isDeprecated ? createPackageDeprecationBadge() : null,
            image.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
        ].filter(Boolean) as HTMLElement[];

        const actions: HTMLElement[] = [];
        const lockEl = lockButton();
        if (lockEl) actions.push(lockEl);

        actions.push(createTicketReportButton({format: 'docker', repository: repoName, name: imageName},
            Boolean(image.mirrored || permissionLevel >= 4 || resourceReadLocked(image))));

        if (canDeprecate && !image.mirrored && !isDeprecated) {
            actions.push(createDeprecatePackageButton(
                () => apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/images/deprecate?image=${encodeURIComponent(imageName)}`, {method: 'PUT'}),
                () => renderImageDetailsView(container, repoName, imageName, seq)
            ));
        }

        if (canTransferOwnership && !image.mirrored) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
                onclick: () => openSuperTeamTransferDialog({
                    resourceType: 'docker_image', repository: repoName, resourceKey: imageName,
                    resourceName: imageName, currentTeamPrefix: image.super_team_prefix || ''
                })
            }, createIcon('refresh'), el('span', {}, t('review.transferOwnership'))));
        }

        if (canManageL2) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm',
                onclick: () => openDockerDescriptionDialog(repoName, imageName, image.description || '', dockerRepositoryIcon, () => {
                    void renderImageDetailsView(container, repoName, imageName, seq);
                })
            }, createIcon('edit'), el('span', {}, t('docker.editDescription'))));
        }

        if (canManageL3 && !anyVersionLocked) {
            actions.push(el('button', {
                type: 'button', class: 'pill-btn pill-btn--danger pill-btn--sm',
                onclick: async () => {
                    const confirmed = await showConfirm(t('docker.deleteImageConfirm', {image: imageName}));
                    if (!confirmed) return;
                    try {
                        const delResp = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/images?image=${encodeURIComponent(imageName)}`, {
                            method: 'DELETE'
                        });
                        if (delResp.ok) {
                            showAlert(t('docker.imageDeleted'), 'success');
                            activeNavigate?.(`/${encodePathSegment(repoName)}`);
                        } else {
                            showAlert(dockerResponseError(delResp, 'docker.deleteImageFailed'), 'error');
                        }
                    } catch (error) {
                        console.error('Failed to delete Docker image', error);
                        showAlert(t('docker.deleteImageFailed'), 'error');
                    }
                }
            }, createIcon('delete'), el('span', {}, t('docker.deleteImage'))));
        }

        const metaItems = [
            createProtocolUserMeta(t('docker.publisher'), image.publisher),
            visibleTags.length > 0 ? createProtocolMetaItem({label: t('docker.tag'), value: latestTag, icon: 'fileCode'}) : null,
            createProtocolMetaItem({
                label: t('docker.tagsLabel'),
                value: visibleTags.length,
                icon: dockerRepositoryIcon
            }),
            createProtocolMetaItem({
                label: t('docker.pullsLabel'),
                value: image.pull_count || 0,
                icon: 'download'
            }),
            (details.total_size ?? 0) > 0 ? createProtocolMetaItem({
                label: t('docker.size'),
                value: formatBytes(details.total_size ?? 0),
                icon: 'storage'
            }) : null,
            image.created_at ? createProtocolMetaItem({
                label: t('docker.created'),
                value: formatDockerTimestamp(image.created_at),
                icon: 'clock'
            }) : null,
            image.updated_at && image.updated_at !== image.created_at ? createProtocolMetaItem({
                label: t('docker.updated'),
                value: formatDockerTimestamp(image.updated_at),
                icon: 'clock'
            }) : null,
            image.super_team_prefix ? createProtocolMetaItem({
                label: t('superTeam.projectOwner'),
                value: createSuperTeamPublicLink(image.super_team_prefix),
                icon: 'identity'
            }) : null
        ];

        const hero = createProtocolHero({
            backButton: backBtn,
            kicker: t('docker.kickerImage'),
            icon: dockerRepositoryIcon,
            title: imageName,
            version: visibleTags.length > 0 ? latestTag : null,
            badges,
            actions,
            description: image.description || t('docker.noDescription'),
            metaItems
        });

        const host = window.location.host;
        const commandTabs = buildDockerCommandTabs(host, repoName, imageName, latestTag, canPush);
        const commandsSection = createProtocolCommandSection({
            title: t('docker.pullCommand'),
            subtitle: t('docker.pushGuidance'),
            tabs: commandTabs,
            active: visibleTags.length === 0 && canPush ? 'docker-push' : 'docker-pull'
        });

        const factsSection = createProtocolFactsSection(
            t('docker.overview'),
            [
                {
                    label: t('docker.publisher'),
                    value: image.publisher ? createUserIdentity(image.publisher) : t('docker.unspecifiedPublisher')
                },
                {label: t('docker.latestTagLabel'), value: visibleTags.length > 0 ? latestTag : '-'},
                {label: t('docker.tagsLabel'), value: visibleTags.length},
                {label: t('docker.pullsLabel'), value: image.pull_count || 0},
                {
                    label: t('docker.size'),
                    value: (details.total_size ?? 0) > 0 ? formatBytes(details.total_size ?? 0) : '-'
                },
                {label: t('docker.created'), value: image.created_at ? formatDockerTimestamp(image.created_at) : '-'},
                {label: t('docker.updated'), value: image.updated_at ? formatDockerTimestamp(image.updated_at) : '-'}
            ]
        );

        let editReadmeBtn: HTMLElement | null = null;
        if (canManageL2) {
            editReadmeBtn = el('button', {
                class: 'pill-btn pill-btn--soft pill-btn--sm',
                type: 'button',
                onclick: () => {
                    openDockerReadmeDialog(repoName, imageName, image.readme || '', dockerRepositoryIcon, (newReadme) => {
                        image.readme = newReadme;
                        void renderImageDetailsView(container, repoName, imageName, seq);
                    });
                }
            }, createIcon('edit'), el('span', {}, t('docker.editReadme')));
        }

        const readmeMarkdown = String(image.readme || '').trim();
        const descriptionFallback = String(image.description || '').trim();
        const readmeSection = readmeMarkdown || String(image.description || '').trim() || canManageL2
            ? (readmeMarkdown
                ? createProtocolReadmeSection(image.readme || '', {
                    title: t('docker.readme'),
                    actions: editReadmeBtn
                })
                : el('section', {class: 'protocol-page-section'},
                    el('div', {class: 'protocol-section-header'},
                        el('h3', {class: 'protocol-section-title'}, t('docker.readme')),
                        editReadmeBtn
                    ),
                    descriptionFallback
                        ? el('p', {class: 'docker-overview-description-fallback'}, descriptionFallback)
                        : createProtocolEmpty({
                            text: t('docker.noReadme'),
                            icon: 'fileText'
                        })
                ))
            : null;

        const awaitingNotice = visibleTags.length === 0 && !isDeprecated
            ? el('div', {class: 'docker-awaiting-notice', role: 'status'},
                createIcon(pendingTags.length > 0 ? 'clock' : 'upload', {class: 'icon-svg'}),
                el('span', {}, pendingTags.length > 0 ? t('docker.awaitingReview') : t('docker.awaitingFirstPush'))
            )
            : null;

        const overviewContent = [
            createProtocolSplitLayout(
                [readmeSection],
                [commandsSection, factsSection]
            )
        ];

        const tagRows = tags.map(tObj => {
            const pendingReview = tObj.review_status === 'pending';
            const shortDigest = tObj.digest ? shortenDockerDigest(tObj.digest, 19) : '';
            const sizeStr = (tObj.size ?? 0) > 0 ? formatBytes(tObj.size ?? 0) : '';
            const timeStr = tObj.updated_at
                ? formatDockerTimestamp(tObj.updated_at)
                : (tObj.created_at ? formatDockerTimestamp(tObj.created_at) : '');

            const digestPill = shortDigest
                ? el('button', {
                    type: 'button',
                    class: 'docker-tag-digest',
                    title: `${tObj.digest} (${t('docker.copyDigest')})`,
                    onclick: (e: MouseEvent) => triggerDockerCopy(e.currentTarget as HTMLElement, tObj.digest!)
                }, createIcon('fileHash', {class: 'icon-svg'}), el('span', {}, shortDigest))
                : null;

            const actionsWrap: HTMLElement[] = [];
            if (!pendingReview) {
                if (!resourceReadLocked(image, tObj)) {
                    const tagPullCmd = `docker pull ${host}/${repoName}/${imageName}:${tObj.tag}`;
                    actionsWrap.push(el('button', {
                        class: 'pill-btn pill-btn--soft pill-btn--sm',
                        type: 'button',
                        title: t('docker.copyPull'),
                        onclick: (e: MouseEvent) => triggerDockerCopy(e.currentTarget as HTMLElement, tagPullCmd)
                    }, createIcon('copy'), el('span', {}, t('details.copy'))));
                }

                actionsWrap.push(el('button', {
                    class: 'pill-btn pill-btn--soft pill-btn--sm',
                    type: 'button',
                    title: t('docker.inspect'),
                    onclick: () => openDockerManifestDialog({
                        repoName,
                        imageName,
                        digest: tObj.digest,
                        tag: tObj.tag,
                        icon: dockerRepositoryIcon,
                        isCurrent: () => seq === dockerLoadSequence
                    })
                }, createIcon('eye'), el('span', {}, t('docker.inspect'))));

                const manageLock = lockButton(tObj.digest, tObj.locks);
                if (manageLock) actionsWrap.push(manageLock);

                actionsWrap.push(createTicketReportButton({
                    format: 'docker', repository: repoName,
                    name: imageName, version: tObj.digest
                }, Boolean(image.mirrored || tObj.mirrored || permissionLevel >= 4 || resourceReadLocked(image, tObj))));
            }

            if (canManageL2 && !resourceWriteLocked(tObj) && !pendingReview) {
                actionsWrap.push(el('button', {
                    class: 'pill-btn pill-btn--danger pill-btn--sm',
                    type: 'button',
                    title: t('docker.deleteTag'),
                    onclick: async () => {
                        const confirmed = await showConfirm(t('docker.deleteTagConfirm', {
                            tag: tObj.tag,
                            image: imageName
                        }));
                        if (!confirmed) return;
                        try {
                            const delResp = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/tags?image=${encodeURIComponent(imageName)}&tag=${encodeURIComponent(tObj.tag)}`, {
                                method: 'DELETE'
                            });
                            if (delResp.ok) {
                                showAlert(t('docker.tagDeleted'), 'success');
                                void renderImageDetailsView(container, repoName, imageName, seq);
                            } else {
                                showAlert(dockerResponseError(delResp, 'docker.deleteTagFailed'), 'error');
                            }
                        } catch (error) {
                            console.error('Failed to delete Docker tag', error);
                            showAlert(t('docker.deleteTagFailed'), 'error');
                        }
                    }
                }, createIcon('delete'), el('span', {}, t('common.delete'))));
            }

            return createProtocolVersionRow({
                title: tObj.tag,
                badges: [
                    pendingReview ? createProtocolStateBadge(t('docker.reviewPending'), 'pending') : null,
                    tObj.mirrored ? createProtocolMirrorBadge(t('common.fromMirror')) : null
                ],
                summary: [
                    digestPill,
                    sizeStr ? createProtocolMetaChip({icon: 'storage', value: sizeStr}) : null,
                    tObj.publisher ? createProtocolUserMeta(t('docker.publisher'), tObj.publisher) : null,
                    timeStr ? createProtocolMetaChip({icon: 'clock', value: timeStr}) : null
                ],
                actions: actionsWrap,
                notices: tObj.locks ? [createResourceLockNotices(tObj.locks)] : []
            });
        });

        const tagsSection = el('section', {class: 'protocol-page-section'},
            el('div', {class: 'protocol-section-header'},
                el('div', {class: 'protocol-section-header-left'},
                    el('h3', {class: 'protocol-section-title'}, t('docker.tagsTitle')),
                    el('span', {class: 'protocol-section-count'}, String(tags.length))
                )
            ),
            createProtocolVersionList({
                items: tagRows,
                pageSize: dockerTagPageSize,
                initialPage: dockerTagPage,
                emptyText: t('docker.noTags'),
                renderItem: (row) => row,
                onPageChanged: (page) => {
                    dockerTagPage = page;
                }
            })
        );

        const teamSection = (members.length > 0 || canManageL3)
            ? createProtocolTeamSection({
                title: t('docker.teamTitle'),
                count: members.length,
                members: members.map(m => ({
                    username: m.username,
                    userId: m.user_id,
                    level: Number(m.level ?? 1),
                    addedAt: m.added_at
                })),
                canManage: canManageL3,
                canLeave: (member) => Number(member.level ?? 0) !== 4,
                levelLabel: (lvl) => `L${lvl} — ${dockerPermissionLabel(lvl)}`,
                editableLevels: (m) => m.level === 4 && !canTransferOwnership ? [] : [0, 1, 2, 3].concat(canTransferOwnership ? [4] : []),
                isProtected: (m) => m.level === 4 && !canTransferOwnership,
                protectedLabel: dockerPermissionLabel(4),
                onLevelChange: async (member, level) => {
                    const previousLevel = member.level;
                    const currentUsername = String(localStorage.getItem('username') || '').trim().toLowerCase();
                    const transfersOwnership = level === 4 && permissionLevel === 4 &&
                        member.username.toLowerCase() !== currentUsername;
                    if (transfersOwnership) {
                        const displayName = await resolveUserDisplayName(member.username);
                        const confirmed = await showConfirm(t('team.transferOwnershipConfirm', {name: displayName}), {
                            title: t('team.transferOwnership'), confirmText: t('team.transferOwnership')
                        });
                        if (!confirmed) {
                            member.level = previousLevel;
                            await renderImageDetailsView(container, repoName, imageName, seq);
                            return;
                        }
                    }
                    try {
                        const memberReference = member.userId || member.username;
                        const resp = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/owners/${encodeURIComponent(memberReference)}?image=${encodeURIComponent(imageName)}`, {
                            method: 'PUT',
                            headers: {'Content-Type': 'application/json'},
                            body: JSON.stringify({level})
                        });
                        if (!resp.ok) throw new Error(dockerResponseError(resp, 'docker.updateMemberFailed'));
                        member.level = level;
                        showAlert(t('docker.memberUpdated'), 'success');
                        await renderImageDetailsView(container, repoName, imageName, seq);
                    } catch (error) {
                        member.level = previousLevel;
                        console.error('Failed to update Docker team permission', error);
                        showAlert(error instanceof Error ? error.message : t('docker.updateMemberFailed'), 'error');
                        await renderImageDetailsView(container, repoName, imageName, seq);
                    }
                },
                onRemove: async (member, isSelf) => {
                    const displayName = isSelf ? '' : await resolveUserDisplayName(member.username);
                    const confirmed = await showConfirm(
                        isSelf ? t('team.leaveConfirm') : t('docker.removeMemberConfirm', {name: displayName}), {
                            title: isSelf ? t('team.leave') : t('docker.removeMember'),
                            confirmText: isSelf ? t('team.leave') : t('common.remove'),
                            danger: true
                        });
                    if (!confirmed) return;
                    const memberReference = member.userId || member.username;
                    const resp = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/owners/${encodeURIComponent(memberReference)}?image=${encodeURIComponent(imageName)}`, {
                        method: 'DELETE'
                    });
                    if (!resp.ok) {
                        showAlert(dockerResponseError(resp, 'docker.removeMemberFailed'), 'error');
                        return;
                    }
                    showAlert(isSelf ? t('team.left') : t('docker.memberRemoved'), 'success');
                    if (isSelf) {
                        activeNavigate?.(`/${encodePathSegment(repoName)}`);
                        return;
                    }
                    await renderImageDetailsView(container, repoName, imageName, seq);
                },
                invite: canManageL3 ? {
                    levels: [0, 1, 2, 3].concat(canTransferOwnership ? [4] : []),
                    defaultLevel: 1,
                    heading: t('docker.teamTitle'),
                    placeholder: t('docker.invitePlaceholder'),
                    submitLabel: t('docker.invite'),
                    suggestions: dockerUserSuggestions,
                    onSubmit: async (username, level) => {
                        const currentUser = localStorage.getItem('username') || '';
                        if (currentUser && username.toLowerCase() === currentUser.toLowerCase()) {
                            return t('docker.cannotInviteSelf');
                        }
                        try {
                            const inviteResp = await apiRequest(`/api/docker/repositories/${encodeURIComponent(repoName)}/owners?image=${encodeURIComponent(imageName)}`, {
                                method: 'POST',
                                headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({users: [username], level})
                            });
                            if (inviteResp.ok) {
                                showAlert(t('docker.inviteSent', {name: username}), 'success');
                                await renderImageDetailsView(container, repoName, imageName, seq);
                            } else {
                                return dockerResponseError(inviteResp, 'docker.sendInviteFailed', {name: username});
                            }
                        } catch {
                            return t('docker.sendInviteFailed');
                        }
                    }
                } : null,
                animate: animateTeam
            })
            : null;

        const detail = createPackageDetailTabs({
            id: 'docker-package-detail', active: dockerPackageView,
            tabs: [
                {id: 'overview', label: t('docker.overview'), content: overviewContent},
                {id: 'tags', label: t('docker.tagsTitle'), content: [tagsSection]},
                {id: 'team', label: t('docker.teamTitle'), content: [teamSection].filter(Boolean) as HTMLElement[]},
            ],
            onChange: (value: string) => {
                dockerPackageView = value;
            },
        });

        await replaceRepositoryView(container,
            [
                hero,
                createResourceLockNotices(image.locks),
                isDeprecated ? createPackageDeprecationNotice() : null,
                awaitingNotice,
                detail
            ].filter(Boolean) as HTMLElement[],
            {duration: 280, enterDuration: 440});
    } catch (err) {
        if (seq !== dockerLoadSequence) return;
        console.error('Failed to load Docker image details', err);
        await replaceRepositoryView(container,
            createProtocolError({
                title: t('docker.imageNotFound'),
                backButton: createProtocolBackLink({
                    path: `/${encodePathSegment(repoName)}`,
                    label: t('docker.backToImages'),
                    navigate: activeNavigate || undefined
                })
            }),
            {duration: 260, enter: false});
    }
}

/**
 * Main render function called by browser router for Docker / OCI repositories.
 */
export async function renderDockerRepository(path: string, _repoDetails: unknown, navigateToPath: (p: string) => void): Promise<void> {
    ensureDockerLanguageSync();
    const seq = ++dockerLoadSequence;
    const container = ensureDockerContainer();
    container.hidden = false;

    activeNavigate = navigateToPath;
    activePath = path;
    const pathParts = path.split('/').filter(Boolean).map(decodePathSegment);
    const repoName = pathParts[0] || '';
    activeRepository = repoName;
    const imageName = pathParts.slice(1).join('/');

    if (!container.firstElementChild) {
        container.replaceChildren(createProtocolLoading());
    }

    if (!imageName) {
        await renderCatalogView(container, repoName, seq);
    } else {
        await renderImageDetailsView(container, repoName, imageName, seq);
    }
}
