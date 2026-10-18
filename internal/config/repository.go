/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package config

import (
	"fmt"
	"strings"

	"github.com/goccy/go-json"
	"go.yaml.in/yaml/v4"
)

type Repository struct {
	CapacityLimitBytes int64  `json:"capacity_limit_bytes,omitempty" yaml:"capacity_limit_bytes,omitempty"`
	Name               string `json:"name" yaml:"name"`
	// Format selects the client protocol. Empty is treated as Maven for
	// backwards compatibility with existing repositories.yaml files.
	Format              string                `json:"format,omitempty" yaml:"format,omitempty"`
	Visibility          string                `json:"visibility" yaml:"visibility"`
	Mirrors             []Mirror              `json:"mirrors" yaml:"mirrors"`
	AllowRedeployment   bool                  `json:"allow_redeployment" yaml:"allow_redeployment"`
	RequireGPGSignature bool                  `json:"require_gpg_signature" yaml:"require_gpg_signature"`
	PNPREnabled         bool                  `json:"pnpr_enabled" yaml:"pnpr_enabled"`
	RequireSignature    bool                  `json:"require_signature" yaml:"require_signature"`
	PublicationReview   string                `json:"publication_review,omitempty" yaml:"publication_review,omitempty"`
	DownloadStatistics  *bool                 `json:"download_statistics,omitempty" yaml:"download_statistics,omitempty"`
	S3                  *S3Config             `json:"s3,omitempty" yaml:"s3,omitempty"`
	MavenRestore        *MavenRestoreSettings `json:"maven_restore,omitempty" yaml:"maven_restore,omitempty"`
	Proxy               string                `json:"proxy,omitempty" yaml:"proxy,omitempty"`
	GitHubToken         string                `json:"github_token,omitempty" yaml:"github_token,omitempty"`
	GitLabToken         string                `json:"gitlab_token,omitempty" yaml:"gitlab_token,omitempty"`
	GitRepo             *GitRepoPolicy        `json:"git_repo,omitempty" yaml:"git_repo,omitempty"`
}

// MavenRestoreSettings preserves Maven-only policy while a repository uses the files engine.
type MavenRestoreSettings struct {
	Format              string `json:"format" yaml:"format"`
	AllowRedeployment   bool   `json:"allow_redeployment" yaml:"allow_redeployment"`
	RequireGPGSignature bool   `json:"require_gpg_signature" yaml:"require_gpg_signature"`
	PublicationReview   string `json:"publication_review,omitempty" yaml:"publication_review,omitempty"`
}

const (
	GitRepoModeLax    = "lax"
	GitRepoModeStrict = "strict"
)

type GitRepoQuota struct {
	MaxVersionSizeBytes      int64 `json:"max_version_size_bytes,omitempty" yaml:"max_version_size_bytes,omitempty"`
	MaxDailyTrafficBytes     int64 `json:"max_daily_traffic_bytes,omitempty" yaml:"max_daily_traffic_bytes,omitempty"`
	RetainLatestWorkflowRuns *bool `json:"retain_latest_workflow_runs,omitempty" yaml:"retain_latest_workflow_runs,omitempty"`
	RetainLatestReleases     *bool `json:"retain_latest_releases,omitempty" yaml:"retain_latest_releases,omitempty"`
}

func (q *GitRepoQuota) DeepCopy() *GitRepoQuota {
	if q == nil {
		return nil
	}
	cp := &GitRepoQuota{
		MaxVersionSizeBytes:  q.MaxVersionSizeBytes,
		MaxDailyTrafficBytes: q.MaxDailyTrafficBytes,
	}
	if q.RetainLatestWorkflowRuns != nil {
		v := *q.RetainLatestWorkflowRuns
		cp.RetainLatestWorkflowRuns = &v
	}
	if q.RetainLatestReleases != nil {
		v := *q.RetainLatestReleases
		cp.RetainLatestReleases = &v
	}
	return cp
}

