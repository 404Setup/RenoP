---
title: 倉庫與映象
order: 2
category: 配置
description: 倉庫引擎、可見性、上游映象、遷移與 S3 儲存
---

# 倉庫與映象

倉庫定義儲存在資料庫中，通過倉庫管理頁面編輯。首次升級時，僅在資料庫尚無倉庫配置的情況下，
RenoP 才匯入 `repositories.yaml`（或 `RENOP_REPOSITORIES` 指定的檔案），成功後將原始檔歸檔為
`repositories.yaml.migrated.<id>`。無效配置會停止啟動並保留原始檔。已有資料庫配置始終優先，包括空倉庫集合。
全新安裝的倉庫集合為空，不會生成 YAML 檔案。請備份資料庫，並保護可能含有 S3 和映象憑據的
遷移歸檔。倉庫名稱是不可變的小寫 slug，並作為 URL 的第一個路徑段。

新安裝的倉庫列表為空，需要在管理頁面顯式建立倉庫。已有資料庫快照及一次性舊配置遷移會保留原先配置的倉庫。

## 舊配置遷移示例

```yaml
repositories:
  releases:
    name: releases
    format: maven
    visibility: PUBLIC
    allow_redeployment: false
    require_gpg_signature: true
    publication_review: every_version
    download_statistics: true
    mirrors: []
  crates:
    name: crates
    format: cargo
    visibility: PUBLIC
    mirrors: []
  containers:
    name: containers
    format: docker
    visibility: PRIVATE
    allow_redeployment: false
    mirrors: []
```

## 倉庫欄位

| 欄位                    | 預設值     | 說明                                                                                                                      |
|:------------------------|:-----------|:--------------------------------------------------------------------------------------------------------------------------|
| `name`                  | 必填       | 不可變倉庫 slug 與 URL 字首                                                                                               |
| `format`                | `maven`    | `maven`, `maven-classic`, `files`, `npm`, `cargo`, `docker`, `conan`, `conda`, `conda-native`, `apk`, `apt`, `rpm`, `yum` |
| `visibility`            | `PUBLIC`   | `PUBLIC`、`HIDDEN` 或 `PRIVATE`                                                                                           |
| `allow_redeployment`    | `false`    | 在支援的引擎中允許 Maven 版本重發或 files/Docker 覆蓋                                                                     |
| `require_gpg_signature` | `false`    | Maven 釋出要求通過 OpenPGP 分離簽名校驗                                                                                   |
| `publication_review`    | `off`      | Maven/npm/Cargo/Docker 稽核策略：`off`、`new_packages` 或 `every_version`                                                 |
| `download_statistics`   | 引擎預設值 | Maven/npm/Cargo/Docker 預設啟用，`files` 需手動啟用                                                                       |
| `mirrors`               | `[]`       | 按順序執行的上游映象定義                                                                                                  |
| `s3`                    | 省略       | 當前倉庫獨立的 S3 相容儲存                                                                                                |

對於 npm 與 Docker，`new_packages` 會在佔用名稱前稽核顯式建立申請。`every_version` 還會稽核之後的每個版本或
Manifest。Maven 與 Cargo 沒有空包建立步驟，因此其 `new_packages` 策略稽核首次釋出。所有引擎的映象源匯入
均不進入稽核流程。

`maven-classic` 只改變前端佈局，仍執行 Maven 釋出規則。`files` 為非結構化儲存，不生成校驗檔案、POM 或
簽名校驗。Maven 可遷移到 `files` 並反向遷移，儲存物件保持原位。切回 Maven 時重建目錄並恢復儲存的策略。
遷移前生效的下載統計開關會保持不變。

`files` 倉庫的上傳和映象下載會保留相鄰檔案，即使路徑包含 `SNAPSHOT`，或名稱以 `.md5`、`.asc`、
`-javadoc.jar` 結尾。舊版本清理和 Javadoc 解壓僅適用於 Maven 倉庫。

釋出稽核支援 Maven、npm、Cargo、Docker 及受管理的原生資源。Maven 會將 `allow_redeployment` 強制設為 `false`。npm 保持不可變版本與
dist-tag 的事務。本地檔案在倉庫版主或系統管理員批准前保持隱藏，映象內容不會進入稽核。存在待稽核釋出時，
不能修改、刪除倉庫或遷移引擎。

