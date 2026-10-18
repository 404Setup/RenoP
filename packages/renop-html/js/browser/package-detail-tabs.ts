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
import {morphElementHeight} from '@renop/ui/height-anim';

export interface PackageDetailTab {
    id: string;
    label: string;
    content: (Node | null | undefined)[];
}

export interface PackageDetailTabsOptions {
    id: string;
    tabs: PackageDetailTab[];
    active?: string;
    onChange?: (id: string) => void;
}

interface ButtonEntry {
    id: string;
    button: HTMLButtonElement;
}

/**
 * Build an accessible package-detail subpage switcher that mounts only the active section group.
 * @param options - Detail view options.
 * @returns Tabbed detail layout or null when no content exists.
 */
export function createPackageDetailTabs({id, tabs, active, onChange}: PackageDetailTabsOptions): HTMLElement | null {
    const available = tabs.map(tab => ({...tab, content: tab.content.filter((node): node is Node => Boolean(node))}))
        .filter(tab => tab.content.length > 0);
    if (available.length === 0) return null;
    let current = available.some(tab => tab.id === active) ? (active || available[0].id) : available[0].id;
    const tablist = el('div', {class: 'package-detail-tablist', role: 'tablist'}) as HTMLElement;
    const panel = el('div', {
        class: 'package-detail-panel', id: `${id}-panel`, role: 'tabpanel', tabindex: '0'
    }) as HTMLElement;
    const buttons: ButtonEntry[] = [];

    /**
     * Mount one subpage and synchronize accessible tab state.
     * @param next - Requested subpage identifier.
     * @param animate - Whether to morph panel height.
     * @returns Render completion.
     */
    async function select(next: string, animate = true): Promise<void> {
        const tab = available.find(candidate => candidate.id === next) || available[0];
        current = tab.id;
        panel.setAttribute('aria-labelledby', `${id}-tab-${current}`);
        for (const entry of buttons) {
            const selected = entry.id === current;
            entry.button.classList.toggle('is-active', selected);
            entry.button.setAttribute('aria-selected', String(selected));
            entry.button.tabIndex = selected ? 0 : -1;
        }
        const replace = () => panel.replaceChildren(...tab.content);
        if (animate) await morphElementHeight(panel, replace, {duration: 260});
        else replace();
        if (typeof onChange === 'function') onChange(current);
    }

    for (const tab of available) {
        const button = el('button', {
            type: 'button', class: 'package-detail-tab', role: 'tab',
            id: `${id}-tab-${tab.id}`, 'aria-controls': panel.id
        }, tab.label) as HTMLButtonElement;
        button.addEventListener('click', () => void select(tab.id));
        button.addEventListener('keydown', (event: KeyboardEvent) => {
            const index = buttons.findIndex(entry => entry.id === current);
            let target = index;
            if (event.key === 'ArrowRight') target = (index + 1) % buttons.length;
            else if (event.key === 'ArrowLeft') target = (index - 1 + buttons.length) % buttons.length;
            else if (event.key === 'Home') target = 0;
            else if (event.key === 'End') target = buttons.length - 1;
            else return;
            event.preventDefault();
            buttons[target].button.focus();
            void select(buttons[target].id);
        });
        buttons.push({id: tab.id, button});
        tablist.appendChild(button);
    }
    void select(current, false);
    return el('div', {class: 'package-detail-tabs'}, tablist, panel) as HTMLElement;
}
