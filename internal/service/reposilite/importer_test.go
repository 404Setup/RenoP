/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package reposilite

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zip"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"

	"renop/internal/config"
	"renop/internal/configstore"
	"renop/internal/core"
	"renop/internal/database"
	"renop/internal/storage/index"
	"renop/pkg/testutil"
)

func TestParseCDN(t *testing.T) {
	cdnData := `
# Reposilite configuration
hostname: 127.0.0.1
port: 8080
sslEnabled: true
sslPort: 8443
keyPath: /etc/ssl/cert.pem /etc/ssl/key.pem
basePath: /repo
debugEnabled: true

repositories {
  releases
  snapshots
  .private
}
`
	parsed, err := ParseCDN(strings.NewReader(cdnData))
	require.NoError(t, err)
	require.NotNil(t, parsed)

	assert.Equal(t, "127.0.0.1", parsed.Properties["hostname"])
	assert.Equal(t, "8080", parsed.Properties["port"])
	assert.Equal(t, "true", parsed.Properties["sslenabled"])
	assert.Equal(t, "8443", parsed.Properties["sslport"])
	assert.Equal(t, "/repo", parsed.Properties["basepath"])
	assert.Equal(t, "true", parsed.Properties["debugenabled"])

	require.Len(t, parsed.Repositories, 3)
	assert.Equal(t, "releases", parsed.Repositories[0].ID)
	assert.Equal(t, "PUBLIC", parsed.Repositories[0].Visibility)
	assert.Equal(t, "snapshots", parsed.Repositories[1].ID)
	assert.Equal(t, "PUBLIC", parsed.Repositories[1].Visibility)
	assert.Equal(t, "private", parsed.Repositories[2].ID)
	assert.Equal(t, "PRIVATE", parsed.Repositories[2].Visibility)

	cfg := &ReposiliteConfig{}
	cfg.PopulateFromCDN(parsed)

	assert.Equal(t, "127.0.0.1", cfg.Hostname)
	assert.Equal(t, uint16(8080), cfg.Port)
	assert.True(t, cfg.SSLEnabled)
	assert.Equal(t, uint16(8443), cfg.SSLPort)
	assert.Equal(t, "/etc/ssl/cert.pem /etc/ssl/key.pem", cfg.KeyPath)
	assert.True(t, cfg.DebugEnabled)
	assert.Len(t, cfg.Repositories, 3)
}

func TestParseTokensV3ExportJSON(t *testing.T) {
	jsonExport := `[
  {
    "accessToken": {
      "identifier": { "type": "PERSISTENT", "value": 1 },
      "name": "manager-user",
      "encryptedSecret": "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
      "createdAt": "2024-03-01",
      "description": "Administrator token",
      "expiresAt": null
    },
    "permissions": [
      { "identifier": "access-token:manager", "shortcut": "m" }
    ],
    "routes": [
      { "path": "/releases", "permission": { "identifier": "route:write", "shortcut": "w" } },
      { "path": "/snapshots", "permission": { "identifier": "route:read", "shortcut": "r" } }
    ]
  }
]`
	tokens, err := ParseTokensFile(strings.NewReader(jsonExport))
	require.NoError(t, err)
	require.Len(t, tokens, 1)

	tok := tokens[0]
	assert.Equal(t, "manager-user", tok.Name)
	assert.Equal(t, "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", tok.Secret)
	assert.Equal(t, "Administrator token", tok.Description)
	assert.Contains(t, tok.Permissions, "access-token:manager")
	require.Len(t, tok.Routes, 2)
	assert.Equal(t, "/releases", tok.Routes[0].Path)
	assert.Equal(t, "route:write", tok.Routes[0].Permission)

	renopTok := ConvertToRenoPToken(&tok)
	require.NotNil(t, renopTok)
	assert.Equal(t, "manager-user", renopTok.Name)
	assert.Contains(t, renopTok.Permissions, "manager")
	assert.Contains(t, renopTok.Permissions, "admin")
	assert.Contains(t, renopTok.Permissions, "canupdate:releases")
	assert.Contains(t, renopTok.Permissions, "canview:snapshots")
}

