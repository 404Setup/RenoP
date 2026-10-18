/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export type ProtoWirePrimitive = string | number | boolean | null | undefined | Uint8Array | Function;
export type ProtoWireValue = ProtoWirePrimitive | ProtoWirePrimitive[] | { [key: string]: ProtoWirePrimitive | object };
export type ProtoWireObject = Record<string, ProtoWireValue>;

export interface ProtoCodec<T> {
    encode(message: T | ProtoWireObject, writer?: { finish(): Uint8Array }): { finish(): Uint8Array };

    decode(reader: Uint8Array | { [k: string]: ProtoWireValue }, length?: number): T;

    toObject?(message: T, options?: ProtoWireObject): ProtoWireObject;

    fromObject?(object: ProtoWireObject): T;

    verify?(message: ProtoWireObject): string | null;
}

export interface UpdateStateData {
    status?: string;
    latest_version?: string;
    download_url?: string;
    progress?: number;
    error_message?: string;
    size?: number | string;
    estimated_disk_space?: number | string;
    release_date?: string;
    release_notes?: string;
    commit_sha?: string;
    is_release?: boolean;
    has_update?: boolean;
}

export interface DemoInfoData {
    enabled?: boolean;
    temporary?: boolean;
    username?: string;
    password?: string;
}

export interface StatusOkData {
    status?: string;
}

export interface ErrorMessageData {
    error?: string;
}

export interface TableStatData {
    name?: string;
    row_count?: number | string;
    size_bytes?: number | string;
    reclaimable?: boolean;
}

export interface InstanceStatusData {
    version?: string;
    development?: boolean;
    uptime?: number | string;
    used_memory?: number | string;
    total_memory?: number | string;
    renop_used_disk?: number | string;
    disk_used?: number | string;
    disk_total?: number | string;
    used_threads?: number | string;
    available_threads?: number | string;
    total_threads?: number | string;
    architecture?: string;
    os?: string;
    logical_cores?: number;
    physical_cores?: number;
    failures_count?: number | string;
    update_state?: UpdateStateData;
    vss_memory?: number | string;
    debug_mode?: boolean;
    database_used_bytes?: number | string;
    cache_used_bytes?: number | string;
    software_version?: string;
    release_version?: string;
    build_version?: string;
    network_inbound_bytes?: number | string;
    network_outbound_bytes?: number | string;
    network_inbound_rate_bps?: number | string;
    network_outbound_rate_bps?: number | string;
    active_connections?: number | string;
}

export interface StatusSnapshotData {
    timestamp?: number | string;
    used_memory?: number | string;
    used_threads?: number | string;
    open_files?: number | string;
    vss_memory?: number | string;
}

export interface StatusSnapshotListData {
    snapshots?: StatusSnapshotData[];
}

export interface AccessTokenIdentifierData {
    type?: string;
    value?: number;
}

export interface AccountBanData {
    reason?: string;
    created_at?: number | string;
    expires_at?: number | string | null;
    reason_code?: string;
}

export interface AccessTokenDtoData {
    identifier?: AccessTokenIdentifierData;
    name?: string;
    created_at?: string;
    description?: string;
    expires_at?: number | string | null;
    tokens?: string[];
    permissions?: string[];
    ban?: AccountBanData;
    deleted_at?: number | string;
}

export interface AccessTokenPermissionData {
    identifier?: string;
    shortcut?: string;
}

export interface RoutePermissionData {
    identifier?: string;
    shortcut?: string;
}

export interface RouteData {
    path?: string;
    permission?: RoutePermissionData;
}

export interface ProfileLinkVisibilityData {
    github?: boolean;
    gitlab?: boolean;
}

export interface ProviderProfileLinkData {
    name?: string;
    url?: string;
}

export interface UserProfileLinksData {
    website?: string;
    github?: string;
    discord?: string;
    custom_name?: string;
    custom_url?: string;
    providers?: ProviderProfileLinkData[];
    visibility?: ProfileLinkVisibilityData;
}

export interface UserProfileDtoData {
    private?: boolean;
    user_id?: string;
    username?: string;
    nickname?: string;
    created_at?: string;
    own_profile?: boolean;
    private_details?: boolean;
    administrator_view?: boolean;
    username_changes_remaining?: number;
    username_change_window_resets_at?: number | string;
    maven_domain_count?: number;
    cargo_package_count?: number;
    docker_image_count?: number;
    npm_package_count?: number;
    links?: UserProfileLinksData;
    avatar_url?: string;
    avatar_max_size_bytes?: number;
    deleted_at?: number | string;
}

export interface SessionDetailsData {
    access_token?: AccessTokenDtoData;
    permissions?: AccessTokenPermissionData[];
    routes?: RouteData[];
    session_token?: string;
    profile?: UserProfileDtoData;
    user_id?: string;
    locale?: string;
    unread_count?: number | string | null;
}

export interface SessionDtoData {
    public_id?: string;
    username?: string;
    ip?: string;
    user_agent?: string;
    created_at?: number | string;
    last_active?: number | string;
    expires_at?: number | string;
    current?: boolean;
    login_method?: string;
    recent_ips?: string[];
}

export interface SessionListData {
    sessions?: SessionDtoData[];
    next_cursor?: string;
}

export interface AccessTokenListData {
    tokens?: AccessTokenDtoData[];
}

export interface LoginRequestData {
    name?: string;
    secret?: string;
    encrypted_secret?: string;
}

export interface LoginPublicKeyResponseData {
    public_key?: string;
    algorithm?: string;
}

export interface EmailLoginStatusResponseData {
    enabled?: boolean;
}

export interface EmailLoginRequestData {
    email?: string;
}

export interface EmailLoginConfirmRequestData {
    email?: string;
    code?: string;
}

export interface UserProfileLocaleResponseData {
    user_id?: string;
    username?: string;
    locale?: string;
}

export interface UpdateUserProfileLocaleRequestData {
    user_id?: string;
    locale?: string;
}

export interface FidoDeviceDtoData {
    id?: string;
    username?: string;
    name?: string;
    created_at?: number | string;
}

export interface FidoDeviceListData {
    devices?: FidoDeviceDtoData[];
}

export interface AccountRetirementRequestData {
    confirmation?: string;
}

