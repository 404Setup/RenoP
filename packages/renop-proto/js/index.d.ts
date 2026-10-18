/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import type {
    AccessTokenListData,
    AccountBanData,
    AccountBanRequestData,
    AccountBanResponseData,
    AccountBanStatusData,
    AccountIPBansResponseData,
    AccountRecoveryRequestData,
    AccountRecoveryResponseData,
    AccountRetirementPlanData,
    AccountRetirementRequestData,
    AccountRetirementStatusData,
    AccountSecurityResponseData,
    APITokenIPPolicyData,
    AuditLogEntryDtoData,
    AuditLogListData,
    BanAccountIPRequestData,
    CachePurgeResponseData,
    CacheSettingsData,
    CacheStatsResponseData,
    CaptchaConfigResponseData,
    CaptchaSettingsData,
    CaptchaVerifyRequestData,
    CaptchaVerifyResponseData,
    ChunkedUploadCompleteResponseData,
    ChunkedUploadInitRequestData,
    ChunkedUploadInitResponseData,
    ClearMessagesResponseData,
    CreateAccessTokenRequestData,
    CreateAccessTokenResponseData,
    CreateReviewMessageRequestData,
    CreateSuperTeamRequestData,
    CreateTicketRequestData,
    DatabaseCleanupResponseData,
    DatabaseConfigData,
    DatabaseStatsResponseData,
    DeleteEmailAliasRequestData,
    DemoInfoData,
    DownloadStatisticRecordData,
    DownloadStatisticsPageData,
    EmailLoginConfirmRequestData,
    EmailLoginRequestData,
    EmailLoginStatusResponseData,
    ErrorMessageData,
    FidoDeviceDtoData,
    FidoDeviceListData,
    FileDetailsData,
    FrontendConfigData,
    GenerateRecoveryCodesResponseData,
    GenerateTokenResponseData,
    GitHubOAuthSettingsData,
    GitRepoPolicyResponseData,
    GitRepoQuotaRequestData,
    GitRepoRegisterRequestData,
    GitRepoSetLockRequestData,
    GitRepoSetPolicyRequestData,
    GpgConfigData,
    GpgKeyDtoData,
    GpgKeyListData,
    GpgKeyReferenceRequestData,
    GpgReleaseDtoData,
    GpgReleaseListData,
    GpgSignatureDetailsData,
    IndexDomainSettingsData,
    InstanceStatusData,
    IPDatabaseConfigData,
    IPQueryResponseData,
    LatestVersionResponseData,
    LegalMetadataData,
    LegalSettingsData,
    LoginApprovalRequestData,
    LoginPublicKeyResponseData,
    LoginRequestData,
    LoginSecurityStatusData,
    LogoutResponseData,
    MailReceiptData,
    MarkAllReadResponseData,
    MavenDomainConfigData,
    MavenRepositoriesResponseData,
    MFAChallengeResponseData,
    MFAPasskeyBeginResponseData,
    MFAPasskeyFinishRequestData,
    MFAVerifyTOTPRequestData,
    NativeMemberMutateRequestData,
    OAuthProfileProvidersData,
    OAuthSettingsData,
    PackageDeprecateRequestData,
    PasswordResetConfirmRequestData,
    PasswordResetConfirmResponseData,
    PasswordResetRequestData,
    PasswordResetStatusResponseData,
    PomDetailsData,
    ProfileLinkVisibilityData,
    ProtoCodec,
    ProviderProfileLinkData,
    ProxyConfigData,
    PublicationQuotaConfigData,
    PublicationQuotaOverrideRequestData,
    PublicationQuotaStatusData,
    PublicOAuthProvidersData,
    RebuildIndexRequestData,
    RegistrationConfigData,
    RegistrationStatusResponseData,
    RepoDetailsResponseData,
    RepositoryData,
    RepositoryDownloadStatisticsEntryData,
    RepositoryDownloadStatisticsResponseData,
    RepositoryPublicationReviewEntryData,
    RepositoryPublicationReviewsResponseData,
    RepositorySearchResponseData,
    RepositorySearchResultData,
    ResourceLockDtoData,
    ResourceLockRequestData,
    ResourceLockTargetDtoData,
    ReviewDecisionRequestData,
    ReviewFileDtoData,
    ReviewFileListResponseData,
    ReviewMessageDtoData,
    ReviewMessageListResponseData,
    ReviewTaskDtoData,
    ReviewTaskListResponseData,
    SendNotificationRequestData,
    SendNotificationResponseData,
    ServerConfigData,
    SessionDetailsData,
    SessionDtoData,
    SessionListData,
    SettingsDomainsResponseData,
    StatusOkData,
    StatusSnapshotListData,
    StorageCleanupResponseData,
    StorageConfigData,
    StorageStatsResponseData,
    SuperTeamConfigData,
    SuperTeamDetailsResponseData,
    SuperTeamDtoData,
    SuperTeamEligibleResponseData,
    SuperTeamEligibleTeamDtoData,
    SuperTeamLimitOverrideRequestData,
    SuperTeamLimitStatusData,
    SuperTeamListResponseData,
    SuperTeamMemberDtoData,
    SuperTeamMemberLevelRequestData,
    SuperTeamMembershipVisibilityRequestData,
    SuperTeamMembersRequestData,
    SuperTeamResourceDtoData,
    SuperTeamResourcesResponseData,
    SuperTeamTransferReviewRequestData,
    SuperTeamUserSearchResponseData,
    TestCacheSettingsRequestData,
    TestCacheSettingsResponseData,
    TicketActionRequestData,
    TOTPConfirmRequestData,
    TOTPSetupResponseData,
    TrafficLimitConfigData,
    TrafficQuotaStatusData,
    TrafficQuotaUserOverrideRequestData,
    TrafficTierConfigData,
    UnreadCountResponseData,
    UpdateInfoData,
    UpdateMFASettingsRequestData,
    UpdatePasswordLoginRequestData,
    UpdatePasswordRequestData,
    UpdatePrivateEmailRequestData,
    UpdateProfilePrivacyRequestData,
    UpdaterConfigData,
    UpdateReleaseEntryData,
    UpdateRepositoryDownloadStatisticsRequestData,
    UpdateRepositoryPublicationReviewRequestData,
    UpdateStateData,
    UpdateSuperTeamRequestData,
    UpdateTargetData,
    UpdateUserProfileLocaleRequestData,
    UpdateUserProfileRequestData,
    UserMessageDtoData,
    UserMessageListData,
    UserPackageMembershipDtoData,
    UserPackageMembershipsResponseData,
    UserProfileDtoData,
    UserProfileLinksData,
    UserProfileLocaleResponseData,
    UserProfilesResponseData,
    UserSearchResponseData,
    UserSuperTeamMembershipDtoData,
    UserSuperTeamsResponseData,
    VersionsResponseData,
    NetworkTrafficSampleData,
    NetworkDailyTrafficData,
    NetworkInterfaceStatData,
    NetworkSocketStateCountData,
    NetworkTrafficDetailsResponseData,
    StatisticsScopePackageData,
    StatisticsScopeTeamData,
    StatisticsScopesResponseData,
    StatisticsSummaryData,
    StatisticsTimePointData,
    StatisticsBreakdownItemData,
    StatisticsReportResponseData,
} from './proto-types.d.ts';

