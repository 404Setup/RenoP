/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {
    copyFileSync,
    existsSync,
    mkdirSync,
    readdirSync,
    readFileSync,
    rmSync,
    statSync,
    writeFileSync,
} from 'node:fs';
import {dirname, join, relative, resolve, sep} from 'node:path';
import {fileURLToPath, pathToFileURL} from 'node:url';
import {spawnSync} from 'node:child_process';
import {rolldown} from 'rolldown';
import {bundleAsync} from 'lightningcss';
import {generateI18nCatalog} from '../scripts/i18n-catalog.mjs';
import {validateAPIMarkdown} from './js/lib/api-markdown.ts';

const root = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(root, '..');
const outDir = process.env.RENOP_WEB_DIST_DIR ? resolve(process.env.RENOP_WEB_DIST_DIR) : join(root, 'dist');
const contentDocs = join(root, 'content', 'docs');

const KNOWN_LOCALES = new Set([
    'en-US', 'zh-Hans', 'zh-Hant',
    'ko-KR', 'ja-JP', 'de-DE', 'fr-FR', 'ru-RU', 'es-ES', 'pt-PT',
]);

function walk(dir, acc = []) {
    if (!existsSync(dir)) return acc;
    for (const name of readdirSync(dir)) {
        const p = join(dir, name);
        if (statSync(p).isDirectory()) walk(p, acc);
        else acc.push(p);
    }
    return acc;
}

function ensureDir(dir) {
    mkdirSync(dir, {recursive: true});
}

function copyDir(src, dest) {
    if (!existsSync(src)) return;
    ensureDir(dest);
    for (const name of readdirSync(src)) {
        const s = join(src, name);
        const d = join(dest, name);
        if (statSync(s).isDirectory()) copyDir(s, d);
        else {
            ensureDir(dirname(d));
            copyFileSync(s, d);
        }
    }
}

function parseFrontMatter(raw) {
    if (!raw.startsWith('---')) {
        return {meta: {}, body: raw};
    }
    const end = raw.indexOf('\n---', 3);
    if (end === -1) return {meta: {}, body: raw};
    const fm = raw.slice(3, end).trim();
    const body = raw.slice(end + 4).replace(/^\r?\n/, '');
    const meta = {};
    for (const line of fm.split(/\r?\n/)) {
        const m = line.match(/^([A-Za-z0-9_-]+)\s*:\s*(.*)$/);
        if (!m) continue;
        let val = m[2].trim();
        if ((val.startsWith('"') && val.endsWith('"')) || (val.startsWith("'") && val.endsWith("'"))) {
            val = val.slice(1, -1);
        }
        if (/^\d+$/.test(val)) val = Number(val);
        meta[m[1]] = val;
    }
    return {meta, body};
}

