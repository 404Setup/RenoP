/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {byId, el} from '@renop/ui/dom';
import {createLoadingState} from '@renop/ui/loading';
import {type CustomSelectController, makeCustomSelect} from '@renop/ui/custom-select';
import {
    type StatisticsBreakdownItemData,
    StatisticsReportResponse,
    type StatisticsReportResponseData,
    type StatisticsScopePackageData,
    StatisticsScopesResponse,
    type StatisticsScopesResponseData,
} from '@renop/proto';
import {fetchProto} from './api.js';
import {formatBytes} from './browser/utils.js';
import {t} from './i18n.js';
import {navigateBack} from './back-navigation.js';
import {formatTimestamp} from './time.js';
import {exitProtectedRouteOnDenial, requestProtectedRouteExit} from './protected-route.js';
import {createIcon} from '@renop/ui';
import {showAlert} from './alert.js';
import {formatCompactCount, formatPeriodDelta, renderDualSeriesSVGChart} from './analytics-charts.js';
/**
 * Determine whether the current pathname targets the Detailed Statistics workspace.
 */
import {navigateToDashboard} from './subpage-routes.js';

interface ScopeOptionDescriptor {
    value: string;
    scope: 'global' | 'repository' | 'team' | 'package' | 'owned';
    target?: string;
    pkg?: StatisticsScopePackageData;
    label: string;
    group: string;
}

interface StatisticsQueryState {
    scopeValue: string;
    range: string;
    groupBy: string;
    metric: 'downloads' | 'bytes';
    search: string;
    filterFormat: string;
    filterRepository: string;
    cursor: string;
    cursorStack: string[];
}

const statsState: StatisticsQueryState = {
    scopeValue: '',
    range: '7d',
    groupBy: 'package',
    metric: 'downloads',
    search: '',
    filterFormat: '',
    filterRepository: '',
    cursor: '',
    cursorStack: [],
};

let scopesCache: StatisticsScopesResponseData | null = null;
let scopeOptions: ScopeOptionDescriptor[] = [];
let scopeSelectController: CustomSelectController | null = null;

function animateSectionUpdate(container: HTMLElement | null, staggerSelector?: string): void {
    if (!container || typeof container.animate !== 'function') return;
    if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    container.animate(
        [{opacity: 0.4, transform: 'translateY(6px)'}, {opacity: 1, transform: 'none'}],
        {duration: 240, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)'}
    );
    if (!staggerSelector) return;
    const children = container.querySelectorAll<HTMLElement>(staggerSelector);
    children.forEach((child, index) => {
        if (index >= 16 || typeof child.animate !== 'function') return;
        child.animate(
            [{opacity: 0, transform: 'translateY(8px)'}, {opacity: 1, transform: 'none'}],
            {
                duration: 240,
                delay: Math.min(index * 22, 180),
                fill: 'backwards',
                easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)',
            }
        );
    });
}

let lastReport: StatisticsReportResponseData | null = null;
let loadSeq = 0;
let searchDebounce: ReturnType<typeof setTimeout> | null = null;

export {navigateToStatistics, statisticsRouteFromPath} from './subpage-routes.js';

