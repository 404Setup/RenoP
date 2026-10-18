/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {docURL} from '../lib/doc-routes.ts';
import {DocBundle, DocCategory, DocItem, documentationCategories, filterDocumentation} from '../lib/doc-navigation.ts';
import {getDocsLocale, t} from '../i18n.ts';
import {clear, el, retriggerClass} from '@renop/ui/dom';
import {renderMarkdown} from '../lib/markdown.ts';
import {mountAPIExamples} from '../lib/api-examples.ts';
import {morphElementHeight, prefersReducedMotion} from '@renop/ui/height-anim';

export interface DocsIndexData {
    docs?: DocItem[];
    categories?: DocCategory[];
    locales?: Record<string, DocBundle>;
    defaultLocale?: string;
}

export interface TocHeading {
    id: string;
    text: string;
    level: number;
}

export interface SidebarElement extends HTMLElement {
    _docsMql?: MediaQueryList;
    _docsOnBreakpoint?: () => void;
}

export interface DocsShell {
    layout: HTMLElement;
    sidebar: SidebarElement;
    main: HTMLElement;
    tocSlot: HTMLElement;
    hero: HTMLElement;
    locale: string;
}

export interface RenderDocsOptions {
    root: HTMLElement;
    params: { splat?: string };
    soft?: boolean;
    section?: 'docs' | 'api';
}

export type CleanupFunction = () => void;

const indexCache = new Map<string, DocsIndexData>();
let tocObserver: IntersectionObserver | null = null;

/** In-memory shell refs for soft navigation within /docs*. */
let shell: DocsShell | null = null;

/**
 * Load and cache the docs index JSON (`/content/docs-index.json`).
 */
async function loadIndex(section: string): Promise<DocsIndexData> {
    if (indexCache.has(section)) return indexCache.get(section)!;
    const res = await fetch(`/content/${section}-index.json`, {cache: 'no-cache'});
    if (!res.ok) throw new Error('docs index missing');
    const index: DocsIndexData = await res.json();
    indexCache.set(section, index);
    return index;
}

/**
 * Resolve docs + categories for a locale from the index (supports multi-locale and legacy shapes).
 */
function localeBundle(index: DocsIndexData | null | undefined, locale: string): DocBundle {
    if (!index) return {docs: [], categories: []};
    if (index.locales) {
        return index.locales[locale] || index.locales[index.defaultLocale || 'en-US'] || {docs: [], categories: []};
    }
    return {docs: index.docs || [], categories: index.categories || []};
}

/**
 * Find document metadata by slug, preferring the primary bundle then fallback.
 */
function resolveDocMeta(bundle: DocBundle, fallbackBundle: DocBundle, slug: string): DocItem | null {
    return bundle.docs.find((d) => d.slug === slug)
        || fallbackBundle.docs.find((d) => d.slug === slug)
        || null;
}

/**
 * Sidebar expand/collapse chevron SVG.
 */
function chevronSvg(): SVGSVGElement {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'docs-sidebar-chevron');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('width', '16');
    svg.setAttribute('height', '16');
    svg.setAttribute('fill', 'none');
    svg.setAttribute('stroke', 'currentColor');
    svg.setAttribute('stroke-width', '2.2');
    svg.setAttribute('stroke-linecap', 'round');
    svg.setAttribute('stroke-linejoin', 'round');
    svg.setAttribute('aria-hidden', 'true');
    const p = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
    p.setAttribute('points', '6 9 12 15 18 9');
    svg.appendChild(p);
    return svg;
}

/**
 * True when the docs layout is in the mobile breakpoint (≤720px).
 */
function isMobileDocs(): boolean {
    return window.matchMedia('(max-width: 720px)').matches;
}

/**
 * Animated height expand/collapse for the categories body (mobile).
 */
