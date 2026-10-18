/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

/**
 * Shared presentation kit for every repository protocol page (Cargo, npm, Docker, Maven, native, Git).
 *
 * Every builder emits only `protocol-*` classes that are styled once in `css/browser/protocol.css`.
 * Protocol modules own data loading, authorization, and mutations; this module owns layout.
 */

import {el} from '@renop/ui/dom';
import {morphElementHeight} from '@renop/ui/height-anim';
import {bindAnimatedDetails} from '@renop/ui/disclosure';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {createPaginatedCollection} from '@renop/ui/pagination';
import {createIcon} from '../components/icon.ts';
import {createSkeleton} from '../components/skeleton.ts';
import {createUserIdentity} from '../components/user-identity.ts';
import {runButtonAction} from '../components/button.ts';
import {t} from '../i18n.ts';
import {setSafeMarkdown} from '../markdown.ts';
import {formatTimestamp} from '../time.ts';
import {copyWithFeedback} from './copy-feedback.ts';
import type {RepositoryUserSuggestions} from './user-suggestions.ts';

/** Content accepted by builders that tolerate optional pieces. */
export type ProtocolChild = Node | string | null | undefined | false;

/**
 * Drop empty entries and turn plain strings into text nodes.
 * @param children - Optional children.
 * @returns Concrete DOM nodes.
 */
function compact(children: readonly ProtocolChild[] | undefined | null): Node[] {
    const out: Node[] = [];
    for (const child of children || []) {
        if (child === null || child === undefined || child === false || child === '') continue;
        out.push(typeof child === 'string' ? document.createTextNode(child) : child);
    }
    return out;
}

/** @returns Whether a value is a DOM node. */
function isNode(value: unknown): value is Node {
    return typeof value === 'object' && value !== null && 'nodeType' in (value as object);
}

/**
 * Format seconds, milliseconds, or date strings for repository metadata.
 * @param value - Timestamp value.
 * @param options - Formatting options.
 * @returns Localized timestamp or fallback.
 */
export function formatRepositoryTimestamp(
    value: number | string | null | undefined,
    {dateOnly = false, fallback = ''}: { dateOnly?: boolean; fallback?: string } = {}
): string {
    return formatTimestamp(value, {dateOnly, fallback});
}

/* ------------------------------------------------------------------ */
/* Navigation                                                          */

/* ------------------------------------------------------------------ */

/**
 * Turn an anchor into a same-document route link that still honours modifier-click and middle-click.
 * @param anchor - Anchor with a same-origin href.
 * @param navigate - Application router.
 * @returns The same anchor.
 */
export function bindProtocolRouteLink<T extends HTMLAnchorElement>(
    anchor: T,
    navigate?: ((path: string) => void) | null
): T {
    anchor.addEventListener('click', (event: MouseEvent) => {
        if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
            return;
        }
        if (typeof navigate !== 'function') return;
        event.preventDefault();
        const url = new URL(anchor.href, window.location.origin);
        navigate(`${url.pathname}${url.search}`);
    });
    return anchor;
}

export interface ProtocolBackLinkOptions {
    /** Absolute application path. */
    path: string;
    label: string;
    navigate?: ((path: string) => void) | null;
}

/**
 * Build the standard "back to list" link shown in every detail hero.
 * @param options - Link configuration.
 * @returns Back link.
 */
export function createProtocolBackLink({path, label, navigate}: ProtocolBackLinkOptions): HTMLAnchorElement {
    return bindProtocolRouteLink(el('a', {href: path, class: 'protocol-page-back'},
        createIcon('chevronLeft'), el('span', {}, label)) as HTMLAnchorElement, navigate);
}

export interface RepositoryBackButtonOptions {
    path: string;
    label: string;
    navigate?: (path: string) => void;
    className?: string;
    iconClass?: string;
}

/**
 * Build a consistent repository back-navigation button (button-based).
 * @param options - Navigation configuration.
 * @returns Back button.
 */
export function createRepositoryBackButton({
                                               path,
                                               label,
                                               navigate,
                                               className = 'protocol-page-back',
                                               iconClass = ''
                                           }: RepositoryBackButtonOptions): HTMLButtonElement {
    return el('button', {
        type: 'button',
        class: className || 'protocol-page-back',
        onclick: () => navigate?.(path)
    }, createIcon('chevronLeft', iconClass ? {class: iconClass} : {}), el('span', {}, label)) as HTMLButtonElement;
}

/* ------------------------------------------------------------------ */
/* Actions and badges                                                  */

/* ------------------------------------------------------------------ */

export interface ProtocolActionOptions {
    label: string;
    icon?: string;
    variant?: 'primary' | 'soft' | 'danger';
    /** Click handler. Returned promises disable the button until they settle. */
    onClick?: (button: HTMLButtonElement) => unknown;
    /** Render as a link instead of a button. */
    href?: string;
    download?: string;
    external?: boolean;
    title?: string;
    disabled?: boolean;
    hidden?: boolean;
    data?: Record<string, string>;
}

/**
 * Build a standard pill action (button or link) used in hero and row toolbars.
 * @param options - Action configuration.
 * @returns Button or anchor element.
 */
