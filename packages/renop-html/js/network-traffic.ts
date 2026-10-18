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
import {
    NetworkTrafficDetailsResponse,
    type NetworkTrafficDetailsResponseData,
} from '@renop/proto';
import {fetchProto} from './api.js';
import {formatBytes} from './browser/utils.js';
import {t} from './i18n.js';
import {navigateBack} from './back-navigation.js';
import {exitProtectedRouteOnDenial} from './protected-route.js';
import {responseErrorMessage} from './response-errors.js';
import {formatTimestamp} from './time.js';
import {showAlert} from './alert.js';
import {formatCompactCount, formatTransferRate, renderDualSeriesSVGChart} from './analytics-charts.js';

import {navigateToDashboard} from './subpage-routes.js';
export {navigateToNetworkTraffic} from './subpage-routes.js';

let selectedPeriod = '24h';
let networkRefreshTimer: ReturnType<typeof setInterval> | null = null;
let networkLoadSeq = 0;
let networkBound = false;

/** Stop the background network telemetry polling timer when leaving the tab. */
export function stopNetworkTrafficRefresh(): void {
    if (networkRefreshTimer !== null) {
        clearInterval(networkRefreshTimer);
        networkRefreshTimer = null;
    }
}

function formatAxisTime(ts: number | string | undefined): string {
    return formatTimestamp(ts || 0, {
        timeOnly: true,
        locale: document.documentElement.lang || undefined,
        options: {
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
        },
    });
}

function formatAxisDay(dayTs: number | string | undefined): string {
    return formatTimestamp(dayTs || 0, {
        dateOnly: true,
        locale: document.documentElement.lang || undefined,
        options: {
            month: 'short',
            day: 'numeric',
        },
    });
}

function renderKPIs(data: NetworkTrafficDetailsResponseData): void {
    const host = byId('network-traffic-kpis');
    if (!host) return;

    const totalIn = Number(data.total_inbound_bytes || 0);
    const totalOut = Number(data.total_outbound_bytes || 0);
    const periodIn = Number(data.period_inbound_bytes || 0);
    const periodOut = Number(data.period_outbound_bytes || 0);
    const curInRate = Number(data.current_inbound_rate_bps || 0);
    const curOutRate = Number(data.current_outbound_rate_bps || 0);
    const peakInRate = Number(data.peak_inbound_rate_bps || 0);
    const peakOutRate = Number(data.peak_outbound_rate_bps || 0);

    const kpis = [
        {
            label: t('networkTraffic.kpiTotalTraffic') || 'Total Inbound / Outbound',
            value: `${formatBytes(totalIn)} / ${formatBytes(totalOut)}`,
            meta: t('networkTraffic.kpiSessionTraffic', {
                inbound: formatBytes(Number(data.session_inbound_bytes || 0)),
                outbound: formatBytes(Number(data.session_outbound_bytes || 0)),
            }) || `Uptime: ${formatBytes(Number(data.session_inbound_bytes || 0))} / ${formatBytes(Number(data.session_outbound_bytes || 0))}`,
        },
        {
            label: t('networkTraffic.kpiPeriodTraffic') || 'Period Inbound / Outbound',
            value: `${formatBytes(periodIn)} / ${formatBytes(periodOut)}`,
            meta: t('networkTraffic.kpiCombinedVolume', {
                total: formatBytes(periodIn + periodOut),
            }) || `Combined: ${formatBytes(periodIn + periodOut)}`,
        },
        {
            label: t('networkTraffic.kpiCurrentRate') || 'Current In / Out Rate',
            value: `${formatTransferRate(curInRate)} / ${formatTransferRate(curOutRate)}`,
            meta: t('networkTraffic.kpiPeakRate', {
                inbound: formatTransferRate(peakInRate),
                outbound: formatTransferRate(peakOutRate),
            }) || `Peak: ${formatTransferRate(peakInRate)} / ${formatTransferRate(peakOutRate)}`,
        },
        {
            label: t('networkTraffic.kpiConnections') || 'Active Connections',
            value: formatCompactCount(data.active_connections),
            meta: t('networkTraffic.kpiConnectionsMeta', {
                peak: formatCompactCount(data.peak_active_connections),
                requests: formatCompactCount(data.active_requests),
                total: formatCompactCount(data.total_connections),
            }) || `Peak ${formatCompactCount(data.peak_active_connections)} · Active req ${formatCompactCount(data.active_requests)} · Total ${formatCompactCount(data.total_connections)}`,
        },
    ];

    host.replaceChildren(...kpis.map(item =>
        el('div', {class: 'analytics-kpi-card'},
            el('div', {class: 'analytics-kpi-head'},
                el('span', {class: 'analytics-kpi-label'}, item.label)
            ),
            el('div', {class: 'analytics-kpi-value'}, item.value),
            el('div', {class: 'analytics-kpi-meta'}, item.meta)
        )
    ));
}