function setSidebarExpanded(
    sidebar: HTMLElement,
    body: HTMLElement,
    expanded: boolean,
    {animate = true}: { animate?: boolean } = {},
): void {
    sidebar.classList.toggle('is-expanded', expanded);
    sidebar.classList.toggle('is-collapsed', !expanded);
    const toggle = sidebar.querySelector('.docs-sidebar-toggle');
    if (toggle) {
        toggle.setAttribute('aria-expanded', expanded ? 'true' : 'false');
    }

    if (!animate) {
        body.style.height = expanded ? 'auto' : '0px';
        body.style.opacity = expanded ? '1' : '0';
        return;
    }

    if (expanded) {
        body.style.opacity = '1';
        body.style.height = '0px';
        void body.offsetHeight;
        const target = body.scrollHeight;
        body.style.height = `${target}px`;
        const onEnd = (e: TransitionEvent): void => {
            if (e.propertyName !== 'height') return;
            body.removeEventListener('transitionend', onEnd);
            if (sidebar.classList.contains('is-expanded')) {
                body.style.height = 'auto';
            }
        };
        body.addEventListener('transitionend', onEnd);
    } else {
        const current = body.scrollHeight;
        body.style.height = `${current}px`;
        void body.offsetHeight;
        body.style.opacity = '0';
        body.style.height = '0px';
    }
}

/**
 * Collapse the mobile category drawer after picking a page.
 */
function collapseSidebarIfMobile(sidebar?: HTMLElement | null): void {
    if (!sidebar || !isMobileDocs()) return;
    if (!sidebar.classList.contains('is-expanded')) return;
    const body = sidebar.querySelector('.docs-sidebar-body') as HTMLElement | null;
    if (!body) return;
    setSidebarExpanded(sidebar, body, false, {animate: true});
}

/**
 * Build the docs category sidebar with mobile toggle and breakpoint listener.
 */
function buildSidebar(categories: DocCategory[], activeSlug: string | null): SidebarElement {
    const aside = el('aside', {class: 'card docs-sidebar is-collapsed'}) as SidebarElement;

    const toggle = el('button', {
        type: 'button',
        class: 'docs-sidebar-toggle',
        'aria-expanded': 'false',
        'aria-controls': 'docs-sidebar-body',
        title: t('docs.toggleCategories'),
        'data-i18n-title': 'docs.toggleCategories',
        'data-i18n-aria-label': 'docs.toggleCategories',
        'aria-label': t('docs.toggleCategories'),
    });
    toggle.append(
        el('span', {class: 'docs-sidebar-toggle-label', 'data-i18n': 'docs.categories'}, t('docs.categories')),
        (() => {
            const wrap = el('span', {class: 'docs-sidebar-chevron-wrap'});
            wrap.appendChild(chevronSvg());
            return wrap;
        })(),
    );
    aside.appendChild(toggle);

    aside.appendChild(el('h2', {class: 'docs-sidebar-heading', 'data-i18n': 'docs.categories'}, t('docs.categories')));

    const body = el('div', {
        class: 'docs-sidebar-body',
        id: 'docs-sidebar-body',
    });

    for (const cat of categories) {
        const block = el('div', {class: 'docs-cat'},
            el('div', {class: 'docs-cat-title'}, cat.name),
        );
        const ul = el('ul', {class: 'docs-nav'});
        for (const doc of cat.docs) {
            ul.appendChild(
                el('li', {},
                    el('a', {
                        href: docURL(doc.slug),
                        'data-link': '',
                        class: doc.slug === activeSlug ? 'active' : '',
                        'data-docs-slug': doc.slug,
                    }, doc.title || doc.slug),
                ),
            );
        }
        block.appendChild(ul);
        body.appendChild(block);
    }
    aside.appendChild(body);

    if (isMobileDocs()) {
        setSidebarExpanded(aside, body, false, {animate: false});
    } else {
        setSidebarExpanded(aside, body, true, {animate: false});
        body.style.height = 'auto';
        body.style.opacity = '1';
    }

    toggle.addEventListener('click', () => {
        const expanded = !aside.classList.contains('is-expanded');
        setSidebarExpanded(aside, body, expanded, {animate: true});
    });

    body.addEventListener('click', (e: MouseEvent) => {
        const target = e.target as HTMLElement | null;
        const a = target?.closest('a[data-docs-slug]');
        if (!a) return;
        collapseSidebarIfMobile(aside);
    });

    const mql = window.matchMedia('(max-width: 720px)');
    const onBreakpoint = (): void => {
        if (mql.matches) {
            setSidebarExpanded(aside, body, false, {animate: false});
        } else {
            setSidebarExpanded(aside, body, true, {animate: false});
            body.style.height = 'auto';
            body.style.opacity = '1';
        }
    };
    mql.addEventListener('change', onBreakpoint);
    aside._docsMql = mql;
    aside._docsOnBreakpoint = onBreakpoint;

    return aside;
}

