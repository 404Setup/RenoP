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

// CreateDockerImage reserves an empty image and assigns its initial L4 owner.
func (s *DockerStore) CreateDockerImage(repository, imageName, owner string, private bool, createdAt int64) (*core.DockerRepositoryImage, error) {
	return s.createDockerImage(repository, imageName, owner, "", private, createdAt, false)
}

// CreateDockerImageForTeam reserves an image with an optional global-team binding.
func (s *DockerStore) CreateDockerImageForTeam(repository, imageName, owner, superTeamPrefix string,
	private bool, createdAt int64,
) (*core.DockerRepositoryImage, error) {
	return s.createDockerImage(repository, imageName, owner, superTeamPrefix, private, createdAt, true)
}

func (s *DockerStore) createDockerImage(repository, imageName, owner, superTeamPrefix string,
	private bool, createdAt int64, enforceNamespace bool,
) (*core.DockerRepositoryImage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	owner = sanitizeDockerUsername(owner)
	var err error
	superTeamPrefix, err = normalizeOptionalSuperTeamPrefix(superTeamPrefix)
	if err != nil {
		return nil, err
	}
	if enforceNamespace {
		requiredPrefix, namespaced := core.DockerImageSuperTeamPrefix(imageName)
		if strings.Contains(imageName, "/") && !namespaced {
			return nil, core.ErrSuperTeamBindingMismatch
		}
		if namespaced && superTeamPrefix == "" {
			return nil, core.ErrSuperTeamBindingRequired
		}
		if namespaced && requiredPrefix != superTeamPrefix {
			return nil, core.ErrSuperTeamBindingMismatch
		}
	}
	if repository == "" || imageName == "" || owner == "" || owner == "guest" || createdAt <= 0 {
		return nil, core.ErrDockerInvalidName
	}
	ownerID, err := s.db.ensureUserProfile(owner)
	if err != nil {
		return nil, core.ErrDockerPermissionDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin Docker image creation: %w", err)
	}
	defer tx.Rollback()
	image, err := createDockerImageTx(
		tx, repository, imageName, owner, ownerID, superTeamPrefix, private, createdAt,
		core.SuperTeamRoleManage)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit Docker image creation: %w", err)
	}
	return image, nil
}

