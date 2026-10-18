/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"renop/internal/core"
)

func (s *DockerStore) RecordDockerBlob(repository, digest string, size int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	now := time.Now().UnixMilli()

	var existing int
	err := s.db.QueryRow(`SELECT 1 FROM docker_blobs WHERE repository = ? AND digest = ?`, repository, digest).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = s.db.Exec(`INSERT INTO docker_blobs (repository, digest, size, created_at) VALUES (?, ?, ?, ?)`, repository, digest, size, now)
		if err != nil {
			return fmt.Errorf("insert Docker blob: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("check Docker blob: %w", err)
	}
	return nil
}

// RecordDockerImageBlob links an uploaded or mounted blob to its target image before manifest publication.
func (s *DockerStore) RecordDockerImageBlob(repository, imageName, digest string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	if repository == "" || imageName == "" || digest == "" {
		return core.ErrDockerInvalidDigest
	}
	if err := s.db.EnsureResourceMutable(dockerLockTarget(repository, imageName, digest), false); err != nil {
		return err
	}
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM docker_image_blobs
		WHERE repository = ? AND image_name = ? AND manifest_digest = '' AND blob_digest = ?`,
		repository, imageName, digest).Scan(&exists)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect Docker upload blob link: %w", err)
	}
	if _, err := s.db.Exec(`INSERT INTO docker_image_blobs
		(repository, image_name, manifest_digest, blob_digest) VALUES (?, ?, '', ?)`,
		repository, imageName, digest); err != nil {
		return fmt.Errorf("record Docker upload blob link: %w", err)
	}
	return nil
}

func (s *DockerStore) HasDockerBlob(repository, digest string) (bool, int64, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, 0, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	var size int64
	err := s.db.QueryRow(`SELECT size FROM docker_blobs WHERE repository = ? AND digest = ?`, repository, digest).Scan(&size)
	if errors.Is(err, sql.ErrNoRows) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("check Docker blob existence: %w", err)
	}
	return true, size, nil
}

// DockerImageReferencesBlob reports whether a manifest in an image uses a blob.
func (s *DockerStore) DockerImageReferencesBlob(repository, imageName, digest string) (bool, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return false, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM docker_image_blobs
		WHERE repository = ? AND image_name = ? AND blob_digest = ? LIMIT 1`,
		repository, imageName, digest).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect Docker image blob reference: %w", err)
	}
	return true, nil
}

func (s *DockerStore) DeleteDockerBlob(repository, digest string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin delete Docker blob: %w", err)
	}
	defer tx.Rollback()
	if err := ensureDockerBlobMutableQuery(tx.QueryRow, repository, digest); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM docker_image_blobs WHERE repository = ? AND blob_digest = ?`, repository, digest); err != nil {
		return fmt.Errorf("delete Docker blob references: %w", err)
	}
	_, err = tx.Exec(`DELETE FROM docker_blobs WHERE repository = ? AND digest = ?`, repository, digest)
	if err != nil {
		return fmt.Errorf("delete Docker blob: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete Docker blob: %w", err)
	}
	return nil
}