function buildScopeOptions(scopes: StatisticsScopesResponseData): ScopeOptionDescriptor[] {
    const options: ScopeOptionDescriptor[] = [];
    if (scopes.can_view_global) {
        options.push({
            value: 'global',
            scope: 'global',
            label: t('statistics.scopeGlobal') || 'Global Instance',
            group: t('statistics.scopeGroupPlatform') || 'Platform',
        });
    }
    const repos = Array.isArray(scopes.repositories) ? scopes.repositories : [];
    for (const repo of repos) {
        options.push({
            value: `repository:${repo}`,
            scope: 'repository',
            target: repo,
            label: repo,
            group: t('statistics.scopeGroupRepositories') || 'Moderated Repositories',
        });
    }
    const teams = Array.isArray(scopes.teams) ? scopes.teams : [];
    for (const team of teams) {
        const prefix = team.prefix || '';
        if (!prefix) continue;
        const label = team.display_name ? `${team.display_name} (@${prefix})` : `@${prefix}`;
        options.push({
            value: `team:${prefix}`,
            scope: 'team',
            target: prefix,
            label,
            group: t('statistics.scopeGroupTeams') || 'Teams',
        });
    }
    const packages = Array.isArray(scopes.packages) ? scopes.packages : [];
    if (packages.length > 0 || teams.length > 0) {
        options.push({
            value: 'owned',
            scope: 'owned',
            label: t('statistics.scopeOwned') || 'All Owned Packages & Teams',
            group: t('statistics.scopeGroupPersonal') || 'My Scope',
        });
    }
    for (const pkg of packages) {
        const namePart = pkg.namespace ? `${pkg.namespace}:${pkg.package_name}` : (pkg.package_name || '');
        const key = `${pkg.format || ''}|${pkg.repository || ''}|${pkg.namespace || ''}|${pkg.package_name || ''}`;
        options.push({
            value: `package:${key}`,
            scope: 'package',
            pkg,
            label: `${namePart} (${pkg.repository || ''})`,
            group: t('statistics.scopeGroupPackages') || 'Owned Packages',
        });
    }
    return options;
}

function applyInitialURLParams(): void {
    const qs = new URLSearchParams(window.location.search);
    const scope = (qs.get('scope') || '').toLowerCase();
    const target = qs.get('target') || '';
    const range = (qs.get('range') || '').toLowerCase();
    if (['24h', '7d', '30d', '90d', 'all'].includes(range)) {
        statsState.range = range;
    }
    if (scope === 'global') {
        statsState.scopeValue = 'global';
    } else if (scope === 'repository' && target) {
        statsState.scopeValue = `repository:${target}`;
    } else if (scope === 'team' && target) {
        statsState.scopeValue = `team:${target}`;
    } else if (scope === 'owned') {
        statsState.scopeValue = 'owned';
    } else if (scope === 'package') {
        const fmt = qs.get('format') || '';
        const repo = qs.get('repository') || '';
        const ns = qs.get('namespace') || '';
        const pkg = qs.get('package') || '';
        statsState.scopeValue = `package:${fmt}|${repo}|${ns}|${pkg}`;
    }
    statsState.filterRepository = qs.get('repository') && scope !== 'package' ? (qs.get('repository') || '') : '';
    statsState.filterFormat = qs.get('format') && scope !== 'package' ? (qs.get('format') || '') : '';
    statsState.cursor = '';
    statsState.cursorStack = [];
}

function populateScopeSelect(): void {
    const host = byId('statistics-scope-select-host');
    if (!host) return;

    const options = scopeOptions.length
        ? scopeOptions.map(opt => ({
            value: opt.value,
            label: opt.label,
            group: opt.group,
        }))
        : [{value: '', label: t('statistics.noScopes') || 'No accessible scopes'}];

    const matched = scopeOptions.find(opt => opt.value === statsState.scopeValue) || scopeOptions[0];
    statsState.scopeValue = matched ? matched.value : '';

    if (scopeSelectController && scopeSelectController.isConnected) {
        scopeSelectController.setOptions(options, statsState.scopeValue);
        return;
    }

    scopeSelectController?.destroy();
    scopeSelectController = makeCustomSelect(options, statsState.scopeValue, nextValue => {
        if (nextValue === statsState.scopeValue) return;
        statsState.scopeValue = nextValue;
        statsState.filterFormat = '';
        statsState.filterRepository = '';
        statsState.cursor = '';
        statsState.cursorStack = [];
        void fetchAndRenderReport();
    });
    const btn = scopeSelectController.querySelector('button');
    const fieldLabel = host.parentElement?.querySelector('label');
    if (btn?.id && fieldLabel) {
        fieldLabel.htmlFor = btn.id;
    }
    host.replaceChildren(scopeSelectController);
}

function selectedScope(): ScopeOptionDescriptor | null {
    return scopeOptions.find(opt => opt.value === statsState.scopeValue) || scopeOptions[0] || null;
}

