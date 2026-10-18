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
    AccountBanRequest,
    type AccountBanRequestData,
    AccountBanResponse,
    type AccountBanResponseData,
    AccountBanStatus,
    type AccountBanStatusData,
    AccountRetirementPlan,
    AccountRetirementRequest,
    AccountRetirementStatus,
    type AccountRetirementStatusData,
    StatusOk,
    UpdateProfilePrivacyRequest,
    type UpdateProfilePrivacyRequestData,
    UserProfileDto,
    type UserProfileDtoData,
    UserProfileLinks,
    type UserProfileLinksData,
    UserProfilesResponse,
    UserSearchResponse,
} from '@renop/proto';

export class UsersModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Retrieve the profile details of the authenticated account.
     */
    async getOwnProfile(
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileDto>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile',
            null,
            null,
            UserProfileDto,
            options
        );
    }

    /**
     * Update profile details for the authenticated account.
     */
    async updateProfile(
        req: UserProfileDtoData,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileDto>> {
        return this.client.requestProto(
            'PUT',
            '/api/auth/profile',
            req,
            UserProfileDto,
            UserProfileDto,
            options
        );
    }

    /**
     * Update external profile links for the authenticated account.
     */
    async updateProfileLinks(
        links: UserProfileLinksData,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileDto>> {
        return this.client.requestProto(
            'PUT',
            '/api/auth/profile/links',
            links,
            UserProfileLinks,
            UserProfileDto,
            options
        );
    }

    /**
     * Update profile privacy settings for the authenticated account.
     */
    async updateProfilePrivacy(
        req: UpdateProfilePrivacyRequestData,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileDto>> {
        return this.client.requestProto(
            'PUT',
            '/api/auth/profile/privacy',
            req,
            UpdateProfilePrivacyRequest,
            UserProfileDto,
            options
        );
    }

    /**
     * Remove the authenticated user's profile photo.
     */
    async deleteOwnAvatar(
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileDto>> {
        return this.client.requestProto(
            'DELETE',
            '/api/auth/profile/avatar',
            null,
            null,
            UserProfileDto,
            options
        );
    }

    /**
     * Synchronize profile avatar from linked GitHub account.
     */
    async syncGitHubAvatar(
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileDto>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/avatar/github',
            null,
            null,
            UserProfileDto,
            options
        );
    }

    /**
     * Fetch public user profiles for a batch of usernames (up to 50).
     */
    async getUserProfiles(
        names: string[],
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfilesResponse>> {
        if (names.length === 0) {
            return {profiles: []};
        }
        const params = new URLSearchParams({names: names.join(',')});
        return this.client.requestProto(
            'GET',
            `/api/auth/users/profiles?${params.toString()}`,
            null,
            null,
            UserProfilesResponse,
            options
        );
    }

    /**
     * Search users by username (manager or admin permissions required).
     */
    async searchUsers(
        query: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserSearchResponse>> {
        const params = new URLSearchParams({q: query});
        return this.client.requestProto(
            'GET',
            `/api/messages/admin/users?${params.toString()}`,
            null,
            null,
            UserSearchResponse,
            options
        );
    }

    /**
     * Retrieve the impact analysis of closing this account.
     */
    async getAccountRetirementPlan(
        options?: RequestOptions
    ): Promise<InferProto<typeof AccountRetirementPlan>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile/retirement',
            null,
            null,
            AccountRetirementPlan,
            options
        );
    }

    /**
     * Permanently schedules account retirement and data deletion.
     */
    async requestAccountRetirement(
        req: { confirm: boolean; reason?: string },
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/retirement',
            req,
            AccountRetirementRequest,
            StatusOk,
            options
        );
    }

    /**
     * Get account suspension (ban) status.
     */
    async getAccountBanStatus(
        username: string,
        options?: RequestOptions
    ): Promise<AccountBanStatusData> {
        return this.client.requestProto<AccountBanStatusData>(
            'GET',
            `/api/users/${encodeURIComponent(username)}/ban`,
            null,
            null,
            AccountBanStatus,
            options
        );
    }

    /**
     * Set or update an account suspension (manager only).
     */
    async setAccountBan(
        username: string,
        req: AccountBanRequestData,
        options?: RequestOptions
    ): Promise<AccountBanResponseData> {
        return this.client.requestProto<AccountBanResponseData, AccountBanRequestData>(
            'PUT',
            `/api/users/${encodeURIComponent(username)}/ban`,
            req,
            AccountBanRequest,
            AccountBanResponse,
            options
        );
    }

    /**
     * Lift an account suspension (manager only).
     */
    async liftAccountBan(
        username: string,
        options?: RequestOptions
    ): Promise<void> {
        await this.client.requestProto(
            'DELETE',
            `/api/users/${encodeURIComponent(username)}/ban`,
            null,
            null,
            null,
            options
        );
    }

    /**
     * Retrieve account retention status and deadlines (manager only).
     */
    async getAccountRetention(
        username: string,
        options?: RequestOptions
    ): Promise<AccountRetirementStatusData> {
        return this.client.requestProto<AccountRetirementStatusData>(
            'GET',
            `/api/users/${encodeURIComponent(username)}/retention`,
            null,
            null,
            AccountRetirementStatus,
            options
        );
    }

    /**
     * Release retained email hold early for a retired account (manager only).
     */
    async releaseAccountEmail(
        username: string,
        options?: RequestOptions
    ): Promise<void> {
        await this.client.requestProto(
            'DELETE',
            `/api/users/${encodeURIComponent(username)}/retention/email`,
            null,
            null,
            null,
            options
        );
    }

    /**
     * Purge audit activity early for a retired account (manager only).
     */
    async purgeAccountAudit(
        username: string,
        options?: RequestOptions
    ): Promise<void> {
        await this.client.requestProto(
            'DELETE',
            `/api/users/${encodeURIComponent(username)}/retention/audit`,
            null,
            null,
            null,
            options
        );
    }

}
