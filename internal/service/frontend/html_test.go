/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package frontend

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.yaml.in/yaml/v4"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/service/audit"
)

var frontendSourceRoot = filepath.Join("..", "..", "..", "packages", "renop-html")
var frontendI18nPackageRoot = filepath.Join("..", "..", "..", "packages", "renop-i18n")

func readFrontendSource(path string) ([]byte, error) {
	if !strings.HasSuffix(path, ".ts") && strings.HasSuffix(path, ".js") {
		tsPath := strings.TrimSuffix(path, ".js") + ".ts"
		if _, err := os.Stat(tsPath); err == nil {
			path = tsPath
		}
	}
	return os.ReadFile(path)
}

var shellContractOnce sync.Once
var shellContractHTML []byte
var shellContractErr error

func renderedShell(t *testing.T) []byte {
	t.Helper()
	shellContractOnce.Do(func() {
		command := exec.Command("node", filepath.Join("..", "..", "..", "scripts", "render-shell-test.mjs"), filepath.Join(frontendSourceRoot, "index.html"))
		shellContractHTML, shellContractErr = command.CombinedOutput()
	})
	if shellContractErr != nil {
		t.Fatalf("render shell contract: %v: %s", shellContractErr, shellContractHTML)
	}
	return shellContractHTML
}

func htmlTagContaining(t *testing.T, source, marker string) string {
	t.Helper()
	markerIndex := strings.Index(source, marker)
	if markerIndex < 0 {
		t.Fatalf("HTML is missing %q", marker)
	}
	start := strings.LastIndex(source[:markerIndex], "<")
	end := strings.Index(source[markerIndex:], ">")
	if start < 0 || end < 0 {
		t.Fatalf("HTML tag containing %q is incomplete", marker)
	}
	return source[start : markerIndex+end+1]
}

func TestBundledAssetsEmbedded(t *testing.T) {
	files := []string{
		"index.html",
		"js/main.js",
		"js/main.js.deflate",
		"js/main.js.gz",
		"js/main.js.zst",
		"js/main.js.br",
		"css/style.css",
		"svg/logo.svg",
	}

	for _, file := range files {
		data, err := readAsset(file)
		if err != nil {
			t.Fatalf("expected %s to be embedded, got error: %v", file, err)
		}
		if len(data) == 0 {
			t.Fatalf("%s is empty", file)
		}
	}
}

func TestOpenAPIDocumentIncludesFrontendRoutes(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "assets", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Paths map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatalf("parse OpenAPI YAML: %v", err)
	}
	for _, path := range []string{
		"/api/users/{username}/profile", "/api/users/{username}/memberships",
		"/api/auth/password-reset/status", "/api/auth/password-reset/request", "/api/auth/password-reset/confirm",
		"/api/users/profiles", "/api/auth/profile",
		"/api/maven/domains", "/api/maven/repositories/{repo_name}/domains",
		"/api/maven/repositories/{repo_name}/packages",
		"/api/docker/repositories/{repo_name}/images",
		"/api/npm/repositories/{repo_name}/packages",
		"/api/super-teams", "/api/super-teams/{prefix}",
		"/api/super-teams/{prefix}/members", "/api/super-teams/{prefix}/members/{username}",
		"/api/super-teams/invitations/{id}/{decision}", "/api/super-teams/limits",
		"/api/super-teams/users/{username}/limits", "/api/settings/super-teams",
	} {
		if _, exists := document.Paths[path]; !exists {
			t.Fatalf("OpenAPI document is missing %s", path)
		}
	}
}