type GitRepoPolicy struct {
	Mode                      string                   `json:"mode,omitempty" yaml:"mode,omitempty"`
	MaxVersionSizeBytes       int64                    `json:"max_version_size_bytes,omitempty" yaml:"max_version_size_bytes,omitempty"`
	MaxDailyTrafficBytes      int64                    `json:"max_daily_traffic_bytes,omitempty" yaml:"max_daily_traffic_bytes,omitempty"`
	RetainLatestWorkflowRuns  *bool                    `json:"retain_latest_workflow_runs,omitempty" yaml:"retain_latest_workflow_runs,omitempty"`
	RetainLatestReleases      *bool                    `json:"retain_latest_releases,omitempty" yaml:"retain_latest_releases,omitempty"`
	QuotaRequestCooldownHours int                      `json:"quota_request_cooldown_hours,omitempty" yaml:"quota_request_cooldown_hours,omitempty"`
	SuperTeamPrefix           string                   `json:"super_team_prefix,omitempty" yaml:"super_team_prefix,omitempty"`
	Owner                     string                   `json:"owner,omitempty" yaml:"owner,omitempty"`
	RegisteredRepos           []string                 `json:"registered_repos,omitempty" yaml:"registered_repos,omitempty"`
	RepoQuotas                map[string]*GitRepoQuota `json:"repo_quotas,omitempty" yaml:"repo_quotas,omitempty"`
}

func DefaultGitRepoPolicy() *GitRepoPolicy {
	retainWorkflows := true
	retainReleases := true
	return &GitRepoPolicy{
		Mode:                      GitRepoModeLax,
		MaxVersionSizeBytes:       300 * 1024 * 1024,
		MaxDailyTrafficBytes:      25 * 1024 * 1024 * 1024,
		RetainLatestWorkflowRuns:  &retainWorkflows,
		RetainLatestReleases:      &retainReleases,
		QuotaRequestCooldownHours: 72,
		RepoQuotas:                make(map[string]*GitRepoQuota),
	}
}

func (p *GitRepoPolicy) DeepCopy() *GitRepoPolicy {
	if p == nil {
		return nil
	}
	cp := &GitRepoPolicy{
		Mode:                      strings.Clone(p.Mode),
		MaxVersionSizeBytes:       p.MaxVersionSizeBytes,
		MaxDailyTrafficBytes:      p.MaxDailyTrafficBytes,
		QuotaRequestCooldownHours: p.QuotaRequestCooldownHours,
		SuperTeamPrefix:           strings.Clone(p.SuperTeamPrefix),
		Owner:                     strings.Clone(p.Owner),
	}
	if p.RetainLatestWorkflowRuns != nil {
		v := *p.RetainLatestWorkflowRuns
		cp.RetainLatestWorkflowRuns = &v
	}
	if p.RetainLatestReleases != nil {
		v := *p.RetainLatestReleases
		cp.RetainLatestReleases = &v
	}
	if p.RegisteredRepos != nil {
		cp.RegisteredRepos = append([]string(nil), p.RegisteredRepos...)
	}
	if p.RepoQuotas != nil {
		cp.RepoQuotas = make(map[string]*GitRepoQuota, len(p.RepoQuotas))
		for k, v := range p.RepoQuotas {
			cp.RepoQuotas[k] = v.DeepCopy()
		}
	}
	return cp
}

func (p *GitRepoPolicy) EffectiveMode() string {
	if p != nil && strings.EqualFold(strings.TrimSpace(p.Mode), GitRepoModeStrict) {
		return GitRepoModeStrict
	}
	return GitRepoModeLax
}

func (p *GitRepoPolicy) IsRepoRegistered(repoSlug string) bool {
	if p == nil {
		return false
	}
	repoSlug = strings.ToLower(strings.Trim(repoSlug, "/"))
	for _, registered := range p.RegisteredRepos {
		if strings.ToLower(strings.Trim(registered, "/")) == repoSlug {
			return true
		}
	}
	return false
}

