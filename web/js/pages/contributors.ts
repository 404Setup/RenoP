/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {t} from '../i18n.ts';
import {clear, el} from '@renop/ui/dom';
import {Contributor, fetchContributors, GITHUB_REPO} from '../lib/official.ts';

export interface RouteContext {
    root: HTMLElement;
}

export type CleanupFunction = () => void;

/**
 * Render the contributors page: load GitHub contributors and show a card grid.
 */
export async function renderContributors({root}: RouteContext): Promise<CleanupFunction> {
    root.innerHTML = '';
    document.title = `RenoP — ${t('contributors.title')}`;

    root.appendChild(
        el('header', {class: 'page-hero'},
            el('h1', {}, t('contributors.title')),
            el('p', {}, t('contributors.lead')),
        ),
    );

    const meta = el('p', {class: 'contributors-meta muted'},
        t('contributors.source', {repo: GITHUB_REPO}),
    );
    root.appendChild(meta);

    const grid = el('div', {class: 'contributors-grid'},
        el('p', {class: 'contributors-loading'}, t('contributors.loading')),
    );
    root.appendChild(grid);

    let cancelled = false;

    try {
        const list: Contributor[] = await fetchContributors();
        if (cancelled) return () => {
            cancelled = true;
        };

        clear(grid);
        if (!list.length) {
            grid.appendChild(el('p', {class: 'contributors-empty'}, t('contributors.empty')));
        } else {
            for (const c of list) {
                const card = el('a', {
                        class: 'card contributor-card',
                        href: c.htmlUrl,
                        target: '_blank',
                        rel: 'noopener noreferrer',
                        title: c.login,
                    },
                    el('img', {
                        class: 'contributor-avatar',
                        src: c.avatarUrl,
                        alt: '',
                        loading: 'lazy',
                        width: '64',
                        height: '64',
                    }),
                    el('div', {class: 'contributor-info'},
                        el('span', {class: 'contributor-login'}, c.login),
                        el('span', {class: 'contributor-commits muted'},
                            t('contributors.commits', {count: c.contributions}),
                        ),
                    ),
                );
                grid.appendChild(card);
            }
        }

        const note = el('p', {class: 'contributors-note muted'}, t('contributors.note'));
        root.appendChild(note);
    } catch (err) {
        if (cancelled) return () => {
            cancelled = true;
        };
        console.error(err);
        clear(grid);
        grid.appendChild(el('p', {class: 'contributors-error'}, t('contributors.loadError')));
        grid.appendChild(
            el('p', {class: 'contributors-note'},
                el('a', {
                    href: `https://github.com/${GITHUB_REPO}/graphs/contributors`,
                    target: '_blank',
                    rel: 'noopener noreferrer',
                }, t('contributors.viewOnGithub')),
            ),
        );
    }

    return () => {
        cancelled = true;
    };
}
