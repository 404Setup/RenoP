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
import {fetchProto} from './api.js';
import {type IPQueryResponseData, LoginSecurityStatus, type LoginSecurityStatusData} from '@renop/proto';
import {createIcon} from '@renop/ui';
import {createSkeleton} from '@renop/ui/skeleton';
import {RenopDialog} from './components/dialog.js';
import {formatTimestamp} from './time.js';
import {t} from './i18n.js';

function formatLocationSummary(loc: IPQueryResponseData): string {
    return [loc.country_code, loc.region, loc.city, loc.district]
        .filter(value => value !== undefined && value !== '')
        .join(' · ');
}

function buildLocationCard(
    loc: IPQueryResponseData,
    {
        badgeText,
        badgeClass,
        extraMeta,
        footerText
    }: {
        badgeText?: string;
        badgeClass?: string;
        extraMeta?: string[];
        footerText?: string;
    } = {}
): HTMLElement {
    const place = formatLocationSummary(loc);
    const networkParts = [loc.isp, loc.asn ? `AS${loc.asn}` : ''].filter(Boolean).join(' · ');
    const coordinates = loc.coordinates && loc.latitude !== undefined && loc.longitude !== undefined
        ? `${loc.latitude}, ${loc.longitude}`
        : '';

    const tags = [
        ...(extraMeta || []),
        loc.proxy ? 'Proxy' : '',
        loc.hosting ? 'Hosting' : '',
        loc.abuse ? 'Abuse' : ''
    ].filter(Boolean);

    return el('article', {class: 'profile-login-security-card'},
        el('div', {class: 'profile-login-security-card-head'},
            el('div', {class: 'profile-login-security-ip-wrap'},
                createIcon('network'),
                el('code', {class: 'profile-login-security-ip'}, loc.ip || t('common.unknown'))
            ),
            badgeText ? el('span', {class: `profile-login-security-badge ${badgeClass || ''}`}, badgeText) : null
        ),
        place ? el('p', {class: 'profile-login-security-place'}, place) : null,
        networkParts ? el('p', {class: 'profile-login-security-network'}, networkParts) : null,
        coordinates ? el('p', {class: 'profile-login-security-coords'}, coordinates) : null,
        (tags.length > 0 || footerText) ? el('div', {class: 'profile-login-security-card-foot'},
            tags.length > 0
                ? el('div', {class: 'profile-login-security-tags'},
                    ...tags.map(tag => el('span', {class: 'profile-login-security-tag'}, tag)))
                : null,
            footerText ? el('span', {class: 'profile-login-security-time'}, footerText) : null
        ) : null
    );
}

export function openLoginSecurity(account = ''): void {
    if (document.getElementById('profile-login-security-dialog')) return;
    const controller = new AbortController();
    const body = el('div', {class: 'profile-login-security-dialog'},
        createSkeleton('list', 3)
    );
    void RenopDialog.show({
        id: 'profile-login-security-dialog',
        icon: 'shield',
        title: t('profile.loginSecurityTitle'),
        subtitle: account || undefined,
        maxWidth: '680px',
        glass: false,
        body,
        footer: [{
            text: t('common.close'),
            className: 'action-btn',
            onClick: (_event: Event, dialog: { close: (result?: string | boolean | null) => void }) => dialog.close()
        }]
    }).finally(() => controller.abort());

    const query = account ? `?account=${encodeURIComponent(account)}` : '';
    void fetchProto(`/api/auth/profile/login-security${query}`, LoginSecurityStatus, {signal: controller.signal}).then(({
                                                                                                                            response,
                                                                                                                            data
                                                                                                                        }) => {
        if (controller.signal.aborted) return;
        const status = data as LoginSecurityStatusData | null;
        if (!response.ok || !status) throw new Error('Security information unavailable');

        const addresses = status.addresses || [];
        const inferred = status.inferred_real_locations || [];

        const kpiGrid = el('div', {class: 'profile-login-security-kpis'},
            el('div', {class: 'profile-login-security-kpi'},
                el('span', {class: 'profile-login-security-kpi-label'}, t('profile.loginSecurityApproved')),
                el('strong', {class: 'profile-login-security-kpi-value'}, String(status.approved_devices || 0))
            ),
            el('div', {class: 'profile-login-security-kpi'},
                el('span', {class: 'profile-login-security-kpi-label'}, t('profile.loginSecurityPending')),
                el('strong', {
                    class: `profile-login-security-kpi-value${(status.pending_challenges || 0) > 0 ? ' is-warning' : ''}`
                }, String(status.pending_challenges || 0))
            ),
            el('div', {class: 'profile-login-security-kpi'},
                el('span', {class: 'profile-login-security-kpi-label'}, t('profile.loginSecurityAddresses')),
                el('strong', {class: 'profile-login-security-kpi-value'}, String(addresses.length))
            )
        );

        const hintBox = el('div', {class: 'profile-ip-policy-hint-box'},
            createIcon('info'),
            el('p', {}, t('profile.loginSecurityHint'))
        );

        const nodes: HTMLElement[] = [kpiGrid, hintBox];

        if (status.proxy_observed) {
            nodes.push(el('div', {class: 'profile-ip-policy-warning', role: 'status'},
                createIcon('warning'),
                el('span', {}, t('profile.loginSecurityProxy'))
            ));
        }

        if (inferred.length > 0) {
            nodes.push(el('div', {class: 'profile-login-security-section'},
                el('h4', {class: 'profile-login-security-section-title'}, t('profile.loginSecurityInferredTitle')),
                el('p', {class: 'profile-security-hint'}, t('profile.loginSecurityInferred')),
                el('div', {class: 'profile-login-security-list'},
                    ...inferred.map(candidate => buildLocationCard(candidate))
                )
            ));
        }

        const addressList = addresses.length > 0
            ? el('div', {class: 'profile-login-security-list'},
                ...addresses.map(address => buildLocationCard(address.location || {}, {
                    badgeText: address.common ? t('profile.loginSecurityCommon') : t('profile.loginSecurityLearning'),
                    badgeClass: address.common ? 'is-common' : 'is-learning',
                    extraMeta: address.successful_days
                        ? [t('profile.loginSecurityDays', {count: address.successful_days})]
                        : [],
                    footerText: address.last_seen
                        ? `${t('profile.loginSecurityLastSeen')}: ${formatTimestamp(address.last_seen)}`
                        : ''
                }))
            )
            : el('div', {class: 'profile-ip-policy-empty'},
                el('p', {}, t('profile.loginSecurityNoAddresses'))
            );

        nodes.push(el('div', {class: 'profile-login-security-section'},
            el('h4', {class: 'profile-login-security-section-title'}, t('profile.loginSecurityAddresses')),
            addressList
        ));

        body.replaceChildren(...nodes);
    }).catch(() => {
        if (!controller.signal.aborted) {
            body.replaceChildren(el('p', {role: 'alert', class: 'account-form-error'}, t('profile.loginSecurityFailed')));
        }
    });
}