export interface AccountRetirementPlanData {
    username?: string;
    eligible?: boolean;
    protected_role?: boolean;
    super_team_owner_count?: number;
    maven_domain_owner_count?: number;
    package_owner_count?: number;
    pending_review_count?: number;
}

export interface UserProfilesResponseData {
    profiles?: UserProfileDtoData[];
}

export interface UserSearchResponseData {
    users?: string[];
}

export interface UpdatePasswordRequestData {
    new_password?: string;
    factor?: string;
    totp_code?: string;
    challenge_id?: string;
    passkey_credential?: Uint8Array;
    email_code?: string;
}

export interface GenerateTokenResponseData {
    token?: string;
}

export interface CreateAccessTokenRequestData {
    permissions?: string[];
    new_name?: string;
    secret?: string;
    is_create?: boolean;
    nickname?: string;
}

export interface CreateAccessTokenResponseData {
    access_token?: AccessTokenDtoData;
    secret?: string;
}

export interface LogoutResponseData {
    local_revoked?: boolean;
    provider?: string;
    provider_status?: string;
}

export interface LoginApprovalRequestData {
    account?: string;
    challenge?: string;
    allow?: boolean;
}

export interface IPQueryResponseData {
    ip?: string;
    country?: string;
    country_code?: string;
    region?: string;
    city?: string;
    isp?: string;
    source?: string;
    vendor?: string;
    proxy?: boolean;
    abuse?: boolean;
    hosting?: boolean;
    network?: string;
    asn?: number;
    latitude?: number;
    longitude?: number;
    coordinates?: boolean;
    district?: string;
}

export interface LoginSecurityAddressData {
    location?: IPQueryResponseData;
    successful_days?: number;
    last_seen?: number | string;
    common?: boolean;
}

export interface LoginSecurityStatusData {
    addresses?: LoginSecurityAddressData[];
    proxy_observed?: boolean;
    approved_devices?: number;
    pending_challenges?: number;
    inferred_real_locations?: IPQueryResponseData[];
}

export interface APITokenTargetValuesData {
    values?: string[];
}

export interface IPPolicyRuleData {
    kind?: string;
    value?: string;
    latitude?: number;
    longitude?: number;
    radius_km?: number;
}

export interface APITokenIPPolicyData {
    enabled?: boolean;
    common_nearby?: boolean;
    rules?: IPPolicyRuleData[];
}

export interface APITokenRequestData {
    name?: string;
    scopes?: string[];
    targets?: Record<string, APITokenTargetValuesData>;
    expires_at?: number | string | null;
}

export interface APITokenDetailsData {
    id?: string;
    name?: string;
    scopes?: string[];
    targets?: Record<string, APITokenTargetValuesData>;
    created_at?: number | string;
    expires_at?: number | string | null;
    disabled?: boolean;
    ip_policy?: APITokenIPPolicyData;
}

export interface APITokenListData {
    tokens?: APITokenDetailsData[];
    limit?: number;
}

export interface APITokenResultData {
    token?: APITokenDetailsData;
    secret?: string;
}

export interface SecurityVerificationRequestData {
    factor?: string;
    totp_code?: string;
    challenge_id?: string;
    passkey_credential?: Uint8Array;
    method?: string;
    path?: string;
    request_body?: Uint8Array;
}

export interface SecurityVerificationResponseData {
    verification_id?: string;
}

export interface SecurityPasskeyResponseData {
    challenge_id?: string;
    options?: Uint8Array;
    expires_at?: number | string;
}

export interface UserMessageDtoData {
    id?: string;
    recipient?: string;
    sender?: string;
    kind?: string;
    severity?: string;
    title?: string;
    body?: string;
    payload?: string;
    action_kind?: string;
    action_status?: string;
    created_at?: number | string;
    read_at?: number | string;
    acted_at?: number | string;
    expires_at?: number | string;
}

export interface UserMessageListData {
    messages?: UserMessageDtoData[];
    unread_count?: number;
    next_cursor?: string;
}

export interface UnreadCountResponseData {
    unread_count?: number;
}

export interface MarkAllReadResponseData {
    ok?: boolean;
    updated?: number | string;
}

export interface ClearMessagesResponseData {
    ok?: boolean;
    deleted?: number | string;
}

export interface RepositorySearchResultData {
    name?: string;
    format?: string;
    type?: string;
    description?: string;
    package_count?: number;
    latest_version?: string;
    updated_at?: number | string;
}

export interface RepositorySearchResponseData {
    results?: RepositorySearchResultData[];
    total?: number;
}

export interface RepoDetailsResponseData {
    name?: string;
    format?: string;
    type?: string;
    description?: string;
    created_at?: number | string;
    updated_at?: number | string;
    file_count?: number;
    total_size_bytes?: number | string;
}

export interface VersionsResponseData {
    versions?: string[];
    latest?: string;
}

export interface LatestVersionResponseData {
    version?: string;
}

export interface RepositoryDownloadStatisticsEntryData {
    repo?: string;
    package?: string;
    version?: string;
    downloads?: number | string;
    date?: string;
}

export interface RepositoryDownloadStatisticsResponseData {
    entries?: RepositoryDownloadStatisticsEntryData[];
    total_downloads?: number | string;
}

export interface RepositoryPublicationReviewEntryData {
    id?: string;
    repo?: string;
    package?: string;
    version?: string;
    submitter?: string;
    status?: string;
    created_at?: number | string;
    reviewed_at?: number | string;
    rejection_reason?: string;
}

export interface RepositoryPublicationReviewsResponseData {
    reviews?: RepositoryPublicationReviewEntryData[];
    total?: number;
}

export interface UpdateRepositoryPublicationReviewRequestData {
    policy?: string;
}

export interface TrafficResetCardClaimData {
    cdkey?: string;
    confirm?: boolean;
}

export interface TrafficResetCardData {
    id?: string;
    kind?: string;
    automatic?: boolean;
    expires_at?: number | string;
    penalties?: number;
    hourly_bytes?: number | string;
    daily_bytes?: number | string;
    monthly_bytes?: number | string;
    extra_validity_seconds?: number | string;
    file_limit?: number | string;
    byte_limit?: number | string;
    publication_limit?: number | string;
    cdkey?: string;
    traffic_bytes?: number | string;
    used?: boolean;
    created_at?: number | string;
    used_at?: number | string;
    used_by?: string;
    owner_username?: string;
    claimed?: boolean;
    has_key?: boolean;
}

