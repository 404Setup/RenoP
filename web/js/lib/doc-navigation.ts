/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

export interface DocItem {
    slug: string;
    title?: string;
    description?: string;
    categorySlug?: string;

    [key: string]: string | undefined;
}

export interface DocCategory {
    slug: string;
    name: string;
    docs: DocItem[];
}

export interface DocBundle {
    categories: DocCategory[];
    docs: DocItem[];
}

const apiTopics: Array<[string, string[]]> = [
    ['start', ['README', 'client-integration']],
    ['identity', ['authentication', 'tokens', 'login-security', 'oauth-server']],
    ['packages', ['storage', 'maven', 'cargo', 'npm', 'docker', 'gpg']],
    ['operations', ['settings', 'status', 'updater', 'logs', 'statistics', 'rate-limit']],
    ['collaboration', ['global-teams', 'tickets', 'messages', 'traffic', 'publication-quotas']],
];

export function documentationCategories(
    bundle: DocBundle,
    section: string,
    translate: (key: string) => string
): DocCategory[] {
    if (section !== 'api') return bundle.categories;
    const remaining = new Map<string, DocItem>(bundle.docs.map(doc => [doc.slug, doc]));
    const categories: DocCategory[] = [];
    for (const [topic, slugs] of apiTopics) {
        const docs: DocItem[] = [];
        for (const slug of slugs) {
            const item = remaining.get(`api/${slug}`);
            if (item) docs.push(item);
        }
        for (const doc of docs) remaining.delete(doc.slug);
        if (docs.length) categories.push({slug: topic, name: translate(`api.topic.${topic}`), docs});
    }
    if (remaining.size) {
        categories.push({slug: 'other', name: translate('docs.categories'), docs: [...remaining.values()]});
    }
    return categories;
}

export function filterDocumentation(categories: DocCategory[], query: string): DocCategory[] {
    const words = query.normalize('NFKC').toLowerCase().trim().split(/\s+/).filter(Boolean);
    if (!words.length) return categories;
    return categories.map(category => ({
        ...category,
        docs: category.docs.filter(doc => {
            const text = [category.name, doc.title, doc.description, doc.slug]
                .filter(Boolean)
                .join(' ')
                .normalize('NFKC')
                .toLowerCase();
            return words.every(word => text.includes(word));
        }),
    })).filter(category => category.docs.length > 0);
}
