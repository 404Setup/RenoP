/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package storage

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"renop/pkg/hex"
	"strings"

	"renop/pkg/id"

	"renop/internal/core"
	"renop/internal/service/docker"
	"renop/internal/service/status"
	"renop/internal/storage/index"
	"renop/internal/storage/repositorycapacity"
	"renop/internal/utils"
)

type dockerStore struct {
	storagePath string
}

func NewDockerStore(storagePath string) docker.Store {
	return &dockerStore{storagePath: storagePath}
}

type dockerStagedBlob struct {
	tempPath string
	file     *os.File
	closed   bool
}

var _ docker.Store = (*dockerStore)(nil)
var _ docker.StagedBlob = (*dockerStagedBlob)(nil)

func cleanDigestHash(digest string) (string, error) {
	hash := strings.TrimPrefix(strings.TrimSpace(digest), "sha256:")
	if len(hash) != sha256.Size*2 {
		return "", fs.ErrInvalid
	}
	for _, character := range hash {
		if character >= '0' && character <= '9' || character >= 'a' && character <= 'f' || character >= 'A' && character <= 'F' {
			continue
		}
		return "", fs.ErrInvalid
	}
	return strings.ToLower(hash), nil
}

func (s *dockerStore) blobPath(repository, digest string) (string, error) {
	if !utils.IsValidRepositoryName(repository) {
		return "", fs.ErrInvalid
	}
	hash, err := cleanDigestHash(digest)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.storagePath, repository, "blobs", "sha256", hash), nil
}

func (s *dockerStore) stagingPath(repository, uploadUUID string) (string, error) {
	if !utils.IsValidRepositoryName(repository) || len(uploadUUID) > 128 || !utils.IsValidRepositoryName(uploadUUID) {
		return "", core.ErrDockerBlobUploadNotFound
	}
	return filepath.Join(s.storagePath, repository, ".renop.tmp.docker", uploadUUID), nil
}

func (s *dockerStore) manifestPath(repository, imageName, digest string) (string, error) {
	imagePath, valid := utils.SanitizePath(imageName)
	if !utils.IsValidRepositoryName(repository) || !valid || imagePath != imageName {
		return "", fs.ErrInvalid
	}
	hash, err := cleanDigestHash(digest)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.storagePath, repository, "manifests", filepath.FromSlash(imagePath), hash), nil
}

func (s *dockerStore) OpenBlob(repository, digest string) (io.ReadCloser, int64, bool, error) {
	path, err := s.blobPath(repository, digest)
	if err != nil {
		return nil, 0, false, err
	}
	return backendFor(path).Open(path)
}

func (s *dockerStore) BlobExists(repository, digest string) (bool, int64, error) {
	path, err := s.blobPath(repository, digest)
	if err != nil {
		return false, 0, err
	}
	size, found, err := backendFor(path).Stat(path)
	return found, size, err
}

func (s *dockerStore) BlobFilePath(repository, digest string) (string, bool) {
	path, err := s.blobPath(repository, digest)
	if err != nil {
		return "", false
	}
	if IsS3Enabled(path) {
		return "", false
	}
	if _, err := os.Stat(path); err == nil {
		return path, true
	}
	return "", false
}

func (s *dockerStore) StageBlob(repository, uploadUUID string) (docker.StagedBlob, error) {
	tempPath, err := s.stagingPath(repository, uploadUUID)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(tempPath), 0755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(tempPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	return &dockerStagedBlob{tempPath: tempPath, file: file}, nil
}

func (s *dockerStore) GetStagedBlob(repository, uploadUUID string) (docker.StagedBlob, error) {
	tempPath, err := s.stagingPath(repository, uploadUUID)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(tempPath, os.O_RDWR, 0600)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, core.ErrDockerBlobUploadNotFound
		}
		return nil, err
	}
	return &dockerStagedBlob{tempPath: tempPath, file: file}, nil
}

func (b *dockerStagedBlob) Write(data []byte) (int, error) {
	if b == nil || b.file == nil || b.closed {
		return 0, fs.ErrClosed
	}
	return b.file.Write(data)
}

func (b *dockerStagedBlob) WriteAt(p []byte, off int64) (n int, err error) {
	if b == nil || b.file == nil || b.closed {
		return 0, fs.ErrClosed
	}
	return b.file.WriteAt(p, off)
}