export function createProtocolAction(
    {
        label,
        icon,
        variant = 'soft',
        onClick,
        href,
        download,
        external,
        title,
        disabled,
        hidden,
        data
    }: ProtocolActionOptions
): HTMLElement {
    const className = `pill-btn pill-btn--${variant} pill-btn--sm`;
    const children = [icon ? createIcon(icon) : null, el('span', {}, label)];
    let node: HTMLElement;
    if (href !== undefined) {
        const attrs: Record<string, any> = {class: className, href};
        if (download !== undefined) attrs.download = download;
        if (external) {
            attrs.target = '_blank';
            attrs.rel = 'noopener noreferrer';
        }
        node = el('a', attrs, ...children) as HTMLElement;
    } else {
        const button = el('button', {type: 'button', class: className}, ...children) as HTMLButtonElement;
        if (disabled) button.disabled = true;
        if (onClick) {
            button.addEventListener('click', () => {
                void runButtonAction(button, async () => {
                    await onClick(button);
                });
            });
        }
        node = button;
    }
    if (title) {
        node.title = title;
        node.setAttribute('aria-label', title);
    }
    if (data) for (const [key, value] of Object.entries(data)) node.setAttribute(`data-${key}`, value);
    if (hidden) node.hidden = true;
    return node;
}

export type ProtocolBadgeKind =
    'tag'
    | 'archived'
    | 'yanked'
    | 'deprecated'
    | 'pending'
    | 'mirror'
    | 'private'
    | 'count'
    | 'permission'
    | 'success';

/**
 * Build a standardized protocol state or lifecycle badge.
 * @param label - Localized status label.
 * @param kind - State kind.
 * @param icon - Optional icon name.
 * @returns State badge element.
 */
export function createProtocolStateBadge(label: string, kind: ProtocolBadgeKind | string = 'tag', icon?: string): HTMLElement {
    return el('span', {class: `protocol-state-badge is-${kind}`}, icon ? createIcon(icon) : null, label) as HTMLElement;
}

/**
 * Build the shared provenance badge used for packages obtained from mirrors.
 * @param label - Localized mirror-source label.
 * @returns Mirror provenance badge.
 */
export function createProtocolMirrorBadge(label: string): HTMLElement {
    return createProtocolStateBadge(label, 'mirror', 'network');
}

export const createRepositoryMirrorBadge = createProtocolMirrorBadge;

/**
 * Build a standardized protocol kicker tag.
 * @param label - Kicker text.
 * @returns Kicker element.
 */
export function createProtocolKicker(label: string): HTMLElement {
    return el('span', {class: 'protocol-page-kicker'}, label) as HTMLElement;
}

/**
 * Build a standardized package version pill badge.
 * @param version - Version string (with or without 'v' prefix).
 * @returns Version badge element.
 */
export function createProtocolVersionBadge(version: string): HTMLElement {
    const text = version.startsWith('v') ? version : `v${version}`;
    return el('span', {class: 'protocol-version-badge'}, text) as HTMLElement;
}

export interface ProtocolMetaChipOptions {
    icon?: string;
    label?: string;
    value: ProtocolChild | number;
    title?: string;
}

/**
 * Build a compact inline fact (icon, optional label, value) used in catalog rows.
 * @param options - Chip configuration.
 * @returns Chip element, or null when no value exists.
 */
export function createProtocolMetaChip({icon, label, value, title}: ProtocolMetaChipOptions): HTMLElement | null {
    if (value === null || value === undefined || value === '' || value === false) return null;
    const valueNode = isNode(value) ? value : el('span', {}, String(value));
    const chip = el('span', {class: 'protocol-meta-chip'},
        icon ? createIcon(icon) : null,
        label ? el('span', {class: 'protocol-meta-chip-label'}, `${label}:`) : null,
        valueNode
    ) as HTMLElement;
    if (title) chip.title = title;
    return chip;
}

/* ------------------------------------------------------------------ */
/* Hero                                                                */

/* ------------------------------------------------------------------ */

export interface ProtocolProjectLink {
    label: string;
    url?: string | null;
    icon?: string;
}

/**
 * Build a consistent project external links bar.
 * @param links - Array of project links.
 * @returns Container element or null if no valid URLs.
 */
export function createProtocolProjectLinks(links: readonly (ProtocolProjectLink | null | undefined)[]): HTMLElement | null {
    const valid = links.filter((link): link is ProtocolProjectLink => Boolean(link?.url));
    if (valid.length === 0) return null;
    const bar = el('div', {class: 'protocol-project-links'}) as HTMLElement;
    for (const link of valid) {
        bar.appendChild(el('a', {
            href: link.url!,
            target: '_blank',
            rel: 'noopener noreferrer nofollow',
            class: 'protocol-project-link'
        }, link.icon ? createIcon(link.icon) : null, el('span', {}, link.label)));
    }
    return bar;
}

export interface ProtocolMetaItem {
    label: string;
    value: Node | string | number | null | undefined;
    icon?: string;
}

/**
 * Build a single metadata item in the protocol hero metadata row.
 * @param item - Meta item descriptor.
 * @returns Meta element or null.
 */
export function createProtocolMetaItem({label, value, icon}: ProtocolMetaItem): HTMLElement | null {
    if (value === null || value === undefined || value === '') return null;
    const valNode = isNode(value) ? value : el('strong', {}, String(value));
    return el('span', {class: 'protocol-hero-meta-item'},
        icon ? createIcon(icon) : null,
        el('span', {class: 'protocol-hero-meta-label'}, `${label}:`),
        valNode
    ) as HTMLElement;
}

