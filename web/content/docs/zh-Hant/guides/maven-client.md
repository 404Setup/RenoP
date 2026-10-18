---
title: Maven 與 Gradle
order: 1
category: 指南
description: 驗證釋出域並配置 Maven 與 Gradle 客戶端
---

# Maven 與 Gradle 客戶端配置

先建立 Maven 倉庫，再從賬號選單建立並驗證製品使用的反向域名名稱空間。域及其 L0-L4 團隊在所有 Maven
倉庫中共享。讀取由倉庫可見性控制。釋出同時要求倉庫寫入許可權與域釋出等級。

自動化建議使用可過期並帶有 `repository:read`、`repository:publish` 的 API Token。Basic 使用者名稱填寫賬號名，
密碼填寫 Token。

## Maven

### 依賴解析 (`pom.xml`)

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

需要 Snapshot 時增加第二個倉庫配置。`HIDDEN` 可通過精確 URL 解析但不參與發現。`PRIVATE` 讀取要求憑據。

### 釋出目標 (`pom.xml`)

```xml
<distributionManagement>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
    </repository>
</distributionManagement>
```

`groupId` 必須位於釋出者有權操作的已驗證域下。經典與現代 Maven 佈局使用相同客戶端 URL 和釋出規則。

### 憑據 (`~/.m2/settings.xml`)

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

`<id>` 必須與 `pom.xml` 精確一致。憑據應放在專案外，並由 CI 金鑰管理器注入。

---

## Gradle

### 依賴解析 (`build.gradle.kts`)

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

### 釋出 (`build.gradle.kts`)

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

`renopUser` 與 `renopToken` 應儲存在使用者 Gradle 屬性或 CI 金鑰中，不得提交到原始碼倉庫。

## Javadoc 預覽

版本包含有效 `*-javadoc.jar` 且已啟用預覽時，RenoP 會在路徑與大小限制下提取檔案，並通過沙箱預覽器提供。

訪問地址：`https://packages.example.com/javadoc/{repo}/{group}/{artifact}/{version}/index.html`

Javadoc 可用性不會改變製品授權。UI 顯示的簽名狀態來自後端 GPG 記錄，而非歸檔檔名。
