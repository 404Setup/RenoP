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

export interface DockerTag extends LockableResource {
    tag: string;
    digest?: string;
    size?: number;
    created_at?: number | string;
    updated_at?: number | string;
    publisher?: string;
    review_status?: string;
    mirrored?: boolean;
    locks?: ResourceLock[];
}

export interface DockerImage extends LockableResource {
    image_name: string;
    private?: boolean;
    description?: string;
    latest_tag?: string;
    tag_count?: number;
    pull_count?: number;
    publisher?: string;
    mirrored?: boolean;
    deprecated?: boolean;
    version_locked?: boolean;
    super_team_prefix?: string;
    locks?: ResourceLock[];
    created_at?: number | string;
    updated_at?: number | string;
    readme?: string;
    pending?: boolean;
}

export interface DockerMember {
    user_id?: string;
    username: string;
    level?: number;
    added_at?: number | string;
}

export interface DockerCatalogImage {
    image_name: string;
    private?: boolean;
    description?: string;
    latest_tag?: string;
    tag_count?: number;
    pull_count?: number;
    publisher?: string;
    mirrored?: boolean;
    deprecated?: boolean;
    updated_at?: number | string;
}

export interface DockerCatalogResponse {
    images?: DockerCatalogImage[];
}

export interface DockerImageDetailsResponse {
    image?: DockerImage;
    tags?: DockerTag[];
    members?: DockerMember[];
    permission_level?: number;
    administrator?: boolean;
    moderator?: boolean;
    total_size?: number;
}

export interface DockerManifestResponse {
    digest?: string;
    media_type?: string;
    config_digest?: string;
    size?: number;
    created_at?: number | string;
    publisher?: string;
    raw_json?: string;
    locks?: ResourceLock[];
}

export interface OciPlatform {
    os?: string;
    architecture?: string;
    variant?: string;
}

export interface OciDescriptor {
    mediaType?: string;
    digest?: string;
    size?: number;
    platform?: OciPlatform;
}

export interface ParsedOciManifest {
    schemaVersion?: number;
    mediaType?: string;
    artifactType?: string;
    config?: OciDescriptor;
    layers: OciDescriptor[];
    manifests: OciDescriptor[];
}
