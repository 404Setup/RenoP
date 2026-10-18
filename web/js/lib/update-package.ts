/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {assertOfficialUpdateURL, fetchOfficialUpdate} from './update-source.ts';
import {readBoundedUpdateResponse} from './update-trust.ts';

const minParallelPartSize = 8 << 20;
const maxDownloadWorkers = 4;
const maxUpdatePackageSize = 2 * 1024 * 1024 * 1024;
const maxUpdateExecutableSize = 512 * 1024 * 1024;
const workerURL = '/js/update-package-worker.js';

export interface UpdateTargetDescriptor {
    file?: string;
    format?: string;
    packageFormat?: string;
}

export interface ConvertBrotliUpdateOptions {
    url: string;
    size?: number;
    uncompressedSize?: number;
    sha256?: string;
    executableName: string;
    filename: string;
    os?: string;
    arch?: string;
    format?: string;
}

export interface DownloadVerifiedResult {
    blob: Blob;
    filename: string;
}

export interface WorkerJobDownloadMessage {
    type: 'download';
    jobId: string;
    url: string;
    start?: number;
    end?: number;
}

export interface WorkerJobConvertMessage {
    type: 'convert' | 'verify' | 'verify-zip';
    jobId: string;
    data: ArrayBuffer;
    executableName: string;
    expectedSize: number;
    os?: string;
    arch?: string;
}

export type WorkerJobMessage = WorkerJobDownloadMessage | WorkerJobConvertMessage;

interface WorkerProgressResponse {
    type: 'progress';
    jobId: string;
    delta?: number;
    received?: number;
    expected?: number;
}

interface WorkerSuccessResponse {
    type: 'downloaded' | 'converted' | 'verified';
    jobId: string;
    data: ArrayBuffer;
}

interface WorkerErrorResponse {
    type: 'error';
    jobId: string;
    error: string;
}

type WorkerResponse = WorkerProgressResponse | WorkerSuccessResponse | WorkerErrorResponse;

interface NavigatorWithDeviceMemory extends Navigator {
    deviceMemory?: number;
}

export function isBrotliUpdateTarget(target?: UpdateTargetDescriptor | null): boolean {
    const format = String(target?.format || target?.packageFormat || '').toLowerCase();
    return format === 'brotli' || String(target?.file || '').toLowerCase().endsWith('.br');
}

export function chooseUpdateDownloadWorkers(
    size: number,
    hardwareConcurrency: number = globalThis.navigator?.hardwareConcurrency || 1,
    deviceMemory: number = (globalThis.navigator as NavigatorWithDeviceMemory | undefined)?.deviceMemory || 4,
): number {
    const sizeWorkers = Math.max(1, Math.ceil(Math.max(0, Number(size) || 0) / minParallelPartSize));
    const cpuWorkers = Math.max(1, Math.min(maxDownloadWorkers, Math.floor(Number(hardwareConcurrency) || 1) - 1 || 1));
    const memoryWorkers = Number(deviceMemory) <= 2 ? 1 : (Number(deviceMemory) <= 4 ? 2 : maxDownloadWorkers);
    return Math.max(1, Math.min(maxDownloadWorkers, sizeWorkers, cpuWorkers, memoryWorkers));
}

export function legacyZipFilename(filename?: string): string {
    const name = String(filename || 'renop-update.br');
    return name.toLowerCase().endsWith('.br') ? `${name.slice(0, -3)}.zip` : `${name}.zip`;
}

function runWorkerJob(message: WorkerJobMessage, onProgress?: (delta: number) => void): Promise<Uint8Array> {
    return new Promise<Uint8Array>((resolve, reject) => {
        const worker = new Worker(workerURL, {type: 'module', name: `renop-update-${message.jobId}`});
        const finish = () => worker.terminate();
        worker.addEventListener('message', (event: MessageEvent<WorkerResponse>) => {
            const response = event.data || ({} as WorkerResponse);
            if (response.jobId !== message.jobId) return;
            if (response.type === 'progress') {
                onProgress?.(Number(response.delta) || 0);
                return;
            }
            finish();
            if (response.type === 'error') reject(new Error(response.error || 'worker_failed'));
            else if (response.data instanceof ArrayBuffer) resolve(new Uint8Array(response.data));
            else reject(new Error('invalid_worker_response'));
        });
        worker.addEventListener('error', (error: ErrorEvent) => {
            finish();
            reject(new Error(error.message || 'worker_failed'));
        }, {once: true});
        const transfers = 'data' in message && message.data instanceof ArrayBuffer ? [message.data] : [];
        worker.postMessage(message, transfers);
    });
}

function byteRanges(size: number, workers: number): Array<{ start: number; end: number }> {
    const ranges: Array<{ start: number; end: number }> = [];
    const partSize = Math.ceil(size / workers);
    for (let index = 0; index < workers; index++) {
        const start = index * partSize;
        if (start >= size) break;
        ranges.push({start, end: Math.min(size - 1, start + partSize - 1)});
    }
    return ranges;
}