func TestIndexHtmlUsesBundledAssets(t *testing.T) {
	data, err := readAsset("index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	html := string(data) + string(renderedShell(t))
	for _, needle := range []string{
		`/css/style.css?v={{RENOP.HASH}}`,
		`/js/main.js?v={{RENOP.HASH}}`,
		`id="repository-search"`,
		`id="cargo-repository-view"`,
		`id="npm-repository-view"`,
		`id="profile-trigger"`,
		`id="profile-menu"`,
		`data-i18n="nav.backHome"`,
		`data-profile-action="settings"`,
		`data-submenu-trigger="profile"`,
		`data-submenu-trigger="resources"`,
		`data-submenu-trigger="services"`,
		`id="message-center-split-row"`,
		`data-profile-tab="settings"`,
		`id="profile-public-view"`,
		`profile-settings-card`,
		`profile-collapsible-content`,
		`class="nav-title-logo"`,
	} {
		if !strings.Contains(html, needle) {
			t.Fatalf("index.html missing bundled asset reference %q", needle)
		}
	}
	if strings.Contains(html, "{{RENOP.CSS_LINKS}}") || strings.Contains(html, "{{RENOP.JS_LINKS}}") {
		t.Fatal("index.html still contains legacy CSS/JS link placeholders")
	}
	if strings.Contains(html, `id="cargo-packages-card"`) {
		t.Fatal("index.html still contains the obsolete Cargo package-management side card")
	}
	if strings.Contains(html, `id="tabs"`) || strings.Contains(html, `data-tab=`) {
		t.Fatal("index.html still exposes the removed main tab navigation")
	}
	for _, obsoleteHeader := range []string{`class="main-header"`, `class="header-text"`, `id="instance-url"`} {
		if strings.Contains(html, obsoleteHeader) {
			t.Fatalf("index.html still exposes obsolete repository header content %q", obsoleteHeader)
		}
	}
	if strings.Contains(html, `users.thTokenPrefix`) {
		t.Fatal("index.html still exposes access-token prefixes in the users table")
	}
}

func TestRegistryAsyncActionsRestoreInitiatingButtons(t *testing.T) {
	buttonSource, err := readFrontendSource(filepath.Join("..", "..", "..", "packages", "renop-ui", "src", "button.ts"))
	if err != nil {
		t.Fatal(err)
	}
	buttonText := string(buttonSource)
	for _, required := range []string{"export async function runButtonAction", "button.disabled = true", "button.disabled = false"} {
		if !strings.Contains(buttonText, required) {
			t.Fatalf("button action helper is missing %q", required)
		}
	}

	for _, sourcePath := range []string{
		filepath.Join(frontendSourceRoot, "js", "browser", "docker.js"),
		filepath.Join(frontendSourceRoot, "js", "browser", "maven.js"),
	} {
		source, readErr := readFrontendSource(sourcePath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		text := string(source)
		if strings.Contains(text, "currentTarget.disabled") {
			t.Fatalf("%s accesses transient event.currentTarget after an asynchronous action", sourcePath)
		}
		if !strings.Contains(text, "runButtonAction") {
			t.Fatalf("%s does not use the shared asynchronous button action", sourcePath)
		}
	}

}

func TestRepositoryViewsUseSharedLifecycleAndCopyHelpers(t *testing.T) {
	helperSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "repository-view.js"))
	if err != nil {
		t.Fatal(err)
	}
	helperText := string(helperSource)
	for _, required := range []string{
		"export function ensureRepositoryView",
		"export function hideRepositoryView",
		"export function setRepositoryViewBusy",
		"export async function replaceRepositoryView",
		"createRepositoryBackButton",
		"formatRepositoryTimestamp",
	} {
		if !strings.Contains(helperText, required) {
			t.Fatalf("repository view helper is missing %q", required)
		}
	}

	for _, sourcePath := range []string{
		filepath.Join(frontendSourceRoot, "js", "browser", "cargo.js"),
		filepath.Join(frontendSourceRoot, "js", "browser", "docker.js"),
		filepath.Join(frontendSourceRoot, "js", "browser", "maven.js"),
	} {
		source, readErr := readFrontendSource(sourcePath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !strings.Contains(string(source), "./repository-view.js") && !strings.Contains(string(source), "./repository-view.ts") {
			t.Fatalf("%s does not use the shared repository view lifecycle", sourcePath)
		}
	}

	dockerSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "docker.js"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(dockerSource), "navigator.clipboard.writeText") {
		t.Fatal("Docker view still maintains a duplicate clipboard implementation")
	}
	copySource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "copy-feedback.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(copySource), "originalChildren") {
		t.Fatal("shared copy feedback does not restore arbitrary button content")
	}
}

func TestRepositoryTeamsShareUserSuggestionController(t *testing.T) {
	controllerSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "user-suggestions.js"))
	if err != nil {
		t.Fatal(err)
	}
	controllerText := string(controllerSource)
	for _, required := range []string{
		"export class RepositoryUserSuggestions",
		"aria-activedescendant",
		"opens-upward",
		"handleDocumentClick",
		"handleViewportChange",
	} {
		if !strings.Contains(controllerText, required) {
			t.Fatalf("repository user suggestion controller is missing %q", required)
		}
	}

	for _, sourcePath := range []string{
		filepath.Join(frontendSourceRoot, "js", "browser", "cargo.js"),
		filepath.Join(frontendSourceRoot, "js", "browser", "docker.js"),
	} {
		source, readErr := readFrontendSource(sourcePath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		text := string(source)
		if !strings.Contains(text, "RepositoryUserSuggestions") {
			t.Fatalf("%s does not use the shared user suggestion controller", sourcePath)
		}
		for _, obsolete := range []string{"ensureInviteSuggestionPanel", "positionInviteSuggestions", "inviteSuggestionTimer"} {
			if strings.Contains(text, obsolete) {
				t.Fatalf("%s retains duplicate autocomplete state %q", sourcePath, obsolete)
			}
		}
	}

	componentsCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "components.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(componentsCSS), "components/user-suggestions.css") {
		t.Fatal("shared user suggestion styles are not part of the component bundle")
	}
	for _, sourcePath := range []string{
		filepath.Join(frontendSourceRoot, "css", "browser", "cargo.css"),
		filepath.Join(frontendSourceRoot, "css", "browser", "docker.css"),
	} {
		source, readErr := os.ReadFile(sourcePath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if strings.Contains(string(source), "-user-suggestion") {
			t.Fatalf("%s retains format-specific autocomplete CSS", sourcePath)
		}
	}
}

