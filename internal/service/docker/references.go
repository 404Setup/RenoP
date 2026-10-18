/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package docker

import (
	"bytes"
	"errors"

	"renop/internal/core"
)

const maxManifestReferenceDepth = 32
const maxManifestReferenceBytes = 64 << 20
const maxManifestReferences = 100000

var errManifestReferenceUnknown = errors.New("manifest references unavailable content")
var errManifestReferenceInvalid = errors.New("manifest reference metadata does not match stored content")

type manifestReferenceValidator struct {
	state      *core.AppState
	store      Store
	repository string
	imageName  string
	remaining  int64
	references int
	blobs      map[string]int64
	manifests  map[string]*ParsedManifest
}

func validateManifestReferences(state *core.AppState, store Store, repository, imageName string, manifest *ParsedManifest) error {
	if state == nil || state.GetDB() == nil || store == nil {
		return core.ErrDatabaseUnavailable
	}
	validator := manifestReferenceValidator{
		state: state, store: store, repository: repository, imageName: imageName,
		remaining: maxManifestReferenceBytes, references: maxManifestReferences,
		blobs: make(map[string]int64), manifests: make(map[string]*ParsedManifest),
	}
	return validator.validate(manifest, 0)
}

func (validator *manifestReferenceValidator) validate(manifest *ParsedManifest, depth int) error {
	if manifest == nil || depth > maxManifestReferenceDepth {
		return errManifestReferenceInvalid
	}
	if manifest.IsIndex {
		for _, descriptor := range manifest.Manifests {
			if err := validator.validateManifest(descriptor, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := validator.validateBlob(manifest.ConfigDigest, manifest.ConfigSize); err != nil {
		return err
	}
	for _, descriptor := range manifest.Layers {
		if err := validator.validateBlob(descriptor.Digest, descriptor.Size); err != nil {
			return err
		}
	}
	return nil
}

func (validator *manifestReferenceValidator) validateBlob(digest string, size int64) error {
	if previous, checked := validator.blobs[digest]; checked {
		if previous != size {
			return errManifestReferenceInvalid
		}
		return nil
	}
	if validator.references <= 0 {
		return errManifestReferenceInvalid
	}
	validator.references--
	storedSize, err := verifiedBlobReferenceSize(validator.state.GetDB(), validator.store, validator.repository, validator.imageName, digest)
	if err != nil {
		return err
	}
	if size < 0 || storedSize != size {
		return errManifestReferenceInvalid
	}
	validator.blobs[digest] = size
	return nil
}

func verifiedBlobReferenceSize(db core.StateDB, store Store, repository, imageName, digest string) (int64, error) {
	if db == nil || store == nil {
		return 0, core.ErrDatabaseUnavailable
	}
	recorded, recordedSize, err := db.HasDockerBlob(repository, digest)
	if err != nil {
		return 0, err
	}
	linked, err := db.DockerImageReferencesBlob(repository, imageName, digest)
	if err != nil {
		return 0, err
	}
	if !recorded || !linked {
		return 0, errManifestReferenceUnknown
	}
	stored, storedSize, err := store.BlobExists(repository, digest)
	if err != nil {
		return 0, err
	}
	if !stored {
		return 0, errManifestReferenceUnknown
	}
	if recordedSize < 0 || recordedSize != storedSize {
		return 0, errManifestReferenceInvalid
	}
	return storedSize, nil
}

func (validator *manifestReferenceValidator) validateManifest(descriptor Descriptor, depth int) error {
	if previous, checked := validator.manifests[descriptor.Digest]; checked {
		if previous == nil || previous.Size != descriptor.Size || previous.MediaType != descriptor.MediaType {
			return errManifestReferenceInvalid
		}
		return nil
	}
	if depth > maxManifestReferenceDepth || descriptor.Size < 0 || descriptor.Size > MaxManifestSize || descriptor.Size > validator.remaining {
		return errManifestReferenceInvalid
	}
	if validator.references <= 0 {
		return errManifestReferenceInvalid
	}
	validator.references--
	record, err := validator.state.GetDB().GetDockerManifest(validator.repository, validator.imageName, descriptor.Digest)
	if err != nil {
		return err
	}
	if record == nil {
		return errManifestReferenceUnknown
	}
	raw, stored, err := validator.store.OpenManifest(validator.repository, validator.imageName, descriptor.Digest)
	if err != nil {
		return err
	}
	if !stored {
		return errManifestReferenceUnknown
	}
	if int64(len(raw)) != descriptor.Size || record.Size != descriptor.Size || record.MediaType != descriptor.MediaType || !bytes.Equal(record.RawJSON, raw) {
		return errManifestReferenceInvalid
	}
	parsed, err := ParseManifest(raw, descriptor.MediaType)
	if err != nil || parsed.Digest != descriptor.Digest {
		return errManifestReferenceInvalid
	}
	validator.remaining -= parsed.Size
	validator.manifests[descriptor.Digest] = nil
	if err := validator.validate(parsed, depth); err != nil {
		return err
	}
	validator.manifests[descriptor.Digest] = parsed
	return nil
}