// RenameRepo updates a registered repository slug from oldSlug to newSlug and transfers any custom quota.
func (p *GitRepoPolicy) RenameRepo(oldSlug, newSlug string) bool {
	if p == nil || oldSlug == "" || newSlug == "" {
		return false
	}
	oldLower := strings.ToLower(strings.Trim(oldSlug, "/"))
	newLower := strings.ToLower(strings.Trim(newSlug, "/"))
	if oldLower == newLower {
		return false
	}
	found := false
	for i, registered := range p.RegisteredRepos {
		if strings.ToLower(strings.Trim(registered, "/")) == oldLower {
			p.RegisteredRepos[i] = newSlug
			found = true
			break
		}
	}
	if !found {
		return false
	}
	if p.RepoQuotas != nil {
		if quota, exists := p.RepoQuotas[oldLower]; exists {
			delete(p.RepoQuotas, oldLower)
			p.RepoQuotas[newLower] = quota
		}
	}
	return true
}

func (p *GitRepoPolicy) ShouldRetainLatestWorkflowRuns() bool {
	if p == nil || p.RetainLatestWorkflowRuns == nil {
		return true
	}
	return *p.RetainLatestWorkflowRuns
}

func (p *GitRepoPolicy) ShouldRetainLatestReleases() bool {
	if p == nil || p.RetainLatestReleases == nil {
		return true
	}
	return *p.RetainLatestReleases
}

func (p *GitRepoPolicy) GetRepoQuota(repoSlug string) *GitRepoQuota {
	if p == nil || p.RepoQuotas == nil {
		return nil
	}
	return p.RepoQuotas[strings.ToLower(strings.Trim(repoSlug, "/"))]
}

func (p *GitRepoPolicy) SetRepoQuota(repoSlug string, quota *GitRepoQuota) {
	if p == nil {
		return
	}
	if p.RepoQuotas == nil {
		p.RepoQuotas = make(map[string]*GitRepoQuota)
	}
	p.RepoQuotas[strings.ToLower(strings.Trim(repoSlug, "/"))] = quota
}

func (p *GitRepoPolicy) EffectiveMaxVersionSizeBytes(repoSlug string) int64 {
	if q := p.GetRepoQuota(repoSlug); q != nil && q.MaxVersionSizeBytes > 0 {
		return q.MaxVersionSizeBytes
	}
	if p != nil {
		return p.MaxVersionSizeBytes
	}
	return 300 * 1024 * 1024
}

func (p *GitRepoPolicy) EffectiveMaxDailyTrafficBytes(repoSlug string) int64 {
	if q := p.GetRepoQuota(repoSlug); q != nil && q.MaxDailyTrafficBytes > 0 {
		return q.MaxDailyTrafficBytes
	}
	if p != nil {
		return p.MaxDailyTrafficBytes
	}
	return 25 * 1024 * 1024 * 1024
}

func (p *GitRepoPolicy) EffectiveRetainLatestWorkflowRuns(repoSlug string) bool {
	if q := p.GetRepoQuota(repoSlug); q != nil && q.RetainLatestWorkflowRuns != nil {
		return *q.RetainLatestWorkflowRuns
	}
	return p.ShouldRetainLatestWorkflowRuns()
}

func (p *GitRepoPolicy) EffectiveRetainLatestReleases(repoSlug string) bool {
	if q := p.GetRepoQuota(repoSlug); q != nil && q.RetainLatestReleases != nil {
		return *q.RetainLatestReleases
	}
	return p.ShouldRetainLatestReleases()
}

