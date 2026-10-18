/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el, retriggerClass} from '@renop/ui/dom';
import {morphElementHeight} from '@renop/ui/height-anim';
import {t} from '../../i18n.ts';
import {createProtocolEmpty} from '../protocol-ui.ts';
import {CargoPackageVersion} from './types.ts';

export interface CargoInspectionContext {
    getSelectedVersion: () => CargoPackageVersion | null;
    getActivePackageTab: () => string;
    setActivePackageTab: (tab: string) => void;
    cargoPagePath: (packageName?: string) => string;
    handleCargoRouteLink: (event: MouseEvent) => void;
    onUpdaterReady?: (updater: (animate?: boolean) => void) => void;
}

/**
 * Build the dependencies and features tabs section for the selected Cargo crate version.
 * @param ctx - Inspection context with version getters and routing.
 * @returns Inspection section element.
 */
export function buildCargoInspectionSection(ctx: CargoInspectionContext): HTMLElement {
    const {
        getSelectedVersion,
        getActivePackageTab,
        setActivePackageTab,
        cargoPagePath,
        handleCargoRouteLink,
        onUpdaterReady
    } = ctx;

    const section = el('section', {class: 'protocol-page-section cargo-inspection-section'});

    const tabsHeader = el('div', {class: 'protocol-command-tabs cargo-inspection-tabs', role: 'tablist'});
    const depTabBtn = el('button', {
        type: 'button', class: 'protocol-command-tab', role: 'tab'
    }) as HTMLButtonElement;
    const featTabBtn = el('button', {
        type: 'button', class: 'protocol-command-tab', role: 'tab'
    }) as HTMLButtonElement;
    tabsHeader.append(depTabBtn, featTabBtn);
    section.appendChild(tabsHeader);

    const contentWrap = el('div', {class: 'cargo-inspection-content'});
    section.appendChild(contentWrap);

    function updateInspection(animate = true): void {
        const activeVersion = getSelectedVersion();
        const deps = Array.isArray(activeVersion?.deps) ? activeVersion.deps : [];
        const featuresMap = (activeVersion?.features && typeof activeVersion.features === 'object') ? activeVersion.features : {};
        const featureKeys = Object.keys(featuresMap);
        const activeTab = getActivePackageTab();

        depTabBtn.textContent = `${t('cargo.dependencies')} (${deps.length})`;
        depTabBtn.classList.toggle('is-active', activeTab === 'dependencies');
        depTabBtn.setAttribute('aria-selected', activeTab === 'dependencies' ? 'true' : 'false');

        featTabBtn.textContent = `${t('cargo.features')} (${featureKeys.length})`;
        featTabBtn.classList.toggle('is-active', activeTab === 'features');
        featTabBtn.setAttribute('aria-selected', activeTab === 'features' ? 'true' : 'false');

        const mutate = () => {
            if (getActivePackageTab() === 'features') {
                if (featureKeys.length === 0) {
                    contentWrap.replaceChildren(createProtocolEmpty({text: t('cargo.noFeatures')}));
                } else {
                    const list = el('div', {class: 'cargo-feature-list'});
                    for (const key of featureKeys) {
                        const subFeatures = Array.isArray(featuresMap[key]) ? featuresMap[key] : [];
                        const row = el('div', {class: 'cargo-feature-row'},
                            el('div', {class: 'cargo-feature-name'},
                                el('strong', {}, key),
                                key === 'default' ? el('span', {class: 'cargo-dep-badge is-optional'}, 'default') : null
                            )
                        );
                        if (subFeatures.length > 0) {
                            const subsWrap = el('div', {class: 'cargo-feature-subs'});
                            for (const sub of subFeatures) {
                                subsWrap.appendChild(el('span', {class: 'cargo-feature-sub-badge'}, sub));
                            }
                            row.appendChild(subsWrap);
                        }
                        list.appendChild(row);
                    }
                    contentWrap.replaceChildren(list);
                }
            } else {
                if (deps.length === 0) {
                    contentWrap.replaceChildren(createProtocolEmpty({text: t('cargo.noDependencies')}));
                } else {
                    const groups = [
                        {kind: 'normal', title: t('cargo.runtimeDependencies')},
                        {kind: 'dev', title: t('cargo.devDependencies')},
                        {kind: 'build', title: t('cargo.buildDependencies')}
                    ];
                    const list = el('div', {class: 'cargo-dependency-list'});
                    for (const group of groups) {
                        const groupDeps = deps.filter(d => (d.kind || 'normal') === group.kind);
                        if (groupDeps.length === 0) continue;

                        const groupHeader = el('div', {class: 'cargo-dep-group-header'},
                            el('span', {class: 'cargo-dep-group-title'}, `${group.title} (${groupDeps.length})`)
                        );
                        list.appendChild(groupHeader);

                        for (const dep of groupDeps) {
                            const depName = String(dep.name || '');
                            const depPackage = dep.package ? String(dep.package) : depName;
                            const depRow = el('div', {class: 'cargo-dep-row'});

                            const nameWrap = el('div', {class: 'cargo-dep-name-wrap'});
                            const nameLink = el('a', {
                                href: cargoPagePath(depPackage),
                                class: 'cargo-dep-link'
                            }, depName) as HTMLAnchorElement;
                            nameLink.addEventListener('click', handleCargoRouteLink);
                            nameWrap.appendChild(nameLink);

                            if (dep.package && dep.package !== depName) {
                                nameWrap.appendChild(el('span', {class: 'cargo-dep-renamed'}, `(crate: ${dep.package})`));
                            }
                            depRow.appendChild(nameWrap);

                            const badgesWrap = el('div', {class: 'cargo-dep-badges-wrap'});
                            const reqStr = dep.req || dep.requirement;
                            if (reqStr) {
                                badgesWrap.appendChild(el('span', {class: 'cargo-dep-req'}, String(reqStr)));
                            }
                            if (dep.optional) {
                                badgesWrap.appendChild(el('span', {class: 'cargo-dep-badge is-optional'}, t('cargo.optional')));
                            }
                            if (dep.target) {
                                badgesWrap.appendChild(el('span', {class: 'cargo-dep-badge is-target'}, `target: ${dep.target}`));
                            }
                            if (dep.default_features === false) {
                                badgesWrap.appendChild(el('span', {class: 'cargo-dep-badge'}, 'default-features: false'));
                            }
                            if (Array.isArray(dep.features) && dep.features.length > 0) {
                                badgesWrap.appendChild(el('span', {class: 'cargo-dep-badge'}, `features: [${dep.features.join(', ')}]`));
                            }
                            depRow.appendChild(badgesWrap);
                            list.appendChild(depRow);
                        }
                    }
                    contentWrap.replaceChildren(list);
                }
            }
            if (animate) {
                retriggerClass(contentWrap, 'cargo-inspection-anim');
            }
        };

        if (animate) {
            morphElementHeight(contentWrap, mutate, {duration: 220});
        } else {
            mutate();
        }
    }

    depTabBtn.addEventListener('click', () => {
        if (getActivePackageTab() === 'dependencies') return;
        setActivePackageTab('dependencies');
        updateInspection(true);
    });

    featTabBtn.addEventListener('click', () => {
        if (getActivePackageTab() === 'features') return;
        setActivePackageTab('features');
        updateInspection(true);
    });

    updateInspection(false);
    if (onUpdaterReady) onUpdaterReady(updateInspection);

    return section;
}
