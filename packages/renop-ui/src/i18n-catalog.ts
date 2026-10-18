/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {renop} from '@renop/proto/i18n';
import {readResponseBytes} from './response-bytes.ts';

const {KeyIndex, LocaleCatalog} = renop.i18n.v1;
const maxCatalogBytes = 2 << 20;
const maxKeys = 20000;

export interface CreateLocaleLoaderOptions {
    index: string;
    revision: string;
    locales: Record<string, string>;
}

export type LocaleLoader = (locale: string) => Promise<Readonly<Record<string, string>>>;

/** Create a lazy catalog loader that shares the key index and coalesces concurrent language requests. */
export function createLocaleLoader({index, revision, locales}: CreateLocaleLoaderOptions): LocaleLoader {
    let keysPromise: Promise<string[]> | undefined;
    const pending = new Map<string, Promise<Readonly<Record<string, string>>>>();

    const fetchBytes = async (url: string): Promise<Uint8Array> => {
        const response = await fetch(url, {
            credentials: 'omit',
            cache: 'force-cache',
            headers: {Accept: 'application/x-protobuf'},
            signal: AbortSignal.timeout(15000),
        });
        // Keep generic static hosts usable; managed hosts serve .pb with the explicit protobuf media type.
        return readResponseBytes(response, ['application/x-protobuf', 'application/protobuf', 'application/octet-stream'], maxCatalogBytes);
    };

    const loadKeys = (): Promise<string[]> => {
        keysPromise ??= fetchBytes(index).then((bytes) => {
            const data = KeyIndex.decode(bytes);
            const keys = data.keys || [];
            if (data.revision !== revision || keys.length > maxKeys || new Set(keys).size !== keys.length) {
                throw new Error('Invalid locale key index');
            }
            return keys;
        }).catch((error: Error) => {
            keysPromise = undefined;
            throw error;
        });
        return keysPromise;
    };

    return function loadLocale(locale: string): Promise<Readonly<Record<string, string>>> {
        if (!Object.hasOwn(locales, locale)) {
            return Promise.reject(new Error(`unsupported locale: ${locale}`));
        }
        if (!pending.has(locale)) {
            const request = Promise.all([loadKeys(), fetchBytes(locales[locale])]).then(([keys, bytes]) => {
                const data = LocaleCatalog.decode(bytes);
                const values = data.values || [];
                if (data.locale !== locale || data.key_revision !== revision || values.length !== keys.length) {
                    throw new Error('Locale catalog does not match its key index');
                }
                const entries: Record<string, string> = Object.create(null);
                keys.forEach((key, idx) => {
                    entries[key] = values[idx] || '';
                });
                return Object.freeze(entries);
            }).catch((error: Error) => {
                pending.delete(locale);
                throw error;
            });
            pending.set(locale, request);
        }
        return pending.get(locale)!;
    };
}