`npm` 倉庫要求先預留軟體包再發布，儲存不可變語義化版本與釋出標籤，支援作用域私有包、L0-L4 團隊，
並可按精確軟體包名稱或 `@scope/*` 規則使用映象。

### 可見性

- **PUBLIC**：允許匿名讀取與發現。
- **HIDDEN**：匿名使用者和無許可權使用者的目錄中不顯示，個人資料成員關係也不會公開。超級管理員和擁有顯式倉庫
  瀏覽許可權的使用者可以發現該倉庫。精確已知的檔案路徑仍可讀取。
- **PRIVATE**：讀取、列表與寫入均要求顯式授權。私有 Docker 映象還會檢查映象級 L0-L4 成員關係。

## 上游映象

本地物件缺失時，RenoP 可按順序從已啟用映象流式獲取。成功結果可直接持久化，無需將完整正文讀入記憶體。
Cargo 與 Docker 在適用上游名稱已存在時會拒絕本地建立。

```yaml
mirrors:
  - name: "central"
    url: "https://repo1.maven.org/maven2"
    persist: true
    cache_ttl_secs: 86400
    negative_cache: true
    timeout_secs: 30
    proxy: ""
    allow_artifacts: []
    deny_artifacts: []
```

| 欄位              | 預設值  | 說明                                    |
|:------------------|:--------|:----------------------------------------|
| `name`            | 必填    | 當前倉庫內唯一的映象名稱                |
| `url`             | 必填    | 上游基礎 URL                            |
| `persist`         | `true`  | 將成功響應寫入倉庫儲存後端              |
| `cache_ttl_secs`  | `86400` | 正快取有效時間                          |
| `negative_cache`  | `true`  | 快取引擎支援的上游未命中結果            |
| `timeout_secs`    | `30`    | 單次上游請求超時                        |
| `proxy`           | `""`    | 使用全域性路由、`direct` 或精確命名代理 |
| `allow_artifacts` | `[]`    | 按引擎解釋的允許規則                    |
| `deny_artifacts`  | `[]`    | 按引擎解釋的拒絕規則，拒絕優先          |

需要憑據時使用結構化 authorization 欄位，不得將金鑰嵌入 `url`。

## S3 相容儲存

每個倉庫可使用 Disk 或獨立 S3 相容後端。切換儲存或引擎時，分片倉庫門控會與上傳、刪除、GPG 提交及映象
寫入進行序列化。

```yaml
s3:
  enabled: true
  endpoint: "https://s3.us-east-1.amazonaws.com"
  bucket: "my-renop-bucket"
  key_prefix: "releases/"
  region: "us-east-1"
  access_key_id: "YOUR_ACCESS_KEY"
  secret_access_key: "YOUR_SECRET_KEY"
  force_path_style: false
  redirect_downloads: false
```

MinIO 通常要求 `force_path_style`。啟用 `redirect_downloads` 後，RenoP 完成授權並返回短時預簽名跳轉。否則
由 RenoP 流式代理物件。

`capacity_limit_bytes` 是單個儲存庫的已安裝位元組上限，`0` 表示不限。介面使用 MiB。Disk 和 S3
的軟體包、生成的校驗檔案、待稽核物件及映象快取均計入，臨時暫存副本不計入。提交前預留容量，併發上傳共享同一上限。超限寫入返回
`507` 和 `repository_capacity_exceeded`。有效的映象響應仍可直接傳輸，但不寫入快取。上限降至已有用量以下不會刪除檔案或阻止讀取。通過
RenoP 之外的方式修改儲存後，請重建索引或重啟以重新統計。舊客戶端省略該可選欄位時保留原上限。

## 原生軟體包倉庫

Conan 通過原生客戶端支援配方和二進位制包的修訂版本。Conda 和 Conda native 接受位於 `noarch/` 等平臺目錄中的 `.conda` 與
`.tar.bz2` 包，並生成 `repodata.json`。APK 在 `x86_64/` 等架構目錄中為軟體包生成 `APKINDEX.tar.gz`。apt 接受 `.deb` 檔案，生成
`Packages`、`Packages.gz` 和 `dists/<suite>/Release`，並將 `pool/<component>/` 對映到對應元件。rpm/yum 生成
`repodata/repomd.xml` 及其引用的後設資料。