/**
 * Highlight the active doc link in an existing sidebar.
 */
function updateSidebarActive(sidebar?: HTMLElement | null, activeSlug?: string | null): void {
    if (!sidebar) return;
    sidebar.querySelectorAll('.docs-nav a').forEach((a) => {
        const slug = a.getAttribute('data-docs-slug') || '';
        a.classList.toggle('active', slug === activeSlug);
    });
}

/**
 * Build the on-this-page TOC aside from markdown heading entries.
 */
function buildToc(toc: TocHeading[]): HTMLElement {
    const aside = el('aside', {class: 'card docs-toc'},
        el('h2', {'data-i18n': 'docs.onThisPage'}, t('docs.onThisPage')),
    );
    if (!toc.length) {
        aside.appendChild(el('p', {class: 'muted docs-toc-empty'}, '—'));
        return aside;
    }
    const ul = el('ul', {class: 'docs-toc-list'});
    for (const item of toc) {
        ul.appendChild(
            el('li', {},
                el('a', {
                    href: `#${item.id}`,
                    class: item.level >= 3 ? 'toc-h3' : '',
                    title: item.text,
                }, item.text),
            ),
        );
    }
    aside.appendChild(ul);
    aside.addEventListener('click', (e: MouseEvent) => {
        const target = e.target as HTMLElement | null;
        const a = target?.closest('a[href^="#"]');
        if (!a) return;
        const hash = a.getAttribute('href');
        if (!hash || hash === '#') return;
        const targetId = hash.slice(1);
        const targetEl = document.getElementById(targetId) || document.getElementById(decodeURIComponent(targetId));
        if (targetEl) {
            e.preventDefault();
            targetEl.scrollIntoView({behavior: 'smooth', block: 'start'});
            history.pushState(null, '', hash);
        }
    });
    return aside;
}

/**
 * Render the docs index listing (all categories and pages).
 */
function renderDocsIndex(categories: DocCategory[]): HTMLElement {
    const wrap = el('div', {class: 'docs-index-list'});
    if (!categories.length) {
        wrap.appendChild(el('p', {class: 'docs-empty'}, t('docs.empty')));
        return wrap;
    }
    const input = el('input', {
        type: 'search', id: 'docs-index-search', class: 'docs-search-input', maxLength: 120,
        'aria-controls': 'docs-index-results',
        placeholder: t('docs.searchPlaceholder'),
    }) as HTMLInputElement;
    const results = el('div', {class: 'docs-index-results', id: 'docs-index-results'});
    const status = el('p', {
        class: 'docs-empty',
        role: 'status',
        'aria-live': 'polite',
        hidden: true
    }, t('docs.searchEmpty'));
    const renderResults = (): void => {
        results.replaceChildren();
        const filtered = filterDocumentation(categories, input.value || '');
        status.hidden = filtered.length > 0;
        for (const cat of filtered) {
            const card = el('section', {class: 'card docs-index-cat'},
                el('h2', {}, cat.name),
            );
            const ul = el('ul', {});
            for (const doc of cat.docs) {
                ul.appendChild(
                    el('li', {},
                        el('a', {
                            href: docURL(doc.slug),
                            'data-link': '',
                            'data-docs-slug': doc.slug,
                        }, doc.title || doc.slug),
                        doc.description
                            ? el('span', {
                                class: 'muted',
                                style: {display: 'block', fontSize: '0.85rem'}
                            }, doc.description)
                            : null,
                    ),
                );
            }
            card.appendChild(ul);
            results.appendChild(card);
        }
    };
    input.addEventListener('input', renderResults);
    wrap.append(el('div', {class: 'docs-search'}, el('label', {
        class: 'docs-search-label',
        htmlFor: 'docs-index-search'
    }, t('docs.search')), input), status, results);
    renderResults();
    return wrap;
}

