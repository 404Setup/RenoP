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
import {type CustomSelectController, makeCustomSelect} from '@renop/ui/custom-select';
import {collapseElement, expandElement, measureNaturalHeight, morphElementHeight, prefersReducedMotion} from '@renop/ui/height-anim';
import {createSkeleton} from './components/skeleton.js';
import {createIcon} from './components/icon.js';
import {getSharedSDK} from './sdk-client.js';
import {RenopDialog} from './components/dialog.js';
import {runButtonAction} from '@renop/ui';
import {getLanguage, t} from './i18n.js';
import type * as GeoRegionsModule from './geo-regions.js';

export interface IPPolicyRule {
    kind: string;
    value?: string;
    latitude?: number;
    longitude?: number;
    radius_km?: number;
}

export interface APITokenLike {
    id: string;
    name?: string;
}

interface LocationParentContext {
    country?: string;
    region?: string;
    city?: string;
}

type GeoRegionsApi = typeof GeoRegionsModule;
type LocationKind = 'country' | 'region' | 'city' | 'district';

const RULE_KINDS = ['ip', 'cidr', 'range', 'country', 'region', 'city', 'district', 'asn', 'geo'] as const;
const LOCATION_KINDS = new Set<string>(['country', 'region', 'city', 'district']);
const CUSTOM_LOCATION_OPTION = '__custom__';
const MAX_POLICY_RULES = 128;
const ROW_EASE = 'cubic-bezier(0.16, 1, 0.3, 1)';

const RULE_PLACEHOLDERS: Record<string, string> = {
    ip: '127.0.0.1',
    cidr: '127.0.0.1/16',
    range: '127.0.0.1-127.1.1.1',
    country: 'DE',
    region: 'Bavaria',
    city: 'Munich',
    district: 'Altstadt',
    asn: 'AS15169',
};

let cachedGeoDirectory: GeoRegionsApi | null = null;
let geoDirectoryPromise: Promise<GeoRegionsApi> | null = null;

function loadGeoDirectory(): Promise<GeoRegionsApi> {
    if (cachedGeoDirectory) return Promise.resolve(cachedGeoDirectory);
    if (!geoDirectoryPromise) {
        geoDirectoryPromise = import('./geo-regions.js').then(mod => {
            cachedGeoDirectory = mod;
            return mod;
        });
    }
    return geoDirectoryPromise;
}

export function parseIPPolicyRules(source: string): IPPolicyRule[] {
    const lines = source.split(/\r?\n/).map(line => line.trim()).filter(Boolean);
    if (lines.length > 128) throw new Error('Too many rules');
    return lines.map(line => {
        const separator = line.indexOf('=');
        if (separator < 1) throw new Error('Invalid rule');
        const kind = line.slice(0, separator).trim().toLowerCase();
        const value = line.slice(separator + 1).trim();
        if (!['ip', 'cidr', 'range', 'country', 'region', 'city', 'district', 'asn', 'geo'].includes(kind) || !value || value.length > 256) throw new Error('Invalid rule');
        if (kind !== 'geo') return {kind, value};
        const parts = value.split(',').map(part => part.trim());
        const [latitude, longitude, radius_km] = parts.map(Number);
        if (parts.length !== 3 || parts.some(part => !part) || ![latitude, longitude, radius_km].every(Number.isFinite) || Math.abs(latitude) > 90 || Math.abs(longitude) > 180 || radius_km <= 0 || radius_km > 20000) throw new Error('Invalid coordinates');
        return {kind, latitude, longitude, radius_km};
    });
}

export function formatIPPolicyRules(rules: IPPolicyRule[] = []): string {
    return rules.map(rule => rule.kind === 'geo'
        ? `geo=${rule.latitude},${rule.longitude},${rule.radius_km}`
        : `${rule.kind}=${rule.value}`).join('\n');
}

function validateStructuredRules(rules: IPPolicyRule[]): IPPolicyRule[] {
    if (rules.length > MAX_POLICY_RULES) throw new Error('Too many rules');
    return rules.map(rule => {
        const kind = String(rule.kind || '').trim().toLowerCase();
        if (!(RULE_KINDS as readonly string[]).includes(kind)) throw new Error('Invalid rule');
        if (kind !== 'geo') {
            const value = String(rule.value || '').trim();
            if (!value || value.length > 256) throw new Error('Invalid rule');
            return {kind, value};
        }
        const latitude = Number(rule.latitude);
        const longitude = Number(rule.longitude);
        const radius_km = Number(rule.radius_km);
        if (![latitude, longitude, radius_km].every(Number.isFinite) ||
            Math.abs(latitude) > 90 || Math.abs(longitude) > 180 ||
            radius_km <= 0 || radius_km > 20000) {
            throw new Error('Invalid coordinates');
        }
        return {kind, latitude, longitude, radius_km};
    });
}

