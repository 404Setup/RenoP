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
	"strings"
	"time"

	"renop/internal/config"
	"renop/pkg/cache"

	"github.com/404Setup/RenoP/pkg/pb"
)

func FromMirrorCredentials(c *config.MirrorCredentials) *pb.MirrorCredentials {
	if c == nil {
		return nil
	}
	return &pb.MirrorCredentials{
		Method:   c.Method,
		Login:    c.Login,
		Password: c.Password,
	}
}

func FromMirrorProxy(p *config.MirrorProxy) *pb.MirrorProxy {
	if p == nil {
		return nil
	}
	return &pb.MirrorProxy{
		Url:      p.URL,
		Username: p.Username,
		Password: p.Password,
	}
}

func FromMirror(m config.Mirror) *pb.Mirror {
	return &pb.Mirror{
		Name:           m.Name,
		Url:            m.URL,
		ArtifactUrl:    m.ArtifactURL,
		Persist:        m.Persist,
		CacheTtlSecs:   m.CacheTTLSecs,
		NegativeCache:  m.NegativeCache,
		TimeoutSecs:    m.TimeoutSecs,
		Authorization:  FromMirrorCredentials(m.Authorization),
		EnabledDate:    m.EnabledDate,
		AllowArtifacts: append([]string(nil), m.AllowArtifacts...),
		DenyArtifacts:  append([]string(nil), m.DenyArtifacts...),
		Proxy:          m.ProxyMode,
	}
}

func FromS3Config(s *config.S3Config) *pb.S3Config {
	if s == nil {
		return nil
	}
	return &pb.S3Config{
		Enabled:           s.Enabled,
		Endpoint:          s.Endpoint,
		Bucket:            s.Bucket,
		Region:            s.Region,
		AccessKeyId:       s.AccessKeyID,
		SecretAccessKey:   s.SecretAccessKey,
		KeyPrefix:         s.KeyPrefix,
		ForcePathStyle:    s.ForcePathStyle,
		RedirectDownloads: s.RedirectDownloads,
	}
}

func FromRepository(r *config.Repository) *pb.Repository {
	if r == nil {
		return nil
	}
	mirrors := make([]*pb.Mirror, len(r.Mirrors))
	for i, m := range r.Mirrors {
		mirrors[i] = FromMirror(m)
	}
	capacity := r.CapacityLimitBytes
	var proxy *string
	if r.Proxy != "" {
		p := r.Proxy
		proxy = &p
	}
	var gitPolicy *pb.GitRepoPolicy
	if r.GitRepo != nil {
		gitPolicy = FromGitRepoPolicy(r.GitRepo)
	} else if r.NormalizedFormat() == config.RepositoryFormatGithub || r.NormalizedFormat() == config.RepositoryFormatGitLab {
		gitPolicy = FromGitRepoPolicy(config.DefaultGitRepoPolicy())
	}
	var githubToken, gitlabToken *string
	if r.GitHubToken != "" {
		t := r.GitHubToken
		githubToken = &t
	}
	if r.GitLabToken != "" {
		t := r.GitLabToken
		gitlabToken = &t
	}
	return &pb.Repository{
		Name:                r.Name,
		CapacityLimitBytes:  &capacity,
		Format:              r.ConfiguredFormat(),
		Visibility:          r.Visibility,
		Mirrors:             mirrors,
		AllowRedeployment:   r.AllowRedeployment,
		RequireGpgSignature: r.RequireGPGSignature,
		PnprEnabled:         r.PNPREnabled,
		RequireSignature:    r.RequireSignature,
		S3:                  FromS3Config(r.S3),
		Proxy:               proxy,
		GitRepo:             gitPolicy,
		GithubToken:         githubToken,
		GitlabToken:         gitlabToken,
	}
}