function titleFromMarkdown(body, fallback) {
    const m = body.match(/^#\s+(.+)$/m);
    return m ? m[1].trim() : fallback;
}

function humanize(name) {
    return name
        .replace(/[-_]/g, ' ')
        .replace(/\b\w/g, (c) => c.toUpperCase());
}

const categoryOrder = {
    'getting-started': 10,
    configuration: 20,
    guides: 30,
    deployment: 40,
    security: 50,
    api: 60,
    general: 90,
};

function buildLocaleBundle(docs) {
    docs.sort((a, b) => {
        const ca = categoryOrder[a.categorySlug] ?? 50;
        const cb = categoryOrder[b.categorySlug] ?? 50;
        if (ca !== cb) return ca - cb;
        if (a.categorySlug !== b.categorySlug) {
            return a.categorySlug.localeCompare(b.categorySlug);
        }
        if (a.order !== b.order) return a.order - b.order;
        return a.title.localeCompare(b.title);
    });

    const categories = [];
    const seen = new Map();
    for (const d of docs) {
        if (!seen.has(d.categorySlug)) {
            seen.set(d.categorySlug, {
                slug: d.categorySlug,
                name: d.category,
                docs: [],
            });
            categories.push(seen.get(d.categorySlug));
        }
        seen.get(d.categorySlug).docs.push(d);
    }
    return {docs, categories};
}

/**
 * content/docs/{locale}/{category}/file.md
 * slug is locale-relative: {category}/file
 */
function generateDocsIndex() {
    const files = walk(contentDocs).filter((f) => f.toLowerCase().endsWith('.md'));
    const byLocale = new Map();

    for (const file of files) {
        const rel = relative(contentDocs, file).replace(/\\/g, '/');
        const parts = rel.split('/');
        if (parts.length < 2) {
            console.warn('skip doc not under locale folder:', rel);
            continue;
        }

        const locale = parts[0];
        if (!KNOWN_LOCALES.has(locale)) {
            console.warn('skip unknown docs locale folder:', locale, rel);
            continue;
        }

        const rest = parts.slice(1);
        const raw = readFileSync(file, 'utf8');
        if (parts[1] === 'api') {
            const issues = validateAPIMarkdown(raw, rel);
            if (issues.length) throw new Error(issues.join('\n'));
        }
        const {meta, body} = parseFrontMatter(raw);
        const fileName = rest[rest.length - 1].replace(/\.md$/i, '');
        const categorySlug = rest.length > 1 ? rest[0] : 'general';
        const category =
            meta.category ||
            (rest.length > 1 ? humanize(rest[0]) : 'General');
        const slug = rest.join('/').replace(/\.md$/i, '');
        const title = meta.title || titleFromMarkdown(body, humanize(fileName));
        const order = typeof meta.order === 'number' ? meta.order : 100;
        const description = meta.description || '';

        if (!byLocale.has(locale)) byLocale.set(locale, []);
        byLocale.get(locale).push({
            slug,
            path: `docs/${rel}`,
            title,
            category,
            categorySlug,
            order,
            description,
            locale,
        });
    }

    const locales = {};
    for (const [locale, docs] of byLocale) {
        locales[locale] = buildLocaleBundle(docs);
    }

    const defaultLocale = locales['en-US'] ? 'en-US' : Object.keys(locales)[0] || 'en-US';
    const totalDocs = Object.values(locales).reduce((n, b) => n + b.docs.length, 0);

    return {
        defaultLocale,
        locales,
        generatedAt: new Date().toISOString(),
        _totalDocs: totalDocs,
    };
}

const localeAssets = await generateI18nCatalog({
    i18nDir: join(root, 'js/i18n'), catalogFile: join(root, 'js/i18n/catalog.generated.js'),
    sourceRoots: [join(root, 'js'), join(root, 'index.html')], flat: true,
});
if (process.argv.includes('--i18n-only')) process.exit(0);

if (existsSync(outDir)) {
    try {
        rmSync(outDir, {recursive: true, force: true});
    } catch {
    }
}
ensureDir(outDir);
for (const [path, bytes] of localeAssets) {
    const file = join(outDir, path);
    ensureDir(dirname(file));
    writeFileSync(file, bytes);
}

const docsIndex = generateDocsIndex();
const {_totalDocs, ...publicIndex} = docsIndex;
ensureDir(join(outDir, 'content'));
for (const section of ['docs', 'api']) {
    const locales = Object.fromEntries(Object.entries(publicIndex.locales).map(([locale, bundle]) => [
        locale, buildLocaleBundle(bundle.docs.filter(doc => (doc.categorySlug === 'api') === (section === 'api'))),
    ]));
    writeFileSync(join(outDir, 'content', `${section}-index.json`), JSON.stringify({...publicIndex, locales}));
}
copyDir(contentDocs, join(outDir, 'content', 'docs'));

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

const styleEntry = join(root, 'css', 'style.css');
const cssDir = join(outDir, 'css');
ensureDir(cssDir);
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
    for (const w of warnings) console.warn('CSS warning:', w.message);
}
writeFileSync(join(cssDir, 'style.css'), code);

copyFileSync(join(root, 'index.html'), join(outDir, 'index.html'));
copyFileSync(join(root, '_headers'), join(outDir, '_headers'));
copyFileSync(join(root, '_redirects'), join(outDir, '_redirects'));
copyDir(join(root, 'svg'), join(outDir, 'svg'));
copyDir(join(root, 'assets'), join(outDir, 'assets'));
const releaseAssets = join(outDir, 'assets', 'release');
ensureDir(releaseAssets);
for (const filename of ['LICENSE', 'README.md']) {
    copyFileSync(join(repoRoot, filename), join(releaseAssets, filename));
}
const licenses = spawnSync('go', ['run', './cmd/renop-actions', '-step', 'licenses', '-output', join(releaseAssets, 'licenses'), '-archive', join(releaseAssets, 'license.zip')], {
    cwd: repoRoot, stdio: 'inherit', env: {...process.env, GOENV: 'off'}, windowsHide: true,
});
if (licenses.error) throw licenses.error;
if (licenses.status !== 0) throw new Error('Dependency license generation failed');

copyFileSync(join(root, 'index.html'), join(outDir, '404.html'));

const all = walk(outDir);
const localeList = Object.keys(publicIndex.locales || {}).join(', ') || '(none)';
console.log(`Website build OK (${all.length} files, ${_totalDocs} docs, locales: ${localeList}):`);
for (const f of all) {
    console.log('  ' + f.slice(outDir.length + 1).replaceAll(sep, '/'));
}