/**
 * Build a metadata item that shows a linked user identity.
 * @param label - Localized label.
 * @param username - Account name.
 * @param icon - Icon name.
 * @returns Meta element or null when no user is known.
 */
export function createProtocolUserMeta(label: string, username?: string | null, icon = 'user'): HTMLElement | null {
    return username ? createProtocolMetaItem({label, icon, value: createUserIdentity(username)}) : null;
}

export interface ProtocolHeroOptions {
    backButton?: HTMLElement | null;
    kicker?: string | HTMLElement | null;
    icon?: string;
    title: string | HTMLElement;
    version?: string | HTMLElement | null;
    badges?: ProtocolChild[];
    actions?: ProtocolChild[];
    description?: string | HTMLElement | null;
    /** Highlighted helper line shown below the description (overview pages). */
    hint?: string | null;
    projectLinks?: HTMLElement | null;
    metaItems?: readonly (ProtocolMetaItem | HTMLElement | null | undefined)[];
    className?: string;
}

/**
 * Build the unified hero header for overview, package, and resource views.
 * @param options - Header configuration.
 * @returns Hero header element.
 */
export function createProtocolHero({
                                       backButton,
                                       kicker,
                                       icon,
                                       title,
                                       version,
                                       badges = [],
                                       actions = [],
                                       description,
                                       hint,
                                       projectLinks,
                                       metaItems = [],
                                       className = ''
                                   }: ProtocolHeroOptions): HTMLElement {
    const hero = el('header', {class: `protocol-page-hero${className ? ` ${className}` : ''}`}) as HTMLElement;

    if (backButton || kicker) {
        const kickerNode = typeof kicker === 'string' ? createProtocolKicker(kicker) : kicker;
        hero.appendChild(el('div', {class: 'protocol-hero-nav'}, backButton || null, kickerNode || null));
    }

    const titleRow = el('div', {class: 'protocol-hero-title-row'});
    titleRow.appendChild(typeof title === 'string'
        ? el('h2', {class: 'protocol-hero-title'},
            icon ? el('span', {class: 'protocol-hero-icon'}, createIcon(icon)) : null,
            el('span', {class: 'protocol-hero-name'}, title))
        : title);
    if (version) titleRow.appendChild(typeof version === 'string' ? createProtocolVersionBadge(version) : version);
    for (const badge of compact(badges)) titleRow.appendChild(badge);

    const toolbar = el('div', {class: 'protocol-hero-actions'}, ...compact(actions));
    hero.appendChild(el('div', {class: 'protocol-hero-header'},
        el('div', {class: 'protocol-hero-main'}, titleRow), toolbar));

    if (description) {
        hero.appendChild(typeof description === 'string'
            ? el('p', {class: 'protocol-hero-description'}, description)
            : description);
    }
    if (hint) hero.appendChild(el('p', {class: 'protocol-hero-hint'}, hint));
    if (projectLinks) hero.appendChild(projectLinks);

    const renderedMeta = metaItems.map(item => {
        if (!item) return null;
        return isNode(item) ? item as HTMLElement : createProtocolMetaItem(item as ProtocolMetaItem);
    }).filter(Boolean) as HTMLElement[];
    if (renderedMeta.length > 0) hero.appendChild(el('div', {class: 'protocol-hero-meta'}, ...renderedMeta));
    return hero;
}

/* ------------------------------------------------------------------ */
/* Sections, facts, states                                             */

/* ------------------------------------------------------------------ */

export interface ProtocolSectionOptions {
    count?: number;
    subtitle?: string;
    actions?: HTMLElement | null;
    className?: string;
}

/**
 * Build a unified protocol section card with standardized title and header bar.
 * @param title - Section title.
 * @param content - Content nodes.
 * @param options - Header and styling options.
 * @returns Section card element.
 */
export function createProtocolSection(
    title: string,
    content: readonly ProtocolChild[],
    {count, subtitle, actions, className = ''}: ProtocolSectionOptions = {}
): HTMLElement {
    const titleNodes: Node[] = [el('h3', {class: 'protocol-section-title'}, title)];
    if (typeof count === 'number') titleNodes.push(el('span', {class: 'protocol-section-count'}, String(count)));
    const headerLeft = el('div', {class: 'protocol-section-header-left'}, ...titleNodes);
    if (subtitle) headerLeft.appendChild(el('p', {class: 'protocol-section-subtitle'}, subtitle));
    const header = el('div', {class: 'protocol-section-header'}, headerLeft, actions || null);
    return el('section', {class: `protocol-page-section${className ? ` ${className}` : ''}`},
        header, ...compact(content)) as HTMLElement;
}

export interface ProtocolFact {
    label: string;
    value: Node | string | number | null | undefined;
    code?: boolean;
    wide?: boolean;
}

/**
 * Build a shared metadata facts section for package and namespace pages.
 * @param title - Localized section heading.
 * @param facts - Display facts; empty values are skipped.
 * @param options - Optional view-specific classes.
 * @returns Metadata section.
 */
