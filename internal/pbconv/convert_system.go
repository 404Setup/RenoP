/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package pbconv

import (
	"renop/internal/config"
	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"
)

func FromSuperTeamLimitStatus(status *core.SuperTeamLimitStatus) *pb.SuperTeamLimitStatus {
	if status == nil {
		return nil
	}
	return &pb.SuperTeamLimitStatus{
		CreateLimit:          int32(status.CreateLimit),
		JoinLimit:            int32(status.JoinLimit),
		CreatedCount:         int32(status.CreatedCount),
		JoinedCount:          int32(status.JoinedCount),
		CreateLimitInherited: status.CreateLimitInherited,
		JoinLimitInherited:   status.JoinLimitInherited,
	}
}

func FromMavenRepositories(repos map[string]*config.Repository) *pb.MavenRepositoriesResponse {
	out := &pb.MavenRepositoriesResponse{
		Repositories: make(map[string]*pb.Repository, len(repos)),
	}
	for k, r := range repos {
		out.Repositories[k] = FromRepository(r)
	}
	return out
}

func FromRepositoryDownloadStatistics(stats map[string]bool) *pb.RepositoryDownloadStatisticsResponse {
	return &pb.RepositoryDownloadStatisticsResponse{Repositories: stats}
}

func FromRepositoryPublicationReviews(reviews map[string]string) *pb.RepositoryPublicationReviewsResponse {
	return &pb.RepositoryPublicationReviewsResponse{Repositories: reviews}
}

func FromUserGPGKey(key *core.UserGPGKey) *pb.GpgKeyDto {
	if key == nil {
		return nil
	}
	return &pb.GpgKeyDto{
		Fingerprint:     key.Fingerprint,
		KeyId:           key.KeyID,
		PrimaryIdentity: key.PrimaryIdentity,
		KeyCreatedAt:    key.KeyCreatedAt,
		KeyExpiresAt:    key.KeyExpiresAt,
		AddedAt:         key.AddedAt,
		RefreshedAt:     key.FetchedAt,
	}
}

func FromUserGPGKeys(keys []*core.UserGPGKey) *pb.GpgKeyList {
	out := &pb.GpgKeyList{Keys: make([]*pb.GpgKeyDto, 0, len(keys))}
	for _, key := range keys {
		if converted := FromUserGPGKey(key); converted != nil {
			out.Keys = append(out.Keys, converted)
		}
	}
	return out
}

func FromGPGSignature(signature *core.GPGSignature) *pb.GpgSignatureDetails {
	if signature == nil {
		return nil
	}
	return &pb.GpgSignatureDetails{
		Repository:         signature.Repository,
		ArtifactPath:       signature.ArtifactPath,
		Fingerprint:        signature.Fingerprint,
		KeyId:              signature.KeyID,
		PrimaryIdentity:    signature.PrimaryIdentity,
		Uploader:           signature.Uploader,
		SignatureCreatedAt: signature.SignatureCreatedAt,
		VerifiedAt:         signature.VerifiedAt,
		HashAlgorithm:      signature.HashAlgorithm,
		PublicKeyAlgorithm: signature.PublicKeyAlgorithm,
	}
}

func FromGPGRelease(release *core.GPGRelease) *pb.GpgReleaseDto {
	if release == nil {
		return nil
	}
	return &pb.GpgReleaseDto{
		Id:               release.ID,
		Repository:       release.Repository,
		ArtifactPath:     release.ArtifactPath,
		Status:           release.Status,
		FailureReason:    release.FailureReason,
		Signed:           release.SignatureStagingPath != "",
		RequireSignature: release.RequireSignature,
		CreatedAt:        release.CreatedAt,
		UpdatedAt:        release.UpdatedAt,
		CompletedAt:      release.CompletedAt,
	}
}

func FromGPGReleases(releases []*core.GPGRelease, total, limit, offset int) *pb.GpgReleaseList {
	out := &pb.GpgReleaseList{
		Releases: make([]*pb.GpgReleaseDto, 0, len(releases)),
		Total:    int32(total),
		Limit:    int32(limit),
		Offset:   int32(offset),
	}
	for _, release := range releases {
		if converted := FromGPGRelease(release); converted != nil {
			out.Releases = append(out.Releases, converted)
		}
	}
	return out
}

func FromAuditLogEntry(e *core.AuditLogEntry) *pb.AuditLogEntryDto {
	if e == nil {
		return nil
	}
	return &pb.AuditLogEntryDto{
		Id:         e.ID,
		Username:   e.Username,
		Operator:   e.Operator,
		Initiator:  e.Initiator,
		Action:     e.Action,
		Details:    e.Details,
		AuthMethod: e.AuthMethod,
		SessionId:  e.SessionID,
		Ip:         e.IP,
		CreatedAt:  e.CreatedAt,
		Kind:       e.Kind,
		Trigger:    e.Trigger,
		Severity:   e.Severity,
	}
}

