/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {defineConfig} from 'rolldown';
import {createHash, X509Certificate} from 'node:crypto';
import {dirname, join, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';

const root = dirname(fileURLToPath(import.meta.url));
const outDir = process.env.RENOP_WEB_DIST_DIR ? resolve(process.env.RENOP_WEB_DIST_DIR) : join(root, 'dist');

function signingCertFingerprints() {
    const pem = (process.env.RENOP_SIGNING_CERT || '').trim();
    if (!pem) return '';
    const blocks = pem.match(/-----BEGIN CERTIFICATE-----[\s\S]*?-----END CERTIFICATE-----/g);
    if (!blocks || blocks.length === 0) {
        throw new Error('RENOP_SIGNING_CERT must contain PEM-encoded X.509 certificate(s).');
    }
    const cert = new X509Certificate(blocks[0]);
    return createHash('sha256').update(cert.raw).digest('hex');
}

const certFingerprints = signingCertFingerprints();

export default defineConfig({
    input: {
        main: join(root, 'js', 'main.ts'),
        'update-package-worker': join(root, 'js', 'workers', 'update-package-worker.ts'),
    },
    output: {
        dir: outDir,
        format: 'esm',
        codeSplitting: true,
        entryFileNames: 'js/[name].js',
        chunkFileNames: 'js/chunks/[name]-[hash].js',
        assetFileNames: 'assets/[name]-[hash][extname]',
        minify: true,
    },
    platform: 'browser',
    define: {
        __RENOP_SIGNING_CERT_FINGERPRINTS__: JSON.stringify(certFingerprints),
    },
    treeshake: true,
});
