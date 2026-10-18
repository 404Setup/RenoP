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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/storage/index"
	"renop/pkg/hex"
)

func TestHandleHeadReturnsHashHeaders(t *testing.T) {
	tempDir := t.TempDir()
	repoName := "test-repo"
	repoDir := filepath.Join(tempDir, repoName)
	require.NoError(t, os.MkdirAll(repoDir, 0755))

	content := []byte("Hello RenoP Head Hash Test")
	artifactPath := filepath.Join(repoDir, "artifact.txt")
	require.NoError(t, os.WriteFile(artifactPath, content, 0644))

	h := sha256.Sum256(content)
	expectedSHA256 := hex.EncodeToString(h[:])

	state := core.NewAppState()
	state.Inner.Config.Store(config.DefaultConfig())
	state.Inner.FileIndex = index.NewFileIndex()
	state.Inner.FileIndex.InsertDir(filepath.ToSlash(repoDir))
	state.Inner.FileIndex.InsertFile(filepath.ToSlash(artifactPath), index.FileInfo{
		Size:    int64(len(content)),
		ModTime: time.Now().UnixNano(),
	})

	repo := &config.Repository{
		Name:   repoName,
		Format: config.RepositoryFormatFiles,
	}

	app := fiber.New()
	app.Head("/:repo_name/*", func(c fiber.Ctx) error {
		return HandleHead(c, state, repo, tempDir)
	})

	req := httptest.NewRequest(http.MethodHead, "/"+repoName+"/artifact.txt", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, expectedSHA256, resp.Header.Get("X-Checksum-SHA256"))
	assert.NotEmpty(t, resp.Header.Get("X-Checksum-SHA1"))
	assert.NotEmpty(t, resp.Header.Get("X-Checksum-MD5"))
}