function renderCharts(data: NetworkTrafficDetailsResponseData): void {
    const rateHost = byId('network-traffic-rate-chart');
    if (rateHost) {
        const samples = data.samples || [];
        renderDualSeriesSVGChart(
            rateHost,
            samples.map(sample => ({
                label: formatAxisTime(sample.timestamp),
                primary: Number(sample.inbound_rate_bps || 0),
                secondary: Number(sample.outbound_rate_bps || 0),
            })),
            {
                primaryLabel: t('networkTraffic.inbound') || 'Inbound',
                secondaryLabel: t('networkTraffic.outbound') || 'Outbound',
                primaryColor: '#0ea5e9',
                secondaryColor: '#10b981',
                formatValue: formatTransferRate,
                emptyMessage: t('networkTraffic.emptySamples') || 'Waiting for live traffic samples',
            }
        );
    }

    const dailySubtitle = byId('network-traffic-daily-subtitle');
    if (dailySubtitle) {
        dailySubtitle.textContent = t(`statistics.range.${selectedPeriod}`) || selectedPeriod.toUpperCase();
    }

    const dailyHost = byId('network-traffic-daily-chart');
    if (dailyHost) {
        const daily = data.daily || [];
        renderDualSeriesSVGChart(
            dailyHost,
            daily.map(row => ({
                label: formatAxisDay(row.day_ts),
                primary: Number(row.inbound_bytes || 0),
                secondary: Number(row.outbound_bytes || 0),
            })),
            {
                primaryLabel: t('networkTraffic.inbound') || 'Inbound',
                secondaryLabel: t('networkTraffic.outbound') || 'Outbound',
                primaryColor: '#6366f1',
                secondaryColor: '#f59e0b',
                formatValue: v => formatBytes(v),
                emptyMessage: t('networkTraffic.emptyDaily') || 'No historical daily network traffic recorded for this period',
            }
        );
    }
}

function renderSocketsAndInterfaces(data: NetworkTrafficDetailsResponseData): void {
    const socketsHost = byId('network-traffic-sockets');
    if (socketsHost) {
        const states = data.socket_states || [];
        if (!states.length) {
            socketsHost.replaceChildren(el('div', {class: 'analytics-empty-hint'}, t('networkTraffic.emptySockets') || 'Socket state inspection unavailable on this host.'));
        } else {
            socketsHost.replaceChildren(...states.map(entry =>
                el('div', {class: 'network-socket-chip'},
                    el('span', {}, entry.status || '-'),
                    el('strong', {}, formatCompactCount(entry.count))
                )
            ));
        }
    }

    const ifHost = byId('network-traffic-interfaces');
    if (ifHost) {
        const ifaces = data.interfaces || [];
        if (!ifaces.length) {
            ifHost.replaceChildren(el('div', {class: 'analytics-empty-hint'}, t('networkTraffic.emptyInterfaces') || 'No network interface counters reported.'));
        } else {
            const table = el('table', {class: 'analytics-table'},
                el('thead', {},
                    el('tr', {},
                        el('th', {}, t('networkTraffic.ifaceName') || 'Interface'),
                        el('th', {class: 'is-num'}, t('networkTraffic.rxBytes') || 'RX Volume'),
                        el('th', {class: 'is-num'}, t('networkTraffic.txBytes') || 'TX Volume'),
                        el('th', {class: 'is-num'}, t('networkTraffic.rxPackets') || 'RX Packets'),
                        el('th', {class: 'is-num'}, t('networkTraffic.txPackets') || 'TX Packets')
                    )
                ),
                el('tbody', {},
                    ...ifaces.map(iface =>
                        el('tr', {},
                            el('td', {}, el('strong', {}, iface.name || '-')),
                            el('td', {class: 'is-num'}, formatBytes(Number(iface.bytes_recv || 0))),
                            el('td', {class: 'is-num'}, formatBytes(Number(iface.bytes_sent || 0))),
                            el('td', {class: 'is-num'}, formatCompactCount(iface.packets_recv)),
                            el('td', {class: 'is-num'}, formatCompactCount(iface.packets_sent))
                        )
                    )
                )
            );
            ifHost.replaceChildren(table);
        }
    }
}