type repositorySerialization struct {
	CapacityLimitBytes  int64                 `json:"capacity_limit_bytes,omitempty" yaml:"capacity_limit_bytes,omitempty"`
	Name                string                `json:"name" yaml:"name"`
	Format              string                `json:"format,omitempty" yaml:"format,omitempty"`
	Visibility          string                `json:"visibility" yaml:"visibility"`
	Mirrors             []Mirror              `json:"mirrors" yaml:"mirrors"`
	AllowRedeployment   *bool                 `json:"allow_redeployment,omitempty" yaml:"allow_redeployment,omitempty"`
	RequireGPGSignature *bool                 `json:"require_gpg_signature,omitempty" yaml:"require_gpg_signature,omitempty"`
	PNPREnabled         *bool                 `json:"pnpr_enabled,omitempty" yaml:"pnpr_enabled,omitempty"`
	RequireSignature    *bool                 `json:"require_signature,omitempty" yaml:"require_signature,omitempty"`
	PublicationReview   string                `json:"publication_review,omitempty" yaml:"publication_review,omitempty"`
	DownloadStatistics  *bool                 `json:"download_statistics,omitempty" yaml:"download_statistics,omitempty"`
	S3                  *S3Config             `json:"s3,omitempty" yaml:"s3,omitempty"`
	MavenRestore        *MavenRestoreSettings `json:"maven_restore,omitempty" yaml:"maven_restore,omitempty"`
	Proxy               string                `json:"proxy,omitempty" yaml:"proxy,omitempty"`
	GitHubToken         string                `json:"github_token,omitempty" yaml:"github_token,omitempty"`
	GitLabToken         string                `json:"gitlab_token,omitempty" yaml:"gitlab_token,omitempty"`
	GitRepo             *GitRepoPolicy        `json:"git_repo,omitempty" yaml:"git_repo,omitempty"`
}

const (
	RepositoryFormatMaven        = "maven"
	RepositoryFormatMavenClassic = "maven-classic"
	RepositoryFormatFiles        = "files"
	RepositoryFormatCargo        = "cargo"
	RepositoryFormatDocker       = "docker"
	RepositoryFormatNPM          = "npm"
	RepositoryFormatConan        = "conan"
	RepositoryFormatConda        = "conda"
	RepositoryFormatCondaNative  = "conda-native"
	RepositoryFormatAPK          = "apk"
	RepositoryFormatAPT          = "apt"
	RepositoryFormatRPM          = "rpm"
	RepositoryFormatYUM          = "yum"
	RepositoryFormatGithub       = "github"
	RepositoryFormatGitLab       = "gitlab"

	PublicationReviewOff          = "off"
	PublicationReviewNewPackages  = "new_packages"
	PublicationReviewEveryVersion = "every_version"
)

// NormalizePublicationReviewPolicy returns one supported publication-review policy.
func NormalizePublicationReviewPolicy(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", PublicationReviewOff:
		return PublicationReviewOff, true
	case PublicationReviewNewPackages:
		return PublicationReviewNewPackages, true
	case PublicationReviewEveryVersion:
		return PublicationReviewEveryVersion, true
	default:
		return "", false
	}
}

// PublicationReviewPolicy returns the normalized review policy supported by this repository.
func (r *Repository) PublicationReviewPolicy() string {
	if r == nil || !r.SupportsPublicationReview() {
		return PublicationReviewOff
	}
	policy, valid := NormalizePublicationReviewPolicy(r.PublicationReview)
	if !valid {
		return PublicationReviewOff
	}
	return policy
}

// SupportsPublicationReview reports whether this repository engine has an atomic moderated publication path.
func (r *Repository) SupportsPublicationReview() bool {
	if r == nil {
		return false
	}
	return r.Engine().PublicationReview
}

// SupportsMirrors reports whether this repository engine supports upstream mirrors.
func (r *Repository) SupportsMirrors() bool {
	if r == nil {
		return false
	}
	return r.Engine().AllowsMirrors()
}

// IsGitMirror reports whether this repository mirrors an upstream Git provider.
func (r *Repository) IsGitMirror() bool {
	return r != nil && r.Engine().GitMirror
}