export interface TrafficResetCardListData {
    cards?: TrafficResetCardData[];
    cdkey?: string;
}

export interface AuditLogEntryDtoData {
    id?: number | string;
    username?: string;
    operator?: string;
    auth_method?: string;
    session_id?: string;
    ip?: string;
    action?: string;
    details?: string;
    created_at?: number | string;
}

export interface AuditLogListData {
    logs?: AuditLogEntryDtoData[];
    entries?: AuditLogEntryDtoData[];
    page?: number;
    page_size?: number;
    total?: number;
    has_more?: boolean;
}

// MFA Protobuf Messages
export interface MFAChallengeResponseData {
    totp?: boolean;
    passkey?: boolean;
    expires_at?: number | string;
}

export interface MFAVerifyTOTPRequestData {
    code?: string;
}

export interface MFAPasskeyBeginResponseData {
    options?: Uint8Array;
}

export interface MFAPasskeyFinishRequestData {
    credential?: Uint8Array;
}

export interface TOTPSetupResponseData {
    id?: string;
    secret?: string;
    uri?: string;
    qr_data_url?: string;
    expires_at?: number | string;
}

export interface TOTPConfirmRequestData {
    id?: string;
    code?: string;
}

export interface UpdateMFASettingsRequestData {
    passkey_second_factor?: boolean;
    totp_enabled?: boolean;
}

export interface PreviousPrimaryEmailData {
    email?: string;
    expires_at?: number | string;
}

export interface AccountSecurityResponseData {
    email?: string;
    previous_primary_emails?: PreviousPrimaryEmailData[];
    email_aliases?: string[];
    security_hold_until?: number | string;
    recovery_generated_at?: number | string;
    recovery_code_count?: number;
    recovery_codes_remaining?: number;
    fido_device_count?: number;
    oauth_identity_count?: number;
    totp_enabled?: boolean;
    passkey_second_factor?: boolean;
    email_verification_required?: boolean;
    password_login_enabled?: boolean;
    password_configured?: boolean;
    github_linked?: boolean;
    can_disable_password_login?: boolean;
}

export interface CaptchaConfigResponseData {
    provider?: string;
    site_key?: string;
    mode?: string;
    enabled?: boolean;
    scopes?: Record<string, boolean>;
    friendly_region?: string;
}

export interface CaptchaVerifyRequestData {
    scope?: string;
    provider?: string;
    site_key?: string;
    response?: string;
}

export interface CaptchaVerifyResponseData {
    proof?: string;
    expires_in?: number;
}

export interface RegistrationIntervalData {
    value?: number | string;
    unit?: string;
}

export interface RegistrationConfigData {
    enabled?: boolean;
    ip_limit?: number | string;
    ip_interval?: RegistrationIntervalData;
    provider_cooldown?: RegistrationIntervalData;
    default_permissions?: string[];
}

export interface PublicationQuotaStatusData {
    owner_type?: string;
    owner_key?: string;
    file_limit?: number | string;
    byte_limit?: number | string;
    publication_limit?: number | string;
    period?: string;
    period_start?: number | string;
    period_end?: number | string;
    files_used?: number | string;
    bytes_used?: number | string;
    publications_used?: number | string;
    files_reserved?: number | string;
    bytes_reserved?: number | string;
    publications_reserved?: number | string;
    inherited?: boolean;
    unlimited?: boolean;
}

export interface PublicationQuotaOverrideRequestData {
    file_limit?: number | string | null;
    byte_limit?: number | string | null;
    publication_limit?: number | string | null;
    period?: string | null;
    unlimited?: boolean | null;
}

export interface DownloadStatisticRecordData {
    username?: string;
    repository?: string;
    format?: string;
    namespace?: string;
    package?: string;
    version?: string;
    count?: number | string;
    bytes?: number | string;
    updated_at?: number | string;
}

export interface DownloadStatisticsPageData {
    group_by?: string;
    count?: number | string;
    bytes?: number | string;
    records?: DownloadStatisticRecordData[];
    total?: number;
    limit?: number;
    offset?: number;
}

export interface PasswordResetStatusResponseData {
    enabled?: boolean;
}

export interface PasswordResetRequestData {
    email?: string;
}

export interface PasswordResetConfirmRequestData {
    email?: string;
    code?: string;
    new_password?: string;
}

export interface PasswordResetConfirmResponseData {
    status?: string;
    username?: string;
}

export interface MailReceiptData {
    id?: string;
    status?: string;
    ticket?: string;
}

export interface AccountRetirementPlanData {
    username?: string;
    eligible?: boolean;
    protected_role?: boolean;
    super_team_owner_count?: number;
    maven_domain_owner_count?: number;
    package_owner_count?: number;
    pending_review_count?: number;
}

export interface AccountBanStatusData {
    ban?: AccountBanData;
    ip_count?: number;
    protected_role?: boolean;
}

export interface AccountBanRequestData {
    reason_code?: string;
    reason?: string;
    expires_at?: number | string | null;
    ban_ip?: boolean | null;
}

export interface AccountBanResponseData {
    ban?: AccountBanData;
}

export interface AccountRetirementStatusData {
    username?: string;
    deleted_at?: number | string;
    email_release_at?: number | string;
    email_released_at?: number | string | null;
    audit_purge_at?: number | string;
    audit_purged_at?: number | string | null;
}

export interface AccountIPBansResponseData {
    ips?: string[];
}

export interface BanAccountIPRequestData {
    ip?: string;
    username?: string;
}

export interface SendNotificationRequestData {
    recipients?: string[];
    all?: boolean;
    severity?: string;
    title?: string;
    body?: string;
    session_id?: string;
}

export interface SendNotificationResponseData {
    ok?: boolean;
    sent?: number | string;
}

export interface RepositorySearchResultData {
    name?: string;
    path?: string;
    type?: string;
    description?: string;
    latest_version?: string;
    size?: number | string;
    modified_at?: number | string;
}

export interface MavenDomainConfigData {
    release_value?: number;
    release_unit?: string;
}

export interface SuperTeamConfigData {
    create_limit?: number;
    join_limit?: number;
}

