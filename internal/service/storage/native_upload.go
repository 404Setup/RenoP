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
	"errors"
	"os"
	"path/filepath"

	"renop/internal/config"
)

var ErrNativePackageInvalid = errors.New("native package metadata is invalid")

// prepareNativePackage validates archive metadata before replacing any installed
// bytes. Uploaded indexes and signatures are opaque and are never rewritten.
func prepareNativePackage(repo *config.Repository, relativePath, staged string) ([]byte, error) {
	relativePath = filepath.ToSlash(relativePath)
	proto, exists := LookupProtocolByRepo(repo)
	if !exists || proto.NativeParser == nil || !proto.NativeParser.Accepts(relativePath) {
		return nil, nil
	}
	file, err := os.Open(staged)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	data, err := proto.NativeParser.Parse(file, info.Size(), relativePath)
	if err != nil || len(data) > 1<<20 {
		return nil, ErrNativePackageInvalid
	}
	return data, nil
}
