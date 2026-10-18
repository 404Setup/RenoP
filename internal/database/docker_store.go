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
	"errors"
	"strings"

	"renop/internal/core"
)

// DockerStore encapsulates database operations for Docker images, tags, manifests, blobs, and team members.
type DockerStore struct {
	db *DB
}

// Docker returns the Docker repository storage subsystem.
func (db *DB) Docker() *DockerStore {
	return &DockerStore{db: db}
}

var dockerTeamRemovalSpec = &teamRemovalSpec{
	format:              "Docker",
	table:               "docker_members",
	resourceColumn:      "image_name",
	manageLevel:         core.DockerPermissionTeam,
	ownerLevel:          core.DockerPermissionOwner,
	invalidBatch:        errors.New("docker member removal batch is invalid"),
	invalidName:         errors.New("docker member name is invalid"),
	resourceNotFound:    core.ErrDockerImageNotFound,
	permissionDenied:    core.ErrDockerPermissionDenied,
	ownerCannotLeave:    core.ErrDockerOwnerCannotLeave,
	lastOwner:           core.ErrDockerLastFullMember,
	lock:                lockDockerImageTeam,
	effectivePermission: dockerEffectivePermissionTx,
}

func sanitizeDockerKey(repository, imageName string) (string, string) {
	repository = strings.ToLower(SanitizeInputString(strings.TrimSpace(repository), 64))
	imageName = strings.ToLower(SanitizeInputString(strings.TrimSpace(imageName), 255))
	return repository, imageName
}

func sanitizeDockerUsername(username string) string {
	return strings.ToLower(SanitizeInputString(strings.TrimSpace(username), 255))
}

func setDockerImageFlags(image *core.DockerRepositoryImage, privateValue, pushEnabledValue int) {
	image.Private = privateValue != 0
	image.PushEnabled = pushEnabledValue != 0
	image.Mirrored = !image.PushEnabled
}

func boundDockerImageDescription(image *core.DockerRepositoryImage, catalog bool) {
	if image == nil {
		return
	}
	image.Description = strings.TrimSpace(SanitizeInputString(image.Description, 4000))
	if catalog {
		image.Readme = ""
		return
	}
	image.Readme = sanitizePackageReadme(image.Readme)
}

// DB delegation methods for backward compatibility

func (db *DB) CreateDockerImage(repository, imageName, owner string, private bool, createdAt int64) (*core.DockerRepositoryImage, error) {
	return db.Docker().CreateDockerImage(repository, imageName, owner, private, createdAt)
}

func (db *DB) CreateDockerImageForTeam(repository, imageName, owner, superTeamPrefix string, private bool, createdAt int64) (*core.DockerRepositoryImage, error) {
	return db.Docker().CreateDockerImageForTeam(repository, imageName, owner, superTeamPrefix, private, createdAt)
}

func (db *DB) GetDockerImageAccess(repository, imageName, username string) (bool, bool, bool, bool, int, error) {
	return db.Docker().GetDockerImageAccess(repository, imageName, username)
}

func (db *DB) DockerImageMemberLevels(repository, username string, imageNames []string) (map[string]int, error) {
	return db.Docker().DockerImageMemberLevels(repository, username, imageNames)
}

func (db *DB) GetDockerImage(repository, imageName string) (*core.DockerRepositoryImage, error) {
	return db.Docker().GetDockerImage(repository, imageName)
}

func (db *DB) IncrementDockerPullCount(repository, imageName string) error {
	return db.Docker().IncrementDockerPullCount(repository, imageName)
}

func (db *DB) BatchIncrementDockerPullCount(repository, imageName string, delta int64) error {
	return db.Docker().BatchIncrementDockerPullCount(repository, imageName, delta)
}

func (db *DB) UpdateDockerImageDescription(repository, imageName, description string) error {
	return db.Docker().UpdateDockerImageDescription(repository, imageName, description)
}

func (db *DB) UpdateDockerImageReadme(repository, imageName, readme string) error {
	return db.Docker().UpdateDockerImageReadme(repository, imageName, readme)
}

func (db *DB) ListDockerImages(repository, last string, limit int) ([]*core.DockerRepositoryImage, error) {
	return db.Docker().ListDockerImages(repository, last, limit)
}

func (db *DB) SearchDockerImages(repository, query string, limit, offset int) ([]*core.DockerRepositoryImage, int, error) {
	return db.Docker().SearchDockerImages(repository, query, limit, offset)
}

func (db *DB) GetDockerImageDetails(repository, imageName string, username ...string) (*core.DockerImageDetails, error) {
	return db.Docker().GetDockerImageDetails(repository, imageName, username...)
}