// NormalizedFormat returns the protocol name while preserving the historical
// empty value as Maven.
func (r *Repository) NormalizedFormat() string {
	if r == nil {
		return RepositoryFormatMaven
	}
	format := strings.ToLower(strings.TrimSpace(r.Format))
	if format == "" {
		return RepositoryFormatMaven
	}
	if engine, ok := LookupRepositoryEngine(format); ok && engine.Protocol != "" {
		return engine.Protocol
	}
	return format
}

// ConfiguredFormat returns the persisted protocol or Maven layout variant.
func (r *Repository) ConfiguredFormat() string {
	if r == nil {
		return RepositoryFormatMaven
	}
	format := strings.ToLower(strings.TrimSpace(r.Format))
	if format == "" {
		return RepositoryFormatMaven
	}
	return format
}

// UsesModernMavenLayout reports whether a Maven repository uses the domain catalog UI.
func (r *Repository) UsesModernMavenLayout() bool {
	return r != nil && r.NormalizedFormat() == RepositoryFormatMaven &&
		r.ConfiguredFormat() != RepositoryFormatMavenClassic
}

// serialization returns only fields supported by the repository protocol.
// Maven layout variants keep publication policy, Cargo keeps artifact URL
// templates, Docker omits GPG policy, and file storage keeps replacement only.
func (r Repository) serialization() repositorySerialization {
	serialized := repositorySerialization{
		CapacityLimitBytes: r.CapacityLimitBytes,
		Name:               r.Name, Format: r.ConfiguredFormat(), Visibility: r.Visibility, S3: r.S3,
		Mirrors: make([]Mirror, len(r.Mirrors)), MavenRestore: r.MavenRestore.DeepCopy(),
		DownloadStatistics: cloneRepositoryBool(r.DownloadStatistics), PublicationReview: r.PublicationReviewPolicy(),
	}
	for i := range r.Mirrors {
		serialized.Mirrors[i] = r.Mirrors[i].DeepCopy()
	}
	engine := r.Engine()
	if !engine.PublicationReview {
		serialized.PublicationReview = ""
	}
	if engine.Redeployment {
		serialized.AllowRedeployment = &r.AllowRedeployment
	}
	if engine.GPG {
		serialized.RequireGPGSignature = &r.RequireGPGSignature
	}
	if engine.PNPR {
		serialized.PNPREnabled = &r.PNPREnabled
	}
	if engine.Signature {
		serialized.RequireSignature = &r.RequireSignature
	}
	// Preserve the historical serialized mirror fields for structured registries.
	if engine.ClearMirrorArtifactURL {
		for i := range serialized.Mirrors {
			serialized.Mirrors[i].ArtifactURL = ""
		}
	}
	if r.Proxy != "" {
		serialized.Proxy = r.Proxy
	}
	if r.GitHubToken != "" {
		serialized.GitHubToken = r.GitHubToken
	}
	if r.GitLabToken != "" {
		serialized.GitLabToken = r.GitLabToken
	}
	if r.GitRepo != nil {
		serialized.GitRepo = r.GitRepo.DeepCopy()
	}

	return serialized
}

// DownloadStatisticsEnabled reports whether successful package downloads are counted.
// Structured package repositories default to enabled, while unstructured files opt in.
func (r *Repository) DownloadStatisticsEnabled() bool {
	if r == nil {
		return false
	}
	if r.DownloadStatistics != nil {
		return *r.DownloadStatistics
	}
	return r.Engine().DefaultDownloadStatistics()
}

func cloneRepositoryBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

// MarshalJSON emits protocol-specific repository configuration fields.
func (r Repository) MarshalJSON() ([]byte, error) {
	return json.MarshalOf(r.serialization())
}

// MarshalYAML emits protocol-specific repository configuration fields.
func (r Repository) MarshalYAML() (any, error) {
	return r.serialization(), nil
}

// IsSupportedRepositoryFormat reports whether the repository protocol is implemented.
func IsSupportedRepositoryFormat(format string) bool {
	_, supported := LookupRepositoryEngine(format)
	return supported
}