func TestMavenDomainsUseGlobalAccountCenter(t *testing.T) {
	indexSource := renderedShell(t)
	if !strings.Contains(string(indexSource), `data-account-action="maven-domains"`) {
		t.Fatal("account menu is missing global Maven domain settings")
	}
	mavenSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "maven.js"))
	if err != nil {
		t.Fatal(err)
	}
	mavenText := string(mavenSource)
	for _, required := range []string{
		"export function openMavenDomainCenter", "export async function loadMavenDomainCenterPage",
		"export function mavenDomainRouteFromPath", "view: 'managed'", "domainCenterPagination",
		"export function publicMavenDomainRouteFromPath", "export async function loadPublicMavenDomainPage",
		"/api/maven/domains/${encodeURIComponent(domainName)}/packages", "artifact.repository",
		"/api/maven/repositories/${encodeURIComponent(repository)}/domains", "maven.inviteRequired",
	} {
		if !strings.Contains(mavenText, required) {
			t.Fatalf("global Maven domain UI is missing %q", required)
		}
	}
	if !strings.Contains(string(indexSource), `id="tab-content-maven-domains"`) ||
		!strings.Contains(string(indexSource), `id="maven-domain-home"`) {
		t.Fatal("Maven domain settings are missing the routed page or home navigation")
	}
	profileSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "profile.js"))
	if err != nil {
		t.Fatal(err)
	}
	profileLinksSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "profile-links.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(profileSource), "packageResourceTarget(membership)") ||
		!strings.Contains(string(profileLinksSource), "return `/domain/${name}`") {
		t.Fatal("public profile Maven memberships do not use the standalone domain route")
	}
	profileCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "manager", "profile.css"))
	if err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`(?s)\.profile-membership-list\s*\{[^}]*min-height`).Match(profileCSS) {
		t.Fatal("loaded profile membership lists retain a forced minimum height")
	}
	if strings.Contains(mavenText, "maven-domain-center-dialog") {
		t.Fatal("Maven domain settings still open in a dialog")
	}
	if strings.Contains(mavenText, "/api/maven/repositories/${encodeURIComponent(repository)}/domains`, {") {
		t.Fatal("Maven domain UI still mutates repository-scoped domains")
	}
	if strings.Contains(mavenText, ": {artifacts: []}") || !strings.Contains(mavenText, "await readArtifactPage(artifactsResponse)") {
		t.Fatal("Maven domain UI can still report a failed artifact request as an empty catalog")
	}
	if !strings.Contains(mavenText, "members.length === 0 && !administrator") {
		t.Fatal("administrators cannot assign the first member of an imported Maven domain")
	}
	for _, detailSection := range []string{"domainInformationSection(details", "artifactInformationSection(details"} {
		if !strings.Contains(mavenText, detailSection) {
			t.Fatalf("Maven detail pages are missing %q", detailSection)
		}
	}
	repositoryViewSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "repository-view.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(repositoryViewSource), "createRepositoryFactsSection") {
		t.Fatal("repository detail pages are missing the shared metadata facts component")
	}
	messageSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "maven-messages.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(messageSource), "/api/maven/invitations/") {
		t.Fatal("Maven invitation actions still depend on a repository")
	}
}

func TestBackendOfflineDetectionRequiresForegroundConfirmation(t *testing.T) {
	mainSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	monitorSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "backend-availability.js"))
	if err != nil {
		t.Fatal(err)
	}
	mainText := string(mainSource)
	monitorText := string(monitorSource)
	if strings.Contains(mainText, "offlineEl.style.display = 'flex'") {
		t.Fatal("main.js still exposes the offline overlay after a single fetch failure")
	}
	for _, required := range []string{
		"installBackendAvailabilityMonitor", "/api/status/health", "visibilitychange",
		"documentObject.visibilityState === 'visible'", "await this.delay(probeRetryDelayMs)",
	} {
		if !strings.Contains(mainText+monitorText, required) {
			t.Fatalf("backend availability monitor is missing %q", required)
		}
	}
	if strings.Count(monitorText, "await this.runProbe()") != 2 {
		t.Fatal("backend availability failures are not confirmed by exactly two probes")
	}
}

func TestSystemUpdatePromptsUseMessageCenter(t *testing.T) {
	mainSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	dashboardSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "dashboard.js"))
	if err != nil {
		t.Fatal(err)
	}
	rendererSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "updater-messages.js"))
	if err != nil {
		t.Fatal(err)
	}
	mainText := string(mainSource)
	dashboardText := string(dashboardSource)
	rendererText := string(rendererSource)
	if !(strings.Contains(mainText, "import './updater-messages.ts'") || strings.Contains(mainText, "import './updater-messages.js'")) ||
		!strings.Contains(rendererText, "registerMessageRenderer('system_update'") {
		t.Fatal("system update notifications are not registered with the message center")
	}
	for _, removedPrompt := range []string{
		"showUpdateModal(data)",
		"window.showAlert(t('dashboard.updateError'",
	} {
		if strings.Contains(dashboardText, removedPrompt) {
			t.Fatalf("dashboard retains automatic system update prompt %q", removedPrompt)
		}
	}
	if !strings.Contains(dashboardText, "showUpdateModal(updateInfo)") {
		t.Fatal("explicit dashboard update review control was removed")
	}
	for _, transientToast := range []string{
		"showAlert(t('dashboard.downloadingBg'), 'info')",
		"showAlert(t('dashboard.restarting'), 'info')",
	} {
		if !strings.Contains(dashboardText, transientToast) {
			t.Fatalf("transient update feedback is missing toast %q", transientToast)
		}
	}
	offlineSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "alert.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(offlineSource), "export function showOfflineUpdateModal") {
		t.Fatal("offline update dialog was changed or removed")
	}
	for _, required := range []string{
		"accept: '.br,.zip'", "isSupportedOfflineUpdate(file)",
		"updaterErrorMessage(result, 'updater.uploadFailed')", "showAlert(t('updater.uploadFailed'), 'error')",
	} {
		if !strings.Contains(string(offlineSource), required) {
			t.Fatalf("offline update dialog is missing Brotli/ZIP compatibility marker %q", required)
		}
	}
	if strings.Contains(string(offlineSource), "result.status ? `HTTP ${result.status}` : t('common.unknown')") {
		t.Fatal("offline update failures still fall back to an unknown or raw HTTP error")
	}
	updaterErrorSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "updater-errors.js"))
	if err != nil {
		t.Fatal(err)
	}
	updaterErrorText := string(updaterErrorSource)
	for _, required := range []string{
		"X-Renop-Error-Code", "invalid_package", "incompatible_binary", "package_too_large",
		"package_processing_failed", "restart_failed",
	} {
		if !strings.Contains(updaterErrorText, required) {
			t.Fatalf("localized updater error mapping is missing %q", required)
		}
	}
	if strings.Contains(updaterErrorText, "responseText") {
		t.Fatal("updater error mapping exposes raw response bodies")
	}
}