function bindNetworkTrafficEvents(): void {
    if (networkBound) return;
    networkBound = true;

    const backBtn = byId('btn-network-traffic-back');
    if (backBtn) {
        backBtn.onclick = () => {
            if (Number((window.history.state as Record<string, unknown> | null)?.renopHistoryDepth || 0) > 0) {
                navigateBack();
            } else {
                navigateToDashboard();
            }
        };
    }

    const refreshBtn = byId('btn-network-traffic-refresh');
    if (refreshBtn) {
        refreshBtn.onclick = () => void fetchAndRenderNetworkTraffic(true);
    }

    const periodGroup = byId('network-traffic-period-group');
    if (periodGroup) {
        periodGroup.onclick = (event) => {
            const btn = (event.target as HTMLElement | null)?.closest<HTMLButtonElement>('[data-period]');
            const period = btn?.dataset.period || '';
            if (!period || period === selectedPeriod) return;
            selectedPeriod = period;
            periodGroup.querySelectorAll<HTMLElement>('[data-period]').forEach(elBtn => {
                elBtn.classList.toggle('is-active', elBtn.dataset.period === period);
            });
            void fetchAndRenderNetworkTraffic(false);
        };
    }
}

async function fetchAndRenderNetworkTraffic(manual: boolean): Promise<void> {
    const seq = ++networkLoadSeq;
    const kpiHost = byId('network-traffic-kpis');
    if (!kpiHost?.childElementCount && kpiHost) {
        kpiHost.replaceChildren(createLoadingState(t('common.loading') || 'Loading...'));
    }

    try {
        const params = new URLSearchParams({period: selectedPeriod});
        const {response, data} = await fetchProto(`/api/status/network?${params.toString()}`, NetworkTrafficDetailsResponse);
        if (seq !== networkLoadSeq) return;
        if (exitProtectedRouteOnDenial(response)) return;
        if (!response.ok || !data) {
            const msg = await responseErrorMessage(response, 'networkTraffic.loadFailed');
            if (manual) showAlert(msg, 'error');
            if (kpiHost) kpiHost.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, msg));
            return;
        }

        renderKPIs(data);
        renderCharts(data);
        renderSocketsAndInterfaces(data);

        const updatedEl = byId('network-traffic-updated');
        if (updatedEl) {
            updatedEl.textContent = data.updated_at
                ? `${t('networkTraffic.updatedAt') || 'Updated'}: ${formatTimestamp(Number(data.updated_at))}`
                : '';
        }
    } catch {
        if (seq !== networkLoadSeq) return;
        const msg = t('networkTraffic.loadFailed') || 'Failed to load server network traffic statistics.';
        if (manual) showAlert(msg, 'error');
        if (kpiHost) kpiHost.replaceChildren(el('div', {class: 'analytics-empty-box is-error'}, msg));
    }
}

/** Load and maintain live polling for the Server Network Traffic subpage. */
export async function loadNetworkTrafficPage(): Promise<void> {
    bindNetworkTrafficEvents();
    stopNetworkTrafficRefresh();
    await fetchAndRenderNetworkTraffic(false);
    networkRefreshTimer = setInterval(() => {
        const section = byId('tab-content-network-traffic');
        if (section && section.style.display !== 'none') {
            void fetchAndRenderNetworkTraffic(false);
        }
    }, 10000);
}