func createDockerImageTx(tx *Tx, repository, imageName, owner, ownerID, superTeamPrefix string,
	private bool, createdAt int64, requiredTeamRole int,
) (*core.DockerRepositoryImage, error) {
	if tx == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, dockerLockTarget(repository, imageName, ""), false); err != nil {
		return nil, err
	}
	if err := lockAccountLoginMethodsTx(tx, ownerID); err != nil {
		return nil, err
	}
	if err := requireSuperTeamRoleTx(tx, superTeamPrefix, ownerID, requiredTeamRole); err != nil {
		return nil, err
	}
	var existing int
	if err := tx.QueryRow(`SELECT 1 FROM docker_images WHERE repository = ? AND image_name = ?`,
		repository, imageName).Scan(&existing); err == nil {
		return nil, core.ErrDockerImageExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("inspect Docker image creation: %w", err)
	}
	privateValue := 0
	if private {
		privateValue = 1
	}
	if _, err := tx.Exec(`INSERT INTO docker_images
		(repository, image_name, description, readme, publisher, pull_count, super_team_prefix, private, push_enabled, created_at, updated_at)
		VALUES (?, ?, '', '', ?, 0, ?, ?, 1, ?, ?)`, repository, imageName, owner, superTeamPrefix,
		privateValue, createdAt, createdAt); err != nil {
		return nil, fmt.Errorf("create Docker image: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO docker_members
		(repository, image_name, username, user_id, permission_level, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
		repository, imageName, owner, ownerID, core.DockerPermissionOwner, createdAt); err != nil {
		return nil, fmt.Errorf("create Docker image owner: %w", err)
	}
	return &core.DockerRepositoryImage{
		Repository: repository, ImageName: imageName, Publisher: owner, Private: private, PushEnabled: true,
		SuperTeamPrefix: superTeamPrefix,
		PermissionLevel: core.DockerPermissionOwner, CreatedAt: createdAt, UpdatedAt: createdAt,
	}, nil
}

func (s *DockerStore) GetDockerImage(repository, imageName string) (*core.DockerRepositoryImage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	img := &core.DockerRepositoryImage{}
	var privateValue, pushEnabledValue int
	err := s.db.QueryRow(
		`SELECT repository, image_name, SUBSTR(description, 1, 4000), SUBSTR(readme, 1, 524288), publisher, pull_count, super_team_prefix,
		private, push_enabled, created_at, updated_at FROM docker_images WHERE repository = ? AND image_name = ?`,
		repository, imageName,
	).Scan(&img.Repository, &img.ImageName, &img.Description, &img.Readme, &img.Publisher, &img.PullCount,
		&img.SuperTeamPrefix, &privateValue, &pushEnabledValue, &img.CreatedAt, &img.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get Docker image: %w", err)
	}
	setDockerImageFlags(img, privateValue, pushEnabledValue)
	boundDockerImageDescription(img, false)
	if err := s.hydrateDockerImageMetadata([]*core.DockerRepositoryImage{img}); err != nil {
		return nil, err
	}
	return img, nil
}

func (s *DockerStore) hydrateDockerImageMetadata(images []*core.DockerRepositoryImage) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	if len(images) == 0 {
		return nil
	}
	repository := ""
	byName := make(map[string]*core.DockerRepositoryImage, len(images))
	names := make([]string, 0, len(images))
	for _, image := range images {
		if image == nil {
			continue
		}
		if repository == "" {
			repository = image.Repository
		} else if image.Repository != repository {
			return errors.New("docker image metadata batch spans repositories")
		}
		names = append(names, image.ImageName)
		byName[image.ImageName] = image
	}
	if len(names) == 0 {
		return nil
	}
	queryArguments := func(batch []string, prefix ...any) (string, []any) {
		arguments := make([]any, 0, len(prefix)+len(batch))
		arguments = append(arguments, prefix...)
		for _, name := range batch {
			arguments = append(arguments, name)
		}
		return strings.TrimSuffix(strings.Repeat("?,", len(batch)), ","), arguments
	}

	placeholders, arguments := queryArguments(names, repository, core.DockerPermissionOwner)
	ownerRows, err := s.db.Query(`SELECT m.image_name, COALESCE(p.username, m.username) FROM docker_members m
		LEFT JOIN user_profiles p ON p.user_id = m.user_id
		WHERE m.repository = ? AND m.permission_level = ? AND m.image_name IN (`+placeholders+`)`, arguments...)
	if err != nil {
		return fmt.Errorf("list Docker image owners: %w", err)
	}
	for ownerRows.Next() {
		var imageName, owner string
		if err := ownerRows.Scan(&imageName, &owner); err != nil {
			_ = ownerRows.Close()
			return fmt.Errorf("scan Docker image owner: %w", err)
		}
		if image := byName[imageName]; image != nil && owner != "" {
			image.Publisher = owner
		}
	}
	if err := ownerRows.Err(); err != nil {
		_ = ownerRows.Close()
		return fmt.Errorf("iterate Docker image owners: %w", err)
	}
	if err := ownerRows.Close(); err != nil {
		return fmt.Errorf("close Docker image owners: %w", err)
	}

	placeholders, arguments = queryArguments(names, repository)
	tagRows, err := s.db.Query(`SELECT image_name, tag, publisher, tag_count FROM (
		SELECT image_name, tag, publisher, COUNT(*) OVER (PARTITION BY image_name) AS tag_count,
			ROW_NUMBER() OVER (PARTITION BY image_name ORDER BY updated_at DESC, tag ASC) AS tag_rank
		FROM docker_tags WHERE repository = ? AND image_name IN (`+placeholders+`)) ranked
		WHERE tag_rank = 1`, arguments...)
	if err != nil {
		return fmt.Errorf("list Docker image tag metadata: %w", err)
	}
	for tagRows.Next() {
		var imageName, tag, publisher string
		var tagCount int
		if err := tagRows.Scan(&imageName, &tag, &publisher, &tagCount); err != nil {
			_ = tagRows.Close()
			return fmt.Errorf("scan Docker image tag metadata: %w", err)
		}
		if image := byName[imageName]; image != nil {
			image.TagCount = tagCount
			image.LatestTag = tag
			if image.Publisher == "" {
				image.Publisher = publisher
			}
		}
	}
	if err := tagRows.Err(); err != nil {
		_ = tagRows.Close()
		return fmt.Errorf("iterate Docker image tag metadata: %w", err)
	}
	if err := tagRows.Close(); err != nil {
		return fmt.Errorf("close Docker image tag metadata: %w", err)
	}

	missingPublishers := make([]string, 0, len(names))
	for _, name := range names {
		if byName[name].Publisher == "" {
			missingPublishers = append(missingPublishers, name)
		}
	}
	if len(missingPublishers) == 0 {
		return nil
	}
	placeholders, arguments = queryArguments(missingPublishers, repository)
	manifestRows, err := s.db.Query(`SELECT image_name, publisher FROM (
		SELECT image_name, publisher, ROW_NUMBER() OVER (
			PARTITION BY image_name ORDER BY created_at DESC, digest ASC) AS manifest_rank
		FROM docker_manifests WHERE repository = ? AND publisher != '' AND image_name IN (`+placeholders+`)) ranked
		WHERE manifest_rank = 1`, arguments...)
	if err != nil {
		return fmt.Errorf("list Docker image manifest publishers: %w", err)
	}
	for manifestRows.Next() {
		var imageName, publisher string
		if err := manifestRows.Scan(&imageName, &publisher); err != nil {
			_ = manifestRows.Close()
			return fmt.Errorf("scan Docker image manifest publisher: %w", err)
		}
		if image := byName[imageName]; image != nil {
			image.Publisher = publisher
		}
	}
	if err := manifestRows.Err(); err != nil {
		_ = manifestRows.Close()
		return fmt.Errorf("iterate Docker image manifest publishers: %w", err)
	}
	if err := manifestRows.Close(); err != nil {
		return fmt.Errorf("close Docker image manifest publishers: %w", err)
	}
	return nil
}

