/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

/*
 * Markdown rendering + automatic heading IDs / TOC extraction.
 */

import {marked, type Token, type Tokens} from 'marked';
import {apiExampleHeadline} from './api-examples.ts';

marked.setOptions({
    gfm: true,
    breaks: false,
});

function escapeHTML(value: string | number): string {
    return String(value).replace(/[&<>"']/g, (character) => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#39;'
    }[character] || character));
}

function safeURL(value: string): string | null {
    if (/[\u0000-\u0020\u007f]/u.test(value) || value.includes('\\')) return null;
    try {
        const parsed = new URL(value, 'https://docs.invalid/');
        if (!['http:', 'https:', 'mailto:'].includes(parsed.protocol) || parsed.username || parsed.password) return null;
        return value;
    } catch {
        return null;
    }
}

/**
 * Convert heading text into a URL-safe fragment id.
 */
function slugify(text: string): string {
    return String(text)
        .replace(/<[^>]*>/g, '')
        .trim()
        .toLowerCase()
        .replace(/[^\p{L}\p{N}\s\-_/]/gu, '')
        .replace(/[\s_/]+/g, '-')
        .replace(/-+/g, '-')
        .replace(/^-|-$/g, '') || 'section';
}

/**
 * Strip optional YAML front matter for display.
 */
export function stripFrontMatter(raw: string): string {
    if (!raw.startsWith('---')) return raw;
    const end = raw.indexOf('\n---', 3);
    if (end === -1) return raw;
    return raw.slice(end + 4).replace(/^\r?\n/, '');
}

/**
 * Extract visible heading text from Marked inline tokens without retaining
 * emphasis delimiters, link destinations, or inline HTML tags.
 */
function headingText(tokens: Token[] | undefined, fallback: string): string {
    const visit = (items: Token[]): string => items.map((token) => {
        if ('tokens' in token && Array.isArray(token.tokens) && token.tokens.length > 0) {
            return visit(token.tokens);
        }
        if ('text' in token && typeof token.text === 'string') return token.text;
        return typeof token.raw === 'string' ? token.raw : '';
    }).join('');
    const text = Array.isArray(tokens) && tokens.length > 0 ? visit(tokens) : String(fallback || '');
    return text.replace(/<[^>]*>/g, '').trim();
}

export interface TocEntry {
    id: string;
    text: string;
    level: number;
}

export interface MarkdownRenderResult {
    html: string;
    toc: TocEntry[];
}

/**
 * Render GitHub-flavored markdown to HTML and collect h2/h3 TOC entries with stable ids.
 */
export function renderMarkdown(source?: string): MarkdownRenderResult {
    const body = stripFrontMatter(source || '');
    const toc: TocEntry[] = [];
    const used = new Map<string, number>();

    const renderer = new marked.Renderer();

    renderer.html = ({text}: Tokens.HTML | Tokens.Tag) => escapeHTML(text);
    renderer.link = function link(this: InstanceType<typeof marked.Renderer>, {
        href,
        title,
        tokens
    }: Tokens.Link): string {
        const label = String(this.parser.parseInline(tokens) || '');
        const target = safeURL(href);
        if (target === null) return label;
        const titleAttribute = title ? ` title="${escapeHTML(title)}"` : '';
        return `<a href="${escapeHTML(target)}"${titleAttribute} rel="noopener noreferrer">${label}</a>`;
    };
    renderer.image = ({href, title, text}: Tokens.Image) => {
        const target = safeURL(href);
        if (target === null || /^mailto:/i.test(target)) return escapeHTML(text);
        return `<img src="${escapeHTML(target)}" alt="${escapeHTML(text)}"${title ? ` title="${escapeHTML(title)}"` : ''} loading="lazy">`;
    };
    const originalCode = renderer.code.bind(renderer);
    renderer.code = function code(this: InstanceType<typeof marked.Renderer>, token: Tokens.Code) {
        const language = String(token.lang || '').split(/\s/u)[0].toLowerCase();
        const rendered = originalCode(token);
        if (!['http', 'request', 'response', 'curl', 'json', 'protobuf', 'proto'].includes(language)) return rendered;
        const title = String(token.lang || '').slice(language.length).trim();
        const headline = apiExampleHeadline(language, token.text);
        const summary = headline ? `<div class="docs-api-start-line"><span class="docs-api-method">${escapeHTML(headline.label)}</span><code>${escapeHTML(headline.detail)}</code></div>` : '';
        return `<figure class="docs-api-example"><figcaption>${escapeHTML(language.toUpperCase())}${title ? ` · ${escapeHTML(title)}` : ''}</figcaption>${summary}${rendered}</figure>\n`;
    };

    renderer.heading = function heading(this: InstanceType<typeof marked.Renderer>, {
        tokens,
        depth,
        text
    }: Tokens.Heading): string {
        const plain = headingText(tokens, text);
        let id = slugify(plain);
        const n = used.get(id) || 0;
        used.set(id, n + 1);
        if (n > 0) id = `${id}-${n}`;

        if (depth >= 2 && depth <= 3) {
            toc.push({id, text: plain, level: depth});
        }

        const inner = String(this.parser.parseInline(tokens) || '');
        return `<h${depth} id="${id}">${inner}</h${depth}>\n`;
    };

    const originTable = renderer.table.bind(renderer);
    renderer.table = function table(this: InstanceType<typeof marked.Renderer>, token: Tokens.Table) {
        const inner = originTable(token);
        return `<div class="docs-table-wrap">${inner}</div>\n`;
    };

    let html: string;
    try {
        const parsed = marked.parse(body, {renderer});
        html = typeof parsed === 'string' ? parsed : String(parsed);
    } catch {
        html = `<pre>${escapeHTML(body)}</pre>`;
    }

    return {html, toc};
}