func FromAuditLogList(logs []*core.AuditLogEntry, total, page, pageSize int) *pb.AuditLogList {
	out := &pb.AuditLogList{
		Logs:     make([]*pb.AuditLogEntryDto, 0, len(logs)),
		Total:    int32(total),
		Page:     int32(page),
		PageSize: int32(pageSize),
	}
	for _, l := range logs {
		if converted := FromAuditLogEntry(l); converted != nil {
			out.Logs = append(out.Logs, converted)
		}
	}
	return out
}

func FromUserMessage(m *core.UserMessage) *pb.UserMessageDto {
	if m == nil {
		return nil
	}
	payload := ""
	if len(m.Payload) > 0 {
		payload = string(m.Payload)
	}
	return &pb.UserMessageDto{
		Id:           m.ID,
		Recipient:    m.Recipient,
		Sender:       m.Sender,
		Kind:         m.Kind,
		Severity:     m.Severity,
		Title:        m.Title,
		Body:         m.Body,
		Payload:      payload,
		ActionKind:   m.ActionKind,
		ActionStatus: m.ActionStatus,
		CreatedAt:    m.CreatedAt,
		ReadAt:       m.ReadAt,
		ActedAt:      m.ActedAt,
		ExpiresAt:    m.ExpiresAt,
	}
}

func FromUserMessageList(messages []*core.UserMessage, unreadCount int, nextCursor string) *pb.UserMessageList {
	out := &pb.UserMessageList{
		Messages:    make([]*pb.UserMessageDto, len(messages)),
		UnreadCount: int32(unreadCount),
		NextCursor:  nextCursor,
	}
	for i, m := range messages {
		out.Messages[i] = FromUserMessage(m)
	}
	return out
}

func FromUnreadCount(count int) *pb.UnreadCountResponse {
	return &pb.UnreadCountResponse{
		UnreadCount: int32(count),
	}
}

func FromMarkAllRead(updated int64) *pb.MarkAllReadResponse {
	return &pb.MarkAllReadResponse{
		Ok:      true,
		Updated: updated,
	}
}

func FromClearMessages(deleted int64) *pb.ClearMessagesResponse {
	return &pb.ClearMessagesResponse{
		Ok:      true,
		Deleted: deleted,
	}
}

func FromSendNotification(sent int64) *pb.SendNotificationResponse {
	return &pb.SendNotificationResponse{
		Ok:   true,
		Sent: sent,
	}
}

func FromUserSearch(users []string) *pb.UserSearchResponse {
	return &pb.UserSearchResponse{
		Users: append([]string(nil), users...),
	}
}

func FromDatabaseStats(s *core.DatabaseStats) *pb.DatabaseStatsResponse {
	if s == nil {
		return &pb.DatabaseStatsResponse{}
	}
	tables := make([]*pb.TableStat, len(s.Tables))
	for i, t := range s.Tables {
		tables[i] = &pb.TableStat{
			Name:        t.Name,
			RowCount:    t.RowCount,
			SizeBytes:   t.SizeBytes,
			Reclaimable: t.Reclaimable,
		}
	}
	return &pb.DatabaseStatsResponse{
		Driver:           s.Driver,
		TotalSizeBytes:   s.TotalSizeBytes,
		Tables:           tables,
		ReclaimableRows:  s.ReclaimableRows,
		ReclaimableBytes: s.ReclaimableBytes,
	}
}

func FromDatabaseCleanupResult(r *core.DatabaseCleanupResult) *pb.DatabaseCleanupResponse {
	if r == nil {
		return &pb.DatabaseCleanupResponse{}
	}
	return &pb.DatabaseCleanupResponse{
		CleanedRows:    r.CleanedRows,
		ReclaimedBytes: r.ReclaimedBytes,
	}
}

func FromStorageStats(s *core.StorageStats) *pb.StorageStatsResponse {
	if s == nil {
		return &pb.StorageStatsResponse{}
	}
	items := make([]*pb.StorageItem, len(s.Items))
	for i, it := range s.Items {
		items[i] = &pb.StorageItem{
			Category:  it.Category,
			Name:      it.Name,
			SizeBytes: it.SizeBytes,
			Count:     int32(it.Count),
		}
	}
	return &pb.StorageStatsResponse{
		RenopUsedBytes:        s.RenopUsedBytes,
		DiskUsedBytes:         s.DiskUsedBytes,
		DiskTotalBytes:        s.DiskTotalBytes,
		DiskFreeBytes:         s.DiskFreeBytes,
		TempFilesCount:        int32(s.TempFilesCount),
		TempFilesBytes:        s.TempFilesBytes,
		UpdaterResidualsCount: int32(s.UpdaterResidualsCount),
		UpdaterResidualsBytes: s.UpdaterResidualsBytes,
		Items:                 items,
	}
}

