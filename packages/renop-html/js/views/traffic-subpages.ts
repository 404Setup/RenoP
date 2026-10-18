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

type TrafficSubnavTarget = 'traffic-cards' | 'traffic-card-create' | 'traffic-card-status' | 'traffic-logs';

interface TrafficSubnavItem {
    id: TrafficSubnavTarget;
    i18n: string;
    fallback: string;
    icon: string;
}

const SUBNAV_ITEMS: readonly TrafficSubnavItem[] = [
    {id: 'traffic-cards', i18n: 'trafficCards.managementNav', fallback: 'Cards Overview', icon: 'creditCard'},
    {id: 'traffic-card-create', i18n: 'trafficCards.create', fallback: 'Create Reset Card', icon: 'plus'},
    {id: 'traffic-card-status', i18n: 'trafficCards.viewStatus', fallback: 'Reset Card Status', icon: 'key'},
    {id: 'traffic-logs', i18n: 'trafficLogs.title', fallback: 'Traffic Logs', icon: 'activity'},
];

function renderTrafficSubnav(active: TrafficSubnavTarget): HTMLElement {
    return el('div', {class: 'traffic-cards-subnav', role: 'navigation'},
        ...SUBNAV_ITEMS.map(item =>
            el('button', {
                    type: 'button',
                    class: `pill-btn pill-btn--sm ${item.id === active ? 'pill-btn--primary' : 'pill-btn--soft'}`,
                    'data-traffic-nav': item.id
                },
                el('renop-icon', {'aria-hidden': 'true', name: item.icon}),
                el('span', {'data-i18n': item.i18n}, item.fallback)
            )
        )
    );
}

/** Render the redesigned Reset Card Management overview subpage. */
export function renderTrafficCards(): HTMLElement {
    return el('section', {
            class: 'tab-content',
            id: 'tab-content-traffic-cards',
            style: 'display: none;',
            'aria-labelledby': 'traffic-cards-title'
        },
        el('div', {class: 'dashboard-hero'},
            el('div', {class: 'dashboard-hero-text'},
                el('button', {class: 'profile-route-back', id: 'btn-traffic-cards-back', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'chevronLeft'}),
                    el('span', {'data-i18n': 'dashboard.backToDashboard'}, 'Back to Dashboard')
                ),
                el('h2', {
                    class: 'dashboard-title',
                    id: 'traffic-cards-title',
                    'data-i18n': 'trafficCards.managementTitle'
                }, 'Reset Card Management'),
                el('p', {
                    class: 'dashboard-subtitle',
                    'data-i18n': 'trafficCards.managementSubtitle'
                }, 'Create, inspect, assign, regenerate keys for, or revoke traffic & publication reset cards.')
            ),
            el('div', {class: 'dashboard-hero-actions'},
                el('button', {class: 'pill-btn pill-btn--soft pill-btn--sm', id: 'btn-traffic-cards-refresh', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'refresh'}),
                    el('span', {'data-i18n': 'common.refresh'}, 'Refresh')
                )
            )
        ),
        renderTrafficSubnav('traffic-cards'),
        el('div', {class: 'analytics-kpi-grid', id: 'traffic-cards-kpis'}),
        el('div', {class: 'analytics-toolbar card-glass'},
            el('div', {class: 'analytics-toolbar-field'},
                el('span', {class: 'analytics-toolbar-label', 'data-i18n': 'trafficCards.statusFilterLabel'}, 'Status'),
                el('div', {class: 'analytics-segmented', id: 'traffic-cards-status-filter', role: 'group'},
                    el('button', {type: 'button', class: 'analytics-seg-btn is-active', 'data-status': 'all', 'data-i18n': 'trafficCards.allCards'}, 'All'),
                    el('button', {type: 'button', class: 'analytics-seg-btn', 'data-status': 'active', 'data-i18n': 'trafficCards.statusActive'}, 'Active'),
                    el('button', {type: 'button', class: 'analytics-seg-btn', 'data-status': 'unclaimed', 'data-i18n': 'trafficCards.statusUnclaimed'}, 'Unclaimed'),
                    el('button', {type: 'button', class: 'analytics-seg-btn', 'data-status': 'used', 'data-i18n': 'trafficCards.statusUsed'}, 'Used'),
                    el('button', {type: 'button', class: 'analytics-seg-btn', 'data-status': 'expired', 'data-i18n': 'trafficCards.statusExpired'}, 'Expired')
                )
            ),
            el('div', {class: 'analytics-toolbar-field'},
                el('label', {for: 'traffic-cards-kind-filter', 'data-i18n': 'trafficCards.kind'}, 'Reset type'),
                el('div', {id: 'traffic-cards-kind-filter-host'})
            ),
            el('div', {class: 'analytics-toolbar-field analytics-toolbar-field--search'},
                el('label', {for: 'traffic-cards-search', 'data-i18n': 'common.search'}, 'Search'),
                el('input', {
                    type: 'search',
                    class: 'cfg-input',
                    id: 'traffic-cards-search',
                    'data-i18n-placeholder': 'trafficCards.searchPlaceholder',
                    placeholder: 'Search card ID, account, or type...'
                })
            )
        ),
        el('div', {class: 'traffic-card-grid', id: 'traffic-cards-grid'})
    );
}