func TestTeamRemovalMessagesHideOperator(t *testing.T) {
	moduleSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "team-messages.js"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(moduleSource)
	for _, required := range []string{
		"registerMessageRenderer('package_team_removed'", "team.removedRepositoryBody", "team.removedMavenBody",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("team removal message renderer is missing %q", required)
		}
	}
	for _, forbidden := range []string{"message.sender", "payload.actor", "payload.operator", "payload.inviter"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("team removal message renderer exposes operator metadata through %q", forbidden)
		}
	}
	mainSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !(strings.Contains(string(mainSource), "import './team-messages.ts'") || strings.Contains(string(mainSource), "import './team-messages.js'")) {
		t.Fatal("team removal message renderer is not loaded by the application")
	}
}

func TestRepositoryListUsesTypeIconsAndVisibilityDots(t *testing.T) {
	sectionSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "repositories", "repo-section.ts"))
	if err != nil {
		t.Fatal(err)
	}
	listSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "repositories", "list-controls.ts"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(sectionSource) + "\n" + string(listSource)
	for _, required := range []string{
		"createIcon(format.icon || 'repositoryFiles')",
		"cfg-repository-visibility is-", "cfg-repository-delete-btn", "'aria-label': t('repos.deleteRepoTitle'",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("repository list visual metadata is missing %q", required)
		}
	}
	for engine, icon := range map[string]string{
		"maven": "repositoryMaven", "cargo": "repositoryCargo", "docker": "repositoryDocker", "files": "repositoryFiles",
		"github": "repositoryGithub", "gitlab": "repositoryGitlab",
	} {
		formatSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "repository-engines", engine+".js"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(formatSource), "icon: '"+icon+"'") {
			t.Fatalf("repository engine %s is missing its icon", engine)
		}
	}

	for _, obsolete := range []string{"cfg-format-badge", "makeVisibilityBadge", "createIcon('delete'), el('span'"} {
		if strings.Contains(text, obsolete) {
			t.Fatalf("repository list retains obsolete text badge markup %q", obsolete)
		}
	}
	cssSource, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "manager", "settings", "sections.css"))
	if err != nil {
		t.Fatal(err)
	}
	cssText := string(cssSource)
	for _, required := range []string{
		".cfg-repository-visibility.is-public", ".cfg-repository-visibility.is-hidden",
		".cfg-repository-visibility.is-private", ".cfg-repository-type-icon.is-maven",
		".cfg-repository-type-icon.is-cargo", ".cfg-repository-type-icon.is-docker",
		".cfg-repository-type-icon.is-github", ".cfg-repository-type-icon.is-gitlab",
	} {
		if !strings.Contains(cssText, required) {
			t.Fatalf("repository list styles are missing %q", required)
		}
	}
}

func TestRepositoryEngineMigrationUIUsesRecoverableLocalizedAction(t *testing.T) {
	policySource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "repositories", "policy-controls.ts"))
	if err != nil {
		t.Fatal(err)
	}
	reposSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "repositories.ts"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(policySource) + "\n" + string(reposSource)
	for _, required := range []string{
		"export function buildRepositoryMigrationControl", "migrate/${encodeURIComponent(target)}", "runButtonAction(button",
		"repository_migration_pending_gpg", "repos.migrationPendingGpg", "repos.migrationSuccess",
		"onMigrated: initRepositories",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("repository migration UI is missing %q", required)
		}
	}
	policyText := string(policySource)
	start := strings.Index(policyText, "function repositoryMigrationErrorMessage")
	if start < 0 {
		t.Fatal("repository migration UI boundary is missing")
	}
	end := strings.Index(policyText[start:], "export function buildRepositoryMigrationControl")
	if end < 0 {
		t.Fatal("repository migration UI boundary is missing")
	}
	if strings.Contains(policyText[start:start+end], "response.text()") {
		t.Fatal("repository migration UI exposes raw backend response text")
	}
	cssSource, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "manager", "settings", "sections.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{".repository-migration-control", ".repository-migration-button"} {
		if !strings.Contains(string(cssSource), required) {
			t.Fatalf("repository migration styling is missing %q", required)
		}
	}
}

func TestPackageViewsUseExplicitMirrorProvenance(t *testing.T) {
	for _, sourcePath := range []string{
		filepath.Join(frontendSourceRoot, "js", "browser", "maven.js"),
		filepath.Join(frontendSourceRoot, "js", "browser", "cargo.js"),
		filepath.Join(frontendSourceRoot, "js", "browser", "docker.js"),
	} {
		source, err := readFrontendSource(sourcePath)
		if err != nil {
			t.Fatal(err)
		}
		text := string(source)
		if (!strings.Contains(text, "createRepositoryMirrorBadge") && !strings.Contains(text, "createProtocolMirrorBadge")) || !strings.Contains(text, ".mirrored") {
			t.Fatalf("%s does not render explicit mirror provenance", sourcePath)
		}
		if strings.Contains(text, "push_enabled === false") {
			t.Fatalf("%s infers mirror provenance from an unrelated capability", sourcePath)
		}
	}
	sharedSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "repository-view.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sharedSource), "createRepositoryMirrorBadge") {
		t.Fatal("repository views are missing the shared mirror provenance badge")
	}
}

