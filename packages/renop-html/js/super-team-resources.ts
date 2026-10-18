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
import {morphElementHeight} from '@renop/ui/height-anim';
import {createLoadingState} from '@renop/ui/loading';
import {fetchProto} from './api.js';
import {createIcon} from './components.js';
import {t} from './i18n.js';
import {packageResourceTarget} from './profile-links.js';
import {getRepositoryFormat} from './repository-formats.js';
import {localizedResponseError} from './response-errors.js';
import {SuperTeamResourcesResponse, type SuperTeamResourcesResponseData} from '@renop/proto';

const resourcePageSize = 8;
const resourceFormats: ReadonlyArray<readonly [string, string]> = Object.freeze([
    ['maven', 'profile.mavenDomains'],
    ['cargo', 'profile.cargoPackages'],
    ['docker', 'profile.dockerImages'],
    ['npm', 'profile.npmPackages'],
]);

export interface SuperTeamResource {
    name?: string;
    description?: string;
    repository?: string;
    format?: string;
    archived?: boolean;

    [key: string]: string | number | boolean | undefined;
}

/**
 * Navigate one package link through the application shell.
 */
function openResource(event: MouseEvent): void {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const target = event.currentTarget as HTMLAnchorElement | null;
    const href = target?.getAttribute('href');
    if (!href) return;
    event.preventDefault();
    window.history.pushState(null, '', href);
    window.dispatchEvent(new PopStateEvent('popstate'));
}

/**
 * Render one resource row.
 */
function resourceRow(resource: SuperTeamResource): HTMLAnchorElement {
    const link = el('a', {class: 'super-team-resource-row', href: packageResourceTarget(resource)},
        el('span', {class: 'super-team-resource-main'},
            el('strong', {}, resource.name || ''),
            el('span', {}, resource.description || resource.repository || t('superTeam.noDescription'))
        ),
        el('span', {class: 'super-team-resource-meta'},
            resource.repository ? el('code', {}, resource.repository) : null,
            resource.archived ? el('span', {class: 'super-team-resource-archived'},
                t(resource.format === 'npm' ? 'npm.archived' : 'cargo.archived')) : null,
            createIcon('chevron')
        )
    ) as HTMLAnchorElement;
    link.addEventListener('click', openResource);
    return link;
}

/**
 * Load one server-backed resource page.
 */
async function loadResourcePage(prefix: string, format: string, panel: HTMLElement, offset: number = 0): Promise<void> {
    const list = panel.querySelector('.super-team-resource-list') as HTMLElement | null;
    const pager = panel.querySelector('.super-team-resource-pager') as HTMLElement | null;
    if (!list || !pager) return;
    const sequence = (Number(panel.dataset.loadSequence) || 0) + 1;
    panel.dataset.loadSequence = String(sequence);
    try {
        const {response, data: payload} = await fetchProto<SuperTeamResourcesResponseData>(
            `/api/super-teams/${encodeURIComponent(prefix)}/resources` +
            `?format=${encodeURIComponent(format)}&limit=${resourcePageSize}&offset=${offset}`,
            SuperTeamResourcesResponse
        );
        if (!panel.isConnected || panel.dataset.loadSequence !== String(sequence)) return;
        if (!response.ok || !payload) throw await localizedResponseError(response, 'superTeam.resourcesLoadFailed');
        const resources = (Array.isArray(payload.resources) ? payload.resources : []) as SuperTeamResource[];
        const total = Math.max(0, Number(payload.total) || 0);
        if (total === 0) {
            const section = panel.closest('.super-team-resources-section');
            panel.remove();
            if (section && !section.querySelector('.super-team-resource-panel')) section.remove();
            return;
        }
        const currentOffset = offset >= total ? Math.max(0,
            Math.floor((total - 1) / resourcePageSize) * resourcePageSize) : offset;
        if (currentOffset !== offset) {
            await loadResourcePage(prefix, format, panel, currentOffset);
            return;
        }
        await morphElementHeight(list, () => list.replaceChildren(...resources.map(resourceRow)), {duration: 260});
        const page = Math.floor(currentOffset / resourcePageSize);
        const pages = Math.max(1, Math.ceil(total / resourcePageSize));
        pager.replaceChildren();
        if (pages > 1) {
            const summary = t('superTeam.pageSummary', {page: page + 1, pages, total});
            pager.append(
                el('button', {
                    type: 'button', class: 'renop-pagination-btn', disabled: page === 0,
                    onclick: () => void loadResourcePage(prefix, format, panel,
                        Math.max(0, currentOffset - resourcePageSize))
                }, t('common.prev')),
                el('span', {class: 'renop-pagination-summary'}, summary),
                el('button', {
                    type: 'button', class: 'renop-pagination-btn', disabled: page >= pages - 1,
                    onclick: () => void loadResourcePage(prefix, format, panel, currentOffset + resourcePageSize)
                }, t('common.next'))
            );
            pager.setAttribute('aria-label', summary);
        }
    } catch (error) {
        if (!panel.isConnected || panel.dataset.loadSequence !== String(sequence)) return;
        console.error(`Failed to load ${format} global team resources`, error);
        pager.replaceChildren();
        await morphElementHeight(list, () => list.replaceChildren(
            el('div', {class: 'super-team-state is-error'}, t('superTeam.resourcesLoadFailed'))
        ), {duration: 240});
    }
}

/**
 * Build the bounded cross-format resource collection for one global team.
 */
export function createSuperTeamResourcesSection(prefix: string): HTMLElement {
    const panels = resourceFormats.map(([format, titleKey]) => {
        const descriptor = getRepositoryFormat(format);
        const panel = el('section', {class: `super-team-resource-panel is-${format}`},
            el('header', {},
                el('span', {class: 'super-team-resource-icon', 'aria-hidden': 'true'},
                    createIcon(descriptor.icon || 'repositoryFiles')),
                el('h3', {}, t(titleKey))
            ),
            el('div', {class: 'super-team-resource-list'},
                createLoadingState(t('common.loading'), 'super-team-state')
            ),
            el('nav', {class: 'renop-pagination super-team-resource-pager'})
        );
        void loadResourcePage(prefix, format, panel);
        return panel;
    });
    return el('section', {class: 'super-team-resources-section'},
        el('header', {class: 'super-team-resources-header'},
            el('h2', {}, t('superTeam.resourcesTitle')),
            el('p', {}, t('superTeam.resourcesSubtitle'))
        ),
        el('div', {class: 'super-team-resources-grid'}, ...panels)
    );
}
