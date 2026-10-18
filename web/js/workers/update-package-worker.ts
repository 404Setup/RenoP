/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {executableToZip} from '../lib/brotli-zip.ts';
// @ts-ignore
import {decompress} from 'brotli-compress/js';
import {unzipSync} from 'fflate';
import {fetchOfficialUpdate} from '../lib/update-source.ts';
import {verifyExecutableSignature} from '../lib/update-trust.ts';
import {executableFromUpdateZip} from '../lib/update-zip.ts';

const maxUpdatePackageSize = 2 * 1024 * 1024 * 1024;

export interface DownloadJob {
    type: 'download';
    jobId: string;
    url: string;
    start?: number;
    end?: number;
}

export interface ConvertJob {
    type: 'convert' | 'verify' | 'verify-zip';
    jobId: string;
    data: ArrayBuffer;
    executableName: string;
    expectedSize: number;
    os: string;
    arch: string;
}

export type WorkerJob = DownloadJob | ConvertJob;

async function readResponseBytes(response: Response, jobId: string): Promise<Uint8Array> {
    if (!response.body) throw new Error('download_empty_body');
    const expected = Number(response.headers.get('content-length')) || 0;
    if (!Number.isSafeInteger(expected) || expected < 0 || expected > maxUpdatePackageSize) {
        await response.body.cancel();
        throw new Error('package_too_large');
    }
    const output = expected > 0 ? new Uint8Array(expected) : null;
    const chunks: Uint8Array[] | null = output ? null : [];
    let received = 0;
    const reader = response.body.getReader();
    try {
        for (; ;) {
            const {done, value} = await reader.read();
            if (done) break;
            if (!(value instanceof Uint8Array) || value.length === 0) continue;
            if (output) {
                if (received + value.length > output.length) throw new Error('download_size_mismatch');
                output.set(value, received);
            } else if (chunks) {
                chunks.push(value);
            }
            received += value.length;
            if (received > maxUpdatePackageSize) throw new Error('package_too_large');
            self.postMessage({type: 'progress', jobId, delta: value.length, received, expected});
        }
    } finally {
        await reader.cancel();
    }
    if (output) {
        if (received !== output.length) throw new Error('download_size_mismatch');
        return output;
    }
    const combined = new Uint8Array(received);
    let offset = 0;
    if (chunks) {
        for (const chunk of chunks) {
            combined.set(chunk, offset);
            offset += chunk.length;
        }
    }
    return combined;
}

async function download(job: DownloadJob): Promise<void> {
    const ranged = Number.isInteger(job.start) && Number.isInteger(job.end);
    const headers: Record<string, string> = ranged ? {Range: `bytes=${job.start}-${job.end}`} : {};
    const response = await fetchOfficialUpdate(job.url, {headers, cache: 'no-store'});
    if (!response.ok || (ranged && response.status !== 206)) {
        await response.body?.cancel();
        throw new Error(ranged && response.status === 200 ? 'range_unsupported' : `download_http_${response.status}`);
    }
    if (ranged && job.start !== undefined && job.end !== undefined) {
        const range = (response.headers.get('content-range') || '').match(/^bytes (\d+)-(\d+)\/(\d+)$/);
        if (!range || Number(range[1]) !== job.start || Number(range[2]) !== job.end ||
            Number(range[3]) <= job.end || Number(range[3]) > maxUpdatePackageSize) {
            await response.body?.cancel();
            throw new Error('download_size_mismatch');
        }
    }
    const bytes = await readResponseBytes(response, job.jobId);
    if (ranged && job.start !== undefined && job.end !== undefined && bytes.length !== job.end - job.start + 1) {
        throw new Error('download_size_mismatch');
    }
    (self as unknown as Worker).postMessage({
        type: 'downloaded',
        jobId: job.jobId,
        data: bytes.buffer
    }, [bytes.buffer as Transferable]);
}

async function convert(job: ConvertJob): Promise<void> {
    const compressed = new Uint8Array(job.data);
    if (compressed.length > maxUpdatePackageSize || !Number.isSafeInteger(job.expectedSize) || job.expectedSize < 0 || (job.type !== 'verify-zip' && job.expectedSize === 0) || job.expectedSize > 512 * 1024 * 1024 ||
        job.executableName !== (job.os === 'windows' ? 'renop.exe' : 'renop')) throw new Error('invalid_uncompressed_size');
    const executable = job.type === 'verify-zip'
        ? executableFromUpdateZip(compressed, job.executableName, job.os, job.arch)
        : decompress(compressed, {});
    if (job.expectedSize > 0 && executable.length !== job.expectedSize) throw new Error('uncompressed_size_mismatch');
    await verifyExecutableSignature(executable);
    if (job.type === 'verify' || job.type === 'verify-zip') {
        (self as unknown as Worker).postMessage({
            type: 'verified',
            jobId: job.jobId,
            data: compressed.buffer
        }, [compressed.buffer as Transferable]);
        return;
    }
    const legalNames = ['LICENSE', 'README.md', 'license.zip'];
    const legalEntries: Record<string, Uint8Array> = {};
    const responses = await Promise.all(legalNames.map(name => fetch(`/assets/release/${name}`, {cache: 'force-cache'})));
    for (let index = 0; index < responses.length; index++) {
        if (!responses[index].ok) throw new Error('release_document_unavailable');
        const bytes = new Uint8Array(await responses[index].arrayBuffer());
        if (legalNames[index] === 'license.zip') {
            let expanded = 0;
            let count = 0;
            const files = unzipSync(bytes, {
                filter: file => {
                    expanded += file.originalSize;
                    if (++count > 1024 || expanded > 32 * 1024 * 1024 || file.originalSize > 2 * 1024 * 1024) throw new Error('license_archive_too_large');
                    return true;
                }
            });
            for (const [name, content] of Object.entries(files)) {
                if (!name.startsWith('licenses/') || name.split('/').some(part => part === '..' || part === '.') || name.includes('\\')) throw new Error('invalid_license_archive');
                legalEntries[name] = content;
            }
        } else legalEntries[legalNames[index]] = bytes;
    }
    const zip = executableToZip(executable, job.executableName, legalEntries);
    (self as unknown as Worker).postMessage({type: 'converted', jobId: job.jobId, data: zip.buffer}, [zip.buffer as Transferable]);
}

self.addEventListener('message', (event: MessageEvent<WorkerJob>) => {
    const job = event.data || ({} as WorkerJob);
    Promise.resolve()
        .then(() => {
            if (job.type === 'download') return download(job);
            if (job.type === 'convert' || job.type === 'verify' || job.type === 'verify-zip') return convert(job);
            throw new Error('unsupported_worker_job');
        })
        .catch(error => {
            self.postMessage({type: 'error', jobId: job.jobId, error: String(error?.message || error)});
        });
});