func FromStorageCleanupResult(r *core.StorageCleanupResult) *pb.StorageCleanupResponse {
	if r == nil {
		return &pb.StorageCleanupResponse{}
	}
	return &pb.StorageCleanupResponse{
		CleanedFiles:   int32(r.CleanedFiles),
		ReclaimedBytes: r.ReclaimedBytes,
	}
}

func FromCacheStats(s *core.CacheStats) *pb.CacheStatsResponse {
	if s == nil {
		return &pb.CacheStatsResponse{}
	}
	return &pb.CacheStatsResponse{
		TotalBytes:       s.TotalBytes,
		EntriesCount:     int32(s.EntriesCount),
		Mode:             s.Mode,
		FileCacheBytes:   s.FileCacheBytes,
		NativeIndexBytes: s.NativeIndexBytes,
		DbCacheEntries:   int32(s.DBCacheEntries),
		DbCacheBytes:     s.DBCacheBytes,
		RemoteCacheBytes: s.RemoteCacheBytes,
	}
}

func FromCacheCleanupResult(r *core.CacheCleanupResult) *pb.CachePurgeResponse {
	if r == nil {
		return &pb.CachePurgeResponse{}
	}
	return &pb.CachePurgeResponse{
		ReclaimedBytes: r.ReclaimedBytes,
		Success:        r.Success,
	}
}

func FromIPCacheRecord(rec *core.IPCacheRecord) *pb.IPQueryResponse {
	if rec == nil {
		return &pb.IPQueryResponse{}
	}
	result := &pb.IPQueryResponse{
		Ip:          rec.IP,
		Country:     rec.Country,
		CountryCode: rec.CountryCode,
		Region:      rec.Region,
		City:        rec.City,
		Isp:         rec.ISP,
		Source:      "cache",
		Vendor:      rec.Vendor,
		Proxy:       rec.Proxy,
		Abuse:       rec.Abuse,
		Hosting:     rec.Hosting,
		Network:     rec.Network,
	}
	if rec.Security != nil {
		result.Asn, result.Latitude, result.Longitude, result.Coordinates, result.District = rec.Security.ASN, rec.Security.Latitude, rec.Security.Longitude, rec.Security.Coordinates, rec.Security.District
	}
	return result
}

func FromPublicationQuotaStatus(status *core.PublicationQuotaStatus) *pb.PublicationQuotaStatus {
	if status == nil {
		return nil
	}
	return &pb.PublicationQuotaStatus{
		OwnerType:            status.OwnerType,
		OwnerKey:             status.OwnerKey,
		FileLimit:            status.FileLimit,
		ByteLimit:            status.ByteLimit,
		PublicationLimit:     status.PublicationLimit,
		Period:               status.Period,
		PeriodStart:          status.PeriodStart,
		PeriodEnd:            status.PeriodEnd,
		FilesUsed:            status.FilesUsed,
		BytesUsed:            status.BytesUsed,
		PublicationsUsed:     status.PublicationsUsed,
		FilesReserved:        status.FilesReserved,
		BytesReserved:        status.BytesReserved,
		PublicationsReserved: status.PublicationsReserved,
		Inherited:            status.Inherited,
		Unlimited:            status.Unlimited,
	}
}

func FromPublicationQuotaOverrideRequest(msg *pb.PublicationQuotaOverrideRequest) core.PublicationQuotaOverride {
	if msg == nil {
		return core.PublicationQuotaOverride{}
	}
	return core.PublicationQuotaOverride{
		FileLimit:        msg.FileLimit,
		ByteLimit:        msg.ByteLimit,
		PublicationLimit: msg.PublicationLimit,
		Period:           msg.Period,
		Unlimited:        msg.Unlimited,
	}
}

func FromDownloadStatisticsPage(page *core.DownloadStatisticsPage) *pb.DownloadStatisticsPage {
	if page == nil {
		return nil
	}
	records := make([]*pb.DownloadStatisticRecord, len(page.Records))
	for i, r := range page.Records {
		if r != nil {
			records[i] = &pb.DownloadStatisticRecord{
				Username:   r.Username,
				Repository: r.Repository,
				Format:     r.Format,
				Namespace:  r.Namespace,
				Package:    r.Package,
				Version:    r.Version,
				Count:      r.Count,
				Bytes:      r.Bytes,
				UpdatedAt:  r.UpdatedAt,
			}
		}
	}
	return &pb.DownloadStatisticsPage{
		GroupBy: page.GroupBy,
		Count:   page.Count,
		Bytes:   page.Bytes,
		Records: records,
		Total:   int32(page.Total),
		Limit:   int32(page.Limit),
		Offset:  int32(page.Offset),
	}
}

