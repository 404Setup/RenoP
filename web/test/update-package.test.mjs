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
import {loopbackTestEnvironment} from './loopback-env.mjs';
import assert from 'node:assert/strict';
import {mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {createHash} from 'node:crypto';
import {createServer} from 'node:http';
import {dirname, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import {brotliCompressSync} from 'node:zlib';
import {spawn, spawnSync} from 'node:child_process';
import {unzipSync} from 'fflate';
import {FileDetails, UpdateInfo} from '@renop/proto';

import {chooseUpdateDownloadWorkers, isBrotliUpdateTarget, legacyZipFilename,} from '../js/lib/update-package.ts';
import {brotliExecutableToZip} from '../js/lib/brotli-zip.ts';

test('Brotli update targets are recognized from metadata or extension', () => {
    assert.equal(isBrotliUpdateTarget({file: 'renop-linux-amd64.br'}), true);
    assert.equal(isBrotliUpdateTarget({file: 'package.bin', format: 'brotli'}), true);
    assert.equal(isBrotliUpdateTarget({file: 'legacy.zip'}), false);
    assert.equal(legacyZipFilename('renop-v2-windows-amd64.br'), 'renop-v2-windows-amd64.zip');
});

test('download worker scheduling stays within CPU, memory, and four-worker bounds', () => {
    assert.equal(chooseUpdateDownloadWorkers(1 << 20, 16, 16), 1);
    assert.equal(chooseUpdateDownloadWorkers(20 << 20, 16, 16), 3);
    assert.equal(chooseUpdateDownloadWorkers(200 << 20, 16, 16), 4);
    assert.equal(chooseUpdateDownloadWorkers(200 << 20, 2, 16), 1);
    assert.equal(chooseUpdateDownloadWorkers(200 << 20, 16, 2), 1);
    assert.equal(chooseUpdateDownloadWorkers(200 << 20, 16, 4), 2);
});

test('pure JS Brotli conversion produces a standard executable ZIP', () => {
    const executable = Buffer.from('RenoP executable fixture\n'.repeat(1024));
    const compressed = new Uint8Array(brotliCompressSync(executable));
    const license = Buffer.from('license fixture');
    const zip = brotliExecutableToZip(compressed, 'renop', executable.length, {LICENSE: license});
    const entries = unzipSync(zip);
    assert.deepEqual(Object.keys(entries).sort(), ['LICENSE', 'renop']);
    assert.deepEqual(Buffer.from(entries.renop), executable);
    assert.deepEqual(Buffer.from(entries.LICENSE), license);
    assert.throws(() => brotliExecutableToZip(compressed, 'renop', executable.length + 1), /uncompressed_size_mismatch/);
});

test('release tooling decouples bounded compilation from raw Brotli packaging', () => {
    const repositoryRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)));
    const build = readFileSync(resolve(repositoryRoot, 'pkg/automation/builder/builder.go'), 'utf8');
    const targetWorker = readFileSync(resolve(repositoryRoot, 'scripts/build-target.ps1'), 'utf8');
    const compressionWorker = readFileSync(resolve(repositoryRoot, 'scripts/compress-target.ps1'), 'utf8');
    const actionsWorker = readFileSync(resolve(repositoryRoot, 'cmd/renop-actions/build_workers.go'), 'utf8');
    const publishLauncher = readFileSync(resolve(repositoryRoot, '.github/scripts/publish-update.ps1'), 'utf8');
    const publish = readFileSync(resolve(repositoryRoot, 'pkg/automation/releasepublish/publish.go'), 'utf8');
    const workflow = readFileSync(resolve(repositoryRoot, '.github/workflows/build.yml'), 'utf8');
    assert.match(build, /compileSem := make\(chan struct\{\}, opts\.BuildConcurrency\)/);
    assert.match(build, /compressSem := make\(chan struct\{\}, opts\.CompressionConcurrency\)/);
    assert.match(build, /compressBrotliFile\(j\.BinaryPath, j\.ArchivePath, 11\)/);
    assert.match(targetWorker, /go run \.\/cmd\/renop-actions -step build-target -spec-path \$spec/);
    assert.doesNotMatch(targetWorker, /brotli|quality 11/i);
    assert.match(compressionWorker, /go run \.\/cmd\/renop-actions -step compress-target -spec-path \$spec/);
    assert.match(actionsWorker, /exec\.Command\("go", "build", "-ldflags", spec\.Ldflags, "-o", spec\.BinaryPath, "\."\)/);
    assert.match(actionsWorker, /compressExecutableBrotliWithHash\(spec\.BinaryPath, spec\.ArchivePath, 11\)/);
    assert.match(actionsWorker, /io\.MultiWriter\(temporary, hasher\)/);
    assert.match(build, /version\.PreviousCommit=/);
    assert.doesNotMatch(build, /Compress-Archive/);
    assert.match(publishLauncher, /-step', 'publish-update'/);
    assert.match(publish, /strings\.HasSuffix\(entry\.Name\(\), "\.br"\)/);
    assert.match(publish, /application\/x-brotli/);
    assert.match(publish, /previous_commit/);
    assert.match(workflow, /dist\/\*\.br/);
    assert.match(workflow, /^\s+license\.zip$/m);
    assert.doesNotMatch(publishLauncher, /README\.md|THIRD_PARTY_NOTICES\.md|LICENSE/);
    assert.doesNotMatch(publish.slice(publish.indexOf("package releasepublish")), /README\.md|THIRD_PARTY_NOTICES\.md|LICENSE/);
    assert.match(workflow, /previous_commit/);
    assert.match(publish, /const nightlyPackageRetention = 1/);
    assert.match(publish, /GetNightlyReleases\("", currentRelease, existingReleases\)/);
});

