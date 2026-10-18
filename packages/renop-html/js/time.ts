/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export type TimestampInput = number | string | Date | null | undefined;

export interface FormatTimestampOptions {
    dateOnly?: boolean;
    timeOnly?: boolean;
    fallback?: string;
    locale?: string;
    options?: Intl.DateTimeFormatOptions;
}

/**
 * Normalize Unix seconds, Unix milliseconds, Date instances, or date strings.
 */
export function timestampMilliseconds(value: TimestampInput): number {
    if (value instanceof Date) return value.getTime();
    if (value === null || value === undefined || value === '') return Number.NaN;
    const numeric = Number(value);
    if (Number.isFinite(numeric)) return numeric > 1e11 ? numeric : numeric * 1000;
    return Date.parse(String(value));
}

/**
 * Format a supported timestamp using the current locale.
 */
export function formatTimestamp(
    value: TimestampInput,
    {dateOnly = false, timeOnly = false, fallback = '', locale, options}: FormatTimestampOptions = {}
): string {
    const timestamp = timestampMilliseconds(value);
    if (!Number.isFinite(timestamp) || timestamp <= 0) return fallback;
    const date = new Date(timestamp);
    if (timeOnly) return locale || options ? date.toLocaleTimeString(locale, options) : date.toLocaleTimeString();
    if (dateOnly) return locale || options ? date.toLocaleDateString(locale, options) : date.toLocaleDateString();
    return locale || options ? date.toLocaleString(locale, options) : date.toLocaleString();
}