func (b *dockerStagedBlob) Size() (int64, error) {
	if b == nil || b.file == nil {
		return 0, fs.ErrClosed
	}
	info, err := b.file.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (b *dockerStagedBlob) Close() error {
	if b == nil || b.file == nil || b.closed {
		return nil
	}
	b.closed = true
	return b.file.Close()
}

func (b *dockerStagedBlob) Discard() error {
	if b == nil {
		return nil
	}
	closeErr := b.Close()
	var removeErr error
	if b.tempPath != "" {
		removeErr = os.Remove(b.tempPath)
		if errors.Is(removeErr, fs.ErrNotExist) {
			removeErr = nil
		}
	}
	return errors.Join(closeErr, removeErr)
}

func (b *dockerStagedBlob) Digest() (string, error) {
	if b == nil || b.tempPath == "" {
		return "", fs.ErrClosed
	}
	if !b.closed && b.file != nil {
		if err := b.file.Sync(); err != nil {
			return "", err
		}
	}
	f, err := os.Open(b.tempPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(hasher.Sum(nil)), nil
}

func (s *dockerStore) CommitBlob(state *core.AppState, repository, uploadUUID, digest string) (int64, error) {
	if state.IsDemo() {
		return 0, core.ErrDemoReadOnly
	}
	if state != nil && state.GetDB() != nil {
		if err := state.GetDB().EnsureDockerBlobMutable(repository, digest); err != nil {
			return 0, err
		}
	}
	tempPath, err := s.stagingPath(repository, uploadUUID)
	if err != nil {
		return 0, err
	}
	targetPath, err := s.blobPath(repository, digest)
	if err != nil {
		return 0, err
	}

	info, err := os.Stat(tempPath)
	if err != nil {
		return 0, fmt.Errorf("stat staged blob: %w", err)
	}
	size := info.Size()

	f, err := os.Open(tempPath)
	if err != nil {
		return 0, err
	}
	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		_ = f.Close()
		return 0, err
	}
	_ = f.Close()

	actualDigest := "sha256:" + hex.EncodeToString(hasher.Sum(nil))
	if actualDigest != digest {
		return 0, fmt.Errorf("digest mismatch: expected %s, got %s", digest, actualDigest)
	}

	capacity, err := reserveRepositoryCapacity(state, repositorycapacity.Object{Path: targetPath, Size: size})
	if err != nil {
		return 0, err
	}
	defer capacity.Release()

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return 0, err
	}

	if err := backendFor(targetPath).Commit(tempPath, targetPath); err != nil {
		return 0, err
	}

	if state != nil && state.Inner != nil && state.Inner.FileIndex != nil {
		state.Inner.FileIndex.EnsureParentDirs(targetPath)
		state.Inner.FileIndex.InsertFile(targetPath, index.FileInfo{Size: size, ModTime: info.ModTime().UnixNano()})
		state.InvalidateFileCache(targetPath)
	}
	status.MarkStorageUpdated()
	capacity.Commit()
	return size, nil
}

func (s *dockerStore) DeleteBlob(state *core.AppState, repository, digest string) error {
	path, err := s.blobPath(repository, digest)
	if err != nil {
		return err
	}
	defer invalidateRepositoryCapacity(state, path)
	if err := backendFor(path).Delete(path); err != nil {
		return err
	}

	if state != nil && state.Inner != nil && state.Inner.FileIndex != nil {
		state.Inner.FileIndex.RemoveFile(path)
		state.InvalidateFileCache(path)
	}
	status.MarkStorageUpdated()
	return nil
}

func (s *dockerStore) OpenManifest(repository, imageName, digest string) ([]byte, bool, error) {
	path, err := s.manifestPath(repository, imageName, digest)
	if err != nil {
		return nil, false, err
	}
	reader, size, found, err := backendFor(path).Open(path)
	if err != nil || !found {
		return nil, false, err
	}
	defer reader.Close()
	data, err := readDockerManifest(reader, size)
	if err != nil {
		return nil, false, err
	}
	if docker.CalculateDigest(data) != strings.TrimSpace(digest) {
		return nil, false, docker.ErrManifestDigestMismatch
	}
	return data, true, nil
}

func readDockerManifest(reader io.Reader, size int64) ([]byte, error) {
	if size > docker.MaxManifestSize {
		return nil, docker.ErrManifestTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(reader, docker.MaxManifestSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > docker.MaxManifestSize {
		return nil, docker.ErrManifestTooLarge
	}
	return data, nil
}

func (s *dockerStore) PutManifest(state *core.AppState, repository, imageName, digest string, data []byte) error {
	if state.IsDemo() {
		return core.ErrDemoReadOnly
	}
	if len(data) > docker.MaxManifestSize {
		return docker.ErrManifestTooLarge
	}
	if docker.CalculateDigest(data) != strings.TrimSpace(digest) {
		return docker.ErrManifestDigestMismatch
	}
	path, err := s.manifestPath(repository, imageName, digest)
	if err != nil {
		return err
	}
	capacity, err := reserveRepositoryCapacity(state, repositorycapacity.Object{Path: path, Size: int64(len(data))})
	if err != nil {
		return err
	}
	defer capacity.Release()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	tempPath := path + ".tmp." + id.New()
	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		return err
	}

	if err := backendFor(path).Commit(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return err
	}

	if state != nil && state.Inner != nil && state.Inner.FileIndex != nil {
		state.Inner.FileIndex.EnsureParentDirs(path)
		state.Inner.FileIndex.InsertFile(path, index.FileInfo{Size: int64(len(data)), ModTime: osTimeNowNano()})
		state.InvalidateFileCache(path)
	}
	status.MarkStorageUpdated()
	capacity.Commit()
	return nil
}

func (s *dockerStore) DeleteManifest(state *core.AppState, repository, imageName, digest string) error {
	path, err := s.manifestPath(repository, imageName, digest)
	if err != nil {
		return err
	}
	defer invalidateRepositoryCapacity(state, path)
	if err := backendFor(path).Delete(path); err != nil {
		return err
	}

	if state != nil && state.Inner != nil && state.Inner.FileIndex != nil {
		state.Inner.FileIndex.RemoveFile(path)
		state.InvalidateFileCache(path)
	}
	status.MarkStorageUpdated()
	return nil
}

func osTimeNowNano() int64 {
	return 0 // handled by FileIndex ModTime if available
}
