/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package security

import (
	"regexp"
	"strings"
)

// ToolInfo holds structured identification for package managers, CLI clients, and developer tools.
type ToolInfo struct {
	Name         string
	Version      string
	OS           string
	OSVersion    string
	Architecture string
	Runtime      string
}

var (
	cargoVerRe    = regexp.MustCompile(`(?i)cargo[ /]([0-9]+(?:\.[0-9]+)+(?:-[a-z0-9.]+)?)`)
	apkVerRe      = regexp.MustCompile(`(?i)apk[ /]([0-9]+(?:\.[0-9]+)+(?:-[a-z0-9.]+)?)`)
	genericToolRe = regexp.MustCompile(`(?i)([a-z0-9_-]+)/([0-9]+(?:\.[0-9]+)*(?:-[a-z0-9.]+)?)`)
)

// DetectToolInfo inspects a User-Agent string for developer tools, package managers, and automation clients.
// Returns nil if no specific tool is recognized.
func DetectToolInfo(ua string) *ToolInfo {
	ua = strings.TrimSpace(ua)
	if ua == "" {
		return nil
	}
	uaLower := strings.ToLower(ua)

	// Exclude typical browser tokens unless clearly an embedded CLI tool
	if (strings.Contains(uaLower, "mozilla/") || strings.Contains(uaLower, "gecko/")) &&
		!strings.Contains(uaLower, "cargo") &&
		!strings.Contains(uaLower, "npm/") &&
		!strings.Contains(uaLower, "docker/") &&
		!strings.Contains(uaLower, "maven") {
		return nil
	}

	info := &ToolInfo{}

	// 1. Cargo (Rust)
	if strings.Contains(uaLower, "cargo") {
		info.Name = "Cargo"
		if m := cargoVerRe.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
		extractPlatformDetails(ua, info)
		return info
	}

	// 2. Docker & Container tooling
	switch {
	case strings.Contains(uaLower, "docker/"):
		info.Name = "Docker"
		info.Version = extractToolVersion(ua, "docker/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "containerd/"):
		info.Name = "Containerd"
		info.Version = extractToolVersion(ua, "containerd/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "podman/"):
		info.Name = "Podman"
		info.Version = extractToolVersion(ua, "podman/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "buildkit/"):
		info.Name = "BuildKit"
		info.Version = extractToolVersion(ua, "buildkit/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "skopeo/"):
		info.Name = "Skopeo"
		info.Version = extractToolVersion(ua, "skopeo/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 3. Node & JavaScript package ecosystems
	switch {
	case strings.Contains(uaLower, "npm/"):
		info.Name = "npm"
		info.Version = extractToolVersion(ua, "npm/")
		if nodeVer := extractToolVersion(ua, "node/"); nodeVer != "" {
			info.Runtime = "Node " + nodeVer
		}
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "pnpm/"):
		info.Name = "pnpm"
		info.Version = extractToolVersion(ua, "pnpm/")
		if nodeVer := extractToolVersion(ua, "node/"); nodeVer != "" {
			info.Runtime = "Node " + nodeVer
		}
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "yarn/"):
		info.Name = "Yarn"
		info.Version = extractToolVersion(ua, "yarn/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "bun/"):
		info.Name = "Bun"
		info.Version = extractToolVersion(ua, "bun/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "deno/"):
		info.Name = "Deno"
		info.Version = extractToolVersion(ua, "deno/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 4. Java / Maven / Gradle ecosystems
	switch {
	case strings.Contains(uaLower, "apache-maven/") || strings.Contains(uaLower, "maven/"):
		info.Name = "Apache Maven"
		if v := extractToolVersion(ua, "Apache-Maven/"); v != "" {
			info.Version = v
		} else {
			info.Version = extractToolVersion(ua, "maven/")
		}
		if javaVer := extractToolVersion(ua, "Java "); javaVer != "" {
			info.Runtime = "Java " + javaVer
		}
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "gradle/"):
		info.Name = "Gradle"
		info.Version = extractToolVersion(ua, "Gradle/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "sbt/"):
		info.Name = "sbt"
		info.Version = extractToolVersion(ua, "sbt/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 5. C/C++ & Conan
	if strings.Contains(uaLower, "conan/") {
		info.Name = "Conan"
		info.Version = extractToolVersion(ua, "conan/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 6. Conda & Python scientific packages
	switch {
	case strings.Contains(uaLower, "conda/"):
		info.Name = "Conda"
		info.Version = extractToolVersion(ua, "conda/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "mamba/"):
		info.Name = "Mamba"
		info.Version = extractToolVersion(ua, "mamba/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "micromamba/"):
		info.Name = "Micromamba"
		info.Version = extractToolVersion(ua, "micromamba/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 7. Linux distribution package managers (APT, APK, RPM, DNF, YUM)
	switch {
	case strings.Contains(uaLower, "debian apt-http/") || strings.Contains(uaLower, "ubuntu apt-http/") || strings.Contains(uaLower, "apt-http/"):
		info.Name = "APT"
		info.OS = "Linux"
		if strings.Contains(uaLower, "debian") {
			info.OS = "Debian"
		} else if strings.Contains(uaLower, "ubuntu") {
			info.OS = "Ubuntu"
		}
		if m := genericToolRe.FindStringSubmatch(ua); len(m) > 2 {
			info.Version = m[2]
		}
		return info
	case strings.HasPrefix(uaLower, "apk ") || strings.Contains(uaLower, "apk/"):
		info.Name = "APK"
		info.OS = "Alpine Linux"
		if m := apkVerRe.FindStringSubmatch(ua); len(m) > 1 {
			info.Version = m[1]
		}
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "libdnf/"):
		info.Name = "DNF"
		info.Version = extractToolVersion(ua, "libdnf/")
		info.OS = "Linux"
		return info
	case strings.Contains(uaLower, "dnf/"):
		info.Name = "DNF"
		info.Version = extractToolVersion(ua, "dnf/")
		info.OS = "Linux"
		return info
	case strings.Contains(uaLower, "yum/"):
		info.Name = "YUM"
		info.Version = extractToolVersion(ua, "yum/")
		info.OS = "Linux"
		return info
	case strings.Contains(uaLower, "rpm/"):
		info.Name = "RPM"
		info.Version = extractToolVersion(ua, "rpm/")
		info.OS = "Linux"
		return info
	}

	// 8. Git & Git LFS
	switch {
	case strings.Contains(uaLower, "git-lfs/"):
		info.Name = "Git LFS"
		info.Version = extractToolVersion(ua, "git-lfs/")
		extractPlatformDetails(ua, info)
		return info
	case strings.HasPrefix(uaLower, "git/"):
		info.Name = "Git"
		info.Version = extractToolVersion(ua, "git/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 9. Python packaging
	switch {
	case strings.Contains(uaLower, "pip/"):
		info.Name = "pip"
		info.Version = extractToolVersion(ua, "pip/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "uv/"):
		info.Name = "uv"
		info.Version = extractToolVersion(ua, "uv/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "poetry/"):
		info.Name = "Poetry"
		info.Version = extractToolVersion(ua, "poetry/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "twine/"):
		info.Name = "Twine"
		info.Version = extractToolVersion(ua, "twine/")
		extractPlatformDetails(ua, info)
		return info
	}

	// 10. HTTP CLI & Developer utilities
	switch {
	case strings.HasPrefix(uaLower, "curl/") || strings.Contains(uaLower, " curl/"):
		info.Name = "cURL"
		info.Version = extractToolVersion(ua, "curl/")
		extractPlatformDetails(ua, info)
		return info
	case strings.HasPrefix(uaLower, "wget/"):
		info.Name = "Wget"
		info.Version = extractToolVersion(ua, "wget/")
		extractPlatformDetails(ua, info)
		return info
	case strings.HasPrefix(uaLower, "httpie/"):
		info.Name = "HTTPie"
		info.Version = extractToolVersion(ua, "httpie/")
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "postmanruntime/"):
		info.Name = "Postman"
		info.Version = extractToolVersion(ua, "PostmanRuntime/")
		return info
	case strings.HasPrefix(uaLower, "go-http-client/"):
		info.Name = "Go-http-client"
		info.Version = extractToolVersion(ua, "go-http-client/")
		return info
	case strings.Contains(uaLower, "python-requests/"):
		info.Name = "python-requests"
		info.Version = extractToolVersion(ua, "python-requests/")
		return info
	}

	// 11. IDEs & Editors
	switch {
	case strings.Contains(uaLower, "intellij idea"):
		info.Name = "IntelliJ IDEA"
		if v := extractToolVersion(ua, "IntelliJ IDEA "); v != "" {
			info.Version = v
		} else if v := extractToolVersion(ua, "IntelliJ IDEA/"); v != "" {
			info.Version = v
		}
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "android studio"):
		info.Name = "Android Studio"
		if v := extractToolVersion(ua, "Android Studio "); v != "" {
			info.Version = v
		} else if v := extractToolVersion(ua, "Android Studio/"); v != "" {
			info.Version = v
		}
		extractPlatformDetails(ua, info)
		return info
	case strings.Contains(uaLower, "vscode/"):
		info.Name = "VSCode"
		info.Version = extractToolVersion(ua, "vscode/")
		return info
	}

	return nil
}

func extractToolVersion(ua, prefix string) string {
	idx := strings.Index(strings.ToLower(ua), strings.ToLower(prefix))
	if idx == -1 {
		return ""
	}
	sub := ua[idx+len(prefix):]
	end := strings.IndexAny(sub, " ;)[]/,")
	if end != -1 {
		return sub[:end]
	}
	return sub
}

func extractPlatformDetails(ua string, info *ToolInfo) {
	uaLower := strings.ToLower(ua)

	// OS Detection
	switch {
	case strings.Contains(uaLower, "windows") || strings.Contains(uaLower, "win32") || strings.Contains(uaLower, "win64"):
		info.OS = "Windows"
	case strings.Contains(uaLower, "darwin") || strings.Contains(uaLower, "mac os") || strings.Contains(uaLower, "macos") || strings.Contains(uaLower, "macintosh"):
		info.OS = "macOS"
	case strings.Contains(uaLower, "alpine"):
		info.OS = "Alpine Linux"
	case strings.Contains(uaLower, "debian"):
		info.OS = "Debian"
	case strings.Contains(uaLower, "ubuntu"):
		info.OS = "Ubuntu"
	case strings.Contains(uaLower, "linux"):
		info.OS = "Linux"
	case strings.Contains(uaLower, "freebsd"):
		info.OS = "FreeBSD"
	case strings.Contains(uaLower, "openbsd"):
		info.OS = "OpenBSD"
	}

	// Architecture Detection
	switch {
	case strings.Contains(uaLower, "x86_64") || strings.Contains(uaLower, "amd64") || strings.Contains(uaLower, "x64"):
		if strings.Contains(uaLower, "x86_64") {
			info.Architecture = "x86_64"
		} else if strings.Contains(uaLower, "amd64") {
			info.Architecture = "amd64"
		} else {
			info.Architecture = "x64"
		}
	case strings.Contains(uaLower, "aarch64") || strings.Contains(uaLower, "arm64"):
		if strings.Contains(uaLower, "aarch64") {
			info.Architecture = "aarch64"
		} else {
			info.Architecture = "arm64"
		}
	case strings.Contains(uaLower, "armv7") || strings.Contains(uaLower, "armhf"):
		info.Architecture = "arm"
	case strings.Contains(uaLower, "i686") || strings.Contains(uaLower, "i386") || strings.Contains(uaLower, "x86"):
		info.Architecture = "x86"
	case strings.Contains(uaLower, "riscv64"):
		info.Architecture = "riscv64"
	}
}
