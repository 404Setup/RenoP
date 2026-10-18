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
import {
    PublicationQuotaConfig,
    type PublicationQuotaConfigData,
    PublicationQuotaOverrideRequest,
    type PublicationQuotaOverrideRequestData,
    PublicationQuotaStatus,
    type PublicationQuotaStatusData,
} from '@renop/proto';

/**
 * Retrieves publication quota usage, limits, and status for the current authenticated caller.
 */
export async function getOwnPublicationQuota(
    client: RenopClient,
    options?: RequestOptions
): Promise<PublicationQuotaStatusData> {
    return client.requestProto<PublicationQuotaStatusData>(
        'GET',
        '/api/publication-quota',
        null,
        null,
        PublicationQuotaStatus,
        options
    );
}

/**
 * Retrieves publication quota for a specific user (manager or administrator permission required).
 */
export async function getUserPublicationQuota(
    client: RenopClient,
    username: string,
    options?: RequestOptions
): Promise<PublicationQuotaStatusData> {
    return client.requestProto<PublicationQuotaStatusData>(
        'GET',
        `/api/publication-quota/users/${encodeURIComponent(username)}`,
        null,
        null,
        PublicationQuotaStatus,
        options
    );
}

/**
 * Sets or clears a publication quota override for a specific user.
 */
export async function setUserPublicationQuota(
    client: RenopClient,
    username: string,
    req: PublicationQuotaOverrideRequestData,
    options?: RequestOptions
): Promise<PublicationQuotaStatusData> {
    return client.requestProto<PublicationQuotaStatusData, PublicationQuotaOverrideRequestData>(
        'PUT',
        `/api/publication-quota/users/${encodeURIComponent(username)}`,
        req,
        PublicationQuotaOverrideRequest,
        PublicationQuotaStatus,
        options
    );
}

/**
 * Retrieves publication quota for a specific super team (manager or member permission required).
 */
export async function getSuperTeamPublicationQuota(
    client: RenopClient,
    prefix: string,
    options?: RequestOptions
): Promise<PublicationQuotaStatusData> {
    return client.requestProto<PublicationQuotaStatusData>(
        'GET',
        `/api/publication-quota/super-teams/${encodeURIComponent(prefix)}`,
        null,
        null,
        PublicationQuotaStatus,
        options
    );
}

/**
 * Sets or clears a publication quota override for a specific super team.
 */
export async function setSuperTeamPublicationQuota(
    client: RenopClient,
    prefix: string,
    req: PublicationQuotaOverrideRequestData,
    options?: RequestOptions
): Promise<PublicationQuotaStatusData> {
    return client.requestProto<PublicationQuotaStatusData, PublicationQuotaOverrideRequestData>(
        'PUT',
        `/api/publication-quota/super-teams/${encodeURIComponent(prefix)}`,
        req,
        PublicationQuotaOverrideRequest,
        PublicationQuotaStatus,
        options
    );
}

/**
 * Retrieves instance default publication quota policies (manager or administrator permission required).
 */
export async function getPublicationQuotaSettings(
    client: RenopClient,
    options?: RequestOptions
): Promise<PublicationQuotaConfigData> {
    return client.requestProto<PublicationQuotaConfigData>(
        'GET',
        '/api/settings/publication-quota',
        null,
        null,
        PublicationQuotaConfig,
        options
    );
}

/**
 * Updates default publication quota settings for the instance (manager or administrator permission required).
 */
export async function updatePublicationQuotaSettings(
    client: RenopClient,
    cfg: PublicationQuotaConfigData,
    options?: RequestOptions
): Promise<PublicationQuotaConfigData> {
    return client.requestProto<PublicationQuotaConfigData, PublicationQuotaConfigData>(
        'PUT',
        '/api/settings/publication-quota',
        cfg,
        PublicationQuotaConfig,
        PublicationQuotaConfig,
        options
    );
}