export function createProtocolFactsSection(
    title: string,
    facts: readonly (ProtocolFact | null | undefined)[],
    {className = ''}: { className?: string } = {}
): HTMLElement {
    const grid = el('div', {class: 'protocol-facts-grid'}) as HTMLElement;
    for (const fact of facts) {
        if (!fact || fact.value === null || fact.value === undefined || fact.value === '') continue;
        let value = fact.value;
        if (!isNode(value)) {
            value = fact.code
                ? el('code', {title: String(value)}, String(value))
                : el('span', {}, String(value));
        }
        grid.appendChild(el('div', {class: `protocol-fact${fact.wide ? ' is-wide' : ''}`},
            el('span', {class: 'protocol-fact-label'}, fact.label),
            el('div', {class: 'protocol-fact-value'}, value as Node)
        ));
    }
    return el('section', {class: `protocol-page-section protocol-facts-section${className ? ` ${className}` : ''}`},
        el('div', {class: 'protocol-section-header'},
            el('div', {class: 'protocol-section-header-left'}, el('h3', {class: 'protocol-section-title'}, title))),
        grid) as HTMLElement;
}

export const createRepositoryFactsSection = createProtocolFactsSection;

export interface ProtocolStatCardOptions {
    label: string;
    value: Node | string | number;
    progress?: {
        percent: number;
        variant?: 'normal' | 'warning' | 'danger';
    } | null;
    className?: string;
}

/**
 * Build a unified stat card with optional metric progress bar.
 * @param options - Card configuration.
 * @returns Stat card element.
 */
export function createProtocolStatCard({label, value, progress, className = ''}: ProtocolStatCardOptions): HTMLElement {
    const valNode = isNode(value) ? value : el('div', {class: 'protocol-stat-value'}, String(value));
    const card = el('div', {class: `protocol-stat-card${className ? ` ${className}` : ''}`},
        el('div', {class: 'protocol-stat-label'}, label),
        valNode
    ) as HTMLElement;
    if (progress) {
        const fillClass = `protocol-progress-fill${progress.variant && progress.variant !== 'normal' ? ` is-${progress.variant}` : ''}`;
        card.appendChild(el('div', {class: 'protocol-progress-bar'},
            el('div', {class: fillClass, style: {width: `${Math.min(100, Math.max(0, progress.percent))}%`}})
        ));
    }
    return card;
}

/**
 * Build a responsive grid of protocol stat cards.
 * @param cards - Array of card elements.
 * @param className - Optional classes.
 * @returns Grid element.
 */
export function createProtocolStatsGrid(cards: readonly (HTMLElement | null | undefined)[], className = ''): HTMLElement {
    const valid = cards.filter((c): c is HTMLElement => Boolean(c));
    return el('div', {class: `protocol-stats-grid${className ? ` ${className}` : ''}`}, ...valid) as HTMLElement;
}

/**
 * Build a modern 2-column split layout (main content + sidebar).
 * @param main - Main content nodes.
 * @param sidebar - Sidebar nodes.
 * @param className - Optional classes.
 * @returns Split layout element.
 */
export function createProtocolSplitLayout(
    main: readonly ProtocolChild[],
    sidebar: readonly ProtocolChild[],
    className = ''
): HTMLElement {
    const mainNodes = compact(main);
    const sidebarNodes = compact(sidebar);
    const singleClass = mainNodes.length === 0 || sidebarNodes.length === 0 ? ' is-single-column' : '';
    return el('div', {class: `protocol-layout-split${singleClass}${className ? ` ${className}` : ''}`},
        mainNodes.length > 0 ? el('div', {class: 'protocol-layout-main'}, ...mainNodes) : null,
        sidebarNodes.length > 0 ? el('div', {class: 'protocol-layout-sidebar'}, ...sidebarNodes) : null
    ) as HTMLElement;
}

export interface ProtocolEmptyOptions {
    text: string;
    hint?: string;
    icon?: string;
    action?: HTMLElement | null;
}

/**
 * Build the shared empty-collection placeholder.
 * @param options - Placeholder content.
 * @returns Empty-state element.
 */
export function createProtocolEmpty({text, hint, icon, action}: ProtocolEmptyOptions): HTMLElement {
    return el('div', {class: 'protocol-empty'},
        icon ? createIcon(icon) : null,
        el('p', {class: 'protocol-empty-text'}, text),
        hint ? el('p', {class: 'protocol-empty-hint'}, hint) : null,
        action || null) as HTMLElement;
}

/**
 * Build the route-level loading surface.
 * @param title - Optional localized title.
 * @returns Loading section.
 */
export function createProtocolLoading(title = ''): HTMLElement {
    return el('section', {class: 'protocol-page-section protocol-page-loading', 'aria-busy': 'true'},
        title ? el('h2', {class: 'protocol-state-title'}, title) : null,
        createSkeleton('list', 3)) as HTMLElement;
}

export interface ProtocolErrorOptions {
    title: string;
    message?: string;
    backButton?: HTMLElement | null;
}

/**
 * Build a route-level error surface without exposing raw server responses.
 * @param options - Localized error content.
 * @returns Error section.
 */
export function createProtocolError({title, message, backButton}: ProtocolErrorOptions): HTMLElement {
    return el('section', {class: 'protocol-page-section protocol-page-error', role: 'alert'},
        backButton || null,
        createIcon('alertCircle'),
        el('h2', {class: 'protocol-state-title'}, title),
        message ? el('p', {}, message) : null) as HTMLElement;
}

/**
 * Build a rendered Markdown (README) section.
 * @param markdown - Raw Markdown source.
 * @param options - Titles.
 * @returns README section.
 */
