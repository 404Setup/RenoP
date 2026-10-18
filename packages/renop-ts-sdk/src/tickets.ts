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
    CreateReviewMessageRequest,
    type CreateReviewMessageRequestData,
    CreateTicketRequest,
    type CreateTicketRequestData,
    ReviewDecisionRequest,
    type ReviewDecisionRequestData,
    ReviewFileListResponse,
    ReviewMessageDto,
    ReviewMessageListResponse,
    ReviewTaskDto,
    ReviewTaskListResponse,
    SuperTeamTransferReviewRequest,
    type SuperTeamTransferReviewRequestData,
    TicketActionRequest,
    type TicketActionRequestData,
} from '@renop/proto';

export interface ListTicketsQuery {
    view?: string;
    status?: string;
    types?: string;
    limit?: number;
    offset?: number;
}

export interface ListMessagesQuery {
    cursor?: string;
    limit?: number;
}

export class TicketsModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * List paginated review/support tickets visible to the caller.
     */
    async listTickets(
        query?: ListTicketsQuery,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskListResponse>> {
        const params = new URLSearchParams();
        if (query?.view) params.set('view', query.view);
        if (query?.status) params.set('status', query.status);
        if (query?.types) params.set('types', query.types);
        if (query?.limit !== undefined) params.set('limit', String(query.limit));
        if (query?.offset !== undefined) params.set('offset', String(query.offset));

        const qs = params.toString();
        const path = qs ? `/api/tickets?${qs}` : '/api/tickets';
        return this.client.requestProto('GET', path, null, null, ReviewTaskListResponse, options);
    }

    /**
     * Get a ticket or publication review task by ID.
     */
    async getTicket(
        id: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'GET',
            `/api/tickets/${encodeURIComponent(id)}`,
            null,
            null,
            ReviewTaskDto,
            options
        );
    }

    /**
     * Create a new support ticket or report.
     */
    async createTicket(
        request: CreateTicketRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'POST',
            '/api/tickets',
            request,
            CreateTicketRequest,
            ReviewTaskDto,
            options
        );
    }

    /**
     * Transition ticket status or claim a review task.
     */
    async transitionTicket(
        id: string,
        action: TicketActionRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'POST',
            `/api/tickets/${encodeURIComponent(id)}/action`,
            action,
            TicketActionRequest,
            ReviewTaskDto,
            options
        );
    }

    /**
     * Close a support ticket with an outcome reason and comment.
     */
    async closeTicket(
        id: string,
        action: TicketActionRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'POST',
            `/api/tickets/${encodeURIComponent(id)}/close`,
            action,
            TicketActionRequest,
            ReviewTaskDto,
            options
        );
    }

    /**
     * Cancel or delete a pending ticket.
     */
    async cancelTicket(
        id: string,
        options?: RequestOptions
    ): Promise<void> {
        await this.client.requestProto('DELETE', `/api/tickets/${encodeURIComponent(id)}`, null, null, null, options);
    }

    /**
     * Request transfer of a repository resource to a global team.
     */
    async requestSuperTeamTransfer(
        request: SuperTeamTransferReviewRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'POST',
            '/api/tickets/super-team-transfers',
            request,
            SuperTeamTransferReviewRequest,
            ReviewTaskDto,
            options
        );
    }

    /**
     * Request Maven domain or artifact restoration.
     */
    async requestMavenRestoration(
        request: SuperTeamTransferReviewRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'POST',
            '/api/tickets/maven-restorations',
            request,
            SuperTeamTransferReviewRequest,
            ReviewTaskDto,
            options
        );
    }

    /**
     * Approve or reject a review task.
     */
    async decideTicket(
        id: string,
        decision: ReviewDecisionRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewTaskDto>> {
        return this.client.requestProto(
            'POST',
            `/api/tickets/${encodeURIComponent(id)}/decision`,
            decision,
            ReviewDecisionRequest,
            ReviewTaskDto,
            options
        );
    }

    /**
     * List files staged under a publication review task.
     */
    async listFiles(
        id: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewFileListResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/tickets/${encodeURIComponent(id)}/files`,
            null,
            null,
            ReviewFileListResponse,
            options
        );
    }

    /**
     * List messages in a ticket's discussion thread.
     */
    async listMessages(
        id: string,
        query?: ListMessagesQuery,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewMessageListResponse>> {
        const params = new URLSearchParams();
        if (query?.cursor) params.set('cursor', query.cursor);
        if (query?.limit !== undefined) params.set('limit', String(query.limit));

        const qs = params.toString();
        const path = qs
            ? `/api/tickets/${encodeURIComponent(id)}/messages?${qs}`
            : `/api/tickets/${encodeURIComponent(id)}/messages`;

        return this.client.requestProto('GET', path, null, null, ReviewMessageListResponse, options);
    }

    /**
     * Post a new message to a ticket thread.
     */
    async createMessage(
        id: string,
        message: CreateReviewMessageRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ReviewMessageDto>> {
        return this.client.requestProto(
            'POST',
            `/api/tickets/${encodeURIComponent(id)}/messages`,
            message,
            CreateReviewMessageRequest,
            ReviewMessageDto,
            options
        );
    }
}