func TestParseTokensV2YAML(t *testing.T) {
	yamlData := `
- name: deployer
  secret: $2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy
  permissions:
    - write
  routes:
    - path: /releases
      permission: w
    - path: /private
      permission: r
`
	tokens, err := ParseTokensFile(strings.NewReader(yamlData))
	require.NoError(t, err)
	require.Len(t, tokens, 1)

	tok := tokens[0]
	assert.Equal(t, "deployer", tok.Name)
	assert.Equal(t, "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", tok.Secret)

	renopTok := ConvertToRenoPToken(&tok)
	require.NotNil(t, renopTok)
	assert.Equal(t, "deployer", renopTok.Name)
	assert.Contains(t, renopTok.Permissions, "canupdate:releases")
	assert.Contains(t, renopTok.Permissions, "canview:private")
}

func TestReposiliteDBReading(t *testing.T) {
	tempDir := testutil.TempDir(t)
	dbPath := filepath.Join(tempDir, "reposilite.db")

	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE access_token (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(255) UNIQUE,
			secret VARCHAR(512),
			createdAt VARCHAR(32),
			description TEXT,
			expiresAt VARCHAR(32)
		);
		CREATE TABLE permission_access_token (
			access_token_id INTEGER,
			permission VARCHAR(48)
		);
		CREATE TABLE permission_route (
			access_token_id INTEGER,
			route VARCHAR(255),
			permission VARCHAR(48)
		);
		CREATE TABLE settings (
			name VARCHAR(32) UNIQUE,
			updateDate VARCHAR(32),
			content TEXT
		);
	`)
	require.NoError(t, err)

	_, err = db.Exec(`
		INSERT INTO access_token (id, name, secret, createdAt, description, expiresAt)
		VALUES (1, 'ci-bot', '$2a$10$fakehash', '2024-01-01', 'CI token', NULL);
		INSERT INTO permission_access_token (access_token_id, permission)
		VALUES (1, 'access-token:manager');
		INSERT INTO permission_route (access_token_id, route, permission)
		VALUES (1, '/releases', 'route:write');
	`)
	require.NoError(t, err)

	mavenJSON := `{"repositories":[{"id":"releases","visibility":"PUBLIC","redeployment":true,"proxied":[{"reference":"https://repo1.maven.org/maven2","store":true}]}]}`
	frontendJSON := `{"title":"My Maven Repo","description":"Hosted via Reposilite","organizationWebsite":"https://example.com","organizationLogo":"logo.png","icpLicense":"ICP-12345"}`

	_, err = db.Exec(`INSERT INTO settings (name, updateDate, content) VALUES ('maven', '2024-01-01', ?)`, mavenJSON)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO settings (name, updateDate, content) VALUES ('frontend', '2024-01-01', ?)`, frontendJSON)
	require.NoError(t, err)

	tokens, err := ReadTokensFromDB(db)
	require.NoError(t, err)
	require.Len(t, tokens, 1)
	assert.Equal(t, "ci-bot", tokens[0].Name)
	assert.Equal(t, "$2a$10$fakehash", tokens[0].Secret)
	assert.Contains(t, tokens[0].Permissions, "access-token:manager")
	require.Len(t, tokens[0].Routes, 1)
	assert.Equal(t, "/releases", tokens[0].Routes[0].Path)
	assert.Equal(t, "route:write", tokens[0].Routes[0].Permission)

	rCfg := &ReposiliteConfig{}
	require.NoError(t, ReadSettingsFromDB(db, rCfg))
	assert.Equal(t, "My Maven Repo", rCfg.Title)
	assert.Equal(t, "Hosted via Reposilite", rCfg.Description)
	assert.Equal(t, "https://example.com", rCfg.OrganizationWebsite)
	assert.Equal(t, "logo.png", rCfg.OrganizationLogo)
	assert.Equal(t, "ICP-12345", rCfg.ICPLicense)

	require.Len(t, rCfg.Repositories, 1)
	assert.Equal(t, "releases", rCfg.Repositories[0].ID)
	assert.True(t, rCfg.Repositories[0].Redeployment)
	require.Len(t, rCfg.Repositories[0].Proxied, 1)
	assert.Equal(t, "https://repo1.maven.org/maven2", rCfg.Repositories[0].Proxied[0].Reference)
	assert.True(t, rCfg.Repositories[0].Proxied[0].Store)
}

