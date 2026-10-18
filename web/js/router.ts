/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

/**
 * Lightweight client-side router (History API) with page enter/leave animation.
 * Soft-navigates within the same section (e.g. /docs -> /docs/...) without remounting.
 */

import {canonicalPageURL} from './lib/doc-routes.ts';
import {smoothScrollToTop, wait} from '@renop/ui/scroll';
import {delegate, retriggerClass} from '@renop/ui/dom';

export interface RouteContext {
    path: string;
    params: Record<string, string>;
    root: HTMLElement;
    soft: boolean;
}

export type RouteCleanup = () => void | Promise<void>;
export type RouteHandler = (ctx: RouteContext) => void | RouteCleanup | Promise<void | RouteCleanup>;

export interface Route {
    pattern: string;
    handler: RouteHandler;
}

export interface MatchedRoute {
    route: Route;
    params: Record<string, string>;
}

export interface NavigateOptions {
    replace?: boolean;
}

const routes: Route[] = [];
let currentCleanup: RouteCleanup | null = null;
let firstRender = true;
let rendering = false;
let pendingRender = false;
let previousPath: string | null = null;
let previousView: string | null = null;

/**
 * Register a path pattern and its page renderer.
 */
export function registerRoute(pattern: string, handler: RouteHandler): void {
    routes.push({pattern, handler});
}

/**
 * Match a pathname against registered routes.
 */
function matchRoute(path: string): MatchedRoute | null {
    let p = path || '/';
    if (!p.startsWith('/')) p = '/' + p;
    if (p.length > 1 && p.endsWith('/')) p = p.slice(0, -1);

    for (const route of routes) {
        if (route.pattern === p) {
            return {route, params: {}};
        }
        if (route.pattern.endsWith('/*')) {
            const prefix = route.pattern.slice(0, -2);
            if (p === prefix) {
                return {route, params: {splat: ''}};
            }
            if (p.startsWith(prefix + '/')) {
                return {route, params: {splat: p.slice(prefix.length + 1)}};
            }
        }
    }
    return null;
}

/**
 * Section key used to decide soft vs full navigation.
 */
function sectionKey(path: string): string {
    let p = path || '/';
    if (!p.startsWith('/')) p = '/' + p;
    if (p.length > 1 && p.endsWith('/')) p = p.slice(0, -1);
    if (p === '/docs' || p.startsWith('/docs/')) return 'docs';
    if (p === '/download') return 'download';
    if (p === '/api' || p.startsWith('/api/')) return 'api';
    if (p === '/contributors') return 'contributors';
    if (p === '/') return 'home';
    return p;
}

/**
 * Push or replace history and render the matching route.
 */
export function navigate(path: string | URL, {replace = false}: NavigateOptions = {}): Promise<void> {
    const raw = typeof path === 'string' ? path : path.pathname + path.search + path.hash;
    const url = raw.startsWith('/') ? raw : '/' + raw;
    if (replace) history.replaceState({}, '', url);
    else history.pushState({}, '', url);
    return renderRoute();
}

/**
 * Resolve the current pathname, run leave animation / cleanup when needed,
 * invoke the matched route handler, and play the enter animation.
 */
export async function renderRoute(): Promise<void> {
    if (rendering) {
        pendingRender = true;
        return;
    }
    rendering = true;

    try {
        const canonical = canonicalPageURL(new URL(location.href));
        if (canonical !== location.pathname + location.search + location.hash) {
            history.replaceState({}, '', canonical);
        }
        const path = location.pathname || '/';
        const matched = matchRoute(path) || matchRoute('/');
        const root = document.getElementById('page-root') as HTMLElement | null;
        if (!root || !matched) return;

        const view = new URLSearchParams(location.search).get('view');
        const soft =
            !firstRender &&
            previousPath != null &&
            previousView === view &&
            sectionKey(previousPath) === sectionKey(path) &&
            ['docs', 'api'].includes(sectionKey(path)) &&
            root.querySelector('.docs-layout') !== null;

        previousPath = path;
        previousView = view;

        if (!soft) {
            if (!firstRender && root.childNodes.length) {
                root.classList.remove('page-enter');
                root.classList.add('page-leave');
                await wait(180);
            }
            firstRender = false;

            if (typeof currentCleanup === 'function') {
                try {
                    await currentCleanup();
                } catch {
                    /* ignore */
                }
                currentCleanup = null;
            }

            root.classList.remove('page-leave');
            root.replaceChildren();

            if ((window.scrollY || document.documentElement.scrollTop) > 0) {
                smoothScrollToTop(350);
            }
        }

        document.querySelectorAll<HTMLAnchorElement>('.nav-links a[data-link]').forEach((a) => {
            const href = a.getAttribute('href') || '';
            const active = href === path || (href !== '/' && path.startsWith(href));
            a.classList.toggle('active', active);
        });

        const result = await matched.route.handler({
            path,
            params: matched.params,
            root,
            soft,
        });

        if (typeof result === 'function') {
            currentCleanup = result as RouteCleanup;
        }

        if (!soft) {
            retriggerClass(root, 'page-enter');
        }
    } finally {
        rendering = false;
        if (pendingRender) {
            pendingRender = false;
            await renderRoute();
        }
    }
}

/**
 * Wire client-side navigation: intercept `a[data-link]` clicks and handle `popstate`.
 */
export function initRouter(): void {
    delegate(document, 'click', 'a[data-link]', (e: MouseEvent, a: HTMLElement) => {
        if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
        const href = a.getAttribute('href');
        if (!href || href.startsWith('http') || href.startsWith('//') || href.startsWith('#')) return;
        e.preventDefault();
        if (href !== location.pathname + location.search + location.hash) {
            void navigate(href);
        } else {
            void renderRoute();
        }
    });

    window.addEventListener('popstate', () => {
        void renderRoute();
    });
}