export function createProtocolReadmeSection(
    markdown: string,
    {title, subtitle, actions}: { title: string; subtitle?: string; actions?: HTMLElement | null }
): HTMLElement {
    const body = el('article', {class: 'repository-markdown protocol-readme-body'}) as HTMLElement;
    setSafeMarkdown(body, markdown);
    return createProtocolSection(title, [body], {subtitle, actions, className: 'protocol-readme-section'});
}

/* ------------------------------------------------------------------ */
/* Catalog                                                             */

/* ------------------------------------------------------------------ */

export interface ProtocolCatalogItem {
    name: string;
    href: string;
    description?: string;
    version?: string;
    icon?: string;
    badges?: ProtocolChild[];
    meta?: ProtocolChild[];
}

/**
 * Build one navigable catalog row (package, crate, image, namespace, repository).
 * @param item - Row content.
 * @param navigate - Application router.
 * @returns Row anchor.
 */
export function createProtocolCatalogItem(item: ProtocolCatalogItem, navigate?: ((path: string) => void) | null): HTMLAnchorElement {
    const nameRow = el('span', {class: 'protocol-catalog-name-row'},
        el('strong', {class: 'protocol-catalog-name'}, item.name),
        item.version ? createProtocolVersionBadge(item.version) : null,
        ...compact(item.badges));
    const meta = compact(item.meta);
    const body = el('span', {class: 'protocol-catalog-body'},
        nameRow,
        item.description ? el('span', {class: 'protocol-catalog-description'}, item.description) : null,
        meta.length ? el('span', {class: 'protocol-catalog-meta'}, ...meta) : null);
    return bindProtocolRouteLink(el('a', {href: item.href, class: 'protocol-catalog-item'},
        el('span', {class: 'protocol-catalog-icon'}, createIcon(item.icon || 'filePackage')),
        body,
        createIcon('chevron', {class: 'protocol-catalog-chevron'})) as HTMLAnchorElement, navigate);
}

export interface ProtocolCatalogOptions {
    title: string;
    subtitle?: string;
    items: readonly ProtocolCatalogItem[];
    /** Visible total (defaults to the number of loaded items). */
    total?: number;
    navigate?: ((path: string) => void) | null;
    emptyText: string;
    emptyHint?: string;
    emptyIcon?: string;
    /** Append the next bounded page when more rows exist. */
    loadMore?: { label: string; onClick: () => Promise<void> | void } | null;
    actions?: HTMLElement | null;
    className?: string;
}

/**
 * Build the standard catalog section: bounded list, empty state, and load-more control.
 * @param options - Catalog configuration.
 * @returns Catalog section.
 */
export function createProtocolCatalogSection({
                                                 title,
                                                 subtitle,
                                                 items,
                                                 total,
                                                 navigate,
                                                 emptyText,
                                                 emptyHint,
                                                 emptyIcon,
                                                 loadMore,
                                                 actions,
                                                 className = ''
                                             }: ProtocolCatalogOptions): HTMLElement {
    const content: ProtocolChild[] = [];
    if (items.length === 0) {
        content.push(createProtocolEmpty({text: emptyText, hint: emptyHint, icon: emptyIcon}));
    } else {
        content.push(el('div', {class: 'protocol-catalog-list'},
            ...items.map(item => createProtocolCatalogItem(item, navigate))));
    }
    if (loadMore) {
        const button = el('button', {
            type: 'button',
            class: 'pill-btn pill-btn--soft pill-btn--sm'
        }, loadMore.label) as HTMLButtonElement;
        button.addEventListener('click', () => void runButtonAction(button, async () => {
            await loadMore.onClick();
        }));
        content.push(el('div', {class: 'protocol-catalog-more'}, button));
    }
    return createProtocolSection(title, content, {
        subtitle,
        actions,
        count: total ?? items.length,
        className: `protocol-catalog-section${className ? ` ${className}` : ''}`
    });
}

/* ------------------------------------------------------------------ */
/* Copyable code                                                       */

/* ------------------------------------------------------------------ */

export interface ProtocolCopyOptions {
    /** Accessible and tooltip label (defaults to the shared copy label). */
    label?: string;
    /** Keep the existing button content and append the toast instead of replacing it. */
    preserveContent?: boolean;
    onError?: (error: unknown) => void;
}

/**
 * Build the shared copy button.
 * @param value - Clipboard text or a getter evaluated at click time.
 * @param options - Button options.
 * @returns Copy button.
 */
export function createProtocolCopyButton(value: string | (() => string), options: ProtocolCopyOptions = {}): HTMLButtonElement {
    const label = options.label || t('details.copy');
    const button = el('button', {
        type: 'button', class: 'protocol-copy-btn', title: label, 'aria-label': label
    }, createIcon('copy', {class: 'icon-svg'})) as HTMLButtonElement;
    button.addEventListener('click', () => {
        const text = typeof value === 'function' ? value() : value;
        void copyWithFeedback(button, text, {
            copiedLabel: t('details.copied'), preserveContent: options.preserveContent
        }).catch((error: unknown) => {
            console.error('Failed to copy repository value', error);
            options.onError?.(error);
        });
    });
    return button;
}

export interface ProtocolCodeFieldOptions extends ProtocolCopyOptions {
    /** Short caption shown above the value. */
    caption?: string;
    /** Render as a multi-line block instead of a single truncated line. */
    block?: boolean;
}

/**
 * Build a read-only value (digest, checksum, URL, command) with a copy button.
 * @param value - Displayed and copied text.
 * @param options - Field options.
 * @returns Code field.
 */