export interface PublicationQuotaConfigData {
    file_limit?: number | string;
    byte_limit?: number | string;
    publication_limit?: number | string;
    period?: string;
}

export interface ProfileLinkVisibilityData {
    github?: boolean;
    gitlab?: boolean;
}

export interface ProviderProfileLinkData {
    name?: string;
    url?: string;
}

export interface UserProfileLinksData {
    website?: string;
    github?: string;
    discord?: string;
    custom_name?: string;
    custom_url?: string;
    providers?: ProviderProfileLinkData[];
    visibility?: ProfileLinkVisibilityData | null;
}

export interface UserProfileDtoData {
    private?: boolean;
    user_id?: string;
    username?: string;
    nickname?: string;
    created_at?: string;
    own_profile?: boolean;
    private_details?: boolean;
    administrator_view?: boolean;
    username_changes_remaining?: number;
    username_change_window_resets_at?: number | string;
    maven_domain_count?: number;
    cargo_package_count?: number;
    docker_image_count?: number;
    npm_package_count?: number;
    links?: UserProfileLinksData;
    avatar_url?: string;
    avatar_max_size_bytes?: number;
    deleted_at?: number | string;
}

export interface GitRepoPolicyResponseData {
    mode?: string;
    max_version_size_bytes?: number | string;
    max_daily_traffic_bytes?: number | string;
    retain_latest_workflow_runs?: boolean;
    retain_latest_releases?: boolean;
    quota_request_cooldown_hours?: number;
    super_team_prefix?: string;
    owner?: string;
    registered_repos?: string[];
    daily_traffic_today_bytes?: number | string;
    target_repo?: string;
    is_locked?: boolean;
}

export interface GitRepoRegisterRequestData {
    target_repo?: string;
}

export interface GitRepoQuotaRequestData {
    target_repo?: string;
    max_version_size_bytes?: number | string;
    max_daily_traffic_bytes?: number | string;
    retain_latest_workflow_runs?: boolean;
    retain_latest_releases?: boolean;
    reason?: string;
}

export interface GitRepoSetPolicyRequestData {
    mode?: string;
    max_version_size_bytes?: number | string;
    max_daily_traffic_bytes?: number | string;
    retain_latest_workflow_runs?: boolean;
    retain_latest_releases?: boolean;
    quota_request_cooldown_hours?: number;
    super_team_prefix?: string;
    owner?: string;
}

export interface PackageDeprecateRequestData {
    name?: string;
    group?: string;
    artifact?: string;
    reason?: string;
}

export interface NativeMemberMutateRequestData {
    name?: string;
    username?: string;
    level?: number;
}

export interface GitRepoSetLockRequestData {
    target_repo?: string;
    version?: string;
    reason?: string;
}

export interface DatabaseStatsResponseData {
    driver?: string;
    total_size_bytes?: number | string;
    tables?: TableStatData[];
    reclaimable_rows?: number | string;
    reclaimable_bytes?: number | string;
}

export interface DatabaseCleanupResponseData {
    cleaned_rows?: number | string;
    reclaimed_bytes?: number | string;
}

export interface StorageItemData {
    category?: string;
    name?: string;
    size_bytes?: number | string;
    count?: number;
}

export interface StorageStatsResponseData {
    renop_used_bytes?: number | string;
    disk_used_bytes?: number | string;
    disk_total_bytes?: number | string;
    disk_free_bytes?: number | string;
    temp_files_count?: number;
    temp_files_bytes?: number | string;
    updater_residuals_count?: number;
    updater_residuals_bytes?: number | string;
    items?: StorageItemData[];
}

export interface StorageCleanupResponseData {
    cleaned_files?: number;
    reclaimed_bytes?: number | string;
}

export interface CacheStatsResponseData {
    total_bytes?: number | string;
    entries_count?: number;
    mode?: string;
    file_cache_bytes?: number | string;
    native_index_bytes?: number | string;
    db_cache_entries?: number;
    db_cache_bytes?: number | string;
    remote_cache_bytes?: number | string;
}

export interface CachePurgeResponseData {
    reclaimed_bytes?: number | string;
    success?: boolean;
}

export interface TrafficTierConfigData {
    hourly_limit_mb?: number;
    daily_limit_mb?: number;
    monthly_limit_mb?: number;
    hourly_enabled?: boolean;
    daily_enabled?: boolean;
    monthly_enabled?: boolean;
    recovery_amount_mb?: number;
    recovery_interval_s?: number | string;
}

export interface EnhancedTrafficConfigData {
    enabled?: boolean;
    anonymous_percent?: number;
    ipv4_slash24?: number;
    ipv4_slash23?: number;
    ipv4_slash16?: number;
}

export interface TrafficLimitConfigData {
    unauthenticated?: TrafficTierConfigData;
    authenticated?: TrafficTierConfigData;
    multi_thread_multiplier?: number;
    stream_timeout_seconds?: number | string;
    enhanced?: EnhancedTrafficConfigData;
}

export interface TrafficTierDtoData {
    limit_mb?: number;
    remaining_mb?: number;
    used_mb?: number;
    enabled?: boolean;
}

export interface TrafficQuotaStatusData {
    subject_type?: string;
    subject_key?: string;
    unlimited?: boolean;
    hourly?: TrafficTierDtoData;
    daily?: TrafficTierDtoData;
    monthly?: TrafficTierDtoData;
    recovery_amount_mb?: number;
    recovery_interval_s?: number | string;
    multi_thread_multiplier?: number;
}

export interface TrafficQuotaUserOverrideRequestData {
    hourly_limit_mb?: number | null;
    daily_limit_mb?: number | null;
    monthly_limit_mb?: number | null;
    hourly_enabled?: boolean | null;
    daily_enabled?: boolean | null;
    monthly_enabled?: boolean | null;
    recovery_amount_mb?: number | null;
    recovery_interval_s?: number | string | null;
    unlimited?: boolean | null;
}

export interface UpdateTargetData {
    os?: string;
    arch?: string;
    file?: string;
    sha256?: string;
    size?: number | string;
    uncompressed_size?: number | string;
    format?: string;
    executable?: string;
}

export interface UpdateReleaseEntryData {
    version?: string;
    commit?: string;
    build_version?: string;
    channel?: string;
    published_at?: string;
    changelog?: string;
    changelogs?: Record<string, string>;
    downloadable?: boolean;
    supported_targets?: UpdateTargetData[];
}

