/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package ticket

import (
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/auth"
	"renop/internal/service/cargo"
	"renop/internal/service/docker"
	"renop/internal/service/maven"
	"renop/internal/service/nativepkg"
	"renop/internal/service/npm"
	"renop/internal/service/storage"
	"renop/internal/storage/repositorygate"
)

func publicationDecisionReason(request decisionRequest) (string, bool) {
	code := strings.ToLower(strings.TrimSpace(request.ReasonCode))
	switch code {
	case "malware", "policy_violation", "invalid_metadata", "copyright", "quality":
		return "preset:" + code, true
	case "custom":
		reason, valid := core.NormalizeSuperTeamText(request.Reason, 505, false)
		if !valid || reason == "" {
			return "", false
		}
		return "custom:" + reason, true
	default:
		return "", false
	}
}

func canInspectPublicationTask(c fiber.Ctx, state *core.AppState, task *core.ReviewTask) (bool, error) {
	if auth.GetUser(c) == nil || task == nil || state == nil || state.GetDB() == nil {
		return false, nil
	}
	_, err := state.GetDB().GetTicket(task.ID, auth.GetUser(c).Username)
	return err == nil, err
}

func reviewFiles(c fiber.Ctx, state *core.AppState) error {
	if _, _, err := currentUser(c); err != nil {
		return reviewError(c, err)
	}
	task, err := state.GetDB().GetReviewTask(c.Params("id"))
	if err != nil {
		return reviewError(c, err)
	}
	allowed, err := canInspectPublicationTask(c, state, task)
	if err != nil {
		return reviewError(c, err)
	}
	if task.Kind != core.ReviewKindPublication || !allowed {
		return reviewError(c, core.ErrReviewPermissionDenied)
	}
	files, err := state.GetDB().ListReviewTaskFiles(task.ID)
	if err != nil {
		return reviewError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromReviewFileList(task.ID, files))
}

func downloadReviewFile(c fiber.Ctx, state *core.AppState) error {
	if _, _, err := currentUser(c); err != nil {
		return reviewError(c, err)
	}
	task, err := state.GetDB().GetReviewTask(c.Params("id"))
	if err != nil {
		return reviewError(c, err)
	}
	allowed, err := canInspectPublicationTask(c, state, task)
	if err != nil {
		return reviewError(c, err)
	}
	if task.Kind != core.ReviewKindPublication || task.Status != core.ReviewStatusPending || !allowed {
		return reviewError(c, core.ErrReviewPermissionDenied)
	}
	files, err := state.GetDB().ListReviewTaskFiles(task.ID)
	if err != nil {
		return reviewError(c, err)
	}
	fileID := strings.TrimSpace(c.Params("file_id"))
	for _, file := range files {
		if file != nil && file.ID == fileID {
			c.Set(fiber.HeaderCacheControl, "private, no-store")
			if task.ResourceType == core.ReviewResourceNPMPackage &&
				task.ResourceVersion == core.ReviewVersionPackageCreation {
				if err := npm.ServePackageCreationReview(c, state, task, file); err != nil {
					return reviewError(c, err)
				}
				return nil
			}
			if task.ResourceType == core.ReviewResourceDockerImage {
				if err := docker.ServePublicationReviewManifest(c, state, task, file); err != nil {
					return reviewError(c, err)
				}
				return nil
			}
			if err := storage.ServePublicationReviewFile(c, state, file); err != nil {
				return reviewError(c, err)
			}
			return nil
		}
	}
	return reviewError(c, core.ErrReviewFileNotFound)
}