func FromMailReceipt(id, status, ticket string) *pb.MailReceipt {
	return &pb.MailReceipt{
		Id:     id,
		Status: status,
		Ticket: ticket,
	}
}

func FromStatisticsScopes(resp *core.StatisticsScopesResponse) *pb.StatisticsScopesResponse {
	if resp == nil {
		return &pb.StatisticsScopesResponse{}
	}
	teams := make([]*pb.StatisticsScopeTeam, 0, len(resp.Teams))
	for _, t := range resp.Teams {
		if t != nil {
			teams = append(teams, &pb.StatisticsScopeTeam{
				Prefix:      t.Prefix,
				DisplayName: t.DisplayName,
				Role:        t.Role,
			})
		}
	}
	packages := make([]*pb.StatisticsScopePackage, 0, len(resp.Packages))
	for _, p := range resp.Packages {
		if p != nil {
			packages = append(packages, &pb.StatisticsScopePackage{
				Format:      p.Format,
				Repository:  p.Repository,
				Namespace:   p.Namespace,
				PackageName: p.PackageName,
				Role:        p.Role,
				TeamPrefix:  p.TeamPrefix,
			})
		}
	}
	return &pb.StatisticsScopesResponse{
		CanViewGlobal:  resp.CanViewGlobal,
		Repositories:   append([]string(nil), resp.Repositories...),
		Teams:          teams,
		Packages:       packages,
		DefaultHasData: resp.DefaultHasData,
	}
}

func fromStatisticsBreakdownItems(items []*core.StatisticsBreakdownItem) []*pb.StatisticsBreakdownItem {
	out := make([]*pb.StatisticsBreakdownItem, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		out = append(out, &pb.StatisticsBreakdownItem{
			Key:            item.Key,
			Label:          item.Label,
			Format:         item.Format,
			Repository:     item.Repository,
			Namespace:      item.Namespace,
			PackageName:    item.PackageName,
			Version:        item.Version,
			Username:       item.Username,
			Downloads:      item.Downloads,
			Bytes:          item.Bytes,
			VersionsCount:  item.VersionsCount,
			LastDownloadAt: item.LastDownloadAt,
			SharePercent:   item.SharePercent,
		})
	}
	return out
}

func FromStatisticsReport(report *core.StatisticsReport) *pb.StatisticsReportResponse {
	if report == nil {
		return &pb.StatisticsReportResponse{Summary: &pb.StatisticsSummary{}}
	}
	var summary *pb.StatisticsSummary
	if report.Summary != nil {
		summary = &pb.StatisticsSummary{
			TotalDownloads:        report.Summary.TotalDownloads,
			TotalBytes:            report.Summary.TotalBytes,
			PeriodDownloads:       report.Summary.PeriodDownloads,
			PeriodBytes:           report.Summary.PeriodBytes,
			PrevPeriodDownloads:   report.Summary.PrevPeriodDownloads,
			PrevPeriodBytes:       report.Summary.PrevPeriodBytes,
			UniquePackages:        report.Summary.UniquePackages,
			UniqueUsers:           report.Summary.UniqueUsers,
			UniqueRepositories:    report.Summary.UniqueRepositories,
			UniqueVersions:        report.Summary.UniqueVersions,
			MigratedLegacyRecords: report.Summary.MigratedLegacyRecords,
			LastActivityAt:        report.Summary.LastActivityAt,
		}
	} else {
		summary = &pb.StatisticsSummary{}
	}
	timeline := make([]*pb.StatisticsTimePoint, 0, len(report.Timeline))
	for _, pt := range report.Timeline {
		if pt != nil {
			timeline = append(timeline, &pb.StatisticsTimePoint{
				DayTs:     pt.DayTS,
				Downloads: pt.Downloads,
				Bytes:     pt.Bytes,
			})
		}
	}
	return &pb.StatisticsReportResponse{
		Scope:        report.Scope,
		ScopeTarget:  report.ScopeTarget,
		Range:        report.Range,
		GroupBy:      report.GroupBy,
		FromTs:       report.FromTS,
		ToTs:         report.ToTS,
		Summary:      summary,
		Timeline:     timeline,
		Formats:      fromStatisticsBreakdownItems(report.Formats),
		Repositories: fromStatisticsBreakdownItems(report.Repositories),
		Items:        fromStatisticsBreakdownItems(report.Items),
		NextCursor:   report.NextCursor,
		TotalItems:   report.TotalItems,
	}
}