export function createProtocolCodeField(value: string, options: ProtocolCodeFieldOptions = {}): HTMLElement {
    const code = options.block
        ? el('pre', {}, el('code', {}, value))
        : el('code', {title: value}, value);
    return el('div', {class: `protocol-code-field${options.block ? ' is-block' : ''}`},
        options.caption ? el('span', {class: 'protocol-code-caption'}, options.caption) : null,
        el('div', {class: 'protocol-code-box'}, code, createProtocolCopyButton(value, options))) as HTMLElement;
}

export interface ProtocolCommandTab {
    id: string;
    label: string;
    /** Command text, or a getter so the snippet follows the selected version. */
    command: string | (() => string);
}

export interface ProtocolCommandSectionOptions {
    title: string;
    subtitle?: string;
    tabs: readonly ProtocolCommandTab[];
    active?: string;
    onChange?: (id: string) => void;
    onCopyError?: (error: unknown) => void;
    className?: string;
}

export type ProtocolCommandSection = HTMLElement & {
    /** Recompute the active command from current state. */
    refresh: (animate?: boolean) => void;
    /** Select a tab programmatically. */
    select: (id: string) => void;
};

/**
 * Build the client-command section: one code box with format tabs and a copy button.
 * @param options - Tabs and callbacks.
 * @returns Command section with `refresh` and `select` controls.
 */
export function createProtocolCommandSection({
                                                 title, subtitle, tabs, active, onChange, onCopyError, className = ''
                                             }: ProtocolCommandSectionOptions): ProtocolCommandSection {
    let current = tabs.some(tab => tab.id === active) ? String(active) : (tabs[0]?.id || '');
    const buttons = new Map<string, HTMLButtonElement>();
    const code = el('code', {}) as HTMLElement;
    const box = el('div', {class: 'protocol-code-box protocol-command-box'}, el('pre', {}, code)) as HTMLElement;
    const currentCommand = (): string => {
        const tab = tabs.find(candidate => candidate.id === current);
        if (!tab) return '';
        return typeof tab.command === 'function' ? tab.command() : tab.command;
    };
    const paint = (animate: boolean): void => {
        for (const [id, button] of buttons) {
            const selected = id === current;
            button.classList.toggle('is-active', selected);
            button.setAttribute('aria-selected', String(selected));
            button.tabIndex = selected ? 0 : -1;
        }
        const write = (): void => {
            code.textContent = currentCommand();
        };
        if (!animate) {
            write();
            return;
        }
        void morphElementHeight(box, () => {
            write();
            code.classList.remove('is-changing');
            void code.offsetWidth;
            code.classList.add('is-changing');
        }, {duration: 200});
    };
    const select = (id: string, animate = true): void => {
        if (id === current || !tabs.some(tab => tab.id === id)) return;
        current = id;
        paint(animate);
        onChange?.(id);
    };
    const tablist = el('div', {class: 'protocol-command-tabs', role: 'tablist'}) as HTMLElement;
    for (const tab of tabs) {
        const button = el('button', {
            type: 'button', class: 'protocol-command-tab', role: 'tab', 'data-command': tab.id
        }, tab.label) as HTMLButtonElement;
        button.addEventListener('click', () => select(tab.id));
        buttons.set(tab.id, button);
        tablist.appendChild(button);
    }
    tablist.hidden = tabs.length < 2;
    box.appendChild(createProtocolCopyButton(currentCommand, {onError: onCopyError}));
    paint(false);
    const section = createProtocolSection(title, [tablist, box], {
        subtitle, className: `protocol-command-section${className ? ` ${className}` : ''}`
    }) as ProtocolCommandSection;
    section.refresh = (animate = true) => paint(animate);
    section.select = (id: string) => select(id);
    return section;
}

/* ------------------------------------------------------------------ */
/* Versions                                                            */

/* ------------------------------------------------------------------ */

export interface ProtocolVersionRowOptions {
    title: string | Node;
    /** Lifecycle badges shown next to the title. */
    badges?: ProtocolChild[];
    /** Compact facts (publisher, size, date) shown on the title row. */
    summary?: ProtocolChild[];
    actions?: ProtocolChild[];
    /** Full-width notices (locks, deprecation messages). */
    notices?: ProtocolChild[];
    /** Collapsible body or pre-bound details element; omitted when empty. */
    details?: { label: string; icon?: string; body: ProtocolChild[] } | HTMLElement | null;
    /** Visually mute retired versions (yanked, unpublished). */
    muted?: boolean;
    selected?: boolean;
    className?: string;
}

/**
 * Build one version/tag/revision row with optional collapsible details.
 * @param options - Row content.
 * @returns Version row.
 */
