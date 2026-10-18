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
	"crypto/sha256"
	"errors"
	"mime"
	"renop/pkg/hex"
	"strings"

	"github.com/goccy/go-json"
)

// MaxManifestSize bounds local, mirrored, and persisted OCI manifest JSON.
const MaxManifestSize = 4 << 20

// ErrManifestTooLarge indicates that manifest JSON exceeds MaxManifestSize.
var ErrManifestTooLarge = errors.New("manifest exceeds the size limit")

// ErrManifestDigestMismatch indicates that manifest JSON does not match its declared digest.
var ErrManifestDigestMismatch = errors.New("manifest digest does not match its content")

// ParsedManifest holds extracted metadata and raw payload of an OCI or Docker v2 manifest.
type ParsedManifest struct {
	Digest       string       `json:"digest"`
	MediaType    string       `json:"media_type"`
	ConfigDigest string       `json:"config_digest"`
	ConfigSize   int64        `json:"config_size"`
	Size         int64        `json:"size"`
	Layers       []Descriptor `json:"layers,omitempty"`
	Manifests    []Descriptor `json:"manifests,omitempty"`
	IsIndex      bool         `json:"is_index"`
	RawJSON      []byte       `json:"-"`
}

// CalculateDigest computes the canonical sha256:hex digest of a byte slice.
func CalculateDigest(data []byte) string {
	h := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(h[:])
}

// ParseManifest parses and validates raw manifest JSON.
func ParseManifest(data []byte, headerContentType string) (*ParsedManifest, error) {
	if len(data) == 0 {
		return nil, errors.New("empty manifest body")
	}
	if len(data) > MaxManifestSize {
		return nil, ErrManifestTooLarge
	}

	digest := CalculateDigest(data)
	size := int64(len(data))

	var rawMap map[string]json.RawMessage
	if err := json.UnmarshalOf(data, &rawMap); err != nil {
		return nil, errors.New("invalid manifest JSON")
	}
	var schemaVersion int
	if json.UnmarshalOf(rawMap["schemaVersion"], &schemaVersion) != nil || schemaVersion != 2 {
		return nil, errors.New("invalid manifest schema version")
	}

	var mediaType string
	if raw, exists := rawMap["mediaType"]; exists {
		if json.UnmarshalOf(raw, &mediaType) != nil || mediaType == "" {
			return nil, errors.New("invalid manifest media type")
		}
	}
	var headerType string
	if strings.TrimSpace(headerContentType) != "" {
		var err error
		headerType, _, err = mime.ParseMediaType(headerContentType)
		if err != nil {
			return nil, errors.New("invalid manifest content type")
		}
		if headerType == "application/json" {
			headerType = ""
		}
	}
	if mediaType == "" {
		mediaType = headerType
	}
	_, hasManifests := rawMap["manifests"]
	if mediaType == "" {
		if hasManifests {
			mediaType = MediaTypeDockerManifestList
		} else {
			mediaType = MediaTypeDockerManifest2
		}
	}
	if headerType != "" && headerType != mediaType {
		return nil, errors.New("manifest content type does not match its media type")
	}
	var artifactType string
	if raw, exists := rawMap["artifactType"]; exists {
		if json.UnmarshalOf(raw, &artifactType) != nil || artifactType == "" {
			return nil, errors.New("invalid manifest artifact type")
		}
		if !validDescriptorMediaType(artifactType) {
			return nil, errors.New("invalid manifest artifact type")
		}
	}
	if subject, exists := rawMap["subject"]; exists {
		if err := validateManifestDescriptor(subject); err != nil {
			return nil, errors.New("invalid manifest subject descriptor")
		}
	}

	if mediaType == MediaTypeDockerManifestList || mediaType == MediaTypeOCIIndex1 {
		if err := validateManifestDescriptors(rawMap["manifests"]); err != nil {
			return nil, errors.New("invalid manifest index descriptors")
		}
		var index ManifestIndex
		if err := json.UnmarshalOf(data, &index); err != nil {
			return nil, err
		}
		return &ParsedManifest{
			Digest:    digest,
			MediaType: mediaType,
			Size:      size,
			Manifests: index.Manifests,
			IsIndex:   true,
			RawJSON:   data,
		}, nil
	}
	if mediaType != MediaTypeDockerManifest2 && mediaType != MediaTypeOCIManifest1 || hasManifests {
		return nil, errors.New("unsupported or inconsistent manifest media type")
	}
	if err := validateManifestDescriptor(rawMap["config"]); err != nil {
		return nil, errors.New("invalid manifest config descriptor")
	}
	if err := validateManifestDescriptors(rawMap["layers"]); err != nil {
		return nil, errors.New("invalid manifest layer descriptors")
	}

	var single ManifestSchema2
	if err := json.UnmarshalOf(data, &single); err != nil {
		return nil, err
	}
	if single.Config.MediaType == "application/vnd.oci.empty.v1+json" {
		if artifactType == "" {
			return nil, errors.New("empty-config artifacts require an artifact type")
		}
	}

	configDigest := single.Config.Digest

	return &ParsedManifest{
		Digest:       digest,
		MediaType:    mediaType,
		ConfigDigest: configDigest,
		ConfigSize:   single.Config.Size,
		Size:         size,
		Layers:       single.Layers,
		IsIndex:      false,
		RawJSON:      data,
	}, nil
}

func validateManifestDescriptors(raw json.RawMessage) error {
	var descriptors []json.RawMessage
	if json.UnmarshalOf(raw, &descriptors) != nil || descriptors == nil {
		return errors.New("manifest descriptors must be an array")
	}
	for _, descriptor := range descriptors {
		if err := validateManifestDescriptor(descriptor); err != nil {
			return err
		}
	}
	return nil
}

func validateManifestDescriptor(raw json.RawMessage) error {
	var descriptor struct {
		MediaType string `json:"mediaType"`
		Digest    string `json:"digest"`
		Size      *int64 `json:"size"`
	}
	if json.UnmarshalOf(raw, &descriptor) != nil || descriptor.Size == nil || *descriptor.Size < 0 {
		return errors.New("manifest descriptor requires a nonnegative size")
	}
	if !validDescriptorMediaType(descriptor.MediaType) {
		return errors.New("manifest descriptor requires a media type")
	}
	if len(descriptor.Digest) != 71 || !strings.HasPrefix(descriptor.Digest, "sha256:") || strings.ToLower(descriptor.Digest) != descriptor.Digest {
		return errors.New("manifest descriptor requires a supported digest")
	}
	if _, err := hex.DecodeString(descriptor.Digest[len("sha256:"):]); err != nil {
		return errors.New("invalid manifest descriptor digest")
	}
	return nil
}

func validDescriptorMediaType(value string) bool {
	mediaType, parameters, err := mime.ParseMediaType(value)
	return err == nil && len(parameters) == 0 && strings.Contains(mediaType, "/") && strings.TrimSpace(value) == value
}
