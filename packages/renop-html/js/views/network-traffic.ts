/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';

/** Render the server inbound/outbound network traffic analytics subpage. */
export function renderNetworkTraffic(): HTMLElement {
    return el("section", {
            "class": "tab-content",
            "id": "tab-content-network-traffic",
            "style": "display: none;",
            "aria-labelledby": "network-traffic-title"
        },
        el("div", {"class": "dashboard-hero"},
            el("div", {"class": "dashboard-hero-text"},
                el("button", {
                        "class": "profile-route-back",
                        "id": "btn-network-traffic-back",
                        "type": "button"
                    },
                    el("renop-icon", {"aria-hidden": "true", "name": "chevronLeft"}),
                    el("span", {"data-i18n": "dashboard.backToDashboard"}, "Back to Dashboard")
                ),
                el("h2", {
                    "class": "dashboard-title",
                    "id": "network-traffic-title",
                    "data-i18n": "networkTraffic.title"
                }, "Server Network Traffic"),
                el("p", {
                    "class": "dashboard-subtitle",
                    "data-i18n": "networkTraffic.subtitle"
                }, "Monitor total and period inbound/outbound traffic, real-time throughput rates, active connections, and interface counters.")
            ),
            el("div", {"class": "dashboard-hero-actions"},
                el("span", {"class": "analytics-page-summary", "id": "network-traffic-updated"}),
                el("button", {
                        "class": "pill-btn pill-btn--soft pill-btn--sm",
                        "id": "btn-network-traffic-refresh",
                        "type": "button"
                    },
                    el("renop-icon", {"aria-hidden": "true", "name": "refresh"}),
                    el("span", {"data-i18n": "common.refresh"}, "Refresh")
                )
            )
        ),
        el("div", {"class": "analytics-toolbar card-glass"},
            el("div", {"class": "analytics-toolbar-field"},
                el("span", {"class": "analytics-toolbar-label", "data-i18n": "statistics.rangeLabel"}, "Period"),
                el("div", {"class": "analytics-segmented", "id": "network-traffic-period-group", "role": "group"},
                    ...(['24h', '7d', '30d', '90d', 'all'] as const).map(period =>
                        el("button", {
                            "type": "button",
                            "class": `analytics-seg-btn${period === '24h' ? ' is-active' : ''}`,
                            "data-period": period,
                            "data-i18n": `statistics.range.${period}`
                        }, period.toUpperCase())
                    )
                )
            )
        ),
        el("div", {"class": "analytics-kpi-grid", "id": "network-traffic-kpis"}),
        el("div", {"class": "analytics-panels-grid"},
            el("div", {"class": "analytics-panel analytics-panel--wide"},
                el("div", {"class": "analytics-panel-header"},
                    el("div", {},
                        el("h3", {"data-i18n": "networkTraffic.realtimeChartTitle"}, "Live Inbound & Outbound Throughput"),
                        el("p", {"class": "analytics-panel-sub", "data-i18n": "networkTraffic.realtimeChartSubtitle"}, "Recent per-second server bandwidth samples")
                    )
                ),
                el("div", {"class": "analytics-chart-container", "id": "network-traffic-rate-chart"})
            ),
            el("div", {"class": "analytics-panel analytics-panel--wide"},
                el("div", {"class": "analytics-panel-header"},
                    el("div", {},
                        el("h3", {"data-i18n": "networkTraffic.dailyChartTitle"}, "Daily Network Volume"),
                        el("p", {"class": "analytics-panel-sub", "id": "network-traffic-daily-subtitle"})
                    )
                ),
                el("div", {"class": "analytics-chart-container", "id": "network-traffic-daily-chart"})
            ),
            el("div", {"class": "analytics-panel"},
                el("div", {"class": "analytics-panel-header"},
                    el("h3", {"data-i18n": "networkTraffic.socketStatesTitle"}, "TCP Socket States")
                ),
                el("div", {"class": "network-socket-grid", "id": "network-traffic-sockets"})
            ),
            el("div", {"class": "analytics-panel"},
                el("div", {"class": "analytics-panel-header"},
                    el("h3", {"data-i18n": "networkTraffic.interfacesTitle"}, "Network Interfaces")
                ),
                el("div", {"class": "analytics-table-container", "id": "network-traffic-interfaces"})
            )
        )
    );
}