func FromGitRepoPolicy(p *config.GitRepoPolicy) *pb.GitRepoPolicy {
	if p == nil {
		return nil
	}
	var retainWorkflows *bool
	if p.RetainLatestWorkflowRuns != nil {
		v := *p.RetainLatestWorkflowRuns
		retainWorkflows = &v
	}
	var retainReleases *bool
	if p.RetainLatestReleases != nil {
		v := *p.RetainLatestReleases
		retainReleases = &v
	}
	var quotas map[string]*pb.GitRepoQuota
	if p.RepoQuotas != nil {
		quotas = make(map[string]*pb.GitRepoQuota, len(p.RepoQuotas))
		for k, v := range p.RepoQuotas {
			if v == nil {
				continue
			}
			quotas[k] = &pb.GitRepoQuota{
				MaxVersionSizeBytes:      v.MaxVersionSizeBytes,
				MaxDailyTrafficBytes:     v.MaxDailyTrafficBytes,
				RetainLatestWorkflowRuns: v.RetainLatestWorkflowRuns,
				RetainLatestReleases:     v.RetainLatestReleases,
			}
		}
	}
	return &pb.GitRepoPolicy{
		Mode:                      p.EffectiveMode(),
		MaxVersionSizeBytes:       p.MaxVersionSizeBytes,
		MaxDailyTrafficBytes:      p.MaxDailyTrafficBytes,
		RetainLatestWorkflowRuns:  retainWorkflows,
		RetainLatestReleases:      retainReleases,
		QuotaRequestCooldownHours: int32(p.QuotaRequestCooldownHours),
		SuperTeamPrefix:           p.SuperTeamPrefix,
		Owner:                     p.Owner,
		RegisteredRepos:           append([]string(nil), p.RegisteredRepos...),
		RepoQuotas:                quotas,
	}
}

func ToGitRepoPolicy(p *pb.GitRepoPolicy) *config.GitRepoPolicy {
	if p == nil {
		return nil
	}
	var retainWorkflows *bool
	if p.RetainLatestWorkflowRuns != nil {
		v := *p.RetainLatestWorkflowRuns
		retainWorkflows = &v
	}
	var retainReleases *bool
	if p.RetainLatestReleases != nil {
		v := *p.RetainLatestReleases
		retainReleases = &v
	}
	var quotas map[string]*config.GitRepoQuota
	if p.RepoQuotas != nil {
		quotas = make(map[string]*config.GitRepoQuota, len(p.RepoQuotas))
		for k, v := range p.RepoQuotas {
			if v == nil {
				continue
			}
			quotas[k] = &config.GitRepoQuota{
				MaxVersionSizeBytes:      v.MaxVersionSizeBytes,
				MaxDailyTrafficBytes:     v.MaxDailyTrafficBytes,
				RetainLatestWorkflowRuns: v.RetainLatestWorkflowRuns,
				RetainLatestReleases:     v.RetainLatestReleases,
			}
		}
	}
	return &config.GitRepoPolicy{
		Mode:                      strings.TrimSpace(p.Mode),
		MaxVersionSizeBytes:       p.MaxVersionSizeBytes,
		MaxDailyTrafficBytes:      p.MaxDailyTrafficBytes,
		RetainLatestWorkflowRuns:  retainWorkflows,
		RetainLatestReleases:      retainReleases,
		QuotaRequestCooldownHours: int(p.QuotaRequestCooldownHours),
		SuperTeamPrefix:           strings.TrimSpace(p.SuperTeamPrefix),
		Owner:                     strings.TrimSpace(p.Owner),
		RegisteredRepos:           append([]string(nil), p.RegisteredRepos...),
		RepoQuotas:                quotas,
	}
}

func FromFrontendConfig(f config.FrontendConfig) *pb.FrontendConfig {
	return &pb.FrontendConfig{
		Id:                   f.ID,
		Title:                f.Title,
		Description:          f.Description,
		OrganizationWebsite:  f.OrganizationWebsite,
		OrganizationLogo:     f.OrganizationLogo,
		BackgroundUrl:        f.BackgroundURL,
		IcpLicense:           f.IcpLicense,
		PublicSecurityFiling: f.PublicSecurityFiling,
		FontPreset:           f.FontPreset,
		FontUrl:              f.FontURL,
		FontCss:              f.FontCSS,
	}
}

func ApplyFrontendConfig(dst *config.FrontendConfig, src *pb.FrontendConfig) {
	if dst == nil || src == nil {
		return
	}
	cached := dst.CachedIndexHTML
	dst.ID = src.Id
	dst.Title = src.Title
	dst.Description = src.Description
	dst.OrganizationWebsite = src.OrganizationWebsite
	dst.OrganizationLogo = src.OrganizationLogo
	dst.BackgroundURL = src.BackgroundUrl
	dst.IcpLicense = src.IcpLicense
	dst.PublicSecurityFiling = src.PublicSecurityFiling
	dst.FontPreset = src.FontPreset
	dst.FontURL = src.FontUrl
	dst.FontCSS = src.FontCss
	dst.CachedIndexHTML = cached
}

