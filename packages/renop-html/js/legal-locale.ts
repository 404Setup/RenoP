/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {matchLocaleKey} from '@renop/ui/i18n-util';

export function findTranslationLocale(
    translations: Record<string, unknown> | null | undefined,
    requested: string,
    locales: readonly string[] | string[]
): string | null {
    const keys = Object.keys(translations || {}).sort();
    const exact = keys.find(key => key.toLowerCase() === requested.toLowerCase());
    if (exact) return exact;
    const canonical = matchLocaleKey(requested, locales);
    if (!canonical) return null;
    const primary = keys.find(key => key.toLowerCase() === canonical.toLowerCase());
    return primary || keys.find(key => matchLocaleKey(key, locales) === canonical) || null;
}

export function editLegalTranslation(
    translations: Record<string, Record<string, unknown>>,
    requested: string,
    field: string,
    value: unknown,
    locales: readonly string[] | string[]
): void {
    if (!Object.hasOwn(translations, requested)) {
        const original = findTranslationLocale(translations, requested, locales);
        translations[requested] = {...(original ? translations[original] : {})};
    }
    translations[requested][field] = value;
}