export interface UpdateInfoData {
    latest_release_build_version?: string;
    latest_release_index?: number;
    latest_nightly_build_version?: string;
    latest_nightly_index?: number;
    releases?: UpdateReleaseEntryData[];
}

export interface IPDatabaseConfigData {
    mode?: string;
    vendor?: string;
    api_endpoint?: string;
    api_key?: string;
    cache_ttl_seconds?: number | string;
    mmdb_loaded?: boolean;
    mmdb_filename?: string;
    mmdb_file_size?: number | string;
    mmdb_uploaded_at?: number | string;
    api_key_configured?: boolean;
    clear_api_key?: boolean;
}

export interface IPQueryResponseData {
    ip?: string;
    country?: string;
    country_code?: string;
    region?: string;
    city?: string;
    isp?: string;
    source?: string;
    vendor?: string;
    proxy?: boolean;
    abuse?: boolean;
    hosting?: boolean;
    network?: string;
    asn?: number;
    latitude?: number;
    longitude?: number;
    coordinates?: boolean;
    district?: string;
}

export interface OAuthServerSettingsData {
    enabled?: boolean;
    issuer?: string;
}

export interface OAuthClientMetadataData {
    name?: string;
    description?: string;
    website_url?: string;
    privacy_url?: string;
    redirect_uris?: string[];
    scopes?: string[];
    public_client?: boolean;
}

export interface OAuthApplicationData {
    id?: string;
    owner_id?: string;
    owner_username?: string;
    owner_nickname?: string;
    revision?: number | string;
    approved?: OAuthClientMetadataData;
    pending?: OAuthClientMetadataData;
    disabled?: boolean;
    secret_configured?: boolean;
    created_at?: number | string;
}

export interface OAuthApplicationRequestData {
    metadata?: OAuthClientMetadataData;
    revision?: number | string;
}

export interface OAuthApplicationResultData {
    application?: OAuthApplicationData;
    client_secret?: string;
}

export interface OAuthApplicationListData {
    applications?: OAuthApplicationData[];
}

export interface OAuthApplicationActionData {
    revision?: number | string;
    action?: string;
}

export interface OAuthAuthorizationDetailsData {
    application?: OAuthClientMetadataData;
    client_id?: string;
    revision?: number | string;
    scopes?: string[];
    intent?: string;
    redirect_uri?: string;
}

export interface OAuthConsentRequestData {
    intent?: string;
    approved?: boolean;
}

export interface OAuthRedirectData {
    location?: string;
}

export interface OAuthGrantData {
    id?: string;
    client_id?: string;
    application_name?: string;
    scopes?: string[];
    created_at?: number | string;
    expires_at?: number | string;
}

export interface OAuthGrantListData {
    grants?: OAuthGrantData[];
}

export interface APITokenStateData {
    disabled?: boolean;
}

export interface APITokenScopesData {
    scopes?: string[];
    target_kinds?: Record<string, string>;
    target_limit?: number;
}

export interface TrafficDeductionLogData {
    id?: string;
    user_id?: string;
    username?: string;
    ip?: string;
    file?: string;
    repository?: string;
    path?: string;
    deducted_bytes?: number | string;
    threads?: number | string;
    resumed?: boolean;
    created_at?: number | string;
}

export interface TrafficLogListData {
    logs?: TrafficDeductionLogData[];
    next_cursor?: string;
}

export interface TrafficResetCardRequestData {
    card?: TrafficResetCardData;
    username?: string;
    all_users?: boolean;
    cdkey?: boolean;
}

export interface LegalMetadataData {
    revision?: string;
    cookie_banner?: boolean;
    content_revision?: string;
}

export interface LegalDocumentSetData {
    privacy_policy?: string;
    terms_of_service?: string;
    legal_notice?: string;
}

export interface LegalSettingsData {
    privacy_policy?: string;
    terms_of_service?: string;
    legal_notice?: string;
    cookie_banner?: boolean;
    translations?: Record<string, LegalDocumentSetData>;
}

export interface OAuthClaimsData {
    subject?: string;
    username?: string;
    name?: string;
    email?: string;
    email_verified?: string;
    avatar?: string;
}

export interface OAuthProviderSettingsData {
    id?: string;
    type?: string;
    name?: string;
    enabled?: boolean;
    client_id?: string;
    client_secret?: string;
    callback_url?: string;
    tenant?: string;
    base_url?: string;
    site?: string;
    api_key?: string;
    authorize_url?: string;
    token_url?: string;
    userinfo_url?: string;
    issuer?: string;
    jwks_url?: string;
    scopes?: string;
    token_auth?: string;
    disable_pkce?: boolean;
    claims?: OAuthClaimsData;
    client_secret_configured?: boolean;
    api_key_configured?: boolean;
    clear_client_secret?: boolean;
    clear_api_key?: boolean;
    revocation_url?: string;
    revocation_secret?: string;
    revocation_secret_configured?: boolean;
    clear_revocation_secret?: boolean;
    perms?: string;
    logout_url?: string;
    reuse_authorization?: boolean;
}

export interface OAuthSettingsData {
    providers?: OAuthProviderSettingsData[];
    presets?: OAuthProviderSettingsData[];
    replace_providers?: boolean;
}

export interface PublicOAuthProviderData {
    id?: string;
    name?: string;
    type?: string;
    can_revoke?: boolean;
}

export interface PublicOAuthProvidersData {
    providers?: PublicOAuthProviderData[];
}

export interface OAuthProfileStatusData {
    id?: string;
    name?: string;
    type?: string;
    login?: string;
    configured?: boolean;
    linked?: boolean;
    can_disconnect?: boolean;
    can_verify_email?: boolean;
    can_import_avatar?: boolean;
    authorized_at?: number | string;
    principal_count?: number;
    can_revoke?: boolean;
}

export interface OAuthProfileProvidersData {
    providers?: OAuthProfileStatusData[];
}

export interface MirrorCredentialsData {
    method?: string;
    login?: string;
    password?: string;
}

export interface MirrorData {
    name?: string;
    url?: string;
    persist?: boolean;
    cache_ttl_secs?: number | string;
    negative_cache?: boolean;
    timeout_secs?: number | string;
    authorization?: MirrorCredentialsData;
    enabled_date?: string;
    allow_artifacts?: string[];
    deny_artifacts?: string[];
    proxy?: string;
    artifact_url?: string;
}

