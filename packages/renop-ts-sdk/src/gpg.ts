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
    GpgKeyList,
    GpgKeyReferenceRequest,
    type GpgKeyReferenceRequestData,
    GpgReleaseList,
    StatusOk,
} from '@renop/proto';

export class GPGModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Retrieve the caller's registered OpenPGP/GPG signing keys.
     */
    async listKeys(
        options?: RequestOptions
    ): Promise<InferProto<typeof GpgKeyList>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile/gpg',
            null,
            null,
            GpgKeyList,
            options
        );
    }

    /**
     * Import a GPG key reference by key ID or fingerprint.
     */
    async addKey(
        request: GpgKeyReferenceRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/gpg',
            request,
            GpgKeyReferenceRequest,
            StatusOk,
            options
        );
    }

    /**
     * Revoke or remove a registered GPG key by its fingerprint.
     */
    async deleteKey(
        fingerprint: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            `/api/auth/profile/gpg/${encodeURIComponent(fingerprint)}`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * Retrieve GPG publication verification releases.
     */
    async listReleases(
        limit: number = 20,
        offset: number = 0,
        username?: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof GpgReleaseList>> {
        const params = new URLSearchParams({
            limit: String(Math.max(1, limit)),
            offset: String(Math.max(0, offset)),
        });
        if (username) {
            params.set('username', username);
        }
        return this.client.requestProto(
            'GET',
            `/api/auth/profile/gpg/releases?${params.toString()}`,
            null,
            null,
            GpgReleaseList,
            options
        );
    }
}