func decidePublicationTask(c fiber.Ctx, state *core.AppState, username string,
	task *core.ReviewTask, request decisionRequest,
) (*core.ReviewTask, error) {
	user := auth.GetUser(c)
	if user == nil {
		return nil, core.ErrReviewPermissionDenied
	}
	teamStage := task.ReviewTeamPrefix != ""
	if teamStage {
		if task.ResourceVersion != core.ReviewVersionPackageCreation ||
			task.TargetTeamPrefix != task.ReviewTeamPrefix {
			return nil, core.ErrReviewInvalidRequest
		}
		if !user.IsManager() {
			role, err := state.GetDB().GetSuperTeamRole(task.ReviewTeamPrefix, user.Username)
			if err != nil || role < core.SuperTeamRoleManage {
				return nil, core.ErrReviewPermissionDenied
			}
		}
	} else if !user.CheckModeratePermission(task.Repository) {
		return nil, core.ErrReviewPermissionDenied
	}
	decision := strings.ToLower(strings.TrimSpace(request.Decision))
	reason := ""
	if decision == core.ReviewStatusRejected {
		var valid bool
		reason, valid = publicationDecisionReason(request)
		if !valid {
			return nil, core.ErrReviewInvalidRequest
		}
	}
	release := repositorygate.AcquireMutation(task.Repository)
	defer release()
	if task.ResourceType == core.ReviewResourceNativePackage {
		releaseResource := nativepkg.AcquireMutation(task.Repository, task.ResourceKey)
		defer releaseResource()
	}
	current, err := state.GetDB().GetReviewTask(task.ID)
	if err != nil {
		return nil, err
	}
	if current.Status != core.ReviewStatusPending {
		return nil, core.ErrReviewTaskConflict
	}
	now := time.Now().UnixMilli()
	if now-current.UpdatedAt < core.PublicationReviewSettleMillis {
		return nil, core.ErrReviewPublicationActive
	}
	files, err := state.GetDB().ListReviewTaskFiles(current.ID)
	if err != nil {
		return nil, err
	}
	if current.ResourceType == core.ReviewResourceMavenArtifact {
		cfg := state.Inner.Config.Load()
		if cfg == nil || cfg.Maven.Repositories[current.Repository] == nil {
			return nil, core.ErrReviewResourceConflict
		}
		for _, file := range files {
			if file != nil {
				if err := maven.EnsurePathMutable(state, cfg.Maven.Repositories[current.Repository], file.Path); err != nil {
					return nil, err
				}
			}
		}
	}
	if decision == core.ReviewStatusRejected {
		if current.ResourceType == core.ReviewResourceNativePackage {
			decided, err := state.GetDB().DecideReviewTask(current.ID, username, decision, reason, now)
			if err != nil {
				return nil, err
			}
			return decided, storage.DeletePublicationReviewFiles(state, files)
		}
		if err := storage.DeletePublicationReviewFiles(state, files); err != nil {
			return nil, err
		}
		return state.GetDB().DecideReviewTask(current.ID, username, decision, reason, now)
	}
	if decision != core.ReviewStatusApproved {
		return nil, core.ErrReviewInvalidRequest
	}
	if teamStage {
		cfg := state.Inner.Config.Load()
		if cfg == nil {
			return nil, core.ErrDatabaseUnavailable
		}
		repo := cfg.Maven.Repositories[current.Repository]
		if repo == nil {
			return nil, core.ErrReviewResourceConflict
		}
		if repo.PublicationReviewPolicy() != config.PublicationReviewOff {
			return state.GetDB().AdvancePackageCreationReview(current.ID, username, now)
		}
	}
	var rollback func() error
	switch current.ResourceType {
	case core.ReviewResourceNativePackage:
		if err := storage.ValidateNativeReview(state, current, files); err != nil {
			return nil, err
		}
		decided, err := state.GetDB().DecideReviewTask(current.ID, username, decision, "", now)
		if err != nil {
			return nil, err
		}
		if err := storage.UnblockPublicationReviewFiles(state, files); err != nil {
			return nil, err
		}
		return decided, nil
	case core.ReviewResourceMavenArtifact:
		if err := maven.ApprovePublicationReview(state, current); err != nil {
			return nil, err
		}
		rollback = func() error { return maven.RemoveApprovedPublicationMetadata(state, current) }
	case core.ReviewResourceNPMPackage:
		if current.ResourceVersion == core.ReviewVersionPackageCreation {
			decided, err := npm.ApprovePackageCreationReview(state, current, username, now)
			if err != nil {
				return nil, err
			}
			if err := storage.UnblockPublicationReviewFiles(state, files); err != nil {
				return nil, err
			}
			return decided, nil
		}
		previousDetails, err := state.GetDB().GetNPMPackageDetails(
			current.Repository, current.ResourceKey, current.RequestedBy)
		if err != nil || previousDetails == nil || previousDetails.Package == nil {
			return nil, errors.Join(core.ErrReviewResourceConflict, err)
		}
		previousTags := make(map[string]string, len(previousDetails.DistTags))
		maps.Copy(previousTags, previousDetails.DistTags)
		if err := npm.ApprovePublicationReview(state, current); err != nil {
			return nil, err
		}
		rollback = func() error {
			return npm.RemoveApprovedPublicationMetadata(state, current, previousDetails.Package, previousTags)
		}
	case core.ReviewResourceCargoPackage:
		cargoRollback, err := cargo.ApprovePublicationReview(state, current, storage.NewPackageStore())
		if err != nil {
			return nil, err
		}
		rollback = cargoRollback
	case core.ReviewResourceDockerImage:
		if current.ResourceVersion == core.ReviewVersionPackageCreation {
			decided, err := docker.ApproveImageCreationReview(
				c.Context(), state, current, username, now)
			if err != nil {
				return nil, err
			}
			if err := storage.UnblockPublicationReviewFiles(state, files); err != nil {
				return nil, err
			}
			return decided, nil
		}
		cfg := state.Inner.Config.Load()
		if cfg == nil {
			return nil, core.ErrDatabaseUnavailable
		}
		decided, err := docker.ApprovePublicationReview(
			state, current, storage.NewDockerStore(cfg.StoragePath), username, now)
		if err != nil {
			return nil, err
		}
		if err := storage.UnblockPublicationReviewFiles(state, files); err != nil {
			return nil, err
		}
		return decided, nil
	default:
		return nil, core.ErrReviewInvalidRequest
	}
	decided, err := state.GetDB().DecideReviewTask(current.ID, username, decision, "", now)
	if err != nil {
		return nil, errors.Join(err, rollback())
	}
	if err := storage.UnblockPublicationReviewFiles(state, files); err != nil {
		return nil, err
	}
	return decided, nil
}

