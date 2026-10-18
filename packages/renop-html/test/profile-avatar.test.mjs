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
import {dirname, join, resolve} from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const repositoryRoot = resolve(frontendRoot, '..', '..');

function readFrontend(file) {
    let p = join(frontendRoot, file);
    if (!existsSync(p) && p.endsWith('.js')) {
        const ts = p.replace(/\.js$/, '.ts');
        if (existsSync(ts)) return readFileSync(ts, 'utf8');
    }
    return readFileSync(p, 'utf8');
}

test('profile avatars use one sanitized server cache and shared identity renderer', () => {
    const backend = readFileSync(join(repositoryRoot, 'internal/service/auth/avatar.go'), 'utf8');
    const database = readFileSync(join(repositoryRoot, 'internal/database/avatar.go'), 'utf8');
    const profile = readFrontend('js/profile.js');
    const editor = readFrontend('js/profile-avatar.js');
    const identities = readFrontend('js/user-profiles.js');
    const avatar = readFileSync(join(frontendRoot, existsSync(join(frontendRoot, 'js/components/user-avatar.ts')) ? 'js/components/user-avatar.ts' : 'js/components/user-avatar.js'), 'utf8');

    assert.match(backend, /minAvatarDimension = 256/);
    assert.match(backend, /maxAvatarDimension = 1000/);
    assert.match(backend, /validatePNGContainer/);
    assert.match(backend, /Files: 1, Bytes: avatar\.Size, Publications: 0/);
    assert.match(backend, /provider\.AvatarURL/);
    assert.match(database, /CREATE TABLE IF NOT EXISTS user_avatars/);
    assert.match(profile, /createProfileAvatarEditor\(profile/);
    assert.match(profile, /function renderPublicProfile[\s\S]*const publicAvatar = el[\s\S]*renderProfileAvatar\(publicAvatar/);
    assert.match(editor, /accept: 'image\/png,image\/jpeg,image\/webp,image\/gif,image\/avif,image\/jxl,image\/apng'/);
    assert.match(editor, /\/api\/auth\/profile\/avatar\/github/);
    assert.match(identities, /export function renderProfileAvatar/);
    assert.match(identities, /element\.dataset\.avatarUrl !== avatarURL/);
    assert.match(avatar, /renderProfileAvatar\(this, this\._profile/);
});

test('avatar limit is configurable and complete in every locale', () => {
    const config = readFileSync(join(repositoryRoot, 'internal/config/server.go'), 'utf8');
    const proto = readFileSync(join(repositoryRoot, 'proto/api/v1/account.proto'), 'utf8');
    const settings = readFrontend('js/settings.js');
    assert.match(config, /DefaultAvatarMaxSizeBytes uint32 = 8 << 20/);
    assert.match(proto, /uint32 avatar_max_size_bytes = 17/);
    assert.match(settings, /currentConfig\.avatar_max_size_bytes = Math\.round\(n \* 1048576\)/);
    for (const locale of ['en-US', 'zh-Hans', 'zh-Hant', 'ja-JP', 'ko-KR', 'de-DE', 'fr-FR', 'es-ES', 'pt-PT', 'ru-RU']) {
        const profile = readFileSync(join(frontendRoot, '../renop-i18n/js/i18n', locale, 'profile.js'), 'utf8');
        const localeSettings = readFileSync(join(frontendRoot, '../renop-i18n/js/i18n', locale, 'settings.js'), 'utf8');
        assert.match(profile, /"profile\.avatarRequirements"/);
        assert.match(localeSettings, /"settings\.avatarMaxSize"/);
    }
});