function updateGroupControlsVisibility(currentScope: ScopeOptionDescriptor | null): void {
    const userBtn = byId('statistics-group-user-btn') as HTMLButtonElement | null;
    const allowUsers = currentScope?.scope === 'global' || currentScope?.scope === 'repository';
    if (userBtn) {
        userBtn.hidden = !allowUsers;
        userBtn.disabled = !allowUsers;
    }
    if (!allowUsers && statsState.groupBy === 'user') {
        statsState.groupBy = 'package';
    }
    byId('statistics-group-tabs')?.querySelectorAll<HTMLElement>('.analytics-seg-btn').forEach(btn => {
        btn.classList.toggle('is-active', btn.dataset.group === statsState.groupBy);
    });
    byId('statistics-range-group')?.querySelectorAll<HTMLElement>('.analytics-seg-btn').forEach(btn => {
        btn.classList.toggle('is-active', btn.dataset.range === statsState.range);
    });
    byId('statistics-metric-toggle')?.querySelectorAll<HTMLElement>('.analytics-seg-btn').forEach(btn => {
        btn.classList.toggle('is-active', btn.dataset.metric === statsState.metric);
    });
}

function renderKpiCards(report: StatisticsReportResponseData): void {
    const grid = byId('statistics-kpis');
    if (!grid) return;

    const s = report.summary || {};
    const dlDelta = formatPeriodDelta(s.period_downloads, s.prev_period_downloads);
    const bytesDelta = formatPeriodDelta(s.period_bytes, s.prev_period_bytes);

    const cards = [
        {
            label: t('statistics.totalDownloads') || 'Total Downloads',
            value: formatCompactCount(s.total_downloads),
            sub: t('statistics.periodDownloadsValue', {count: formatCompactCount(s.period_downloads)})
                || `Period: ${formatCompactCount(s.period_downloads)}`,
            delta: dlDelta,
            icon: 'download',
            accent: 'blue',
        },
        {
            label: t('statistics.totalBandwidth') || 'Total Traffic Volume',
            value: formatBytes(Number(s.total_bytes || 0)),
            sub: t('statistics.periodBytesValue', {bytes: formatBytes(Number(s.period_bytes || 0))})
                || `Period: ${formatBytes(Number(s.period_bytes || 0))}`,
            delta: bytesDelta,
            icon: 'network',
            accent: 'emerald',
        },
        {
            label: t('statistics.uniquePackages') || 'Unique Packages / Versions',
            value: formatCompactCount(s.unique_packages),
            sub: t('statistics.versionsAndRepos', {
                versions: formatCompactCount(s.unique_versions),
                repos: formatCompactCount(s.unique_repositories),
            }) || `${formatCompactCount(s.unique_versions)} versions · ${formatCompactCount(s.unique_repositories)} repos`,
            icon: 'box',
            accent: 'violet',
        },
        {
            label: t('statistics.activeUsers') || 'Active Consumers / Last Activity',
            value: formatCompactCount(s.unique_users),
            sub: Number(s.last_activity_at || 0) > 0
                ? formatTimestamp(Number(s.last_activity_at))
                : (t('common.noData') || 'No activity'),
            icon: 'identity',
            accent: 'amber',
        },
    ];

    grid.replaceChildren(...cards.map(card =>
        el('article', {class: `analytics-kpi-card analytics-kpi-card--${card.accent}`},
            el('div', {class: 'analytics-kpi-top'},
                el('span', {class: 'analytics-kpi-label'}, card.label),
                el('span', {class: 'analytics-kpi-icon', 'aria-hidden': 'true'}, createIcon(card.icon))
            ),
            el('div', {class: 'analytics-kpi-value-row'},
                el('strong', {class: 'analytics-kpi-value'}, card.value),
                card.delta
                    ? el('span', {class: `analytics-delta-pill is-${card.delta.tone}`}, card.delta.text)
                    : null
            ),
            el('p', {class: 'analytics-kpi-sub'}, card.sub)
        )
    ));
    animateSectionUpdate(grid, '.analytics-kpi-card');
}

