/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {parentPort, workerData} from 'node:worker_threads';

globalThis.__RENOP_SIGNING_CERT_FINGERPRINTS__ = workerData.trust?.certFingerprints || '';
globalThis.self = {
    addEventListener(type, listener) {
        if (type === 'message') parentPort.on('message', data => listener({data}));
    },
    postMessage(message, transfers) {
        parentPort.postMessage(message, transfers);
    },
};
globalThis.fetch = async address => {
    const bytes = workerData.responses[address];
    return bytes ? new Response(bytes) : new Response(null, {status: 404});
};
await import('../js/workers/update-package-worker.ts');
parentPort.postMessage({type: 'ready'});
