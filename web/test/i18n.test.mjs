/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import deDE from '../js/i18n/de-DE.js';
import enUS from '../js/i18n/en-US.js';
import esES from '../js/i18n/es-ES.js';
import frFR from '../js/i18n/fr-FR.js';
import jaJP from '../js/i18n/ja-JP.js';
import koKR from '../js/i18n/ko-KR.js';
import ptPT from '../js/i18n/pt-PT.js';
import ruRU from '../js/i18n/ru-RU.js';
import zhCN from '../js/i18n/zh-Hans.js';
import zhTW from '../js/i18n/zh-Hant.js';

const locales = {deDE, enUS, esES, frFR, jaJP, koKR, ptPT, ruRU, zhCN, zhTW};

/**
 * Return the sorted interpolation fields used by one translation.
 * @param {string} value
 * @returns {string[]}
 */
function placeholders(value) {
    return [...String(value).matchAll(/\{([A-Za-z0-9_]+)\}/g)].map(match => match[1]).sort();
}

test('website locales match English keys and interpolation fields', () => {
    const expectedKeys = Object.keys(enUS).sort();
    for (const [locale, messages] of Object.entries(locales)) {
        assert.deepEqual(Object.keys(messages).sort(), expectedKeys, `${locale} key set`);
        for (const key of expectedKeys) {
            assert.deepEqual(placeholders(messages[key]), placeholders(enUS[key]), `${locale}:${key} placeholders`);
        }
    }
});
