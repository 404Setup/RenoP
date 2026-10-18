/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

// @ts-ignore
import {decompress} from 'brotli-compress/js';
import {zipSync} from 'fflate';

/**
 * Decode one raw Brotli executable and place it in a standard deflated ZIP archive.
 */
export function brotliExecutableToZip(
    compressed: Uint8Array,
    executableName: string,
    expectedSize: number = 0,
    additionalFiles: Record<string, Uint8Array> = {}
): Uint8Array {
    const executable: Uint8Array = decompress(compressed, {});
    if (expectedSize > 0 && executable.length !== expectedSize) throw new Error('uncompressed_size_mismatch');
    return executableToZip(executable, executableName, additionalFiles);
}

export function executableToZip(
    executable: Uint8Array,
    executableName: string,
    additionalFiles: Record<string, Uint8Array> = {}
): Uint8Array {
    if (!['renop', 'renop.exe'].includes(executableName) || Object.hasOwn(additionalFiles, executableName)) {
        throw new Error('invalid_executable_name');
    }
    const windows = String(executableName).toLowerCase().endsWith('.exe');
    type ZippableEntry = Uint8Array | [Uint8Array, { os?: number; attrs?: number }];
    const entry: ZippableEntry = windows ? executable : [executable, {os: 3, attrs: 0o755 << 16}];
    const files: Record<string, ZippableEntry> = {[executableName]: entry, ...additionalFiles};
    return zipSync(files as Parameters<typeof zipSync>[0], {level: 9});
}