type MirroredRepositorySettings struct {
	Authorization             *MirrorCredentials `json:"authorization" yaml:"authorization"`
	Reference                 string             `json:"reference" yaml:"reference"`
	HTTPProxy                 string             `json:"http_proxy" yaml:"http_proxy"`
	AllowedGroups             []string           `json:"allowed_groups" yaml:"allowed_groups"`
	AllowedExtensions         []string           `json:"allowed_extensions" yaml:"allowed_extensions"`
	ConnectTimeout            int32              `json:"connect_timeout" yaml:"connect_timeout"`
	ReadTimeout               int32              `json:"read_timeout" yaml:"read_timeout"`
	Store                     bool               `json:"store" yaml:"store"`
	AuthenticatedFetchingOnly bool               `json:"authenticated_fetching_only" yaml:"authenticated_fetching_only"`
}

func (m *MirroredRepositorySettings) setDefaults() {
	if m.AllowedExtensions == nil {
		m.AllowedExtensions = DefaultAllowedExtensions()
	}
	if m.ConnectTimeout == 0 {
		m.ConnectTimeout = DefaultConnectTimeout()
	}
	if m.ReadTimeout == 0 {
		m.ReadTimeout = DefaultReadTimeout()
	}
}

func (m *MirroredRepositorySettings) UnmarshalJSON(data []byte) error {
	m.setDefaults()
	type alias MirroredRepositorySettings
	aux := (*alias)(m)
	return json.UnmarshalOf(data, aux)
}

func (m *MirroredRepositorySettings) UnmarshalYAML(value *yaml.Node) error {
	m.setDefaults()
	type alias MirroredRepositorySettings
	aux := (*alias)(m)
	return value.Decode(aux)
}

type StorageProviderSettings struct {
	Type  string          `json:"type" yaml:"type"`
	Value json.RawMessage `json:"-" yaml:"-"`
}

type storageProviderSettingsAlias StorageProviderSettings

type storageProviderSettingsWire struct {
	*storageProviderSettingsAlias
}

func (s *StorageProviderSettings) UnmarshalJSON(data []byte) error {
	aux := &storageProviderSettingsWire{
		storageProviderSettingsAlias: (*storageProviderSettingsAlias)(s),
	}
	if err := json.UnmarshalOf(data, &aux); err != nil {
		return err
	}
	s.Value = data
	return nil
}

func (s StorageProviderSettings) MarshalJSON() ([]byte, error) {
	if len(s.Value) > 0 {
		return s.Value, nil
	}
	return []byte(`{"type":"FileSystem"}`), nil
}

type RepositorySettings struct {
	ID                string                       `json:"id" yaml:"id"`
	Visibility        string                       `json:"visibility" yaml:"visibility"`
	Redeployment      bool                         `json:"redeployment" yaml:"redeployment"`
	PreserveSnapshots bool                         `json:"preserve_snapshots" yaml:"preserve_snapshots"`
	StorageProvider   StorageProviderSettings      `json:"storage_provider" yaml:"storage_provider"`
	StoragePolicy     string                       `json:"storage_policy" yaml:"storage_policy"`
	MetadataMaxAge    int64                        `json:"metadata_max_age" yaml:"metadata_max_age"`
	Proxied           []MirroredRepositorySettings `json:"proxied" yaml:"proxied"`
}

func (r *RepositorySettings) setDefaults() {
	if r.Visibility == "" {
		r.Visibility = DefaultVisibility()
	}
	if r.StoragePolicy == "" {
		r.StoragePolicy = DefaultStoragePolicy()
	}
}

func (r *RepositorySettings) UnmarshalJSON(data []byte) error {
	r.setDefaults()
	type alias RepositorySettings
	aux := (*alias)(r)
	return json.UnmarshalOf(data, aux)
}

func (r *RepositorySettings) UnmarshalYAML(value *yaml.Node) error {
	r.setDefaults()
	type alias RepositorySettings
	aux := (*alias)(r)
	return value.Decode(aux)
}