func (db *DB) GetDockerImageDetailsForViewer(repository, imageName, username string, moderator bool) (*core.DockerImageDetails, error) {
	return db.Docker().GetDockerImageDetailsForViewer(repository, imageName, username, moderator)
}

func (db *DB) GetDockerTag(repository, imageName, tag string) (*core.DockerTag, error) {
	return db.Docker().GetDockerTag(repository, imageName, tag)
}

func (db *DB) ListDockerTags(repository, imageName, last string, limit int) ([]*core.DockerTag, error) {
	return db.Docker().ListDockerTags(repository, imageName, last, limit)
}

func (db *DB) ListDockerTagsForViewer(repository, imageName, last string, limit int, username string, moderator bool) ([]*core.DockerTag, error) {
	return db.Docker().ListDockerTagsForViewer(repository, imageName, last, limit, username, moderator)
}

func (db *DB) GetDockerManifest(repository, imageName, digest string) (*core.DockerManifest, error) {
	return db.Docker().GetDockerManifest(repository, imageName, digest)
}

func (db *DB) PutDockerManifest(manifest *core.DockerManifest, tag string, username string) error {
	return db.Docker().PutDockerManifest(manifest, tag, username)
}

func (db *DB) CacheDockerManifest(manifest *core.DockerManifest, tag string) error {
	return db.Docker().CacheDockerManifest(manifest, tag)
}

func (db *DB) DeleteDockerTag(repository, imageName, tag string) error {
	return db.Docker().DeleteDockerTag(repository, imageName, tag)
}

func (db *DB) DeleteDockerManifest(repository, imageName, digest string) error {
	return db.Docker().DeleteDockerManifest(repository, imageName, digest)
}

func (db *DB) DeleteDockerImage(repository, imageName string) error {
	return db.Docker().DeleteDockerImage(repository, imageName)
}

func (db *DB) DeleteDockerRepository(repository string) error {
	return db.Docker().DeleteDockerRepository(repository)
}

func (db *DB) RecordDockerBlob(repository, digest string, size int64) error {
	return db.Docker().RecordDockerBlob(repository, digest, size)
}

func (db *DB) RecordDockerImageBlob(repository, imageName, digest string) error {
	return db.Docker().RecordDockerImageBlob(repository, imageName, digest)
}

func (db *DB) HasDockerBlob(repository, digest string) (bool, int64, error) {
	return db.Docker().HasDockerBlob(repository, digest)
}

func (db *DB) DockerImageReferencesBlob(repository, imageName, digest string) (bool, error) {
	return db.Docker().DockerImageReferencesBlob(repository, imageName, digest)
}

func (db *DB) DeleteDockerBlob(repository, digest string) error {
	return db.Docker().DeleteDockerBlob(repository, digest)
}

func (db *DB) GetDockerRepositoryStats(repository string) (int64, int64, int64, error) {
	return db.Docker().GetDockerRepositoryStats(repository)
}

func (db *DB) HasDockerMembership(repository, username string) (bool, error) {
	return db.Docker().HasDockerMembership(repository, username)
}

func (db *DB) GetDockerMemberLevel(repository, imageName, username string) (int, error) {
	return db.Docker().GetDockerMemberLevel(repository, imageName, username)
}

func (db *DB) ListDockerMembers(repository, imageName string) ([]*core.DockerMember, error) {
	return db.Docker().ListDockerMembers(repository, imageName)
}

func (db *DB) CreateDockerInvitations(invitations []*core.DockerInvitation, messages []*core.UserMessage) error {
	return db.Docker().CreateDockerInvitations(invitations, messages)
}

func (db *DB) ForceAddDockerMembers(repository, imageName, actor string, usernames []string, level int) error {
	return db.Docker().ForceAddDockerMembers(repository, imageName, actor, usernames, level)
}

func (db *DB) RespondDockerInvitation(id, recipient, repository string, accept bool, actedAt int64) error {
	return db.Docker().RespondDockerInvitation(id, recipient, repository, accept, actedAt)
}

func (db *DB) SetDockerMemberLevel(repository, imageName, actor, username string, level int) error {
	return db.Docker().SetDockerMemberLevel(repository, imageName, actor, username, level)
}

func (db *DB) RemoveDockerMember(repository, imageName, actor, username string) error {
	return db.Docker().RemoveDockerMember(repository, imageName, actor, username)
}

func (db *DB) RemoveDockerMembers(repository, imageName, actor string, usernames []string) error {
	return db.Docker().RemoveDockerMembers(repository, imageName, actor, usernames)
}