func (s *DockerStore) IncrementDockerPullCount(repository, imageName string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	_, err := s.db.Exec(`UPDATE docker_images SET pull_count = pull_count + 1 WHERE repository = ? AND image_name = ?`, repository, imageName)
	if err != nil {
		return fmt.Errorf("increment Docker pull count: %w", err)
	}
	return nil
}

func (s *DockerStore) BatchIncrementDockerPullCount(repository, imageName string, delta int64) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil || delta <= 0 {
		return nil
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	_, err := s.db.Exec(`UPDATE docker_images SET pull_count = pull_count + ? WHERE repository = ? AND image_name = ?`, delta, repository, imageName)
	if err != nil {
		return fmt.Errorf("batch increment Docker pull count: %w", err)
	}
	return nil
}

func (s *DockerStore) UpdateDockerImageDescription(repository, imageName, description string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	description = strings.TrimSpace(SanitizeInputString(description, 60))
	now := time.Now().UnixMilli()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockDockerImageTeam(tx, repository, imageName); err != nil {
		return err
	}
	res, err := tx.Exec(
		`UPDATE docker_images SET description = ?, updated_at = ? WHERE repository = ? AND image_name = ?`,
		description, now, repository, imageName,
	)
	if err != nil {
		return fmt.Errorf("update Docker image description: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return core.ErrDockerImageNotFound
	}
	return tx.Commit()
}

func (s *DockerStore) UpdateDockerImageReadme(repository, imageName, readme string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	readme = sanitizePackageReadme(readme)
	now := time.Now().UnixMilli()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockDockerImageTeam(tx, repository, imageName); err != nil {
		return err
	}
	res, err := tx.Exec(
		`UPDATE docker_images SET readme = ?, updated_at = ? WHERE repository = ? AND image_name = ?`,
		readme, now, repository, imageName,
	)
	if err != nil {
		return fmt.Errorf("update Docker image readme: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return core.ErrDockerImageNotFound
	}
	return tx.Commit()
}

func (s *DockerStore) ListDockerImages(repository, last string, limit int) ([]*core.DockerRepositoryImage, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	last = strings.ToLower(SanitizeInputString(strings.TrimSpace(last), 255))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	query := `SELECT repository, image_name, SUBSTR(description, 1, 4000), publisher, pull_count,
		super_team_prefix, private, push_enabled, created_at, updated_at FROM docker_images WHERE repository = ?`
	args := []any{repository}
	if last != "" {
		query += ` AND image_name > ?`
		args = append(args, last)
	}
	query += ` ORDER BY image_name LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list Docker images: %w", err)
	}
	defer rows.Close()

	images := make([]*core.DockerRepositoryImage, 0, limit)
	for rows.Next() {
		img := &core.DockerRepositoryImage{}
		var privateValue, pushEnabledValue int
		if err := rows.Scan(&img.Repository, &img.ImageName, &img.Description, &img.Publisher, &img.PullCount,
			&img.SuperTeamPrefix, &privateValue, &pushEnabledValue, &img.CreatedAt, &img.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan Docker image: %w", err)
		}
		setDockerImageFlags(img, privateValue, pushEnabledValue)
		boundDockerImageDescription(img, true)
		images = append(images, img)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Docker images: %w", err)
	}

	if err := s.hydrateDockerImageMetadata(images); err != nil {
		return nil, err
	}
	return images, nil
}

func (s *DockerStore) SearchDockerImages(repository, query string, limit, offset int) ([]*core.DockerRepositoryImage, int, error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return nil, 0, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	query = strings.ToLower(SanitizeInputString(strings.TrimSpace(query), 128))
	query = strings.NewReplacer("%", "", "_", "").Replace(query)
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 || offset > 1000000 {
		offset = 0
	}

	pattern := "%" + query + "%"
	where := `repository = ? AND (image_name LIKE ? OR LOWER(description) LIKE ?)`
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM docker_images WHERE `+where, repository, pattern, pattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count Docker search results: %w", err)
	}

	rows, err := s.db.Query(
		`SELECT repository, image_name, SUBSTR(description, 1, 4000), publisher, pull_count,
			super_team_prefix, private, push_enabled, created_at, updated_at FROM docker_images WHERE `+where+
			` ORDER BY CASE WHEN image_name = ? THEN 0 ELSE 1 END, image_name LIMIT ? OFFSET ?`,
		repository, pattern, pattern, query, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search Docker images: %w", err)
	}
	defer rows.Close()

	images := make([]*core.DockerRepositoryImage, 0, limit)
	for rows.Next() {
		img := &core.DockerRepositoryImage{}
		var privateValue, pushEnabledValue int
		if err := rows.Scan(&img.Repository, &img.ImageName, &img.Description, &img.Publisher, &img.PullCount,
			&img.SuperTeamPrefix, &privateValue, &pushEnabledValue, &img.CreatedAt, &img.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan Docker search result: %w", err)
		}
		setDockerImageFlags(img, privateValue, pushEnabledValue)
		boundDockerImageDescription(img, true)
		images = append(images, img)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate Docker search results: %w", err)
	}

	if err := s.hydrateDockerImageMetadata(images); err != nil {
		return nil, 0, err
	}
	return images, total, nil
}

func (s *DockerStore) GetDockerImageDetails(repository, imageName string, username ...string) (*core.DockerImageDetails, error) {
	viewer := ""
	if len(username) > 0 {
		viewer = username[0]
	}
	return s.GetDockerImageDetailsForViewer(repository, imageName, viewer, true)
}

// GetDockerImageDetailsForViewer filters version metadata before limiting the inspection page.
func (s *DockerStore) GetDockerImageDetailsForViewer(repository, imageName, username string, moderator bool) (*core.DockerImageDetails, error) {
	img, err := s.GetDockerImage(repository, imageName)
	if err != nil || img == nil {
		return nil, err
	}

	_, _, _, member, permissionLevel, err := s.GetDockerImageAccess(repository, imageName, username)
	if err != nil {
		return nil, err
	}
	tags, err := s.ListDockerTagsForViewer(repository, imageName, "", 100, username, moderator)
	if err != nil {
		return nil, err
	}

	if len(tags) == 0 {
		visibility := ""
		lockJoin := ""
		columns := `m.repository, m.image_name, m.digest, m.media_type, m.size, m.config_digest, m.publisher, m.created_at`
		if !member && !moderator {
			visibility = ` AND NOT EXISTS (SELECT 1 FROM ` + resourceLocksQuery("docker") + ` l
				WHERE l.format = 'docker' AND l.mode = 'read' AND l.repository = m.repository
				AND l.resource_name = m.image_name AND (l.version = '' OR l.version = m.digest))`
			if s.db.ClickHouse != nil {
				lockJoin = dockerVersionLockJoin("m", "m.digest")
				visibility = ` AND package_lock.resource_name IS NULL AND version_lock.resource_name IS NULL`
			}
		}
		mRows, mErr := s.db.Query(
			`SELECT `+columns+` FROM docker_manifests m`+lockJoin+` WHERE m.repository = ? AND m.image_name = ?`+visibility+` ORDER BY m.created_at DESC LIMIT 50`,
			repository, imageName,
		)
		if mErr != nil {
			return nil, mErr
		}
		defer mRows.Close()
		for mRows.Next() {
			m := &core.DockerTag{}
			if scanErr := mRows.Scan(&m.Repository, &m.ImageName, &m.Digest, &m.MediaType, &m.Size, &m.ConfigDigest, &m.Publisher, &m.CreatedAt); scanErr != nil {
				return nil, scanErr
			}
			m.Tag = m.Digest
			if len(m.Digest) > 19 {
				m.Tag = m.Digest[:19]
			}
			m.UpdatedAt = m.CreatedAt
			tags = append(tags, m)
		}
		if err := mRows.Err(); err != nil {
			return nil, err
		}
	}

	members, err := s.ListDockerMembers(repository, imageName)
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		if m.Level == core.DockerPermissionOwner {
			img.Publisher = m.Username
			break
		}
	}

	details := &core.DockerImageDetails{
		Image:           img,
		Tags:            tags,
		Members:         members,
		PermissionLevel: permissionLevel,
		Member:          member,
	}

	if len(tags) > 0 {
		var totalSize int64
		for _, t := range tags {
			if t.Size > totalSize {
				totalSize = t.Size
			}
		}
		details.TotalSize = totalSize

		latestManifest, err := s.GetDockerManifest(repository, imageName, tags[0].Digest)
		if err != nil {
			return nil, err
		}
		if latestManifest != nil {
			details.Manifest = latestManifest
		}
	}

	return details, nil
}

