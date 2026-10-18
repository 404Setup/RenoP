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
import {el} from '@renop/ui/dom';
import {CleanupFunction, renderDocs} from './docs.ts';

export interface RenderAPIOptions {
    root: HTMLElement;
    params: { splat?: string };
    soft?: boolean;
}

/** Render API documentation view while preserving the selected article in the URL. */
export async function renderAPI({root, params, soft = false}: RenderAPIOptions): Promise<CleanupFunction> {
    const slug = (params.splat || '').replace(/^\/+|\/+$/g, '');
    let content = root.querySelector('.api-content') as HTMLElement | null;
    if (!soft || !content) {
        root.replaceChildren(el('header', {class: 'page-hero'},
            el('h1', {'data-i18n': 'api.title'}, t('api.title')),
            el('p', {'data-i18n': 'api.lead'}, t('api.lead'))));
        content = el('div', {class: 'api-content'});
        root.append(content);
    }
    document.title = `${t('api.title')} — RenoP`;
    return renderDocs({root: content, params: {splat: slug ? `api/${slug}` : ''}, soft, section: 'api'});
}
