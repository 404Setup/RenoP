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
import {TrafficQuotaStatus, TrafficQuotaUserOverrideRequest} from '@renop/proto';
import {
    TrafficLogList,
    TrafficResetCardActionResponse,
    TrafficResetCardAssignRequest,
    TrafficResetCardClaim,
    TrafficResetCardList,
    TrafficResetCardRequest,
} from '@renop/proto/traffic';

export class TrafficModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Redeem a traffic quota reset card using its unique code.
     */
    async redeemCard(
        cdkey: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardClaim>> {
        return this.client.requestProto(
            'POST',
            '/api/traffic/cards/redeem',
            {cdkey, confirm: true},
            TrafficResetCardClaim,
            TrafficResetCardClaim,
            options
        );
    }

    /**
     * Retrieve current traffic quota usage and policy status for a user or IP.
     */
    async getStatus(
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        return this.client.requestProto(
            'GET',
            '/api/traffic/quota/status',
            null,
            null,
            TrafficQuotaStatus,
            options
        );
    }

    /**
     * Override a user's traffic quota limit (admin permission required).
     */
    async overrideUserQuota(
        username: string,
        bytesLimit: number,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        return this.client.requestProto(
            'POST',
            `/api/traffic/quota/users/${encodeURIComponent(username)}/override`,
            {username, bytes_limit: bytesLimit},
            TrafficQuotaUserOverrideRequest,
            TrafficQuotaStatus,
            options
        );
    }

    /**
     * Retrieve traffic deduction logs (manager permission required).
     */
    async getLogs(
        cursor?: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficLogList>> {
        const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : '';
        return this.client.requestProto(
            'GET',
            `/api/traffic-quota/logs${query}`,
            null,
            null,
            TrafficLogList,
            options
        );
    }

    /**
     * List traffic reset cards.
     */
    async listResetCards(
        all: boolean = false,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardList>> {
        const query = all ? '?all=1' : '';
        return this.client.requestProto(
            'GET',
            `/api/traffic-quota/cards${query}`,
            null,
            null,
            TrafficResetCardList,
            options
        );
    }

    /**
     * Create traffic reset cards (manager permission required).
     */
    async createResetCards(
        req: InferProto<typeof TrafficResetCardRequest>,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardList>> {
        return this.client.requestProto(
            'POST',
            '/api/traffic-quota/cards',
            req,
            TrafficResetCardRequest,
            TrafficResetCardList,
            options
        );
    }

    /**
     * Claim a traffic reset card using its unique code.
     */
    async claimCard(
        cdkey: string,
        confirm: boolean = true,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardList>> {
        return this.client.requestProto(
            'POST',
            '/api/traffic-quota/cards/claim',
            {cdkey, confirm},
            TrafficResetCardClaim,
            TrafficResetCardList,
            options
        );
    }

    /**
     * Use an available traffic reset card.
     */
    async useResetCard(
        cardId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        return this.client.requestProto(
            'POST',
            `/api/traffic-quota/cards/${encodeURIComponent(cardId)}/use`,
            null,
            null,
            TrafficQuotaStatus,
            options
        );
    }

    /**
     * Revoke an unused traffic reset card (manager permission required).
     */
    async revokeResetCard(
        cardId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardActionResponse>> {
        return this.client.requestProto(
            'DELETE',
            `/api/traffic-quota/cards/${encodeURIComponent(cardId)}`,
            null,
            null,
            TrafficResetCardActionResponse,
            options
        );
    }

    /**
     * Regenerate the redemption key for an unused, unexpired reset card (manager permission required).
     */
    async regenerateResetCardKey(
        cardId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardActionResponse>> {
        return this.client.requestProto(
            'POST',
            `/api/traffic-quota/cards/${encodeURIComponent(cardId)}/regenerate-key`,
            null,
            null,
            TrafficResetCardActionResponse,
            options
        );
    }

    /**
     * Assign an unused, unexpired reset card to a specific user (manager permission required).
     */
    async assignResetCard(
        cardId: string,
        username: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficResetCardActionResponse>> {
        return this.client.requestProto(
            'POST',
            `/api/traffic-quota/cards/${encodeURIComponent(cardId)}/assign`,
            {username},
            TrafficResetCardAssignRequest,
            TrafficResetCardActionResponse,
            options
        );
    }

    /**
     * Retrieve own quota or current IP quota.
     */
    async getOwnQuota(
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        return this.client.requestProto(
            'GET',
            '/api/traffic-quota',
            null,
            null,
            TrafficQuotaStatus,
            options
        );
    }

    /**
     * Retrieve quota status for a specific user.
     */
    async getUserQuota(
        username: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        return this.client.requestProto(
            'GET',
            `/api/traffic-quota/users/${encodeURIComponent(username)}`,
            null,
            null,
            TrafficQuotaStatus,
            options
        );
    }

    /**
     * Set quota override for a user (manager permission required).
     */
    async setUserQuota(
        username: string,
        override: InferProto<typeof TrafficQuotaUserOverrideRequest>,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        return this.client.requestProto(
            'PUT',
            `/api/traffic-quota/users/${encodeURIComponent(username)}`,
            override,
            TrafficQuotaUserOverrideRequest,
            TrafficQuotaStatus,
            options
        );
    }

    /**
     * Retrieve quota status for a specific IP (manager permission required).
     */
    async getIPQuota(
        ip?: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof TrafficQuotaStatus>> {
        const path = ip ? `/api/traffic-quota/ips/${encodeURIComponent(ip)}` : '/api/traffic-quota/ips';
        return this.client.requestProto(
            'GET',
            path,
            null,
            null,
            TrafficQuotaStatus,
            options
        );
    }
}