function createSwitchCard(labelText: string): { card: HTMLElement; input: HTMLInputElement } {
    const input = el('input', {type: 'checkbox'}) as HTMLInputElement;
    const switchCtrl = el('label', {class: 'profile-security-switch'},
        input,
        el('span', {'aria-hidden': 'true'})
    );
    const card = el('div', {class: 'profile-ip-policy-toggle'},
        el('span', {class: 'profile-ip-policy-toggle-label'}, labelText),
        switchCtrl
    );
    card.addEventListener('click', (event: MouseEvent) => {
        if ((event.target as HTMLElement | null)?.closest('.profile-security-switch')) return;
        if (!input.disabled) {
            input.checked = !input.checked;
            input.dispatchEvent(new Event('change', {bubbles: true}));
        }
    });
    return {card, input};
}

function clearRowAnimStyles(row: HTMLElement): void {
    row.style.height = '';
    row.style.marginTop = '';
    row.style.paddingTop = '';
    row.style.paddingBottom = '';
    row.style.borderTopWidth = '';
    row.style.borderBottomWidth = '';
    row.style.opacity = '';
    row.style.transform = '';
    row.style.overflow = '';
    row.style.transition = '';
    row.style.boxSizing = '';
}

function animateBlockEnter(block: HTMLElement, marginTop = ''): void {
    if (prefersReducedMotion() || !block.isConnected) return;
    const targetHeight = measureNaturalHeight(block);
    block.style.boxSizing = 'border-box';
    block.style.overflow = 'hidden';
    block.style.height = '0px';
    block.style.paddingTop = '0px';
    block.style.paddingBottom = '0px';
    block.style.borderTopWidth = '0px';
    block.style.borderBottomWidth = '0px';
    block.style.marginTop = '0px';
    block.style.opacity = '0';
    block.style.transform = 'translateY(-8px) scale(0.985)';
    void block.offsetHeight;

    block.style.transition = [
        `height 260ms ${ROW_EASE}`,
        `margin-top 260ms ${ROW_EASE}`,
        `padding-top 260ms ${ROW_EASE}`,
        `padding-bottom 260ms ${ROW_EASE}`,
        `border-top-width 260ms ${ROW_EASE}`,
        `border-bottom-width 260ms ${ROW_EASE}`,
        'opacity 220ms ease',
        `transform 260ms ${ROW_EASE}`,
    ].join(', ');

    let settled = false;
    const finish = (): void => {
        if (settled) return;
        settled = true;
        block.removeEventListener('transitionend', onEnd);
        clearRowAnimStyles(block);
    };
    const onEnd = (e: TransitionEvent): void => {
        if (e.target === block && e.propertyName === 'height') finish();
    };
    block.addEventListener('transitionend', onEnd);
    requestAnimationFrame(() => {
        if (!block.isConnected) {
            finish();
            return;
        }
        block.style.height = `${targetHeight}px`;
        block.style.marginTop = marginTop;
        block.style.paddingTop = '';
        block.style.paddingBottom = '';
        block.style.borderTopWidth = '';
        block.style.borderBottomWidth = '';
        block.style.opacity = '1';
        block.style.transform = 'translateY(0) scale(1)';
    });
    setTimeout(finish, 320);
}

function animateBlockExit(block: HTMLElement, onDone: () => void): void {
    block.classList.add('is-removing');
    block.inert = true;
    if (prefersReducedMotion() || !block.isConnected) {
        onDone();
        return;
    }
    const fromHeight = block.getBoundingClientRect().height;
    const fromMarginTop = getComputedStyle(block).marginTop;
    block.style.boxSizing = 'border-box';
    block.style.overflow = 'hidden';
    block.style.height = `${fromHeight}px`;
    block.style.marginTop = fromMarginTop;
    block.style.opacity = '1';
    block.style.transform = 'translateX(0) scale(1)';
    void block.offsetHeight;

    block.style.transition = [
        `height 220ms ${ROW_EASE}`,
        `margin-top 220ms ${ROW_EASE}`,
        `padding-top 220ms ${ROW_EASE}`,
        `padding-bottom 220ms ${ROW_EASE}`,
        `border-top-width 220ms ${ROW_EASE}`,
        `border-bottom-width 220ms ${ROW_EASE}`,
        'opacity 180ms ease',
        `transform 220ms ${ROW_EASE}`,
    ].join(', ');

    let settled = false;
    const finish = (): void => {
        if (settled) return;
        settled = true;
        block.removeEventListener('transitionend', onEnd);
        onDone();
    };
    const onEnd = (e: TransitionEvent): void => {
        if (e.target === block && e.propertyName === 'height') finish();
    };
    block.addEventListener('transitionend', onEnd);
    requestAnimationFrame(() => {
        if (!block.isConnected) {
            finish();
            return;
        }
        block.style.height = '0px';
        block.style.marginTop = '0px';
        block.style.paddingTop = '0px';
        block.style.paddingBottom = '0px';
        block.style.borderTopWidth = '0px';
        block.style.borderBottomWidth = '0px';
        block.style.opacity = '0';
        block.style.transform = 'translateX(12px) scale(0.97)';
    });
    setTimeout(finish, 280);
}

