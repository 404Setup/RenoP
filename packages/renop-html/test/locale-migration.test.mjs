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
import test from 'node:test';
import {detectLanguage, matchLocaleKey} from '@renop/ui/i18n-util';
import {captchaLocale} from '../js/captcha-locale.ts';
import {editLegalTranslation, findTranslationLocale} from '../js/legal-locale.ts';

const codes = ['en-US', 'zh-Hans', 'zh-Hant', 'ko-KR', 'ja-JP', 'de-DE', 'fr-FR', 'ru-RU', 'es-ES', 'pt-PT'];

test('Chinese preferences migrate to script catalogs without mixing scripts', () => {
    for (const [input, expected] of Object.entries({
        'zh': 'zh-Hans', 'zh-CN': 'zh-Hans', 'ZH_cn': 'zh-Hans', 'zh-SG': 'zh-Hans',
        'zh-TW': 'zh-Hant', 'zh-HK': 'zh-Hant', 'zh-MO': 'zh-Hant', 'zh-YUE': 'zh-Hant',
        'yue': 'zh-Hant', 'yue-HK': 'zh-Hant', 'zh-Hans-HK': 'zh-Hans', 'zh-Hant-SG': 'zh-Hant',
        'zh-x-hant': 'zh-Hans', 'zh-doesnotexist': null, 'zhwrong': null,
    })) assert.equal(matchLocaleKey(input, codes), expected, input);
});

test('canonical preferences can still select legacy upstream locale maps', () => {
    assert.equal(matchLocaleKey('zh-Hans', ['en-US', 'zh-CN']), 'zh-CN');
    assert.equal(matchLocaleKey('zh-Hant', ['zh-CN', 'zh-TW', 'zh-HK']), 'zh-TW');
    assert.equal(matchLocaleKey('zh-Hant', ['en-US', 'zh-CN']), null);
    assert.equal(matchLocaleKey('zh-Hans', ['zh-TW']), null);
});

test('stored legacy preferences are persisted under their canonical script identifier', context => {
    const original = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
    const values = new Map([['locale', 'zh-HK']]);
    Object.defineProperty(globalThis, 'localStorage', {
        configurable: true, value: {
            getItem: key => values.get(key) ?? null,
            setItem: (key, value) => values.set(key, value),
        }
    });
    context.after(() => {
        if (original) Object.defineProperty(globalThis, 'localStorage', original);
        else delete globalThis.localStorage;
    });
    assert.deepEqual(detectLanguage({
            storageKey: 'locale',
            resolve: value => matchLocaleKey(value, codes),
            defaultLang: 'en-US'
        }),
        {lang: 'zh-Hant', source: 'localStorage'});
    assert.equal(values.get('locale'), 'zh-Hant');
});

test('CAPTCHA locale adapters retain provider regional identifiers', () => {
    for (const input of ['zh-Hans', 'zh-CN', 'zh-Hans-HK']) assert.equal(captchaLocale(input), 'zh-CN');
    for (const input of ['zh-Hant', 'zh-TW', 'zh-HK', 'zh-YUE', 'yue-HK']) assert.equal(captchaLocale(input), 'zh-TW');
    assert.equal(captchaLocale('pt-PT'), 'pt-PT');
    assert.equal(captchaLocale('ja-JP'), 'ja');
});

test('legal editors preserve existing regional documents without crossing Chinese scripts', () => {
    const simplified = {privacy_policy: '简体政策', terms_of_service: '简体条款'};
    const traditional = {privacy_policy: '繁體政策', terms_of_service: '繁體條款'};
    const translations = {'zh-CN': simplified, 'zh-HK': traditional};
    assert.equal(findTranslationLocale(translations, 'zh-Hans', codes), 'zh-CN');
    assert.equal(findTranslationLocale(translations, 'zh-Hant', codes), 'zh-HK');
    assert.equal(findTranslationLocale({'zh-CN': simplified}, 'zh-Hant', codes), null);
    editLegalTranslation(translations, 'zh-Hant', 'privacy_policy', '更新政策', codes);
    assert.deepEqual(translations['zh-Hant'], {privacy_policy: '更新政策', terms_of_service: '繁體條款'});
    assert.deepEqual(translations['zh-HK'], traditional);
    assert.equal(translations['zh-CN'], simplified);
    assert.equal(findTranslationLocale(translations, 'zh-Hant', codes), 'zh-Hant');
});