export * from './proto-types.d.ts';

export const DemoInfo: ProtoCodec<DemoInfoData>;
export const InstanceStatus: ProtoCodec<InstanceStatusData>;
export const UpdateState: ProtoCodec<UpdateStateData>;
export const StatusSnapshotList: ProtoCodec<StatusSnapshotListData>;
export const SessionDetails: ProtoCodec<SessionDetailsData>;
export const LoginRequest: ProtoCodec<LoginRequestData>;
export const LoginApprovalRequest: ProtoCodec<LoginApprovalRequestData>;
export const AccountRetirementRequest: ProtoCodec<AccountRetirementRequestData>;
export const APITokenIPPolicy: ProtoCodec<APITokenIPPolicyData>;
export const LoginSecurityStatus: ProtoCodec<LoginSecurityStatusData>;
export const SessionDto: ProtoCodec<SessionDtoData>;
export const SessionList: ProtoCodec<SessionListData>;
export const LegalMetadata: ProtoCodec<LegalMetadataData>;
export const LegalSettings: ProtoCodec<LegalSettingsData>;
export const LogoutResponse: ProtoCodec<LogoutResponseData>;
export const OAuthSettings: ProtoCodec<OAuthSettingsData>;
export const PublicOAuthProviders: ProtoCodec<PublicOAuthProvidersData>;
export const OAuthProfileProviders: ProtoCodec<OAuthProfileProvidersData>;
export const StatusOk: ProtoCodec<StatusOkData>;
export const AccessTokenList: ProtoCodec<AccessTokenListData>;
export const MavenRepositoriesResponse: ProtoCodec<MavenRepositoriesResponseData>;
export const RepositoryDownloadStatisticsResponse: ProtoCodec<RepositoryDownloadStatisticsResponseData>;
export const UpdateRepositoryDownloadStatisticsRequest: ProtoCodec<UpdateRepositoryDownloadStatisticsRequestData>;
export const RepositoryDownloadStatisticsEntry: ProtoCodec<RepositoryDownloadStatisticsEntryData>;
export const RepositoryPublicationReviewsResponse: ProtoCodec<RepositoryPublicationReviewsResponseData>;
export const UpdateRepositoryPublicationReviewRequest: ProtoCodec<UpdateRepositoryPublicationReviewRequestData>;
export const RepositoryPublicationReviewEntry: ProtoCodec<RepositoryPublicationReviewEntryData>;
export const Repository: ProtoCodec<RepositoryData>;
export const FileDetails: ProtoCodec<FileDetailsData>;
export const RepoDetailsResponse: ProtoCodec<RepoDetailsResponseData>;
export const RebuildIndexRequest: ProtoCodec<RebuildIndexRequestData>;
export const SettingsDomainsResponse: ProtoCodec<SettingsDomainsResponseData>;
export const FrontendConfig: ProtoCodec<FrontendConfigData>;
export const ServerConfig: ProtoCodec<ServerConfigData>;
export const StorageConfig: ProtoCodec<StorageConfigData>;
export const UpdaterConfig: ProtoCodec<UpdaterConfigData>;
export const DatabaseConfig: ProtoCodec<DatabaseConfigData>;
export const IndexDomainSettings: ProtoCodec<IndexDomainSettingsData>;
export const GpgConfig: ProtoCodec<GpgConfigData>;
export const ProxyConfig: ProtoCodec<ProxyConfigData>;
export const ChunkedUploadInitRequest: ProtoCodec<ChunkedUploadInitRequestData>;
export const ChunkedUploadInitResponse: ProtoCodec<ChunkedUploadInitResponseData>;
export const ChunkedUploadCompleteResponse: ProtoCodec<ChunkedUploadCompleteResponseData>;
export const ErrorMessage: ProtoCodec<ErrorMessageData>;
export const FidoDeviceDto: ProtoCodec<FidoDeviceDtoData>;
export const FidoDeviceList: ProtoCodec<FidoDeviceListData>;
export const GpgKeyReferenceRequest: ProtoCodec<GpgKeyReferenceRequestData>;
export const GpgKeyDto: ProtoCodec<GpgKeyDtoData>;
export const GpgKeyList: ProtoCodec<GpgKeyListData>;
export const GpgSignatureDetails: ProtoCodec<GpgSignatureDetailsData>;
export const GpgReleaseDto: ProtoCodec<GpgReleaseDtoData>;
export const GpgReleaseList: ProtoCodec<GpgReleaseListData>;
export const UpdatePasswordRequest: ProtoCodec<UpdatePasswordRequestData>;
export const GenerateTokenResponse: ProtoCodec<GenerateTokenResponseData>;
export const CreateAccessTokenRequest: ProtoCodec<CreateAccessTokenRequestData>;
export const CreateAccessTokenResponse: ProtoCodec<CreateAccessTokenResponseData>;
export const VersionsResponse: ProtoCodec<VersionsResponseData>;
export const LatestVersionResponse: ProtoCodec<LatestVersionResponseData>;
export const PomDetails: ProtoCodec<PomDetailsData>;
export const AuditLogEntryDto: ProtoCodec<AuditLogEntryDtoData>;
export const AuditLogList: ProtoCodec<AuditLogListData>;
export const UserMessageDto: ProtoCodec<UserMessageDtoData>;
export const UserMessageList: ProtoCodec<UserMessageListData>;
export const UnreadCountResponse: ProtoCodec<UnreadCountResponseData>;
export const MarkAllReadResponse: ProtoCodec<MarkAllReadResponseData>;
export const ClearMessagesResponse: ProtoCodec<ClearMessagesResponseData>;
export const SendNotificationRequest: ProtoCodec<SendNotificationRequestData>;
export const SendNotificationResponse: ProtoCodec<SendNotificationResponseData>;
export const UserSearchResponse: ProtoCodec<UserSearchResponseData>;
export const RepositorySearchResult: ProtoCodec<RepositorySearchResultData>;
export const RepositorySearchResponse: ProtoCodec<RepositorySearchResponseData>;
export const MavenDomainConfig: ProtoCodec<MavenDomainConfigData>;
export const SuperTeamConfig: ProtoCodec<SuperTeamConfigData>;
export const PublicationQuotaConfig: ProtoCodec<PublicationQuotaConfigData>;
export const ProfileLinkVisibility: ProtoCodec<ProfileLinkVisibilityData>;
export const ProviderProfileLink: ProtoCodec<ProviderProfileLinkData>;
export const UserProfileLinks: ProtoCodec<UserProfileLinksData>;
export const UserProfileDto: ProtoCodec<UserProfileDtoData>;
export const UserProfilesResponse: ProtoCodec<UserProfilesResponseData>;
export const GitRepoPolicyResponse: ProtoCodec<GitRepoPolicyResponseData>;
export const GitRepoRegisterRequest: ProtoCodec<GitRepoRegisterRequestData>;
export const GitRepoQuotaRequest: ProtoCodec<GitRepoQuotaRequestData>;
export const GitRepoSetPolicyRequest: ProtoCodec<GitRepoSetPolicyRequestData>;
export const GitRepoSetLockRequest: ProtoCodec<GitRepoSetLockRequestData>;
export const PackageDeprecateRequest: ProtoCodec<PackageDeprecateRequestData>;
export const NativeMemberMutateRequest: ProtoCodec<NativeMemberMutateRequestData>;
export const DatabaseStatsResponse: ProtoCodec<DatabaseStatsResponseData>;
export const DatabaseCleanupResponse: ProtoCodec<DatabaseCleanupResponseData>;
export const StorageStatsResponse: ProtoCodec<StorageStatsResponseData>;
export const StorageCleanupResponse: ProtoCodec<StorageCleanupResponseData>;
export const CacheStatsResponse: ProtoCodec<CacheStatsResponseData>;
export const CachePurgeResponse: ProtoCodec<CachePurgeResponseData>;
export const TrafficLimitConfig: ProtoCodec<TrafficLimitConfigData>;
export const TrafficTierConfig: ProtoCodec<TrafficTierConfigData>;
export const TrafficQuotaStatus: ProtoCodec<TrafficQuotaStatusData>;
export const TrafficQuotaUserOverrideRequest: ProtoCodec<TrafficQuotaUserOverrideRequestData>;
export const UpdateTarget: ProtoCodec<UpdateTargetData>;
export const UpdateReleaseEntry: ProtoCodec<UpdateReleaseEntryData>;
export const UpdateInfo: ProtoCodec<UpdateInfoData>;
export const IPDatabaseConfig: ProtoCodec<IPDatabaseConfigData>;
export const IPQueryResponse: ProtoCodec<IPQueryResponseData>;
export const LoginPublicKeyResponse: ProtoCodec<LoginPublicKeyResponseData>;
export const EmailLoginStatusResponse: ProtoCodec<EmailLoginStatusResponseData>;
export const EmailLoginRequest: ProtoCodec<EmailLoginRequestData>;
export const EmailLoginConfirmRequest: ProtoCodec<EmailLoginConfirmRequestData>;
export const UserProfileLocaleResponse: ProtoCodec<UserProfileLocaleResponseData>;
export const UpdateUserProfileLocaleRequest: ProtoCodec<UpdateUserProfileLocaleRequestData>;
export const MFAChallengeResponse: ProtoCodec<MFAChallengeResponseData>;
export const MFAVerifyTOTPRequest: ProtoCodec<MFAVerifyTOTPRequestData>;
export const MFAPasskeyBeginResponse: ProtoCodec<MFAPasskeyBeginResponseData>;
export const MFAPasskeyFinishRequest: ProtoCodec<MFAPasskeyFinishRequestData>;
export const TOTPSetupResponse: ProtoCodec<TOTPSetupResponseData>;
export const TOTPConfirmRequest: ProtoCodec<TOTPConfirmRequestData>;
export const UpdateMFASettingsRequest: ProtoCodec<UpdateMFASettingsRequestData>;
export const AccountSecurityResponse: ProtoCodec<AccountSecurityResponseData>;
export const CaptchaConfigResponse: ProtoCodec<CaptchaConfigResponseData>;
export const CaptchaVerifyRequest: ProtoCodec<CaptchaVerifyRequestData>;
export const CaptchaVerifyResponse: ProtoCodec<CaptchaVerifyResponseData>;
export const RegistrationConfig: ProtoCodec<RegistrationConfigData>;
export const PublicationQuotaStatus: ProtoCodec<PublicationQuotaStatusData>;
export const PublicationQuotaOverrideRequest: ProtoCodec<PublicationQuotaOverrideRequestData>;
export const DownloadStatisticRecord: ProtoCodec<DownloadStatisticRecordData>;
export const DownloadStatisticsPage: ProtoCodec<DownloadStatisticsPageData>;
export const PasswordResetStatusResponse: ProtoCodec<PasswordResetStatusResponseData>;
export const PasswordResetRequest: ProtoCodec<PasswordResetRequestData>;
export const PasswordResetConfirmRequest: ProtoCodec<PasswordResetConfirmRequestData>;
export const PasswordResetConfirmResponse: ProtoCodec<PasswordResetConfirmResponseData>;
export const MailReceipt: ProtoCodec<MailReceiptData>;
export const AccountBan: ProtoCodec<AccountBanData>;
export const AccountBanStatus: ProtoCodec<AccountBanStatusData>;
export const AccountBanRequest: ProtoCodec<AccountBanRequestData>;
export const AccountBanResponse: ProtoCodec<AccountBanResponseData>;
export const AccountRetirementStatus: ProtoCodec<AccountRetirementStatusData>;
export const AccountRetirementPlan: ProtoCodec<AccountRetirementPlanData>;
export const AccountIPBansResponse: ProtoCodec<AccountIPBansResponseData>;
export const BanAccountIPRequest: ProtoCodec<BanAccountIPRequestData>;
export const CaptchaSettings: ProtoCodec<CaptchaSettingsData>;
export const CacheSettings: ProtoCodec<CacheSettingsData>;
export const TestCacheSettingsRequest: ProtoCodec<TestCacheSettingsRequestData>;
export const TestCacheSettingsResponse: ProtoCodec<TestCacheSettingsResponseData>;
export const GitHubOAuthSettings: ProtoCodec<GitHubOAuthSettingsData>;
export const UpdateUserProfileRequest: ProtoCodec<UpdateUserProfileRequestData>;
export const UpdateProfilePrivacyRequest: ProtoCodec<UpdateProfilePrivacyRequestData>;
export const UpdatePrivateEmailRequest: ProtoCodec<UpdatePrivateEmailRequestData>;
export const DeleteEmailAliasRequest: ProtoCodec<DeleteEmailAliasRequestData>;
export const UpdatePasswordLoginRequest: ProtoCodec<UpdatePasswordLoginRequestData>;
export const GenerateRecoveryCodesResponse: ProtoCodec<GenerateRecoveryCodesResponseData>;
export const AccountRecoveryRequest: ProtoCodec<AccountRecoveryRequestData>;
export const AccountRecoveryResponse: ProtoCodec<AccountRecoveryResponseData>;
export const RegistrationStatusResponse: ProtoCodec<RegistrationStatusResponseData>;
export const SuperTeamLimitStatus: ProtoCodec<SuperTeamLimitStatusData>;
export const SuperTeamLimitOverrideRequest: ProtoCodec<SuperTeamLimitOverrideRequestData>;
export const ResourceLockDto: ProtoCodec<ResourceLockDtoData>;
export const SuperTeamDto: ProtoCodec<SuperTeamDtoData>;
export const SuperTeamListResponse: ProtoCodec<SuperTeamListResponseData>;
export const SuperTeamMemberDto: ProtoCodec<SuperTeamMemberDtoData>;
export const SuperTeamDetailsResponse: ProtoCodec<SuperTeamDetailsResponseData>;
export const CreateSuperTeamRequest: ProtoCodec<CreateSuperTeamRequestData>;
export const UpdateSuperTeamRequest: ProtoCodec<UpdateSuperTeamRequestData>;
export const SuperTeamMembersRequest: ProtoCodec<SuperTeamMembersRequestData>;
export const SuperTeamMemberLevelRequest: ProtoCodec<SuperTeamMemberLevelRequestData>;
export const SuperTeamMembershipVisibilityRequest: ProtoCodec<SuperTeamMembershipVisibilityRequestData>;
export const SuperTeamResourceDto: ProtoCodec<SuperTeamResourceDtoData>;
export const SuperTeamResourcesResponse: ProtoCodec<SuperTeamResourcesResponseData>;
export const SuperTeamEligibleTeamDto: ProtoCodec<SuperTeamEligibleTeamDtoData>;
export const SuperTeamEligibleResponse: ProtoCodec<SuperTeamEligibleResponseData>;
export const SuperTeamUserSearchResponse: ProtoCodec<SuperTeamUserSearchResponseData>;
export const ResourceLockRequest: ProtoCodec<ResourceLockRequestData>;
export const UserSuperTeamMembershipDto: ProtoCodec<UserSuperTeamMembershipDtoData>;
export const UserSuperTeamsResponse: ProtoCodec<UserSuperTeamsResponseData>;
export const UserPackageMembershipDto: ProtoCodec<UserPackageMembershipDtoData>;
export const UserPackageMembershipsResponse: ProtoCodec<UserPackageMembershipsResponseData>;
export const ResourceLockTargetDto: ProtoCodec<ResourceLockTargetDtoData>;
export const ReviewTaskDto: ProtoCodec<ReviewTaskDtoData>;
export const ReviewTaskListResponse: ProtoCodec<ReviewTaskListResponseData>;
export const ReviewMessageDto: ProtoCodec<ReviewMessageDtoData>;
export const ReviewMessageListResponse: ProtoCodec<ReviewMessageListResponseData>;
export const ReviewFileDto: ProtoCodec<ReviewFileDtoData>;
export const ReviewFileListResponse: ProtoCodec<ReviewFileListResponseData>;
export const CreateTicketRequest: ProtoCodec<CreateTicketRequestData>;
export const TicketActionRequest: ProtoCodec<TicketActionRequestData>;
export const SuperTeamTransferReviewRequest: ProtoCodec<SuperTeamTransferReviewRequestData>;
export const ReviewDecisionRequest: ProtoCodec<ReviewDecisionRequestData>;
export const CreateReviewMessageRequest: ProtoCodec<CreateReviewMessageRequestData>;
export const NetworkTrafficSample: ProtoCodec<NetworkTrafficSampleData>;
export const NetworkDailyTraffic: ProtoCodec<NetworkDailyTrafficData>;
export const NetworkInterfaceStat: ProtoCodec<NetworkInterfaceStatData>;
export const NetworkSocketStateCount: ProtoCodec<NetworkSocketStateCountData>;
export const NetworkTrafficDetailsResponse: ProtoCodec<NetworkTrafficDetailsResponseData>;
export const StatisticsScopePackage: ProtoCodec<StatisticsScopePackageData>;
export const StatisticsScopeTeam: ProtoCodec<StatisticsScopeTeamData>;
export const StatisticsScopesResponse: ProtoCodec<StatisticsScopesResponseData>;
export const StatisticsSummary: ProtoCodec<StatisticsSummaryData>;
export const StatisticsTimePoint: ProtoCodec<StatisticsTimePointData>;
export const StatisticsBreakdownItem: ProtoCodec<StatisticsBreakdownItemData>;
export const StatisticsReportResponse: ProtoCodec<StatisticsReportResponseData>;

export const protoObjectOptions: {
    longs: NumberConstructor;
    enums: StringConstructor;
    bytes: StringConstructor;
    defaults: boolean;
    arrays: boolean;
    objects: boolean;
    oneofs: boolean;
};
