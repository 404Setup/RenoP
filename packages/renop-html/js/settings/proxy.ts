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
import {makeCustomSelect} from '@renop/ui/custom-select';
import {buildInput, createSection} from '../cfg-ui.js';
import {createFieldRow, createIcon} from '../components.js';
import {showConfirm} from '../alert.js';
import {t} from '../i18n.js';

const MAX_GLOBAL_PROXIES = 16;

/**
 * Builds selectable options for global outbound routing.
 * @param {Array<{name?: string}>} proxies - Configured global proxy endpoints.
 * @returns Dropdown options.
 */
function globalProxyOptions(proxies: any[]): Array<{value: string, label: string}> {
    return [
        {value: '', label: t('settings.proxyDirect')},
        ...proxies
            .filter((proxy: any) => String(proxy?.name || '').trim().length > 0)
            .map((proxy: any) => ({
                value: String(proxy.name).trim(),
                label: String(proxy.name).trim()
            }))
    ];
}

/**
 * Generates the next unused proxy profile name.
 * @param {Array<{name?: string}>} proxies - Current proxy list.
 * @returns {string} Unique profile name.
 */
function nextGlobalProxyName(proxies: any[]) {
    const names = new Set(proxies.map(proxy => String(proxy?.name || '').trim().toLowerCase()));
    for (let number = 1; number <= MAX_GLOBAL_PROXIES + 1; number++) {
        const candidate = `proxy-${number}`;
        if (!names.has(candidate)) return candidate;
    }
    return `proxy-${Date.now()}`;
}

/**
 * Wraps one input control into a labelled grid field.
 * @param {string} label - Visible field label.
 * @param {HTMLElement} control - Rendered input control.
 * @param {boolean} [wide=false] - Whether the field spans full editor width.
 * @returns {HTMLElement} Form field container.
 */
function createGlobalProxyField(label: string, control: HTMLElement, wide = false) {
    return el('label', {class: `global-proxy-field${wide ? ' global-proxy-field--wide' : ''}`},
        el('span', {class: 'global-proxy-field-label'}, label),
        control
    );
}

/**
 * Renders outbound proxy configurations and route binding.
 * @param container - Settings container element.
 * @param data - ProxyConfig fields.
 * @param changed - Callback to notify settings change.
 * @returns {void}
 */
