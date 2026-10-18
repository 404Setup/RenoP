/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {existsSync, readdirSync, readFileSync} from 'node:fs';
import {stripTypeScriptTypes} from 'node:module';
import {dirname, join, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import vm from 'node:vm';

/**
 * Locate the shared UI package sources from a consumer root.
 * @param {string} root - Consumer directory (frontend or website).
 * @returns {string|null} Absolute path to `packages/renop-ui/js`, or null when absent.
 */
function sharedUiDir(root) {
    let current = root;
    for (let depth = 0; depth < 8; depth += 1) {
        const candidate = join(current, 'packages', 'renop-ui', 'src');
        if (existsSync(candidate)) return candidate;
        const legacy = join(current, 'packages', 'renop-ui', 'js');
        if (existsSync(legacy)) return legacy;
        const parent = dirname(current);
        if (parent === current) break;
        current = parent;
    }
    return null;
}

function readSource(filePath) {
    if (!existsSync(filePath) && filePath.endsWith('.js')) {
        const tsPath = filePath.replace(/\.js$/, '.ts');
        if (existsSync(tsPath)) filePath = tsPath;
    }
    let source = readFileSync(filePath, 'utf8');
    const match = source.match(/export\s+\*\s+from\s+['"]\.\/([^'"]+)['"]/);
    if (match) {
        const targetPath = join(dirname(filePath), match[1]);
        source = readFileSync(targetPath, 'utf8');
        if (match[1].endsWith('.ts')) {
            source = stripTypeScriptTypes(source);
        }
    } else if (filePath.endsWith('.ts')) {
        source = stripTypeScriptTypes(source);
    }
    return source.replace(/^import .*;\r?\n/gm, '').replace(/^export /gm, '');
}

/** Render component trees without browser globals for existing markup contract tests. @param {string|URL} file */
export function renderHTML(file) {
    const entry = resolve(file instanceof URL ? fileURLToPath(file) : file);
    const root = dirname(entry);
    const element = (tag, attrs = {}, ...children) => ({tag, attrs, children: children.flat(Infinity)});
    const context = vm.createContext({el: element, svg: element});
    // Views call shared element factories, so evaluate the real shared sources
    // (those that depend only on el/svg) instead of stubbing each one per test.
    const sharedUi = sharedUiDir(root);
    if (sharedUi) {
        for (const name of ['nav-controls.ts', 'nav-controls.js']) {
            const file = join(sharedUi, name);
            if (!existsSync(file)) continue;
            const source = readSource(file);
            vm.runInContext(source, context, {filename: `renop-ui/${name}`});
        }
    }
    const viewsDir = join(root, 'js/views');
    const viewNames = readdirSync(viewsDir);
    const uniqueViewBases = new Set(viewNames.map(n => n.replace(/\.(js|ts)$/, '')));
    for (const base of uniqueViewBases) {
        const ts = join(viewsDir, base + '.ts');
        const js = join(viewsDir, base + '.js');
        const file = existsSync(ts) ? ts : js;
        if (!existsSync(file)) continue;
        const source = readSource(file);
        vm.runInContext(source, context, {filename: file});
    }
    const shellFile = existsSync(join(root, 'js/shell.ts')) ? join(root, 'js/shell.ts') : join(root, 'js/shell.js');
    const shellRaw = readSource(shellFile);
    const shell = shellRaw.split(/\r?\nconst mount =/)[0];
    vm.runInContext(shell, context);
    const config = {
        title: '{{RENOP.TITLE}}', organizationLogo: '{{RENOP.ORGANIZATION_LOGO}}',
        organizationWebsite: '{{RENOP.ORGANIZATION_WEBSITE}}', icpLicense: '{{RENOP.ICP_LICENSE}}',
        publicSecurityFiling: '{{RENOP.PUBLIC_SECURITY_FILING}}'
    };
    const escape = value => String(value).replace(/[&<>"']/g, c => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#39;'
    }[c] || c));
    const renderNode = node => {
        if (node == null || node === false) return '';
        if (typeof node === 'string' || typeof node === 'number') return escape(node);
        if (Array.isArray(node)) return node.map(renderNode).join('');
        const attrs = Object.entries(node.attrs || {})
            .map(([k, v]) => v === true ? ` ${k}` : v === false || v == null ? '' : ` ${k}="${escape(v)}"`)
            .join('');
        const inner = renderNode(node.children);
        return `<${node.tag}${attrs}>${inner}</${node.tag}>`;
    };
    const rendered = renderNode(context.renderShell(config));
    if (entry.endsWith('.html') && existsSync(entry)) {
        return readFileSync(entry, 'utf8').replace(/<div\b[^>]*?\bid="app"[^>]*><\/div>/s, () => rendered);
    }
    return rendered;
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
    process.stdout.write(renderHTML(process.argv[2]));
}
