/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import type {Tokens} from 'marked';
import {marked} from 'marked';

/**
 * Validates documentation and API Markdown files against schema and structural rules.
 */
export function validateAPIMarkdown(source: string, path: string): string[] {
    const issues: string[] = [];
    const frontmatter = source.match(/^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/);
    if (!frontmatter) return [`${path}: missing front matter`];
    for (const field of ['title', 'description', 'category', 'order']) {
        if (!new RegExp(`^${field}:\\s*\\S`, 'm').test(frontmatter[1])) issues.push(`${path}: missing ${field}`);
    }
    const body = source.slice(frontmatter[0].length);
    const tokens = marked.lexer(body);
    if (tokens.filter((token): token is Tokens.Heading => token.type === 'heading' && token.depth === 1).length !== 1) {
        issues.push(`${path}: expected one title heading`);
    }
    marked.walkTokens(tokens, token => {
        if (token.type !== 'code') return;
        const codeToken = token as Tokens.Code;
        if (!codeToken.lang) issues.push(`${path}: code example needs a language`);
        const opening = codeToken.raw?.match(/^ {0,3}(`{3,}|~{3,})[^\r\n]*\r?\n/u);
        if (opening) {
            const marker = opening[1][0];
            const closing = new RegExp(`(?:^|\\n) {0,3}${marker}{${opening[1].length},}[ \\t]*(?:\\r?\\n)?$`, 'u');
            if (!closing.test(codeToken.raw.slice(opening[0].length))) issues.push(`${path}: unclosed code fence`);
        }
    });
    return issues;
}