func FromAuditLogConfig(a config.AuditLogConfig) *pb.AuditLogConfig {
	return &pb.AuditLogConfig{
		RetentionDays: int32(a.RetentionDays),
		MaxRows:       int32(a.MaxRows),
	}
}

func FromServerConfig(s config.ServerConfig, d config.DatabaseConfig, a config.AuditLogConfig) *pb.ServerConfig {
	return &pb.ServerConfig{
		Host:                   s.Host,
		Port:                   uint32(s.Port),
		SslEnabled:             s.SslEnabled,
		SslCertPath:            s.SslCertPath,
		SslKeyPath:             s.SslKeyPath,
		Domains:                append([]string(nil), s.Domains...),
		FileCacheSizeMb:        s.FileCacheSizeMb,
		MaxActiveRequests:      s.MaxActiveRequests,
		TrustedProxies:         append([]string(nil), s.TrustedProxies...),
		CdnIpHeader:            s.CdnIPHeader,
		CorsOrigins:            append([]string(nil), s.CorsOrigins...),
		DebugMode:              s.DebugMode,
		Database:               FromDatabaseConfig(d),
		AuditLog:               FromAuditLogConfig(a),
		Gpg:                    FromGPGConfig(s.GPG),
		AvatarMaxSizeBytes:     s.AvatarMaxSizeBytes,
		AvatarTargetFormat:     s.AvatarTargetFormat,
		AvatarCompressionTierA: s.AvatarCompressionTierA,
		AvatarCompressionTierB: s.AvatarCompressionTierB,
	}
}

func ApplyServerConfig(dstServer *config.ServerConfig, dstDB *config.DatabaseConfig, dstAudit *config.AuditLogConfig, src *pb.ServerConfig) {
	if dstServer == nil || src == nil {
		return
	}
	port := min(src.Port, 0xFFFF)
	dstServer.Host = src.Host
	dstServer.Port = uint16(port)
	dstServer.SslEnabled = src.SslEnabled
	dstServer.SslCertPath = src.SslCertPath
	dstServer.SslKeyPath = src.SslKeyPath
	dstServer.Domains = append([]string(nil), src.Domains...)
	dstServer.FileCacheSizeMb = src.FileCacheSizeMb
	dstServer.MaxActiveRequests = src.MaxActiveRequests
	dstServer.AvatarMaxSizeBytes = src.AvatarMaxSizeBytes
	if src.AvatarTargetFormat != "" {
		dstServer.AvatarTargetFormat = config.NormalizeAvatarTargetFormat(src.AvatarTargetFormat)
	}
	if src.AvatarCompressionTierA > 0 {
		dstServer.AvatarCompressionTierA = src.AvatarCompressionTierA
	}
	if src.AvatarCompressionTierB > 0 {
		dstServer.AvatarCompressionTierB = src.AvatarCompressionTierB
	}
	dstServer.TrustedProxies = append([]string(nil), src.TrustedProxies...)
	dstServer.CdnIPHeader = src.CdnIpHeader
	dstServer.CorsOrigins = append([]string(nil), src.CorsOrigins...)
	dstServer.DebugMode = src.DebugMode
	dstServer.NormalizePublicNames()
	dstServer.ParseTrustedProxies()
	if dstDB != nil && src.Database != nil {
		ApplyDatabaseConfig(dstDB, src.Database)
	}
	if dstAudit != nil && src.AuditLog != nil {
		if src.AuditLog.RetentionDays > 0 {
			dstAudit.RetentionDays = int(src.AuditLog.RetentionDays)
		}
		if src.AuditLog.MaxRows > 0 {
			dstAudit.MaxRows = int(src.AuditLog.MaxRows)
		}
	}
	if src.Gpg != nil {
		ApplyGPGConfig(&dstServer.GPG, src.Gpg)
	}
}

func FromStorageConfig(c *config.Config) *pb.StorageConfig {
	if c == nil {
		return &pb.StorageConfig{}
	}
	storagePath := c.StoragePath
	if c.Runtime.Demo {
		storagePath = c.Runtime.DemoConfiguredStoragePath
	}
	return &pb.StorageConfig{
		StoragePath:           storagePath,
		EnableJavadocPreview:  c.EnableJavadocPreview,
		JavadocExtractPath:    c.JavadocExtractPath,
		MaxJavadocSizeMb:      c.MaxJavadocSizeMb,
		EnableCargodocPreview: c.EnableCargodocPreview,
		CargodocExtractPath:   c.CargodocExtractPath,
		MaxCargodocSizeMb:     c.MaxCargodocSizeMb,
	}
}