export function createProtocolVersionRow({
                                             title,
                                             badges,
                                             summary,
                                             actions,
                                             notices,
                                             details,
                                             muted,
                                             selected,
                                             className = ''
                                         }: ProtocolVersionRowOptions): HTMLElement {
    const states = compact(badges);
    const facts = compact(summary);
    const header = el('div', {class: 'protocol-version-header'},
        el('div', {class: 'protocol-version-title'},
            typeof title === 'string' ? el('strong', {}, title) : title,
            states.length ? el('div', {class: 'protocol-version-states'}, ...states) : null),
        facts.length ? el('div', {class: 'protocol-version-summary'}, ...facts) : null);
    const toolbar = compact(actions);
    const row = el('article', {
        class: `protocol-version-row${muted ? ' is-muted' : ''}${selected ? ' is-selected' : ''}${className ? ` ${className}` : ''}`
    }, header, ...compact(notices)) as HTMLElement;
    if (details instanceof HTMLElement) {
        if (toolbar.length) {
            row.appendChild(el('div', {class: 'protocol-version-actions'}, ...toolbar));
        }
        row.appendChild(details);
    } else if (details) {
        const body = compact(details.body);
        const detailsBody = el('div', {class: 'protocol-version-details-body'}, ...body,
            toolbar.length ? el('div', {class: 'protocol-version-actions'}, ...toolbar) : null) as HTMLElement;
        const disclosure = el('details', {class: 'protocol-version-details'},
            el('summary', {}, createIcon(details.icon || 'info'), el('span', {}, details.label)),
            detailsBody) as HTMLDetailsElement;
        bindAnimatedDetails(disclosure, {content: detailsBody, marginTop: '0.7rem'});
        row.appendChild(disclosure);
    } else if (toolbar.length) {
        row.appendChild(el('div', {class: 'protocol-version-actions'}, ...toolbar));
    }
    return row;
}

export interface ProtocolVersionListOptions<T> {
    items: readonly T[];
    pageSize?: number;
    initialPage?: number;
    renderItem: (item: T, index: number) => Node | null;
    emptyText: string;
    onPageChanged?: (page: number) => void;
}

/**
 * Build the bounded, animated, paginated version collection.
 * @param options - Collection configuration.
 * @returns Wrapper holding the list and its pager.
 */
export function createProtocolVersionList<T>({
                                                 items,
                                                 pageSize = 10,
                                                 initialPage = 0,
                                                 renderItem,
                                                 emptyText,
                                                 onPageChanged
                                             }: ProtocolVersionListOptions<T>): HTMLElement {
    const list = el('div', {class: 'protocol-version-list'}) as HTMLElement;
    const pager = el('div', {class: 'protocol-pager'}) as HTMLElement;
    createPaginatedCollection<T>({
        list, pager, items, pageSize, initialPage, renderItem,
        renderEmpty: () => createProtocolEmpty({text: emptyText}),
        previousLabel: t('common.prev'),
        nextLabel: t('common.next'),
        summary: (state: object) => t('common.pagination', state as Record<string, string | number | boolean>),
        onPageChanged
    });
    return el('div', {class: 'protocol-version-collection'}, list, pager) as HTMLElement;
}

/* ------------------------------------------------------------------ */
/* Team                                                                */

/* ------------------------------------------------------------------ */

export interface ProtocolTeamMember {
    username: string;
    userId?: string;
    level: number;
    addedAt?: string | number | null;
}

export interface ProtocolTeamInvite {
    levels: readonly number[];
    defaultLevel?: number;
    heading: string;
    hint?: string;
    placeholder: string;
    submitLabel: string;
    suggestions?: RepositoryUserSuggestions;
    /** Synchronous validation; return a localized message to reject the username. */
    validate?: (username: string) => string;
    /** Perform the invitation; return a localized message to show an inline failure. */
    onSubmit: (username: string, level: number) => Promise<string | void> | string | void;
}

export interface ProtocolTeamOptions {
    title: string;
    subtitle?: string;
    count?: number;
    members: readonly ProtocolTeamMember[];
    levelLabel: (level: number) => string;
    currentUsername?: string;
    /** Whether the viewer may edit levels, remove members, and invite. */
    canManage: boolean;
    /** Selectable levels for a member; an empty list renders a static badge. */
    editableLevels?: (member: ProtocolTeamMember) => readonly number[];
    /** Members that cannot be removed or edited (owners). */
    isProtected?: (member: ProtocolTeamMember) => boolean;
    protectedLabel?: string;
    protectedTitle?: string;
    onLevelChange?: (member: ProtocolTeamMember, level: number, select: ReturnType<typeof makeCustomSelect>) => Promise<void> | void;
    /** Remove another member, or leave when `isSelf` is true. */
    onRemove?: (member: ProtocolTeamMember, isSelf: boolean) => Promise<void> | void;
    /** Whether a non-managing viewer may leave the team. */
    canLeave?: (member: ProtocolTeamMember) => boolean;
    addedLabel?: (date: string) => string;
    removeLabel?: string;
    leaveLabel?: string;
    /** Replaces the member list (mirror or restricted notices). */
    notice?: string | null;
    animate?: boolean;
    invite?: ProtocolTeamInvite | null;
    className?: string;
}

/**
 * Set or clear the inline validation state of an invitation field.
 * @param input - Username input.
 * @param errorNode - Inline message node.
 * @param message - Localized message, empty to clear.
 */
function setInviteValidation(input: HTMLInputElement, errorNode: HTMLElement, message = ''): void {
    input.classList.toggle('is-invalid', Boolean(message));
    input.setAttribute('aria-invalid', message ? 'true' : 'false');
    errorNode.textContent = message;
    errorNode.hidden = !message;
}

/**
 * Build the invitation form.
 * @param invite - Invitation configuration.
 * @param idPrefix - Stable id prefix for accessibility wiring.
 * @returns Invitation form.
 */
