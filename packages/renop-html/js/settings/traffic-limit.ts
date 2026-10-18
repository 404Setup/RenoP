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
import {buildInput, createSection} from '../cfg-ui.js';
import {createFieldRow, createIcon, createToggleRow} from '../components.js';
import {t} from '../i18n.js';

function renderTierSection(iconName: string, title: string, desc: string, tierData: any, changed: () => void): HTMLElement {
    const section = createSection(createIcon(iconName), title, desc);
    const fields = section.querySelector('.cfg-fields') as HTMLElement;

    // Hourly
    const hourlyInput = buildInput('number', tierData.hourly_limit_mb ?? 5120, '1024', e => {
        tierData.hourly_limit_mb = Number((e.target as HTMLInputElement).value);
        changed();
    });
    hourlyInput.min = '0';
    hourlyInput.step = '1';
    fields.appendChild(createToggleRow(t('trafficLimit.hourlyEnabled') || 'Hourly Limit Enabled', '', tierData.hourly_enabled === true, checked => {
        tierData.hourly_enabled = checked;
        changed();
    }));
    fields.appendChild(createFieldRow(t('trafficLimit.hourlyLimit') || 'Hourly Limit (MB)', '', hourlyInput));

    // Daily
    const dailyInput = buildInput('number', tierData.daily_limit_mb ?? 35840, '6144', e => {
        tierData.daily_limit_mb = Number((e.target as HTMLInputElement).value);
        changed();
    });
    dailyInput.min = '0';
    dailyInput.step = '1';
    fields.appendChild(createToggleRow(t('trafficLimit.dailyEnabled') || 'Daily Limit Enabled', '', tierData.daily_enabled === true, checked => {
        tierData.daily_enabled = checked;
        changed();
    }));
    fields.appendChild(createFieldRow(t('trafficLimit.dailyLimit') || 'Daily Limit (MB)', '', dailyInput));

    // Monthly
    const monthlyInput = buildInput('number', tierData.monthly_limit_mb ?? 614400, '122880', e => {
        tierData.monthly_limit_mb = Number((e.target as HTMLInputElement).value);
        changed();
    });
    monthlyInput.min = '0';
    monthlyInput.step = '1';
    fields.appendChild(createToggleRow(t('trafficLimit.monthlyEnabled') || 'Monthly Limit Enabled', '', tierData.monthly_enabled === true, checked => {
        tierData.monthly_enabled = checked;
        changed();
    }));
    fields.appendChild(createFieldRow(t('trafficLimit.monthlyLimit') || 'Monthly Limit (MB)', '', monthlyInput));

    // Rolling Recovery
    const recoveryAmountInput = buildInput('number', tierData.recovery_amount_mb ?? 2048, '300', e => {
        tierData.recovery_amount_mb = Number((e.target as HTMLInputElement).value);
        changed();
    });
    recoveryAmountInput.min = '0';
    fields.appendChild(createFieldRow(t('trafficLimit.recoveryAmount') || 'Recovery Amount (MB)', t('trafficLimit.recoveryAmountDesc') || 'MB restored per recovery cycle', recoveryAmountInput));

    const recoveryIntervalInput = buildInput('number', tierData.recovery_interval_s ?? 3600, '3600', e => {
        tierData.recovery_interval_s = Number((e.target as HTMLInputElement).value);
        changed();
    });
    recoveryIntervalInput.min = '1';
    fields.appendChild(createFieldRow(t('trafficLimit.recoveryInterval') || 'Recovery Interval (Seconds)', t('trafficLimit.recoveryIntervalDesc') || 'Seconds between recovery increments', recoveryIntervalInput));

    return section;
}

/** Render global default download traffic quota settings. */
export function renderTrafficLimitSettings(container: HTMLElement, data: any, changed: () => void): void {
    const wrap = el('div', {class: 'cfg-layout'});
    let refreshEnhanced = () => {
    };
    const tierChanged = () => {
        refreshEnhanced();
        changed();
    };
    data.authenticated = data.authenticated || {};
    data.unauthenticated = data.unauthenticated || {};

    const authSection = renderTierSection('user', t('trafficLimit.authenticatedTitle'), t('trafficLimit.authenticatedDesc'), data.authenticated, tierChanged);
    const unauthSection = renderTierSection('network', t('trafficLimit.unauthenticatedTitle'), t('trafficLimit.unauthenticatedDesc'), data.unauthenticated, tierChanged);

    // Multi-thread
    const multiThreadSection = createSection(createIcon('settings'), t('trafficLimit.multiThreadTitle') || 'Concurrency & Multi-thread', t('trafficLimit.multiThreadDesc') || 'Accounting multiplier for multi-threaded downloads.');
    const multiFields = multiThreadSection.querySelector('.cfg-fields') as HTMLElement;
    const multiInput = buildInput('number', data.multi_thread_multiplier ?? 1.25, '1.25', e => {
        data.multi_thread_multiplier = Number((e.target as HTMLInputElement).value);
        changed();
    });
    multiInput.min = '1.0';
    multiInput.step = '0.05';
    multiFields.appendChild(createFieldRow(t('trafficLimit.multiThreadMultiplier') || 'Multi-thread Multiplier', '', multiInput));
    const timeout = buildInput('number', data.stream_timeout_seconds ?? 30, '30', event => {
        data.stream_timeout_seconds = Number((event.target as HTMLInputElement).value);
        changed();
    });
    timeout.min = '1';
    timeout.max = '86400';
    multiFields.append(createFieldRow(t('trafficLimit.streamTimeout'), '', timeout));
    data.enhanced ||= {enabled: false, anonymous_percent: 20, ipv4_slash24: 120, ipv4_slash23: 200, ipv4_slash16: 1200};
    const enhanced = createSection(createIcon('network'), t('trafficLimit.enhancedTitle'), t('trafficLimit.enhancedDesc'));
    const riskFields = enhanced.querySelector('.cfg-fields') as HTMLElement;
    const unlimited = () => !['authenticated', 'unauthenticated'].some(key => ['hourly_enabled', 'daily_enabled', 'monthly_enabled'].some(field => data[key][field]));
    const enabledRow = createToggleRow(t('trafficLimit.enhancedEnabled'), t('trafficLimit.enhancedRequiresIP'), data.enhanced.enabled, checked => {
        data.enhanced.enabled = !unlimited() && checked;
        changed();
    });
    riskFields.append(enabledRow);
    refreshEnhanced = () => {
        const toggle = enabledRow.querySelector('renop-toggle') as any;
        if (toggle) toggle.disabled = unlimited();
        if (unlimited()) {
            data.enhanced.enabled = false;
            if (toggle) toggle.checked = false;
        }
    };
    refreshEnhanced();
    for (const key of ['anonymous_percent', 'ipv4_slash24', 'ipv4_slash23', 'ipv4_slash16']) {
        const input = buildInput('number', data.enhanced[key], '', event => {
            data.enhanced[key] = Number((event.target as HTMLInputElement).value);
            changed();
        });
        input.min = '1';
        input.max = key === 'anonymous_percent' ? '100' : '4294967295';
        input.step = '1';
        riskFields.append(createFieldRow(t(`trafficLimit.enhanced.${key}`), '', input));
    }
    wrap.appendChild(authSection);
    wrap.appendChild(unauthSection);
    wrap.appendChild(multiThreadSection);
    wrap.append(enhanced);
    container.replaceChildren(wrap);
}
