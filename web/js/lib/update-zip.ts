/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {type Unzipped, unzipSync} from 'fflate';

export function executableFromUpdateZip(
    bytes: Uint8Array,
    executableName: string,
    os: string,
    arch: string
): Uint8Array {
    let count = 0;
    let expanded = 0;
    const extract = (input: Uint8Array, allowNested: boolean): Unzipped => unzipSync(input, {
        filter(file) {
            const name = file.name;
            if (!name || name.includes('\\') || name.startsWith('/') || name.includes(':') || name.split('/').some(part => part === '.' || part === '..')) {
                throw new Error('invalid_update_archive');
            }
            expanded += file.originalSize;
            if (++count > 4096 || expanded > 1024 * 1024 * 1024 || file.originalSize > 512 * 1024 * 1024) throw new Error('package_too_large');
            const basename = name.split('/').at(-1);
            return basename === executableName || (allowNested && (basename?.endsWith(`-${os}-${arch}.zip`) ?? false));
        }
    });
    const files = extract(bytes, true);
    let candidates = Object.entries(files).filter(([name]) => name.split('/').at(-1) === executableName);
    const nested = Object.entries(files).filter(([name]) => name.endsWith('.zip'));
    if (candidates.length && nested.length) throw new Error('invalid_update_archive');
    if (!candidates.length && nested.length === 1) {
        candidates = Object.entries(extract(nested[0][1], false)).filter(([name]) => name.split('/').at(-1) === executableName);
    }
    if (candidates.length !== 1 || nested.length > 1 || !candidates[0][1].length) throw new Error('invalid_update_archive');
    return candidates[0][1];
}
