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
    RebuildIndexRequest,
    RepoDetailsResponse,
    RepositorySearchResponse,
    StatusOk,
    VersionsResponse,
} from '@renop/proto';

export class RepositoriesModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Search packages across all repositories or within a specific repository.
     */
    async search(
        query?: string,
        repo?: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof RepositorySearchResponse>> {
        const params = new URLSearchParams();
        if (query) params.set('q', query);
        if (repo) params.set('repo', repo);

        const path = `/api/search${params.toString() ? `?${params.toString()}` : ''}`;
        return this.client.requestProto('GET', path, null, null, RepositorySearchResponse, options);
    }

    /**
     * Retrieve metadata, file tree, and settings for a specific repository.
     */
    async getRepoDetails(
        repo: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof RepoDetailsResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/repositories/${encodeURIComponent(repo)}`,
            null,
            null,
            RepoDetailsResponse,
            options
        );
    }

    /**
     * Retrieve published versions for a specific package in a repository.
     */
    async getVersions(
        repo: string,
        pkg: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof VersionsResponse>> {
        return this.client.requestProto(
            'GET',
            `/api/repositories/${encodeURIComponent(repo)}/packages/${encodeURIComponent(pkg)}/versions`,
            null,
            null,
            VersionsResponse,
            options
        );
    }

    /**
     * Request asynchronous re-indexing of a repository.
     */
    async rebuildIndex(
        repo: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'POST',
            `/api/repositories/${encodeURIComponent(repo)}/rebuild-index`,
            {repository: repo},
            RebuildIndexRequest,
            StatusOk,
            options
        );
    }
}