上傳前先在倉庫瀏覽器中登記託管原生資源。資源標識來自包後設資料或 Conan 配方引用，無需全域性團隊字首。L0 讀取，L1 釋出，L2
替換或刪除版本，L3 管理設定與成員，L4 擁有資源。必須保留至少一名 L4 所有者。只有倉庫寫許可權並不能修改他人的資源。原生映象倉庫保持只讀。

`new_packages` 稽核登記後的首次釋出，`every_version` 稽核每個原生版本或 Conan 修訂。簽名不完整和待稽核檔案不會進入下載或自動索引，重啟後也一樣。APK
必須配置釋出者 RSA PEM 公鑰，並提供覆蓋控制段與負載的有效原生簽名。RPM 必須提供受信任的 OpenPGP
簽名，直接覆蓋負載或通過已簽名的負載摘要驗證。在資源設定中配置公鑰。APT 通過簽名倉庫索引認證，無需為每個 `.deb` 上傳分離簽名。Conda
使用原生包雜湊，不額外要求 `.asc` 檔案。

新上傳不能替換自動生成的倉庫索引。已有舊後設資料會保留到管理員移除。每份自動索引最多 10,000 個包，更大集合應拆分為多個倉庫或原生子目錄。單個包上傳上限為
8 GiB，每個資源最多保留 256 個未釋出檔案，例項總計最多 16,384 個。已有但未登記的檔案仍可讀取，衝突的託管上傳替換前須由管理員先行處理。

自動生成的 APK、apt 和 rpm 後設資料使用私有設定資料庫中持久儲存的獨立金鑰簽名。對應公鑰分別位於 `renop.rsa.pub`、
`renop.asc`
和 `repodata/repomd.xml.key`。apt 還提供 `InRelease` 和 `Release.gpg`，rpm 提供 `repomd.xml.asc`
。使用倉庫瀏覽器中的客戶端命令前，應先匯入公鑰。rpm 軟體包本身的簽名仍由釋出者負責，需要另外匯入對應釋出者的金鑰。

Conan 使用官方簽名擴充套件清單和 OpenPGP 簽名。將 `scripts/conan/sign.py` 安裝到
`<CONAN_HOME>/extensions/plugins/sign/sign.py`，在資源中登記公鑰，將 `RENOP_CONAN_GPG_KEY` 設為私鑰指紋，將
`RENOP_CONAN_GPG_KEYRING` 設為供 `gpgv` 使用的可信去裝甲公鑰環。清單中的所有檔案與簽名收齊前保持隱藏。對已釋出 Conan
檔案的完全相同內容重試是冪等的。

```sh
conan cache sign "PACKAGE/*"
conan upload "PACKAGE/*" --remote "REPOSITORY" --confirm
```

## 共享檔案內容

內容相同的 Disk 檔案通過硬連結共享不可變內容，同時保留各自的邏輯路徑。寫入會原子替換檔案，刪除一個路徑不會影響其他引用。單個後臺任務分批掃描存量檔案，跳過繁忙倉庫，並在批次之間暫停。可更新的索引、暫存檔案和有過期時間的
Disk 映象快取保持獨立檔案。

S3 對至少 64 KiB 的內容使用指向共享物件的邏輯引用，更小的檔案仍直接儲存。雜湊和引用持久儲存在私有檔案索引中，已知記錄可避免重複探測後設資料。缺少可信雜湊的舊物件會暫時保留，直到正常上傳或經
RenoP 完整下載時順帶獲得雜湊。後臺去重不會僅為比較內容而下載這些物件。重建索引時可能使用 LIST
分頁，並對缺失的引用後設資料進行一次校驗。日常回收處理索引中的待回收佇列，不會反覆掃描整個桶。

完整的 S3 備份應同時包含倉庫物件、私有 `.renop-content-v1` 名稱空間和私有索引。獨立的 RenoP
部署應使用不同的鍵字首。無引用的內容會在寬限期後回收。倉庫容量和下載統計繼續按邏輯檔案大小計算，不因物理共享而減少。