func TestNotificationComposerAndAccountMenuUseCompactStructuredLayout(t *testing.T) {
	indexSource := renderedShell(t)
	indexText := string(indexSource)
	composeStart := strings.Index(indexText, `id="message-compose-modal"`)
	composeEnd := strings.Index(indexText, `id="user-fido-modal"`)
	if composeStart < 0 || composeEnd <= composeStart {
		t.Fatal("notification composer markup boundary is missing")
	}
	composer := indexText[composeStart:composeEnd]
	for _, required := range []string{
		`class="message-compose-heading-icon"`,
		`class="message-compose-audience"`,
		`class="message-compose-meta"`,
		`class="modal-footer message-compose-actions"`,
	} {
		if !strings.Contains(composer, required) {
			t.Fatalf("notification composer is missing %q", required)
		}
	}
	composerCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "components", "message-center.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"width: min(620px, calc(100vw - 2rem))",
		"max-height: min(88dvh, 760px)",
		".message-compose-audience",
		".message-compose-meta",
		"scrollbar-gutter: stable",
	} {
		if !strings.Contains(string(composerCSS), required) {
			t.Fatalf("notification composer styling is missing %q", required)
		}
	}
	navigationCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "layout", "navigation.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"width: min(13.75rem, calc(100vw - 1rem))",
		"max-width: calc(100vw - max(1rem, env(safe-area-inset-left)) - max(1rem, env(safe-area-inset-right)))",
		"padding: 0.9rem max(1rem, env(safe-area-inset-right)) 0.55rem max(1rem, env(safe-area-inset-left))",
		"white-space: normal",
		".nav-profile-menu-item > span:not(.message-unread-badge)",
		".profile-message-unread-badge",
	} {
		if !strings.Contains(string(navigationCSS), required) {
			t.Fatalf("compact account menu styling is missing %q", required)
		}
	}
	if strings.Contains(string(navigationCSS), "right: -2.4rem") {
		t.Fatal("mobile account menu still extends beyond the viewport")
	}
}

func TestDynamicLocalizationAndMobileDialogViewportGuards(t *testing.T) {
	i18nSource, err := os.ReadFile(filepath.Join(frontendI18nPackageRoot, "js", "i18n.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"new MutationObserver",
		"record.addedNodes.forEach(queueTranslationRoot)",
		"attributeFilter: translationBindings.map",
		"translateSubtree(document)",
	} {
		if !strings.Contains(string(i18nSource), required) {
			t.Fatalf("dynamic localization is missing %q", required)
		}
	}
	modalCSS, err := os.ReadFile(filepath.Join("..", "..", "..", "packages", "renop-ui", "css", "components", "modal.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"height: 100dvh",
		"env(safe-area-inset-top)",
		"env(safe-area-inset-bottom)",
		"max-height: calc(100dvh",
		"overscroll-behavior: contain",
	} {
		if !strings.Contains(string(modalCSS), required) {
			t.Fatalf("mobile dialog viewport guard is missing %q", required)
		}
	}
	for _, stylesheet := range []string{
		filepath.Join(frontendSourceRoot, "css", "components", "message-center.css"),
		filepath.Join(frontendSourceRoot, "css", "manager", "settings", "loading.css"),
		filepath.Join(frontendSourceRoot, "css", "manager", "users.css"),
	} {
		source, err := os.ReadFile(stylesheet)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(source), "dvh") {
			t.Fatalf("long dialog stylesheet %s lacks a dynamic viewport cap", stylesheet)
		}
	}
}

func TestFineGrainedAPITokenProfileUI(t *testing.T) {
	indexSource := renderedShell(t)
	indexText := string(indexSource)
	for _, required := range []string{
		`id="profile-api-token-section"`, `id="profile-api-token-status"`, `id="profile-api-token-inline-host"`,
	} {
		if !strings.Contains(indexText, required) {
			t.Fatalf("fine-grained API token profile UI is missing %q", required)
		}
	}
	securityTag := htmlTagContaining(t, indexText, `id="profile-account-security-section"`)
	if !strings.Contains(securityTag, `class="profile-settings-section profile-account-security-section profile-collapsible-card"`) {
		t.Fatal("account security section is missing its responsive card classes")
	}
	emailTag := htmlTagContaining(t, indexText, `id="profile-private-email"`)
	for _, required := range []string{`class="profile-input"`, `type="email"`, `maxlength="254"`, `autocomplete="email"`, `required`} {
		if !strings.Contains(emailTag, required) {
			t.Fatalf("private email input is missing %q", required)
		}
	}
	if strings.Contains(indexText, `id="btn-generate-upload-token"`) {
		t.Fatal("profile still exposes the legacy single upload-token control")
	}
	source, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "api-tokens.js"))
	if err != nil {
		t.Fatal(err)
	}
	sourceText := string(source)
	for _, required := range []string{
		"/api/auth/profile/api-tokens", "expires_at", "repository:publish", "team:manage", "domain:verify", "runButtonAction",
		"writeClipboardText", "profile.apiTokenSecretWarning", "data-api-token-scope",
		"data-i18n-placeholder", "languageChanged", "makeCustomSelect", "profile-api-token-create-modal",
		"profile-api-token-scope-groups", "profile.apiTokenScopeGroup.${group.key}",
		"target_kinds", "target_limit", "targetSelections", "openAPITokenTargets", "profile.apiTokenAllTargets",
	} {
		if !strings.Contains(sourceText, required) {
			t.Fatalf("fine-grained API token controller is missing %q", required)
		}
	}
	profileCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "manager", "profile.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		".profile-api-token-scope-grid", ".profile-api-token-secret", "overflow-x: auto",
		".profile-api-token-create-modal .modal-body", "scrollbar-gutter: stable",
		"padding: 1.1rem 1.35rem 1.35rem !important",
	} {
		if !strings.Contains(string(profileCSS), required) {
			t.Fatalf("fine-grained API token styling is missing %q", required)
		}
	}
	userRowSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "components", "user-row.js"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(userRowSource), "options.onReset") {
		t.Fatal("administrator user actions still expose obsolete token creation")
	}
	componentsSource, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "components.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(componentsSource), `@import "@renop/ui/css/components/custom-select.css";`) {
		t.Fatal("frontend does not import the canonical custom-select stylesheet")
	}
	fieldRowSource, err := os.ReadFile(filepath.Join("..", "..", "..", "packages", "renop-ui", "css", "components", "field-row.css"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(fieldRowSource), ".custom-select-dropdown") {
		t.Fatal("field-row stylesheet still duplicates the shared custom-select implementation")
	}
}

