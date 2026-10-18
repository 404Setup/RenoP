/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package status collects and exposes process and storage health metrics.
package status

import (
	"fmt"
	"renop/internal/pbconv"
	"runtime"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/klauspost/cpuid/v2"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/auth"
	"renop/internal/service/updater"
	"renop/pkg/version"

	"github.com/404Setup/RenoP/pkg/pb"
)

var archString = getArchitectureString()

func SetupRoutes(api fiber.Router, state *core.AppState) {
	api.Get("/status", func(c fiber.Ctx) error { return GetInstanceStatus(c, state) })
	api.Get("/status/instance", func(c fiber.Ctx) error { return GetInstanceStatus(c, state) })
	api.Get("/status/snapshots", func(c fiber.Ctx) error { return GetStatusSnapshots(c, state) })
	api.Get("/status/network", auth.RequireManager, func(c fiber.Ctx) error { return GetNetworkTraffic(c, state) })
	api.Get("/status/health", GetHealth)

	api.Get("/status/storage", func(c fiber.Ctx) error { return handleGetStorage(c, state) })
	api.Post("/status/storage/cleanup", func(c fiber.Ctx) error { return handleCleanupStorage(c, state) })

	api.Get("/status/database", func(c fiber.Ctx) error { return handleGetDatabase(c, state) })
	api.Post("/status/database/cleanup", func(c fiber.Ctx) error { return handleCleanupDatabase(c, state) })

	api.Get("/status/cache", func(c fiber.Ctx) error { return handleGetCache(c, state) })
	api.Post("/status/cache/cleanup", func(c fiber.Ctx) error { return handleCleanupCache(c, state) })
}

func getArchitectureString() string {
	arch := runtime.GOARCH
	if arch == "amd64" {
		lvl := min(max(cpuid.CPU.X64Level(), 1), 4)
		return fmt.Sprintf("amd64 (v%d)", lvl)
	}
	return arch
}