/**
 * Disconnect the scroll-spy IntersectionObserver for TOC highlighting.
 */
function disconnectTocObserver(): void {
    if (tocObserver) {
        tocObserver.disconnect();
        tocObserver = null;
    }
}

/**
 * Watch article headings and toggle the active class on matching TOC links.
 */
function attachTocObserver(article?: HTMLElement | null, tocEl?: HTMLElement | null): void {
    disconnectTocObserver();
    const links = tocEl?.querySelectorAll('.docs-toc-list a') || [];
    if (!links.length || !article) return;

    tocObserver = new IntersectionObserver(
        (entries) => {
            for (const entry of entries) {
                if (!entry.isIntersecting) continue;
                const id = entry.target.id;
                links.forEach((a) => {
                    a.classList.toggle('active', a.getAttribute('href') === `#${id}`);
                });
            }
        },
        {rootMargin: '-20% 0px -70% 0px', threshold: 0},
    );
    article.querySelectorAll('h2[id], h3[id]').forEach((h) => tocObserver!.observe(h));
}

/**
 * Soft fade for content column when switching docs.
 */
function flashContent(main: HTMLElement): void {
    retriggerClass(main, 'docs-content-enter');
}

/**
 * Replace all children of `container` with the given nodes.
 */
function applyNodes(container: HTMLElement, nodes: Array<Node | null | undefined>): void {
    clear(container);
    for (const node of nodes) {
        if (node) container.appendChild(node);
    }
}

/**
 * Swap children and morph height like the product frontend file list.
 */
function replaceWithHeightMorph(
    container?: HTMLElement | null,
    nodes: Array<Node | null | undefined> = [],
    {soft = false, flash = false}: { soft?: boolean; flash?: boolean } = {},
): Promise<void> {
    if (!container) return Promise.resolve();

    if (!soft || prefersReducedMotion()) {
        applyNodes(container, nodes);
        if (flash && soft) flashContent(container);
        return Promise.resolve();
    }

    container.classList.add('is-height-morphing');
    return morphElementHeight(container, () => {
        applyNodes(container, nodes);
        if (flash) flashContent(container);
    }, {duration: 340}).finally(() => {
        container.classList.remove('is-height-morphing');
    });
}

function replaceTocSlot(
    tocSlot?: HTMLElement | null,
    tocEl?: HTMLElement | null,
    {soft = false}: { soft?: boolean } = {},
): Promise<void> {
    if (!tocSlot) return Promise.resolve();
    const nodes = tocEl ? [tocEl] : [];
    return replaceWithHeightMorph(tocSlot, nodes, {soft, flash: false});
}

export interface FillContentOptions {
    main: HTMLElement;
    tocSlot?: HTMLElement | null;
    layout: HTMLElement;
    slug: string;
    categories: DocCategory[];
    bundle: DocBundle;
    fallbackBundle: DocBundle;
    soft: boolean;
    section: 'docs' | 'api';
}

/**
 * Load and render either the docs index or a single markdown article into the content column.
 */
