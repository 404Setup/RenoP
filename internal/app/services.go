/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"renop/internal/core"
	"renop/internal/middleware"
	"renop/internal/security"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/mailqueue"
	"renop/internal/service/maven"
	"renop/internal/service/nativepkg/nativesign"
	"renop/internal/service/npm"
	"renop/internal/service/statistics"
	"renop/internal/service/status"
	"renop/internal/service/storage"
	"renop/internal/service/tasks"
	"renop/internal/service/traffic"
	"renop/internal/service/updater"
	"renop/internal/service/upload"
	"renop/internal/storage/index"
)

const (
	statusSnapshotInterval          = 20 * time.Second
	indexSaveInterval               = 10 * time.Second
	sessionCleanupInterval          = time.Minute
	securityCleanupInterval         = time.Minute
	fidoCleanupInterval             = 5 * time.Minute
	ipLimiterCleanupInterval        = 5 * time.Minute
	databaseCacheInterval           = 2 * time.Minute
	auditCleanupInterval            = 10 * time.Minute
	downloadStatisticsFlushInterval = 2 * time.Second
	gpgQueuePollInterval            = time.Second
	uploadCleanupInterval           = time.Minute
)

// ServiceRuntime owns the shared periodic scheduler and shutdown finalizers.
type ServiceRuntime struct {
	scheduler       *tasks.Scheduler
	state           *core.AppState
	indexSave       func(context.Context)
	downloadCounter *statistics.Counter
	closeOnce       sync.Once
	closeErr        error
	stopLogs        func()
	stopMail        func()
}

// Close stops periodic work, persists pending index and download-statistics state, and
// releases the file watcher.
func (runtime *ServiceRuntime) Close() error {
	if runtime == nil {
		return nil
	}
	runtime.closeOnce.Do(func() {
		if runtime.scheduler != nil {
			runtime.scheduler.Close()
		}
		var closeErrors []error
		security.StopCDNUpdater()
		if runtime.stopMail != nil {
			runtime.stopMail()
		}
		if runtime.state != nil && runtime.state.Inner != nil {
			runtime.state.Inner.IndexWatcherMutex.Lock()
			watcher := runtime.state.Inner.IndexWatcher
			runtime.state.Inner.IndexWatcher = nil
			runtime.state.Inner.IndexWatcherMutex.Unlock()
			if watcher != nil {
				if err := watcher.Close(); err != nil {
					closeErrors = append(closeErrors, err)
				}
			}
		}
		if runtime.downloadCounter != nil {
			if err := runtime.downloadCounter.Flush(); err != nil {
				closeErrors = append(closeErrors, err)
			}
		}
		if runtime.state != nil {
			if err := status.FlushNetworkTraffic(runtime.state); err != nil {
				closeErrors = append(closeErrors, err)
			}
		}
		if runtime.indexSave != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			runtime.indexSave(ctx)
			cancel()
		}
		runtime.closeErr = errors.Join(closeErrors...)
		if runtime.stopLogs != nil {
			runtime.stopLogs()
		}
		if runtime.state != nil && runtime.state.Inner != nil {
			runtime.closeErr = errors.Join(runtime.closeErr, runtime.state.Inner.RemoteCache.Close())
		}
	})
	return runtime.closeErr
}

