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
import test from 'node:test';

import {renderMarkdown} from '../js/lib/markdown.ts';

test('API examples have labels and escape request bodies', () => {
    const result = renderMarkdown('```http\nGET /api/status HTTP/1.1\n<script>alert(1)</script>\n```');
    assert.match(result.html, /docs-api-example/);
    assert.match(result.html, /<figcaption>HTTP<\/figcaption>/);
    assert.doesNotMatch(result.html, /<script>/);
});

test('raw HTML and dangerous links cannot execute', () => {
    for (const source of ['<img src=x onerror=alert(1)>', '[run](javascript:alert%281%29)', '![x](data:text/html,evil)', '[run](jav&#x61;script:alert%281%29)']) {
        const result = renderMarkdown(source);
        assert.doesNotMatch(result.html, /<(?:script|img)[^>]*onerror|href="javascript:|src="data:/i);
    }
    assert.match(renderMarkdown('[API](/docs/api/overview)').html, /href="\/docs\/api\/overview"/);
});

test('API captions support escaped request and response titles', () => {
    const result = renderMarkdown('```http Request <script>\nGET /api/status\n```\n```json Decoded protobuf response\n{"ready":true}\n```');
    assert.match(result.html, /HTTP · Request &lt;script&gt;/);
    assert.match(result.html, /JSON · Decoded protobuf response/);
    assert.doesNotMatch(result.html, /<script>/);
});

test('HTTP example summaries distinguish requests and responses without executing URLs', () => {
    const result = renderMarkdown('```request\nPOST /api/auth/login HTTP/1.1\n```\n```response\nHTTP/2 403 Forbidden\n```\n```http\nGET <img/onerror=alert(1)>\n```');
    assert.match(result.html, /docs-api-method">POST<\/span><code>\/api\/auth\/login<\/code>/);
    assert.match(result.html, /docs-api-method">403<\/span><code>Forbidden<\/code>/);
    assert.match(result.html, /&lt;img\/onerror=alert\(1\)&gt;/);
    assert.doesNotMatch(result.html, /<img|href=/);
});

test('heading emphasis delimiters are not repeated in the table of contents', () => {
    const result = renderMarkdown('## __init__ and _value_\n');

    assert.equal(result.toc.length, 1);
    assert.equal(result.toc[0].text, 'init and value');
    assert.equal(result.toc[0].id, 'init-and-value');
    assert.match(result.html, /<strong>init<\/strong> and <em>value<\/em>/);
});

test('literal identifier underscores remain exactly once', () => {
    const result = renderMarkdown('## require_gpg_signature\n');

    assert.equal(result.toc[0].text, 'require_gpg_signature');
    assert.equal(result.toc[0].id, 'require-gpg-signature');
    assert.equal(result.html.match(/require_gpg_signature/g)?.length, 1);
});

test('linked heading labels exclude Markdown destinations', () => {
    const result = renderMarkdown('## [link_name](https://example.com/docs)\n');

    assert.equal(result.toc[0].text, 'link_name');
    assert.equal(result.toc[0].id, 'link-name');
    assert.doesNotMatch(result.toc[0].text, /https:/);
});