/** Render the independent Create Reset Card subpage. */
export function renderTrafficCardCreate(): HTMLElement {
    return el('section', {
            class: 'tab-content',
            id: 'tab-content-traffic-card-create',
            style: 'display: none;',
            'aria-labelledby': 'traffic-card-create-title'
        },
        el('div', {class: 'dashboard-hero'},
            el('div', {class: 'dashboard-hero-text'},
                el('button', {class: 'profile-route-back', id: 'btn-traffic-create-back', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'chevronLeft'}),
                    el('span', {'data-i18n': 'dashboard.backToDashboard'}, 'Back to Dashboard')
                ),
                el('h2', {
                    class: 'dashboard-title',
                    id: 'traffic-card-create-title',
                    'data-i18n': 'trafficCards.create'
                }, 'Create Reset Card'),
                el('p', {
                    class: 'dashboard-subtitle',
                    'data-i18n': 'trafficCards.createSubtitle'
                }, 'Issue CDKEY vouchers or directly deliver traffic and publication quota reset cards to users.')
            )
        ),
        renderTrafficSubnav('traffic-card-create'),
        el('div', {class: 'traffic-subpage-grid'},
            el('div', {class: 'analytics-panel'},
                el('div', {class: 'analytics-panel-header'},
                    el('h3', {'data-i18n': 'trafficCards.createConfigTitle'}, 'Card Configuration')
                ),
                el('div', {class: 'cfg-fields', id: 'traffic-create-form-container'})
            ),
            el('div', {class: 'analytics-panel'},
                el('div', {class: 'analytics-panel-header'},
                    el('h3', {'data-i18n': 'trafficCards.createResultTitle'}, 'Issuance Result')
                ),
                el('div', {id: 'traffic-create-result-panel'})
            )
        )
    );
}

