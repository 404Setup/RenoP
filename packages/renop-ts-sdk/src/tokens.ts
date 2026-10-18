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
import {APITokenIPPolicy, StatusOk} from '@renop/proto';
import {APITokenList, APITokenRequest, APITokenResult, APITokenScopes, APITokenState} from '@renop/proto/security';

export class TokensModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * List API access tokens associated with the authenticated account.
     */
    async list(options?: RequestOptions): Promise<InferProto<typeof APITokenList>> {
        return this.client.requestProto('GET', '/api/auth/tokens', null, null, APITokenList, options);
    }

    /**
     * Create a new scoped API access token.
     */
    async create(
        tokenRequest: { name: string; scopes?: string[]; expires_at?: number },
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenResult>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/tokens',
            tokenRequest,
            APITokenRequest,
            APITokenResult,
            options
        );
    }

    /**
     * Permanently revoke an API access token.
     */
    async revoke(tokenId: string, options?: RequestOptions): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            `/api/auth/tokens/${encodeURIComponent(tokenId)}`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * List profile API tokens belonging to the authenticated account.
     */
    async listProfileTokens(options?: RequestOptions): Promise<InferProto<typeof APITokenList>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile/api-tokens',
            null,
            null,
            APITokenList,
            options
        );
    }

    /**
     * Retrieve available API token scopes and target constraints.
     */
    async getProfileTokenScopes(options?: RequestOptions): Promise<InferProto<typeof APITokenScopes>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile/api-tokens/scopes',
            null,
            null,
            APITokenScopes,
            options
        );
    }

    /**
     * Create a new scoped profile API token.
     */
    async createProfileToken(
        req: InferProto<typeof APITokenRequest>,
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenResult>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/api-tokens',
            req,
            APITokenRequest,
            APITokenResult,
            options
        );
    }

    /**
     * Update an existing profile API token.
     */
    async updateProfileToken(
        tokenId: string,
        req: InferProto<typeof APITokenRequest>,
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenResult>> {
        return this.client.requestProto(
            'PUT',
            `/api/auth/profile/api-tokens/${encodeURIComponent(tokenId)}`,
            req,
            APITokenRequest,
            APITokenResult,
            options
        );
    }

    /**
     * Permanently delete a profile API token.
     */
    async deleteProfileToken(tokenId: string, options?: RequestOptions): Promise<void> {
        await this.client.requestProto(
            'DELETE',
            `/api/auth/profile/api-tokens/${encodeURIComponent(tokenId)}`,
            null,
            null,
            null,
            options
        );
    }

    /**
     * Rotate the secret of a profile API token.
     */
    async rotateProfileToken(
        tokenId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenResult>> {
        return this.client.requestProto(
            'POST',
            `/api/auth/profile/api-tokens/${encodeURIComponent(tokenId)}/rotate`,
            null,
            null,
            APITokenResult,
            options
        );
    }

    /**
     * Enable or disable a profile API token.
     */
    async setProfileTokenState(
        tokenId: string,
        disabled: boolean,
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenState>> {
        return this.client.requestProto(
            'PUT',
            `/api/auth/profile/api-tokens/${encodeURIComponent(tokenId)}/state`,
            {disabled},
            APITokenState,
            APITokenState,
            options
        );
    }

    /**
     * Retrieve IP policy restrictions for a profile API token.
     */
    async getProfileTokenIPPolicy(
        tokenId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenIPPolicy>> {
        return this.client.requestProto(
            'GET',
            `/api/auth/profile/api-tokens/${encodeURIComponent(tokenId)}/ip-policy`,
            null,
            null,
            APITokenIPPolicy,
            options
        );
    }

    /**
     * Update IP policy restrictions for a profile API token.
     */
    async setProfileTokenIPPolicy(
        tokenId: string,
        policy: InferProto<typeof APITokenIPPolicy>,
        options?: RequestOptions
    ): Promise<InferProto<typeof APITokenIPPolicy>> {
        return this.client.requestProto(
            'PUT',
            `/api/auth/profile/api-tokens/${encodeURIComponent(tokenId)}/ip-policy`,
            policy,
            APITokenIPPolicy,
            APITokenIPPolicy,
            options
        );
    }
}