function renderTimeline(report: StatisticsReportResponseData): void {
    const container = byId('statistics-timeline-chart');
    const sub = byId('statistics-timeline-subtitle');
    if (!container) return;

    const points = (report.timeline || []).map(pt => {
        const ts = Number(pt.day_ts || 0);
        const dateLabel = ts > 0 ? formatTimestamp(ts, {dateOnly: true}) : '';
        return {
            label: dateLabel,
            primary: statsState.metric === 'downloads' ? Number(pt.downloads || 0) : Number(pt.bytes || 0),
            secondary: statsState.metric === 'downloads' ? Number(pt.bytes || 0) : Number(pt.downloads || 0),
        };
    });

    if (sub) {
        const fromText = Number(report.from_ts || 0) > 0 ? formatTimestamp(Number(report.from_ts), {dateOnly: true}) : t('statistics.range.all');
        const toText = Number(report.to_ts || 0) > 0 ? formatTimestamp(Number(report.to_ts), {dateOnly: true}) : '';
        sub.textContent = toText ? `${fromText} — ${toText}` : String(fromText || '');
    }

    renderDualSeriesSVGChart(container, points, {
        primaryLabel: statsState.metric === 'downloads'
            ? (t('statistics.downloads') || 'Downloads')
            : (t('statistics.bandwidth') || 'Traffic Volume'),
        secondaryLabel: '',
        primaryColor: statsState.metric === 'downloads' ? '#3b82f6' : '#10b981',
        showSecondary: false,
        formatValue: statsState.metric === 'downloads'
            ? val => formatCompactCount(val)
            : val => formatBytes(val),
        emptyMessage: t('statistics.noTimelineData') || 'No download activity recorded for this period.',
    });
    animateSectionUpdate(container);
}

function renderBreakdownCard(
    containerId: string,
    items: StatisticsBreakdownItemData[] | undefined,
    kind: 'format' | 'repository'
): void {
    const container = byId(containerId);
    if (!container) return;
    const rows = Array.isArray(items) ? items : [];
    if (!rows.length) {
        container.replaceChildren(el('p', {class: 'analytics-empty-hint'}, t('common.noData') || 'No data'));
        return;
    }
    const maxDl = Math.max(1, ...rows.map(item => Number(item.downloads || 0)));
    container.replaceChildren(...rows.slice(0, 8).map(item => {
        const rawKey = item.label || item.key || '-';
        const dl = Number(item.downloads || 0);
        const pct = Math.max(2, Math.min(100, Math.round((dl / maxDl) * 100)));
        const activeFilter = kind === 'format'
            ? statsState.filterFormat === rawKey.toLowerCase()
            : statsState.filterRepository === rawKey.toLowerCase();

        const btn = el('button', {
                type: 'button',
                class: `analytics-breakdown-row${activeFilter ? ' is-selected' : ''}`,
            },
            el('div', {class: 'analytics-breakdown-head'},
                el('strong', {}, rawKey),
                el('span', {}, `${formatCompactCount(dl)} · ${formatBytes(Number(item.bytes || 0))}`)
            ),
            el('div', {class: 'analytics-breakdown-track'},
                el('div', {class: `analytics-breakdown-fill is-${kind}`, style: {width: `${pct}%`}})
            )
        );
        btn.addEventListener('click', () => {
            const val = rawKey.toLowerCase();
            if (kind === 'format') {
                statsState.filterFormat = statsState.filterFormat === val ? '' : val;
            } else {
                statsState.filterRepository = statsState.filterRepository === val ? '' : val;
            }
            statsState.cursor = '';
            statsState.cursorStack = [];
            void fetchAndRenderReport();
        });
        return btn;
    }));
    animateSectionUpdate(container, '.analytics-breakdown-row');
}

function renderFilterChips(): void {
    const wrap = byId('statistics-active-filters');
    if (!wrap) return;
    const chips: HTMLElement[] = [];
    if (statsState.filterFormat) {
        chips.push(el('button', {
            type: 'button',
            class: 'analytics-chip',
            onclick: () => {
                statsState.filterFormat = '';
                statsState.cursor = '';
                statsState.cursorStack = [];
                void fetchAndRenderReport();
            }
        }, `${t('statistics.group.format') || 'Format'}: ${statsState.filterFormat} ×`));
    }
    if (statsState.filterRepository) {
        chips.push(el('button', {
            type: 'button',
            class: 'analytics-chip',
            onclick: () => {
                statsState.filterRepository = '';
                statsState.cursor = '';
                statsState.cursorStack = [];
                void fetchAndRenderReport();
            }
        }, `${t('statistics.group.repository') || 'Repository'}: ${statsState.filterRepository} ×`));
    }
    wrap.hidden = chips.length === 0;
    wrap.replaceChildren(...chips);
}