func GetInstanceStatus(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	isMgr := user != nil && user.IsManager()
	compact := c.Query("compact") == "true" || c.Query("view") == "basic"

	if !isMgr || compact {
		_, diskUsed, diskTotal := UpdateDiskStats(state)
		res := &pb.InstanceStatus{
			Version:         version.Version,
			Development:     version.IsDevelopment(),
			SoftwareVersion: version.SoftwareVersion,
			ReleaseVersion:  version.ReleaseVersion,
			BuildVersion:    version.BuildVersion,
			DiskUsed:        diskUsed,
			DiskTotal:       diskTotal,
		}
		return protohttp.Write(c, res)
	}

	memPtr := CachedMemory.Load()
	var usedMemory, vssMemory, totalMemory, renopUsedDisk, diskUsed, diskTotal uint64
	var logicalCores, physicalCores int
	if memPtr != nil {
		usedMemory = memPtr.UsedMemory
		vssMemory = memPtr.VssMemory
		totalMemory = memPtr.TotalMemory
		renopUsedDisk = memPtr.RenopUsedDisk
		diskUsed = memPtr.DiskUsed
		diskTotal = memPtr.DiskTotal
		logicalCores = memPtr.LogicalCores
		physicalCores = memPtr.PhysicalCores
	} else {
		initHardwareInfo()
		logicalCores = cachedLogicalCores
		physicalCores = cachedPhysicalCores
		totalMemory = cachedTotalMemory
		usedMemory, vssMemory = processMemoryWithFallback()
		if totalMemory == 0 {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			totalMemory = m.Sys
		}
		renopUsedDisk, diskUsed, diskTotal = UpdateDiskStats(state)
	}

	totalThreads := uint64(10000)
	usedThreads := uint64(runtime.NumGoroutine())
	availableThreads := totalThreads
	if usedThreads < availableThreads {
		availableThreads -= usedThreads
	} else {
		availableThreads = 0
	}
	failuresCount := state.Inner.FailuresCount.Load()

	uptime := time.Now().UnixMilli() - state.Inner.StartTime

	if state.IsDemo() {
		usedMemory, vssMemory, totalMemory = 96<<20, 384<<20, 8<<30
		renopUsedDisk, diskUsed, diskTotal = state.Inner.FileIndex.TotalFileBytes(), 20<<30, 100<<30
		logicalCores, physicalCores = 8, 4
		usedThreads, availableThreads, totalThreads, failuresCount = 20, 492, 512, 3
	}

	var dbUsed uint64
	if db := state.GetDB(); db != nil {
		if dbStats, err := db.GetDatabaseStats(); err == nil && dbStats != nil {
			dbUsed = dbStats.TotalSizeBytes
		}
	}
	var cacheUsed uint64
	if cacheStats := state.GetCacheStats(); cacheStats != nil {
		cacheUsed = cacheStats.TotalBytes
	}

	res := &pb.InstanceStatus{
		Version:           version.Version,
		Development:       version.IsDevelopment(),
		SoftwareVersion:   version.SoftwareVersion,
		ReleaseVersion:    version.ReleaseVersion,
		BuildVersion:      version.BuildVersion,
		Uptime:            uptime,
		UsedMemory:        usedMemory,
		VssMemory:         vssMemory,
		TotalMemory:       totalMemory,
		RenopUsedDisk:     renopUsedDisk,
		DiskUsed:          diskUsed,
		DiskTotal:         diskTotal,
		UsedThreads:       usedThreads,
		AvailableThreads:  availableThreads,
		TotalThreads:      totalThreads,
		Architecture:      archString,
		Os:                runtime.GOOS,
		LogicalCores:      int32(logicalCores),
		PhysicalCores:     int32(physicalCores),
		FailuresCount:     failuresCount,
		UpdateState:       updater.ToPbUpdateState(updater.GetUpdateState()),
		DebugMode:         DebugModeActive(),
		DatabaseUsedBytes: dbUsed,
		CacheUsedBytes:    cacheUsed,
	}
	res.NetworkInboundBytes, res.NetworkOutboundBytes, res.NetworkInboundRateBps, res.NetworkOutboundRateBps, res.ActiveConnections = defaultNetworkCollector.summary(state)

	return protohttp.Write(c, res)
}

func GetStatusSnapshots(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || user == auth.GuestUser {
		return c.SendStatus(fiber.StatusUnauthorized)
	}
	if !user.IsManager() {
		return c.SendStatus(fiber.StatusForbidden)
	}
	ptr := state.Inner.StatusSnapshots.Load()
	if ptr == nil {
		return protohttp.Write(c, &pb.StatusSnapshotList{Snapshots: []*pb.StatusSnapshot{}})
	}
	return protohttp.Write(c, pbconv.FromStatusSnapshots(*ptr))
}

func GetHealth(c fiber.Ctx) error {
	return c.JSON("UP")
}

func handleGetStorage(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	stats, err := GetStorageStats(state)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return protohttp.Write(c, pbconv.FromStorageStats(stats))
}

func handleCleanupStorage(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	res, err := CleanupStorage(state)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return protohttp.Write(c, pbconv.FromStorageCleanupResult(res))
}

func handleGetDatabase(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	stats, err := db.GetDatabaseStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return protohttp.Write(c, pbconv.FromDatabaseStats(stats))
}

func handleCleanupDatabase(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Database unavailable")
	}
	res, err := db.CleanupUnimportantData()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return protohttp.Write(c, pbconv.FromDatabaseCleanupResult(res))
}

func handleGetCache(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	stats := state.GetCacheStats()
	return protohttp.Write(c, pbconv.FromCacheStats(stats))
}

func handleCleanupCache(c fiber.Ctx, state *core.AppState) error {
	user := auth.GetUser(c)
	if user == nil || !user.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	res := state.PurgeAllCaches()
	return protohttp.Write(c, pbconv.FromCacheCleanupResult(res))
}
