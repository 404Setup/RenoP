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
    CreateSuperTeamRequest,
    type CreateSuperTeamRequestData,
    ResourceLockDto,
    ResourceLockRequest,
    type ResourceLockRequestData,
    StatusOk,
    SuperTeamDetailsResponse,
    SuperTeamEligibleResponse,
    SuperTeamLimitOverrideRequest,
    type SuperTeamLimitOverrideRequestData,
    SuperTeamLimitStatus,
    SuperTeamListResponse,
    SuperTeamMemberLevelRequest,
    type SuperTeamMemberLevelRequestData,
    SuperTeamMembershipVisibilityRequest,
    type SuperTeamMembershipVisibilityRequestData,
    SuperTeamMembersRequest,
    type SuperTeamMembersRequestData,
    SuperTeamResourcesResponse,
    SuperTeamUserSearchResponse,
    UpdateSuperTeamRequest,
    type UpdateSuperTeamRequestData,
    UserPackageMembershipsResponse,
    UserSuperTeamsResponse,
} from '@renop/proto';

export class SuperTeamsModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * List paginated global teams visible to the caller.
     */
    async listTeams(
        limit: number = 20,
        offset: number = 0,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamListResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/super-teams?limit=${encodeURIComponent(String(limit))}&offset=${encodeURIComponent(String(offset))}`,
            null,
            null,
            SuperTeamListResponse,
            options
        );
    }

    /**
     * Get the caller's current global team limit status.
     */
    async getLimits(
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamLimitStatus>> {
        return this.client.requestProto(
            'GET',
            '/api/super-teams/limits',
            null,
            null,
            SuperTeamLimitStatus,
            options
        );
    }

    /**
     * Get global team limits for a specific user (administrator view).
     */
    async getUserLimits(
        username: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamLimitStatus>> {
        return this.client.requestProto(
            'GET',
            `/api/super-teams/users/${encodeURIComponent(username)}/limits`,
            null,
            null,
            SuperTeamLimitStatus,
            options
        );
    }

    /**
     * Override global team limits for a specific user (administrator action).
     */
    async updateUserLimits(
        username: string,
        req: SuperTeamLimitOverrideRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamLimitStatus>> {
        return this.client.requestProto(
            'PUT',
            `/api/super-teams/users/${encodeURIComponent(username)}/limits`,
            req,
            SuperTeamLimitOverrideRequest,
            SuperTeamLimitStatus,
            options
        );
    }

    /**
     * List eligible global teams the caller can manage.
     */
    async listEligible(
        minimumRole: number = 2,
        limit: number = 100,
        offset: number = 0,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamEligibleResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/super-teams/eligible?minimum_role=${encodeURIComponent(String(minimumRole))}&limit=${encodeURIComponent(String(limit))}&offset=${encodeURIComponent(String(offset))}`,
            null,
            null,
            SuperTeamEligibleResponse,
            options
        );
    }

    /**
     * Search eligible usernames to invite or manage within a global team.
     */
    async searchUsers(
        prefix: string,
        query: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamUserSearchResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/super-teams/${encodeURIComponent(prefix)}/users/search?q=${encodeURIComponent(query)}`,
            null,
            null,
            SuperTeamUserSearchResponse,
            options
        );
    }

    /**
     * Create a new global publishing team.
     */
    async createTeam(
        req: CreateSuperTeamRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/super-teams',
            req,
            CreateSuperTeamRequest,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Get global team details by prefix.
     */
    async getTeam(
        prefix: string,
        manage: boolean = false,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        const query = manage ? '?manage=true' : '';
        return this.client.requestProto(
            'GET',
            `/api/super-teams/${encodeURIComponent(prefix)}${query}`,
            null,
            null,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Update global team metadata (name, description, external links).
     */
    async updateTeam(
        prefix: string,
        req: UpdateSuperTeamRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        return this.client.requestProto(
            'PUT',
            `/api/super-teams/${encodeURIComponent(prefix)}`,
            req,
            UpdateSuperTeamRequest,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Delete an empty global team.
     */
    async deleteTeam(
        prefix: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            `/api/super-teams/${encodeURIComponent(prefix)}`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * List paginated resources (packages or domains) owned by the global team.
     */
    async listResources(
        prefix: string,
        format: string,
        limit: number = 20,
        offset: number = 0,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamResourcesResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/super-teams/${encodeURIComponent(prefix)}/resources?format=${encodeURIComponent(format)}&limit=${encodeURIComponent(String(limit))}&offset=${encodeURIComponent(String(offset))}`,
            null,
            null,
            SuperTeamResourcesResponse,
            options
        );
    }

    /**
     * Add members to a global team.
     */
    async addMembers(
        prefix: string,
        req: SuperTeamMembersRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        return this.client.requestProto(
            'POST',
            `/api/super-teams/${encodeURIComponent(prefix)}/members`,
            req,
            SuperTeamMembersRequest,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Update a member's role level within a global team.
     */
    async updateMemberLevel(
        prefix: string,
        username: string,
        req: SuperTeamMemberLevelRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        return this.client.requestProto(
            'PUT',
            `/api/super-teams/${encodeURIComponent(prefix)}/members/${encodeURIComponent(username)}`,
            req,
            SuperTeamMemberLevelRequest,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Remove a member from a global team.
     */
    async removeMember(
        prefix: string,
        username: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        return this.client.requestProto(
            'DELETE',
            `/api/super-teams/${encodeURIComponent(prefix)}/members/${encodeURIComponent(username)}`,
            null,
            null,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Update the caller's membership visibility for this global team on public profiles.
     */
    async updateVisibility(
        prefix: string,
        req: SuperTeamMembershipVisibilityRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof SuperTeamDetailsResponse>> {
        return this.client.requestProto(
            'PUT',
            `/api/super-teams/${encodeURIComponent(prefix)}/membership/visibility`,
            req,
            SuperTeamMembershipVisibilityRequest,
            SuperTeamDetailsResponse,
            options
        );
    }

    /**
     * Leave a global team.
     */
    async leaveTeam(
        prefix: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'DELETE',
            `/api/super-teams/${encodeURIComponent(prefix)}/membership`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * Acquire a resource lock under a global team.
     */
    async acquireLock(
        prefix: string,
        req: ResourceLockRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof ResourceLockDto>> {
        return this.client.requestProto(
            'POST',
            `/api/super-teams/${encodeURIComponent(prefix)}/locks`,
            req,
            ResourceLockRequest,
            ResourceLockDto,
            options
        );
    }

    /**
     * Release a resource lock under a global team.
     */
    async releaseLock(
        prefix: string,
        name: string,
        version?: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        const versionParam = version ? `&version=${encodeURIComponent(version)}` : '';
        return this.client.requestProto(
            'DELETE',
            `/api/super-teams/${encodeURIComponent(prefix)}/locks?name=${encodeURIComponent(name)}${versionParam}`,
            null,
            null,
            StatusOk,
            options
        );
    }

    /**
     * List global teams visible on a public user profile.
     */
    async getUserSuperTeams(
        username: string,
        limit: number = 12,
        offset: number = 0,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserSuperTeamsResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/users/${encodeURIComponent(username)}/super-teams?limit=${encodeURIComponent(String(limit))}&offset=${encodeURIComponent(String(offset))}`,
            null,
            null,
            UserSuperTeamsResponse,
            options
        );
    }

    /**
     * List package memberships visible on a public user profile.
     */
    async getUserPackageMemberships(
        username: string,
        format: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserPackageMembershipsResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/users/${encodeURIComponent(username)}/memberships?format=${encodeURIComponent(format)}`,
            null,
            null,
            UserPackageMembershipsResponse,
            options
        );
    }
}