function renderBreakdownTable(report: StatisticsReportResponseData): void {
    const container = byId('statistics-table-container');
    const pagination = byId('statistics-pagination');
    if (!container || !pagination) return;

    const items = Array.isArray(report.items) ? report.items : [];
    if (!items.length) {
        container.replaceChildren(el('div', {class: 'analytics-empty-box'}, t('statistics.noMatchingRecords') || 'No matching statistics entries found.'));
        pagination.replaceChildren();
        return;
    }

    const table = el('table', {class: 'analytics-table'},
        el('thead', {},
            el('tr', {},
                el('th', {}, '#'),
                el('th', {}, t(`statistics.group.${statsState.groupBy}`) || t('common.name') || 'Item'),
                el('th', {}, t('statistics.contextColumn') || 'Repository / Format'),
                el('th', {class: 'is-num'}, t('statistics.downloads') || 'Downloads'),
                el('th', {class: 'is-num'}, t('statistics.bandwidth') || 'Traffic'),
                el('th', {class: 'is-num'}, t('statistics.share') || 'Share'),
                el('th', {}, t('statistics.lastActivity') || 'Last Activity')
            )
        ),
        el('tbody', {},
            ...items.map((item, idx) => {
                const nameText = item.label || item.package_name || item.repository || item.username || item.format || '-';
                const share = Number(item.share_percent || 0);
                const contextParts = [item.repository, item.format, item.version ? `v${item.version}` : ''].filter(Boolean);
                const versionsNote = Number(item.versions_count || 0) > 1
                    ? `${item.versions_count} ${t('statistics.versionsUnit') || 'versions'}`
                    : '';
                return el('tr', {},
                    el('td', {class: 'analytics-rank-cell'}, String(statsState.cursorStack.length * 25 + idx + 1)),
                    el('td', {},
                        el('div', {class: 'analytics-item-main'},
                            el('strong', {}, nameText),
                            versionsNote ? el('small', {class: 'analytics-item-sub'}, versionsNote) : null
                        )
                    ),
                    el('td', {},
                        el('div', {class: 'analytics-tag-row'},
                            ...contextParts.map(part => el('span', {class: 'analytics-tag'}, String(part)))
                        )
                    ),
                    el('td', {class: 'is-num'}, formatCompactCount(item.downloads)),
                    el('td', {class: 'is-num'}, formatBytes(Number(item.bytes || 0))),
                    el('td', {class: 'is-num'},
                        el('div', {class: 'analytics-share-cell'},
                            el('span', {}, `${share.toFixed(1)}%`),
                            el('div', {class: 'analytics-share-bar'},
                                el('div', {
                                    class: 'analytics-share-fill',
                                    style: {width: `${Math.min(100, Math.max(2, share))}%`}
                                })
                            )
                        )
                    ),
                    el('td', {}, Number(item.last_download_at || 0) > 0
                        ? formatTimestamp(Number(item.last_download_at))
                        : '-')
                );
            })
        )
    );
    container.replaceChildren(table);
    animateSectionUpdate(container, 'tbody tr');

    const hasPrev = statsState.cursorStack.length > 0;
    const hasNext = Boolean(report.next_cursor);
    const total = Number(report.total_items || items.length);
    pagination.replaceChildren(
        el('span', {class: 'analytics-page-summary'}, t('statistics.totalEntries', {count: formatCompactCount(total)}) || `Total: ${total}`),
        el('div', {class: 'analytics-page-actions'},
            el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm',
                disabled: !hasPrev,
                onclick: () => {
                    statsState.cursor = statsState.cursorStack.pop() || '';
                    void fetchAndRenderReport();
                }
            }, t('common.prev') || 'Previous'),
            el('button', {
                type: 'button',
                class: 'pill-btn pill-btn--soft pill-btn--sm',
                disabled: !hasNext,
                onclick: () => {
                    if (!report.next_cursor) return;
                    statsState.cursorStack.push(statsState.cursor);
                    statsState.cursor = report.next_cursor;
                    void fetchAndRenderReport();
                }
            }, t('common.next') || 'Next')
        )
    );
}

