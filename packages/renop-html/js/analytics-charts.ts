/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el, svg} from '@renop/ui/dom';
import {formatBytes} from './browser/utils.js';

export interface DualChartPoint {
    label: string;
    primary: number;
    secondary: number;
}

export interface DualChartOptions {
    primaryLabel: string;
    secondaryLabel: string;
    primaryColor?: string;
    secondaryColor?: string;
    formatValue: (value: number) => string;
    showSecondary?: boolean;
    emptyMessage?: string;
}

/**
 * Format bytes-per-second throughput with compact units.
 */
export function formatTransferRate(bps: number | string | undefined | null): string {
    const val = Math.max(0, Number(bps || 0));
    if (val === 0) return '0 B/s';
    return `${formatBytes(val)}/s`;
}

/**
 * Format large integer counts with localized digit grouping.
 */
export function formatCompactCount(value: number | string | undefined | null): string {
    const num = Math.max(0, Number(value || 0));
    return new Intl.NumberFormat(document.documentElement.lang || 'en-US').format(num);
}

/**
 * Build a delta trend pill comparing current vs previous period.
 */
export function formatPeriodDelta(current: number | string | undefined, previous: number | string | undefined): {
    text: string;
    tone: 'up' | 'down' | 'flat';
} {
    const cur = Math.max(0, Number(current || 0));
    const prev = Math.max(0, Number(previous || 0));
    if (prev === 0 && cur === 0) return {text: '0%', tone: 'flat'};
    if (prev === 0) return {text: '+100%', tone: 'up'};
    const pct = ((cur - prev) / prev) * 100;
    if (Math.abs(pct) < 0.1) return {text: '0%', tone: 'flat'};
    return {
        text: `${pct > 0 ? '+' : ''}${pct.toFixed(1)}%`,
        tone: pct > 0 ? 'up' : 'down',
    };
}

/**
 * Render an interactive responsive dual-series SVG line + area chart with hover inspection.
 */
