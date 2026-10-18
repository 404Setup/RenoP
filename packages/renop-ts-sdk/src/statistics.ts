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

import {RenopClient} from './client.js';
import {RequestOptions} from './types.js';
import {DownloadStatisticsPage, type DownloadStatisticsPageData,} from '@renop/proto';

/**
 * Retrieves paginated download records for the authenticated account across packages.
 */
export async function getStatistics(
    client: RenopClient,
    page: number = 1,
    limit: number = 20,
    options?: RequestOptions
): Promise<DownloadStatisticsPageData> {
    const params = new URLSearchParams({page: String(page), limit: String(limit)});
    return client.requestProto<DownloadStatisticsPageData>(
        'GET',
        `/api/statistics?${params.toString()}`,
        null,
        null,
        DownloadStatisticsPage,
        options
    );
}

/**
 * Retrieves download statistics for a specific user (manager or administrator permission required).
 */
export async function getUserStatistics(
    client: RenopClient,
    username: string,
    page: number = 1,
    limit: number = 20,
    options?: RequestOptions
): Promise<DownloadStatisticsPageData> {
    const params = new URLSearchParams({page: String(page), limit: String(limit)});
    return client.requestProto<DownloadStatisticsPageData>(
        'GET',
        `/api/statistics/users/${encodeURIComponent(username)}?${params.toString()}`,
        null,
        null,
        DownloadStatisticsPage,
        options
    );
}

/**
 * Retrieves instance-wide download metrics (manager or administrator permission required).
 */
export async function getSystemStatistics(
    client: RenopClient,
    page: number = 1,
    limit: number = 20,
    options?: RequestOptions
): Promise<DownloadStatisticsPageData> {
    const params = new URLSearchParams({page: String(page), limit: String(limit)});
    return client.requestProto<DownloadStatisticsPageData>(
        'GET',
        `/api/statistics/system?${params.toString()}`,
        null,
        null,
        DownloadStatisticsPage,
        options
    );
}