async function fetchAndRenderReport(): Promise<void> {
    const seq = ++loadSeq;
    const scopeDesc = selectedScope();
    updateGroupControlsVisibility(scopeDesc);
    renderFilterChips();

    const kpis = byId('statistics-kpis');
    const tableWrap = byId('statistics-table-container');
    if (!lastReport && kpis) kpis.replaceChildren(createLoadingState(t('common.loading'), 'statistics-loading'));
    if (tableWrap) tableWrap.replaceChildren(createLoadingState(t('common.loading'), 'statistics-loading'));

    if (!scopeDesc) {
        if (kpis) kpis.replaceChildren();
        if (tableWrap) tableWrap.replaceChildren(el('div', {class: 'analytics-empty-box'}, t('statistics.noScopes') || 'You do not have access to any analytics scopes yet.'));
        return;
    }

    const qs = new URLSearchParams();
    qs.set('scope', scopeDesc.scope);
    if (scopeDesc.target) qs.set('target', scopeDesc.target);
    if (scopeDesc.scope === 'package' && scopeDesc.pkg) {
        if (scopeDesc.pkg.format) qs.set('format', scopeDesc.pkg.format);
        if (scopeDesc.pkg.repository) qs.set('repository', scopeDesc.pkg.repository);
        if (scopeDesc.pkg.namespace) qs.set('namespace', scopeDesc.pkg.namespace);
        if (scopeDesc.pkg.package_name) qs.set('package', scopeDesc.pkg.package_name);
    }
    qs.set('range', statsState.range);
    qs.set('group_by', statsState.groupBy);
    qs.set('limit', '25');
    if (statsState.search.trim()) qs.set('search', statsState.search.trim());
    if (statsState.filterFormat && scopeDesc.scope !== 'package') qs.set('format', statsState.filterFormat);
    if (statsState.filterRepository && scopeDesc.scope !== 'package' && scopeDesc.scope !== 'repository') {
        qs.set('repository', statsState.filterRepository);
    }
    if (statsState.cursor) qs.set('cursor', statsState.cursor);

    try {
        const {response, data} = await fetchProto(`/api/statistics/report?${qs.toString()}`, StatisticsReportResponse);
        if (seq !== loadSeq) return;
        if (!response.ok) {
            if (exitProtectedRouteOnDenial(response)) return;
            throw new Error(`HTTP ${response.status}`);
        }
        if (!data) return;
        lastReport = data;
        renderKpiCards(data);
        renderTimeline(data);
        renderBreakdownCard('statistics-formats-breakdown', data.formats, 'format');
        renderBreakdownCard('statistics-repos-breakdown', data.repositories, 'repository');
        renderBreakdownTable(data);
    } catch (error) {
        if (seq !== loadSeq) return;
        console.error('Failed to load statistics report', error);
        showAlert(t('statistics.loadFailed') || 'Failed to load statistics report', 'error');
        if (tableWrap) tableWrap.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, t('statistics.loadFailed') || 'Failed to load statistics report'));
    }
}

