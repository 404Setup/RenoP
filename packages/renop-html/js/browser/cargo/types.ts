/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {LockableResource, ResourceLock} from '../../resource-locks.ts';

export interface CargoDependency {
    name: string;
    package?: string;
    req?: string;
    requirement?: string;
    optional?: boolean;
    target?: string;
    kind?: 'normal' | 'dev' | 'build' | string;
    default_features?: boolean;
    features?: string[];
}

export interface CargoPackageVersion extends LockableResource {
    version: string;
    created_at?: string | number;
    publisher?: string;
    size?: number;
    license?: string;
    rust_version?: string;
    checksum?: string;
    yanked?: boolean;
    admin_yanked?: boolean;
    has_docs?: boolean;
    mirrored?: boolean;
    review_status?: string;
    deps?: CargoDependency[];
    features?: Record<string, string[]>;
    homepage?: string;
    documentation?: string;
    repository_url?: string;
    description?: string;
    locks?: ResourceLock[];
}

export interface CargoPackageSummary extends LockableResource {
    name: string;
    description?: string;
    max_version?: string;
    archived?: boolean;
    admin_archived?: boolean;
    mirrored?: boolean;
    deprecated?: boolean | string;
    permission_level?: number | string;
    super_team_prefix?: string;
    homepage?: string;
    documentation?: string;
    repository_url?: string;
    readme?: string;
    updated_at?: string | number;
    locks?: ResourceLock[];
}

export interface CargoMember {
    login: string;
    user_id?: string;
    level: number | string;
    added_at?: string | number;
}

export interface CargoPackageDetails {
    package: CargoPackageSummary;
    versions?: CargoPackageVersion[];
    members?: CargoMember[];
    administrator?: boolean;
    moderator?: boolean;
}
