/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync,} from 'node:fs';
import {createRequire} from 'node:module';
import {dirname, join, resolve} from 'node:path';
import {fileURLToPath, pathToFileURL} from 'node:url';
import {spawnSync} from 'node:child_process';
import {rolldown} from 'rolldown';
import {bundleAsync} from 'lightningcss';
import {generateI18nCatalog} from './scripts/i18n-catalog.mjs';

const root = dirname(fileURLToPath(import.meta.url));
const outDir = join(root, 'dist');
const repoRoot = resolve(root, '../..');
const embeddedFrontendDir = join(repoRoot, 'internal', 'service', 'frontend', 'renop-html');
const protoFile = join(repoRoot, 'proto', 'api', 'v1', 'api.proto');
const protoOutDir = join(repoRoot, 'packages', 'renop-proto', 'js');
const protoOutFile = join(protoOutDir, 'api.js');
const i18nPackageRoot = join(repoRoot, 'packages', 'renop-i18n');
const i18nDir = join(i18nPackageRoot, 'js', 'i18n');
const i18nCatalogName = 'catalog.generated.js';
const i18nCatalogFile = join(i18nDir, i18nCatalogName);
const i18nReferenceLocale = 'en-US';
const maxInitialJavaScriptBytes = 2800 * 1024;
const maxAsyncJavaScriptBytes = 256 * 1024;

/**
 * Recursively collects file paths below a directory.
 *
 * @param {string} dir Directory to walk.
 * @param {string[]} acc Accumulator used by recursive calls.
 * @returns {string[]} Collected file paths.
 */
function walk(dir, acc = []) {
    if (!existsSync(dir)) return acc;
    for (const name of readdirSync(dir)) {
        const p = join(dir, name);
        if (statSync(p).isDirectory()) walk(p, acc);
        else acc.push(p);
    }
    return acc;
}

/**
 * Regenerates the browser-side protobuf static module.
 *
 * @returns {void}
 */
function generateProtobuf() {
    if (!existsSync(protoFile)) {
        throw new Error(`proto schema not found: ${protoFile}`);
    }
    mkdirSync(protoOutDir, {recursive: true});

    const pbjsBin = join(root, 'node_modules', 'protobufjs-cli', 'bin', 'pbjs');
    if (!existsSync(pbjsBin)) {
        throw new Error('protobufjs-cli not installed; run pnpm install in packages/renop-html');
    }

    console.log('Generating protobuf JS from', protoFile.replaceAll('\\', '/'));
    const require = createRequire(import.meta.url);
    const protobuf = require('protobufjs');
    const pbjs = require('protobufjs-cli/pbjs');
    const complete = new protobuf.Root();
    complete.resolvePath = (origin, target) => {
        const dir = join(repoRoot, 'proto');
        if (target.startsWith(dir)) return target;
        return join(dir, target);
    };
    complete.loadSync(protoFile, {keepCase: true});
    complete.resolveAll();
    const include = (name, selected) => {
        if (selected.has(name)) return;
        selected.add(name);
        const type = complete.lookupType(`renop.api.v1.${name}`);
        for (const field of type.fieldsArray) {
            if (field.resolvedType instanceof protobuf.Type) {
                include(field.resolvedType.name, selected);
            }
        }
    };
    for (const [indexFile, file, rootName] of [
        ['index.js', protoOutFile, 'renop_api'],
        ['traffic-index.js', join(protoOutDir, 'traffic.js'), 'renop_traffic'],
        ['security-index.js', join(protoOutDir, 'security.js'), 'renop_security'],
        ['oauth-server-index.js', join(protoOutDir, 'oauth-server.js'), 'renop_oauth_server'],
        ['updates-index.js', join(protoOutDir, 'updates.js'), 'renop_updates'],
    ]) {
        const retained = new Set();
        const exports = readFileSync(join(protoOutDir, indexFile), 'utf8').matchAll(/export const \w+ = (?:v1|messages)\.(\w+);/g);
        for (const match of exports) include(match[1], retained);
        const selected = protobuf.Root.fromJSON(complete.toJSON());
        const namespace = selected.lookup('renop.api.v1');
        for (const type of [...namespace.nestedArray]) if (!retained.has(type.name)) namespace.remove(type);
        selected.resolveAll();
        let generated, generationError;
        pbjs.generate(selected, {
                target: 'static-module', wrap: 'es6', root: rootName, keepCase: true,
                create: false, verify: false, delimited: false, typeurl: false, comments: false, service: false
            },
            (error, output) => {
                generationError = error;
                generated = output;
            });
        if (generationError) throw generationError;
        if (typeof generated !== 'string') throw new Error('protobuf generation did not complete');
        const existing = existsSync(file) ? readFileSync(file, 'utf8').replaceAll('\r\n', '\n') : '';
        if (!existsSync(file) || existing !== generated.replaceAll('\r\n', '\n')) {
            try {
                writeFileSync(file, generated);
            } catch (writeErr) {
                if (!existsSync(file)) throw writeErr;
                console.warn(`[WARN] Could not update ${file} due to filesystem permissions; proceeding with existing.`);
            }
        }
    }
    if (!existsSync(protoOutFile)) {
        throw new Error('pbjs did not produce packages/renop-proto/js/api.js');
    }
}

