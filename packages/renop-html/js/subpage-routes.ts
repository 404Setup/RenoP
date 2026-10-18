/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface TrafficSubpageRouteMatch {
    tabId: 'traffic-cards' | 'traffic-card-create' | 'traffic-card-status' | 'traffic-logs';
    cardId?: string;
}

export interface StatisticsNavigationParams {
    scope?: string;
    target?: string;
    range?: string;
    repository?: string;
    format?: string;
    namespace?: string;
    packageName?: string;
    fromDashboard?: boolean;
}

let subpageSwitchTabHandler: ((tabId: string) => unknown) | null = null;

/** Register the SPA tab switcher so route helpers do not statically import main.ts. */
export function setSubpageSwitchTabHandler(fn: (tabId: string) => unknown): void {
    subpageSwitchTabHandler = fn;
}

/** Dispatch a registered SPA tab switch without creating static module cycles. */
export function requestSubpageSwitchTab(tabId: string): void {
    if (typeof subpageSwitchTabHandler === 'function') {
        void subpageSwitchTabHandler(tabId);
    }
}

/** Navigate back to the main dashboard overview subpage. */
export function navigateToDashboard(): void {
    if (window.location.pathname !== '/dashboard') {
        window.history.pushState(null, '', '/dashboard');
    }
    requestSubpageSwitchTab('dashboard');
}

/** Match `/statistics` or `/dashboard/statistics` routes. */
export function statisticsRouteFromPath(pathname: string = window.location.pathname): string {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (normalized === '/statistics' || normalized === '/dashboard/statistics') {
        return 'statistics';
    }
    return '';
}

/** Navigate to the detailed statistics view with optional initial scope/target parameters. */
export function navigateToStatistics(params: StatisticsNavigationParams = {}): void {
    const base = params.fromDashboard ? '/dashboard/statistics' : '/statistics';
    const qs = new URLSearchParams();
    if (params.scope) qs.set('scope', params.scope);
    if (params.target) qs.set('target', params.target);
    if (params.range) qs.set('range', params.range);
    if (params.repository) qs.set('repository', params.repository);
    if (params.format) qs.set('format', params.format);
    if (params.namespace) qs.set('namespace', params.namespace);
    if (params.packageName) qs.set('package', params.packageName);
    const url = qs.size ? `${base}?${qs.toString()}` : base;
    window.history.pushState(null, '', url);
    requestSubpageSwitchTab('statistics');
}

/** Navigate directly to the server network traffic subpage. */
export function navigateToNetworkTraffic(): void {
    const path = '/dashboard/network';
    if (window.location.pathname !== path) {
        window.history.pushState(null, '', path);
    }
    requestSubpageSwitchTab('network-traffic');
}

/** Parse dashboard reset-card and traffic-log subpage URLs. */
export function trafficSubpageFromPath(pathname: string = window.location.pathname): TrafficSubpageRouteMatch | null {
    const normalized = String(pathname || '/').replace(/\/+$/, '') || '/';
    if (normalized === '/dashboard/traffic-cards') {
        return {tabId: 'traffic-cards'};
    }
    if (normalized === '/dashboard/traffic-cards/create') {
        return {tabId: 'traffic-card-create'};
    }
    if (normalized === '/dashboard/traffic-cards/status') {
        return {tabId: 'traffic-card-status'};
    }
    if (normalized.startsWith('/dashboard/traffic-cards/status/')) {
        const rest = normalized.slice('/dashboard/traffic-cards/status/'.length);
        if (rest && !rest.includes('/')) {
            return {tabId: 'traffic-card-status', cardId: decodeURIComponent(rest)};
        }
    }
    if (normalized === '/dashboard/traffic-logs') {
        return {tabId: 'traffic-logs'};
    }
    return null;
}

/** Build the canonical URL path for a traffic subpage tab. */
export function trafficRouteForTab(tabId: string, cardId: string = ''): string {
    if (tabId === 'traffic-cards') return '/dashboard/traffic-cards';
    if (tabId === 'traffic-card-create') return '/dashboard/traffic-cards/create';
    if (tabId === 'traffic-card-status') {
        return cardId
            ? `/dashboard/traffic-cards/status/${encodeURIComponent(cardId)}`
            : '/dashboard/traffic-cards/status';
    }
    if (tabId === 'traffic-logs') return '/dashboard/traffic-logs';
    return '/dashboard';
}

/** Navigate to one of the dashboard traffic/reset-card subpages. */
export function navigateTrafficSubpage(
    tabId: TrafficSubpageRouteMatch['tabId'],
    cardId: string = ''
): void {
    const path = trafficRouteForTab(tabId, cardId);
    if (window.location.pathname !== path) {
        window.history.pushState(null, '', path);
    }
    requestSubpageSwitchTab(tabId);
}

/** Open the redesigned Reset Card Management overview subpage. */
export function navigateToTrafficCards(): void {
    navigateTrafficSubpage('traffic-cards');
}

/** Open the independent Create Reset Card subpage. */
export function navigateToTrafficCardCreate(): void {
    navigateTrafficSubpage('traffic-card-create');
}

/** Open the independent Reset Card Status subpage (optionally pre-selecting a card ID). */
export function navigateToTrafficCardStatus(cardId: string = ''): void {
    navigateTrafficSubpage('traffic-card-status', cardId);
}

/** Open the independent Traffic Deduction Logs subpage. */
export function navigateToTrafficLogs(): void {
    navigateTrafficSubpage('traffic-logs');
}