func TestSharedShellRoutingAvatarCodeAndSearchAnimations(t *testing.T) {
	indexSource := renderedShell(t)
	homeLink := htmlTagContaining(t, string(indexSource), `id="home-link"`)
	if !strings.Contains(homeLink, `href="/"`) {
		t.Fatal("navigation title is missing the explicit home control")
	}
	mainSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	mainText := string(mainSource)
	for _, required := range []string{"async function navigateHome({replace = false} = {})", "window.history.pushState(null, '', '/')", "window.history.replaceState(null, '', '/')", "await switchTab('overview')"} {
		if !strings.Contains(mainText, required) {
			t.Fatalf("home navigation is missing %q", required)
		}
	}
	navigationCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "layout", "navigation.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"flex: 0 0 2.5rem", "min-width: 2.5rem", "aspect-ratio: 1"} {
		if !strings.Contains(string(navigationCSS), required) {
			t.Fatalf("navigation avatar sizing is missing %q", required)
		}
	}
	detailsCSS, err := os.ReadFile(filepath.Join(frontendSourceRoot, "css", "browser", "details.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"overflow-x: auto", "width: max-content", "min-width: 100%"} {
		if !strings.Contains(string(detailsCSS), required) {
			t.Fatalf("copyable code viewport is missing %q", required)
		}
	}
	searchSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "search.js"))
	if err != nil {
		t.Fatal(err)
	}
	searchText := string(searchSource)
	for _, required := range []string{"morphElementHeight(panel, mutate", "function replaceResultsContent", "panel.style.bottom"} {
		if !strings.Contains(searchText, required) {
			t.Fatalf("repository search height animation is missing %q", required)
		}
	}
}