func (s *DockerStore) DeleteDockerImage(repository, imageName string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, imageName = sanitizeDockerKey(repository, imageName)
	now := time.Now().UnixMilli()
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin delete Docker image: %w", err)
	}
	defer tx.Rollback()
	if err := lockDockerImageRow(tx, repository, imageName); err != nil {
		return err
	}
	if err := ensureResourceMutableQuery(tx.QueryRow, dockerLockTarget(repository, imageName, ""), true); err != nil {
		return err
	}

	_ = cancelDockerInvitations(tx, `repository = ? AND image_name = ?`, []any{repository, imageName}, now)

	if _, err := tx.Exec(`DELETE FROM docker_members WHERE repository = ? AND image_name = ?`, repository, imageName); err != nil {
		return fmt.Errorf("delete Docker members for image: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM docker_image_blobs WHERE repository = ? AND image_name = ?`, repository, imageName); err != nil {
		return fmt.Errorf("delete Docker blob links for image: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM docker_tags WHERE repository = ? AND image_name = ?`, repository, imageName); err != nil {
		return fmt.Errorf("delete Docker tags for image: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM docker_manifests WHERE repository = ? AND image_name = ?`, repository, imageName); err != nil {
		return fmt.Errorf("delete Docker manifests for image: %w", err)
	}
	res, err := tx.Exec(`DELETE FROM docker_images WHERE repository = ? AND image_name = ?`, repository, imageName)
	if err != nil {
		return fmt.Errorf("delete Docker image: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return core.ErrDockerImageNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete Docker image: %w", err)
	}
	return nil
}

func (s *DockerStore) DeleteDockerRepository(repository string) error {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	if err := s.db.EnsureRepositoryResourcesMutable(repository); err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin delete Docker repo: %w", err)
	}
	defer tx.Rollback()

	_ = cancelDockerInvitations(tx, `repository = ?`, []any{repository}, now)

	for _, table := range []string{"docker_image_blobs", "docker_members", "docker_tags", "docker_manifests", "docker_images", "docker_blobs"} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE repository = ?`, repository); err != nil {
			return fmt.Errorf("clean Docker repository from %s: %w", table, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete Docker repo: %w", err)
	}
	return nil
}

func (s *DockerStore) GetDockerRepositoryStats(repository string) (totalImages int64, totalTags int64, totalSize int64, err error) {
	if s == nil || s.db == nil || s.db.SQLDB == nil {
		return 0, 0, 0, core.ErrDatabaseUnavailable
	}
	repository, _ = sanitizeDockerKey(repository, "")
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM docker_images WHERE repository = ?`, repository).Scan(&totalImages)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM docker_tags WHERE repository = ?`, repository).Scan(&totalTags)
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(size), 0) FROM docker_blobs WHERE repository = ?`, repository).Scan(&totalSize)
	return totalImages, totalTags, totalSize, nil
}