async function downloadPackage(
    url: string,
    declaredSize: number,
    onProgress: (received: number, total: number) => void
): Promise<Uint8Array> {
    assertOfficialUpdateURL(url);
    let size = Math.max(0, Number(declaredSize) || 0);
    if (!Number.isSafeInteger(size) || size > maxUpdatePackageSize) throw new Error('package_too_large');
    const workerCount = chooseUpdateDownloadWorkers(size);
    if (workerCount > 1 && size > 0) {
        const probe = await fetchOfficialUpdate(url, {
            headers: {Range: 'bytes=0-0'}, cache: 'no-store', credentials: 'omit'
        });
        if (probe.status === 206) {
            const contentRange = probe.headers.get('content-range') || '';
            const matched = contentRange.match(/^bytes 0-0\/([1-9]\d*)$/);
            if (!matched || !Number.isSafeInteger(Number(matched[1])) || Number(matched[1]) > maxUpdatePackageSize) {
                await probe.body?.cancel();
                throw new Error('download_size_mismatch');
            }
            size = Number(matched[1]);
            await readBoundedUpdateResponse(probe, 1);
            let received = 0;
            const parts = await Promise.all(byteRanges(size, workerCount).map((range, index) =>
                runWorkerJob({type: 'download', jobId: `range-${index}`, url, ...range}, delta => {
                    received += delta;
                    onProgress(received, size);
                })
            ));
            const output = new Uint8Array(parts.reduce((total, part) => total + part.length, 0));
            let offset = 0;
            for (const part of parts) {
                output.set(part, offset);
                offset += part.length;
            }
            if (output.length !== size) throw new Error('download_size_mismatch');
            return output;
        }
        if (!probe.ok) throw new Error(`download_http_${probe.status}`);
        await probe.body?.cancel();
        let received = 0;
        return runWorkerJob({type: 'download', jobId: 'complete-fallback', url}, delta => {
            received += delta;
            onProgress(received, size || received);
        });
    }
    let received = 0;
    return runWorkerJob({type: 'download', jobId: 'complete', url}, delta => {
        received += delta;
        onProgress(received, size || received);
    });
}

async function verifySHA256(bytes: Uint8Array, expectedHex?: string): Promise<boolean> {
    const expected = String(expectedHex || '').trim().toLowerCase();
    if (!/^[0-9a-f]{64}$/.test(expected)) return false;
    const digest = new Uint8Array(await crypto.subtle.digest('SHA-256', bytes as BufferSource));
    let actual = '';
    for (const value of digest) actual += value.toString(16).padStart(2, '0');
    return actual === expected;
}

export async function convertBrotliUpdateToZip(
    options: ConvertBrotliUpdateOptions,
    onProgress: (phase: string, progress?: number) => void = () => {
    }
): Promise<DownloadVerifiedResult> {
    return downloadVerifiedBrotliUpdate(options, true, onProgress);
}

export async function downloadVerifiedBrotliUpdate(
    options: ConvertBrotliUpdateOptions,
    asZip: boolean = false,
    onProgress: (phase: string, progress?: number) => void = () => {
    }
): Promise<DownloadVerifiedResult> {
    return downloadVerifiedUpdate({...options, format: 'brotli'}, asZip, onProgress);
}

export async function downloadVerifiedUpdate(
    options: ConvertBrotliUpdateOptions,
    asZip: boolean = false,
    onProgress: (phase: string, progress?: number) => void = () => {
    }
): Promise<DownloadVerifiedResult> {
    assertOfficialUpdateURL(options.url);
    const brotli = options.format === 'brotli';
    const expectedSize = Number(options.uncompressedSize) || 0;
    if (!Number.isSafeInteger(expectedSize) || expectedSize < 0 || (brotli && expectedSize === 0) || expectedSize > maxUpdateExecutableSize) {
        throw new Error('invalid_uncompressed_size');
    }
    if (!options.os || !options.arch || options.executableName !== (options.os === 'windows' ? 'renop.exe' : 'renop')) {
        throw new Error('invalid_executable_name');
    }
    const compressed = await downloadPackage(options.url, options.size || 0, (received, total) => {
        const progress = total > 0 ? Math.min(100, Math.round((received / total) * 100)) : 0;
        onProgress('download', progress);
    });
    if (!(await verifySHA256(compressed, options.sha256))) throw new Error('integrity_failed');
    onProgress('convert', 0);
    const zip = await runWorkerJob({
        type: brotli ? (asZip ? 'convert' : 'verify') : 'verify-zip',
        jobId: 'convert',
        data: compressed.buffer as ArrayBuffer,
        executableName: options.executableName,
        expectedSize,
        os: options.os,
        arch: options.arch,
    });
    onProgress('convert', 100);
    return {
        blob: new Blob([zip as BlobPart], {type: asZip || !brotli ? 'application/zip' : 'application/x-brotli'}),
        filename: asZip && brotli ? legacyZipFilename(options.filename) : options.filename
    };
}
