/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package inputs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTargetInventoryAndPinnedDatasetsOwnTheirSlices(t *testing.T) {
	baseline := DefaultTargets()
	copyTargets := DefaultTargets()
	copyTargets[0].GOOS = "changed"
	require.Equal(t, baseline, DefaultTargets())
	require.Len(t, baseline, 29)
	sources := DisposableSources()
	sources[0].Repository = "changed"
	require.NotEqual(t, sources[0].Repository, DisposableSources()[0].Repository)
	filename := filepath.Join(t.TempDir(), "targets.psd1")
	require.NoError(t, os.WriteFile(filename, []byte("@{ Targets = @( @{ GOOS = 'linux'; GOARCH = 'amd64v3' } ) }"), 0600))
	targets, err := LoadTargets(filename)
	require.NoError(t, err)
	require.Equal(t, []Target{{GOOS: "linux", GOARCH: "amd64v3"}}, targets)
}