/** Generate HTTP content-coding sidecars with the host Go toolchain. */
function precompressAssets() {
    const host = spawnSync('go', ['env', 'GOHOSTOS', 'GOHOSTARCH'], {
        cwd: repoRoot,
        encoding: 'utf8',
    });
    const [goos, goarch] = String(host.stdout || '').trim().split(/\r?\n/);
    if (host.status !== 0 || !goos || !goarch) {
        throw new Error(`go env failed with exit code ${host.status ?? 'unknown'}`);
    }
    const env = {...process.env, GOOS: goos, GOARCH: goarch};
    delete env.GOAMD64;
    const result = spawnSync('go', ['run', './cmd/renop-precompress', '-root', outDir], {
        cwd: repoRoot,
        env,
        stdio: 'inherit',
    });
    if (result.status !== 0) {
        throw new Error(`frontend precompression failed with exit code ${result.status ?? 'unknown'}`);
    }
}

/** @param {string} path Built asset path. */
function isPrecompressedAsset(path) {
    return ['.br', '.gz', '.zst', '.deflate'].some(suffix => path.endsWith(suffix));
}

/** Removes temporary embedded files and copies compiled assets into internal/service/frontend/renop-html. */
function syncEmbeddedFrontendAssets() {
    if (existsSync(embeddedFrontendDir)) {
        try {
            rmSync(embeddedFrontendDir, {recursive: true, force: true});
        } catch {
        }
    }
    mkdirSync(embeddedFrontendDir, {recursive: true});
    cpSync(join(root, 'index.html'), join(embeddedFrontendDir, 'index.html'));
    cpSync(join(root, 'svg'), join(embeddedFrontendDir, 'svg'), {recursive: true});
    cpSync(outDir, join(embeddedFrontendDir, 'dist'), {recursive: true});
}

const protoOnly = process.argv.includes('--proto-only');
if (protoOnly) {
    generateProtobuf();
    process.exit(0);
}
const i18nOnly = process.argv.includes('--i18n-only');

const localeAssets = await generateI18nCatalog({
    i18nDir,
    catalogFile: i18nCatalogFile,
    referenceLocale: i18nReferenceLocale,
    catalogName: i18nCatalogName,
    sourceRoots: [join(root, 'js'), join(root, 'index.html'), join(i18nPackageRoot, 'js', 'i18n.js')],
});
if (i18nOnly) {
    console.log('Frontend i18n sources are complete.');
    process.exit(0);
}
generateProtobuf();
if (protoOnly) {
    console.log('Frontend generated sources are up to date.');
    process.exit(0);
}

const actionsTool = process.env.RENOP_ACTIONS_TOOL;
const mailData = spawnSync(actionsTool || 'go', actionsTool
    ? ['-step', 'disposable-domains']
    : ['run', './cmd/renop-actions', '-step', 'disposable-domains'], {
    cwd: repoRoot, stdio: 'inherit', windowsHide: true,
});
if (mailData.error) throw mailData.error;
if (mailData.status !== 0) throw new Error(`mail data generation failed with exit code ${mailData.status ?? 'unknown'}`);

if (existsSync(outDir)) {
    try {
        rmSync(outDir, {recursive: true, force: true});
    } catch {
    }
}
mkdirSync(outDir, {recursive: true});
for (const [path, bytes] of localeAssets) {
    const file = join(outDir, path);
    mkdirSync(dirname(file), {recursive: true});
    writeFileSync(file, bytes);
}

const configUrl = pathToFileURL(join(root, 'rolldown.config.mjs')).href;
const {default: rolldownConfig} = await import(configUrl);
const build = await rolldown(rolldownConfig);
try {
    await build.write(rolldownConfig.output);
} finally {
    await build.close();
}

const mainJs = join(outDir, 'js', 'main.js');
if (!existsSync(mainJs)) {
    console.error('missing dist/js/main.js after Rolldown build');
    process.exit(1);
}
const mainJsBytes = statSync(mainJs).size;
if (mainJsBytes > maxInitialJavaScriptBytes) {
    throw new Error(`dist/js/main.js exceeds ${maxInitialJavaScriptBytes} bytes: ${mainJsBytes}`);
}
for (const file of readdirSync(join(outDir, 'js')).filter(name => name.startsWith('app-') && name.endsWith('.js'))) {
    const bytes = statSync(join(outDir, 'js', file)).size;
    if (bytes > maxInitialJavaScriptBytes) throw new Error(`${file} exceeds ${maxInitialJavaScriptBytes} bytes: ${bytes}`);
}
for (const file of walk(join(outDir, 'js', 'chunks'))) {
    if (!file.endsWith('.js')) continue;
    const bytes = statSync(file).size;
    if (bytes > maxAsyncJavaScriptBytes) {
        throw new Error(`${file.slice(outDir.length + 1)} exceeds ${maxAsyncJavaScriptBytes} bytes: ${bytes}`);
    }
}

const styleEntry = join(root, 'css', 'style.css');
const cssDir = join(outDir, 'css');
mkdirSync(cssDir, {recursive: true});

const {code, warnings} = await bundleAsync({
    filename: styleEntry,
    minify: true,
    resolver: {
        resolve(specifier, originatingFile) {
            if (specifier.startsWith('@renop/ui/')) {
                return join(repoRoot, 'packages/renop-ui', specifier.slice('@renop/ui/'.length));
            }
            return resolve(dirname(originatingFile), specifier);
        },
    },
});

if (warnings && warnings.length) {
    for (const w of warnings) {
        console.warn('CSS warning:', w.message);
    }
}

writeFileSync(join(cssDir, 'style.css'), code);

precompressAssets();
syncEmbeddedFrontendAssets();
const all = walk(outDir);
const sourceAssets = all.filter(file => !isPrecompressedAsset(file));
console.log(`Frontend build OK (${sourceAssets.length} files, ${all.length - sourceAssets.length} precompressed variants):`);
for (const f of sourceAssets) {
    console.log('  ' + f.slice(outDir.length + 1).replaceAll('\\', '/'));
}