export function renderDualSeriesSVGChart(
    container: HTMLElement,
    points: DualChartPoint[],
    options: DualChartOptions
): void {
    container.replaceChildren();
    if (!points.length) {
        container.appendChild(el('div', {class: 'analytics-chart-empty'}, options.emptyMessage || 'No data yet'));
        return;
    }

    const primaryColor = options.primaryColor || '#3b82f6';
    const secondaryColor = options.secondaryColor || '#10b981';
    const showSecondary = options.showSecondary !== false;
    const maxVal = Math.max(
        1,
        ...points.map(p => Math.max(p.primary, showSecondary ? p.secondary : 0))
    );
    const niceMax = Math.ceil(maxVal * 1.12);

    const width = Math.max(container.clientWidth || 720, 360);
    const height = 228;
    const padLeft = 10;
    const padRight = 10;
    const padTop = 14;
    const padBottom = 26;
    const plotW = width - padLeft - padRight;
    const plotH = height - padTop - padBottom;
    const n = points.length;

    const getX = (idx: number) => n > 1 ? padLeft + (idx / (n - 1)) * plotW : padLeft + plotW / 2;
    const getY = (val: number) => padTop + plotH - (Math.max(0, Math.min(val, niceMax)) / niceMax) * plotH;

    const lineD = (getter: (p: DualChartPoint) => number) =>
        points.map((p, i) => `${i === 0 ? 'M' : 'L'} ${getX(i).toFixed(1)} ${getY(getter(p)).toFixed(1)}`).join(' ');

    const areaD = (getter: (p: DualChartPoint) => number) => {
        const line = lineD(getter);
        const firstX = getX(0).toFixed(1);
        const lastX = getX(n - 1).toFixed(1);
        const baseY = (padTop + plotH).toFixed(1);
        return `${line} L ${lastX} ${baseY} L ${firstX} ${baseY} Z`;
    };

    const gradPrimaryId = `analytics-grad-p-${Math.random().toString(36).slice(2, 8)}`;
    const gradSecondaryId = `analytics-grad-s-${Math.random().toString(36).slice(2, 8)}`;

    const svgEl = svg('svg', {
        class: 'analytics-svg-chart',
        viewBox: `0 0 ${width} ${height}`,
        preserveAspectRatio: 'none',
    });

    svgEl.appendChild(svg('defs', {},
        svg('linearGradient', {id: gradPrimaryId, x1: '0', y1: '0', x2: '0', y2: '1'},
            svg('stop', {offset: '0%', 'stop-color': primaryColor, 'stop-opacity': '0.28'}),
            svg('stop', {offset: '100%', 'stop-color': primaryColor, 'stop-opacity': '0.01'})
        ),
        svg('linearGradient', {id: gradSecondaryId, x1: '0', y1: '0', x2: '0', y2: '1'},
            svg('stop', {offset: '0%', 'stop-color': secondaryColor, 'stop-opacity': '0.22'}),
            svg('stop', {offset: '100%', 'stop-color': secondaryColor, 'stop-opacity': '0.01'})
        )
    ));

    const yLabels = [1, 0.75, 0.5, 0.25, 0].map(ratio => {
        const y = padTop + plotH - ratio * plotH;
        svgEl.appendChild(svg('line', {
            x1: String(padLeft),
            y1: y.toFixed(1),
            x2: String(padLeft + plotW),
            y2: y.toFixed(1),
            class: 'analytics-grid-line',
        }));
        return options.formatValue(Math.round(niceMax * ratio));
    });

    if (showSecondary) {
        svgEl.appendChild(svg('path', {d: areaD(p => p.secondary), fill: `url(#${gradSecondaryId})`}));
        svgEl.appendChild(svg('path', {
            d: lineD(p => p.secondary),
            fill: 'none',
            stroke: secondaryColor,
            'stroke-width': '2.1',
            'stroke-linejoin': 'round',
            'stroke-linecap': 'round',
        }));
    }

    svgEl.appendChild(svg('path', {d: areaD(p => p.primary), fill: `url(#${gradPrimaryId})`}));
    svgEl.appendChild(svg('path', {
        d: lineD(p => p.primary),
        fill: 'none',
        stroke: primaryColor,
        'stroke-width': '2.35',
        'stroke-linejoin': 'round',
        'stroke-linecap': 'round',
    }));

    const hoverLine = svg('line', {
        x1: '0',
        y1: String(padTop),
        x2: '0',
        y2: String(padTop + plotH),
        class: 'analytics-hover-line',
        style: 'display: none;',
    });
    const hoverDotP = svg('circle', {r: '4.5', fill: primaryColor, class: 'analytics-hover-dot', style: 'display: none;'});
    const hoverDotS = svg('circle', {r: '4.5', fill: secondaryColor, class: 'analytics-hover-dot', style: 'display: none;'});
    svgEl.appendChild(hoverLine);
    svgEl.appendChild(hoverDotP);
    if (showSecondary) svgEl.appendChild(hoverDotS);

    const tooltip = el('div', {class: 'analytics-chart-tooltip', hidden: true});
    const yAxisCol = el('div', {class: 'analytics-chart-yaxis'},
        ...yLabels.map(txt => el('span', {}, txt))
    );

    const xTickIndices = n <= 6
        ? points.map((_, idx) => idx)
        : [0, Math.floor((n - 1) * 0.25), Math.floor((n - 1) * 0.5), Math.floor((n - 1) * 0.75), n - 1];
    const xAxis = el('div', {class: 'analytics-chart-xaxis'},
        ...xTickIndices.map(idx => el('span', {}, points[idx]?.label || ''))
    );

    const plotArea = el('div', {class: 'analytics-chart-plot'}, svgEl, tooltip, xAxis);
    plotArea.addEventListener('mousemove', event => {
        const rect = svgEl.getBoundingClientRect();
        if (!rect.width) return;
        const ratio = Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width));
        const idx = Math.max(0, Math.min(n - 1, Math.round(ratio * (n - 1))));
        const point = points[idx];
        const x = getX(idx);
        const yP = getY(point.primary);
        const yS = getY(point.secondary);

        hoverLine.setAttribute('x1', x.toFixed(1));
        hoverLine.setAttribute('x2', x.toFixed(1));
        hoverLine.style.display = '';
        hoverDotP.setAttribute('cx', x.toFixed(1));
        hoverDotP.setAttribute('cy', yP.toFixed(1));
        hoverDotP.style.display = '';
        if (showSecondary) {
            hoverDotS.setAttribute('cx', x.toFixed(1));
            hoverDotS.setAttribute('cy', yS.toFixed(1));
            hoverDotS.style.display = '';
        }

        tooltip.hidden = false;
        tooltip.replaceChildren(
            el('div', {class: 'analytics-tooltip-title'}, point.label),
            el('div', {class: 'analytics-tooltip-row'},
                el('span', {class: 'analytics-swatch', style: {background: primaryColor}}),
                el('span', {}, `${options.primaryLabel}: ${options.formatValue(point.primary)}`)
            ),
            showSecondary ? el('div', {class: 'analytics-tooltip-row'},
                el('span', {class: 'analytics-swatch', style: {background: secondaryColor}}),
                el('span', {}, `${options.secondaryLabel}: ${options.formatValue(point.secondary)}`)
            ) : ''
        );
        const leftPct = Math.min(82, Math.max(8, (x / width) * 100));
        tooltip.style.left = `${leftPct}%`;
    });

    plotArea.addEventListener('mouseleave', () => {
        hoverLine.style.display = 'none';
        hoverDotP.style.display = 'none';
        hoverDotS.style.display = 'none';
        tooltip.hidden = true;
    });

    const legend = el('div', {class: 'analytics-chart-legend'},
        el('div', {class: 'analytics-legend-item'},
            el('span', {class: 'analytics-swatch', style: {background: primaryColor}}),
            el('span', {}, options.primaryLabel)
        ),
        showSecondary ? el('div', {class: 'analytics-legend-item'},
            el('span', {class: 'analytics-swatch', style: {background: secondaryColor}}),
            el('span', {}, options.secondaryLabel)
        ) : ''
    );

    container.appendChild(
        el('div', {class: 'analytics-chart-shell'},
            legend,
            el('div', {class: 'analytics-chart-frame'}, yAxisCol, plotArea)
        )
    );
}
