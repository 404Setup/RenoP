/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {createButton} from '@renop/ui/button';
import {el} from '@renop/ui/dom';

export interface ApiHeadline {
    kind: 'request' | 'response';
    label: string;
    detail: string;
}

export interface ApiExampleLabels {
    copy: string;
    copied: string;
    failed: string;
}

export function apiExampleHeadline(language: string, source: string): ApiHeadline | null {
    if (!['http', 'request', 'response'].includes(language)) return null;
    const firstLine = String(source).split(/\r?\n/u)[0].trim();
    const request = firstLine.match(/^(GET|HEAD|POST|PUT|PATCH|DELETE|OPTIONS)\s+(\S+)(?:\s+HTTP\/\d(?:\.\d)?)?$/u);
    if (request) return {kind: 'request', label: request[1], detail: request[2]};
    const response = firstLine.match(/^HTTP\/\d(?:\.\d)?\s+(\d{3})(?:\s+(.+))?$/u);
    return response ? {kind: 'response', label: response[1], detail: response[2] || ''} : null;
}

export function mountAPIExamples(root: ParentNode, labels: ApiExampleLabels): void {
    for (const example of root.querySelectorAll<HTMLElement>('.docs-api-example')) {
        const caption = example.querySelector('figcaption');
        const code = example.querySelector('pre code');
        if (!caption || !code || example.dataset.apiMounted) continue;
        example.dataset.apiMounted = 'true';
        const status = el('span', {class: 'docs-api-copy-status', role: 'status', 'aria-live': 'polite'});
        const button = createButton(labels.copy, {
            class: 'pill-btn docs-api-copy',
            onClick: async () => {
                button.disabled = true;
                status.textContent = '';
                try {
                    if (!globalThis.navigator?.clipboard?.writeText) throw new Error('Clipboard unavailable');
                    await globalThis.navigator.clipboard.writeText(code.textContent || '');
                    status.textContent = labels.copied;
                } catch {
                    status.textContent = labels.failed;
                } finally {
                    button.disabled = false;
                }
            }
        });
        caption.append(el('span', {class: 'docs-api-actions'}, button, status));
    }
}
