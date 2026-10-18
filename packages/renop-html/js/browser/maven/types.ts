/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import type {LockableResource, ResourceLock} from '../../resource-locks.ts';

export interface MavenDomainHealth {
    locked_at?: number | string;
    status?: string;
    expires_at?: number | string;
    release_at?: number | string;
    checked_at?: number | string;
    provider_id?: string | number;
    provider_type?: string;
}

export interface MavenDomain extends LockableResource {
    domain: string;
    super_team_prefix?: string;
    verification_type?: string;
    verification_host?: string;
    verification_code?: string;
    verified?: boolean;
    verified_at?: number | string;
    created_at?: number | string;
    last_check_at?: number | string;
    closed_at?: number | string;
    release_at?: number | string;
    released?: boolean;
    claim_status?: string;
    claim_verified_at?: number | string;
    member_count?: number;
    repository_count?: number;
    artifact_count?: number;
    permission_level?: number;
    member?: boolean;
    locks?: ResourceLock[];
    health?: MavenDomainHealth;
}

export interface MavenArtifact extends LockableResource {
    group_id: string;
    artifact_id: string;
    domain: string;
    description?: string;
    latest_version?: string;
    version_count?: number;
    total_size?: number;
    mirrored?: boolean;
    deprecated?: boolean;
    version_locked?: boolean;
    super_team_prefix?: string;
    created_at?: number | string;
    updated_at?: number | string;
    publisher?: string;
    permission_level?: number;
    locks?: ResourceLock[];
    readme?: string;
    repository?: string;
}

export interface MavenProjectParent {
    group_id?: string;
    artifact_id?: string;
    version?: string;
}

export interface MavenProjectLicense {
    name?: string;
    url?: string;
}

export interface MavenProjectDeveloper {
    name?: string;
    id?: string;
    organization?: string;
    url?: string;
}

export interface MavenProjectDependency {
    group_id?: string;
    artifact_id?: string;
    version?: string;
    scope?: string;
    type?: string;
    classifier?: string;
    optional?: boolean;
}

export interface MavenProject {
    name?: string;
    description?: string;
    packaging?: string;
    model_version?: string;
    inception_year?: string | number;
    url?: string;
    scm_url?: string;
    organization_name?: string;
    organization_url?: string;
    issue_management_system?: string;
    issue_management_url?: string;
    parent?: MavenProjectParent;
    licenses?: MavenProjectLicense[];
    developers?: MavenProjectDeveloper[];
    dependencies?: MavenProjectDependency[];
    managed_dependency_count?: number;
    dependencies_truncated?: boolean;
}

export interface MavenVersionFile {
    name: string;
    extension?: string;
    classifier?: string;
    size?: number;
    modified_at?: number | string;
    signed?: boolean;
    checksums?: string[];
}

export interface MavenVersion extends LockableResource {
    version: string;
    created_at?: number | string;
    last_modified?: number | string;
    file_count?: number;
    signed_file_count?: number;
    total_file_size?: number;
    size?: number;
    review_status?: string;
    mirrored?: boolean;
    publisher?: string;
    locks?: ResourceLock[];
    files?: MavenVersionFile[];
    files_truncated?: boolean;
}

export interface MavenMember {
    user_id?: string;
    username: string;
    level: number;
}

export interface MavenDomainDetailsResponse {
    domain: MavenDomain;
    members?: MavenMember[];
    administrator?: boolean;
    moderator?: boolean;
}

export interface MavenArtifactDetailsResponse {
    artifact: MavenArtifact;
    project?: MavenProject | null;
    versions?: MavenVersion[];
    file_count?: number;
    signed_file_count?: number;
    total_file_size?: number;
    administrator?: boolean;
    moderator?: boolean;
    can_request_restore?: boolean;
}
