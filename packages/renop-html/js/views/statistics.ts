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

/** Render the detailed download & bandwidth statistics workspace. */
export function renderStatistics(): HTMLElement {
    return el("section", {
            "class": "tab-content",
            "id": "tab-content-statistics",
            "style": "display: none;",
            "aria-labelledby": "statistics-title"
        },
        el("div", {"class": "dashboard-hero"},
            el("div", {"class": "dashboard-hero-text"},
                el("button", {
                        "class": "profile-route-back",
                        "id": "btn-statistics-back",
                        "type": "button"
                    },
                    el("renop-icon", {"aria-hidden": "true", "name": "chevronLeft"}),
                    el("span", {"data-i18n": "common.back"}, "Back")
                ),
                el("h2", {
                    "class": "dashboard-title",
                    "id": "statistics-title",
                    "data-i18n": "statistics.title"
                }, "Statistics"),
                el("p", {
                    "class": "dashboard-subtitle",
                    "data-i18n": "statistics.subtitle"
                }, "Explore package downloads, bandwidth volume, repositories, teams, and user analytics.")
            ),
            el("div", {"class": "dashboard-hero-actions"},
                el("button", {
                        "class": "pill-btn pill-btn--soft pill-btn--sm",
                        "id": "btn-statistics-refresh",
                        "type": "button"
                    },
                    el("renop-icon", {"aria-hidden": "true", "name": "refresh"}),
                    el("span", {"data-i18n": "common.refresh"}, "Refresh")
                )
            )
        ),
        el("div", {"class": "analytics-toolbar card-glass"},
            el("div", {"class": "analytics-toolbar-field analytics-toolbar-field--scope"},
                el("label", {"for": "statistics-scope-select", "data-i18n": "statistics.scopeLabel"}, "Scope"),
                el("div", {"id": "statistics-scope-select-host"})
            ),
            el("div", {"class": "analytics-toolbar-field"},
                el("span", {"class": "analytics-toolbar-label", "data-i18n": "statistics.rangeLabel"}, "Period"),
                el("div", {"class": "analytics-segmented", "id": "statistics-range-group", "role": "group"},
                    ...(['24h', '7d', '30d', '90d', 'all'] as const).map(range =>
                        el("button", {
                            "type": "button",
                            "class": `analytics-seg-btn${range === '7d' ? ' is-active' : ''}`,
                            "data-range": range,
                            "data-i18n": `statistics.range.${range}`
                        }, range.toUpperCase())
                    )
                )
            ),
            el("div", {"class": "analytics-toolbar-field analytics-toolbar-field--search"},
                el("label", {"for": "statistics-search-input", "data-i18n": "common.search"}, "Search"),
                el("input", {
                    "type": "search",
                    "class": "cfg-input",
                    "id": "statistics-search-input",
                    "data-i18n-placeholder": "statistics.searchPlaceholder",
                    "placeholder": "Filter packages, repos, or versions..."
                })
            )
        ),
        el("div", {"class": "analytics-kpi-grid", "id": "statistics-kpis"}),
        el("div", {"class": "analytics-panels-grid"},
            el("div", {"class": "analytics-panel analytics-panel--wide"},
                el("div", {"class": "analytics-panel-header"},
                    el("div", {},
                        el("h3", {"data-i18n": "statistics.timelineTitle"}, "Download & Bandwidth Trend"),
                        el("p", {"class": "analytics-panel-sub", "id": "statistics-timeline-subtitle"})
                    ),
                    el("div", {"class": "analytics-segmented", "id": "statistics-metric-toggle"},
                        el("button", {
                            "type": "button",
                            "class": "analytics-seg-btn is-active",
                            "data-metric": "downloads",
                            "data-i18n": "statistics.downloads"
                        }, "Downloads"),
                        el("button", {
                            "type": "button",
                            "class": "analytics-seg-btn",
                            "data-metric": "bytes",
                            "data-i18n": "statistics.bandwidth"
                        }, "Traffic Volume")
                    )
                ),
                el("div", {"class": "analytics-chart-container", "id": "statistics-timeline-chart"})
            ),
            el("div", {"class": "analytics-panel"},
                el("div", {"class": "analytics-panel-header"},
                    el("h3", {"data-i18n": "statistics.formatsBreakdown"}, "By Package Format")
                ),
                el("div", {"class": "analytics-breakdown-list", "id": "statistics-formats-breakdown"})
            ),
            el("div", {"class": "analytics-panel"},
                el("div", {"class": "analytics-panel-header"},
                    el("h3", {"data-i18n": "statistics.reposBreakdown"}, "Top Repositories")
                ),
                el("div", {"class": "analytics-breakdown-list", "id": "statistics-repos-breakdown"})
            )
        ),
        el("div", {"class": "analytics-panel"},
            el("div", {"class": "analytics-panel-header analytics-panel-header--wrap"},
                el("h3", {"data-i18n": "statistics.breakdownTitle"}, "Detailed Breakdown"),
                el("div", {"class": "analytics-segmented", "id": "statistics-group-tabs", "role": "tablist"},
                    el("button", {
                        "type": "button",
                        "class": "analytics-seg-btn is-active",
                        "data-group": "package",
                        "data-i18n": "statistics.group.package"
                    }, "Packages"),
                    el("button", {
                        "type": "button",
                        "class": "analytics-seg-btn",
                        "data-group": "format",
                        "data-i18n": "statistics.group.format"
                    }, "Formats"),
                    el("button", {
                        "type": "button",
                        "class": "analytics-seg-btn",
                        "data-group": "repository",
                        "data-i18n": "statistics.group.repository"
                    }, "Repositories"),
                    el("button", {
                        "type": "button",
                        "class": "analytics-seg-btn",
                        "data-group": "user",
                        "id": "statistics-group-user-btn",
                        "data-i18n": "statistics.group.user"
                    }, "Users")
                )
            ),
            el("div", {"class": "analytics-filter-chips", "id": "statistics-active-filters", "hidden": true}),
            el("div", {"class": "analytics-table-container", "id": "statistics-table-container"}),
            el("div", {"class": "analytics-pagination", "id": "statistics-pagination"})
        )
    ) as HTMLElement;
}