/** Render the independent Reset Card Status & Operations subpage. */
export function renderTrafficCardStatus(): HTMLElement {
    return el('section', {
            class: 'tab-content',
            id: 'tab-content-traffic-card-status',
            style: 'display: none;',
            'aria-labelledby': 'traffic-card-status-title'
        },
        el('div', {class: 'dashboard-hero'},
            el('div', {class: 'dashboard-hero-text'},
                el('button', {class: 'profile-route-back', id: 'btn-traffic-status-back', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'chevronLeft'}),
                    el('span', {'data-i18n': 'dashboard.backToDashboard'}, 'Back to Dashboard')
                ),
                el('h2', {
                    class: 'dashboard-title',
                    id: 'traffic-card-status-title',
                    'data-i18n': 'trafficCards.viewStatus'
                }, 'Reset Card Status'),
                el('p', {
                    class: 'dashboard-subtitle',
                    'data-i18n': 'trafficCards.statusSubtitle'
                }, 'Inspect a reset card, revoke unused cards, regenerate redemption keys, or assign a card to a specific account.')
            ),
            el('div', {class: 'dashboard-hero-actions'},
                el('button', {class: 'pill-btn pill-btn--soft pill-btn--sm', id: 'btn-traffic-status-refresh', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'refresh'}),
                    el('span', {'data-i18n': 'common.refresh'}, 'Refresh')
                )
            )
        ),
        renderTrafficSubnav('traffic-card-status'),
        el('div', {class: 'analytics-toolbar card-glass'},
            el('div', {class: 'analytics-toolbar-field analytics-toolbar-field--scope'},
                el('label', {for: 'traffic-status-card-select', 'data-i18n': 'trafficCards.selectCard'}, 'Select Reset Card'),
                el('div', {id: 'traffic-status-card-select-host'})
            ),
            el('div', {class: 'analytics-toolbar-field analytics-toolbar-field--search'},
                el('label', {for: 'traffic-status-card-id-input', 'data-i18n': 'trafficCards.cardIdLabel'}, 'Card ID'),
                el('input', {
                    type: 'text',
                    class: 'cfg-input',
                    id: 'traffic-status-card-id-input',
                    'data-i18n-placeholder': 'trafficCards.cardIdPlaceholder',
                    placeholder: 'Enter card ID to inspect...'
                })
            ),
            el('div', {class: 'analytics-toolbar-field'},
                el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--primary pill-btn--sm',
                    id: 'btn-traffic-status-lookup',
                    'data-i18n': 'trafficCards.inspectBtn'
                }, 'Inspect')
            )
        ),
        el('div', {class: 'traffic-subpage-grid'},
            el('div', {class: 'analytics-panel'},
                el('div', {class: 'analytics-panel-header'},
                    el('h3', {'data-i18n': 'trafficCards.detailTitle'}, 'Card Details')
                ),
                el('div', {id: 'traffic-status-detail-panel'}),
                el('div', {id: 'traffic-status-list-panel', style: 'margin-top: 1.25rem;'})
            ),
            el('div', {class: 'analytics-panel'},
                el('div', {class: 'analytics-panel-header'},
                    el('h3', {'data-i18n': 'trafficCards.operationsTitle'}, 'Card Operations')
                ),
                el('div', {id: 'traffic-status-ops-panel'})
            )
        )
    );
}

/** Render the independent Traffic Deduction Logs subpage. */
export function renderTrafficLogs(): HTMLElement {
    return el('section', {
            class: 'tab-content',
            id: 'tab-content-traffic-logs',
            style: 'display: none;',
            'aria-labelledby': 'traffic-logs-title'
        },
        el('div', {class: 'dashboard-hero'},
            el('div', {class: 'dashboard-hero-text'},
                el('button', {class: 'profile-route-back', id: 'btn-traffic-logs-back', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'chevronLeft'}),
                    el('span', {'data-i18n': 'dashboard.backToDashboard'}, 'Back to Dashboard')
                ),
                el('h2', {
                    class: 'dashboard-title',
                    id: 'traffic-logs-title',
                    'data-i18n': 'trafficLogs.title'
                }, 'Traffic Deduction Logs'),
                el('p', {
                    class: 'dashboard-subtitle',
                    'data-i18n': 'trafficLogs.retention'
                }, 'Traffic deduction logs are retained for 14 days.')
            ),
            el('div', {class: 'dashboard-hero-actions'},
                el('button', {class: 'pill-btn pill-btn--soft pill-btn--sm', id: 'btn-traffic-logs-refresh', type: 'button'},
                    el('renop-icon', {'aria-hidden': 'true', name: 'refresh'}),
                    el('span', {'data-i18n': 'common.refresh'}, 'Refresh')
                )
            )
        ),
        renderTrafficSubnav('traffic-logs'),
        el('div', {class: 'analytics-toolbar card-glass'},
            el('div', {class: 'analytics-toolbar-field analytics-toolbar-field--search'},
                el('label', {for: 'traffic-logs-search', 'data-i18n': 'common.search'}, 'Search'),
                el('input', {
                    type: 'search',
                    class: 'cfg-input',
                    id: 'traffic-logs-search',
                    'data-i18n-placeholder': 'trafficLogs.searchPlaceholder',
                    placeholder: 'Filter loaded logs by user, IP, repository, or file...'
                })
            )
        ),
        el('div', {class: 'analytics-panel'},
            el('div', {class: 'analytics-table-container', id: 'traffic-logs-table-wrap'}),
            el('div', {class: 'analytics-pagination', id: 'traffic-logs-pagination'},
                el('span', {class: 'analytics-page-summary', id: 'traffic-logs-count'}),
                el('div', {class: 'analytics-page-actions'},
                    el('button', {
                        type: 'button',
                        class: 'pill-btn pill-btn--soft pill-btn--sm',
                        id: 'btn-traffic-logs-more',
                        'data-i18n': 'trafficLogs.more'
                    }, 'Load more')
                )
            )
        )
    );
}
