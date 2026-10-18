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
import {InferProto, RequestOptions} from './types.js';
import {
    AuditLogList,
    InstanceStatus,
    RegistrationConfig,
    RepositoryDownloadStatisticsEntry,
    RepositoryDownloadStatisticsResponse,
    RepositoryPublicationReviewEntry,
    RepositoryPublicationReviewsResponse,
    SuperTeamConfig,
    UpdateRepositoryDownloadStatisticsRequest,
    UpdateRepositoryPublicationReviewRequest,
    UpdateState,
} from '@renop/proto';

export class SystemModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Retrieve operational instance health and hardware metrics.
     */
    async getInstanceStatus(
        options?: RequestOptions
    ): Promise<InferProto<typeof InstanceStatus>> {
        return this.client.requestProto(
            'GET',
            '/api/status/instance',
            null,
            null,
            InstanceStatus,
            options
        );
    }

    /**
     * Retrieve paginated self-audit log entries.
     */
    async getAuditLogs(
        page: number = 1,
        pageSize: number = 20,
        options?: RequestOptions
    ): Promise<InferProto<typeof AuditLogList>> {
        const params = new URLSearchParams({
            page: String(page),
            page_size: String(pageSize),
        });
        return this.client.requestProto(
            'GET',
            `/api/auth/profile/audit-logs?${params.toString()}`,
            null,
            null,
            AuditLogList,
            options
        );
    }

    /**
     * Retrieve current registration configuration and rate limits.
     */
    async getRegistrationSettings(
        options?: RequestOptions
    ): Promise<InferProto<typeof RegistrationConfig>> {
        return this.client.requestProto(
            'GET',
            '/api/settings/registration',
            null,
            null,
            RegistrationConfig,
            options
        );
    }

    /**
     * Update instance-wide registration policy.
     */
    async updateRegistrationSettings(
        cfg: {
            enabled?: boolean;
            ip_limit?: number;
            default_permissions?: string[];
            clear_default_permissions?: boolean;
        },
        options?: RequestOptions
    ): Promise<InferProto<typeof RegistrationConfig>> {
        return this.client.requestProto(
            'PUT',
            '/api/settings/registration',
            cfg,
            RegistrationConfig,
            RegistrationConfig,
            options
        );
    }

    /**
     * Retrieve download counting statistics settings for repositories.
     */
    async getDownloadStatistics(
        options?: RequestOptions
    ): Promise<InferProto<typeof RepositoryDownloadStatisticsResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/settings/repositories/download-statistics',
            null,
            null,
            RepositoryDownloadStatisticsResponse,
            options
        );
    }

    /**
     * Toggle download counting statistics for a repository.
     */
    async updateDownloadStatistics(
        repo: string,
        enabled: boolean,
        options?: RequestOptions
    ): Promise<InferProto<typeof RepositoryDownloadStatisticsEntry>> {
        return this.client.requestProto(
            'PUT',
            `/api/settings/repositories/${encodeURIComponent(repo)}/download-statistics`,
            {enabled},
            UpdateRepositoryDownloadStatisticsRequest,
            RepositoryDownloadStatisticsEntry,
            options
        );
    }

    /**
     * Retrieve publication review policies for all repositories.
     */
    async getPublicationReviews(
        options?: RequestOptions
    ): Promise<InferProto<typeof RepositoryPublicationReviewsResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/settings/repositories/publication-reviews',
            null,
            null,
            RepositoryPublicationReviewsResponse,
            options
        );
    }

    /**
     * Update the publication review policy for a specific repository.
     */
    async updatePublicationReview(
        repo: string,
        policy: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof RepositoryPublicationReviewEntry>> {
        return this.client.requestProto(
            'PUT',
            `/api/settings/repositories/${encodeURIComponent(repo)}/publication-reviews`,
            {policy},
            UpdateRepositoryPublicationReviewRequest,
            RepositoryPublicationReviewEntry,
            options
        );
    }

    /**
     * Retrieve global team limits and creation policies (manager permission required).
     */
    async getSuperTeamSettings(
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamConfig>> {
        return this.client.requestProto(
            'GET',
            '/api/settings/super-teams',
            null,
            null,
            SuperTeamConfig,
            options
        );
    }

    /**
     * Update global team limits and creation policies (manager permission required).
     */
    async updateSuperTeamSettings(
        cfg: InferProto<typeof SuperTeamConfig>,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamConfig>> {
        return this.client.requestProto(
            'PUT',
            '/api/settings/super-teams',
            cfg,
            SuperTeamConfig,
            SuperTeamConfig,
            options
        );
    }

    /**
     * Retrieve the current server updater status.
     */
    async getUpdateStatus(
        options?: RequestOptions
    ): Promise<InferProto<typeof UpdateState>> {
        return this.client.requestProto(
            'GET',
            '/api/updater/status',
            null,
            null,
            UpdateState,
            options
        );
    }

    /**
     * Check for available server updates.
     */
    async checkUpdates(
        options?: RequestOptions
    ): Promise<InferProto<typeof UpdateState>> {
        return this.client.requestProto(
            'POST',
            '/api/updater/check',
            null,
            null,
            UpdateState,
            options
        );
    }

    /**
     * Download and install the latest server update.
     */
    async installUpdate(
        options?: RequestOptions
    ): Promise<InferProto<typeof UpdateState>> {
        return this.client.requestProto(
            'POST',
            '/api/updater/install',
            null,
            null,
            UpdateState,
            options
        );
    }

    /**
     * Restart the server to apply the prepared update.
     */
    async restartAfterUpdate(
        options?: RequestOptions
    ): Promise<InferProto<typeof UpdateState>> {
        return this.client.requestProto(
            'POST',
            '/api/updater/restart',
            null,
            null,
            UpdateState,
            options
        );
    }
}
