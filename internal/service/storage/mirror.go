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
	"log"
	"path/filepath"
	"strings"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/storage/repositorycapacity"
	"renop/internal/utils"
)

func reserveMirrorCapacity(state *core.AppState, repo *config.Repository, path string, size int64) (func(bool), error) {
	capacity, err := reserveRepositoryCapacity(state, repositorycapacity.Object{Path: path, Size: size})
	if err != nil {
		return nil, err
	}
	return func(success bool) {
		if success {
			capacity.Commit()
		} else {
			capacity.Release()
		}
	}, nil
}

func authorizeMirrorWrite(state *core.AppState, repo *config.Repository, path string) error {
	if proto, ok := LookupProtocolByRepo(repo); ok && proto.AuthorizeMirrorWrite != nil {
		return proto.AuthorizeMirrorWrite(state, repo, path)
	}
	return nil
}

func recordMirroredArtifact(state *core.AppState, repo *config.Repository, localPath string, size, modTime int64) {
	if state == nil || state.Inner == nil || repo == nil {
		return
	}
	cfg := state.Inner.Config.Load()
	if cfg == nil {
		return
	}
	repositoryRoot := filepath.Join(cfg.StoragePath, repo.Name)
	relative, err := filepath.Rel(repositoryRoot, localPath)
	if err != nil || strings.HasPrefix(relative, "..") || !utils.IsSubPath(repositoryRoot, localPath) {
		return
	}
	path := filepath.ToSlash(relative)
	if proto, ok := LookupProtocolByRepo(repo); ok && proto.RecordMirroredArtifact != nil {
		err = proto.RecordMirroredArtifact(state, repo, path, size, modTime)
	}
	if err != nil {
		log.Printf("failed to record mirrored artifact %s/%s: %v", repo.Name, path, err)
	}
}