func ApplyStorageConfig(dst *config.Config, src *pb.StorageConfig) {
	if dst == nil || src == nil {
		return
	}
	dst.StoragePath = src.StoragePath
	dst.EnableJavadocPreview = src.EnableJavadocPreview
	dst.JavadocExtractPath = src.JavadocExtractPath
	dst.MaxJavadocSizeMb = src.MaxJavadocSizeMb
	dst.EnableCargodocPreview = src.EnableCargodocPreview
	dst.CargodocExtractPath = src.CargodocExtractPath
	dst.MaxCargodocSizeMb = src.MaxCargodocSizeMb
}

func FromGPGConfig(g config.GPGConfig) *pb.GpgConfig {
	return &pb.GpgConfig{KeyServers: append([]string(nil), g.KeyServers...)}
}

func ApplyGPGConfig(dst *config.GPGConfig, src *pb.GpgConfig) {
	if dst == nil || src == nil {
		return
	}
	dst.KeyServers = append([]string(nil), src.KeyServers...)
}

func FromProxyConfig(p config.ProxyConfig) *pb.ProxyConfig {
	proxies := make([]*pb.OutboundProxy, len(p.Proxies))
	for i := range p.Proxies {
		proxies[i] = &pb.OutboundProxy{
			Name:     p.Proxies[i].Name,
			Url:      p.Proxies[i].URL,
			Username: p.Proxies[i].Username,
			Password: p.Proxies[i].Password,
		}
	}
	return &pb.ProxyConfig{Selected: p.Selected, Proxies: proxies}
}

func ApplyProxyConfig(dst *config.ProxyConfig, src *pb.ProxyConfig) {
	if dst == nil || src == nil {
		return
	}
	dst.Selected = src.Selected
	dst.Proxies = make([]config.OutboundProxy, 0, len(src.Proxies))
	for _, proxy := range src.Proxies {
		if proxy == nil {
			continue
		}
		dst.Proxies = append(dst.Proxies, config.OutboundProxy{
			Name:     proxy.Name,
			URL:      proxy.Url,
			Username: proxy.Username,
			Password: proxy.Password,
		})
	}
}

func FromUpdaterConfig(u config.UpdaterConfig) *pb.UpdaterConfig {
	return &pb.UpdaterConfig{
		Channel: u.Channel,
		Mode:    u.Mode,
	}
}

func ApplyUpdaterConfig(dst *config.UpdaterConfig, src *pb.UpdaterConfig) {
	if dst == nil || src == nil {
		return
	}
	dst.Channel = src.Channel
	dst.Mode = src.Mode
}

func FromDatabaseConfig(d config.DatabaseConfig) *pb.DatabaseConfig {
	return &pb.DatabaseConfig{
		Driver:             d.Driver,
		Dsn:                d.Dsn,
		MaxOpenConns:       int32(d.MaxOpenConns),
		MaxIdleConns:       int32(d.MaxIdleConns),
		ConnMaxLifetimeSec: int32(d.ConnMaxLifetimeSec),
	}
}

func ApplyDatabaseConfig(dst *config.DatabaseConfig, src *pb.DatabaseConfig) {
	if dst == nil || src == nil {
		return
	}
	dst.Driver = src.Driver
	dst.Dsn = src.Dsn
	if src.MaxOpenConns > 0 {
		dst.MaxOpenConns = int(src.MaxOpenConns)
	}
	if src.MaxIdleConns > 0 {
		dst.MaxIdleConns = int(src.MaxIdleConns)
	}
	if src.ConnMaxLifetimeSec > 0 {
		dst.ConnMaxLifetimeSec = int(src.ConnMaxLifetimeSec)
	}
}

func ToMirrorCredentials(c *pb.MirrorCredentials) *config.MirrorCredentials {
	if c == nil {
		return nil
	}
	return &config.MirrorCredentials{
		Method:   c.Method,
		Login:    c.Login,
		Password: c.Password,
	}
}

func ToMirrorProxy(p *pb.MirrorProxy) *config.MirrorProxy {
	if p == nil {
		return nil
	}
	return &config.MirrorProxy{
		URL:      p.Url,
		Username: p.Username,
		Password: p.Password,
	}
}