function createProtocolInviteForm(
    invite: ProtocolTeamInvite, idPrefix: string, levelLabel: (level: number) => string
): HTMLFormElement {
    let level = invite.defaultLevel ?? invite.levels[0] ?? 0;
    const input = el('input', {
        id: `${idPrefix}-invite-username`, class: 'protocol-invite-input', type: 'text', maxlength: '255',
        autocomplete: 'off', placeholder: invite.placeholder,
        'aria-describedby': `${idPrefix}-invite-error`, 'aria-invalid': 'false'
    }) as HTMLInputElement;
    invite.suggestions?.attach(input);
    const error = el('span', {
        id: `${idPrefix}-invite-error`, class: 'protocol-invite-error', role: 'alert', hidden: true
    }) as HTMLElement;
    input.addEventListener('input', () => setInviteValidation(input, error));
    const select = makeCustomSelect(invite.levels.map(value => ({value: String(value), label: levelLabel(value)})),
        String(level), (value: string) => {
            level = Number(value);
        });
    select.classList.add('protocol-permission-select');
    const submit = el('button', {type: 'submit', class: 'pill-btn pill-btn--primary'},
        createIcon('userPlus'), el('span', {}, invite.submitLabel)) as HTMLButtonElement;
    const form = el('form', {class: 'protocol-invite-form', action: 'javascript:void(0);'},
        el('div', {class: 'protocol-invite-heading'},
            el('strong', {}, invite.heading),
            invite.hint ? el('span', {}, invite.hint) : null),
        el('div', {class: 'protocol-invite-controls'},
            el('div', {class: 'protocol-invite-input-wrap'}, input, error), select, submit)
    ) as HTMLFormElement;
    form.addEventListener('submit', async (event: SubmitEvent) => {
        event.preventDefault();
        const username = input.value.trim();
        const invalid = username ? (invite.validate?.(username) || '') : t('team.inviteUsernameRequired');
        if (invalid) {
            setInviteValidation(input, error, invalid);
            input.focus();
            return;
        }
        await runButtonAction(submit, async () => {
            const failure = await invite.onSubmit(username, level);
            if (failure) {
                setInviteValidation(input, error, failure);
            } else {
                setInviteValidation(input, error);
                invite.suggestions?.clear();
            }
        });
    });
    return form;
}

/**
 * Build the standard team section: members, per-member controls, and invitation form.
 * @param options - Team configuration.
 * @returns Team section.
 */
export function createProtocolTeamSection(options: ProtocolTeamOptions): HTMLElement {
    const {
        title, subtitle, count, members, levelLabel, canManage, notice, animate, invite, className = ''
    } = options;
    const currentUsername = String(options.currentUsername ?? localStorage.getItem('username') ?? '').trim().toLowerCase();
    const idPrefix = `protocol-team-${Math.random().toString(36).slice(2, 8)}`;
    const content: ProtocolChild[] = [];

    if (notice) {
        content.push(el('p', {class: 'protocol-team-notice'}, notice));
    } else {
        const list = el('div', {class: `protocol-team-list${animate ? ' is-updated' : ''}`}) as HTMLElement;
        members.forEach((member, index) => {
            const isSelf = member.username.toLowerCase() === currentUsername;
            const protectedMember = options.isProtected?.(member) === true;
            const controls = el('div', {class: 'protocol-team-controls'}) as HTMLElement;
            const levels = canManage && !protectedMember ? (options.editableLevels?.(member) || []) : [];
            if (levels.length > 0 && options.onLevelChange) {
                const select = makeCustomSelect(levels.map(value => ({value: String(value), label: levelLabel(value)})),
                    String(member.level), (value: string) => {
                        void options.onLevelChange!(member, Number(value), select);
                    });
                select.classList.add('protocol-permission-select');
                select.dataset.user = member.username;
                controls.appendChild(select);
            } else if (canManage || protectedMember) {
                controls.appendChild(createProtocolStateBadge(levelLabel(member.level), 'permission'));
            }
            if (protectedMember) {
                controls.appendChild(el('span', {class: 'protocol-owner-lock', title: options.protectedTitle || ''},
                    createIcon('fileLock'), el('span', {}, options.protectedLabel || levelLabel(member.level))));
            } else if (options.onRemove && (canManage || (isSelf && options.canLeave?.(member) === true))) {
                const leaving = isSelf;
                const label = leaving ? (options.leaveLabel || t('team.leave')) : (options.removeLabel || t('common.remove'));
                controls.appendChild(createProtocolAction({
                    label, icon: leaving ? 'logout' : 'delete', variant: 'danger',
                    data: {user: member.username, 'user-id': member.userId || ''},
                    onClick: () => options.onRemove!(member, leaving)
                }));
            }
            const secondary = member.addedAt
                ? el('span', {}, options.addedLabel
                    ? options.addedLabel(formatRepositoryTimestamp(member.addedAt))
                    : formatRepositoryTimestamp(member.addedAt))
                : (canManage ? null : el('span', {}, levelLabel(member.level)));
            const row = el('div', {class: 'protocol-team-row'},
                el('div', {class: 'protocol-team-identity'},
                    createUserIdentity(member.username, {avatar: true}), secondary),
                controls.childNodes.length ? controls : null) as HTMLElement;
            if (animate) row.style.animationDelay = `${Math.min(index, 8) * 35}ms`;
            list.appendChild(row);
        });
        content.push(list);
        if (canManage && invite) {
            content.push(createProtocolInviteForm(invite, idPrefix, levelLabel));
        }
    }
    return createProtocolSection(title, content, {
        subtitle, count, className: `protocol-team-section${className ? ` ${className}` : ''}`
    });
}