export interface S3ConfigData {
    enabled?: boolean;
    endpoint?: string;
    bucket?: string;
    region?: string;
    access_key_id?: string;
    secret_access_key?: string;
    force_path_style?: boolean;
    redirect_downloads?: boolean;
    key_prefix?: string;
}

export interface GitRepoQuotaData {
    max_version_size_bytes?: number | string;
    max_daily_traffic_bytes?: number | string;
    retain_latest_workflow_runs?: boolean | null;
    retain_latest_releases?: boolean | null;
}

export interface GitRepoPolicyData {
    mode?: string;
    max_version_size_bytes?: number | string;
    max_daily_traffic_bytes?: number | string;
    retain_latest_workflow_runs?: boolean | null;
    retain_latest_releases?: boolean | null;
    quota_request_cooldown_hours?: number;
    super_team_prefix?: string;
    owner?: string;
    registered_repos?: string[];
    repo_quotas?: Record<string, GitRepoQuotaData>;
}

export interface RepositoryData {
    name?: string;
    visibility?: string;
    mirrors?: MirrorData[];
    allow_redeployment?: boolean;
    s3?: S3ConfigData;
    require_gpg_signature?: boolean;
    format?: string;
    capacity_limit_bytes?: number | string | null;
    proxy?: string | null;
    git_repo?: GitRepoPolicyData | null;
    github_token?: string | null;
    gitlab_token?: string | null;
}

export interface MavenRepositoriesResponseData {
    repositories?: Record<string, RepositoryData>;
}

export interface UpdateRepositoryDownloadStatisticsRequestData {
    enabled?: boolean;
}

export interface RepositoryDownloadStatisticsEntryData {
    repository?: string;
    enabled?: boolean;
}

export interface RepositoryPublicationReviewEntryData {
    repository?: string;
    policy?: string;
}

export interface FileDetailsData {
    type?: string;
    name?: string;
    content_length?: number | string | null;
    content_type?: string | null;
    last_modified_time?: string | null;
    files?: FileDetailsData[];
    signed?: boolean;
    format?: string;
}

export interface RebuildIndexRequestData {
    mode?: string;
}

export interface SettingsDomainsResponseData {
    domains?: string[];
}

export interface FrontendConfigData {
    id?: string;
    title?: string;
    description?: string;
    organization_website?: string;
    organization_logo?: string;
    background_url?: string;
    icp_license?: string;
    public_security_filing?: string;
    font_preset?: string;
    font_url?: string;
    font_css?: string;
    legal?: LegalSettingsData;
}

export interface DatabaseConfigData {
    enabled?: boolean;
    driver?: string;
    dsn?: string;
    max_open_conns?: number;
    max_idle_conns?: number;
    conn_max_lifetime_sec?: number;
}

export interface AuditLogConfigData {
    retention_days?: number;
    max_rows?: number;
}

export interface GpgConfigData {
    key_servers?: string[];
}

export interface ServerConfigData {
    host?: string;
    port?: number;
    ssl_enabled?: boolean;
    ssl_cert_path?: string;
    ssl_key_path?: string;
    domains?: string[];
    file_cache_size_mb?: number;
    max_active_requests?: number;
    trusted_proxies?: string[];
    cdn_ip_header?: string;
    cors_origins?: string[];
    debug_mode?: boolean;
    database?: DatabaseConfigData;
    audit_log?: AuditLogConfigData;
    gpg?: GpgConfigData;
    avatar_max_size_bytes?: number;
    avatar_target_format?: string;
    avatar_compression_tier_a?: number;
    avatar_compression_tier_b?: number;
}

export interface StorageConfigData {
    storage_path?: string;
    enable_javadoc_preview?: boolean;
    javadoc_extract_path?: string;
    max_javadoc_size_mb?: number | string;
    enable_cargodoc_preview?: boolean;
    cargodoc_extract_path?: string;
    max_cargodoc_size_mb?: number | string;
}

export interface UpdaterConfigData {
    channel?: string;
    mode?: string;
}

export interface IndexDomainSettingsData {
}

export interface OutboundProxyData {
    name?: string;
    url?: string;
    username?: string;
    password?: string;
}

export interface ProxyConfigData {
    selected?: string;
    proxies?: OutboundProxyData[];
}

export interface ChunkedUploadInitRequestData {
    purpose?: string;
    filename?: string;
    size?: number | string;
    path?: string;
    generate_checksums?: boolean;
    chunk_size?: number | string;
    gpg_signature_expected?: boolean;
}

export interface ChunkedUploadInitResponseData {
    upload_id?: string;
    chunk_size?: number | string;
    chunk_count?: number;
    purpose?: string;
}

export interface ChunkedUploadCompleteResponseData {
    status?: string;
    message?: string;
    path?: string;
    release_id?: string;
}

export interface GpgKeyReferenceRequestData {
    key_id?: string;
}

export interface GpgKeyDtoData {
    fingerprint?: string;
    key_id?: string;
    primary_identity?: string;
    key_created_at?: number | string;
    key_expires_at?: number | string;
    added_at?: number | string;
    refreshed_at?: number | string;
}

export interface GpgKeyListData {
    keys?: GpgKeyDtoData[];
}

export interface GpgSignatureDetailsData {
    repository?: string;
    artifact_path?: string;
    fingerprint?: string;
    key_id?: string;
    primary_identity?: string;
    uploader?: string;
    signature_created_at?: number | string;
    verified_at?: number | string;
    hash_algorithm?: string;
    public_key_algorithm?: string;
}

export interface GpgReleaseDtoData {
    id?: string;
    repository?: string;
    artifact_path?: string;
    status?: string;
    failure_reason?: string;
    signed?: boolean;
    require_signature?: boolean;
    created_at?: number | string;
    updated_at?: number | string;
    completed_at?: number | string;
}

export interface GpgReleaseListData {
    releases?: GpgReleaseDtoData[];
    total?: number;
    limit?: number;
    offset?: number;
}

export interface PomDetailsData {
    group_id?: string;
    artifact_id?: string;
    version?: string;
}