async function fillContent({
                               main,
                               tocSlot,
                               layout,
                               slug,
                               categories,
                               bundle,
                               fallbackBundle,
                               soft,
                               section,
                           }: FillContentOptions): Promise<void> {
    disconnectTocObserver();

    if (!slug) {
        document.title = `RenoP — ${t(section === 'api' ? 'api.title' : 'docs.title')}`;
        await Promise.all([
            replaceWithHeightMorph(main, [
                el('h2', {class: 'docs-index-heading', 'data-i18n': 'docs.indexTitle'}, t('docs.indexTitle')),
                renderDocsIndex(categories),
            ], {soft, flash: soft}),
            replaceTocSlot(tocSlot, null, {soft}),
        ]);
        return;
    }

    const meta = resolveDocMeta(bundle, fallbackBundle, slug);
    if (!meta) {
        await Promise.all([
            replaceWithHeightMorph(main, [
                el('p', {class: 'docs-error'}, t('docs.notFound')),
            ], {soft, flash: soft}),
            replaceTocSlot(tocSlot, null, {soft}),
        ]);
        return;
    }

    if (!soft || !main.childNodes.length) {
        await replaceWithHeightMorph(main, [
            el('p', {class: 'docs-loading'}, t('docs.loading')),
        ], {soft: false});
        if (tocSlot && !soft) clear(tocSlot);
    }

    try {
        let res = await fetch(`/content/${meta.path}`, {cache: 'no-cache'});
        if (!res.ok && meta.locale !== 'en-US') {
            const fb = fallbackBundle.docs.find((d) => d.slug === slug);
            if (fb) res = await fetch(`/content/${fb.path}`, {cache: 'no-cache'});
        }
        if (!res.ok) throw new Error('missing');
        const raw = await res.text();
        const {html, toc} = renderMarkdown(raw);

        const article = el('article', {class: 'card docs-article'});
        article.innerHTML = html;
        mountAPIExamples(article, {
            copy: t('docs.copyExample'),
            copied: t('docs.exampleCopied'),
            failed: t('docs.copyExampleFailed')
        });
        if (!article.querySelector('h1')) {
            article.prepend(el('h1', {}, meta.title || meta.slug));
        }
        wrapOverflowBlocks(article);
        rewriteDocLinks(article, meta.slug);

        const tocEl = buildToc(toc);

        await Promise.all([
            replaceWithHeightMorph(main, [article], {soft, flash: soft}),
            replaceTocSlot(tocSlot, tocEl, {soft}),
        ]);

        if (!tocSlot && layout && !layout.querySelector('.docs-toc')) {
            layout.appendChild(tocEl);
        }

        document.title = `${meta.title || meta.slug} — RenoP`;
        attachTocObserver(article, tocEl);

        if (location.hash && location.hash.length > 1) {
            const hashId = decodeURIComponent(location.hash.slice(1));
            const targetEl = document.getElementById(hashId);
            if (targetEl) {
                setTimeout(() => {
                    targetEl.scrollIntoView({behavior: 'smooth', block: 'start'});
                }, 60);
            }
        }
    } catch {
        await Promise.all([
            replaceWithHeightMorph(main, [
                el('p', {class: 'docs-error'}, t('docs.loadError')),
            ], {soft, flash: soft}),
            replaceTocSlot(tocSlot, null, {soft}),
        ]);
    }
}

/**
 * Tear down the persistent docs shell (TOC observer, breakpoint listener, shell refs).
 */
function destroyShell(): void {
    disconnectTocObserver();
    if (shell?.sidebar?._docsMql && shell.sidebar._docsOnBreakpoint) {
        try {
            shell.sidebar._docsMql.removeEventListener('change', shell.sidebar._docsOnBreakpoint);
        } catch {
            /* ignore */
        }
    }
    shell = null;
}

/**
 * Render the documentation section: sidebar + article (or index) + TOC.
 */