func ToMirror(m *pb.Mirror) config.Mirror {
	if m == nil {
		return config.Mirror{}
	}
	out := config.Mirror{
		Name:           m.Name,
		URL:            m.Url,
		ArtifactURL:    m.ArtifactUrl,
		Persist:        m.Persist,
		CacheTTLSecs:   m.CacheTtlSecs,
		NegativeCache:  m.NegativeCache,
		TimeoutSecs:    m.TimeoutSecs,
		Authorization:  ToMirrorCredentials(m.Authorization),
		EnabledDate:    m.EnabledDate,
		AllowArtifacts: append([]string(nil), m.AllowArtifacts...),
		DenyArtifacts:  append([]string(nil), m.DenyArtifacts...),
		ProxyMode:      m.Proxy,
	}
	if out.CacheTTLSecs == 0 {
		out.CacheTTLSecs = config.DefaultCacheTTL()
	}
	if out.TimeoutSecs == 0 {
		out.TimeoutSecs = config.DefaultMirrorTimeout()
	}
	if out.EnabledDate == "" {
		out.EnabledDate = time.Now().Format("2006-01-02")
	}
	return out
}

func ToS3Config(s *pb.S3Config) *config.S3Config {
	if s == nil {
		return nil
	}
	return &config.S3Config{
		Enabled:           s.Enabled,
		Endpoint:          s.Endpoint,
		Bucket:            s.Bucket,
		Region:            s.Region,
		AccessKeyID:       s.AccessKeyId,
		SecretAccessKey:   s.SecretAccessKey,
		KeyPrefix:         s.KeyPrefix,
		ForcePathStyle:    s.ForcePathStyle,
		RedirectDownloads: s.RedirectDownloads,
	}
}

func ToRepository(r *pb.Repository) *config.Repository {
	if r == nil {
		return nil
	}
	mirrors := make([]config.Mirror, 0, len(r.Mirrors))
	for _, m := range r.Mirrors {
		if m == nil {
			continue
		}
		mirrors = append(mirrors, ToMirror(m))
	}
	proxy := ""
	if r.Proxy != nil {
		proxy = *r.Proxy
	}
	githubToken := ""
	if r.GithubToken != nil {
		githubToken = *r.GithubToken
	}
	gitlabToken := ""
	if r.GitlabToken != nil {
		gitlabToken = *r.GitlabToken
	}
	return &config.Repository{
		Name:                r.Name,
		CapacityLimitBytes:  r.GetCapacityLimitBytes(),
		Format:              strings.ToLower(strings.TrimSpace(r.Format)),
		Visibility:          r.Visibility,
		Mirrors:             mirrors,
		AllowRedeployment:   r.AllowRedeployment,
		RequireGPGSignature: r.RequireGpgSignature,
		PNPREnabled:         r.PnprEnabled,
		RequireSignature:    r.RequireSignature,
		S3:                  ToS3Config(r.S3),
		Proxy:               proxy,
		GitRepo:             ToGitRepoPolicy(r.GitRepo),
		GitHubToken:         githubToken,
		GitLabToken:         gitlabToken,
	}
}

func FromMavenDomainConfig(c config.MavenDomainConfig) *pb.MavenDomainConfig {
	return &pb.MavenDomainConfig{
		ReleaseValue: int32(c.ReleaseValue),
		ReleaseUnit:  c.ReleaseUnit,
	}
}

func ToMavenDomainConfig(m *pb.MavenDomainConfig) config.MavenDomainConfig {
	if m == nil {
		return config.MavenDomainConfig{}
	}
	return config.MavenDomainConfig{
		ReleaseValue: int(m.ReleaseValue),
		ReleaseUnit:  m.ReleaseUnit,
	}
}

func FromSuperTeamConfig(c config.SuperTeamConfig) *pb.SuperTeamConfig {
	return &pb.SuperTeamConfig{
		CreateLimit: int32(c.CreateLimit),
		JoinLimit:   int32(c.JoinLimit),
	}
}

func ToSuperTeamConfig(s *pb.SuperTeamConfig) config.SuperTeamConfig {
	if s == nil {
		return config.SuperTeamConfig{}
	}
	return config.SuperTeamConfig{
		CreateLimit: int(s.CreateLimit),
		JoinLimit:   int(s.JoinLimit),
	}
}

func FromPublicationQuotaConfig(c config.PublicationQuotaConfig) *pb.PublicationQuotaConfig {
	return &pb.PublicationQuotaConfig{
		FileLimit:        c.FileLimit,
		ByteLimit:        c.ByteLimit,
		PublicationLimit: c.PublicationLimit,
		Period:           c.Period,
	}
}

