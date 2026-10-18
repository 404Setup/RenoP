---
title: Maven 및 Gradle
order: 1
category: 사용 안내
description: 게시 도메인 검증과 Maven 및 Gradle 클라이언트 설정
---

# Maven 및 Gradle 클라이언트 설정

Maven 저장소를 만든 뒤 계정 메뉴에서 아티팩트의 역도메인 네임스페이스를 생성·검증하세요. 도메인과 L0-L4
팀은 모든 Maven 저장소에 공통입니다. 읽기는 저장소 공개 범위를 따르며 게시는 저장소 쓰기와 도메인 게시
수준이 모두 필요합니다.

자동화에는 `repository:read` 또는 `repository:publish`를 가진 만료 토큰을 권장합니다. Basic 사용자 이름은
계정 이름, 비밀번호는 토큰입니다.

## Maven

### 의존성 해석 (`pom.xml`)

```xml
<repositories>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
        <releases><enabled>true</enabled></releases>
        <snapshots><enabled>false</enabled></snapshots>
    </repository>
</repositories>
```

필요하면 스냅샷용 저장소 항목을 추가하세요. `HIDDEN`은 정확한 URL로 접근하지만 검색에는 없으며 `PRIVATE`은
읽기에도 자격 증명이 필요합니다.

### 배포 대상 (`pom.xml`)

```xml
<distributionManagement>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
    </repository>
</distributionManagement>
```

`groupId`는 게시자가 제어하는 검증 도메인 아래여야 합니다. 기존·현대식 레이아웃은 동일 URL과 게시 규칙을 씁니다.

### 자격 증명 (`~/.m2/settings.xml`)

```xml
<settings>
    <servers>
        <server>
            <id>renop-releases</id>
            <username>alice</username>
            <password>rnp_pat_REDACTED</password>
        </server>
    </servers>
</settings>
```

`<id>`는 `pom.xml`과 정확히 같아야 합니다. 자격 증명은 프로젝트 밖에 두고 CI에서는 비밀 관리자로 주입하세요.

---

## Gradle

### 의존성 해석 (`build.gradle.kts`)

```kotlin
repositories {
    maven {
        name = "renopReleases"
        url = uri("https://packages.example.com/releases")
        credentials {
            username = providers.gradleProperty("renopUser").get()
            password = providers.gradleProperty("renopToken").get()
        }
    }
}
```

### 게시 (`build.gradle.kts`)

```kotlin
plugins {
    `maven-publish`
}

publishing {
    repositories {
        maven {
            name = "renop"
            url = uri("https://packages.example.com/releases")
            credentials {
                username = providers.gradleProperty("renopUser").get()
                password = providers.gradleProperty("renopToken").get()
            }
        }
    }
    publications {
        create<MavenPublication>("mavenJava") {
            from(components["java"])
        }
    }
}
```

`renopUser`, `renopToken`은 소스 관리 대신 사용자 Gradle 속성이나 CI 비밀에 보관하세요.

## Javadoc 뷰어

버전에 유효한 `*-javadoc.jar`가 있고 미리보기가 활성화되면 경로·크기 제한을 적용해 추출하고 격리 뷰어로 제공합니다.

접근 URL: `https://packages.example.com/javadoc/{repo}/{group}/{artifact}/{version}/index.html`

Javadoc 제공 여부는 권한을 바꾸지 않습니다. UI 서명 상태는 파일 이름이 아니라 백엔드 GPG 기록에서 가져옵니다.