export interface AuditLogEntryDtoData {
    id?: number | string;
    username?: string;
    operator?: string;
    action?: string;
    details?: string;
    auth_method?: string;
    session_id?: string;
    ip?: string;
    created_at?: number | string;
    kind?: string;
    trigger?: string;
    severity?: string;
    initiator?: string;
}

export interface UserMessageDtoData {
    id?: string;
    recipient?: string;
    sender?: string;
    kind?: string;
    severity?: string;
    title?: string;
    body?: string;
    payload?: string;
    action_kind?: string;
    action_status?: string;
    created_at?: number | string;
    read_at?: number | string;
    acted_at?: number | string;
    expires_at?: number | string;
}

export interface CaptchaSettingsData {
    provider?: string;
    site_key?: string;
    secret_key?: string;
    secret_configured?: boolean;
    min_score?: number;
    scopes?: Record<string, boolean>;
    friendly_region?: string;
    clear_secret?: boolean;
}

export interface CacheSettingsData {
    mode?: string;
    address?: string;
    username?: string;
    password?: string;
    password_configured?: boolean;
    clear_password?: boolean;
    database?: number;
    tls?: boolean;
    timeout_ms?: number;
    restart_required?: boolean;
}

export interface TestCacheSettingsRequestData {
    mode?: string;
    address?: string;
    username?: string;
    password?: string;
    database?: number;
    tls?: boolean;
    timeout_ms?: number;
}

export interface TestCacheSettingsResponseData {
    ok?: boolean;
}

export interface GitHubOAuthSettingsData {
    client_id?: string;
    client_secret?: string;
    callback_url?: string;
    enabled?: boolean;
    client_secret_configured?: boolean;
    clear_client_secret?: boolean;
    revocation_secret?: string;
    revocation_secret_configured?: boolean;
    clear_revocation_secret?: boolean;
}

export interface UpdateUserProfileRequestData {
    username?: string;
    nickname?: string;
}

export interface UpdatePrivateEmailRequestData {
    email?: string;
    alias?: boolean;
}

export interface DeleteEmailAliasRequestData {
    email?: string;
}

export interface UpdatePasswordLoginRequestData {
    enabled?: boolean;
}

export interface GenerateRecoveryCodesResponseData {
    codes?: string[];
    security?: AccountSecurityResponseData;
}

export interface AccountRecoveryRequestData {
    identifier?: string;
    codes?: string[];
    new_password?: string;
}

export interface AccountRecoveryResponseData {
    status?: string;
    username?: string;
}

export interface RegistrationStatusResponseData {
    enabled?: boolean;
    email_required?: boolean;
}

export interface SuperTeamLimitStatusData {
    create_limit?: number;
    join_limit?: number;
    created_count?: number;
    joined_count?: number;
    create_limit_inherited?: boolean;
    join_limit_inherited?: boolean;
}

export interface SuperTeamLimitOverrideRequestData {
    create_limit?: number;
    join_limit?: number;
}

export interface UpdateProfilePrivacyRequestData {
    user_id?: string;
    private?: boolean;
}

export interface ResourceLockDtoData {
    format?: string;
    repository?: string;
    name?: string;
    version?: string;
    source?: string;
    mode?: string;
    reason?: string;
    reason_text?: string;
    locked_at?: number | string;
    inherited?: boolean;
}

export interface SuperTeamDtoData {
    prefix?: string;
    name?: string;
    description?: string;
    links?: UserProfileLinksData;
    created_by?: string;
    role_level?: number;
    member_count?: number;
    created_at?: number | string;
    updated_at?: number | string;
    locks?: ResourceLockDtoData[];
}

export interface SuperTeamListResponseData {
    teams?: SuperTeamDtoData[];
    total?: number | string;
    limit?: number | string;
    offset?: number | string;
    administrator?: boolean;
}

export interface SuperTeamMemberDtoData {
    username?: string;
    level?: number;
    visible?: boolean;
    added_at?: number | string;
}

export interface SuperTeamDetailsResponseData {
    team?: SuperTeamDtoData;
    members?: SuperTeamMemberDtoData[];
    moderator?: boolean;
    administrator?: boolean;
}

export interface CreateSuperTeamRequestData {
    prefix?: string;
    name?: string;
    description?: string;
    links?: UserProfileLinksData;
}

export interface UpdateSuperTeamRequestData {
    name?: string;
    description?: string;
    links?: UserProfileLinksData;
}

export interface SuperTeamMembersRequestData {
    users?: string[];
    level?: number;
}

export interface SuperTeamMemberLevelRequestData {
    level?: number;
}

export interface SuperTeamMembershipVisibilityRequestData {
    visible?: boolean;
}

export interface SuperTeamResourceDtoData {
    format?: string;
    repository?: string;
    name?: string;
    description?: string;
    archived?: boolean;
}

export interface SuperTeamResourcesResponseData {
    resources?: SuperTeamResourceDtoData[];
    total?: number | string;
    limit?: number | string;
    offset?: number | string;
}

export interface SuperTeamEligibleTeamDtoData {
    prefix?: string;
    name?: string;
    description?: string;
    role_level?: number;
    member_count?: number;
}

export interface SuperTeamEligibleResponseData {
    teams?: SuperTeamEligibleTeamDtoData[];
    total?: number | string;
    limit?: number | string;
    offset?: number | string;
}

export interface SuperTeamUserSearchResponseData {
    users?: string[];
}

export interface ResourceLockRequestData {
    name?: string;
    version?: string;
    mode?: string;
    reason?: string;
    reason_text?: string;
}

export interface UserSuperTeamMembershipDtoData {
    prefix?: string;
    name?: string;
    description?: string;
    level?: number;
    visible?: boolean;
}

export interface UserSuperTeamsResponseData {
    teams?: UserSuperTeamMembershipDtoData[];
    total?: number | string;
    limit?: number | string;
    offset?: number | string;
}

export interface UserPackageMembershipDtoData {
    format?: string;
    repository?: string;
    name?: string;
    permission_level?: number;
    description?: string;
    archived?: boolean;
}

export interface UserPackageMembershipsResponseData {
    memberships?: UserPackageMembershipDtoData[];
}

export interface ResourceLockTargetDtoData {
    format?: string;
    repository?: string;
    name?: string;
    version?: string;
}

