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
import {existsSync, readdirSync, readFileSync, statSync} from 'node:fs';
import {dirname, join, relative, resolve, sep} from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..', 'content', 'docs');
const locales = readdirSync(root, {withFileTypes: true})
    .filter(entry => entry.isDirectory()).map(entry => entry.name).sort();
const supportedLocales = new Set(readdirSync(resolve(root, '..', '..', 'js', 'i18n'))
    .filter(name => name.endsWith('.js') && name !== 'catalog.generated.js')
    .map(name => name.slice(0, -3)));

/**
 * Return every Markdown path below dir using forward slashes.
 * @param {string} dir
 * @param {string[]} [files]
 * @returns {string[]}
 */
function markdownFiles(dir, files = []) {
    for (const name of readdirSync(dir)) {
        const path = join(dir, name);
        if (statSync(path).isDirectory()) markdownFiles(path, files);
        else if (name.endsWith('.md')) files.push(relative(dirRoot(dir), path).split(sep).join('/'));
    }
    return files;
}

/**
 * Resolve the locale directory that owns a recursively visited path.
 * @param {string} dir
 * @returns {string}
 */
function dirRoot(dir) {
    let current = dir;
    while (!locales.includes(current.split(sep).at(-1))) current = dirname(current);
    return current;
}

/**
 * Remove YAML front matter from one Markdown source.
 * @param {string} source
 * @returns {string}
 */
function markdownBody(source) {
    return source.replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n/, '').replace(/\r\n/g, '\n');
}

/**
 * Parse the flat front-matter fields used by website documentation.
 * @param {string} source
 * @returns {Record<string, string>}
 */
function frontMatter(source) {
    const match = source.match(/^---\r?\n([\s\S]*?)\r?\n---/);
    if (!match) return {};
    return Object.fromEntries(match[1].split(/\r?\n/).map(line => {
        const separator = line.indexOf(':');
        return separator < 0 ? [line.trim(), ''] : [line.slice(0, separator).trim(), line.slice(separator + 1).trim()];
    }));
}

/**
 * Extract ordered heading levels.
 * @param {string} source
 * @returns {number[]}
 */