func TestFullImportEndToEnd(t *testing.T) {
	tempDir := testutil.TempDir(t)
	reposiliteDir := filepath.Join(tempDir, "reposilite")
	require.NoError(t, os.MkdirAll(reposiliteDir, 0755))

	// 1. Create configuration.cdn
	cdnContent := `
hostname: 127.0.0.1
port: 9090
repositories {
  releases
  .private
}
`
	require.NoError(t, os.WriteFile(filepath.Join(reposiliteDir, "configuration.cdn"), []byte(cdnContent), 0644))

	// 2. Create reposilite.db
	dbPath := filepath.Join(reposiliteDir, "reposilite.db")
	rdb, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)

	_, err = rdb.Exec(`
		CREATE TABLE access_token (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(255) UNIQUE,
			secret VARCHAR(512),
			createdAt VARCHAR(32),
			description TEXT,
			expiresAt VARCHAR(32)
		);
		CREATE TABLE permission_access_token (
			access_token_id INTEGER,
			permission VARCHAR(48)
		);
		CREATE TABLE permission_route (
			access_token_id INTEGER,
			route VARCHAR(255),
			permission VARCHAR(48)
		);
		CREATE TABLE settings (
			name VARCHAR(32) UNIQUE,
			updateDate VARCHAR(32),
			content TEXT
		);
	`)
	require.NoError(t, err)

	// Create test passwords
	adminPassword := "secret-admin-pass"
	adminHash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	require.NoError(t, err)

	devPassword := "secret-dev-pass"
	devHash, err := bcrypt.GenerateFromPassword([]byte(devPassword), bcrypt.DefaultCost)
	require.NoError(t, err)

	_, err = rdb.Exec(`INSERT INTO access_token (id, name, secret, createdAt, description, expiresAt) VALUES (1, 'admin', ?, '2024-01-01', 'Primary admin', NULL)`, string(adminHash))
	require.NoError(t, err)
	_, err = rdb.Exec(`INSERT INTO permission_access_token (access_token_id, permission) VALUES (1, 'm')`)
	require.NoError(t, err)

	_, err = rdb.Exec(`INSERT INTO access_token (id, name, secret, createdAt, description, expiresAt) VALUES (2, 'developer', ?, '2024-01-02', 'Dev account', NULL)`, string(devHash))
	require.NoError(t, err)
	_, err = rdb.Exec(`INSERT INTO permission_route (access_token_id, route, permission) VALUES (2, '/releases', 'rw')`)
	require.NoError(t, err)

	frontendJSON := `{"title":"Reposilite To RenoP","description":"Full migration test","organizationWebsite":"https://renop.test"}`
	_, err = rdb.Exec(`INSERT INTO settings (name, updateDate, content) VALUES ('frontend', '2024-01-01', ?)`, frontendJSON)
	require.NoError(t, err)
	_ = rdb.Close()

	// 3. Create sample artifacts under repositories/
	jarDir := filepath.Join(reposiliteDir, "repositories", "releases", "com", "example", "demo", "1.0.0")
	require.NoError(t, os.MkdirAll(jarDir, 0755))
	jarFile := filepath.Join(jarDir, "demo-1.0.0.jar")
	pomFile := filepath.Join(jarDir, "demo-1.0.0.pom")

	jarBytes := testutil.ZIP(t, "META-INF/MANIFEST.MF", []byte("Manifest-Version: 1.0\n"))
	pomBytes := []byte(`<project><groupId>com.example</groupId><artifactId>demo</artifactId><version>1.0.0</version></project>`)
	require.NoError(t, os.WriteFile(jarFile, jarBytes, 0644))
	require.NoError(t, os.WriteFile(pomFile, pomBytes, 0644))

	// 4. Initialize RenoP target state
	renopDir := filepath.Join(tempDir, "renop-target")
	require.NoError(t, os.MkdirAll(renopDir, 0755))
	settingsDBPath := filepath.Join(renopDir, "renop-settings.db")
	renopDataDBPath := filepath.Join(renopDir, "renop-data.db")
	storagePath := filepath.Join(renopDir, "storage")

	renopCfg := config.DefaultConfig()
	renopCfg.StoragePath = storagePath
	renopCfg.Database.Driver = "sqlite"
	renopCfg.Database.Dsn = renopDataDBPath
	renopCfg.Runtime.SettingsDatabase = settingsDBPath
	require.NoError(t, configstore.Save(settingsDBPath, renopCfg))

	renopDB, err := database.InitDB(renopCfg.Database)
	require.NoError(t, err)
	t.Cleanup(func() { _ = renopDB.Close() })

	state := core.NewAppState()
	state.Inner.Config.Store(renopCfg)
	state.Inner.DB = renopDB
	state.Inner.FileIndex = index.NewFileIndex()

	ctx := context.Background()

	// 5. Test Dry Run first
	dryOpts := ImportOptions{
		SourcePath:     reposiliteDir,
		SettingsDBPath: settingsDBPath,
		StoragePath:    storagePath,
		DryRun:         true,
	}
	dryResult, err := Import(ctx, state, dryOpts)
	require.NoError(t, err)
	require.True(t, dryResult.DryRun)
	assert.Contains(t, dryResult.Repositories, "releases")
	assert.Contains(t, dryResult.Repositories, "private")
	assert.Equal(t, int64(2), dryResult.ArtifactsCopied) // jar + pom
	assert.Len(t, dryResult.UsersImported, 2)

	// Ensure no files copied in dry run
	_, statErr := os.Stat(filepath.Join(storagePath, "releases", "com", "example", "demo", "1.0.0", "demo-1.0.0.jar"))
	require.True(t, os.IsNotExist(statErr))

	// 6. Test Actual Import
	importOpts := ImportOptions{
		SourcePath:     reposiliteDir,
		SettingsDBPath: settingsDBPath,
		StoragePath:    storagePath,
		DryRun:         false,
		MigrationMode:  ModeCopy,
	}
	result, err := Import(ctx, state, importOpts)
	require.NoError(t, err)
	require.False(t, result.DryRun)
	assert.Contains(t, result.Repositories, "releases")
	assert.Contains(t, result.Repositories, "private")
	assert.Equal(t, int64(2), result.ArtifactsCopied)
	assert.Len(t, result.UsersImported, 2)
	assert.Empty(t, result.Errors)

	// Verify artifact file copied to storage
	destJar := filepath.Join(storagePath, "releases", "com", "example", "demo", "1.0.0", "demo-1.0.0.jar")
	destJarInfo, err := os.Stat(destJar)
	require.NoError(t, err)
	assert.Equal(t, int64(len(jarBytes)), destJarInfo.Size())

	// Verify catalog metadata recorded in DB
	details, err := renopDB.GetMavenArtifactDetails("releases", "com.example", "demo")
	require.NoError(t, err)
	require.NotNil(t, details)
	assert.Equal(t, "demo", details.Artifact.ArtifactID)
	assert.Equal(t, "1.0.0", details.Artifact.LatestVersion)

	// Verify Users in RenoP DB
	// Check admin
	adminTok, err := renopDB.GetTokenByName("admin")
	require.NoError(t, err)
	require.NotNil(t, adminTok)
	assert.Equal(t, "admin", adminTok.Name)
	assert.Contains(t, adminTok.Permissions, "manager")
	assert.Contains(t, adminTok.Permissions, "admin")
	// Verify BCrypt password authentication works!
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(adminTok.EncryptedSecret), []byte(adminPassword)))

	// Check developer
	devTok, err := renopDB.GetTokenByName("developer")
	require.NoError(t, err)
	require.NotNil(t, devTok)
	assert.Equal(t, "developer", devTok.Name)
	assert.Contains(t, devTok.Permissions, "canupdate:releases")
	assert.Contains(t, devTok.Permissions, "canview:releases")
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(devTok.EncryptedSecret), []byte(devPassword)))

	// Verify user profiles and password login enabled
	profileAdmin, err := renopDB.GetUserProfile("admin")
	require.NoError(t, err)
	require.NotNil(t, profileAdmin)

	profileDev, err := renopDB.GetUserProfile("developer")
	require.NoError(t, err)
	require.NotNil(t, profileDev)

	secAdmin, err := renopDB.GetAccountSecurity("admin")
	require.NoError(t, err)
	assert.True(t, secAdmin.PasswordLoginEnabled)

	secDev, err := renopDB.GetAccountSecurity("developer")
	require.NoError(t, err)
	assert.True(t, secDev.PasswordLoginEnabled)

	// Verify Configuration in settings DB
	savedCfg, err := configstore.Read(settingsDBPath)
	require.NoError(t, err)
	require.NotNil(t, savedCfg)

	reloadedCfg, err := configstore.Load(settingsDBPath, "")
	require.NoError(t, err)
	assert.Equal(t, uint16(9090), reloadedCfg.Server.Port)
	assert.Equal(t, "127.0.0.1", reloadedCfg.Server.Host)
	assert.Equal(t, "Reposilite To RenoP", reloadedCfg.Frontend.Title)
	assert.Equal(t, "Full migration test", reloadedCfg.Frontend.Description)
	assert.Equal(t, "https://renop.test", reloadedCfg.Frontend.OrganizationWebsite)
	savedRepos, err := renopDB.GetRepositorySettings()
	require.NoError(t, err)
	require.NotNil(t, savedRepos)
	assert.Contains(t, savedRepos.Repositories, "releases")
	assert.Contains(t, savedRepos.Repositories, "private")
	assert.Equal(t, "PRIVATE", savedRepos.Repositories["private"].Visibility)
}