function wireStatisticsEvents(): void {
    const backBtn = byId('btn-statistics-back');
    if (backBtn && !backBtn.dataset.wired) {
        backBtn.dataset.wired = 'true';
        backBtn.addEventListener('click', () => {
            if (window.location.pathname.startsWith('/dashboard/')) {
                navigateToDashboard();
            } else {
                navigateBack();
            }
        });
    }

    const refreshBtn = byId('btn-statistics-refresh');
    if (refreshBtn && !refreshBtn.dataset.wired) {
        refreshBtn.dataset.wired = 'true';
        refreshBtn.addEventListener('click', () => void loadStatisticsPage(true));
    }

    const rangeGroup = byId('statistics-range-group');
    if (rangeGroup && !rangeGroup.dataset.wired) {
        rangeGroup.dataset.wired = 'true';
        rangeGroup.addEventListener('click', event => {
            const btn = (event.target as Element | null)?.closest('[data-range]') as HTMLElement | null;
            if (!btn || !btn.dataset.range || btn.dataset.range === statsState.range) return;
            statsState.range = btn.dataset.range;
            statsState.cursor = '';
            statsState.cursorStack = [];
            void fetchAndRenderReport();
        });
    }

    const groupTabs = byId('statistics-group-tabs');
    if (groupTabs && !groupTabs.dataset.wired) {
        groupTabs.dataset.wired = 'true';
        groupTabs.addEventListener('click', event => {
            const btn = (event.target as Element | null)?.closest('[data-group]') as HTMLButtonElement | null;
            if (!btn || btn.disabled || btn.hidden || !btn.dataset.group) return;
            if (btn.dataset.group === statsState.groupBy) return;
            statsState.groupBy = btn.dataset.group;
            statsState.cursor = '';
            statsState.cursorStack = [];
            void fetchAndRenderReport();
        });
    }

    const metricToggle = byId('statistics-metric-toggle');
    if (metricToggle && !metricToggle.dataset.wired) {
        metricToggle.dataset.wired = 'true';
        metricToggle.addEventListener('click', event => {
            const btn = (event.target as Element | null)?.closest('[data-metric]') as HTMLElement | null;
            if (!btn || !btn.dataset.metric) return;
            statsState.metric = btn.dataset.metric === 'bytes' ? 'bytes' : 'downloads';
            metricToggle.querySelectorAll<HTMLElement>('.analytics-seg-btn').forEach(item => {
                item.classList.toggle('is-active', item.dataset.metric === statsState.metric);
            });
            if (lastReport) renderTimeline(lastReport);
        });
    }

    const searchInput = byId('statistics-search-input') as HTMLInputElement | null;
    if (searchInput && !searchInput.dataset.wired) {
        searchInput.dataset.wired = 'true';
        searchInput.addEventListener('input', () => {
            if (searchDebounce) clearTimeout(searchDebounce);
            searchDebounce = setTimeout(() => {
                statsState.search = searchInput.value;
                statsState.cursor = '';
                statsState.cursorStack = [];
                void fetchAndRenderReport();
            }, 260);
        });
    }
}

/**
 * Load accessible statistics scopes and render the selected analytics report.
 */
export async function loadStatisticsPage(forceRefreshScopes = false): Promise<void> {
    wireStatisticsEvents();
    applyInitialURLParams();

    if (!scopesCache || forceRefreshScopes) {
        try {
            const {response, data} = await fetchProto('/api/statistics/scopes', StatisticsScopesResponse);
            if (!response.ok) {
                if (exitProtectedRouteOnDenial(response)) return;
                throw new Error(`HTTP ${response.status}`);
            }
            scopesCache = data;
        } catch (error) {
            console.error('Failed to fetch statistics scopes', error);
            showAlert(t('statistics.loadFailed') || 'Failed to load statistics scopes', 'error');
            return;
        }
    }

    scopeOptions = buildScopeOptions(scopesCache || {});
    if (!scopeOptions.length) {
        requestProtectedRouteExit(403);
        return;
    }
    populateScopeSelect();
    await fetchAndRenderReport();
}

window.addEventListener('authChanged', () => {
    scopesCache = null;
    scopeOptions = [];
    lastReport = null;
});

window.addEventListener('languageChanged', () => {
    if (document.getElementById('tab-content-statistics')?.classList.contains('active') && scopesCache) {
        scopeOptions = buildScopeOptions(scopesCache);
        populateScopeSelect();
        if (lastReport) {
            renderKpiCards(lastReport);
            renderTimeline(lastReport);
            renderBreakdownCard('statistics-formats-breakdown', lastReport.formats, 'format');
            renderBreakdownCard('statistics-repos-breakdown', lastReport.repositories, 'repository');
            renderBreakdownTable(lastReport);
        }
    }
});
