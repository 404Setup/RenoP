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
	"testing"

	"renop/pkg/testutil"
)

func storageTestTempDir(t *testing.T) string {
	t.Helper()
	return testutil.TempDir(t)
}

func mavenTestArchive(t testing.TB, contents string) []byte {
	t.Helper()
	return testutil.ZIP(t, "artifact.txt", []byte(contents))
}