type gitRepoQuotaPayload struct {
	TargetRepo               string `json:"target_repo,omitempty"`
	MaxVersionSizeBytes      int64  `json:"max_version_size_bytes"`
	MaxDailyTrafficBytes     int64  `json:"max_daily_traffic_bytes"`
	RetainLatestWorkflowRuns bool   `json:"retain_latest_workflow_runs"`
	RetainLatestReleases     bool   `json:"retain_latest_releases"`
	Reason                   string `json:"reason"`
}

func decideGitRepoTask(_ fiber.Ctx, state *core.AppState, username string, existing *core.ReviewTask, request decisionRequest) (*core.ReviewTask, error) {
	now := time.Now().UnixMilli()
	if request.Decision == core.ReviewStatusApproved {
		state.Inner.ConfigWriteLock.Lock()
		defer state.Inner.ConfigWriteLock.Unlock()

		cfg := state.Inner.Config.Load()
		if cfg == nil {
			return nil, core.ErrDatabaseUnavailable
		}
		repo, exists := cfg.Maven.Repositories[existing.Repository]
		if !exists || repo == nil {
			return nil, core.ErrReviewInvalidRequest
		}
		if repo.GitRepo == nil {
			repo.GitRepo = config.DefaultGitRepoPolicy()
		}

		if existing.Kind == core.ReviewKindGitRepoRegistration {
			targetRepo := strings.TrimSpace(existing.ResourceKey)
			if !repo.GitRepo.IsRepoRegistered(targetRepo) {
				repo.GitRepo.RegisteredRepos = append(repo.GitRepo.RegisteredRepos, targetRepo)
			}
		} else if existing.Kind == core.ReviewKindGitRepoQuota {
			payloadBytes, err := state.GetDB().GetReviewTaskPayload(existing.ID)
			if err != nil && !errors.Is(err, core.ErrReviewTaskNotFound) {
				return nil, err
			}
			var qp gitRepoQuotaPayload
			if len(payloadBytes) > 0 {
				_ = json.UnmarshalOf(payloadBytes, &qp)
			}
			targetRepo := strings.TrimSpace(qp.TargetRepo)
			if targetRepo == "" {
				targetRepo = strings.TrimSpace(existing.ResourceKey)
			}

			var maxVer = qp.MaxVersionSizeBytes
			if request.AdjustedMaxVersionSizeBytes != nil {
				maxVer = *request.AdjustedMaxVersionSizeBytes
			}
			var maxDaily = qp.MaxDailyTrafficBytes
			if request.AdjustedMaxDailyTrafficBytes != nil {
				maxDaily = *request.AdjustedMaxDailyTrafficBytes
			}
			var retainRuns = qp.RetainLatestWorkflowRuns
			if request.AdjustedRetainLatestWorkflowRuns != nil {
				retainRuns = *request.AdjustedRetainLatestWorkflowRuns
			}
			var retainRels = qp.RetainLatestReleases
			if request.AdjustedRetainLatestReleases != nil {
				retainRels = *request.AdjustedRetainLatestReleases
			}

			if targetRepo != "" {
				repo.GitRepo.SetRepoQuota(targetRepo, &config.GitRepoQuota{
					MaxVersionSizeBytes:      maxVer,
					MaxDailyTrafficBytes:     maxDaily,
					RetainLatestWorkflowRuns: &retainRuns,
					RetainLatestReleases:     &retainRels,
				})
			} else {
				repo.GitRepo.MaxVersionSizeBytes = maxVer
				repo.GitRepo.MaxDailyTrafficBytes = maxDaily
				repo.GitRepo.RetainLatestWorkflowRuns = &retainRuns
				repo.GitRepo.RetainLatestReleases = &retainRels
			}
		}

		if err := state.GetDB().SaveRepositorySettings(cfg.Maven); err != nil {
			return nil, err
		}
		state.Inner.Config.Store(cfg)
	}

	return state.GetDB().DecideReviewTask(existing.ID, username, request.Decision, request.Reason, now)
}
