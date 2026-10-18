/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import type {UserProfile} from '../user-profiles.ts';
import type {PublicationQuotaStatusData} from '@renop/proto';
import type {SuperTeamLimits} from '../super-teams.ts';

export interface GPGKey {
    primary_identity?: string;
    fingerprint?: string;
    added_at?: number | string;
    key_expires_at?: number | string;
}

export interface GPGRelease {
    artifact_path?: string;
    status?: string;
    repository?: string;
    signed?: boolean;
    created_at?: string | number;
    failure_reason?: string;
}

export interface GPGReleaseView {
    list: HTMLElement;
    summary: HTMLElement;
    previous: HTMLButtonElement;
    next: HTMLButtonElement;
    offset: number;
    limit: number;
    loading: boolean;
    hasActive: boolean;
    username: string;
}

export interface FidoDevice {
    id: string;
    name: string;
    created_at?: number | string;
}

export interface ProfileMembership {
    name?: string;
    repository?: string;
    description?: string;
    permission_level?: number | string;
    format?: string;
    group_id?: string;
    artifact_id?: string;
}

export interface ProfileSuperTeamItem {
    prefix: string;
    name?: string;
    description?: string;
    level?: number | string;
    visible?: boolean;
}

export interface UserProfileData extends UserProfile {
    user_id?: string;
    username: string;
    nickname?: string;
    own_profile?: boolean;
    private?: boolean;
    private_details?: boolean;
    deleted_at?: number | string;
    created_at?: string;
    maven_domain_count?: number;
    cargo_package_count?: number;
    docker_image_count?: number;
    npm_package_count?: number;
    publication_quota?: PublicationQuotaStatusData | null;
    super_team_limits?: SuperTeamLimits | null;
    administrator_view?: boolean;
    username_changes_remaining?: number;
    username_change_window_resets_at?: number;
}

export type {SettingsSection, ProfileSection} from '../user-profiles.ts';
import type {ProfileSection, SettingsSection} from '../user-profiles.ts';

export interface ParsedProfileRoute {
    username: string;
    section: ProfileSection;
    settingsSection?: SettingsSection;
}