export async function renderDocs({
                                     root,
                                     params,
                                     soft = false,
                                     section = 'docs',
                                 }: RenderDocsOptions): Promise<CleanupFunction> {
    const locale = getDocsLocale();
    const fallbackLocale = 'en-US';
    const slug = (params.splat || '').replace(/^\/+|\/+$/g, '');
    const activeSlug = slug || null;

    if (soft && shell && root.contains(shell.layout)) {
        let index: DocsIndexData;
        try {
            index = await loadIndex(section);
        } catch {
            clear(shell.main);
            shell.main.appendChild(el('p', {class: 'docs-error'}, t('docs.loadError')));
            return () => destroyShell();
        }

        const bundle = localeBundle(index, locale);
        const fallbackBundle = localeBundle(index, fallbackLocale);
        const categories = documentationCategories(bundle.docs.length ? bundle : fallbackBundle, section, t);

        if (shell.locale !== locale) {
            const newSidebar = buildSidebar(categories, activeSlug);
            if (shell.sidebar._docsMql && shell.sidebar._docsOnBreakpoint) {
                shell.sidebar._docsMql.removeEventListener('change', shell.sidebar._docsOnBreakpoint);
            }
            shell.sidebar.replaceWith(newSidebar);
            shell.sidebar = newSidebar;
            shell.locale = locale;
        } else {
            updateSidebarActive(shell.sidebar, activeSlug);
        }

        collapseSidebarIfMobile(shell.sidebar);

        await fillContent({
            main: shell.main,
            tocSlot: shell.tocSlot,
            layout: shell.layout,
            slug,
            categories,
            bundle,
            fallbackBundle,
            soft: true,
            section,
        });

        const top = shell.layout.getBoundingClientRect().top + window.scrollY;
        const navOffset = 16;
        if (Math.abs((window.scrollY || 0) - Math.max(0, top - navOffset)) > 8) {
            try {
                window.scrollTo({top: Math.max(0, top - navOffset), behavior: 'smooth'});
            } catch {
                window.scrollTo(0, Math.max(0, top - navOffset));
            }
        }

        return () => destroyShell();
    }

    destroyShell();
    root.innerHTML = '';
    document.title = `RenoP — ${t(section === 'api' ? 'api.title' : 'docs.title')}`;

    const hero = el('header', {class: 'page-hero'},
        el('h1', {'data-i18n': 'docs.title'}, t('docs.title')),
        el('p', {'data-i18n': 'docs.lead'}, t('docs.lead')),
    );
    if (section === 'docs') root.appendChild(hero);

    const layout = el('div', {class: 'docs-layout'});
    const main = el('div', {class: 'docs-content'},
        el('p', {class: 'docs-loading'}, t('docs.loading')),
    );
    const tocSlot = el('div', {class: 'docs-toc-slot'});

    root.appendChild(layout);

    let index: DocsIndexData;
    try {
        index = await loadIndex(section);
    } catch {
        clear(main);
        layout.appendChild(main);
        main.appendChild(el('p', {class: 'docs-error'}, t('docs.loadError')));
        return () => destroyShell();
    }

    const bundle = localeBundle(index, locale);
    const fallbackBundle = localeBundle(index, fallbackLocale);
    const categories = documentationCategories(bundle.docs.length ? bundle : fallbackBundle, section, t);

    const sidebar = buildSidebar(categories, activeSlug);
    layout.append(sidebar, main, tocSlot);

    shell = {
        layout,
        sidebar,
        main,
        tocSlot,
        hero,
        locale,
    };

    await fillContent({
        main,
        tocSlot,
        layout,
        slug,
        categories,
        bundle,
        fallbackBundle,
        soft: false,
        section,
    });

    return () => destroyShell();
}

/**
 * Drop the in-memory docs index so the next render reloads it (e.g. after language change).
 */
export function invalidateDocsCache(): void {
    indexCache.clear();
}

/**
 * Ensure wide blocks stay inside the article: wrap bare tables for horizontal scroll.
 */
function wrapOverflowBlocks(article: HTMLElement): void {
    article.querySelectorAll('table').forEach((table) => {
        if (table.parentElement?.classList.contains('docs-table-wrap')) return;
        const wrap = document.createElement('div');
        wrap.className = 'docs-table-wrap';
        table.replaceWith(wrap);
        wrap.appendChild(table);
    });
}

/**
 * Rewrite relative `.md` links inside an article to in-app `/docs/...` routes with `data-link`.
 */
function rewriteDocLinks(article: HTMLElement, currentSlug: string): void {
    const baseParts = currentSlug.split('/').slice(0, -1);
    article.querySelectorAll('a[href]').forEach((a) => {
        const href = a.getAttribute('href') || '';
        if (!href || href.startsWith('http') || href.startsWith('#') || href.startsWith('/')) return;
        if (!/\.md($|#)/i.test(href)) return;

        const [pathPart, hash] = href.split('#');
        const joined = [...baseParts, ...pathPart.split('/')];
        const resolved: string[] = [];
        for (const part of joined) {
            if (!part || part === '.') continue;
            if (part === '..') resolved.pop();
            else resolved.push(part);
        }
        const nextSlug = resolved.join('/').replace(/\.md$/i, '');
        a.setAttribute('href', `${docURL(nextSlug)}${hash ? `#${hash}` : ''}`);
        a.setAttribute('data-link', '');
        a.setAttribute('data-docs-slug', nextSlug);
    });
}
