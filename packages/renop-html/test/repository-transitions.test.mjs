/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import assert from 'node:assert/strict';
import {existsSync, readFileSync} from 'node:fs';
import {dirname, join, resolve} from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');

function readFrontend(rel) {
    const ts = join(frontendRoot, rel.replace(/\.js$/, '.ts'));
    if (existsSync(ts)) return readFileSync(ts, 'utf8');
    return readFileSync(join(frontendRoot, rel), 'utf8');
}

test('repository entrance state is prepared before replacement content is painted', () => {
    const source = readFrontend('js/browser/repository-view.js');
    const prepareIndex = source.indexOf("container.classList.add('is-entering')");
    const morphIndex = source.indexOf('await morphElementHeight(container, mutate');
    assert.ok(prepareIndex >= 0, 'repository view does not prepare its entrance state');
    assert.ok(morphIndex > prepareIndex, 'repository view applies its entrance state after content was painted');
    assert.ok(source.includes("container.classList.remove('is-entering')"),
        'repository view does not reset an interrupted entrance');
});

test('Maven domain filters preserve the shell and animate only bounded results', () => {
    const source = readFrontend('js/browser/maven.js');
    const styles = readFileSync(join(frontendRoot, 'css/browser/maven.css'), 'utf8');
    for (const required of [
        "container.querySelector(':scope > .maven-domain-results')",
        'domainCenterResultNodes(container, domains, total)',
        'existingResults.dataset.language === activeLanguage',
        'replaceRepositoryView(existingResults',
    ]) {
        assert.ok(source.includes(required), `Maven domain transition is missing ${required}`);
    }
    assert.ok(styles.includes('.maven-domain-results.is-entering > *'),
        'Maven domain results have no entrance animation');
    assert.ok(styles.includes('.maven-domain-results.is-updating > *'),
        'Maven domain results have no scoped loading state');
});

test('Maven repository domain and artifact routes opt into shared entrances', () => {
    const source = readFrontend('js/browser/maven.js');
    assert.match(source, /replaceRepositoryView\(container, sections, \{duration: 280, enterDuration: 420\}\)/,
        'Maven domain route does not animate');
    assert.match(source, /versionsSection[\s\S]{0,500}\{duration: 280, enterDuration: 420\}/,
        'Maven artifact route does not animate');
});

test('GitHub and GitLab repository routes animate transitions and prevent mobile horizontal overflow', () => {
    const source = readFileSync(join(frontendRoot, 'js/browser/git-repo.ts'), 'utf8');
    const browserSource = readFileSync(join(frontendRoot, existsSync(join(frontendRoot, 'js/browser.ts')) ? 'js/browser.ts' : 'js/browser.js'), 'utf8');
    const overviewSource = readFileSync(join(frontendRoot, 'js/views/overview.ts'), 'utf8');
    const utilsSource = readFileSync(join(frontendRoot, 'js/browser/utils.ts'), 'utf8');
    const styles = readFileSync(join(frontendRoot, 'css/browser/git-repo.css'), 'utf8');
    const zhHansRepo = readFileSync(join(frontendRoot, '../renop-i18n/js/i18n/zh-Hans/repository.js'), 'utf8');
    const enUsRepo = readFileSync(join(frontendRoot, '../renop-i18n/js/i18n/en-US/repository.js'), 'utf8');

    assert.match(source, /import\s*\{[\s\S]*?\breplaceRepositoryView\b[\s\S]*?\}\s*from\s*'\.\/repository-view\.ts'/);
    assert.ok(source.includes('await replaceRepositoryView(container, root, {duration: 280, enterDuration: 420})'));
    assert.ok(overviewSource.includes('id": "git-repo-repository-view"'));
    assert.ok(utilsSource.includes("(format === 'github' || format === 'gitlab') && parts.length >= 3"));
    assert.match(browserSource, /currentRepoDetailsPromise = repoDetailsPromise \|\| null;\s*void updateSnippets\(path, repoDetailsPromise\);/);
    assert.ok(styles.includes('.git-repo-repository-view.is-entering > *'));
    assert.ok(styles.includes('.git-repo-repository-view.is-updating > *'));
    assert.ok(styles.includes('@keyframes gitRepoSectionIn'));
    assert.ok(styles.includes('overflow-x: hidden;'));
    assert.ok(styles.includes('@media (max-width: 640px)'));
    assert.match(zhHansRepo, /"repos\.gitApplyRegister":\s*"添加"/);
    assert.match(enUsRepo, /"repos\.gitApplyRegister":\s*"Add"/);
});
