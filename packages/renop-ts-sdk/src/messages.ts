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
    ClearMessagesResponse,
    MarkAllReadResponse,
    SendNotificationRequest,
    SendNotificationResponse,
    StatusOk,
    UnreadCountResponse,
    UserMessageList,
} from '@renop/proto';

export class MessagesModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Retrieve paginated notification messages.
     */
    async list(
        limit: number = 30,
        cursor: string = '',
        options?: RequestOptions
    ): Promise<InferProto<typeof UserMessageList>> {
        const params = new URLSearchParams();
        if (limit > 0) params.set('limit', String(limit));
        if (cursor) params.set('cursor', cursor);

        const path = `/api/messages${params.toString() ? `?${params.toString()}` : ''}`;
        return this.client.requestProto('GET', path, null, null, UserMessageList, options);
    }

    /**
     * Retrieve the number of unread notification messages.
     */
    async getUnreadCount(options?: RequestOptions): Promise<number> {
        const res = await this.client.requestProto(
            'GET',
            '/api/messages/unread-count',
            null,
            null,
            UnreadCountResponse,
            options
        );
        return Number(res?.unread_count) || 0;
    }

    /**
     * Mark a specific message as read.
     */
    async markRead(
        messageId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'POST',
            `/api/messages/${encodeURIComponent(messageId)}/read`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * Mark all unread messages as read.
     */
    async markAllRead(
        options?: RequestOptions
    ): Promise<InferProto<typeof MarkAllReadResponse>> {
        return this.client.requestProto('POST', '/api/messages/read-all', null, null, MarkAllReadResponse, options);
    }

    /**
     * Delete all notifications for the authenticated user.
     */
    async clearAll(
        options?: RequestOptions
    ): Promise<InferProto<typeof ClearMessagesResponse>> {
        return this.client.requestProto('DELETE', '/api/messages', null, null, ClearMessagesResponse, options);
    }

    /**
     * Send a system notification to users (manager permission required).
     */
    async sendNotification(
        req: { title: string; body: string; recipients?: string[]; all?: boolean },
        options?: RequestOptions
    ): Promise<InferProto<typeof SendNotificationResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/messages/send',
            req,
            SendNotificationRequest,
            SendNotificationResponse,
            options
        );
    }
}
