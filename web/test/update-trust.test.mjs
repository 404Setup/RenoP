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
import {createHash, X509Certificate} from 'node:crypto';
import {mkdtempSync, readFileSync, rmSync, writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {dirname, join, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import {spawnSync} from 'node:child_process';
import {brotliCompressSync} from 'node:zlib';
import {Worker} from 'node:worker_threads';
import {unzipSync, zipSync} from 'fflate';
import {readBoundedUpdateResponse, verifyExecutableSignature} from '../js/lib/update-trust.ts';
import {executableFromUpdateZip} from '../js/lib/update-zip.ts';

function buildAndSignFixtures(context, alg = 'ecdsa', days = '30') {
    const repositoryRoot = fileURLToPath(new URL('../..', import.meta.url));
    const directory = mkdtempSync(join(tmpdir(), 'renop-apksign-interop-'));
    context.after(() => {
        assert.equal(dirname(directory), resolve(tmpdir()));
        assert.match(directory.split(/[\\/]/).at(-1), /^renop-apksign-interop-/);
        rmSync(directory, {recursive: true, force: true});
    });
    const tool = join(directory, process.platform === 'win32' ? 'renop-sign.exe' : 'renop-sign');
    const build = spawnSync('go', ['build', '-p', '1', '-o', tool, './cmd/renop-sign'], {
        cwd: repositoryRoot,
        encoding: 'utf8',
        timeout: 120000,
        windowsHide: true,
    });
    assert.equal(build.status, 0, build.error?.message || build.stdout + build.stderr);
    const run = args => {
        const result = spawnSync(tool, args, {
            cwd: directory,
            encoding: 'utf8',
            timeout: 30000,
            windowsHide: true,
        });
        assert.equal(result.status, 0, result.error?.message || result.stdout + result.stderr);
    };

    const keyPath = join(directory, 'signing.key.pem');
    const certPath = join(directory, 'signing.cert.pem');
    run(['keygen', '-key', keyPath, '-cert', certPath, '-alg', alg, '-days', days]);
    const certPEM = readFileSync(certPath, 'utf8');
    const cert = new X509Certificate(certPEM);
    const fingerprint = createHash('sha256').update(cert.raw).digest('hex');

    const unsigned = Buffer.from('RenoP embedded APK v2 signed executable fixture');
    const binPath = join(directory, 'renop');
    writeFileSync(binPath, unsigned);
    run(['sign', '-in', binPath, '-key', keyPath, '-cert', certPath]);
    const signed = new Uint8Array(readFileSync(binPath));
    const compressed = new Uint8Array(brotliCompressSync(signed));
    return {directory, run, keyPath, certPath, fingerprint, unsigned, signed, compressed};
}

test('browser APK v2 verifier accepts Go renop-sign outputs across algorithms and rejects tampering', async context => {
    const {directory, run, keyPath, certPath, fingerprint, unsigned, signed} = buildAndSignFixtures(context, 'ecdsa');
    const verified = await verifyExecutableSignature(signed, {certFingerprints: fingerprint});
    assert.equal(verified.fingerprint, fingerprint);
    assert.equal(verified.payloadSize, unsigned.length);

    // Other algorithms (ed25519, p384, rsa) also interoperate with WebCrypto verifier.
    for (const alg of ['ed25519', 'p384', 'rsa']) {
        const k = join(directory, `${alg}.key.pem`);
        const c = join(directory, `${alg}.cert.pem`);
        const b = join(directory, `renop-${alg}`);
        run(['keygen', '-key', k, '-cert', c, '-alg', alg, '-days', '10']);
        writeFileSync(b, unsigned);
        run(['sign', '-in', b, '-key', k, '-cert', c]);
        const bytes = new Uint8Array(readFileSync(b));
        const res = await verifyExecutableSignature(bytes, {certFingerprints: ''});
        assert.equal(res.payloadSize, unsigned.length);
    }

    await assert.rejects(() => verifyExecutableSignature(new Uint8Array(unsigned), {certFingerprints: ''}), /signature_not_signed/);
    await assert.rejects(() => verifyExecutableSignature(signed, {certFingerprints: 'a'.repeat(64)}), /signature_mismatch/);
    await assert.rejects(() => verifyExecutableSignature(signed, {certFingerprints: fingerprint}, verified.notAfter + 1000), /signature_expired/);
    await assert.rejects(() => verifyExecutableSignature(signed, {certFingerprints: fingerprint}, verified.notBefore - 1000), /signature_expired/);

    const tampered = signed.slice();
    tampered[0] ^= 0xff;
    await assert.rejects(() => verifyExecutableSignature(tampered, {certFingerprints: fingerprint}), /signature_unverified/);
});

test('evidence reads reject missing, oversized, truncated and unsuccessful responses', async () => {
    assert.deepEqual(await readBoundedUpdateResponse(new Response(new Uint8Array([1, 2])), 2), new Uint8Array([1, 2]));
    for (const response of [new Response(null, {status: 404}), new Response(null), new Response(new Uint8Array(3)),
        new Response(new Uint8Array([1]), {headers: {'content-length': '3'}})]) {
        await assert.rejects(() => readBoundedUpdateResponse(response, 2));
    }
});

test('signed legacy ZIP extraction remains bounded and rejects ambiguous executables', () => {
    const executable = Buffer.from('RenoP zip fixture');
    const direct = zipSync({renop: executable, LICENSE: Buffer.from('license')});
    assert.deepEqual(Buffer.from(executableFromUpdateZip(direct, 'renop', 'linux', 'amd64v3')), executable);
    const nested = zipSync({'renop-fixture-linux-amd64v3.zip': direct});
    assert.deepEqual(Buffer.from(executableFromUpdateZip(nested, 'renop', 'linux', 'amd64v3')), executable);
    for (const invalid of [
        zipSync({'../renop': executable}), zipSync({'renop': executable, 'duplicate/renop': executable}),
        zipSync({'renop-fixture-linux-arm64.zip': direct}), zipSync({'README.md': Buffer.from('missing program')}),
    ]) assert.throws(() => executableFromUpdateZip(invalid, 'renop', 'linux', 'amd64v3'));
});

test('actual package worker verifies embedded executable signatures for raw, converted and legacy downloads', async context => {
    const {fingerprint, unsigned, signed, compressed} = buildAndSignFixtures(context, 'ecdsa');
    const trust = {certFingerprints: fingerprint};
    const runWorker = job => new Promise((resolve, reject) => {
        const worker = new Worker(new URL('./update-worker-harness.mjs', import.meta.url), {
            workerData: {
                trust,
                responses: {
                    '/assets/release/LICENSE': Buffer.from('license'),
                    '/assets/release/README.md': Buffer.from('readme'),
                    '/assets/release/license.zip': zipSync({'licenses/fixture.txt': Buffer.from('dependency license')}),
                },
            },
        });
        const timeout = setTimeout(() => {
            worker.terminate();
            reject(new Error('worker timed out'));
        }, 30000);
        worker.on('error', error => {
            clearTimeout(timeout);
            worker.terminate();
            reject(error);
        });
        worker.on('message', response => {
            if (response.type === 'ready') {
                worker.postMessage({
                    type: 'verify',
                    jobId: 'fixture',
                    data: compressed.buffer.slice(0),
                    expectedSize: signed.length,
                    executableName: 'renop',
                    os: 'linux',
                    arch: 'amd64v3',
                    ...job,
                });
            } else {
                clearTimeout(timeout);
                worker.terminate();
                resolve(response);
            }
        });
    });

    const raw = await runWorker({});
    assert.equal(raw.type, 'verified');
    assert.deepEqual(new Uint8Array(raw.data), compressed);

    const converted = await runWorker({type: 'convert'});
    assert.equal(converted.type, 'converted');
    const files = unzipSync(new Uint8Array(converted.data));
    assert.deepEqual(new Uint8Array(files.renop), signed);
    assert.equal(files['renop-signature.pb'], undefined);

    const legacy = zipSync({renop: signed, LICENSE: Buffer.from('license')});
    const legacyResult = await runWorker({type: 'verify-zip', data: legacy.buffer, expectedSize: 0});
    assert.equal(legacyResult.type, 'verified');
    assert.deepEqual(new Uint8Array(legacyResult.data), legacy);

    const unsignedZip = zipSync({renop: unsigned, LICENSE: Buffer.from('license')});
    const rejected = await runWorker({type: 'verify-zip', data: unsignedZip.buffer, expectedSize: 0});
    assert.equal(rejected.type, 'error');
    assert.equal(rejected.error, 'signature_not_signed');
    assert.equal(rejected.data, undefined);
});