type MavenSettings struct {
	Repositories map[string]*Repository `json:"repositories" yaml:"repositories"`
}

func (m *MavenSettings) validatePublicationReviewPolicies() error {
	for name, repo := range m.Repositories {
		if repo == nil {
			continue
		}
		if repo.CapacityLimitBytes < 0 {
			return fmt.Errorf("repository %q has a negative capacity limit", name)
		}
		policy, valid := NormalizePublicationReviewPolicy(repo.PublicationReview)
		if !valid {
			return fmt.Errorf("repository %q has an invalid publication review policy", name)
		}
		if policy != PublicationReviewOff && !repo.SupportsPublicationReview() {
			return fmt.Errorf("repository %q does not support publication review", name)
		}
		if restore := repo.MavenRestore; restore != nil {
			if _, valid := NormalizePublicationReviewPolicy(restore.PublicationReview); !valid {
				return fmt.Errorf("repository %q has an invalid Maven restore review policy", name)
			}
		}
	}
	return nil
}

func (m *MavenSettings) setDefaults() {
	if m.Repositories == nil {
		m.Repositories = make(map[string]*Repository)
	}
	for _, repo := range m.Repositories {
		if repo == nil {
			continue
		}
		if strings.TrimSpace(repo.Format) == "" {
			repo.Format = RepositoryFormatMaven
		}
		engine := repo.Engine()
		if engine.AlwaysAllowRedeployment {
			repo.AllowRedeployment = true
		}
		if !engine.GPG {
			repo.RequireGPGSignature = false
		}
		if engine.PreservesMavenRestore {
			if repo.MavenRestore != nil {
				restoredFormat := strings.ToLower(strings.TrimSpace(repo.MavenRestore.Format))
				if restoredFormat != RepositoryFormatMaven && restoredFormat != RepositoryFormatMavenClassic {
					repo.MavenRestore = nil
				} else {
					repo.MavenRestore.Format = restoredFormat
				}
			}
		} else {
			repo.MavenRestore = nil
		}
		policy, valid := NormalizePublicationReviewPolicy(repo.PublicationReview)
		if !valid || !repo.SupportsPublicationReview() {
			policy = PublicationReviewOff
		}
		repo.PublicationReview = policy
		if policy != PublicationReviewOff {
			repo.AllowRedeployment = false
		}
		if !engine.PNPR {
			repo.PNPREnabled = false
		}
		if !engine.Signature {
			repo.RequireSignature = false
		}
	}
}

// Normalize validates repository policy without adding or removing repositories.
func (m *MavenSettings) Normalize() error {
	if err := m.validatePublicationReviewPolicies(); err != nil {
		return err
	}
	m.setDefaults()
	return nil
}

func (m *MavenSettings) UnmarshalJSON(data []byte) error {
	type alias MavenSettings
	if err := json.UnmarshalOf(data, (*alias)(m)); err != nil {
		return err
	}
	return m.Normalize()
}

func (m *MavenSettings) UnmarshalYAML(value *yaml.Node) error {
	type alias MavenSettings
	aux := (*alias)(m)
	if err := value.Decode(aux); err != nil {
		return err
	}
	return m.Normalize()
}

type S3Config struct {
	Endpoint          string `json:"endpoint" yaml:"endpoint"`
	Bucket            string `json:"bucket" yaml:"bucket"`
	Region            string `json:"region" yaml:"region"`
	AccessKeyID       string `json:"access_key_id" yaml:"access_key_id"`
	SecretAccessKey   string `json:"secret_access_key" yaml:"secret_access_key"`
	KeyPrefix         string `json:"key_prefix" yaml:"key_prefix"`
	Enabled           bool   `json:"enabled" yaml:"enabled"`
	ForcePathStyle    bool   `json:"force_path_style" yaml:"force_path_style"`
	RedirectDownloads bool   `json:"redirect_downloads" yaml:"redirect_downloads"`
}

