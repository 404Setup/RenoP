/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {formatDurationTwoUnits} from '../js/lib/official.ts';

test('website durations retain the requested Chinese script and legacy aliases', () => {
    for (const locale of ['zh-Hant', 'zh-TW', 'zh-HK', 'zh-YUE', 'yue-HK']) {
        assert.equal(formatDurationTwoUnits(16 * 86400 + 11 * 3600, locale), '16天11時', locale);
        assert.equal(formatDurationTwoUnits(18 * 60 + 36, locale), '18分鐘36秒', locale);
        assert.equal(formatDurationTwoUnits(2 * 3600 + 15 * 60, locale), '2小時15分', locale);
        assert.equal(formatDurationTwoUnits(365 * 86400 + 2 * 30 * 86400, locale), '1年2個月', locale);
    }
    assert.equal(formatDurationTwoUnits(2 * 3600 + 15 * 60, 'zh-Hans'), '2小时15分');
    assert.equal(formatDurationTwoUnits(18 * 60 + 36, 'zh-CN'), '18分钟36秒');
    assert.equal(formatDurationTwoUnits(45, 'en-US'), '45 seconds');
});

test('legacy documentation paths redirect to canonical script trees in the built website', () => {
    const redirects = readFileSync(new URL('../_redirects', import.meta.url), 'utf8');
    for (const [source, target] of [['zh-CN', 'zh-Hans'], ['zh-TW', 'zh-Hant'], ['zh-HK', 'zh-Hant'], ['zh-YUE', 'zh-Hant']]) {
        assert.ok(redirects.includes(`/content/docs/${source}/* /content/docs/${target}/:splat 301`));
    }
    const build = readFileSync(new URL('../build.mjs', import.meta.url), 'utf8');
    assert.match(build, /'_redirects'/);
});
