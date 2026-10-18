/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

/**
 * Re-exports generated protobuf message types (snake_case field names).
 * Generated from proto/api/v1/api.proto by the frontend build.
 */
import {renop} from './api.js';

const v1 = renop.api.v1;

export const DemoInfo = v1.DemoInfo;
export const InstanceStatus = v1.InstanceStatus;
export const UpdateState = v1.UpdateState;
export const StatusSnapshotList = v1.StatusSnapshotList;
export const SessionDetails = v1.SessionDetails;
export const LoginRequest = v1.LoginRequest;
export const LoginApprovalRequest = v1.LoginApprovalRequest;
export const AccountRetirementRequest = v1.AccountRetirementRequest;
export const AccountRetirementPlan = v1.AccountRetirementPlan;
export const APITokenIPPolicy = v1.APITokenIPPolicy;
export const LoginSecurityStatus = v1.LoginSecurityStatus;
export const SessionDto = v1.SessionDto;
export const SessionList = v1.SessionList;
export const LegalMetadata = v1.LegalMetadata;
export const LegalSettings = v1.LegalSettings;
export const LogoutResponse = v1.LogoutResponse;
export const OAuthSettings = v1.OAuthSettings;
export const PublicOAuthProviders = v1.PublicOAuthProviders;
export const OAuthProfileProviders = v1.OAuthProfileProviders;
export const StatusOk = v1.StatusOk;
export const AccessTokenList = v1.AccessTokenList;
export const MavenRepositoriesResponse = v1.MavenRepositoriesResponse;
export const RepositoryDownloadStatisticsResponse = v1.RepositoryDownloadStatisticsResponse;
export const UpdateRepositoryDownloadStatisticsRequest = v1.UpdateRepositoryDownloadStatisticsRequest;
export const RepositoryDownloadStatisticsEntry = v1.RepositoryDownloadStatisticsEntry;
export const RepositoryPublicationReviewsResponse = v1.RepositoryPublicationReviewsResponse;
export const UpdateRepositoryPublicationReviewRequest = v1.UpdateRepositoryPublicationReviewRequest;
export const RepositoryPublicationReviewEntry = v1.RepositoryPublicationReviewEntry;
export const Repository = v1.Repository;
export const FileDetails = v1.FileDetails;
export const RepoDetailsResponse = v1.RepoDetailsResponse;
export const RebuildIndexRequest = v1.RebuildIndexRequest;
export const SettingsDomainsResponse = v1.SettingsDomainsResponse;
export const FrontendConfig = v1.FrontendConfig;
export const ServerConfig = v1.ServerConfig;
export const StorageConfig = v1.StorageConfig;
export const UpdaterConfig = v1.UpdaterConfig;
export const DatabaseConfig = v1.DatabaseConfig;
export const IndexDomainSettings = v1.IndexDomainSettings;
export const GpgConfig = v1.GpgConfig;
export const ProxyConfig = v1.ProxyConfig;
export const ChunkedUploadInitRequest = v1.ChunkedUploadInitRequest;
export const ChunkedUploadInitResponse = v1.ChunkedUploadInitResponse;
export const ChunkedUploadCompleteResponse = v1.ChunkedUploadCompleteResponse;
export const ErrorMessage = v1.ErrorMessage;
export const FidoDeviceDto = v1.FidoDeviceDto;
export const FidoDeviceList = v1.FidoDeviceList;
export const GpgKeyReferenceRequest = v1.GpgKeyReferenceRequest;
export const GpgKeyDto = v1.GpgKeyDto;
export const GpgKeyList = v1.GpgKeyList;
export const GpgSignatureDetails = v1.GpgSignatureDetails;
export const GpgReleaseDto = v1.GpgReleaseDto;
export const GpgReleaseList = v1.GpgReleaseList;
export const UpdatePasswordRequest = v1.UpdatePasswordRequest;
export const GenerateTokenResponse = v1.GenerateTokenResponse;
export const CreateAccessTokenRequest = v1.CreateAccessTokenRequest;
export const CreateAccessTokenResponse = v1.CreateAccessTokenResponse;
export const VersionsResponse = v1.VersionsResponse;
export const LatestVersionResponse = v1.LatestVersionResponse;
export const PomDetails = v1.PomDetails;
export const AuditLogEntryDto = v1.AuditLogEntryDto;
export const AuditLogList = v1.AuditLogList;
export const UserMessageDto = v1.UserMessageDto;
export const UserMessageList = v1.UserMessageList;
export const UnreadCountResponse = v1.UnreadCountResponse;
export const MarkAllReadResponse = v1.MarkAllReadResponse;
export const ClearMessagesResponse = v1.ClearMessagesResponse;
export const SendNotificationRequest = v1.SendNotificationRequest;
export const SendNotificationResponse = v1.SendNotificationResponse;
export const UserSearchResponse = v1.UserSearchResponse;
export const RepositorySearchResult = v1.RepositorySearchResult;
export const RepositorySearchResponse = v1.RepositorySearchResponse;
export const MavenDomainConfig = v1.MavenDomainConfig;
export const PublicationQuotaConfig = v1.PublicationQuotaConfig;
export const ProfileLinkVisibility = v1.ProfileLinkVisibility;
export const ProviderProfileLink = v1.ProviderProfileLink;
export const UserProfileLinks = v1.UserProfileLinks;
export const UserProfileDto = v1.UserProfileDto;
export const UserProfilesResponse = v1.UserProfilesResponse;
export const GitRepoPolicyResponse = v1.GitRepoPolicyResponse;
export const GitRepoRegisterRequest = v1.GitRepoRegisterRequest;
export const GitRepoQuotaRequest = v1.GitRepoQuotaRequest;
export const GitRepoSetPolicyRequest = v1.GitRepoSetPolicyRequest;
export const GitRepoSetLockRequest = v1.GitRepoSetLockRequest;
export const PackageDeprecateRequest = v1.PackageDeprecateRequest;
export const NativeMemberMutateRequest = v1.NativeMemberMutateRequest;
export const DatabaseStatsResponse = v1.DatabaseStatsResponse;
export const DatabaseCleanupResponse = v1.DatabaseCleanupResponse;
export const StorageStatsResponse = v1.StorageStatsResponse;
export const StorageCleanupResponse = v1.StorageCleanupResponse;
export const CacheStatsResponse = v1.CacheStatsResponse;
export const CachePurgeResponse = v1.CachePurgeResponse;
export const TrafficLimitConfig = v1.TrafficLimitConfig;
export const TrafficTierConfig = v1.TrafficTierConfig;
export const TrafficQuotaStatus = v1.TrafficQuotaStatus;
export const TrafficQuotaUserOverrideRequest = v1.TrafficQuotaUserOverrideRequest;
export const UpdateTarget = v1.UpdateTarget;
export const UpdateReleaseEntry = v1.UpdateReleaseEntry;
export const UpdateInfo = v1.UpdateInfo;
export const IPDatabaseConfig = v1.IPDatabaseConfig;
export const IPQueryResponse = v1.IPQueryResponse;
export const LoginPublicKeyResponse = v1.LoginPublicKeyResponse;
export const EmailLoginStatusResponse = v1.EmailLoginStatusResponse;
export const EmailLoginRequest = v1.EmailLoginRequest;
export const EmailLoginConfirmRequest = v1.EmailLoginConfirmRequest;
export const UserProfileLocaleResponse = v1.UserProfileLocaleResponse;
export const UpdateUserProfileLocaleRequest = v1.UpdateUserProfileLocaleRequest;
export const MFAChallengeResponse = v1.MFAChallengeResponse;
export const MFAVerifyTOTPRequest = v1.MFAVerifyTOTPRequest;
export const MFAPasskeyBeginResponse = v1.MFAPasskeyBeginResponse;
export const MFAPasskeyFinishRequest = v1.MFAPasskeyFinishRequest;
export const TOTPSetupResponse = v1.TOTPSetupResponse;
export const TOTPConfirmRequest = v1.TOTPConfirmRequest;
export const UpdateMFASettingsRequest = v1.UpdateMFASettingsRequest;
export const PreviousPrimaryEmail = v1.PreviousPrimaryEmail;
export const AccountSecurityResponse = v1.AccountSecurityResponse;
export const CaptchaConfigResponse = v1.CaptchaConfigResponse;
export const CaptchaVerifyRequest = v1.CaptchaVerifyRequest;
export const CaptchaVerifyResponse = v1.CaptchaVerifyResponse;
export const RegistrationInterval = v1.RegistrationInterval;
export const RegistrationConfig = v1.RegistrationConfig;
export const PublicationQuotaStatus = v1.PublicationQuotaStatus;
export const PublicationQuotaOverrideRequest = v1.PublicationQuotaOverrideRequest;
export const DownloadStatisticRecord = v1.DownloadStatisticRecord;
export const DownloadStatisticsPage = v1.DownloadStatisticsPage;
export const PasswordResetStatusResponse = v1.PasswordResetStatusResponse;
export const PasswordResetRequest = v1.PasswordResetRequest;
export const PasswordResetConfirmRequest = v1.PasswordResetConfirmRequest;
export const PasswordResetConfirmResponse = v1.PasswordResetConfirmResponse;
export const MailReceipt = v1.MailReceipt;
export const SuperTeamConfig = v1.SuperTeamConfig;
export const AccountBan = v1.AccountBan;
export const AccountBanStatus = v1.AccountBanStatus;
export const AccountBanRequest = v1.AccountBanRequest;
export const AccountBanResponse = v1.AccountBanResponse;
export const AccountRetirementStatus = v1.AccountRetirementStatus;
export const AccountIPBansResponse = v1.AccountIPBansResponse;
export const BanAccountIPRequest = v1.BanAccountIPRequest;
export const CaptchaSettings = v1.CaptchaSettings;
export const CacheSettings = v1.CacheSettings;
export const TestCacheSettingsRequest = v1.TestCacheSettingsRequest;
export const TestCacheSettingsResponse = v1.TestCacheSettingsResponse;
export const GitHubOAuthSettings = v1.GitHubOAuthSettings;
export const UpdateUserProfileRequest = v1.UpdateUserProfileRequest;
export const UpdateProfilePrivacyRequest = v1.UpdateProfilePrivacyRequest;
export const UpdatePrivateEmailRequest = v1.UpdatePrivateEmailRequest;
export const DeleteEmailAliasRequest = v1.DeleteEmailAliasRequest;
export const UpdatePasswordLoginRequest = v1.UpdatePasswordLoginRequest;
export const GenerateRecoveryCodesResponse = v1.GenerateRecoveryCodesResponse;
export const AccountRecoveryRequest = v1.AccountRecoveryRequest;
export const AccountRecoveryResponse = v1.AccountRecoveryResponse;
export const RegistrationStatusResponse = v1.RegistrationStatusResponse;
export const SuperTeamLimitStatus = v1.SuperTeamLimitStatus;
export const SuperTeamLimitOverrideRequest = v1.SuperTeamLimitOverrideRequest;
export const ResourceLockDto = v1.ResourceLockDto;
export const SuperTeamDto = v1.SuperTeamDto;
export const SuperTeamListResponse = v1.SuperTeamListResponse;
export const SuperTeamMemberDto = v1.SuperTeamMemberDto;
export const SuperTeamDetailsResponse = v1.SuperTeamDetailsResponse;
export const CreateSuperTeamRequest = v1.CreateSuperTeamRequest;
export const UpdateSuperTeamRequest = v1.UpdateSuperTeamRequest;
export const SuperTeamMembersRequest = v1.SuperTeamMembersRequest;
export const SuperTeamMemberLevelRequest = v1.SuperTeamMemberLevelRequest;
export const SuperTeamMembershipVisibilityRequest = v1.SuperTeamMembershipVisibilityRequest;
export const SuperTeamResourceDto = v1.SuperTeamResourceDto;
export const SuperTeamResourcesResponse = v1.SuperTeamResourcesResponse;
export const SuperTeamEligibleTeamDto = v1.SuperTeamEligibleTeamDto;
export const SuperTeamEligibleResponse = v1.SuperTeamEligibleResponse;
export const SuperTeamUserSearchResponse = v1.SuperTeamUserSearchResponse;
export const ResourceLockRequest = v1.ResourceLockRequest;
export const UserSuperTeamMembershipDto = v1.UserSuperTeamMembershipDto;
export const UserSuperTeamsResponse = v1.UserSuperTeamsResponse;
export const UserPackageMembershipDto = v1.UserPackageMembershipDto;
export const UserPackageMembershipsResponse = v1.UserPackageMembershipsResponse;
export const ResourceLockTargetDto = v1.ResourceLockTargetDto;
export const ReviewTaskDto = v1.ReviewTaskDto;
export const ReviewTaskListResponse = v1.ReviewTaskListResponse;
export const ReviewMessageDto = v1.ReviewMessageDto;
export const ReviewMessageListResponse = v1.ReviewMessageListResponse;
export const ReviewFileDto = v1.ReviewFileDto;
export const ReviewFileListResponse = v1.ReviewFileListResponse;
export const CreateTicketRequest = v1.CreateTicketRequest;
export const TicketActionRequest = v1.TicketActionRequest;
export const SuperTeamTransferReviewRequest = v1.SuperTeamTransferReviewRequest;
export const ReviewDecisionRequest = v1.ReviewDecisionRequest;
export const CreateReviewMessageRequest = v1.CreateReviewMessageRequest;
export const NetworkTrafficSample = v1.NetworkTrafficSample;
export const NetworkDailyTraffic = v1.NetworkDailyTraffic;
export const NetworkInterfaceStat = v1.NetworkInterfaceStat;
export const NetworkSocketStateCount = v1.NetworkSocketStateCount;
export const NetworkTrafficDetailsResponse = v1.NetworkTrafficDetailsResponse;
export const StatisticsScopePackage = v1.StatisticsScopePackage;
export const StatisticsScopeTeam = v1.StatisticsScopeTeam;
export const StatisticsScopesResponse = v1.StatisticsScopesResponse;
export const StatisticsSummary = v1.StatisticsSummary;
export const StatisticsTimePoint = v1.StatisticsTimePoint;
export const StatisticsBreakdownItem = v1.StatisticsBreakdownItem;
export const StatisticsReportResponse = v1.StatisticsReportResponse;

/** Options so decoded objects keep snake_case and numeric 64-bit fields. */
export const protoObjectOptions = {
    longs: Number,
    enums: String,
    bytes: String,
    defaults: true,
    arrays: true,
    objects: true,
    oneofs: true,
};
