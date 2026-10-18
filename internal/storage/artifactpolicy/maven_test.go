/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package artifactpolicy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"renop/pkg/testutil"
)

func TestMavenArtifactNames(t *testing.T) {
	for _, name := range []string{"artifact.jar", "artifact.pom", "maven-metadata.xml", "artifact.module",
		"artifact.jar.asc", "artifact.jar.asc.sha256", "artifact.jar.sha512", "ARTIFACT.JAR", "sources.tar.gz"} {
		require.NoError(t, ValidateMavenName(name), name)
	}
	for _, name := range []string{"artifact.exe", "artifact.exe.asc", "artifact.exe.sha256", "artifact.exe.asc.sha1",
		"artifact.jar.exe", "artifact.dll", "script.ps1", "script.sh", "artifact.jar.sha1.sha1", "artifact.jar.asc.asc", ".jar"} {
		require.ErrorIs(t, ValidateMavenName(name), ErrDisallowed, name)
	}
}

func TestMavenRejectsIncompleteContentFormats(t *testing.T) {
	for _, scenario := range []struct {
		name, contents string
	}{
		{"artifact.jar", "PK\x03\x04archive"},
		{"artifact.pom", "<project>"},
		{"maven-metadata.xml", "<metadata/><metadata/>"},
		{"artifact.module", "{\"formatVersion\":"},
		{"artifact.tar", "not a tar archive"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			staged := filepath.Join(t.TempDir(), "upload")
			require.NoError(t, os.WriteFile(staged, []byte(scenario.contents), 0600))
			require.ErrorIs(t, ValidateMavenUpload(scenario.name, staged), ErrDisallowed)
		})
	}
}

func TestMavenRejectsRenamedExecutables(t *testing.T) {
	for _, content := range [][]byte{
		[]byte("MZprogram"), {0x7f, 'E', 'L', 'F', 0}, {0xfe, 0xed, 0xfa, 0xcf}, {0xca, 0xfe, 0xba, 0xbe},
	} {
		staged := filepath.Join(t.TempDir(), "upload")
		require.NoError(t, os.WriteFile(staged, content, 0600))
		require.ErrorIs(t, ValidateMavenUpload("artifact.jar", staged), ErrDisallowed)
	}
	staged := filepath.Join(t.TempDir(), "upload")
	require.NoError(t, os.WriteFile(staged, testutil.ZIP(t, "artifact.txt", []byte("archive")), 0600))
	require.NoError(t, ValidateMavenUpload("artifact.jar", staged))
}