test('Actions matrices compile every target before packaging and assemble only a complete verified payload', () => {
    const repositoryRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)));
    const workflow = readFileSync(resolve(repositoryRoot, '.github/workflows/build.yml'), 'utf8');
    const compile = workflow.slice(workflow.indexOf('  build:'), workflow.indexOf('  package:'));
    const packaging = workflow.slice(workflow.indexOf('  package:'), workflow.indexOf('  assemble:'));
    assert.match(compile, /needs: \[\s*metadata,\s*prepare\s*\]/);
    assert.match(packaging, /needs: \[\s*metadata,\s*build\s*\]/);
    for (const job of [compile, packaging]) {
        assert.match(job, /fail-fast: false/);
        assert.match(job, /include: \$\{\{ fromJSON\(needs.metadata.outputs.targets\) \}\}/);
        assert.doesNotMatch(job, /max-parallel:|continue-on-error:/);
    }
    assert.match(compile, /-Target \$env:BUILD_TARGET -SkipPreparation -nb/);
    assert.match(workflow, /needs: \[\s*metadata,\s*assemble\s*\]/);
    assert.doesNotMatch(workflow, /pattern: ['"]\*['"]/);
    const directory = mkdtempSync(resolve(tmpdir(), 'renop-matrix-test-'));
    try {
        const matrix = spawnSync('pwsh', ['-NoProfile', '-Command',
                '(Import-PowerShellDataFile ./scripts/build-targets.psd1).Targets | ConvertTo-Json -Compress'],
            {cwd: repositoryRoot, encoding: 'utf8'});
        assert.equal(matrix.status, 0, matrix.stderr);
        const targets = JSON.parse(matrix.stdout);
        assert.equal(targets.length, 29);
        assert.equal(new Set(targets.map(t => t.GOOS + '/' + t.GOARCH)).size, targets.length);
        const packages = resolve(directory, 'packages');
        mkdirSync(packages);
        const raw = Buffer.from('executable fixture'), compressed = brotliCompressSync(raw);
        for (const target of targets) {
            const {GOOS: os, GOARCH: arch} = target;
            const file = `renop-fixture-${os}-${arch}.br`;
            writeFileSync(resolve(packages, file), compressed);
            writeFileSync(resolve(packages, `${os}-${arch}.json`), JSON.stringify({
                os, arch, file,
                sha256: createHash('sha256').update(compressed).digest('hex'), size: compressed.length,
                uncompressed_size: raw.length, format: 'brotli', executable: os === 'windows' ? 'renop.exe' : 'renop'
            }));
        }
        const actionsTool = resolve(directory, process.platform === 'win32' ? 'renop-actions.exe' : 'renop-actions');
        const buildActions = spawnSync('go', ['build', '-p', '1', '-o', actionsTool, './cmd/renop-actions'], {
            cwd: repositoryRoot, encoding: 'utf8', timeout: 120_000,
        });
        assert.equal(buildActions.status, 0, buildActions.error?.message || buildActions.stdout + buildActions.stderr);
        const run = name => spawnSync(actionsTool, ['-step', 'assemble',
            '-PackageDir', packages, '-DistDir', resolve(directory, name), '-Version', 'fixture',
            '-Development', 'true', '-Commit', 'a'.repeat(40)], {
            cwd: repositoryRoot,
            encoding: 'utf8',
            timeout: 30_000
        });
        const success = run('complete');
        assert.equal(success.status, 0, success.stdout + success.stderr);
        const manifest = JSON.parse(readFileSync(resolve(directory, 'complete/manifest.json'), 'utf8').replace(/^\uFEFF/, ''));
        assert.equal(manifest.targets.length, targets.length);
        assert.equal(manifest.commit, 'a'.repeat(40));
        assert.equal(manifest.development, true);
        assert.deepEqual(manifest.targets.map(t => t.os + '/' + t.arch), targets.map(t => t.GOOS + '/' + t.GOARCH));
        const payload = spawnSync(actionsTool, ['-step', 'validate-payload',
            '-DistDir', resolve(directory, 'complete')], {cwd: repositoryRoot, encoding: 'utf8'});
        assert.equal(payload.status, 0, payload.stdout + payload.stderr);
        const target = targets[0];
        writeFileSync(resolve(packages, `renop-fixture-${target.GOOS}-${target.GOARCH}.br`), Buffer.alloc(compressed.length));
        const corrupted = run('corrupt');
        assert.notEqual(corrupted.status, 0);
        assert.match(corrupted.stderr, /hash or size mismatch/);
        rmSync(resolve(packages, `${target.GOOS}-${target.GOARCH}.json`));
        const missing = run('missing');
        assert.notEqual(missing.status, 0);
        assert.match(missing.stderr, /Expected exactly 29/);
    } finally {
        assert.equal(dirname(directory), resolve(tmpdir()));
        assert.match(directory.split(/[\\/]/).at(-1), /^renop-matrix-test-/);
        rmSync(directory, {recursive: true, force: true});
    }
});

