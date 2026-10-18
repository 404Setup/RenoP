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
import {createServer} from 'node:http';
import {spawn} from 'node:child_process';
import {fileURLToPath} from 'node:url';
import test from 'node:test';
import {loopbackTestEnvironment} from './loopback-env.mjs';

test('container publication reserves missing images and checks the existing token grant', async () => {
    let exists = false, mode = 'ok';
    const requests = [];
    const server = createServer(async (request, response) => {
        assert.equal(request.headers.authorization, 'Bearer fixture-token');
        let body = '';
        for await (const chunk of request) body += chunk;
        requests.push([request.method, request.url]);
        response.setHeader('Content-Type', 'application/json');
        if (request.url.startsWith('/v2/token?')) {
            const claims = {
                sub: 'publisher',
                access: [{
                    type: 'repository',
                    name: 'oci/renop',
                    actions: mode === 'denied' ? ['pull'] : ['pull', 'push']
                }]
            };
            response.end(JSON.stringify({token: 'header.' + Buffer.from(JSON.stringify(claims)).toString('base64url') + '.signature'}));
        } else if (request.method === 'POST') {
            assert.deepEqual(JSON.parse(body), {image: 'renop', private: false});
            exists = mode !== 'review';
            response.writeHead(mode === 'review' ? 202 : 201).end('{}');
        } else {
            response.writeHead(exists ? 200 : 404).end('{}');
        }
    });
    await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
    const run = () => new Promise((resolve, reject) => {
        const child = spawn('pwsh', ['-NoProfile', '-File', fileURLToPath(new URL('../../.github/scripts/prepare-container-publish.ps1', import.meta.url)),
            '-BaseUrl', `http://127.0.0.1:${server.address().port}`], {
            env: loopbackTestEnvironment({
                GITHUB_OUTPUT: '',
                RENOP_PUBLISH_TOKEN: 'fixture-token',
                HTTP_PROXY: 'http://127.0.0.1:1'
            }), timeout: 30000,
        });
        let output = '';
        child.stdout.on('data', value => {
            output += value;
        });
        child.stderr.on('data', value => {
            output += value;
        });
        child.on('error', reject);
        child.on('close', code => resolve({code, output}));
    });
    try {
        const result = await run();
        assert.equal(result.code, 0, result.output);
        assert.equal(requests.filter(([method]) => method === 'POST').length, 1);
        assert.ok(!result.output.includes('fixture-token'));
        assert.ok(requests.every(([, path]) => !path.startsWith('/api/auth/')));
        requests.length = 0;
        assert.equal((await run()).code, 0);
        assert.ok(requests.every(([method]) => method === 'GET'));
        mode = 'denied';
        assert.notEqual((await run()).code, 0);
        mode = 'review';
        exists = false;
        assert.notEqual((await run()).code, 0);
    } finally {
        await new Promise(resolve => server.close(resolve));
    }
});