function replayModeAnimation(target: HTMLElement, className: string): void {
    if (prefersReducedMotion()) return;
    target.classList.remove('is-entering-forward', 'is-entering-backward');
    void target.offsetWidth;
    target.classList.add(className);
}

export function openAPITokenIPPolicy(token: APITokenLike): void {
    if (document.getElementById('profile-api-token-ip-policy-dialog')) return;
    const controller = new AbortController();

    let loaded = false;
    let mode: 'visual' | 'text' = 'visual';
    let draftRules: IPPolicyRule[] = [];
    let warningVisible = false;
    let geoDirectory: GeoRegionsApi | null = cachedGeoDirectory;

    const parentContextMap = new WeakMap<IPPolicyRule, LocationParentContext>();
    const rowCleanupMap = new WeakMap<HTMLElement, () => void>();
    const pendingGeoHydrators = new Set<() => void>();

    void loadGeoDirectory().then(geo => {
        if (controller.signal.aborted) return;
        geoDirectory = geo;
        for (const hydrate of Array.from(pendingGeoHydrators)) {
            hydrate();
        }
        pendingGeoHydrators.clear();
    }).catch(() => {
        /* Fallback custom input remains available inside dropdowns. */
    });

    const enabledSwitch = createSwitchCard(t('profile.ipPolicyEnabled'));
    const commonSwitch = createSwitchCard(t('profile.ipPolicyCommon'));
    const emptyWarning = el('div', {class: 'profile-ip-policy-warning', role: 'status'},
        createIcon('warning'),
        el('span', {}, t('profile.ipPolicyEmptyEnabledWarning'))
    ) as HTMLElement;
    const warningWrap = el('div', {class: 'profile-ip-policy-warning-wrap', hidden: true}, emptyWarning) as HTMLElement;

    const countBadge = el('span', {class: 'profile-ip-policy-count'},
        t('profile.ipPolicyRulesCount', {count: 0, max: MAX_POLICY_RULES})
    ) as HTMLElement;

    const visualTabBtn = el('button', {
        type: 'button',
        class: 'profile-ip-policy-mode-btn is-active',
        'aria-pressed': 'true'
    }, t('profile.ipPolicyVisualMode')) as HTMLButtonElement;
    const textTabBtn = el('button', {
        type: 'button',
        class: 'profile-ip-policy-mode-btn',
        'aria-pressed': 'false'
    }, t('profile.ipPolicyTextMode')) as HTMLButtonElement;

    const addRuleBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm profile-ip-policy-add-btn'
    }, createIcon('plus'), el('span', {}, t('profile.ipPolicyAddRule'))) as HTMLButtonElement;

    const visualList = el('div', {class: 'profile-ip-policy-rules-list'}) as HTMLElement;
    const rawTextarea = el('textarea', {
        class: 'profile-ip-policy-textarea',
        rows: 8,
        maxLength: 40000,
        spellcheck: false,
        'aria-label': t('profile.ipPolicyRules'),
        placeholder: 'ip=127.0.0.1\ncidr=127.0.0.1/16\ngeo=48.14,11.58,50'
    }) as HTMLTextAreaElement;
    const textSection = el('div', {class: 'profile-ip-policy-text-wrap', hidden: true},
        rawTextarea,
        el('pre', {class: 'profile-ip-policy-examples'},
            'ip=127.0.0.1\ncidr=127.0.0.1/16\nrange=127.0.0.1-127.1.1.1\ncountry=DE\nregion=Bavaria\ncity=Munich\ndistrict=Altstadt\nasn=AS15169\ngeo=48.14,11.58,50'
        )
    ) as HTMLElement;

    const errorEl = el('p', {role: 'alert', class: 'account-form-error'}) as HTMLParagraphElement;
    const loadingEl = el('div', {class: 'profile-ip-policy-loading'}, createSkeleton('list', 3)) as HTMLElement;

    function getModalContent(): HTMLElement | null {
        return document.querySelector<HTMLElement>('#profile-api-token-ip-policy-dialog .modal-content');
    }

    function morphModalHeight(mutate: () => void, duration = 260): void {
        const modalContent = getModalContent();
        if (modalContent) {
            void morphElementHeight(modalContent, mutate, {duration});
        } else {
            mutate();
        }
    }

    function setErrorMessage(message: string): void {
        if (errorEl.textContent === message) return;
        morphModalHeight(() => {
            errorEl.textContent = message;
        }, 200);
    }

    function getCurrentRuleCount(): number {
        return mode === 'text'
            ? rawTextarea.value.split(/\r?\n/).map(l => l.trim()).filter(Boolean).length
            : draftRules.length;
    }

    function syncWarningVisibility(animate: boolean): void {
        const shouldShow = loaded && enabledSwitch.input.checked && getCurrentRuleCount() === 0;
        if (!animate) {
            warningVisible = shouldShow;
            warningWrap.hidden = !shouldShow;
            warningWrap.style.display = shouldShow ? '' : 'none';
            warningWrap.classList.toggle('is-visible', shouldShow);
            return;
        }
        if (shouldShow === warningVisible) return;
        warningVisible = shouldShow;
        if (shouldShow) {
            void expandElement(warningWrap, {duration: 260, marginTop: '1rem'});
        } else {
            void collapseElement(warningWrap, {duration: 220, marginTop: true});
        }
    }

    function updateIndicators(animateWarning = true): void {
        const count = getCurrentRuleCount();
        countBadge.textContent = t('profile.ipPolicyRulesCount', {count, max: MAX_POLICY_RULES});
        addRuleBtn.disabled = !loaded || mode !== 'visual' || draftRules.length >= MAX_POLICY_RULES;
        rulesWrap.classList.toggle('is-dimmed', !enabledSwitch.input.checked);
        syncWarningVisibility(animateWarning);
    }

    function createEmptyBanner(): HTMLElement {
        return el('div', {class: 'profile-ip-policy-empty'},
            el('p', {}, t('profile.ipPolicyEmptyRules'))
        ) as HTMLElement;
    }

    function cleanupElementRows(container: HTMLElement): void {
        for (const child of Array.from(container.children) as HTMLElement[]) {
            rowCleanupMap.get(child)?.();
            rowCleanupMap.delete(child);
        }
    }

    function activeLocale(): string {
        try {
            return getLanguage().current || 'en-US';
        } catch {
            return 'en-US';
        }
    }

    function buildRuleRow(rule: IPPolicyRule): HTMLElement {
        const kindOptions = RULE_KINDS.map(kind => ({
            value: kind,
            label: t(`profile.ipPolicyKind.${kind}`)
        }));
        const inputsWrap = el('div', {class: 'profile-ip-policy-rule-inputs'}) as HTMLElement;
        let inputSelectControllers: CustomSelectController[] = [];
        let rowHydrator: (() => void) | null = null;

        function destroyInputControllers(): void {
            for (const ctrl of inputSelectControllers) ctrl.destroy();
            inputSelectControllers = [];
            if (rowHydrator) {
                pendingGeoHydrators.delete(rowHydrator);
                rowHydrator = null;
            }
        }

        function getParentCtx(): LocationParentContext {
            let ctx = parentContextMap.get(rule);
            if (!ctx) {
                ctx = {};
                parentContextMap.set(rule, ctx);
            }
            return ctx;
        }

        function renderLocationInputs(kind: LocationKind): void {
            const locale = activeLocale();
            const ctx = getParentCtx();
            const geo = geoDirectory;
            if (!geo) {
                rowHydrator = () => {
                    if (!inputsWrap.isConnected) return;
                    if (rule.kind === kind) renderInputs();
                };
                pendingGeoHydrators.add(rowHydrator);
            }

            if (geo && rule.value) {
                if (kind === 'country') {
                    ctx.country = rule.value.toUpperCase();
                } else if (kind === 'region' && !ctx.country) {
                    Object.assign(ctx, geo.resolveLocationParents('region', rule.value));
                } else if (kind === 'city' && (!ctx.country || !ctx.region)) {
                    const inferred = geo.resolveLocationParents('city', rule.value);
                    ctx.country = ctx.country || inferred.country;
                    ctx.region = ctx.region || inferred.region;
                } else if (kind === 'district' && (!ctx.country || !ctx.region || !ctx.city)) {
                    const inferred = geo.resolveLocationParents('district', rule.value);
                    ctx.country = ctx.country || inferred.country;
                    ctx.region = ctx.region || inferred.region;
                    ctx.city = ctx.city || inferred.city;
                }
            }

            const searchPlaceholder = t('profile.ipPolicySearchLocation');
            const customOption = {
                value: CUSTOM_LOCATION_OPTION,
                label: t('profile.ipPolicyCustomOption'),
                keywords: 'custom 自定义 自訂',
                pinned: true,
            };

            interface LocationFieldController {
                el: HTMLElement;
                syncOptions: (presets: GeoRegionsModule.GeoSelectOption[], desiredValue: string) => void;
                reset: () => void;
            }

            const createLocationField = (
                level: LocationKind,
                placeholderKey: string,
                onChange: (value: string, isCustom: boolean) => void,
            ): LocationFieldController => {
                const customInput = el('input', {
                    type: 'text',
                    maxLength: 256,
                    spellcheck: false,
                    hidden: true,
                    class: 'cfg-input profile-ip-policy-custom-input',
                    placeholder: RULE_PLACEHOLDERS[level] || t(`profile.ipPolicyKind.${level}`),
                    'aria-label': t(`profile.ipPolicyKind.${level}`),
                }) as HTMLInputElement;

                const setCustomVisible = (visible: boolean, focusInput = false): void => {
                    if (customInput.hidden !== !visible) {
                        const apply = () => {
                            customInput.hidden = !visible;
                        };
                        if (customInput.isConnected) {
                            morphModalHeight(apply, 200);
                        } else {
                            apply();
                        }
                    }
                    if (visible && focusInput) {
                        requestAnimationFrame(() => customInput.focus({preventScroll: true}));
                    }
                };

                const selectCtrl = makeCustomSelect([customOption], '', nextVal => {
                    if (nextVal === CUSTOM_LOCATION_OPTION) {
                        setCustomVisible(true, true);
                        onChange(customInput.value, true);
                    } else {
                        setCustomVisible(false);
                        onChange(nextVal, false);
                    }
                }, {
                    searchable: true,
                    searchPlaceholder,
                    placeholder: t(placeholderKey),
                });
                selectCtrl.classList.add('profile-ip-policy-location-select');
                selectCtrl.querySelector('button')?.setAttribute('aria-label', t(`profile.ipPolicyKind.${level}`));
                inputSelectControllers.push(selectCtrl);

                customInput.addEventListener('input', () => {
                    onChange(customInput.value, true);
                });

                const field = el('div', {class: 'profile-ip-policy-location-field'}, selectCtrl, customInput) as HTMLElement;

                return {
                    el: field,
                    syncOptions(presets, desiredValue) {
                        const allOptions = [customOption, ...presets];
                        const trimmed = String(desiredValue || '').trim();
                        if (!trimmed) {
                            if (selectCtrl.getValue() === CUSTOM_LOCATION_OPTION) {
                                selectCtrl.setOptions(allOptions, CUSTOM_LOCATION_OPTION);
                                setCustomVisible(true);
                            } else {
                                selectCtrl.setOptions(allOptions, '');
                                setCustomVisible(false);
                            }
                            return;
                        }
                        const match = presets.find(opt => opt.value.toLowerCase() === trimmed.toLowerCase());
                        if (match) {
                            selectCtrl.setOptions(allOptions, match.value);
                            customInput.value = '';
                            setCustomVisible(false);
                        } else {
                            selectCtrl.setOptions(allOptions, CUSTOM_LOCATION_OPTION);
                            customInput.value = trimmed;
                            setCustomVisible(true);
                        }
                    },
                    reset() {
                        customInput.value = '';
                        setCustomVisible(false);
                        selectCtrl.setValue('');
                    },
                };
            };

            const countryOpts = geo
                ? geo.getCountryOptions(locale, t)
                : (ctx.country ? [{value: ctx.country, label: ctx.country}] : []);

            if (kind === 'country') {
                const countryField = createLocationField('country', 'profile.ipPolicySelectCountry', nextVal => {
                    const normalized = nextVal.trim().toUpperCase();
                    rule.value = normalized;
                    ctx.country = normalized;
                    setErrorMessage('');
                });
                countryField.syncOptions(countryOpts, (rule.value || '').toUpperCase());
                inputsWrap.append(el('div', {class: 'profile-ip-policy-location-grid is-single'}, countryField.el));
                return;
            }

            let regionField: LocationFieldController | null = null;
            let cityField: LocationFieldController | null = null;
            let districtField: LocationFieldController | null = null;

            const syncChildDropdowns = (): void => {
                const country = (ctx.country || '').trim().toUpperCase();
                const regionOpts = geo ? geo.getRegionOptions(country, t) : [];

                if (kind === 'region' && regionField) {
                    regionField.syncOptions(regionOpts, rule.value || '');
                    return;
                }

                if (regionField) {
                    regionField.syncOptions(regionOpts, ctx.region || '');
                }

                const region = ctx.region || '';
                const cityOpts = geo ? geo.getCityOptions(country, region, t) : [];

                if (kind === 'city' && cityField) {
                    cityField.syncOptions(cityOpts, rule.value || '');
                    return;
                }

                if (cityField) {
                    cityField.syncOptions(cityOpts, ctx.city || '');
                }

                if (kind === 'district' && districtField) {
                    const city = ctx.city || '';
                    const districtOpts = geo ? geo.getDistrictOptions(country, region, city, t) : [];
                    districtField.syncOptions(districtOpts, rule.value || '');
                }
            };

            const countryField = createLocationField('country', 'profile.ipPolicySelectCountry', (nextCountry, isCustom) => {
                ctx.country = nextCountry.trim().toUpperCase();
                if (!isCustom) {
                    ctx.region = '';
                    ctx.city = '';
                    rule.value = '';
                    regionField?.reset();
                    cityField?.reset();
                    districtField?.reset();
                }
                setErrorMessage('');
                syncChildDropdowns();
            });
            countryField.syncOptions(countryOpts, (ctx.country || '').toUpperCase());

            if (kind === 'region') {
                regionField = createLocationField('region', 'profile.ipPolicySelectRegion', nextRegion => {
                    ctx.region = nextRegion;
                    ctx.city = '';
                    rule.value = nextRegion;
                    setErrorMessage('');
                });
                syncChildDropdowns();
                inputsWrap.append(el('div', {class: 'profile-ip-policy-location-grid'}, countryField.el, regionField.el));
                return;
            }

            regionField = createLocationField('region', 'profile.ipPolicySelectRegion', (nextRegion, isCustom) => {
                ctx.region = nextRegion;
                if (!isCustom) {
                    ctx.city = '';
                    rule.value = '';
                    cityField?.reset();
                    districtField?.reset();
                }
                setErrorMessage('');
                syncChildDropdowns();
            });

            if (kind === 'city') {
                cityField = createLocationField('city', 'profile.ipPolicySelectCity', nextCity => {
                    ctx.city = nextCity;
                    rule.value = nextCity;
                    setErrorMessage('');
                });
                syncChildDropdowns();
                inputsWrap.append(el('div', {class: 'profile-ip-policy-location-grid is-city'}, countryField.el, regionField.el, cityField.el));
                return;
            }

            cityField = createLocationField('city', 'profile.ipPolicySelectCity', (nextCity, isCustom) => {
                ctx.city = nextCity;
                if (!isCustom) {
                    rule.value = '';
                    districtField?.reset();
                }
                setErrorMessage('');
                syncChildDropdowns();
            });

            districtField = createLocationField('district', 'profile.ipPolicySelectDistrict', nextDistrict => {
                rule.value = nextDistrict;
                setErrorMessage('');
            });

            syncChildDropdowns();
            inputsWrap.append(el('div', {class: 'profile-ip-policy-location-grid'}, countryField.el, regionField.el, cityField.el, districtField.el));
        }

        function renderInputs(): void {
            destroyInputControllers();
            inputsWrap.replaceChildren();
            if (rule.kind === 'geo') {
                const latInput = el('input', {
                    type: 'number', step: 'any', min: '-90', max: '90',
                    class: 'cfg-input profile-ip-policy-geo-input',
                    placeholder: `${t('profile.ipPolicyLatitude')} (48.14)`,
                    'aria-label': t('profile.ipPolicyLatitude'),
                    value: Number.isFinite(rule.latitude) ? String(rule.latitude) : ''
                }) as HTMLInputElement;
                const lonInput = el('input', {
                    type: 'number', step: 'any', min: '-180', max: '180',
                    class: 'cfg-input profile-ip-policy-geo-input',
                    placeholder: `${t('profile.ipPolicyLongitude')} (11.58)`,
                    'aria-label': t('profile.ipPolicyLongitude'),
                    value: Number.isFinite(rule.longitude) ? String(rule.longitude) : ''
                }) as HTMLInputElement;
                const radInput = el('input', {
                    type: 'number', step: 'any', min: '0.01', max: '20000',
                    class: 'cfg-input profile-ip-policy-geo-input',
                    placeholder: `${t('profile.ipPolicyRadiusKm')} (50)`,
                    'aria-label': t('profile.ipPolicyRadiusKm'),
                    value: Number.isFinite(rule.radius_km) ? String(rule.radius_km) : ''
                }) as HTMLInputElement;
                latInput.addEventListener('input', () => {
                    rule.latitude = latInput.value === '' ? Number.NaN : Number(latInput.value);
                    setErrorMessage('');
                });
                lonInput.addEventListener('input', () => {
                    rule.longitude = lonInput.value === '' ? Number.NaN : Number(lonInput.value);
                    setErrorMessage('');
                });
                radInput.addEventListener('input', () => {
                    rule.radius_km = radInput.value === '' ? Number.NaN : Number(radInput.value);
                    setErrorMessage('');
                });
                inputsWrap.append(
                    el('div', {class: 'profile-ip-policy-geo-grid'}, latInput, lonInput, radInput)
                );
            } else if (LOCATION_KINDS.has(rule.kind)) {
                renderLocationInputs(rule.kind as LocationKind);
            } else {
                const valInput = el('input', {
                    type: 'text', maxLength: 256, spellcheck: false,
                    class: 'cfg-input profile-ip-policy-value-input',
                    placeholder: RULE_PLACEHOLDERS[rule.kind] || '',
                    'aria-label': t('profile.ipPolicyRuleValue'),
                    value: rule.value || ''
                }) as HTMLInputElement;
                valInput.addEventListener('input', () => {
                    rule.value = valInput.value;
                    setErrorMessage('');
                });
                inputsWrap.append(valInput);
            }
        }

        const kindSelect = makeCustomSelect(kindOptions, rule.kind || 'ip', nextKind => {
            const prevKind = rule.kind;
            rule.kind = nextKind;
            if (nextKind === 'geo') {
                rule.value = undefined;
                if (!Number.isFinite(rule.latitude)) rule.latitude = Number.NaN;
                if (!Number.isFinite(rule.longitude)) rule.longitude = Number.NaN;
                if (!Number.isFinite(rule.radius_km)) rule.radius_km = 50;
            } else {
                rule.latitude = undefined;
                rule.longitude = undefined;
                rule.radius_km = undefined;
                if (prevKind !== nextKind && (LOCATION_KINDS.has(prevKind) || LOCATION_KINDS.has(nextKind))) {
                    rule.value = '';
                } else {
                    rule.value = rule.value || '';
                }
            }
            setErrorMessage('');
            morphModalHeight(() => renderInputs(), 220);
        });
        kindSelect.classList.add('profile-ip-policy-kind-select');

        const removeBtn = el('button', {
            type: 'button',
            class: 'profile-ip-policy-remove-btn',
            title: t('common.remove'),
            'aria-label': t('common.remove')
        }, createIcon('close')) as HTMLButtonElement;

        const row = el('div', {class: 'profile-ip-policy-rule-row'},
            kindSelect,
            inputsWrap,
            removeBtn
        ) as HTMLElement;

        rowCleanupMap.set(row, () => {
            kindSelect.destroy();
            destroyInputControllers();
        });

        removeBtn.addEventListener('click', () => {
            const idx = draftRules.indexOf(rule);
            if (idx === -1) return;
            draftRules.splice(idx, 1);
            removeBtn.disabled = true;
            setErrorMessage('');
            updateIndicators(true);

            rowCleanupMap.get(row)?.();
            rowCleanupMap.delete(row);

            animateBlockExit(row, () => row.remove());

            if (draftRules.length === 0) {
                const emptyBanner = createEmptyBanner();
                visualList.appendChild(emptyBanner);
                animateBlockEnter(emptyBanner, '');
            }
        });

        renderInputs();
        return row;
    }

    function renderVisualRules(): void {
        cleanupElementRows(visualList);
        if (draftRules.length === 0) {
            visualList.replaceChildren(createEmptyBanner());
        } else {
            visualList.replaceChildren(...draftRules.map(rule => buildRuleRow(rule)));
        }
        updateIndicators(false);
    }

    function setAddButtonCollapsed(collapsed: boolean): void {
        addRuleBtn.classList.toggle('is-collapsed', collapsed);
        addRuleBtn.tabIndex = collapsed ? -1 : 0;
        addRuleBtn.setAttribute('aria-hidden', String(collapsed));
    }

    function switchMode(next: 'visual' | 'text'): void {
        if (next === mode) return;
        setErrorMessage('');
        if (next === 'text') {
            rawTextarea.value = formatIPPolicyRules(
                draftRules.filter(r => r.kind === 'geo'
                    ? (Number.isFinite(r.latitude) || Number.isFinite(r.longitude))
                    : Boolean(String(r.value || '').trim()))
            );
            mode = 'text';
            morphModalHeight(() => {
                visualList.hidden = true;
                textSection.hidden = false;
                setAddButtonCollapsed(true);
                replayModeAnimation(textSection, 'is-entering-forward');
                visualTabBtn.classList.remove('is-active');
                visualTabBtn.setAttribute('aria-pressed', 'false');
                textTabBtn.classList.add('is-active');
                textTabBtn.setAttribute('aria-pressed', 'true');
                updateIndicators(false);
            }, 260);
        } else {
            try {
                draftRules = parseIPPolicyRules(rawTextarea.value);
            } catch {
                setErrorMessage(t('profile.ipPolicyInvalidRules'));
                return;
            }
            mode = 'visual';
            morphModalHeight(() => {
                textSection.hidden = true;
                visualList.hidden = false;
                setAddButtonCollapsed(false);
                renderVisualRules();
                replayModeAnimation(visualList, 'is-entering-backward');
                visualTabBtn.classList.add('is-active');
                visualTabBtn.setAttribute('aria-pressed', 'true');
                textTabBtn.classList.remove('is-active');
                textTabBtn.setAttribute('aria-pressed', 'false');
                updateIndicators(false);
            }, 260);
        }
    }

    visualTabBtn.addEventListener('click', () => switchMode('visual'));
    textTabBtn.addEventListener('click', () => switchMode('text'));
    addRuleBtn.addEventListener('click', () => {
        if (draftRules.length >= MAX_POLICY_RULES || mode !== 'visual') return;
        const newRule: IPPolicyRule = {kind: 'ip', value: ''};
        draftRules.push(newRule);
        setErrorMessage('');

        for (const existingEmpty of Array.from(visualList.querySelectorAll<HTMLElement>('.profile-ip-policy-empty:not(.is-removing)'))) {
            animateBlockExit(existingEmpty, () => existingEmpty.remove());
        }

        const hasPrevActiveRow = visualList.querySelectorAll('.profile-ip-policy-rule-row:not(.is-removing)').length > 0;
        const row = buildRuleRow(newRule);
        visualList.appendChild(row);
        animateBlockEnter(row, hasPrevActiveRow ? '0.55rem' : '');
        updateIndicators(true);

        const focusTarget = row.querySelector<HTMLElement>('.profile-ip-policy-value-input, button');
        focusTarget?.focus({preventScroll: true});
        row.scrollIntoView({block: 'nearest', behavior: prefersReducedMotion() ? 'auto' : 'smooth'});
    });
    enabledSwitch.input.addEventListener('change', () => updateIndicators(true));
    rawTextarea.addEventListener('input', () => {
        setErrorMessage('');
        updateIndicators(true);
    });

    const rulesWrap = el('div', {class: 'profile-ip-policy-rules-section'},
        el('div', {class: 'profile-ip-policy-rules-head'},
            el('div', {class: 'profile-ip-policy-rules-title'},
                el('strong', {}, t('profile.ipPolicyRuleKind')),
                countBadge
            ),
            el('div', {class: 'profile-ip-policy-rules-toolbar'},
                el('div', {class: 'profile-ip-policy-mode-tabs'}, visualTabBtn, textTabBtn),
                addRuleBtn
            )
        ),
        visualList,
        textSection
    ) as HTMLElement;

    const fields = el('fieldset', {disabled: true, class: 'profile-ip-policy-fieldset', hidden: true},
        el('div', {class: 'profile-ip-policy-toggles'}, enabledSwitch.card, commonSwitch.card),
        warningWrap,
        rulesWrap,
        el('div', {class: 'profile-ip-policy-hint-box'},
            createIcon('info'),
            el('p', {}, t('profile.ipPolicyHint'))
        )
    ) as HTMLFieldSetElement;

    void RenopDialog.show({
        id: 'profile-api-token-ip-policy-dialog',
        maxWidth: '680px',
        glass: false,
        icon: 'shield',
        title: t('profile.ipPolicyTitle'),
        subtitle: token.name || undefined,
        body: el('div', {class: 'profile-ip-policy-dialog'}, loadingEl, fields, errorEl),
        form: {
            id: 'profile-api-token-ip-policy-form',
            onSubmit: async (event: SubmitEvent, dialog: RenopDialog<string | boolean | null>) => {
                event.preventDefault();
                if (!loaded || controller.signal.aborted) return;
                const submit = (event as SubmitEvent & { submitter?: HTMLElement }).submitter;
                if (!submit) return;
                setErrorMessage('');
                await runButtonAction(submit, async () => {
                    let parsedRules: IPPolicyRule[];
                    try {
                        parsedRules = mode === 'text'
                            ? parseIPPolicyRules(rawTextarea.value)
                            : validateStructuredRules(draftRules);
                    } catch {
                        setErrorMessage(t('profile.ipPolicyInvalidRules'));
                        return;
                    }
                    try {
                        await getSharedSDK().tokens.setProfileTokenIPPolicy(token.id, {
                            enabled: enabledSwitch.input.checked,
                            common_nearby: commonSwitch.input.checked,
                            rules: parsedRules
                        }, {signal: controller.signal});
                        dialog.close(true);
                    } catch {
                        if (!controller.signal.aborted) setErrorMessage(t('profile.ipPolicyFailed'));
                    }
                });
            }
        },
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<string | boolean | null>) => dialog.close(false)
            },
            {text: t('common.save'), className: 'action-btn primary-btn', type: 'submit'}
        ]
    }).finally(() => {
        controller.abort();
        cleanupElementRows(visualList);
        pendingGeoHydrators.clear();
    });

    interface PolicyResponseData {
        enabled?: boolean;
        common_nearby?: boolean;
        rules?: IPPolicyRule[];
    }

    void getSharedSDK().tokens.getProfileTokenIPPolicy(token.id, {signal: controller.signal}).then(data => {
        if (controller.signal.aborted) return;
        if (!data) throw new Error('Policy unavailable');
        const policyData = data as PolicyResponseData;
        enabledSwitch.input.checked = policyData.enabled === true;
        commonSwitch.input.checked = policyData.common_nearby === true;
        draftRules = Array.isArray(policyData.rules)
            ? policyData.rules.map(r => ({
                kind: String(r.kind || 'ip'),
                value: r.value,
                latitude: r.latitude,
                longitude: r.longitude,
                radius_km: r.radius_km
            }))
            : [];
        rawTextarea.value = formatIPPolicyRules(draftRules);
        loaded = true;
        morphModalHeight(() => {
            loadingEl.hidden = true;
            fields.hidden = false;
            fields.disabled = false;
            renderVisualRules();
        }, 280);
    }).catch(() => {
        if (!controller.signal.aborted) {
            morphModalHeight(() => {
                loadingEl.hidden = true;
                errorEl.textContent = t('profile.ipPolicyFailed');
            }, 240);
        }
    });
}
