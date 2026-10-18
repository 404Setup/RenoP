/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package apt

import (
	"errors"
	"io"

	"renop/internal/storage/artifactpolicy"
)

func boundedXZ(reader io.ReaderAt, size int64) (io.Reader, error) {
	if size > maxControlBytes {
		return nil, ErrInvalidPackage
	}
	return boundedXZWithLimit(reader, size, maxControlBytes)
}

func boundedXZWithLimit(reader io.ReaderAt, size, byteLimit int64) (io.Reader, error) {
	decoder, err := artifactpolicy.OpenXZ(reader, size, byteLimit)
	if errors.Is(err, artifactpolicy.ErrDisallowed) {
		return nil, ErrInvalidPackage
	}
	return decoder, err
}