func (s *S3Config) DeepCopy() *S3Config {
	if s == nil {
		return nil
	}
	return &S3Config{
		Enabled:           s.Enabled,
		Endpoint:          strings.Clone(s.Endpoint),
		Bucket:            strings.Clone(s.Bucket),
		Region:            strings.Clone(s.Region),
		AccessKeyID:       strings.Clone(s.AccessKeyID),
		SecretAccessKey:   strings.Clone(s.SecretAccessKey),
		KeyPrefix:         strings.Clone(s.KeyPrefix),
		ForcePathStyle:    s.ForcePathStyle,
		RedirectDownloads: s.RedirectDownloads,
	}
}

// DeepCopy returns an independent Maven policy snapshot.
func (m *MavenRestoreSettings) DeepCopy() *MavenRestoreSettings {
	if m == nil {
		return nil
	}
	return &MavenRestoreSettings{
		Format: strings.Clone(m.Format), AllowRedeployment: m.AllowRedeployment,
		RequireGPGSignature: m.RequireGPGSignature, PublicationReview: strings.Clone(m.PublicationReview),
	}
}

func (r *Repository) DeepCopy() *Repository {
	if r == nil {
		return nil
	}
	cloned := &Repository{
		CapacityLimitBytes:  r.CapacityLimitBytes,
		Name:                strings.Clone(r.Name),
		Format:              strings.Clone(r.Format),
		Visibility:          strings.Clone(r.Visibility),
		AllowRedeployment:   r.AllowRedeployment,
		RequireGPGSignature: r.RequireGPGSignature,
		PNPREnabled:         r.PNPREnabled,
		RequireSignature:    r.RequireSignature,
		PublicationReview:   strings.Clone(r.PublicationReview),
		DownloadStatistics:  cloneRepositoryBool(r.DownloadStatistics),
		S3:                  r.S3.DeepCopy(),
		MavenRestore:        r.MavenRestore.DeepCopy(),
		Proxy:               strings.Clone(r.Proxy),
		GitHubToken:         strings.Clone(r.GitHubToken),
		GitLabToken:         strings.Clone(r.GitLabToken),
		GitRepo:             r.GitRepo.DeepCopy(),
	}
	if r.Mirrors != nil {
		cloned.Mirrors = make([]Mirror, len(r.Mirrors))
		for i, m := range r.Mirrors {
			cloned.Mirrors[i] = m.DeepCopy()
		}
	}
	return cloned
}

func (r *Repository) EffectiveProxy() string {
	if r == nil {
		return ""
	}
	if r.Proxy != "" {
		return r.Proxy
	}
	for _, m := range r.Mirrors {
		if m.ProxyMode != "" {
			return m.ProxyMode
		}
	}
	return ""
}

func (r *Repository) EffectiveGitHubToken() string {
	if r == nil {
		return ""
	}
	if r.GitHubToken != "" {
		return r.GitHubToken
	}
	for _, m := range r.Mirrors {
		if m.Authorization != nil && m.Authorization.Password != "" {
			return m.Authorization.Password
		}
	}
	return ""
}

func (r *Repository) EffectiveGitLabToken() string {
	if r == nil {
		return ""
	}
	if r.GitLabToken != "" {
		return r.GitLabToken
	}
	for _, m := range r.Mirrors {
		if m.Authorization != nil && m.Authorization.Password != "" {
			return m.Authorization.Password
		}
	}
	return ""
}

func (r *Repository) EffectiveGitPolicy() *GitRepoPolicy {
	if r == nil || r.GitRepo == nil {
		return DefaultGitRepoPolicy()
	}
	return r.GitRepo
}

func (m *MavenSettings) DeepCopy() MavenSettings {
	cloned := MavenSettings{}
	if m.Repositories != nil {
		cloned.Repositories = make(map[string]*Repository, len(m.Repositories))
		for k, v := range m.Repositories {
			cloned.Repositories[strings.Clone(k)] = v.DeepCopy()
		}
	}
	return cloned
}
