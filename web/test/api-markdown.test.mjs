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
import {readdirSync, readFileSync} from 'node:fs';
import {join} from 'node:path';
import test from 'node:test';
import {validateAPIMarkdown} from '../js/lib/api-markdown.ts';

test('all localized API references satisfy the shared Markdown convention', () => {
    const root = new URL('../content/docs/', import.meta.url);
    let count = 0;
    for (const locale of readdirSync(root)) {
        const directory = new URL(`${locale}/api/`, root);
        for (const name of readdirSync(directory)) {
            if (!name.endsWith('.md')) continue;
            count++;
            const source = readFileSync(new URL(name, directory), 'utf8');
            assert.deepEqual(validateAPIMarkdown(source, join(locale, name)), []);
        }
    }
    assert.ok(count >= 105);
});

test('GPG references retain the current binary profile contract', () => {
    const root = new URL('../content/docs/', import.meta.url);
    for (const locale of readdirSync(root)) {
        const source = readFileSync(new URL(`${locale}/api/gpg.md`, root), 'utf8');
        for (const contract of ['application/x-protobuf', 'GpgKeyReferenceRequest', 'GpgKeyDto', 'GpgKeyList',
            'GpgReleaseList', 'primary_identity', 'key_created_at', '201 Created', '204 No Content',
            'GET /api/auth/profile/gpg', 'POST /api/auth/profile/gpg',
            'DELETE /api/auth/profile/gpg/:fingerprint', 'GET /api/auth/profile/gpg/releases']) {
            assert.ok(source.includes(contract), `${locale}: missing GPG contract ${contract}`);
        }
        assert.doesNotMatch(source, /public_key_armored/, `${locale}: retired armored-key upload`);
        assert.match(source, /string key_id = 1;/, `${locale}: binary key reference schema`);
    }
});

test('updater references retain binary state responses and embedded signature rejection', () => {
    const root = new URL('../content/docs/', import.meta.url);
    for (const locale of readdirSync(root)) {
        const source = readFileSync(new URL(`${locale}/api/updater.md`, root), 'utf8');
        for (const contract of ['application/x-protobuf', 'UpdateState', 'signature_verification_failed',
            'container_managed', 'ready_to_restart']) {
            assert.ok(source.includes(contract), `${locale}: missing updater contract ${contract}`);
        }
        assert.doesNotMatch(source, /ConfirmUnverifiedUpdateRequest|confirm-unverified/, `${locale}: retired offline bypass`);
    }
});

test('chunked upload and notification references distinguish binary payloads from decoded examples', () => {
    const root = new URL('../content/docs/', import.meta.url);
    for (const locale of readdirSync(root)) {
        const storage = readFileSync(new URL(`${locale}/api/storage.md`, root), 'utf8');
        for (const contract of ['application/x-protobuf', 'ChunkedUploadInitRequest', 'ChunkedUploadInitResponse',
            'ChunkedUploadCompleteResponse', 'chunk_count', '204 No Content', 'signature_verification_failed',
            'GET /api/updater/status', './updater.md']) {
            assert.ok(storage.includes(contract), `${locale}: missing chunked upload contract ${contract}`);
        }
        assert.doesNotMatch(storage, /application\/x-protobuf`\s*\/\s*`application\/json/,
            `${locale}: retired JSON upload fallback`);
        const messages = readFileSync(new URL(`${locale}/api/messages.md`, root), 'utf8');
        assert.ok(messages.includes('application/x-protobuf'), `${locale}: notification MIME type`);
        assert.ok(messages.includes('SendNotificationRequest'), `${locale}: binary announcement schema`);
    }
});

test('package Basic examples use API tokens rather than account passwords', () => {
    const root = new URL('../content/docs/', import.meta.url);
    for (const locale of readdirSync(root)) {
        const index = readFileSync(new URL(`${locale}/api/README.md`, root), 'utf8');
        assert.ok(index.includes('Authorization: Basic <base64(user:api_token)>'), `${locale}: Basic token example`);
        assert.doesNotMatch(index, /password_or_token/, `${locale}: retired Basic password example`);
        for (const page of ['api/storage.md', 'api/npm.md', 'api/maven.md', 'guides/npm-registry.md']) {
            const source = readFileSync(new URL(`${locale}/${page}`, root), 'utf8');
            assert.ok(source.includes('Basic'), `${locale}:${page}: Basic boundary must be explicit`);
        }
    }
});

test('Maven and RPM references retain bounded content-admission contracts', () => {
    const root = new URL('../content/docs/', import.meta.url);
    for (const locale of readdirSync(root)) {
        const maven = readFileSync(new URL(`${locale}/api/maven.md`, root), 'utf8');
        for (const contract of ['ZIP', 'ZIP64', 'TAR', '512 MiB', '64 MiB', '16 MiB', '256', '`100000`', '`1000000`']) {
            assert.ok(maven.includes(contract), `${locale}: missing Maven bound ${contract}`);
        }
        const storage = readFileSync(new URL(`${locale}/api/storage.md`, root), 'utf8');
        for (const contract of ['CPIO', '070701', '070702', '07070X', 'TRAILER!!!', '8 GiB', '64 MiB']) {
            assert.ok(storage.includes(contract), `${locale}: missing RPM contract ${contract}`);
        }
    }
});

test('API convention rejects missing metadata and untyped examples', () => {
    assert.notDeepEqual(validateAPIMarkdown('# Title', 'missing.md'), []);
    const source = '---\ntitle: API\ndescription: Examples\ncategory: API\norder: 1\n---\n# Title\n```\nGET /api/status\n```';
    assert.match(validateAPIMarkdown(source, 'example.md').join('\n'), /needs a language/);
});

test('API convention checks matching fence lengths and supports tilde examples', () => {
    const metadata = '---\ntitle: API\ndescription: Examples\ncategory: API\norder: 1\n---\n# Title\n';
    for (const source of ['~~~http\nGET /api/status\n', '````http\nGET /api/status\n```\n']) {
        assert.match(validateAPIMarkdown(metadata + source, 'example.md').join('\n'), /unclosed code fence/);
    }
    for (const source of ['~~~http\nGET /api/status\n~~~\n', '````http\n```\n````\n']) {
        assert.deepEqual(validateAPIMarkdown(metadata + source, 'example.md'), []);
    }
});