function headingLevels(source) {
    const prose = markdownBody(source).replace(/^```[^\n]*\n[\s\S]*?^```\s*$/gm, '');
    return [...prose.matchAll(/^(#{1,6})\s+/gm)].map(match => match[1].length);
}

/**
 * Extract fenced code blocks including their language marker.
 * @param {string} source
 * @returns {string[]}
 */
function codeBlocks(source) {
    return [...markdownBody(source).matchAll(/^```([^\n]*)\n([\s\S]*?)^```\s*$/gm)]
        .map(match => `${match[1].trim()}\n${match[2].trimEnd()}`);
}

/**
 * Extract stable HTTP method/path contracts from prose and tables.
 * @param {string} source
 * @returns {string[]}
 */
function endpoints(source) {
    const found = [...markdownBody(source).matchAll(/\b(GET|POST|PUT|PATCH|DELETE|HEAD)\s+(\/[^`\s,)]+)/g)]
        .map(match => `${match[1]} ${match[2].replace(/[.;:]$/, '')}`);
    return [...new Set(found)].sort();
}

/**
 * Extract local Markdown link destinations.
 * @param {string} source
 * @returns {string[]}
 */
function localLinks(source) {
    return [...markdownBody(source).matchAll(/\[[^\]]+\]\((?!https?:|#)([^)]+)\)/g)]
        .map(match => match[1]).sort();
}

/**
 * Count non-empty documentation lines outside front matter.
 * @param {string} source
 * @returns {number}
 */
function meaningfulLines(source) {
    return markdownBody(source).split('\n').filter(line => line.trim() !== '').length;
}

test('documentation locales preserve canonical structure and contracts', () => {
    assert.ok(locales.includes('en-US'), 'canonical English documentation is required');
    const canonicalFiles = markdownFiles(join(root, 'en-US')).sort();
    for (const locale of locales) {
        assert.ok(supportedLocales.has(locale), `${locale} is not a supported UI locale`);
        const localeRoot = join(root, locale);
        assert.deepEqual(markdownFiles(localeRoot).sort(), canonicalFiles, `${locale} file set`);
        if (locale === 'en-US') continue;
        for (const file of canonicalFiles) {
            const canonical = readFileSync(join(root, 'en-US', file), 'utf8');
            const translated = readFileSync(join(localeRoot, file), 'utf8');
            const canonicalMeta = frontMatter(canonical);
            const translatedMeta = frontMatter(translated);
            assert.equal(translatedMeta.order, canonicalMeta.order, `${locale}:${file} order`);
            for (const field of ['title', 'category', 'description']) {
                assert.ok(translatedMeta[field], `${locale}:${file} missing ${field}`);
            }
            assert.deepEqual(headingLevels(translated), headingLevels(canonical), `${locale}:${file} heading outline`);
            assert.deepEqual(codeBlocks(translated), codeBlocks(canonical), `${locale}:${file} code blocks`);
            assert.deepEqual(endpoints(translated), endpoints(canonical), `${locale}:${file} endpoints`);
            assert.deepEqual(localLinks(translated), localLinks(canonical), `${locale}:${file} local links`);
            const minimumLines = Math.max(1, Math.floor(meaningfulLines(canonical) * 0.72));
            assert.ok(meaningfulLines(translated) >= minimumLines,
                `${locale}:${file} is abbreviated (${meaningfulLines(translated)} < ${minimumLines} lines)`);
        }
    }
});

test('every supported website language has complete translated documentation', () => {
    assert.deepEqual(locales, [...supportedLocales].sort());
    const canonicalFiles = markdownFiles(join(root, 'en-US')).sort();
    for (const locale of ['ko-KR', 'pt-PT']) {
        for (const file of canonicalFiles) {
            const canonical = readFileSync(join(root, 'en-US', file), 'utf8');
            const translated = readFileSync(join(root, locale, file), 'utf8');
            assert.notEqual(translated, canonical, `${locale}:${file}: English placeholder`);
            assert.doesNotMatch(translated, /RNPX\d+|RNPS\d+|\{\{code:\d+\}\}|RENOP_TRANSLATION_APPEND/,
                `${locale}:${file}: unfinished translation`);
            if (locale === 'ko-KR') assert.match(markdownBody(translated), /[가-힣]/, `${locale}:${file}: Korean prose`);
        }
    }
});

test('Korean and Portuguese documentation preserve inline protocol literals', () => {
    const inlineLiterals = source => {
        const prose = markdownBody(source).replace(/^```[^\n]*\n[\s\S]*?^```[\t ]*$/gm, '');
        const counts = new Map();
        for (const match of prose.matchAll(/`([^`]+)`/g)) {
            const literal = match[1].replace(/\s+/g, ' ');
            counts.set(literal, (counts.get(literal) || 0) + 1);
        }
        return counts;
    };
    for (const locale of ['ko-KR', 'pt-PT']) {
        for (const file of markdownFiles(join(root, 'en-US'))) {
            const canonical = inlineLiterals(readFileSync(join(root, 'en-US', file), 'utf8'));
            const translated = inlineLiterals(readFileSync(join(root, locale, file), 'utf8'));
            for (const [literal, count] of canonical) {
                assert.ok((translated.get(literal) || 0) >= count, `${locale}:${file}: changed inline literal ${literal}`);
            }
        }
    }
});

test('documentation links resolve within their locale tree', () => {
    for (const locale of locales) {
        const localeRoot = join(root, locale);
        for (const file of markdownFiles(localeRoot)) {
            const source = readFileSync(join(localeRoot, file), 'utf8');
            for (const destination of localLinks(source)) {
                if (destination.startsWith('/')) continue;
                const target = destination.split(/[?#]/, 1)[0];
                if (!target.endsWith('.md')) continue;
                const resolved = resolve(localeRoot, dirname(file), target);
                const relativeTarget = relative(localeRoot, resolved);
                assert.ok(relativeTarget !== '..' && !relativeTarget.startsWith(`..${sep}`),
                    `${locale}:${file} link escapes its locale: ${destination}`);
                assert.ok(existsSync(resolved) && statSync(resolved).isFile(),
                    `${locale}:${file} missing link target: ${destination}`);
            }
        }
    }
});

test('documentation headings use descriptive labels without numeric decoration', () => {
    const canonicalFiles = markdownFiles(join(root, 'en-US')).sort();
    for (const locale of locales) {
        for (const file of canonicalFiles) {
            const source = markdownBody(readFileSync(join(root, locale, file), 'utf8'))
                .replace(/^```[^\n]*\n[\s\S]*?^```\s*$/gm, '');
            assert.doesNotMatch(source, /^#{2,6}\s+\d+[.)]\s+/m, `${locale}:${file} numbered heading`);
        }
    }
});

test('database guidance names the settings boundary and the pinned driver source', () => {
    for (const locale of locales) {
        const source = readFileSync(join(root, locale, 'configuration', 'database.md'), 'utf8');
        assert.ok(source.includes('`renop-settings.db`'), `${locale}: private settings database`);
        assert.ok(source.includes('`go.mod`'), `${locale}: driver version source`);
        assert.ok(!source.includes('2.48.0'), `${locale}: stale driver test claim`);
    }
});

test('Portuguese telemetry and statistics prose does not retain untranslated English sentences', () => {
    for (const file of ['api/status.md', 'api/statistics.md']) {
        const prose = source => markdownBody(source).replace(/^```[^\n]*\n[\s\S]*?^```\s*$/gm, '')
            .replace(/`[^`]*`/g, '').replace(/\s+/g, ' ');
        const english = prose(readFileSync(join(root, 'en-US', file), 'utf8'));
        const translated = prose(readFileSync(join(root, 'pt-PT', file), 'utf8'));
        for (const match of english.matchAll(/(?:[A-Za-z][a-z'-]*[ ,;:\-]+){7}[A-Za-z][a-z'-]*/g)) {
            assert.ok(!translated.includes(match[0]), `${file}: untranslated prose: ${match[0]}`);
        }
    }
});

test('second-factor documentation keeps binary session responses distinct from JSON requests', () => {
    for (const locale of locales) {
        const source = readFileSync(join(root, locale, 'security/two-step-verification.md'), 'utf8');
        assert.ok(source.includes('SessionDetails'), `${locale}: missing successful session message`);
        assert.ok(source.includes('application/x-protobuf'), `${locale}: missing successful session wire format`);
        assert.ok(source.includes('Content-Type: application/json'), `${locale}: retain existing JSON request contract`);
    }
});

test('mail documentation does not promise unsupported per-message status lookups', () => {
    const delivery = readFileSync(join(root, 'en-US', 'configuration', 'mail.md'), 'utf8');
    assert.match(delivery, /Direct Mail's public statistics response lacks message IDs; RenoP does not poll it for individual messages/);
    assert.doesNotMatch(delivery, /RenoP queries it but reports `unknown`/);
    for (const page of ['mail.md', 'mail-api-permissions.md']) {
        const source = readFileSync(join(root, 'en-US', 'configuration', page), 'utf8');
        assert.match(source, /After a successful submission without an initial delivery result, RenoP records `accepted`/);
    }
});
