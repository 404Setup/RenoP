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
import {protoObjectOptions, UpdateInfo} from '@renop/proto';
import {localizedReleaseChangelog, packageDownloadUrl} from '../js/lib/official.ts';

test('release notes retain legacy locale compatibility without mixing Chinese scripts', () => {
    const release = {
        changelog: 'English fallback', changelogs: {
            'zh-CN': '简体日志', 'zh-TW': '繁體日誌', 'ja-JP': 'リリースノート',
        }
    };
    assert.equal(localizedReleaseChangelog(release, 'zh-Hans'), '简体日志');
    assert.equal(localizedReleaseChangelog(release, 'zh-Hant'), '繁體日誌');
    assert.equal(localizedReleaseChangelog(release, 'ja'), 'リリースノート');
    assert.equal(localizedReleaseChangelog({
        changelog: 'English fallback',
        changelogs: {'zh-CN': '简体日志'}
    }, 'zh-Hant'), 'English fallback');
    assert.equal(localizedReleaseChangelog({
        changelog: 'English fallback',
        changelogs: {'zh-Hant': '繁體日誌'}
    }, 'zh-CN'), 'English fallback');
    assert.equal(localizedReleaseChangelog({}, 'zh-Hans'), '');
});

test('generated UpdateInfo decodes binary protobuf properly', () => {
    const payload = {
        latest_release_build_version: '2026.171',
        latest_release_index: 0,
        latest_nightly_build_version: '2026.172',
        latest_nightly_index: 1,
        releases: [
            {
                version: '2.1.0',
                commit: 'a'.repeat(40),
                build_version: '2026.171',
                channel: 'release',
                published_at: '2026-10-18T10:00:00Z',
                changelog: '- Initial release notes',
                changelogs: {
                    'en-US': '- Initial release notes',
                    'ja-JP': '- リリースノート',
                    'zh-CN': '- 更新日志',
                },
                downloadable: true,
                supported_targets: [
                    {
                        os: 'linux',
                        arch: 'amd64',
                        file: 'renop-linux-amd64.br',
                        sha256: 'b'.repeat(64),
                        size: 1234567,
                        uncompressed_size: 3456789,
                        format: 'brotli',
                        executable: 'renop',
                    },
                    {
                        os: 'windows',
                        arch: 'amd64',
                        file: 'renop-windows-amd64.br',
                        sha256: 'c'.repeat(64),
                        size: 2345678,
                        uncompressed_size: 4567890,
                        format: 'brotli',
                        executable: 'renop.exe',
                    },
                ],
            },
            {
                version: 'nightly-deadbeef',
                commit: 'd'.repeat(40),
                build_version: '2026.172',
                channel: 'nightly',
                published_at: '2026-10-18T11:00:00Z',
                changelog: '- Nightly improvements',
                changelogs: {
                    'en-US': '- Nightly improvements',
                },
                downloadable: true,
                supported_targets: [
                    {
                        os: 'linux',
                        arch: 'arm64',
                        file: 'renop-linux-arm64.br',
                        sha256: 'e'.repeat(64),
                        size: 987654,
                        uncompressed_size: 1987654,
                        format: 'brotli',
                        executable: 'renop',
                    },
                ],
            },
        ],
    };

    const encoded = UpdateInfo.encode(payload).finish();
    const msg = UpdateInfo.decode(encoded);
    const decoded = UpdateInfo.toObject(msg, protoObjectOptions);

    assert.equal(decoded.latest_release_build_version, '2026.171');
    assert.equal(decoded.latest_release_index, 0);
    assert.equal(decoded.latest_nightly_build_version, '2026.172');
    assert.equal(decoded.latest_nightly_index, 1);
    assert.equal(decoded.releases.length, 2);

    const rel0 = decoded.releases[0];
    assert.equal(rel0.version, '2.1.0');
    assert.equal(rel0.commit, 'a'.repeat(40));
    assert.equal(rel0.build_version, '2026.171');
    assert.equal(rel0.channel, 'release');
    assert.equal(rel0.published_at, '2026-10-18T10:00:00Z');
    assert.equal(rel0.changelog, '- Initial release notes');
    assert.equal(rel0.changelogs['en-US'], '- Initial release notes');
    assert.equal(rel0.downloadable, true);
    assert.equal(rel0.supported_targets.length, 2);
    assert.equal(rel0.supported_targets[0].os, 'linux');
    assert.equal(rel0.supported_targets[0].arch, 'amd64');
    assert.equal(rel0.supported_targets[0].file, 'renop-linux-amd64.br');
    assert.equal(rel0.supported_targets[0].size, 1234567);
    assert.equal(rel0.supported_targets[0].uncompressed_size, 3456789);
    assert.equal(rel0.supported_targets[1].os, 'windows');
    assert.equal(rel0.supported_targets[1].executable, 'renop.exe');

    const rel1 = decoded.releases[1];
    assert.equal(rel1.version, 'nightly-deadbeef');
    assert.equal(rel1.build_version, '2026.172');
    assert.equal(rel1.channel, 'nightly');
    assert.equal(rel1.supported_targets.length, 1);
    assert.equal(rel1.supported_targets[0].arch, 'arm64');
});

test('packageDownloadUrl routes downloadable and non-downloadable releases correctly', () => {
    const mvncUrl = packageDownloadUrl('stable', '2.1.0', 'renop-linux-amd64.br', null, true);
    assert.equal(mvncUrl, 'https://mvnc.pkg.one/update/renop/stable/2.1.0/renop-linux-amd64.br');

    const ghUrl = packageDownloadUrl('stable', '2.1.0', 'renop-linux-amd64.br', null, false);
    assert.equal(ghUrl, 'https://github.com/404Setup/RenoP/releases/download/v2.1.0/renop-linux-amd64.br');

    const ghPrefixed = packageDownloadUrl('stable', 'v2.1.0', 'renop-linux-amd64.br', null, false);
    assert.equal(ghPrefixed, 'https://github.com/404Setup/RenoP/releases/download/v2.1.0/renop-linux-amd64.br');

    const nightlyUrl = packageDownloadUrl('nightly', 'deadbeef', 'renop-linux-amd64.br', null, true);
    assert.equal(nightlyUrl, 'https://mvnc.pkg.one/update/renop/nightly/deadbeef/renop-linux-amd64.br');

    const source = 'https://github.com/404Setup/RenoP/releases/download/v2.1.0/renop.br';
    assert.equal(packageDownloadUrl('stable', '2.1.0', 'renop.br', source, false), source);
    assert.throws(() => packageDownloadUrl('stable', '2.1.0', 'renop.br', 'https://custom.cdn.net/renop.br'), /untrusted_update_source/);
    assert.throws(() => packageDownloadUrl('stable', '..', 'renop.br'), /untrusted_update_source/);
    assert.throws(() => packageDownloadUrl('stable', '2.1.0', '../renop.br'), /untrusted_update_source/);
});