func ToPublicationQuotaConfig(p *pb.PublicationQuotaConfig) config.PublicationQuotaConfig {
	if p == nil {
		return config.PublicationQuotaConfig{}
	}
	return config.PublicationQuotaConfig{
		FileLimit:        p.FileLimit,
		ByteLimit:        p.ByteLimit,
		PublicationLimit: p.PublicationLimit,
		Period:           p.Period,
	}
}

func RegistrationConfigMessage(cfg config.RegistrationConfig) *pb.RegistrationConfig {
	return &pb.RegistrationConfig{
		Enabled:            cfg.Enabled,
		IpLimit:            cfg.IPLimit,
		DefaultPermissions: cfg.DefaultPermissions,
		IpInterval: &pb.RegistrationInterval{
			Value: cfg.IPInterval.Value,
			Unit:  cfg.IPInterval.Unit,
		},
		ProviderCooldown: &pb.RegistrationInterval{
			Value: cfg.ProviderCooldown.Value,
			Unit:  cfg.ProviderCooldown.Unit,
		},
	}
}

func RegistrationConfigFromMessage(msg *pb.RegistrationConfig) config.RegistrationConfig {
	if msg == nil {
		return config.DefaultRegistrationConfig()
	}
	cfg := config.RegistrationConfig{
		Enabled:            msg.GetEnabled(),
		IPLimit:            msg.GetIpLimit(),
		DefaultPermissions: msg.GetDefaultPermissions(),
	}
	if msg.IpInterval != nil {
		cfg.IPInterval = config.RegistrationInterval{
			Value: msg.IpInterval.Value,
			Unit:  msg.IpInterval.Unit,
		}
	}
	if msg.ProviderCooldown != nil {
		cfg.ProviderCooldown = config.RegistrationInterval{
			Value: msg.ProviderCooldown.Value,
			Unit:  msg.ProviderCooldown.Unit,
		}
	}
	return cfg
}

func FromCaptchaScopes(s config.CaptchaScopes) map[string]bool {
	return map[string]bool{
		config.CaptchaPasswordLogin:   s.PasswordLogin,
		config.CaptchaRegistration:    s.Registration,
		config.CaptchaManualMail:      s.ManualMail,
		config.CaptchaSuperTeamCreate: s.SuperTeamCreate,
		config.CaptchaDomainCreate:    s.DomainCreate,
		config.CaptchaPackageCreate:   s.PackageCreate,
		config.CaptchaAntiAbuse:       s.AntiAbuse,
	}
}

func ToCaptchaScopes(m map[string]bool) config.CaptchaScopes {
	if m == nil {
		return config.CaptchaScopes{}
	}
	return config.CaptchaScopes{
		PasswordLogin:   m[config.CaptchaPasswordLogin],
		Registration:    m[config.CaptchaRegistration],
		ManualMail:      m[config.CaptchaManualMail],
		SuperTeamCreate: m[config.CaptchaSuperTeamCreate],
		DomainCreate:    m[config.CaptchaDomainCreate],
		PackageCreate:   m[config.CaptchaPackageCreate],
		AntiAbuse:       m[config.CaptchaAntiAbuse],
	}
}

func FromCaptchaSettings(val config.CaptchaConfig) *pb.CaptchaSettings {
	return &pb.CaptchaSettings{
		Provider:         val.Provider,
		SiteKey:          val.SiteKey,
		SecretKey:        "",
		SecretConfigured: val.SecretKey != "",
		MinScore:         val.MinScore,
		Scopes:           FromCaptchaScopes(val.Scopes),
		FriendlyRegion:   val.FriendlyRegion,
	}
}

func FromCacheSettings(cfg cache.Config) *pb.CacheSettings {
	cfg.Normalize()
	configured := cfg.Password != ""
	return &pb.CacheSettings{
		Mode:               cfg.Mode,
		Address:            cfg.Address,
		Username:           cfg.Username,
		Password:           "",
		PasswordConfigured: configured,
		Database:           int32(cfg.Database),
		Tls:                cfg.TLS,
		TimeoutMs:          int32(cfg.TimeoutMS),
		RestartRequired:    true,
	}
}

func FromGitHubOAuthSettings(cfg config.GitHubOAuthConfig) *pb.GitHubOAuthSettings {
	return &pb.GitHubOAuthSettings{
		RevocationSecretConfigured: cfg.RevocationSecret != "",
		ClientId:                   cfg.ClientID,
		CallbackUrl:                cfg.CallbackURL,
		Enabled:                    cfg.Enabled,
		ClientSecretConfigured:     strings.TrimSpace(cfg.ClientSecret) != "",
	}
}