func TestImportZipArchive(t *testing.T) {
	tempDir := testutil.TempDir(t)
	zipPath := filepath.Join(tempDir, "reposilite-backup.zip")

	// Create a zip with configuration.cdn
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	f, err := zw.Create("configuration.cdn")
	require.NoError(t, err)
	_, _ = f.Write([]byte("hostname: 10.0.0.1\nport: 7777\n"))

	tf, err := zw.Create("tokens.json")
	require.NoError(t, err)
	_, _ = tf.Write([]byte(`[{"name":"ziptoken","secret":"plainpass","permissions":["m"]}]`))

	require.NoError(t, zw.Close())
	require.NoError(t, os.WriteFile(zipPath, buf.Bytes(), 0644))

	// Discover zip
	ds, err := Discover(zipPath)
	require.NoError(t, err)
	defer ds.Close()

	assert.NotEmpty(t, ds.ConfigFile)
	assert.NotEmpty(t, ds.TokensFile)
	assert.NotEmpty(t, ds.CleanupTempDir)
}

func TestRunCLI(t *testing.T) {
	tempDir := testutil.TempDir(t)
	reposiliteDir := filepath.Join(tempDir, "reposilite-cli")
	require.NoError(t, os.MkdirAll(reposiliteDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(reposiliteDir, "configuration.cdn"), []byte("port: 8888\n"), 0644))

	var stdout bytes.Buffer
	err := RunCLI([]string{"--path", reposiliteDir, "--dry-run", "--skip-artifacts"}, &stdout)
	require.NoError(t, err)

	output := stdout.String()
	assert.Contains(t, output, "Starting Reposilite data import")
	assert.Contains(t, output, "Dry Run Mode")
	assert.Contains(t, output, "Dry-run verification completed successfully")
}
