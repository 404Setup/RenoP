/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import assert from 'node:assert/strict';
import {existsSync, readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';

function readSource(rel) {
    let url = new URL(rel, import.meta.url);
    if (!existsSync(url) && rel.endsWith('.js')) {
        const tsUrl = new URL(rel.replace(/\.js$/, '.ts'), import.meta.url);
        if (existsSync(tsUrl)) url = tsUrl;
    }
    let code = readFileSync(url, 'utf8');
    if (url.pathname.endsWith('.ts')) code = stripTypeScriptTypes(code);
    return code;
}
import test from 'node:test';
import vm from 'node:vm';

test('IP policy editor accepts bounded typed rules and round-trips geofences', () => {
    const source = readSource('../js/api-token-ip-policy.js');
    const context = vm.createContext({});
    vm.runInContext(source.replace(/^import .*;$/gm, '').replace(/^export /gm, ''), context);
    const rules = context.parseIPPolicyRules('cidr=127.0.0.1/16\nrange=127.0.0.1-127.1.1.1\ngeo=48.14,11.58,50\nasn=AS15169');
    assert.equal(rules.length, 4);
    assert.equal(rules[2].radius_km, 50);
    assert.equal(context.formatIPPolicyRules(rules), 'cidr=127.0.0.1/16\nrange=127.0.0.1-127.1.1.1\ngeo=48.14,11.58,50\nasn=AS15169');
    for (const invalid of ['unknown=x', 'geo=NaN,1,2', 'geo=91,0,2', 'geo=1,2,-1', 'geo=1,2,', 'ip=', Array(129).fill('ip=127.0.0.1').join('\n')]) {
        assert.throws(() => context.parseIPPolicyRules(invalid));
    }
});

test('IP policy dialog fixes modal switch styling, animates transitions, and cascades location selects', () => {
    const source = readSource('../js/api-token-ip-policy.js');
    const dialogCss = readFileSync(new URL('../css/components/dialog.css', import.meta.url), 'utf8');
    const profileCss = readFileSync(new URL('../css/manager/profile.css', import.meta.url), 'utf8');

    // 1. Switch styling inside .modal-content is preserved
    assert.match(dialogCss, /\.modal-content label:not\(\.profile-security-switch\)/);
    assert.match(profileCss, /\.modal-content \.profile-security-switch\s*\{[^}]*display:\s*inline-flex;/s);
    assert.match(profileCss, /\.profile-security-switch > span:not\(\.sr-only\)\s*\{[^}]*display:\s*inline-flex;/s);

    // 2. Warning banner, dialog height, row add/remove, and mode switch animations
    assert.match(source, /expandElement\(warningWrap/);
    assert.match(source, /collapseElement\(warningWrap/);
    assert.match(source, /morphElementHeight\(modalContent/);
    assert.match(source, /animateBlockEnter\(row/);
    assert.match(source, /animateBlockExit\(row/);
    assert.match(source, /replayModeAnimation\(textSection,\s*'is-entering-forward'\)/);
    assert.match(source, /replayModeAnimation\(visualList,\s*'is-entering-backward'\)/);
    assert.match(profileCss, /@keyframes ipPolicySlideForward/);
    assert.match(profileCss, /@keyframes ipPolicySlideBackward/);

    // 3. Cascading location dropdowns with top Custom option and i18n-backed labels
    assert.match(source, /import\('\.\/geo-regions\.js'\)/);
    assert.match(source, /CUSTOM_LOCATION_OPTION/);
    assert.match(source, /pinned:\s*true/);
    assert.match(source, /const allOptions = \[customOption, \.\.\.presets\]/);
    assert.match(source, /resolveLocationParents\('region'/);
    assert.match(source, /resolveLocationParents\('city'/);
    assert.match(source, /resolveLocationParents\('district'/);
    assert.match(source, /getCountryOptions/);
    assert.match(source, /getRegionOptions/);
    assert.match(source, /getCityOptions/);
    assert.match(source, /getDistrictOptions/);
});

test('geo-regions uses i18n translations for display only and always keeps canonical backend values', async () => {
    const geoSource = readSource('../js/geo-regions.js');
    assert.doesNotMatch(geoSource, /ZH_ALIASES/);

    const context = vm.createContext({Intl});
    vm.runInContext(geoSource.replace(/^export /gm, ''), context);

    const zhGeo = (await import('../../renop-i18n/js/i18n/zh-Hans/geo.js')).default;
    const enGeo = (await import('../../renop-i18n/js/i18n/en-US/geo.js')).default;
    const tZh = key => zhGeo[key] || key;
    const tEn = key => enGeo[key] || key;

    const countries = context.getCountryOptions('zh-Hans', tZh);
    assert.equal(countries.length, 250);
    // Sorted strictly by English ISO code
    for (let i = 1; i < countries.length; i++) {
        assert.ok(countries[i - 1].value < countries[i].value, `${countries[i - 1].value} < ${countries[i].value}`);
    }

    const cn = countries.find(c => c.value === 'CN');
    const hk = countries.find(c => c.value === 'HK');
    const mo = countries.find(c => c.value === 'MO');
    const tw = countries.find(c => c.value === 'TW');
    assert.ok(cn && cn.value === 'CN' && cn.keywords.includes('CN'));
    assert.equal(hk.value, 'HK');
    assert.equal(hk.label, '中国香港 (HK)');
    assert.equal(mo.value, 'MO');
    assert.equal(mo.label, '中国澳门 (MO)');
    assert.equal(tw.value, 'TW');
    assert.equal(tw.label, '中国台湾 (TW)');

    const enCountries = context.getCountryOptions('en-US', tEn);
    assert.equal(enCountries.find(c => c.value === 'HK').label, 'China Hong Kong (HK)');
    assert.equal(enCountries.find(c => c.value === 'MO').label, 'China Macao (MO)');
    assert.equal(enCountries.find(c => c.value === 'TW').label, 'China Taiwan (TW)');

    const deRegions = context.getRegionOptions('DE', tZh);
    for (let i = 1; i < deRegions.length; i++) {
        assert.ok(deRegions[i - 1].value < deRegions[i].value);
    }
    const bavaria = deRegions.find(r => r.value === 'Bavaria');
    assert.ok(bavaria);
    assert.equal(bavaria.value, 'Bavaria');
    assert.equal(bavaria.label, '巴伐利亚 (Bavaria)');

    const bavariaCities = context.getCityOptions('DE', 'Bavaria', tZh);
    for (let i = 1; i < bavariaCities.length; i++) {
        assert.ok(bavariaCities[i - 1].value < bavariaCities[i].value);
    }
    const munich = bavariaCities.find(c => c.value === 'Munich');
    assert.ok(munich);
    assert.equal(munich.value, 'Munich');
    assert.equal(munich.label, '慕尼黑 (Munich)');

    const munichDistricts = context.getDistrictOptions('DE', 'Bavaria', 'Munich', tZh);
    for (let i = 1; i < munichDistricts.length; i++) {
        assert.ok(munichDistricts[i - 1].value < munichDistricts[i].value);
    }
    const altstadt = munichDistricts.find(d => d.value === 'Altstadt');
    assert.ok(altstadt);
    assert.equal(altstadt.value, 'Altstadt');
    assert.equal(altstadt.label, '老城 (Altstadt)');

    const cnCities = context.getCityOptions('CN', 'Guangdong', tZh);
    for (let i = 1; i < cnCities.length; i++) {
        assert.ok(cnCities[i - 1].value < cnCities[i].value);
    }
    const shenzhen = cnCities.find(c => c.value === 'Shenzhen');
    assert.ok(shenzhen);
    assert.equal(shenzhen.value, 'Shenzhen');
    assert.ok(shenzhen.keywords.includes('深圳'));

    const szDistricts = context.getDistrictOptions('CN', 'Guangdong', 'Shenzhen', tZh);
    const nanshan = szDistricts.find(d => d.value === 'Nanshan');
    assert.ok(nanshan);
    assert.equal(nanshan.value, 'Nanshan');
    assert.ok(nanshan.keywords.includes('南山'));

    const inferredRegion = context.resolveLocationParents('region', 'Bavaria');
    assert.equal(inferredRegion.country, 'DE');

    const inferredCity = context.resolveLocationParents('city', 'Munich');
    assert.equal(inferredCity.country, 'DE');
    assert.equal(inferredCity.region, 'Bavaria');

    const inferredDistrict = context.resolveLocationParents('district', 'Altstadt');
    assert.equal(inferredDistrict.country, 'DE');
    assert.equal(inferredDistrict.region, 'Bavaria');
    assert.equal(inferredDistrict.city, 'Munich');
});
