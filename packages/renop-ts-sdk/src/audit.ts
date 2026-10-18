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
import {AuditLogList, StatusOk} from '@renop/proto';

export class AuditModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Retrieve the caller's personal audit activity log entries.
     */
    async getSelfAuditLogs(
        page: number = 1,
        pageSize: number = 20,
        options?: RequestOptions
    ): Promise<InferProto<typeof AuditLogList>> {
        const params = new URLSearchParams({
            page: String(Math.max(1, page)),
            page_size: String(Math.max(1, pageSize)),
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
     * Retrieve audit activity logs for a specific account (manager permission required).
     */
    async getUserAuditLogs(
        username: string,
        page: number = 1,
        pageSize: number = 20,
        options?: RequestOptions
    ): Promise<InferProto<typeof AuditLogList>> {
        const params = new URLSearchParams({
            page: String(Math.max(1, page)),
            page_size: String(Math.max(1, pageSize)),
        });
        return this.client.requestProto(
            'GET',
            `/api/auth/users/${encodeURIComponent(username)}/audit-logs?${params.toString()}`,
            null,
            null,
            AuditLogList,
            options
        );
    }

    /**
     * Retrieve system-wide audit activity logs (administrator permission required).
     */
    async getGlobalAuditLogs(
        page: number = 1,
        pageSize: number = 20,
        options?: RequestOptions
    ): Promise<InferProto<typeof AuditLogList>> {
        const params = new URLSearchParams({
            page: String(Math.max(1, page)),
            page_size: String(Math.max(1, pageSize)),
        });
        return this.client.requestProto(
            'GET',
            `/api/auth/logs?${params.toString()}`,
            null,
            null,
            AuditLogList,
            options
        );
    }

    /**
     * Request deletion of personal audit logs.
     */
    async deleteSelfAuditLogs(
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            '/api/auth/profile/audit-logs',
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * Purge audit activity for a specific account (administrator permission required).
     */
    async deleteUserAuditLogs(
        username: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            `/api/auth/users/${encodeURIComponent(username)}/audit-logs`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * Purge all system-wide audit activity logs (administrator permission required).
     */
    async deleteGlobalAuditLogs(
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            '/api/auth/logs',
            null,
            null,
            StatusOk,
            options
        );
    }
}
