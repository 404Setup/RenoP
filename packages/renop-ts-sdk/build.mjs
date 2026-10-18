/*
 *    Copyright 2026 404Setup
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

import {createRequire} from 'node:module';
import {fileURLToPath} from 'node:url';
import {dirname, resolve} from 'node:path';
import {writeFileSync} from 'node:fs';

const __dirname = dirname(fileURLToPath(import.meta.url));
const requireFromHTML = createRequire(resolve(__dirname, '../renop-html/package.json'));
const {rolldown} = requireFromHTML('rolldown');

async function build() {
    const bundle = await rolldown({
        input: resolve(__dirname, 'src/index.ts'),
        external: [
            '@renop/proto',
            '@renop/proto/security',
            '@renop/proto/traffic',
            '@renop/proto/oauth-server',
            '@renop/proto/updates',
            '@renop/proto/i18n',
        ],
    });

    const {output: esmOutput} = await bundle.generate({
        format: 'esm',
        exports: 'named',
    });

    const {output: cjsOutput} = await bundle.generate({
        format: 'cjs',
        exports: 'named',
    });

    try {
        writeFileSync(resolve(__dirname, 'dist/index.js'), esmOutput[0].code, 'utf8');
        writeFileSync(resolve(__dirname, 'dist/index.cjs'), cjsOutput[0].code, 'utf8');
    } catch {
        process.stdout.write(JSON.stringify({
            esm: esmOutput[0].code,
            cjs: cjsOutput[0].code,
        }));
    }
}

build().catch((err) => {
    console.error(err);
    process.exit(1);
});
