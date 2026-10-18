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

func (s *DockerStore) GetDockerTag(repository, imageName, tag string) (*core.DockerTag, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	tag = SanitizeInputString(strings.TrimSpace(tag), 128)
	t := &core.DockerTag{}
	err := s.db.QueryRow(
		`SELECT repository, image_name, tag, digest, media_type, size, config_digest, publisher, created_at, updated_at
		 FROM docker_tags WHERE repository = ? AND image_name = ? AND tag = ?`,
		repository, imageName, tag,
	).Scan(&t.Repository, &t.ImageName, &t.Tag, &t.Digest, &t.MediaType, &t.Size, &t.ConfigDigest, &t.Publisher, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get Docker tag: %w", err)
	}
	return t, nil
}

func (s *DockerStore) ListDockerTags(repository, imageName, last string, limit int) ([]*core.DockerTag, error) {
	return s.ListDockerTagsForViewer(repository, imageName, last, limit, "", true)
}

// ListDockerTagsForViewer filters read locks before applying the tag cursor and page size.
func (s *DockerStore) ListDockerTagsForViewer(repository, imageName, last string, limit int, username string, moderator bool) ([]*core.DockerTag, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	last = SanitizeInputString(strings.TrimSpace(last), 128)
	if limit < 1 || limit > 100 {
		limit = 50
	}

	query := `SELECT t.repository, t.image_name, t.tag, t.digest, t.media_type, t.size, t.config_digest,
		COALESCE(NULLIF(t.publisher, ''), man.publisher, ''), t.created_at, t.updated_at
		FROM docker_tags t LEFT JOIN docker_manifests man ON man.repository = t.repository
		AND man.image_name = t.image_name AND man.digest = t.digest`
	args := []any{}
	visibility := ""
	if !moderator {
		userID := ""
		if username != "" && !strings.EqualFold(username, "guest") {
			var err error
			userID, err = s.db.userIDForUsername(username)
			if err != nil && !errors.Is(err, core.ErrUserProfileNotFound) {
				return nil, err
			}
		}
		query += ` JOIN docker_images p ON p.repository = t.repository AND p.image_name = t.image_name
			LEFT JOIN docker_members m ON m.repository = p.repository AND m.image_name = p.image_name AND m.user_id = ?
			LEFT JOIN super_team_members stm ON stm.team_prefix = p.super_team_prefix AND stm.user_id = ?`
		args = append(args, userID, userID)
		visibility = ` AND (m.user_id IS NOT NULL OR stm.user_id IS NOT NULL OR NOT EXISTS (
			SELECT 1 FROM ` + resourceLocksQuery("docker") + ` l WHERE l.format = 'docker' AND l.mode = 'read'
			AND l.repository = t.repository AND l.resource_name = t.image_name AND (l.version = '' OR l.version = t.digest)))`
		if s.db.ClickHouse != nil {
			query += dockerVersionLockJoin("t", "t.digest")
			visibility = ` AND (m.user_id IS NOT NULL OR stm.user_id IS NOT NULL OR
				(package_lock.resource_name IS NULL AND version_lock.resource_name IS NULL))`
		}
	}
	query += ` WHERE t.repository = ? AND t.image_name = ?` + visibility
	args = append(args, repository, imageName)
	if last != "" {
		query += ` AND t.tag > ?`
		args = append(args, last)
	}
	query += ` ORDER BY t.tag LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list Docker tags: %w", err)
	}
	defer rows.Close()

	tags := make([]*core.DockerTag, 0, limit)
	for rows.Next() {
		t := &core.DockerTag{}
		if err := rows.Scan(&t.Repository, &t.ImageName, &t.Tag, &t.Digest, &t.MediaType, &t.Size, &t.ConfigDigest, &t.Publisher, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan Docker tag: %w", err)
		}
		tags = append(tags, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Docker tags: %w", err)
	}

	return tags, nil
}

func (s *DockerStore) GetDockerManifest(repository, imageName, digest string) (*core.DockerManifest, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	m := &core.DockerManifest{}
	var rawJSON string
	err := s.db.QueryRow(
		`SELECT repository, image_name, digest, media_type, size, config_digest, publisher, raw_json, created_at
		 FROM docker_manifests WHERE repository = ? AND image_name = ? AND digest = ?`,
		repository, imageName, digest,
	).Scan(&m.Repository, &m.ImageName, &m.Digest, &m.MediaType, &m.Size, &m.ConfigDigest, &m.Publisher, &rawJSON, &m.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get Docker manifest: %w", err)
	}
	m.RawJSON = []byte(rawJSON)
	return m, nil
}

func (s *DockerStore) PutDockerManifest(manifest *core.DockerManifest, tag string, username string) error {
	return s.putDockerManifest(manifest, tag, username, false)
}

// CacheDockerManifest records a manifest fetched through a configured mirror.
// Unlike client publication, mirror caching may create an unowned public image.
func (s *DockerStore) CacheDockerManifest(manifest *core.DockerManifest, tag string) error {
	return s.putDockerManifest(manifest, tag, "mirror", true)
}

type dockerManifestWrite struct {
	manifest          *core.DockerManifest
	repository        string
	imageName         string
	digest            string
	mediaType         string
	configDigest      string
	tag               string
	username          string
	now               int64
	allowMirrorCreate bool
}

func normalizeDockerManifestWrite(manifest *core.DockerManifest, tag, username string,
	allowMirrorCreate bool, now int64,
) (*dockerManifestWrite, error) {
	if manifest == nil {
		return nil, errors.New("missing Docker manifest")
	}
	repository, imageName := sanitizeDockerKey(manifest.Repository, manifest.ImageName)
	write := &dockerManifestWrite{
		manifest: manifest, repository: repository, imageName: imageName,
		digest:       strings.ToLower(SanitizeInputString(strings.TrimSpace(manifest.Digest), 128)),
		mediaType:    SanitizeInputString(strings.TrimSpace(manifest.MediaType), 128),
		configDigest: strings.ToLower(SanitizeInputString(strings.TrimSpace(manifest.ConfigDigest), 128)),
		tag:          SanitizeInputString(strings.TrimSpace(tag), 128), username: sanitizeDockerUsername(username),
		now: now, allowMirrorCreate: allowMirrorCreate,
	}
	if write.repository == "" || write.imageName == "" || write.digest == "" ||
		write.mediaType == "" || write.username == "" || now <= 0 {
		return nil, core.ErrDockerManifestInvalid
	}
	return write, nil
}

func (s *DockerStore) putDockerManifest(manifest *core.DockerManifest, tag string, username string, allowMirrorCreate bool) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	write, err := normalizeDockerManifestWrite(manifest, tag, username, allowMirrorCreate, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin Docker manifest transaction: %w", err)
	}
	defer tx.Rollback()
	if err := putDockerManifestTx(tx, write); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Docker manifest: %w", err)
	}
	return nil
}

func putDockerManifestTx(tx *Tx, write *dockerManifestWrite) error {
	if tx == nil || write == nil || write.manifest == nil {
		return core.ErrDatabaseUnavailable
	}
	manifest := write.manifest
	repository, imageName := write.repository, write.imageName
	digest, mediaType, configDigest := write.digest, write.mediaType, write.configDigest
	tag, username, now := write.tag, write.username, write.now
	allowMirrorCreate := write.allowMirrorCreate
	var err error

	var pushEnabled int
	err = tx.QueryRow(`SELECT push_enabled FROM docker_images WHERE repository = ? AND image_name = ?`, repository, imageName).Scan(&pushEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		if !allowMirrorCreate {
			return core.ErrDockerImageNotFound
		}
		if _, err = tx.Exec(
			`INSERT INTO docker_images (repository, image_name, description, readme, publisher, pull_count, private, push_enabled, created_at, updated_at) VALUES (?, ?, '', '', ?, 0, 0, 0, ?, ?)`,
			repository, imageName, username, now, now,
		); err != nil {
			return fmt.Errorf("insert Docker image: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("check Docker image: %w", err)
	} else {
		if allowMirrorCreate && pushEnabled != 0 {
			return core.ErrDockerImageExists
		}
		if !allowMirrorCreate && pushEnabled == 0 {
			return core.ErrDockerImageNotFound
		}
		if username != "" {
			if _, err = tx.Exec(`UPDATE docker_images SET publisher = CASE WHEN publisher = '' THEN ? ELSE publisher END, updated_at = ? WHERE repository = ? AND image_name = ?`, username, now, repository, imageName); err != nil {
				return fmt.Errorf("update Docker image timestamp: %w", err)
			}
		} else {
			if _, err = tx.Exec(`UPDATE docker_images SET updated_at = ? WHERE repository = ? AND image_name = ?`, now, repository, imageName); err != nil {
				return fmt.Errorf("update Docker image timestamp: %w", err)
			}
		}
	}

	if err := ensureResourceMutableQuery(tx.QueryRow, dockerLockTarget(repository, imageName, digest), false); err != nil {
		return err
	}
	if tag != "" {
		if err := ensureDockerTagMutableQuery(tx.QueryRow, repository, imageName, tag); err != nil {
			return err
		}
	}
	// Upsert docker_manifests record
	var existingManifest int
	err = tx.QueryRow(`SELECT 1 FROM docker_manifests WHERE repository = ? AND image_name = ? AND digest = ?`, repository, imageName, digest).Scan(&existingManifest)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = tx.Exec(
			`INSERT INTO docker_manifests (repository, image_name, digest, media_type, size, config_digest, publisher, raw_json, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			repository, imageName, digest, mediaType, manifest.Size, configDigest, username, string(manifest.RawJSON), now,
		); err != nil {
			return fmt.Errorf("insert Docker manifest: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("check Docker manifest: %w", err)
	} else {
		if username != "" {
			if _, err = tx.Exec(
				`UPDATE docker_manifests SET media_type = ?, size = ?, config_digest = ?, publisher = ?, raw_json = ?
				 WHERE repository = ? AND image_name = ? AND digest = ?`,
				mediaType, manifest.Size, configDigest, username, string(manifest.RawJSON), repository, imageName, digest,
			); err != nil {
				return fmt.Errorf("update Docker manifest: %w", err)
			}
		} else {
			if _, err = tx.Exec(
				`UPDATE docker_manifests SET media_type = ?, size = ?, config_digest = ?, raw_json = ?
				 WHERE repository = ? AND image_name = ? AND digest = ?`,
				mediaType, manifest.Size, configDigest, string(manifest.RawJSON), repository, imageName, digest,
			); err != nil {
				return fmt.Errorf("update Docker manifest: %w", err)
			}
		}
	}

	// If tag is supplied and not a digest, upsert docker_tags
	if tag != "" && !strings.HasPrefix(tag, "sha256:") {
		var existingTag int
		err = tx.QueryRow(`SELECT 1 FROM docker_tags WHERE repository = ? AND image_name = ? AND tag = ?`, repository, imageName, tag).Scan(&existingTag)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err = tx.Exec(
				`INSERT INTO docker_tags (repository, image_name, tag, digest, media_type, size, config_digest, publisher, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				repository, imageName, tag, digest, mediaType, manifest.Size, configDigest, username, now, now,
			); err != nil {
				return fmt.Errorf("insert Docker tag: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("check Docker tag: %w", err)
		} else {
			if username != "" {
				if _, err = tx.Exec(
					`UPDATE docker_tags SET digest = ?, media_type = ?, size = ?, config_digest = ?, publisher = ?, updated_at = ?
					 WHERE repository = ? AND image_name = ? AND tag = ?`,
					digest, mediaType, manifest.Size, configDigest, username, now, repository, imageName, tag,
				); err != nil {
					return fmt.Errorf("update Docker tag: %w", err)
				}
			} else {
				if _, err = tx.Exec(
					`UPDATE docker_tags SET digest = ?, media_type = ?, size = ?, config_digest = ?, updated_at = ?
					 WHERE repository = ? AND image_name = ? AND tag = ?`,
					digest, mediaType, manifest.Size, configDigest, now, repository, imageName, tag,
				); err != nil {
					return fmt.Errorf("update Docker tag: %w", err)
				}
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM docker_image_blobs
		WHERE repository = ? AND image_name = ? AND manifest_digest = ?`, repository, imageName, digest); err != nil {
		return fmt.Errorf("replace Docker manifest blob links: %w", err)
	}
	seenBlobs := make(map[string]struct{}, len(manifest.BlobDigests))
	for _, candidate := range manifest.BlobDigests {
		blobDigest := strings.ToLower(SanitizeInputString(strings.TrimSpace(candidate), 128))
		if blobDigest == "" {
			continue
		}
		if _, duplicate := seenBlobs[blobDigest]; duplicate {
			continue
		}
		seenBlobs[blobDigest] = struct{}{}
		if _, err := tx.Exec(`DELETE FROM docker_image_blobs
			WHERE repository = ? AND image_name = ? AND manifest_digest = '' AND blob_digest = ?`,
			repository, imageName, blobDigest); err != nil {
			return fmt.Errorf("promote Docker upload blob link: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO docker_image_blobs
			(repository, image_name, manifest_digest, blob_digest) VALUES (?, ?, ?, ?)`,
			repository, imageName, digest, blobDigest); err != nil {
			return fmt.Errorf("record Docker manifest blob link: %w", err)
		}
	}

	return nil
}

func (s *DockerStore) DeleteDockerTag(repository, imageName, tag string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	tag = SanitizeInputString(strings.TrimSpace(tag), 128)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockDockerImageTeam(tx, repository, imageName); err != nil {
		return err
	}
	if err := ensureDockerTagMutableQuery(tx.QueryRow, repository, imageName, tag); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM docker_tags WHERE repository = ? AND image_name = ? AND tag = ?`, repository, imageName, tag)
	if err != nil {
		return fmt.Errorf("delete Docker tag: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return core.ErrDockerTagNotFound
	}
	return tx.Commit()
}

func (s *DockerStore) DeleteDockerManifest(repository, imageName, digest string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	digest = strings.ToLower(SanitizeInputString(strings.TrimSpace(digest), 128))
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin delete Docker manifest: %w", err)
	}
	defer tx.Rollback()
	if err := lockDockerImageRow(tx, repository, imageName); err != nil {
		return err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, dockerLockTarget(repository, imageName, digest), false); err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM docker_tags WHERE repository = ? AND image_name = ? AND digest = ?`, repository, imageName, digest); err != nil {
		return fmt.Errorf("delete Docker tags for manifest: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM docker_image_blobs WHERE repository = ? AND image_name = ? AND manifest_digest = ?`,
		repository, imageName, digest); err != nil {
		return fmt.Errorf("delete Docker manifest blob links: %w", err)
	}

	res, err := tx.Exec(`DELETE FROM docker_manifests WHERE repository = ? AND image_name = ? AND digest = ?`, repository, imageName, digest)
	if err != nil {
		return fmt.Errorf("delete Docker manifest: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return core.ErrDockerManifestNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete Docker manifest: %w", err)
	}
	return nil
}