export function renderProxySettings(container: HTMLElement, data: any, changed: () => void): void {
    const currentConfig = data;
    const proxies = Array.isArray(data.proxies) ? data.proxies : [];
    currentConfig.proxies = proxies;
    currentConfig.selected = data.selected || '';
    let selectedProxy = proxies.find((proxy: any) => proxy.name === currentConfig.selected) || null;

    const wrap = el('div', {class: 'cfg-layout'});
    const routingSection = createSection(
        createIcon('network'),
        t('settings.proxyRoutingTitle'),
        t('settings.proxyRoutingSubtitle'),
        {defaultCollapsed: true}
    );
    const routingFields = routingSection.querySelector('.cfg-fields') as HTMLElement;
    const activeSelect = makeCustomSelect(globalProxyOptions(proxies), currentConfig.selected, value => {
        currentConfig.selected = value;
        selectedProxy = proxies.find((proxy: any) => proxy.name === value) || null;
        changed();
    });
    routingFields.appendChild(createFieldRow(
        t('settings.proxyActive'),
        t('settings.proxyActiveHint'),
        activeSelect
    ));

    const proxiesSection = createSection(
        createIcon('network'),
        t('settings.proxyListTitle'),
        t('settings.proxyListSubtitle'),
        {defaultCollapsed: true}
    );
    const list = el('div', {class: 'global-proxy-list'});
    const addButton = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        title: t('settings.proxyAdd'),
        ariaLabel: t('settings.proxyAdd')
    }, createIcon('plus'), el('span', {}, t('settings.proxyAdd')));
    const sectionHeader = proxiesSection.querySelector('.cfg-section-header');
    const sectionChevron = proxiesSection.querySelector('.cfg-section-chevron');
    sectionHeader?.insertBefore(addButton, sectionChevron || null);

    function refreshActiveSelect() {
        currentConfig.selected = selectedProxy ? String(selectedProxy.name || '').trim() : '';
        activeSelect.setOptions(globalProxyOptions(proxies), currentConfig.selected);
        activeSelect.setValue(currentConfig.selected);
    }

    async function removeProxy(index: number, entry: HTMLElement) {
        const proxy = proxies[index];
        if (!proxy) return;
        const confirmed = await showConfirm(t('settings.proxyConfirmDelete', {
            name: proxy.name || t('settings.proxyUnnamed')
        }));
        if (!confirmed) return;
        entry.classList.add('global-proxy-entry--leaving');
        setTimeout(() => {
            if (selectedProxy === proxy) selectedProxy = null;
            proxies.splice(index, 1);
            refreshActiveSelect();
            renderProxyList();
            changed();
        }, 180);
    }

    function renderProxyList() {
        list.innerHTML = '';
        addButton.disabled = proxies.length >= MAX_GLOBAL_PROXIES;
        if (proxies.length === 0) {
            list.appendChild(el('div', {class: 'global-proxy-empty'},
                createIcon('network'),
                el('span', {}, t('settings.proxyEmpty'))
            ));
            return;
        }

        proxies.forEach((proxy: any, index: number) => {
            const title = el('span', {class: 'global-proxy-entry-name'}, proxy.name || t('settings.proxyUnnamed'));
            const endpoint = el('span', {class: 'global-proxy-entry-url'}, proxy.url || t('settings.proxyUrlMissing'));
            const deleteButton = el('button', {
                type: 'button',
                class: 'global-proxy-delete-btn',
                title: t('settings.proxyDelete'),
                ariaLabel: t('settings.proxyDelete')
            }, createIcon('delete'));
            const entry = el('div', {class: 'global-proxy-entry global-proxy-entry--entering'});
            const header = el('div', {class: 'global-proxy-entry-header'},
                el('div', {class: 'global-proxy-entry-meta'}, title, endpoint),
                deleteButton
            );
            const fields = el('div', {class: 'global-proxy-editor-grid'});

            const nameInput = buildInput('text', proxy.name, 'proxy-1', event => {
                proxy.name = event.target.value;
                title.textContent = proxy.name || t('settings.proxyUnnamed');
                refreshActiveSelect();
                changed();
            });
            const urlInput = buildInput('text', proxy.url, 'http://127.0.0.1:8080', event => {
                proxy.url = event.target.value;
                endpoint.textContent = proxy.url || t('settings.proxyUrlMissing');
                changed();
            });
            const usernameInput = buildInput('text', proxy.username, t('settings.proxyUsernamePlaceholder'), event => {
                proxy.username = event.target.value;
                changed();
            });
            const passwordInput = buildInput('password', proxy.password, t('settings.proxyPasswordPlaceholder'), event => {
                proxy.password = event.target.value;
                changed();
            });

            fields.appendChild(createGlobalProxyField(t('settings.proxyName'), nameInput));
            fields.appendChild(createGlobalProxyField(t('settings.proxyUrl'), urlInput, true));
            fields.appendChild(createGlobalProxyField(t('settings.proxyUsername'), usernameInput));
            fields.appendChild(createGlobalProxyField(t('settings.proxyPassword'), passwordInput));
            deleteButton.addEventListener('click', () => removeProxy(index, entry));
            entry.appendChild(header);
            entry.appendChild(fields);
            list.appendChild(entry);
        });
    }

    addButton.addEventListener('click', () => {
        if (proxies.length >= MAX_GLOBAL_PROXIES) return;
        proxies.push({
            name: nextGlobalProxyName(proxies),
            url: '',
            username: '',
            password: ''
        });
        renderProxyList();
        refreshActiveSelect();
        changed();
        list.lastElementChild?.querySelector('input')?.focus();
    });

    renderProxyList();
    proxiesSection.querySelector('.cfg-fields')?.appendChild(list);
    wrap.appendChild(routingSection);
    wrap.appendChild(proxiesSection);
    container.appendChild(wrap);
}