// StartServices starts event-driven workers and registers coalescible periodic
// maintenance on one process-wide scheduler.
func StartServices(state *core.AppState, bootstrapContext BootstrapContext) (*ServiceRuntime, error) {
	if state.IsDemo() {
		return &ServiceRuntime{state: state}, nil
	}
	if state == nil || state.Inner == nil {
		return nil, errors.New("application state is unavailable")
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return nil, errors.New("application configuration is unavailable")
	}
	storagePath := cfg.StoragePath
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	for repoName := range cfg.Maven.Repositories {
		if err := os.MkdirAll(filepath.Join(storagePath, repoName), 0755); err != nil {
			return nil, fmt.Errorf("create repository directory %q: %w", repoName, err)
		}
	}
	indexSave := tasks.NewIndexSaveTask(state, bootstrapContext.IndexPath)
	downloadCounter := statistics.GetCounter(state)
	uploadCleanup := upload.NewCleanupTask(storagePath)
	scheduler := tasks.NewScheduler()
	runtimeServices := &ServiceRuntime{
		scheduler:       scheduler,
		state:           state,
		indexSave:       indexSave,
		downloadCounter: downloadCounter,
		stopLogs:        audit.StartAuditLogConsumer(state),
	}
	security.StartCDNUpdater()
	if err := auth.EnsureMFAKey(state, bootstrapContext.ConfigPath); err != nil {
		return nil, errors.Join(err, runtimeServices.Close())
	}
	if err := nativesign.EnsureKeys(state, bootstrapContext.ConfigPath); err != nil {
		return nil, errors.Join(err, runtimeServices.Close())
	}
	stopMail, err := mailqueue.Start(state, bootstrapContext.ConfigPath)
	if err != nil {
		return nil, errors.Join(err, runtimeServices.Close())
	}
	runtimeServices.stopMail = stopMail
	schedule := func(name string, interval, initialDelay time.Duration, run func(context.Context)) error {
		if err := scheduler.Schedule(name, interval, initialDelay, run); err != nil {
			return errors.Join(err, runtimeServices.Close())
		}
		return nil
	}
	loginSecurityCursor := ""
	if err := schedule("login-security-cleanup", 10*time.Minute, time.Minute, func(context.Context) {
		if database, ok := state.GetDB().(interface {
			PruneLoginSecurity(string, int64) (string, error)
		}); ok {
			next, err := database.PruneLoginSecurity(loginSecurityCursor, time.Now().UnixMilli())
			if err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to prune login security: %v", err)
				return
			}
			loginSecurityCursor = next
		}
	}); err != nil {
		return nil, err
	}

	registrations := []struct {
		name         string
		interval     time.Duration
		initialDelay time.Duration
		run          func(context.Context)
	}{
		{"status-snapshot", statusSnapshotInterval, 0, func(context.Context) {
			status.UpdateStatusSnapshot(state)
		}},
		{"status-network-sample", time.Second, time.Second, func(context.Context) {
			status.SampleNetworkTick()
		}},
		{"status-network-flush", 10 * time.Second, 10 * time.Second, func(context.Context) {
			if err := status.FlushNetworkTraffic(state); err != nil {
				log.Printf("Failed to flush network telemetry: %v", err)
			}
		}},
		{"index-save", indexSaveInterval, indexSaveInterval, indexSave},
		{"artifact-deduplication", 24 * time.Hour, time.Minute, func(ctx context.Context) {
			storage.DeduplicateExisting(ctx, state)
		}},
		{"s3-content-collection", time.Minute, 2 * time.Minute, storage.NewS3ContentCollectionTask(state)},
		{"maven-domain-health", time.Minute, time.Minute, func(ctx context.Context) {
			maven.CheckDomainHealth(ctx, state)
		}},
		{"session-cleanup", sessionCleanupInterval, sessionCleanupInterval, func(context.Context) {
			if err := tasks.CleanExpiredSessions(state, time.Now()); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to clean expired sessions: %v", err)
			}
		}},
		{"security-cache-cleanup", securityCleanupInterval, securityCleanupInterval, func(context.Context) {
			tasks.PruneAuthCache(state, time.Now())
			state.Inner.AnomalyFailures.PruneExpired()
			if err := state.GetDB().CleanRegistrations(time.Now().UnixMilli()); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to clean expired registrations: %v", err)
			}
			if err := state.GetDB().CleanExpiredSuperTeamInvitations(time.Now().UnixMilli()); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to clean expired global team invitations: %v", err)
			}
			if err := state.GetDB().CleanExpiredPublicationQuotaReservations(time.Now().UnixMilli()); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to clean expired publication quota reservations: %v", err)
			}
			if err := state.GetDB().CleanupRetiredAccountData(time.Now().UnixMilli(), 100); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to clean retired account retention data: %v", err)
			}
		}},
		{"fido-session-cleanup", fidoCleanupInterval, fidoCleanupInterval, func(context.Context) {
			auth.PruneExpiredFidoSessions(time.Now())
			auth.PruneExpiredMFAChallenges(time.Now())
		}},
		{"ip-limiter-cleanup", ipLimiterCleanupInterval, ipLimiterCleanupInterval, func(context.Context) {
			middleware.PruneIPLimiters()
		}},
		{"database-cache-eviction", databaseCacheInterval, databaseCacheInterval, func(context.Context) {
			if evicter, ok := state.Inner.DB.(interface{ EvictExpiredCaches() }); ok {
				evicter.EvictExpiredCaches()
			}
		}},
		{"audit-log-cleanup", auditCleanupInterval, auditCleanupInterval, func(context.Context) {
			audit.CleanExpiredLogs(state)
		}},
		{"traffic-log-cleanup", auditCleanupInterval, auditCleanupInterval, func(context.Context) {
			if err := traffic.CleanExpiredLogs(state); err != nil {
				log.Printf("Failed to clean traffic logs: %v", err)
			}
		}},
		{"download-statistics-flush", downloadStatisticsFlushInterval, downloadStatisticsFlushInterval, func(context.Context) {
			if err := downloadCounter.Flush(); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Failed to flush download statistics: %v", err)
			}
		}},
		{"gpg-release-poll", gpgQueuePollInterval, gpgQueuePollInterval, func(context.Context) {
			storage.NotifyGPGReleaseWorker(state)
		}},
		{"upload-cleanup", uploadCleanupInterval, 0, func(context.Context) {
			uploadCleanup()
		}},
		{"npm-pnpr-generator", 30 * time.Second, 5 * time.Second, func(ctx context.Context) {
			npm.GenerateMissingPNPR(ctx, state, storage.NewPackageStore())
		}},
		{"updater-check", updater.AutoCheckInterval, updater.AutoCheckInitialDelay, func(ctx context.Context) {
			if err := updater.RunScheduledCheck(ctx, state); err != nil {
				state.Inner.FailuresCount.Add(1)
				log.Printf("Scheduled updater check failed: %v", err)
			}
		}},
	}
	for _, registration := range registrations {
		if err := schedule(registration.name, registration.interval, registration.initialDelay, registration.run); err != nil {
			return nil, err
		}
	}

	watcher, err := index.StartFileWatcher(storagePath, state.Inner.FileIndex)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("start storage watcher: %w", err), runtimeServices.Close())
	}
	state.Inner.IndexWatcherMutex.Lock()
	state.Inner.IndexWatcher = watcher
	state.Inner.IndexWatcherMutex.Unlock()

	storage.StartGPGReleaseWorker(state)
	index.RebuildIndexAsync(storagePath, state.Inner.FileIndex)
	return runtimeServices, nil
}