test('publishing cleans actual SHA directories, recovers orphans, and verifies deletion', async () => {
    const repositoryRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)));
    const directory = mkdtempSync(resolve(tmpdir(), 'renop-publish-test-'));
    const requests = [], commits = [];
    let mode = 'success', published, deleteCount = 0;
    let directories = [];
    const indexTool = resolve(directory, process.platform === 'win32' ? 'release-index.exe' : 'release-index');
    const git = (...args) => {
        const result = spawnSync('git', args, {cwd: directory, encoding: 'utf8'});
        assert.equal(result.status, 0, result.stderr);
        return result.stdout.trim();
    };
    const server = createServer(async (request, response) => {
        const chunks = [];
        for await (const chunk of request) chunks.push(chunk);
        const bodyBuffer = Buffer.concat(chunks);
        const body = bodyBuffer.toString('utf8');
        requests.push([request.method, request.url]);
        if (request.method === 'GET' && request.url.startsWith('/api/repositories/details/')) {
            if (mode === 'inventory-failure') {
                response.writeHead(503).end();
                return;
            }
            response.writeHead(200, {'Content-Type': 'application/x-protobuf'});
            response.end(FileDetails.encode({
                type: 'DIRECTORY', name: 'nightly', files:
                    directories.map(name => ({type: 'DIRECTORY', name}))
            }).finish());
        } else if (request.method === 'GET') {
            response.writeHead(mode === 'read-failure' ? 503 : 200, {'Content-Type': 'application/json'});
            response.end(JSON.stringify({
                releases: [
                    {version: 'unknown', commit: 'a'.repeat(40)},
                    ...commits.map(commit => ({commit, version: commit.slice(0, 7)})),
                ]
            }));
        } else if (request.method === 'PUT') {
            if (request.url.endsWith('/info.pb')) {
                published = UpdateInfo.toObject(UpdateInfo.decode(bodyBuffer), {defaults: true});
            } else if (request.url.endsWith('/info.json')) {
                published = JSON.parse(body);
            }
            response.writeHead(mode === 'upload-failure' ? 500 : 201).end();
        } else {
            assert.equal(request.method, 'DELETE');
            const name = request.url.split('/').at(-1);
            const code = mode === 'delete-failure' ? 403 : (++deleteCount <= 2 ? 404 : 204);
            if (code !== 403 && mode !== 'false-success') directories = directories.filter(value => value !== name);
            response.writeHead(code).end();
        }
    });
    try {
        const build = spawnSync('go', ['build', '-p', '1', '-o', indexTool, './cmd/renop-actions'], {
            cwd: repositoryRoot, encoding: 'utf8', timeout: 120_000,
        });
        assert.equal(build.status, 0, build.error?.message || build.stdout + build.stderr);
        git('init', '--quiet');
        git('config', 'core.abbrev', '7');
        for (let i = 0; i < 8; i++) {
            git('-c', 'user.name=Test', '-c', 'user.email=test@example.invalid', '-c', 'commit.gpgsign=false',
                'commit', '--quiet', '--allow-empty', '-m', `run: create nightly - fix: published ${i}`);
            commits.push(git('rev-parse', 'HEAD'));
        }
        mkdirSync(resolve(directory, 'dist'));
        writeFileSync(resolve(directory, 'dist/renop-test-linux-amd64.br'), brotliCompressSync(Buffer.from('fixture')));
        await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
        const run = () => new Promise((resolve, reject) => {
            const child = spawn('pwsh', ['-NoProfile', '-File', `${repositoryRoot}/.github/scripts/publish-update.ps1`,
                    '-Channel', 'nightly', '-IndexTool', indexTool, '-DistDir', `${directory}/dist`, '-Version', commits.at(-1).slice(0, 7),
                    '-Commit', commits.at(-1), '-Changelog', 'fixture', '-BaseUrl', `http://127.0.0.1:${server.address().port}`, '-Force'],
                {
                    cwd: directory,
                    env: loopbackTestEnvironment({
                        RENOP_PUBLISH_TOKEN: 'isolated-test-token',
                        HTTP_PROXY: 'http://127.0.0.1:1'
                    }),
                    timeout: 30_000
                });
            let output = '';
            child.stdout.on('data', chunk => {
                output += chunk;
            });
            child.stderr.on('data', chunk => {
                output += chunk;
            });
            child.on('error', reject);
            child.on('close', code => resolve({code, output}));
        });
        // Metadata retains seven-character aliases, while actual upload directories use eight.
        directories = commits.map(commit => commit.slice(0, 8)).concat('deadbeef');
        const success = await run();
        assert.equal(success.code, 0, success.output);
        assert.ok(requests.some(([method, path]) => method === 'PUT' && path.endsWith('.br')));
        assert.ok(!requests.some(([method, path]) => method === 'PUT' && path.endsWith('.br.sig')));
        assert.equal(published.releases[0].commit, commits.at(-1));
        const obsolete = commits.toReversed().slice(1, 8).map(commit => `/update/renop/nightly/${commit.slice(0, 8)}`);
        assert.deepEqual(requests.filter(([method]) => method === 'DELETE').map(([, path]) => path), obsolete);
        const firstDelete = requests.findIndex(([method]) => method === 'DELETE');
        assert.ok(firstDelete > requests.findIndex(([method, path]) => method === 'PUT' && (path.endsWith('/info.pb') || path.endsWith('/info.json'))));
        // A second publication must rediscover the orphan that was never in info.json.
        requests.length = 0;
        const resumed = await run();
        assert.equal(resumed.code, 0, resumed.output);
        assert.ok(requests.some(([method, path]) => method === 'DELETE' && path.endsWith('/deadbeef')));
        assert.deepEqual(directories.sort(), commits.slice(-1).map(commit => commit.slice(0, 8)).sort());
        for (const failure of ['read-failure', 'inventory-failure', 'upload-failure', 'delete-failure', 'false-success']) {
            mode = failure;
            requests.length = 0;
            directories = commits.map(commit => commit.slice(0, 8));
            const result = await run();
            assert.notEqual(result.code, 0, `${failure} must fail the workflow`);
            if (!['delete-failure', 'false-success'].includes(failure)) assert.ok(!requests.some(([method]) => method === 'DELETE'));
            if (failure === 'read-failure') assert.ok(!requests.some(([method]) => method === 'PUT'));
        }
    } finally {
        await new Promise(resolve => server.close(resolve));
        assert.equal(dirname(directory), resolve(tmpdir()));
        assert.match(directory.split(/[\\/]/).at(-1), /^renop-publish-test-/);
        rmSync(directory, {recursive: true, force: true});
    }
});

test('Go protobuf generation includes API and durable session schemas', () => {
    const repositoryRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)));
    const build = readFileSync(resolve(repositoryRoot, 'pkg/automation/builder/builder.go'), 'utf8');
    for (const path of [
        'api.proto',
        'session.proto',
        'pkg/pb/api.pb.go',
        'pkg/pb/session.pb.go',
    ]) assert.ok(build.includes(path), `builder.go is missing ${path}`);
});

test('nightly metadata rebuilds targets and missing releases in Git order', () => {
    const repositoryRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)));
    const result = spawnSync('pwsh', ['-NoProfile', '-File', '.github/scripts/test-nightly-info.ps1'], {
        cwd: repositoryRoot, encoding: 'utf8', timeout: 120_000,
    });
    assert.equal(result.status, 0, result.error?.message || result.stdout + result.stderr);
});