func TestMavenSearchUsesCatalogDomainResults(t *testing.T) {
	backendSource, err := os.ReadFile(filepath.Join("..", "..", "api", "search.go"))
	if err != nil {
		t.Fatal(err)
	}
	protocolSource, err := os.ReadFile(filepath.Join("..", "..", "api", "protocols.go"))
	if err != nil {
		t.Fatal(err)
	}
	combinedBackend := string(backendSource) + "\n" + string(protocolSource)
	for _, required := range []string{
		"repo.UsesModernMavenLayout()", "searchModernMavenRepository", "searchFileTreeRepository",
		`Path: "domains/" + domain.Domain`, `Type: "DOMAIN"`,
		`Path: "packages/" + artifact.GroupID + "/" + artifact.ArtifactID`,
	} {
		if !strings.Contains(combinedBackend, required) {
			t.Fatalf("format-aware Maven search is missing %q", required)
		}
	}
	frontendSource, err := readFrontendSource(filepath.Join(frontendSourceRoot, "js", "browser", "search.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"normalized === 'DOMAIN'", "t('search.domain')", "type === 'DOMAIN'", "iconName = 'network'",
	} {
		if !strings.Contains(string(frontendSource), required) {
			t.Fatalf("Maven domain search presentation is missing %q", required)
		}
	}
}

func TestFrontendUsesSharedClipboardAndTimeUtilities(t *testing.T) {
	jsRoot := filepath.Join(frontendSourceRoot, "js")
	clipboardPath := filepath.Join(jsRoot, "clipboard.js")
	clipboardSource, err := readFrontendSource(clipboardPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"navigator.clipboard", "document.execCommand('copy')", "textarea.remove()"} {
		if !strings.Contains(string(clipboardSource), required) {
			t.Fatalf("shared clipboard utility is missing %q", required)
		}
	}

	timestampPattern := regexp.MustCompile(`new Date\([^\r\n]*\)\.toLocale(?:Date|Time)?String\(`)
	err = filepath.WalkDir(jsRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || (filepath.Ext(path) != ".js" && filepath.Ext(path) != ".ts") || strings.Contains(path, string(filepath.Separator)+"proto"+string(filepath.Separator)) {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		text := string(data)
		base := filepath.Base(path)
		if base != "clipboard.js" && base != "clipboard.ts" && (strings.Contains(text, "navigator.clipboard") || strings.Contains(text, "execCommand('copy')")) {
			t.Fatalf("%s bypasses the shared clipboard utility", path)
		}
		if timestampPattern.MatchString(text) {
			t.Fatalf("%s contains duplicate timestamp normalization", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	timeSource, err := readFrontendSource(filepath.Join(jsRoot, "time.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"export function timestampMilliseconds", "export function formatTimestamp"} {
		if !strings.Contains(string(timeSource), required) {
			t.Fatalf("shared time utility is missing %q", required)
		}
	}
}

func TestDockerI18nCatalogsCoverUIAndAuditMessages(t *testing.T) {
	i18nRoot := filepath.Join(frontendI18nPackageRoot, "js", "i18n")
	keyPattern := regexp.MustCompile(`"(docker\.[^"]+|audit\.action\.DOCKER_[^"]+)"\s*:`)
	readKeys := func(path string) map[string]struct{} {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		keys := make(map[string]struct{})
		for _, match := range keyPattern.FindAllStringSubmatch(string(data), -1) {
			keys[match[1]] = struct{}{}
		}
		return keys
	}

	baseKeys := readKeys(filepath.Join(i18nRoot, "en-US", "docker.js"))
	locales, err := os.ReadDir(i18nRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range locales {
		if !locale.IsDir() {
			continue
		}
		localeKeys := readKeys(filepath.Join(i18nRoot, locale.Name(), "docker.js"))
		for key := range baseKeys {
			if _, exists := localeKeys[key]; !exists {
				t.Fatalf("Docker locale %s is missing %s", locale.Name(), key)
			}
		}
		for key := range localeKeys {
			if _, exists := baseKeys[key]; !exists {
				t.Fatalf("Docker locale %s has non-canonical key %s", locale.Name(), key)
			}
		}
	}

	usagePattern := regexp.MustCompile(`['"](docker\.[A-Za-z0-9_.]+)['"]`)
	for _, sourcePath := range []string{
		filepath.Join(frontendSourceRoot, "js", "browser", "docker.js"),
		filepath.Join(frontendSourceRoot, "js", "docker-errors.js"),
		filepath.Join(frontendSourceRoot, "js", "docker-messages.js"),
	} {
		source, readErr := readFrontendSource(sourcePath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		text := string(source)
		for _, match := range usagePattern.FindAllStringSubmatch(text, -1) {
			if match[1] == "docker.permissionL" {
				continue
			}
			if _, exists := baseKeys[match[1]]; !exists {
				t.Fatalf("%s uses missing Docker i18n key %s", sourcePath, match[1])
			}
		}
		for _, forbidden := range []string{"response.text()", "String(err.message", "String(error.message"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s exposes an unlocalized Docker response through %q", sourcePath, forbidden)
			}
		}
	}

	usedActions := make(map[string]struct{})
	for _, action := range audit.KnownActions() {
		if strings.HasPrefix(action, "DOCKER_") {
			usedActions[action] = struct{}{}
		}
	}
	for action := range usedActions {
		if _, exists := baseKeys["audit.action."+action]; !exists {
			t.Fatalf("Docker audit action %s has no i18n key", action)
		}
	}
	for key := range baseKeys {
		if !strings.HasPrefix(key, "audit.action.DOCKER_") {
			continue
		}
		action := strings.TrimPrefix(key, "audit.action.")
		if _, exists := usedActions[action]; !exists {
			t.Fatalf("Docker audit i18n key %s has no backend action", key)
		}
	}
}

func TestAssetsHashStableAndNonEmpty(t *testing.T) {
	h1 := GetAssetsHash()
	h2 := GetAssetsHash()
	if h1 == "" {
		t.Fatal("assets hash is empty")
	}
	if h1 != h2 {
		t.Fatalf("assets hash not stable: %q vs %q", h1, h2)
	}
}

func TestOpenAPIDocumentRemainsValidYAML(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "assets", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var document yaml.Node
	if err := yaml.Unmarshal(source, &document); err != nil {
		t.Fatalf("parse OpenAPI YAML: %v", err)
	}
	if document.Kind != yaml.DocumentNode || len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		t.Fatal("OpenAPI document root is not a mapping")
	}
}

func TestIndexAndConditionalAssetsRetainCacheSafetyHeaders(t *testing.T) {
	state := core.NewAppState()
	cfg := config.DefaultConfig()
	state.Inner.Config.Store(cfg)
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error { return ServeIndex(c, state) })
	app.Get("/js/*", ServeJs)

	indexResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer indexResponse.Body.Close()
	if cacheControl := indexResponse.Header.Get(fiber.HeaderCacheControl); cacheControl != frontendIndexCacheControl {
		t.Fatalf("index Cache-Control = %q, want %q", cacheControl, frontendIndexCacheControl)
	}
	if policy := indexResponse.Header.Get("Content-Security-Policy"); !strings.Contains(policy, "font-src 'self' https: http:") {
		t.Fatalf("index CSP does not permit validated asynchronous webfonts: %q", policy)
	}
	if policy := indexResponse.Header.Get("Content-Security-Policy"); !strings.Contains(policy, "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com") {
		t.Fatalf("index CSP does not permit the supported Google Fonts stylesheet host: %q", policy)
	}

	assetResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/js/main.js", nil))
	if err != nil {
		t.Fatal(err)
	}
	etag := assetResponse.Header.Get(fiber.HeaderETag)
	_ = assetResponse.Body.Close()
	if etag == "" {
		t.Fatal("asset response is missing ETag")
	}

	conditionalRequest := httptest.NewRequest(http.MethodGet, "/js/main.js", nil)
	conditionalRequest.Header.Set(fiber.HeaderIfNoneMatch, etag)
	conditionalResponse, err := app.Test(conditionalRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer conditionalResponse.Body.Close()
	if conditionalResponse.StatusCode != http.StatusNotModified {
		t.Fatalf("conditional asset status = %d, want %d", conditionalResponse.StatusCode, http.StatusNotModified)
	}
	if cacheControl := conditionalResponse.Header.Get(fiber.HeaderCacheControl); cacheControl != frontendAssetCacheControl {
		t.Fatalf("conditional asset Cache-Control = %q, want %q", cacheControl, frontendAssetCacheControl)
	}
	if pragma := conditionalResponse.Header.Get(fiber.HeaderPragma); pragma != "no-cache" {
		t.Fatalf("conditional asset Pragma = %q, want no-cache", pragma)
	}
}

func TestRoutedPagesServeSPAIndex(t *testing.T) {
	state := core.NewAppState()
	state.Inner.Config.Store(config.DefaultConfig())
	app := fiber.New()
	SetupFrontendRoutes(app, state)
	for _, enabled := range []bool{false, true, false} {
		cfg := config.DefaultConfig()
		cfg.Mail.Enabled = enabled
		state.Inner.Config.Store(cfg)
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/account/forgot-password", nil))
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		expected := http.StatusNotFound
		if enabled {
			expected = http.StatusOK
		}
		if response.StatusCode != expected {
			t.Fatalf("mail enabled=%v: forgot-password status=%d, want=%d", enabled, response.StatusCode, expected)
		}
	}
	for _, enabled := range []bool{false, true, false} {
		cfg := config.DefaultConfig()
		cfg.Registration.Enabled = enabled
		state.Inner.Config.Store(cfg)
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/account/register", nil))
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		expected := http.StatusNotFound
		if enabled {
			expected = http.StatusOK
		}
		if response.StatusCode != expected {
			t.Fatalf("registration enabled=%v: register status=%d, want=%d", enabled, response.StatusCode, expected)
		}
	}
	for _, path := range []string{
		"/account/login", "/account/login?return_to=%2Faccount%2Freviews", "/account/recovery",
		"/account/applications", "/oauth/consent?client_id=test",
		"/user/alice", "/user/alice/edit", "/user/alice/settings", "/user/alice/settings/profile", "/user/alice/settings/quotas",
		"/user/alice/settings/applications", "/user/alice/packages", "/user/alice/teams",
		"/user/alice/maven", "/user/alice/cargo", "/user/alice/docker", "/user/alice/npm",
		"/domain/com.example", "/team/platform",
		"/account/tickets", "/account/tickets/ticket-123", "/account/reviews", "/account/reviews/review-123",
		"/account/teams", "/account/teams/core", "/account/maven-domains", "/account/maven-domains/com.example",
		"/statistics", "/dashboard", "/dashboard/network", "/dashboard/statistics",
		"/dashboard/traffic-cards", "/dashboard/traffic-cards/create", "/dashboard/traffic-cards/status", "/dashboard/traffic-cards/status/demo",
		"/dashboard/traffic-logs", "/storage", "/database", "/users", "/repositories", "/settings", "/settings/server",
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusOK {
			_ = response.Body.Close()
			t.Fatalf("routed page %s status = %d, want 200", path, response.StatusCode)
		}
		if contentType := response.Header.Get(fiber.HeaderContentType); !strings.HasPrefix(contentType, "text/html") {
			_ = response.Body.Close()
			t.Fatalf("routed page %s Content-Type = %q, want text/html", path, contentType)
		}
		if err := response.Body.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGenerateIndexHTMLUsesInternalLegalPages(t *testing.T) {
	generated := string(renderedShell(t))
	for _, path := range []string{"/privacy-policy", "/terms-of-service", "/legal-notice"} {
		if !strings.Contains(generated, `href="`+path+`"`) {
			t.Errorf("missing legal page %s", path)
		}
	}
	if strings.Contains(generated, "privacy-policy-modal") || strings.Contains(generated, "LEGAL_NOTICE_URL") {
		t.Fatal("obsolete legal navigation remains in the shell")
	}
}

func TestGenerateIndexHtmlIncludesEscapedPublicSecurityFiling(t *testing.T) {
	cfg := config.DefaultFrontendConfig()
	cfg.PublicSecurityFiling = `京公网安备11000000000001号<script>`

	generated := string(GenerateIndexHTMLFromConfig(&cfg))
	if strings.Contains(generated, "{{RENOP.PUBLIC_SECURITY_FILING}}") {
		t.Fatal("generated HTML still contains the public security filing placeholder")
	}
	if !strings.Contains(generated, `京公网安备11000000000001号&lt;script&gt;`) {
		t.Fatal("generated HTML does not contain the escaped public security filing")
	}
}

func TestGenerateIndexHtmlIncludesSafeNonBlockingFontConfig(t *testing.T) {
	cfg := config.DefaultFrontendConfig()
	cfg.FontPreset = config.FrontendFontCustom
	cfg.FontURL = `https://fonts.example.com/interface.woff2?name="renop"&v=1`

	generated := string(GenerateIndexHTMLFromConfig(&cfg))
	if !strings.Contains(generated, `data-font-preset="custom"`) {
		t.Fatal("generated HTML does not activate the custom font preset")
	}
	if !strings.Contains(generated, `content="https://fonts.example.com/interface.woff2?name=&#34;renop&#34;&amp;v=1"`) {
		t.Fatal("generated HTML does not safely escape the custom font URL")
	}
	RefreshIndexHTMLCache(&cfg)
	if len(cfg.CachedIndexHTML) == 0 || !bytes.Equal(cfg.CachedIndexHTML, GenerateIndexHTMLFromConfig(&cfg)) {
		t.Fatal("frontend H5 cache was not refreshed deterministically")
	}
}