export interface ReviewTaskDtoData {
    id?: string;
    kind?: string;
    resource_type?: string;
    repository?: string;
    resource_key?: string;
    resource_name?: string;
    resource_version?: string;
    source_team_prefix?: string;
    target_team_prefix?: string;
    review_team_prefix?: string;
    requested_by?: string;
    status?: string;
    decision_reason?: string;
    decided_by?: string;
    created_at?: number | string;
    updated_at?: number | string;
    decided_at?: number | string;
    file_count?: number;
    total_size?: number | string;
    actions?: string[];

    ticket_status?: string;
    title?: string;
    body?: string;
    assignee?: string;
    admin_only?: boolean;
    escalations?: number;
    escalated_by?: string;
    outcome?: string;
    response?: string;
    changed_at?: number | string;
}

export interface ReviewTaskListResponseData {
    tasks?: ReviewTaskDtoData[];
    total?: number | string;
    limit?: number | string;
    offset?: number | string;
}

export interface ReviewMessageDtoData {
    id?: string;
    task_id?: string;
    author_id?: string;
    author_name?: string;
    author_role?: string;
    kind?: string;
    body?: string;
    created_at?: number | string;
}

export interface ReviewMessageListResponseData {
    messages?: ReviewMessageDtoData[];
}

export interface ReviewFileDtoData {
    id?: string;
    path?: string;
    name?: string;
    size?: number | string;
    added_at?: number | string;
    critical?: boolean;
}

export interface ReviewFileListResponseData {
    task_id?: string;
    files?: ReviewFileDtoData[];
    total?: number | string;
}

export interface CreateTicketRequestData {
    kind?: string;
    title?: string;
    body?: string;
    repository?: string;
    target?: ResourceLockTargetDtoData;
}

export interface TicketActionRequestData {
    action?: string;
    force?: boolean;
    outcome?: string;
    response?: string;
}

export interface SuperTeamTransferReviewRequestData {
    resource_type?: string;
    repository?: string;
    resource_key?: string;
    target_team_prefix?: string;
}

export interface ReviewDecisionRequestData {
    decision?: string;
    reason_code?: string;
    reason?: string;
    adjusted_max_version_size_bytes?: number | string | null;
    adjusted_max_daily_traffic_bytes?: number | string | null;
    adjusted_retain_latest_workflow_runs?: boolean | null;
    adjusted_retain_latest_releases?: boolean | null;
}

export interface CreateReviewMessageRequestData {
    body?: string;
}

export interface TrafficResetCardAssignRequestData {
    username?: string;
}

export interface TrafficResetCardActionResponseData {
    card?: TrafficResetCardData;
    cdkey?: string;
    revoked?: boolean;
}

export interface NetworkTrafficSampleData {
    timestamp?: number | string;
    inbound_rate_bps?: number | string;
    outbound_rate_bps?: number | string;
    active_connections?: number | string;
    active_requests?: number | string;
}

export interface NetworkDailyTrafficData {
    day_ts?: number | string;
    inbound_bytes?: number | string;
    outbound_bytes?: number | string;
    total_connections?: number | string;
}

export interface NetworkInterfaceStatData {
    name?: string;
    bytes_sent?: number | string;
    bytes_recv?: number | string;
    packets_sent?: number | string;
    packets_recv?: number | string;
    errin?: number | string;
    errout?: number | string;
    dropin?: number | string;
    dropout?: number | string;
}

export interface NetworkSocketStateCountData {
    status?: string;
    count?: number | string;
}

export interface NetworkTrafficDetailsResponseData {
    total_inbound_bytes?: number | string;
    total_outbound_bytes?: number | string;
    session_inbound_bytes?: number | string;
    session_outbound_bytes?: number | string;
    period_inbound_bytes?: number | string;
    period_outbound_bytes?: number | string;
    current_inbound_rate_bps?: number | string;
    current_outbound_rate_bps?: number | string;
    peak_inbound_rate_bps?: number | string;
    peak_outbound_rate_bps?: number | string;
    active_connections?: number | string;
    peak_active_connections?: number | string;
    total_connections?: number | string;
    active_requests?: number | string;
    period?: string;
    from_ts?: number | string;
    to_ts?: number | string;
    samples?: NetworkTrafficSampleData[];
    daily?: NetworkDailyTrafficData[];
    interfaces?: NetworkInterfaceStatData[];
    socket_states?: NetworkSocketStateCountData[];
    updated_at?: number | string;
}

export interface StatisticsScopePackageData {
    format?: string;
    repository?: string;
    namespace?: string;
    package_name?: string;
    role?: string;
    team_prefix?: string;
}

export interface StatisticsScopeTeamData {
    prefix?: string;
    display_name?: string;
    role?: string;
}

export interface StatisticsScopesResponseData {
    can_view_global?: boolean;
    repositories?: string[];
    teams?: StatisticsScopeTeamData[];
    packages?: StatisticsScopePackageData[];
    default_has_data?: boolean;
}

export interface StatisticsSummaryData {
    total_downloads?: number | string;
    total_bytes?: number | string;
    period_downloads?: number | string;
    period_bytes?: number | string;
    prev_period_downloads?: number | string;
    prev_period_bytes?: number | string;
    unique_packages?: number | string;
    unique_users?: number | string;
    unique_repositories?: number | string;
    unique_versions?: number | string;
    migrated_legacy_records?: number | string;
    last_activity_at?: number | string;
}

export interface StatisticsTimePointData {
    day_ts?: number | string;
    downloads?: number | string;
    bytes?: number | string;
}

export interface StatisticsBreakdownItemData {
    key?: string;
    label?: string;
    format?: string;
    repository?: string;
    namespace?: string;
    package_name?: string;
    version?: string;
    username?: string;
    downloads?: number | string;
    bytes?: number | string;
    versions_count?: number | string;
    last_download_at?: number | string;
    share_percent?: number;
}

export interface StatisticsReportResponseData {
    scope?: string;
    scope_target?: string;
    range?: string;
    group_by?: string;
    from_ts?: number | string;
    to_ts?: number | string;
    summary?: StatisticsSummaryData;
    timeline?: StatisticsTimePointData[];
    formats?: StatisticsBreakdownItemData[];
    repositories?: StatisticsBreakdownItemData[];
    items?: StatisticsBreakdownItemData[];
    next_cursor?: string;
    total_items?: number | string;
}
